// Package db opens the SQLite database and makes sure it's ready to use:
// tables created, plant catalog loaded, one garden in place.
package db

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, no C compiler needed
)

//go:embed schema.sql
var schema string

//go:embed plants.json
var plantsJSON []byte

type catalogEntry struct {
	Name        string `json:"name"`
	Family      string `json:"family"`
	FamilyLabel string `json:"family_label"`
}

// Open connects to the SQLite file at path, creating it if needed.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if err := initialize(conn); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func initialize(conn *sql.DB) error {
	if _, err := conn.Exec(schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}

	var plants []catalogEntry
	if err := json.Unmarshal(plantsJSON, &plants); err != nil {
		return fmt.Errorf("read plant catalog: %w", err)
	}
	for _, p := range plants {
		if _, err := conn.Exec(
			`INSERT OR IGNORE INTO plants (name, family, family_label) VALUES (?, ?, ?)`,
			p.Name, p.Family, p.FamilyLabel,
		); err != nil {
			return fmt.Errorf("load plant %q: %w", p.Name, err)
		}
	}

	var gardens int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM gardens`).Scan(&gardens); err != nil {
		return fmt.Errorf("count gardens: %w", err)
	}
	if gardens == 0 {
		if _, err := conn.Exec(`INSERT INTO gardens (name) VALUES ('My garden')`); err != nil {
			return fmt.Errorf("create garden: %w", err)
		}
	}
	return nil
}
