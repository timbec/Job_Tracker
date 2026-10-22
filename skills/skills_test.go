package skills

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/timbec/jobtracker/db"
)

func TestMatcher(t *testing.T) {
	dictionary := []Skill{
		{Name: "Go", Category: "language", Aliases: []string{"golang"}, CaseSensitive: true},
		{Name: "C", Category: "language", CaseSensitive: true},
		{Name: "C++", Category: "language", Aliases: []string{"cpp"}},
		{Name: "Node.js", Category: "framework"},
		{Name: "Java", Category: "language"},
		{Name: "JavaScript", Category: "language"},
		{Name: "React", Category: "framework"},
	}
	matcher, err := NewMatcher(dictionary)
	if err != nil {
		t.Fatalf("create matcher: %v", err)
	}

	tests := []struct {
		name        string
		description string
		want        []string
	}{
		{name: "Go whole word only", description: "Go-to-market and going, but Go is required.", want: []string{"Go"}},
		{name: "lowercase go is not Go", description: "go-to and going", want: nil},
		{name: "golang alias", description: "Experienced golang engineer", want: []string{"Go"}},
		{name: "C++ symbols", description: "Build C++ systems with cpp.", want: []string{"C++"}},
		{name: "Node.js punctuation", description: "Node.js services", want: []string{"Node.js"}},
		{name: "Java excludes JavaScript", description: "JavaScript and Java", want: []string{"Java", "JavaScript"}},
		{name: "JavaScript does not match Java", description: "JavaScript only", want: []string{"JavaScript"}},
		{name: "React excludes reactive", description: "React components, not reactive systems", want: []string{"React"}},
		{name: "C does not match C++", description: "C++ only", want: []string{"C++"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, match := range matcher.Match(test.description) {
				got = append(got, match.Name)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("matches = %v, want %v", got, test.want)
			}
		})
	}
}

func TestSyncAndExtractDictionary(t *testing.T) {
	t.Setenv("JOBTRACKER_DB", filepath.Join(t.TempDir(), "skills.db"))
	database, err := db.Open()
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	jobID, err := database.Exec(`
		INSERT INTO jobs (
			title, company, source, description, date_seen, last_seen, decision, created_at, updated_at
		) VALUES ('Engineer', 'Example', 'Direct', 'Go and golang development', 'today', 'today', 'unreviewed', 'now', 'now')`)
	if err != nil {
		t.Fatalf("insert job: %v", err)
	}
	id, err := jobID.LastInsertId()
	if err != nil {
		t.Fatalf("get job id: %v", err)
	}
	_, err = database.Exec(`
		INSERT INTO jobs (
			title, company, source, description, date_seen, last_seen, decision, created_at, updated_at
		) VALUES ('Designer', 'Example', 'Direct', 'Unrelated content', 'today', 'today', 'unreviewed', 'now', 'now')`)
	if err != nil {
		t.Fatalf("insert job without matching skills: %v", err)
	}

	dictionary := []Skill{{Name: "Go", Category: "language", Aliases: []string{"golang"}, CaseSensitive: true}}
	dictionary, err = SyncDictionary(database, dictionary)
	if err != nil {
		t.Fatalf("sync dictionary: %v", err)
	}
	matcher, err := NewMatcher(dictionary)
	if err != nil {
		t.Fatalf("create matcher: %v", err)
	}
	count, err := ExtractPending(database, matcher, false)
	if err != nil {
		t.Fatalf("extract pending: %v", err)
	}
	if count != 2 {
		t.Fatalf("extracted postings = %d, want 2", count)
	}
	count, err = ExtractPending(database, matcher, false)
	if err != nil {
		t.Fatalf("extract pending again: %v", err)
	}
	if count != 0 {
		t.Fatalf("re-extracted postings = %d, want 0", count)
	}
	var extracted int
	if err := database.QueryRow("SELECT COUNT(*) FROM job_skill_extractions").Scan(&extracted); err != nil {
		t.Fatalf("count extraction markers: %v", err)
	}
	if extracted != 2 {
		t.Fatalf("extraction markers = %d, want 2 including zero-match job", extracted)
	}

	var matches int
	if err := database.QueryRow(`
		SELECT COUNT(*) FROM job_skills
		WHERE job_id = ? AND skill_id = ? AND required = 1`, id, dictionary[0].ID,
	).Scan(&matches); err != nil {
		t.Fatalf("count extracted skills: %v", err)
	}
	if matches != 1 {
		t.Fatalf("job skill rows = %d, want 1", matches)
	}

	dictionary[0].Category = "programming language"
	dictionary[0].Aliases = []string{"go lang"}
	dictionary, err = SyncDictionary(database, dictionary)
	if err != nil {
		t.Fatalf("sync edited dictionary: %v", err)
	}
	var category string
	if err := database.QueryRow("SELECT category FROM skills WHERE id = ?", dictionary[0].ID).Scan(&category); err != nil {
		t.Fatalf("read updated category: %v", err)
	}
	if category != "programming language" {
		t.Fatalf("category = %q, want edited value", category)
	}
	var aliases int
	if err := database.QueryRow("SELECT COUNT(*) FROM skill_aliases WHERE alias = 'golang'").Scan(&aliases); err != nil {
		t.Fatalf("count removed alias: %v", err)
	}
	if aliases != 0 {
		t.Fatalf("old alias rows = %d, want 0", aliases)
	}

	count, err = ExtractJobs(database, matcher, []int64{id})
	if err != nil {
		t.Fatalf("extract selected posting: %v", err)
	}
	if count != 1 {
		t.Fatalf("selected postings extracted = %d, want 1", count)
	}
	count, err = ExtractPending(database, matcher, true)
	if err != nil {
		t.Fatalf("re-extract all: %v", err)
	}
	if count != 2 {
		t.Fatalf("all postings extracted = %d, want 2", count)
	}
}
