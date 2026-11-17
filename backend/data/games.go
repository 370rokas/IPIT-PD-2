package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

const MaxAttempts = 6

type Game struct {
	ID   int64  `json:"id"`
	Word string `json:"-"` // niekada nesiunciam atsakymo klientui
}

type Guess struct {
	AttemptNo int    `json:"attempt_no"`
	Guess     string `json:"guess"`
	Result    string `json:"result"` // pvz 'GYBBG'
}

type LeaderboardRow struct {
	Username    string   `json:"username"`
	Wins        int      `json:"wins"`
	Played      int      `json:"played"`
	AvgAttempts *float64 `json:"avg_attempts"` // nil jei nera laimetu zaidimu
}

var ErrNoActiveGame = errors.New("no active game")
var ErrNoWordsLeft = errors.New("no words left")
var ErrInvalidGuess = errors.New("invalid guess")

// Grazina vartotojo aktyvu zaidima arba ErrNoActiveGame
func (db *DB) ActiveGame(ctx context.Context, userID int64) (Game, error) {
	var g Game
	err := db.db.QueryRowContext(ctx, `
		SELECT g.id, w.word
		FROM games g JOIN words w ON w.id = g.word_id
		WHERE g.user_id = ? AND g.status = 'in_progress'
		ORDER BY g.id DESC LIMIT 1`,
		userID,
	).Scan(&g.ID, &g.Word)

	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNoActiveGame
	}
	return g, err
}

// Sukuria nauja zaidima su atsitiktiniu, dar nezaistu zodziu
func (db *DB) NewGame(ctx context.Context, userID int64) (Game, error) {
	var g Game
	err := db.db.QueryRowContext(ctx, `
		INSERT INTO games (user_id, word_id)
		SELECT ?, id FROM words
		WHERE id NOT IN (SELECT word_id FROM games WHERE user_id = ?)
		ORDER BY random() LIMIT 1
		RETURNING id, (SELECT word FROM words WHERE id = word_id)`,
		userID, userID,
	).Scan(&g.ID, &g.Word)

	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNoWordsLeft
	}
	return g, err
}

// Visi zaidimo spejimai eiles tvarka
func (db *DB) Guesses(ctx context.Context, gameID int64) ([]Guess, error) {
	rows, err := db.db.QueryContext(ctx,
		"SELECT attempt_no, guess, result FROM guesses WHERE game_id = ? ORDER BY attempt_no",
		gameID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	guesses := []Guess{}
	for rows.Next() {
		var g Guess
		if err := rows.Scan(&g.AttemptNo, &g.Guess, &g.Result); err != nil {
			return nil, err
		}
		guesses = append(guesses, g)
	}
	return guesses, rows.Err()
}

// Iraso spejima ir, jei reikia, uzbaigia zaidima.
// Grazina spejima ir zaidimo statusa ('in_progress', 'won', 'lost').
func (db *DB) SubmitGuess(ctx context.Context, userID, gameID int64, guess string) (Guess, string, error) {
	guess = strings.ToLower(strings.TrimSpace(guess))

	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return Guess{}, "", err
	}
	defer tx.Rollback()

	// Zaidimas turi priklausyt vartotojui ir dar vykti
	var word string
	err = tx.QueryRowContext(ctx, `
		SELECT w.word FROM games g JOIN words w ON w.id = g.word_id
		WHERE g.id = ? AND g.user_id = ? AND g.status = 'in_progress'`,
		gameID, userID,
	).Scan(&word)
	if errors.Is(err, sql.ErrNoRows) {
		return Guess{}, "", ErrNoActiveGame
	}
	if err != nil {
		return Guess{}, "", err
	}

	// Spejimas turi buti tikras zodis ir tokio pat ilgio
	if utf8.RuneCountInString(guess) != utf8.RuneCountInString(word) {
		return Guess{}, "", ErrInvalidGuess
	}
	var exists int
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM words WHERE word = ?", guess).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return Guess{}, "", ErrInvalidGuess
	}
	if err != nil {
		return Guess{}, "", err
	}

	g := Guess{Guess: guess, Result: score(guess, word)}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO guesses (game_id, attempt_no, guess, result)
		SELECT ?, COALESCE(MAX(attempt_no), 0) + 1, ?, ?
		FROM guesses WHERE game_id = ?
		RETURNING attempt_no`,
		gameID, guess, g.Result, gameID,
	).Scan(&g.AttemptNo)
	if err != nil {
		return Guess{}, "", err
	}

	status := "in_progress"
	if g.Result == strings.Repeat("G", len(g.Result)) {
		status = "won"
	} else if g.AttemptNo == MaxAttempts {
		status = "lost"
	}

	if status != "in_progress" {
		_, err = tx.ExecContext(ctx,
			"UPDATE games SET status = ?, finished_at = datetime('now') WHERE id = ? AND status = 'in_progress'",
			status, gameID,
		)
		if err != nil {
			return Guess{}, "", err
		}
	}

	return g, status, tx.Commit()
}

// Top zaidejai pagal laimejimus, tada pagal vidutini bandymu skaiciu
func (db *DB) Leaderboard(ctx context.Context, limit int) ([]LeaderboardRow, error) {
	rows, err := db.db.QueryContext(ctx, `
		SELECT u.username,
		       SUM(g.status = 'won') AS wins,
		       COUNT(*) AS played,
		       ROUND(AVG(CASE WHEN g.status = 'won'
		             THEN (SELECT MAX(attempt_no) FROM guesses WHERE game_id = g.id) END), 2) AS avg_attempts
		FROM games g JOIN users u ON u.id = g.user_id
		WHERE g.status != 'in_progress'
		GROUP BY u.id
		ORDER BY wins DESC, avg_attempts ASC
		LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	board := []LeaderboardRow{}
	for rows.Next() {
		var r LeaderboardRow
		if err := rows.Scan(&r.Username, &r.Wins, &r.Played, &r.AvgAttempts); err != nil {
			return nil, err
		}
		board = append(board, r)
	}
	return board, rows.Err()
}

// G - vieta teisinga, Y - raide yra kitur, B - nera.
// Dvieju praeju algoritmas, kad pasikartojancios raides nebutu skaiciuojamos per daug kartu.
// Abu zodziai turi buti vienodo ilgio (runomis).
func score(guess, word string) string {
	g, w := []rune(guess), []rune(word)
	res := []byte(strings.Repeat("B", len(g)))
	left := map[rune]int{}

	for i := range g {
		if g[i] == w[i] {
			res[i] = 'G'
		} else {
			left[w[i]]++
		}
	}
	for i := range g {
		if res[i] != 'G' && left[g[i]] > 0 {
			res[i] = 'Y'
			left[g[i]]--
		}
	}
	return string(res)
}
