package repository

import (
	"database/sql"
	_ "embed"

	_ "github.com/mattn/go-sqlite3"
)

type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

var schemaSQL string

// OpenDB opens an in-memory SQLite database and creates all the tables we need. 
func OpenDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file::memory:?cache=shared&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(5)

	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, err
	}

	return db, nil
}
