package db

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func Open() (*sql.DB, error) {
	path := os.Getenv("JOBTRACKER_DB")
	if path == "" {
		path = "./jobtracker.db"
	}

	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	database, err := sql.Open("sqlite3", path+separator+"_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := migrate(database); err != nil {
		database.Close()
		return nil, fmt.Errorf("migrate db: %w", err)
	}

	return database, nil
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS jobs (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			title           TEXT NOT NULL,
			company         TEXT NOT NULL,
			source          TEXT NOT NULL,
			external_id     TEXT,
			url             TEXT,
			location        TEXT,
			description     TEXT,
			date_posted     TEXT,
			date_seen       TEXT NOT NULL,
			last_seen       TEXT NOT NULL,
			decision        TEXT NOT NULL,
			decision_reason TEXT,
			outcome         TEXT DEFAULT 'pending',
			notes           TEXT,
			created_at      TEXT NOT NULL,
			updated_at      TEXT NOT NULL,
			UNIQUE (source, external_id)
		)
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS skills (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			name     TEXT NOT NULL UNIQUE,
			category TEXT
		);

		CREATE TABLE IF NOT EXISTS skill_aliases (
			alias    TEXT PRIMARY KEY COLLATE NOCASE,
			skill_id INTEGER NOT NULL REFERENCES skills(id)
		);

		CREATE TABLE IF NOT EXISTS job_skills (
			job_id   INTEGER NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
			skill_id INTEGER NOT NULL REFERENCES skills(id),
			required INTEGER NOT NULL DEFAULT 1,
			PRIMARY KEY (job_id, skill_id)
		);
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS job_skill_extractions (
			job_id INTEGER PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE
		);

		INSERT OR IGNORE INTO job_skill_extractions (job_id)
		SELECT DISTINCT job_id FROM job_skills;
	`)
	return err
}
