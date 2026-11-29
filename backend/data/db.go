package data

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	db *sql.DB
}

//go:embed schema.sql
var schemaSQL string

// Atidaro SQLite duombazės failą
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_txlock=immediate")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if err := migrate(db, path); err != nil {
		db.Close()
		return nil, err
	}

	if err := seedWords(db); err != nil {
		db.Close()
		return nil, err
	}

	return &DB{db: db}, nil
}

//go:embed wordlist.txt
var wordlistTxt string

// Užpildo words lentelę iš wordlist.txt, jei ji tuščia
// (kad admino ištrinti žodžiai neatsirastų po perkrovimo)
func seedWords(db *sql.DB) error {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM words").Scan(&n); err != nil || n > 0 {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, w := range strings.Fields(wordlistTxt) {
		if _, err := tx.Exec("INSERT INTO words (word) VALUES (?) ON CONFLICT (word) DO NOTHING", strings.ToLower(w)); err != nil {
			return fmt.Errorf("wordlist.txt žodis %q: %w", w, err)
		}
	}
	return tx.Commit()
}

// Uždaro DB failą
func (db *DB) Close() error {
	return db.db.Close()
}
