package api

import (
	"errors"
	"net/http"
	"pd2/backend/data"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type guessRequest struct {
	Guess string `json:"guess"`
}

// Tęsia aktyvų žaidimą arba pradeda naują
func (h *Handler) StartGame(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	game, err := h.db.ActiveGame(ctx, u.ID)
	if errors.Is(err, data.ErrNoActiveGame) {
		game, err = h.db.NewGame(ctx, u.ID)
	}
	if err != nil {
		respondError(c, err)
		return
	}

	guesses, err := h.db.Guesses(ctx, game.ID)
	if err != nil {
		respondError(c, err)
		return
	}

	resp := gin.H{
		"success":      true,
		"game_id":      game.ID,
		"word_length":  utf8.RuneCountInString(game.Word),
		"max_attempts": data.MaxAttempts,
		"guesses":      guesses,
	}
	if len(guesses) == data.MaxAttempts-1 {
		resp["definition"] = game.Definition
	}
	c.JSON(http.StatusOK, resp)
}

// Spėjimas aktyviame žaidime. Žodis grąžinamas tik pasibaigus žaidimui,
// o paaiškinimas - ir prieš paskutinį spėjimą.
func (h *Handler) SubmitGuess(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}

	var req guessRequest
	if !bindJSON(c, &req) {
		return
	}
	ctx := c.Request.Context()

	game, err := h.db.ActiveGame(ctx, u.ID)
	if err != nil {
		respondError(c, err)
		return
	}

	guess, status, err := h.db.SubmitGuess(ctx, u.ID, game.ID, req.Guess)
	if err != nil {
		respondError(c, err)
		return
	}

	resp := gin.H{"success": true, "guess": guess, "status": status}
	if status != "in_progress" {
		resp["word"] = game.Word
	}
	if status != "in_progress" || guess.AttemptNo == data.MaxAttempts-1 {
		resp["definition"] = game.Definition
	}
	c.JSON(http.StatusOK, resp)
}

// Savo žaidimai; administratorius su ?user=ID mato bet kurio vartotojo
func (h *Handler) ListGames(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	var q struct {
		User int64 `form:"user"`
		data.GameFilter
	}
	if !bindFilter(c, &q) {
		return
	}
	if q.User == 0 {
		q.User = u.ID
	}
	if q.User != u.ID && u.Role != "admin" {
		respondError(c, data.ErrNotFound)
		return
	}
	ctx := c.Request.Context()
	name, err := h.db.Username(ctx, q.User)
	if err != nil {
		respondError(c, err)
		return
	}
	games, err := h.db.ListGames(ctx, q.User, q.GameFilter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "username": name, "games": games})
}

// Svetimą žaidimą mato tik administratorius
func (h *Handler) GetGame(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	id, ok := paramID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	game, err := h.db.GameInfo(ctx, id)
	if err == nil && game.UserID != u.ID && u.Role != "admin" {
		err = data.ErrNotFound
	}
	if err != nil {
		respondError(c, err)
		return
	}
	guesses, err := h.db.Guesses(ctx, id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "own": game.UserID == u.ID, "game": game, "guesses": guesses})
}

func (h *Handler) Leaderboard(c *gin.Context) {
	rows, err := h.db.Leaderboard(c.Request.Context(), 100)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "rows": rows})
}
