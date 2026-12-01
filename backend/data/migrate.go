package data

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const schemaVersion = 2

// Senos (versija 0) lentelės pervadinamos, o jų duomenys perkeliami į naujas
const renameV0 = `
ALTER TABLE users RENAME TO old_users;
ALTER TABLE words RENAME TO old_words;
ALTER TABLE games RENAME TO old_games;
ALTER TABLE guesses RENAME TO old_guesses;`

// Spėti, bet vėliau ištrinti ar pakeisti žodžiai grąžinami į words,
// kad spėjimų istorija neprapultų. Pasikartojantys spėjimai tame pačiame žaidime
// sujungiami, o bandymai pernumeruojami.
const copyV0 = `
INSERT INTO users (id, username, password_hash, role, created_at)
	SELECT id, trim(username), password_hash, role, created_at FROM old_users;
INSERT INTO words (id, word) SELECT id, word FROM old_words;
INSERT INTO words (word)
	SELECT DISTINCT guess FROM old_guesses WHERE guess NOT IN (SELECT word FROM words);
INSERT INTO games (id, user_id, word_id, status, started_at, finished_at)
	SELECT id, user_id, word_id, status, started_at, finished_at FROM old_games;
INSERT INTO guesses (id, game_id, attempt_no, word_id, result, created_at)
	SELECT id, game_id, row_number() OVER (PARTITION BY game_id ORDER BY attempt_no),
		(SELECT id FROM words WHERE word = guess), result, created_at
	FROM old_guesses o
	WHERE NOT EXISTS (
		SELECT 1 FROM old_guesses p
		WHERE p.game_id = o.game_id AND p.guess = o.guess AND p.attempt_no < o.attempt_no
	);
DROP TABLE old_guesses;
DROP TABLE old_games;
DROP TABLE old_words;
DROP TABLE old_users;`

// 1 -> 2: žodžių paaiškinimai (užpildo seedWords)
const addDefinitionV1 = `ALTER TABLE words ADD COLUMN definition TEXT NOT NULL DEFAULT ''`

// Sukuria schemą arba perkelia seną DB į naują. Viskas vienoje transakcijoje:
// jei seni duomenys netenkina apribojimų, DB lieka nepakeista.
func migrate(db *sql.DB, path string) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	var old bool
	if err := db.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'users')",
	).Scan(&old); err != nil {
		return err
	}
	old = old && version == 0

	if old {
		backup := path + ".v0.bak"
		if _, err := os.Stat(backup); errors.Is(err, fs.ErrNotExist) {
			if _, err := db.Exec("VACUUM INTO ?", backup); err != nil {
				return fmt.Errorf("DB atsarginė kopija: %w", err)
			}
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	steps := []string{schemaSQL}
	if old {
		steps = []string{renameV0, schemaSQL, copyV0}
	} else if version == 1 {
		steps = []string{addDefinitionV1, schemaSQL}
	}
	for _, s := range append(steps, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)) {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("DB migracija: %w", err)
		}
	}
	return tx.Commit()
}
