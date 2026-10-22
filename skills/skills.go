package skills

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const dictionaryEnvironment = "JOBTRACKER_SKILLS"

type Skill struct {
	ID            int64    `json:"-"`
	Name          string   `json:"name"`
	Category      string   `json:"category"`
	Aliases       []string `json:"aliases"`
	CaseSensitive bool     `json:"case_sensitive"`
}

type Matcher struct {
	skills []compiledSkill
}

type compiledSkill struct {
	skill    Skill
	patterns []*regexp.Regexp
}

func DictionaryPath() string {
	if path := os.Getenv(dictionaryEnvironment); path != "" {
		return path
	}
	return "./skills.json"
}

func LoadDictionary(path string) ([]Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read skills file %s: %w", path, err)
	}

	var dictionary []Skill
	if err := json.Unmarshal(data, &dictionary); err != nil {
		return nil, fmt.Errorf("decode skills file %s: %w", path, err)
	}
	if err := validateDictionary(dictionary); err != nil {
		return nil, fmt.Errorf("validate skills file %s: %w", path, err)
	}
	return dictionary, nil
}

func validateDictionary(dictionary []Skill) error {
	if len(dictionary) == 0 {
		return fmt.Errorf("dictionary must contain at least one skill")
	}

	usedNames := make(map[string]string)
	usedAliases := make(map[string]string)
	for i := range dictionary {
		skill := &dictionary[i]
		skill.Name = strings.TrimSpace(skill.Name)
		skill.Category = strings.TrimSpace(skill.Category)
		if skill.Name == "" {
			return fmt.Errorf("skill %d: name is required", i+1)
		}
		if skill.Category == "" {
			return fmt.Errorf("skill %q: category is required", skill.Name)
		}
		nameKey := strings.ToLower(skill.Name)
		if previous, ok := usedNames[nameKey]; ok {
			return fmt.Errorf("skills %q and %q have duplicate names", previous, skill.Name)
		}
		usedNames[nameKey] = skill.Name

		seenSkillAliases := make(map[string]struct{})
		for j, alias := range skill.Aliases {
			alias = strings.TrimSpace(alias)
			if alias == "" {
				return fmt.Errorf("skill %q: alias %d is empty", skill.Name, j+1)
			}
			key := strings.ToLower(alias)
			if previous, ok := usedAliases[key]; ok && previous != skill.Name {
				return fmt.Errorf("alias %q is used by both %q and %q", alias, previous, skill.Name)
			}
			if previous, ok := usedNames[key]; ok && previous != skill.Name {
				return fmt.Errorf("alias %q conflicts with skill name %q", alias, previous)
			}
			if _, ok := seenSkillAliases[key]; ok {
				return fmt.Errorf("skill %q has duplicate alias %q", skill.Name, alias)
			}
			seenSkillAliases[key] = struct{}{}
			usedAliases[key] = skill.Name
			skill.Aliases[j] = alias
		}
	}

	for alias, skillName := range usedAliases {
		if name, ok := usedNames[alias]; ok && name != skillName {
			return fmt.Errorf("alias %q for %q conflicts with skill name %q", alias, skillName, name)
		}
	}
	return nil
}

func NewMatcher(dictionary []Skill) (*Matcher, error) {
	if err := validateDictionary(dictionary); err != nil {
		return nil, err
	}

	matcher := &Matcher{skills: make([]compiledSkill, 0, len(dictionary))}
	for _, skill := range dictionary {
		terms := append([]string{skill.Name}, skill.Aliases...)
		compiled := compiledSkill{skill: skill}
		for _, term := range terms {
			pattern := regexp.QuoteMeta(term)
			if !skill.CaseSensitive {
				pattern = "(?i)" + pattern
			}
			compiled.patterns = append(compiled.patterns, regexp.MustCompile(pattern))
		}
		matcher.skills = append(matcher.skills, compiled)
	}
	return matcher, nil
}

func (matcher *Matcher) Match(description string) []Skill {
	var matches []Skill
	for _, candidate := range matcher.skills {
		found := false
		for _, pattern := range candidate.patterns {
			for _, loc := range pattern.FindAllStringIndex(description, -1) {
				if hasWordBoundary(description, loc[0], loc[1]) {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if found {
			matches = append(matches, candidate.skill)
		}
	}
	return matches
}

func hasWordBoundary(text string, start, end int) bool {
	if start > 0 {
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		if isWordRune(before) {
			return false
		}
	}
	if end < len(text) {
		after, _ := utf8.DecodeRuneInString(text[end:])
		if isWordRune(after) || after == '+' || after == '#' {
			return false
		}
	}
	return true
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func SyncDictionary(database *sql.DB, dictionary []Skill) ([]Skill, error) {
	if err := validateDictionary(dictionary); err != nil {
		return nil, err
	}

	tx, err := database.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin skill dictionary sync: %w", err)
	}
	defer tx.Rollback()

	for i := range dictionary {
		skill := &dictionary[i]
		if _, err := tx.Exec(`
			INSERT INTO skills (name, category) VALUES (?, ?)
			ON CONFLICT (name) DO UPDATE SET category = excluded.category`,
			skill.Name, skill.Category); err != nil {
			return nil, fmt.Errorf("upsert skill %q: %w", skill.Name, err)
		}
		if err := tx.QueryRow("SELECT id FROM skills WHERE name = ?", skill.Name).Scan(&skill.ID); err != nil {
			return nil, fmt.Errorf("get skill %q id: %w", skill.Name, err)
		}
	}

	if _, err := tx.Exec("DELETE FROM skill_aliases"); err != nil {
		return nil, fmt.Errorf("clear skill aliases: %w", err)
	}
	for _, skill := range dictionary {
		for _, alias := range skill.Aliases {
			if _, err := tx.Exec(
				"INSERT INTO skill_aliases (alias, skill_id) VALUES (?, ?)",
				alias, skill.ID,
			); err != nil {
				return nil, fmt.Errorf("insert alias %q for %q: %w", alias, skill.Name, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit skill dictionary sync: %w", err)
	}
	return dictionary, nil
}

func ExtractPending(database *sql.DB, matcher *Matcher, all bool) (int, error) {
	tx, err := database.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin skill extraction: %w", err)
	}
	defer tx.Rollback()

	if all {
		if _, err := tx.Exec("DELETE FROM job_skills"); err != nil {
			return 0, fmt.Errorf("clear job skills: %w", err)
		}
		if _, err := tx.Exec("DELETE FROM job_skill_extractions"); err != nil {
			return 0, fmt.Errorf("clear skill extraction markers: %w", err)
		}
	}

	query := `SELECT id, description FROM jobs
		WHERE description IS NOT NULL AND TRIM(description) != ''`
	if !all {
		query += ` AND NOT EXISTS (
			SELECT 1 FROM job_skill_extractions
			WHERE job_skill_extractions.job_id = jobs.id
		)`
	}
	rows, err := tx.Query(query)
	if err != nil {
		return 0, fmt.Errorf("query jobs for skill extraction: %w", err)
	}
	var jobs []jobDescription
	for rows.Next() {
		var job jobDescription
		if err := rows.Scan(&job.id, &job.description); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan job for skill extraction: %w", err)
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("read jobs for skill extraction: %w", err)
	}
	if err := rows.Close(); err != nil {
		return 0, fmt.Errorf("close jobs for skill extraction: %w", err)
	}

	count, err := insertMatches(tx, matcher, jobs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit skill extraction: %w", err)
	}
	return count, nil
}

func ExtractJobs(database *sql.DB, matcher *Matcher, jobIDs []int64) (int, error) {
	if len(jobIDs) == 0 {
		return 0, nil
	}
	tx, err := database.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin new-posting skill extraction: %w", err)
	}
	defer tx.Rollback()

	var jobs []jobDescription
	for _, id := range jobIDs {
		var job jobDescription
		err := tx.QueryRow(`
			SELECT id, description FROM jobs
			WHERE id = ? AND description IS NOT NULL AND TRIM(description) != ''`, id,
		).Scan(&job.id, &job.description)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("get posting %d for skill extraction: %w", id, err)
		}
		jobs = append(jobs, job)
	}

	count, err := insertMatches(tx, matcher, jobs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit new-posting skill extraction: %w", err)
	}
	return count, nil
}

type jobDescription struct {
	id          int64
	description string
}

func insertMatches(tx *sql.Tx, matcher *Matcher, jobs []jobDescription) (int, error) {
	for _, job := range jobs {
		for _, match := range matcher.Match(job.description) {
			if _, err := tx.Exec(`
				INSERT INTO job_skills (job_id, skill_id, required) VALUES (?, ?, 1)
				ON CONFLICT (job_id, skill_id) DO NOTHING`, job.id, match.ID); err != nil {
				return 0, fmt.Errorf("insert skill %q for job %d: %w", match.Name, job.id, err)
			}
		}
		if _, err := tx.Exec(
			"INSERT INTO job_skill_extractions (job_id) VALUES (?) ON CONFLICT (job_id) DO NOTHING",
			job.id,
		); err != nil {
			return 0, fmt.Errorf("mark job %d as extracted: %w", job.id, err)
		}
	}
	return len(jobs), nil
}
