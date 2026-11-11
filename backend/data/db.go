package data

import (
	"database/sql"
	_ "embed"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	db *sql.DB
}

//go:embed schema.sql
var schemaSQL string

// Atidaro SQLite duombazės failą
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite3", "database?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on")

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		log.Print("Could not ensure schema")
		log.Fatal(err)
	}

	return &DB{db: db}, nil
}

// Uždaro DB failą
func (s *DB) Close() error {
	return s.db.Close()
}
