package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func Open() (*sql.DB, error) {
	path := os.Getenv("JOBTRACKER_DB")
	if path == "" {
		path = "./jobtracker.db"
	}

	database, err := sql.Open("sqlite3", path)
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
			url             TEXT,
			date_posted     TEXT,
			date_seen       TEXT NOT NULL,
			decision        TEXT NOT NULL,
			decision_reason TEXT,
			outcome         TEXT DEFAULT 'pending',
			notes           TEXT,
			created_at      TEXT NOT NULL,
			updated_at      TEXT NOT NULL
		)
	`)
	return err
}
