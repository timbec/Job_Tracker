package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/timbec/jobtracker/models"
)

type ListFilter struct {
	Decision string
	Outcome  string
	Source   string
	Limit    int
}

func InsertJob(db *sql.DB, j *models.Job) (int64, error) {
	res, err := db.Exec(`
		INSERT INTO jobs (title, company, source, external_id, url, location, description, date_posted, date_seen, last_seen, decision, decision_reason, outcome, notes, created_at, updated_at)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.Title, j.Company, j.Source, j.ExternalID, j.URL, j.Location, j.Description, j.DatePosted, j.DateSeen, j.LastSeen,
		j.Decision, j.DecisionReason, j.Outcome, j.Notes, j.CreatedAt, j.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert job: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert job id: %w", err)
	}
	return id, nil
}

func UpsertFetchedJob(db *sql.DB, j *models.Job) (bool, error) {
	tx, err := db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin fetched job upsert: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO jobs (
			title, company, source, external_id, url, location, description,
			date_posted, date_seen, last_seen, decision, outcome, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (source, external_id) DO NOTHING`,
		j.Title, j.Company, j.Source, j.ExternalID, j.URL, j.Location, j.Description,
		j.DatePosted, j.DateSeen, j.LastSeen, j.Decision, j.Outcome, j.CreatedAt, j.UpdatedAt,
	)
	if err != nil {
		return false, fmt.Errorf("insert fetched job: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check fetched job insert: %w", err)
	}
	if inserted == 0 {
		result, err = tx.Exec(`
			UPDATE jobs
			SET last_seen = ?, updated_at = ?, description = ?
			WHERE source = ? AND external_id = ?`,
			j.LastSeen, j.UpdatedAt, j.Description, j.Source, j.ExternalID,
		)
		if err != nil {
			return false, fmt.Errorf("update fetched job: %w", err)
		}
		updated, err := result.RowsAffected()
		if err != nil {
			return false, fmt.Errorf("check fetched job update: %w", err)
		}
		if updated == 0 {
			return false, fmt.Errorf("fetched job %q from %s disappeared during upsert", j.ExternalID, j.Source)
		}
	} else {
		j.ID, err = result.LastInsertId()
		if err != nil {
			return false, fmt.Errorf("get fetched job id: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit fetched job upsert: %w", err)
	}
	return inserted == 1, nil
}

func ListJobs(db *sql.DB, f ListFilter) ([]models.Job, error) {
	where := []string{}
	args := []any{}

	if f.Decision != "" {
		where = append(where, "decision = ?")
		args = append(args, f.Decision)
	}
	if f.Outcome != "" {
		where = append(where, "outcome = ?")
		args = append(args, f.Outcome)
	}
	if f.Source != "" {
		where = append(where, "source = ?")
		args = append(args, f.Source)
	}

	query := `SELECT id, title, company, source, COALESCE(external_id, ''), COALESCE(url, ''),
		COALESCE(location, ''), COALESCE(description, ''), COALESCE(date_posted, ''),
		date_seen, last_seen, decision, COALESCE(decision_reason, ''), COALESCE(outcome, 'pending'),
		COALESCE(notes, ''), created_at, updated_at FROM jobs`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY id DESC"

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	query += fmt.Sprintf(" LIMIT %d", limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	return scanJobs(rows)
}

func GetJob(db *sql.DB, id int64) (*models.Job, error) {
	row := db.QueryRow(`
		SELECT id, title, company, source, COALESCE(external_id, ''), COALESCE(url, ''),
		COALESCE(location, ''), COALESCE(description, ''), COALESCE(date_posted, ''),
		date_seen, last_seen, decision, COALESCE(decision_reason, ''), COALESCE(outcome, 'pending'),
		COALESCE(notes, ''), created_at, updated_at
		FROM jobs WHERE id = ?`, id)

	j := &models.Job{}
	err := row.Scan(
		&j.ID, &j.Title, &j.Company, &j.Source, &j.ExternalID, &j.URL,
		&j.Location, &j.Description, &j.DatePosted, &j.DateSeen, &j.LastSeen,
		&j.Decision, &j.DecisionReason, &j.Outcome, &j.Notes, &j.CreatedAt, &j.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("job #%d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get job: %w", err)
	}
	return j, nil
}

func UpdateJob(db *sql.DB, id int64, outcome, appendNotes, updatedAt string) error {
	res, err := db.Exec(`
		UPDATE jobs SET outcome = ?, notes = CASE WHEN notes IS NULL OR notes = '' THEN ? ELSE notes || char(10) || ? END, updated_at = ?
		WHERE id = ?`,
		outcome, appendNotes, appendNotes, updatedAt, id,
	)
	if err != nil {
		return fmt.Errorf("update job: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update job rows: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("job #%d not found", id)
	}
	return nil
}

func SearchJobs(db *sql.DB, term string) ([]models.Job, error) {
	like := "%" + term + "%"
	rows, err := db.Query(`
		SELECT id, title, company, source, COALESCE(external_id, ''), COALESCE(url, ''),
		COALESCE(location, ''), COALESCE(description, ''), COALESCE(date_posted, ''),
		date_seen, last_seen, decision, COALESCE(decision_reason, ''), COALESCE(outcome, 'pending'),
		COALESCE(notes, ''), created_at, updated_at
		FROM jobs
		WHERE title LIKE ? COLLATE NOCASE OR company LIKE ? COLLATE NOCASE
		OR notes LIKE ? COLLATE NOCASE OR description LIKE ? COLLATE NOCASE
		ORDER BY id DESC`,
		like, like, like, like,
	)
	if err != nil {
		return nil, fmt.Errorf("search jobs: %w", err)
	}
	defer rows.Close()

	return scanJobs(rows)
}

func AllJobs(db *sql.DB) ([]models.Job, error) {
	rows, err := db.Query(`
		SELECT id, title, company, source, COALESCE(external_id, ''), COALESCE(url, ''),
		COALESCE(location, ''), COALESCE(description, ''), COALESCE(date_posted, ''),
		date_seen, last_seen, decision, COALESCE(decision_reason, ''), COALESCE(outcome, 'pending'),
		COALESCE(notes, ''), created_at, updated_at
		FROM jobs ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("all jobs: %w", err)
	}
	defer rows.Close()
	return scanJobs(rows)
}

func scanJobs(rows *sql.Rows) ([]models.Job, error) {
	var jobs []models.Job
	for rows.Next() {
		var j models.Job
		if err := rows.Scan(
			&j.ID, &j.Title, &j.Company, &j.Source, &j.ExternalID, &j.URL,
			&j.Location, &j.Description, &j.DatePosted, &j.DateSeen, &j.LastSeen,
			&j.Decision, &j.DecisionReason, &j.Outcome, &j.Notes, &j.CreatedAt, &j.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return jobs, nil
}
