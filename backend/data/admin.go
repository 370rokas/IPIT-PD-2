package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AdminUser struct {
	FullUser
	CompletedRounds int `json:"completed_rounds"`
}

type AdminWord struct {
	ID          int64  `json:"id"`
	Word        string `json:"word"`
	Definition  string `json:"definition"` // gali būti tuščias
	TimesSolved int    `json:"times_solved"`
}

// Nulinė reikšmė - riba nenurodyta
type DateRange struct {
	From time.Time `form:"from"` // imtinai, RFC3339
	To   time.Time `form:"to"`   // neimtinai, RFC3339
}

func (r DateRange) Valid() bool {
	return r.From.IsZero() || r.To.IsZero() || r.From.Before(r.To)
}

// Tušti laukai nefiltruoja
type UserFilter struct {
	Name string `form:"name" binding:"max=32"`
	Role string `form:"role" binding:"omitempty,oneof=player admin"`
	DateRange
}

type WordFilter struct {
	Word   string `form:"word" binding:"max=5"`
	Solved string `form:"solved" binding:"omitempty,oneof=yes no"`
}

var ErrNotFound = errors.New("not found")
var ErrWordTaken = errors.New("word taken")
var ErrWordInUse = errors.New("word in use")

// Paleidžiant serverį sukuria (arba atnaujina) 'admin' paskyrą su duotu slaptažodžiu
func (db *DB) EnsureAdmin(ctx context.Context, password string) error {
	if len(password) < 8 || len(password) > 72 {
		return errors.New("ADMIN_PASSWORD turi būti 8-72 baitų")
	}
	u, err := db.CheckPassword(ctx, "admin", password)
	if err == nil && u.Role == "admin" {
		return nil // nepasikeitė, sesijų nutraukti nereikia
	}
	if err != nil && !errors.Is(err, ErrInvalidLogin) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var id int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO users (username, password_hash, role) VALUES ('admin', ?, 'admin')
		ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash, role = 'admin'
		RETURNING id`,
		string(hash),
	).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func filterTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(sqliteTimeSyntax)
}

// Filtrą atitinkantys vartotojai su laimėtų žaidimų skaičiumi
func (db *DB) ListUsers(ctx context.Context, f UserFilter) ([]AdminUser, error) {
	rows, err := db.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.role, u.created_at, COUNT(g.id)
		FROM users u LEFT JOIN games g ON g.user_id = u.id AND g.status = 'won'
		WHERE instr(`+nameKey("u.username")+`, `+nameKey("?1")+`) > 0
		  AND (?2 = '' OR u.role = ?2)
		  AND (?3 = '' OR u.created_at >= ?3)
		  AND (?4 = '' OR u.created_at < ?4)
		GROUP BY u.id
		ORDER BY u.id`,
		strings.TrimSpace(f.Name), f.Role, filterTime(f.From), filterTime(f.To),
	)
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

func (db *DB) RenameUser(ctx context.Context, id int64, username string) error {
	err := affected(db.db.ExecContext(ctx, "UPDATE users SET username = ? WHERE id = ?", username, id))
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrUsernameTaken
	}
	return err
}

// Žaidimai ir spėjimai ištrinami kartu (ON DELETE CASCADE)
func (db *DB) DeleteUser(ctx context.Context, id int64) error {
	return affected(db.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id))
}

// Filtrą atitinkantys galimi atsakymai (be tik spėjamų žodžių) su tuo, kiek kartų jie buvo atspėti
func (db *DB) ListWords(ctx context.Context, f WordFilter) ([]AdminWord, error) {
	rows, err := db.db.QueryContext(ctx, `
		SELECT w.id, w.word, w.definition, COUNT(g.id)
		FROM words w LEFT JOIN games g ON g.word_id = w.id AND g.status = 'won'
		WHERE w.guess_only = 0 AND instr(w.word, ?1) > 0
		GROUP BY w.id
		HAVING ?2 = '' OR (?2 = 'yes') = (COUNT(g.id) > 0)
		ORDER BY w.id`,
		strings.ToLower(strings.TrimSpace(f.Word)), f.Solved,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	words := []AdminWord{}
	for rows.Next() {
		var w AdminWord
		if err := rows.Scan(&w.ID, &w.Word, &w.Definition, &w.TimesSolved); err != nil {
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
	case err.Error() == "word in use": // words_in_use trigeris
		return ErrWordInUse
	}
	return err
}

// Jau spėtas guess_only žodis paverčiamas galimu atsakymu
func (db *DB) AddWord(ctx context.Context, word, definition string) (AdminWord, error) {
	w := AdminWord{Word: word, Definition: definition}
	err := db.db.QueryRowContext(ctx,
		`INSERT INTO words (word, definition) VALUES (?, ?)
		ON CONFLICT (word) DO UPDATE SET definition = excluded.definition, guess_only = 0 WHERE guess_only = 1
		RETURNING id`, word, definition,
	).Scan(&w.ID)
	if errors.Is(err, sql.ErrNoRows) { // žodis jau yra ir nėra guess_only
		return w, ErrWordTaken
	}
	return w, wordError(err)
}

// Panaudoto žodžio keisti negalima (words_in_use trigeris), tik jo paaiškinimą
func (db *DB) UpdateWord(ctx context.Context, id int64, word, definition string) error {
	return wordError(affected(db.db.ExecContext(ctx,
		"UPDATE words SET word = ?, definition = ? WHERE id = ?", word, definition, id,
	)))
}

// Žaisto ar spėto žodžio ištrinti negalima (games.word_id ir guesses.word_id FK)
func (db *DB) DeleteWord(ctx context.Context, id int64) error {
	return wordError(affected(db.db.ExecContext(ctx, "DELETE FROM words WHERE id = ?", id)))
}
