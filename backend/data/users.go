package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sqliteTimeSyntax = "2006-01-02 15:04:05"

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"username"`
	Role string `json:"role"`
}

type FullUser struct {
	User
	CreatedAt time.Time `json:"created_at"`
}

var ErrUsernameTaken = errors.New("username taken")
var ErrInvalidLogin = errors.New("invalid login")

// Funckija suparsint SQLite timestamp'a i time.Time tipa
func parseSQLTimestamp(s string) (time.Time, error) {
	return time.ParseInLocation(sqliteTimeSyntax, s, time.UTC)
}

// Sukurti nauja user'i
func (db *DB) CreateUser(ctx context.Context, username, passwordHash, role string) (FullUser, error) {
	var (
		u       FullUser
		created string
	)

	err := db.db.QueryRowContext(ctx,
		"INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?) RETURNING id, username, created_at, role",
		username, passwordHash, role,
	).Scan(&u.ID, &u.Name, &created, &u.Role)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return FullUser{}, ErrUsernameTaken
		}
		return FullUser{}, err
	}

	// Atskirai suparsinam timestampa
	if u.CreatedAt, err = parseSQLTimestamp(created); err != nil {
		return FullUser{}, err
	}

	return u, nil
}

// Pacheckina ar teinsingas passwordas
func (db *DB) CheckPassword(ctx context.Context, username string, password string) (FullUser, error) {
	var (
		u       FullUser
		pwHash  string
		created string
	)

	err := db.db.QueryRowContext(ctx,
		"SELECT password_hash, id, username, created_at, role FROM users WHERE username = ?",
		username,
	).Scan(&pwHash, &u.ID, &u.Name, &created, &u.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return FullUser{}, ErrInvalidLogin
	}
	if err != nil {
		return FullUser{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pwHash), []byte(password)); err != nil {
		return FullUser{}, ErrInvalidLogin
	}

	if u.CreatedAt, err = parseSQLTimestamp(created); err != nil {
		return FullUser{}, err
	}

	return u, nil
}
