package data

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxAttempts = 6

type Game struct {
	ID         int64  `json:"id"`
	Word       string `json:"-"` // niekada nesiunčiam atsakymo klientui
	Definition string `json:"-"` // siunčiam tik paskutiniam spėjimui ir pabaigoje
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
	AvgAttempts *float64 `json:"avg_attempts"` // nil jei nėra laimėtų žaidimų
}

type GameInfo struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Username   string     `json:"username"`
	Word       *string    `json:"word"` // nil, kol žaidimas nebaigtas
	Status     string     `json:"status"`
	Attempts   int        `json:"attempts"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// Tušti laukai nefiltruoja
type GameFilter struct {
	Word   string `form:"word" binding:"max=5"`
	Status string `form:"status" binding:"omitempty,oneof=won lost in_progress"`
	DateRange
}

var ErrRepeatGuess = errors.New("repeat guess")
var ErrNoActiveGame = errors.New("no active game")
var ErrNoWordsLeft = errors.New("no words left")
var ErrInvalidGuess = errors.New("invalid guess")

// Grąžina vartotojo aktyvų žaidimą arba ErrNoActiveGame
func (db *DB) ActiveGame(ctx context.Context, userID int64) (Game, error) {
	var g Game
	err := db.db.QueryRowContext(ctx, `
		SELECT g.id, w.word, w.definition
		FROM games g JOIN words w ON w.id = g.word_id
		WHERE g.user_id = ? AND g.status = 'in_progress'
		ORDER BY g.id DESC LIMIT 1`,
		userID,
	).Scan(&g.ID, &g.Word, &g.Definition)

	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNoActiveGame
	}
	return g, err
}

// Sukuria naują žaidimą su atsitiktiniu, dar nežaistu žodžiu
func (db *DB) NewGame(ctx context.Context, userID int64) (Game, error) {
	var g Game
	err := db.db.QueryRowContext(ctx, `
		INSERT INTO games (user_id, word_id)
		SELECT ?, id FROM words
		WHERE guess_only = 0 AND id NOT IN (SELECT word_id FROM games WHERE user_id = ?)
		ORDER BY random() LIMIT 1
		RETURNING id, (SELECT word FROM words WHERE id = word_id),
			(SELECT definition FROM words WHERE id = word_id)`,
		userID, userID,
	).Scan(&g.ID, &g.Word, &g.Definition)

	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNoWordsLeft
	}
	// Lygiagreti užklausa jau pradėjo žaidimą (one_active_game) - tęsiam jį
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return db.ActiveGame(ctx, userID)
	}
	return g, err
}

const gameInfoSQL = `
	SELECT g.id, g.user_id, u.username,
	       CASE WHEN g.status != 'in_progress' THEN w.word END,
	       g.status,
	       (SELECT COUNT(*) FROM guesses WHERE game_id = g.id),
	       g.started_at, g.finished_at
	FROM games g JOIN users u ON u.id = g.user_id JOIN words w ON w.id = g.word_id `

func scanGame(row interface{ Scan(...any) error }) (GameInfo, error) {
	var (
		g        GameInfo
		started  string
		finished sql.NullString
	)
	err := row.Scan(&g.ID, &g.UserID, &g.Username, &g.Word, &g.Status, &g.Attempts, &started, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return g, ErrNotFound
	}
	if err != nil {
		return g, err
	}
	if g.StartedAt, err = parseSQLTimestamp(started); err != nil {
		return g, err
	}
	if finished.Valid {
		t, err := parseSQLTimestamp(finished.String)
		if err != nil {
			return g, err
		}
		g.FinishedAt = &t
	}
	return g, nil
}

// Filtrą atitinkantys vartotojo žaidimai, naujausi viršuje.
// Vykstančio žaidimo žodis nefiltruojamas, kitaip paieška išduotų atsakymą.
func (db *DB) ListGames(ctx context.Context, userID int64, f GameFilter) ([]GameInfo, error) {
	rows, err := db.db.QueryContext(ctx, gameInfoSQL+`
		WHERE g.user_id = ?1
		  AND (?2 = '' OR (g.status != 'in_progress' AND instr(w.word, ?2) > 0))
		  AND (?3 = '' OR g.status = ?3)
		  AND (?4 = '' OR g.started_at >= ?4)
		  AND (?5 = '' OR g.started_at < ?5)
		ORDER BY g.id DESC`,
		userID, strings.ToLower(strings.TrimSpace(f.Word)), f.Status, filterTime(f.From), filterTime(f.To),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	games := []GameInfo{}
	for rows.Next() {
		g, err := scanGame(rows)
		if err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

func (db *DB) GameInfo(ctx context.Context, id int64) (GameInfo, error) {
	return scanGame(db.db.QueryRowContext(ctx, gameInfoSQL+"WHERE g.id = ?", id))
}

// Visi žaidimo spėjimai eilės tvarka
func (db *DB) Guesses(ctx context.Context, gameID int64) ([]Guess, error) {
	rows, err := db.db.QueryContext(ctx,
		`SELECT g.attempt_no, w.word, g.result
		FROM guesses g JOIN words w ON w.id = g.word_id
		WHERE g.game_id = ? ORDER BY g.attempt_no`,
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

// Įrašo spėjimą ir, jei reikia, užbaigia žaidimą.
// Grąžina spėjimą ir žaidimo būseną ('in_progress', 'won', 'lost').
func (db *DB) SubmitGuess(ctx context.Context, userID, gameID int64, guess string) (Guess, string, error) {
	guess = strings.ToLower(strings.TrimSpace(guess))

	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return Guess{}, "", err
	}
	defer tx.Rollback()

	// Žaidimas turi priklausyti vartotojui ir dar vykti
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

	// Spėjimas turi būti tikras žodis ir tokio pat ilgio
	if utf8.RuneCountInString(guess) != utf8.RuneCountInString(word) {
		return Guess{}, "", ErrInvalidGuess
	}
	var guessID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM words WHERE word = ?", guess).Scan(&guessID)
	if errors.Is(err, sql.ErrNoRows) && slices.Contains(guessWords, guess) {
		err = tx.QueryRowContext(ctx,
			"INSERT INTO words (word, guess_only) VALUES (?, 1) RETURNING id", guess,
		).Scan(&guessID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Guess{}, "", ErrInvalidGuess
	}
	if err != nil {
		return Guess{}, "", err
	}

	g := Guess{Guess: guess, Result: score(guess, word)}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO guesses (game_id, attempt_no, word_id, result)
		SELECT ?, COALESCE(MAX(attempt_no), 0) + 1, ?, ?
		FROM guesses WHERE game_id = ?
		RETURNING attempt_no`,
		gameID, guessID, g.Result, gameID,
	).Scan(&g.AttemptNo)
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: guesses.game_id, guesses.word_id") {
		return Guess{}, "", ErrRepeatGuess
	}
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

// Geriausi žaidėjai pagal laimėjimus, tada pagal vidutinį bandymų skaičių, tada pagal vardą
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
		ORDER BY wins DESC, avg_attempts ASC, u.username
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

// G - vieta teisinga, Y - raidė yra kitur, B - nėra.
// Dviejų praėjimų algoritmas, kad pasikartojančios raidės nebūtų skaičiuojamos per daug kartų.
// Abu žodžiai turi būti vienodo ilgio (runomis).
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
