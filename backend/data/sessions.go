package data

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

const SessionTTL = 7 * 24 * time.Hour

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Sukuria naują sesiją vietoj senos (oldToken gali būti tuščias) ir grąžina jos žetoną.
// Kartu išvalomos pasibaigusios sesijos.
func (db *DB) NewSession(ctx context.Context, userID int64, oldToken string) (string, error) {
	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM sessions WHERE token_hash = ? OR expires_at <= datetime('now')", hashToken(oldToken),
	); err != nil {
		return "", err
	}

	token := rand.Text()
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)",
		hashToken(token), userID, time.Now().UTC().Add(SessionTTL).Format(sqliteTimeSyntax),
	); err != nil {
		return "", err
	}
	return token, tx.Commit()
}

// Galiojančios sesijos vartotojas arba ErrNotFound
func (db *DB) SessionUser(ctx context.Context, token string) (User, error) {
	var u User
	err := db.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.role
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > datetime('now')`,
		hashToken(token),
	).Scan(&u.ID, &u.Name, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (db *DB) DeleteSession(ctx context.Context, token string) error {
	_, err := db.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", hashToken(token))
	return err
}

// Pakeičia vartotoją ir toje pačioje transakcijoje užbaigia visas jo sesijas.
// query paskutinis parametras turi būti vartotojo id.
func (db *DB) updateAndEndSessions(ctx context.Context, query string, value string, userID int64) error {
	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := affected(tx.ExecContext(ctx, query, value, userID)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) SetRole(ctx context.Context, id int64, role string) error {
	return db.updateAndEndSessions(ctx, "UPDATE users SET role = ? WHERE id = ?", role, id)
}

func (db *DB) SetPassword(ctx context.Context, id int64, passwordHash string) error {
	return db.updateAndEndSessions(ctx, "UPDATE users SET password_hash = ? WHERE id = ?", passwordHash, id)
}
