package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)

// SQL išraiška vardui palyginti neatsižvelgiant į raidžių dydį: lower() keičia tik a-z
// (tokia pati kaip users_username_key indekse schema.sql)
func nameKey(expr string) string {
	key := "lower(" + expr + ")"
	lower := []rune("ąčęėįšųūž")
	for i, upper := range []rune("ĄČĘĖĮŠŲŪŽ") {
		key = fmt.Sprintf("replace(%s, '%c', '%c')", key, upper, lower[i])
	}
	return key
}

// Paverčia SQLite laiko žymą į time.Time
func parseSQLTimestamp(s string) (time.Time, error) {
	return time.ParseInLocation(sqliteTimeSyntax, s, time.UTC)
}

// Sukuria naują vartotoją
func (db *DB) CreateUser(ctx context.Context, username, passwordHash, role string) (FullUser, error) {
	var (
		u       FullUser
		created string
	)

	err := db.db.QueryRowContext(ctx,
		"INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?) RETURNING id, username, created_at, role",
		strings.TrimSpace(username), passwordHash, role,
	).Scan(&u.ID, &u.Name, &created, &u.Role)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return FullUser{}, ErrUsernameTaken
		}
		return FullUser{}, err
	}

	if u.CreatedAt, err = parseSQLTimestamp(created); err != nil {
		return FullUser{}, err
	}

	return u, nil
}

func (db *DB) Username(ctx context.Context, id int64) (string, error) {
	var name string
	err := db.db.QueryRowContext(ctx, "SELECT username FROM users WHERE id = ?", id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// Patikrina prisijungimo duomenis
func (db *DB) CheckPassword(ctx context.Context, username string, password string) (FullUser, error) {
	var (
		u       FullUser
		pwHash  string
		created string
	)

	err := db.db.QueryRowContext(ctx,
		"SELECT password_hash, id, username, created_at, role FROM users WHERE "+nameKey("username")+" = "+nameKey("?"),
		strings.TrimSpace(username),
	).Scan(&pwHash, &u.ID, &u.Name, &created, &u.Role)

	if errors.Is(err, sql.ErrNoRows) {
		// Kad iš atsakymo trukmės nesimatytų, ar toks vartotojas yra
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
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
