package db

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestGetSkillStatsAggregatesOnlyExtractedPostingsAndAppliesFilters(t *testing.T) {
	t.Setenv("JOBTRACKER_DB", filepath.Join(t.TempDir(), "skills.db"))
	database, err := Open()
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	skillIDs := make(map[string]int64)
	for _, skill := range []struct {
		name     string
		category string
	}{
		{name: "Go", category: "language"},
		{name: "Python", category: "language"},
		{name: "AWS", category: "platform"},
	} {
		result, err := database.Exec("INSERT INTO skills (name, category) VALUES (?, ?)", skill.name, skill.category)
		if err != nil {
			t.Fatalf("insert skill %s: %v", skill.name, err)
		}
		skillIDs[skill.name], err = result.LastInsertId()
		if err != nil {
			t.Fatalf("get skill %s id: %v", skill.name, err)
		}
	}
	if _, err := database.Exec(
		"INSERT INTO skill_aliases (alias, skill_id) VALUES ('golang', ?)", skillIDs["Go"],
	); err != nil {
		t.Fatalf("insert Go alias: %v", err)
	}

	type fixture struct {
		title     string
		company   string
		source    string
		dateSeen  string
		extracted bool
		skills    []string
	}
	fixtures := []fixture{
		{
			title: "Backend Engineer", company: "acme-slug", source: "Greenhouse",
			dateSeen: "date('now')", extracted: true, skills: []string{"Go", "Python"},
		},
		{
			title: "Frontend Engineer", company: "acme-slug", source: "Greenhouse",
			dateSeen: "date('now')", extracted: true, skills: []string{"Go"},
		},
		{
			title: "Backend Developer", company: "other", source: "Direct",
			dateSeen: "date('now')", extracted: true, skills: []string{"Python"},
		},
		{
			title: "Old Engineer", company: "other", source: "Direct",
			dateSeen: "date('now', '-60 days')", extracted: true, skills: []string{"Go"},
		},
		{
			title: "Backend Engineer", company: "acme-slug", source: "Greenhouse",
			dateSeen: "date('now')", extracted: true,
		},
		{
			title: "Backend Engineer", company: "acme-slug", source: "Greenhouse",
			dateSeen: "date('now')", extracted: false, skills: []string{"AWS"},
		},
	}

	for _, fixture := range fixtures {
		result, err := database.Exec(`
			INSERT INTO jobs (title, company, source, date_seen, last_seen, decision, created_at, updated_at)
			VALUES (?, ?, ?, `+fixture.dateSeen+`, 'today', 'unreviewed', 'now', 'now')`,
			fixture.title, fixture.company, fixture.source)
		if err != nil {
			t.Fatalf("insert job %s: %v", fixture.title, err)
		}
		jobID, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("get job id: %v", err)
		}
		if fixture.extracted {
			if _, err := database.Exec("INSERT INTO job_skill_extractions (job_id) VALUES (?)", jobID); err != nil {
				t.Fatalf("mark job extracted: %v", err)
			}
		}
		for _, name := range fixture.skills {
			if _, err := database.Exec(
				"INSERT INTO job_skills (job_id, skill_id) VALUES (?, ?)", jobID, skillIDs[name],
			); err != nil {
				t.Fatalf("insert job skill %s: %v", name, err)
			}
		}
	}

	tests := []struct {
		name   string
		filter SkillStatsFilter
		count  int
		skills []SkillStat
	}{
		{
			name:   "all extracted postings",
			filter: SkillStatsFilter{Limit: 20},
			count:  5,
			skills: []SkillStat{
				{Name: "Go", Category: "language", Postings: 3},
				{Name: "Python", Category: "language", Postings: 2},
			},
		},
		{
			name: "company and title filters",
			filter: SkillStatsFilter{
				Limit: 20, Company: "ACME-SLUG", Title: "backend",
			},
			count: 2,
			skills: []SkillStat{
				{Name: "Go", Category: "language", Postings: 1},
				{Name: "Python", Category: "language", Postings: 1},
			},
		},
		{
			name: "source and recent date filters",
			filter: SkillStatsFilter{
				Limit: 20, Source: "Greenhouse", SinceDays: 30,
			},
			count: 3,
			skills: []SkillStat{
				{Name: "Go", Category: "language", Postings: 2},
				{Name: "Python", Category: "language", Postings: 1},
			},
		},
		{
			name:   "since filter",
			filter: SkillStatsFilter{Limit: 20, SinceDays: 30},
			count:  4,
			skills: []SkillStat{
				{Name: "Go", Category: "language", Postings: 2},
				{Name: "Python", Category: "language", Postings: 2},
			},
		},
		{
			name: "category and with filters",
			filter: SkillStatsFilter{
				Limit: 20, Category: "language", With: "golang",
			},
			count: 3,
			skills: []SkillStat{
				{Name: "Go", Category: "language", Postings: 3},
				{Name: "Python", Category: "language", Postings: 1},
			},
		},
		{
			name:   "limit",
			filter: SkillStatsFilter{Limit: 1},
			count:  5,
			skills: []SkillStat{{Name: "Go", Category: "language", Postings: 3}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := GetSkillStats(database, test.filter)
			if err != nil {
				t.Fatalf("get skill stats: %v", err)
			}
			if got.Postings != test.count {
				t.Fatalf("analysed postings = %d, want %d", got.Postings, test.count)
			}
			if !reflect.DeepEqual(got.Skills, test.skills) {
				t.Fatalf("skills = %+v, want %+v", got.Skills, test.skills)
			}
		})
	}
}
