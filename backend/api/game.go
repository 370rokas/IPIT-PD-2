package api

import (
	"errors"
	"net/http"
	"pd2/backend/data"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type guessRequest struct {
	Guess string `json:"guess" binding:"required,max=32"`
}

// Paverčia DB klaidas į HTTP atsakymus
func gameError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, data.ErrNoActiveGame):
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "No active game"})
	case errors.Is(err, data.ErrNoWordsLeft):
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "No words left"})
	case errors.Is(err, data.ErrInvalidGuess):
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Not a valid word"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Internal error"})
	}
}

// Tęsia aktyvų žaidimą arba pradeda naują
func (h *Handler) StartGame(c *gin.Context) {
	u, err := GetSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Not logged in"})
		return
	}
	ctx := c.Request.Context()

	game, err := h.db.ActiveGame(ctx, u.ID)
	if errors.Is(err, data.ErrNoActiveGame) {
		game, err = h.db.NewGame(ctx, u.ID)
	}
	if err != nil {
		gameError(c, err)
		return
	}

	guesses, err := h.db.Guesses(ctx, game.ID)
	if err != nil {
		gameError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"game_id":      game.ID,
		"word_length":  utf8.RuneCountInString(game.Word),
		"max_attempts": data.MaxAttempts,
		"guesses":      guesses,
	})
}

// Spėjimas aktyviame žaidime. Žodis grąžinamas tik pasibaigus žaidimui.
func (h *Handler) SubmitGuess(c *gin.Context) {
	u, err := GetSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Not logged in"})
		return
	}

	var req guessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid guess"})
		return
	}
	ctx := c.Request.Context()

	game, err := h.db.ActiveGame(ctx, u.ID)
	if err != nil {
		gameError(c, err)
		return
	}

	guess, status, err := h.db.SubmitGuess(ctx, u.ID, game.ID, req.Guess)
	if err != nil {
		gameError(c, err)
		return
	}

	resp := gin.H{"success": true, "guess": guess, "status": status}
	if status != "in_progress" {
		resp["word"] = game.Word
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Leaderboard(c *gin.Context) {
	rows, err := h.db.Leaderboard(c.Request.Context(), 10)
	if err != nil {
		gameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "rows": rows})
}
