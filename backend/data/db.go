package data

import (
	"database/sql"
	_ "embed"
	"encoding/csv"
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

//go:embed wordlist.csv
var wordlistCSV string

//go:embed guesses.txt
var guessesTXT string

// Papildomi žodžiai, kuriuos galima tik spėti (daugiausia linksnių ir veiksmažodžių
// formos). Į words įrašomi tik panaudoti, kad nereikėtų laikyti visų 23 tūkst.
var guessWords = strings.Fields(guessesTXT)

// Užpildo words lentelę iš wordlist.csv, jei ji tuščia (kad admino ištrinti
// žodžiai neatsirastų po perkrovimo). Senos DB žodžiams vieną kartą prideda
// paaiškinimus; kai jų jau yra, admino pakeitimai nebeliečiami.
func seedWords(db *sql.DB) error {
	var n, defined int
	if err := db.QueryRow(
		"SELECT COUNT(*), COUNT(nullif(definition, '')) FROM words",
	).Scan(&n, &defined); err != nil || defined > 0 {
		return err
	}
	rows, err := csv.NewReader(strings.NewReader(wordlistCSV)).ReadAll()
	if err != nil {
		return fmt.Errorf("wordlist.csv: %w", err)
	}

	query := "INSERT INTO words (word, definition) VALUES (?1, ?2) ON CONFLICT (word) DO NOTHING"
	if n > 0 {
		query = "UPDATE words SET definition = ?2 WHERE word = ?1"
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, r := range rows[1:] { // pirma eilutė - antraštė
		if _, err := tx.Exec(query, r[0], r[1]); err != nil {
			return fmt.Errorf("wordlist.csv žodis %q: %w", r[0], err)
		}
	}
	return tx.Commit()
}

// Uždaro DB failą
func (db *DB) Close() error {
	return db.db.Close()
}
