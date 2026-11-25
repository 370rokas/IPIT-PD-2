package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type AdminUser struct {
	FullUser
	CompletedRounds int `json:"completed_rounds"`
}

type AdminWord struct {
	ID          int64  `json:"id"`
	Word        string `json:"word"`
	TimesSolved int    `json:"times_solved"`
}

var ErrNotFound = errors.New("not found")
var ErrWordTaken = errors.New("word taken")
var ErrWordInUse = errors.New("word in use")

// Rolė tiesiai iš DB (sesijos slapuke esanti rolė gali būti pasenusi)
func (db *DB) Role(ctx context.Context, id int64) (string, error) {
	var role string
	err := db.db.QueryRowContext(ctx, "SELECT role FROM users WHERE id = ?", id).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return role, err
}

// Paleidžiant serverį sukuria (arba atnaujina) 'admin' paskyrą su duotu slaptažodžiu
func (db *DB) EnsureAdmin(ctx context.Context, password string) error {
	if len(password) < 8 || len(password) > 72 {
		return errors.New("ADMIN_PASSWORD must be 8-72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.db.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, role) VALUES ('admin', ?, 'admin')
		ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash, role = 'admin'`,
		string(hash),
	)
	return err
}

// Visi vartotojai su laimėtų žaidimų skaičiumi
func (db *DB) ListUsers(ctx context.Context) ([]AdminUser, error) {
	rows, err := db.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.role, u.created_at, COUNT(g.id)
		FROM users u LEFT JOIN games g ON g.user_id = u.id AND g.status = 'won'
		GROUP BY u.id
		ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []AdminUser{}
	for rows.Next() {
		var (
			u       AdminUser
			created string
		)
		if err := rows.Scan(&u.ID, &u.Name, &u.Role, &created, &u.CompletedRounds); err != nil {
			return nil, err
		}
		if u.CreatedAt, err = parseSQLTimestamp(created); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Grąžina ErrNotFound, jei UPDATE/DELETE nepalietė nė vienos eilutės
func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (db *DB) SetRole(ctx context.Context, id int64, role string) error {
	return affected(db.db.ExecContext(ctx, "UPDATE users SET role = ? WHERE id = ?", role, id))
}

// Žaidimai ir spėjimai ištrinami kartu (ON DELETE CASCADE)
func (db *DB) DeleteUser(ctx context.Context, id int64) error {
	return affected(db.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id))
}

// Visi žodžiai su tuo, kiek kartų jie buvo atspėti
func (db *DB) ListWords(ctx context.Context) ([]AdminWord, error) {
	rows, err := db.db.QueryContext(ctx, `
		SELECT w.id, w.word, COUNT(g.id)
		FROM words w LEFT JOIN games g ON g.word_id = w.id AND g.status = 'won'
		GROUP BY w.id
		ORDER BY w.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	words := []AdminWord{}
	for rows.Next() {
		var w AdminWord
		if err := rows.Scan(&w.ID, &w.Word, &w.TimesSolved); err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, rows.Err()
}

func wordError(err error) error {
	switch {
	case err == nil:
		return nil
	case strings.Contains(err.Error(), "UNIQUE constraint failed"):
		return ErrWordTaken
	case strings.Contains(err.Error(), "FOREIGN KEY constraint failed"):
		return ErrWordInUse
	}
	return err
}

func (db *DB) AddWord(ctx context.Context, word string) (AdminWord, error) {
	w := AdminWord{Word: word}
	err := db.db.QueryRowContext(ctx, "INSERT INTO words (word) VALUES (?) RETURNING id", word).Scan(&w.ID)
	return w, wordError(err)
}

func (db *DB) UpdateWord(ctx context.Context, id int64, word string) error {
	return wordError(affected(db.db.ExecContext(ctx, "UPDATE words SET word = ? WHERE id = ?", word, id)))
}

// Žodžio, kuris jau buvo žaistas, ištrinti negalima (games.word_id FK)
func (db *DB) DeleteWord(ctx context.Context, id int64) error {
	return wordError(affected(db.db.ExecContext(ctx, "DELETE FROM words WHERE id = ?", id)))
}
