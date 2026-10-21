package db

import (
	"path/filepath"
	"testing"

	"github.com/timbec/jobtracker/models"
)

func TestJobQueriesHandleNullableColumnsAndSearchDescription(t *testing.T) {
	t.Setenv("JOBTRACKER_DB", filepath.Join(t.TempDir(), "jobs.db"))

	database, err := Open()
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	var foreignKeys int
	if err := database.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign key setting: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign keys enabled = %d, want 1", foreignKeys)
	}

	manualID, err := InsertJob(database, &models.Job{
		Title:     "Manual listing",
		Company:   "Example Co",
		Source:    models.SourceDirect,
		DateSeen:  "2026-10-21",
		LastSeen:  "2026-10-21",
		Decision:  models.DecisionApply,
		Outcome:   models.OutcomePending,
		CreatedAt: "now",
		UpdatedAt: "now",
	})
	if err != nil {
		t.Fatalf("insert manual job: %v", err)
	}
	var externalIDIsNull bool
	if err := database.QueryRow("SELECT external_id IS NULL FROM jobs WHERE id = ?", manualID).Scan(&externalIDIsNull); err != nil {
		t.Fatalf("check manual external ID: %v", err)
	}
	if !externalIDIsNull {
		t.Fatal("manual job external_id is not NULL")
	}

	_, err = database.Exec(`
		INSERT INTO jobs (title, company, source, date_seen, last_seen, decision, outcome, created_at, updated_at)
		VALUES ('Engineer', 'Example Co', 'Direct', '2026-10-21', '2026-10-21', 'apply', NULL, 'now', 'now')`)
	if err != nil {
		t.Fatalf("insert job with nullable columns omitted: %v", err)
	}

	_, err = database.Exec(`
		INSERT INTO jobs (title, company, source, external_id, description, date_seen, last_seen, decision, created_at, updated_at)
		VALUES ('Platform Engineer', 'Example Co', 'Lever', 'posting-1', 'Build distributed systems', '2026-10-21', '2026-10-21', 'unreviewed', 'now', 'now')`)
	if err != nil {
		t.Fatalf("insert job with description: %v", err)
	}

	listed, err := ListJobs(database, ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(listed) != 3 {
		t.Fatalf("listed %d jobs, want 3", len(listed))
	}
	if listed[1].ExternalID != "" || listed[1].URL != "" || listed[1].Location != "" ||
		listed[1].Description != "" || listed[1].DatePosted != "" || listed[1].DecisionReason != "" ||
		listed[1].Notes != "" {
		t.Fatalf("nullable fields were not scanned as empty strings: %+v", listed[1])
	}
	if listed[1].LastSeen != "2026-10-21" {
		t.Fatalf("last seen = %q, want 2026-10-21", listed[1].LastSeen)
	}

	got, err := GetJob(database, listed[1].ID)
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if got.Description != "" {
		t.Fatalf("null description = %q, want empty string", got.Description)
	}

	all, err := AllJobs(database)
	if err != nil {
		t.Fatalf("get all jobs: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("all jobs count = %d, want 3", len(all))
	}

	results, err := SearchJobs(database, "distributed systems")
	if err != nil {
		t.Fatalf("search description: %v", err)
	}
	if len(results) != 1 || results[0].ExternalID != "posting-1" {
		t.Fatalf("description search results = %+v, want posting-1", results)
	}
}

func TestUpsertFetchedJobPreservesReviewFields(t *testing.T) {
	t.Setenv("JOBTRACKER_DB", filepath.Join(t.TempDir(), "jobs.db"))

	database, err := Open()
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	job := &models.Job{
		Title:       "Engineer",
		Company:     "example",
		Source:      models.SourceGreenhouse,
		ExternalID:  "123",
		URL:         "https://example.com/jobs/123",
		Location:    "Remote",
		Description: "Initial description",
		DatePosted:  "2026-10-20",
		DateSeen:    "2026-10-21",
		LastSeen:    "2026-10-21",
		Decision:    models.DecisionUnreviewed,
		Outcome:     models.OutcomePending,
		CreatedAt:   "created",
		UpdatedAt:   "first fetch",
	}
	inserted, err := UpsertFetchedJob(database, job)
	if err != nil {
		t.Fatalf("insert fetched job: %v", err)
	}
	if !inserted {
		t.Fatal("first upsert reported existing job")
	}

	if _, err := database.Exec(`
		UPDATE jobs
		SET decision = 'apply', decision_reason = 'strong fit', outcome = 'interviewing', notes = 'follow up'
		WHERE source = 'Greenhouse' AND external_id = '123'`); err != nil {
		t.Fatalf("set review fields: %v", err)
	}
	job.Description = "Updated description"
	job.LastSeen = "2026-10-22"
	job.UpdatedAt = "second fetch"
	job.Decision = models.DecisionUnreviewed
	job.Outcome = models.OutcomePending

	inserted, err = UpsertFetchedJob(database, job)
	if err != nil {
		t.Fatalf("update fetched job: %v", err)
	}
	if inserted {
		t.Fatal("second upsert reported new job")
	}

	var decision, reason, outcome, notes, description, lastSeen, updatedAt string
	err = database.QueryRow(`
		SELECT decision, decision_reason, outcome, notes, description, last_seen, updated_at
		FROM jobs WHERE source = 'Greenhouse' AND external_id = '123'`,
	).Scan(&decision, &reason, &outcome, &notes, &description, &lastSeen, &updatedAt)
	if err != nil {
		t.Fatalf("read updated job: %v", err)
	}
	if decision != "apply" || reason != "strong fit" || outcome != "interviewing" || notes != "follow up" {
		t.Fatalf("upsert overwrote review fields: decision=%q reason=%q outcome=%q notes=%q", decision, reason, outcome, notes)
	}
	if description != "Updated description" || lastSeen != "2026-10-22" || updatedAt != "second fetch" {
		t.Fatalf("upsert did not update fetch fields: description=%q last_seen=%q updated_at=%q", description, lastSeen, updatedAt)
	}
}
