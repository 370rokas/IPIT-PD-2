package api

import (
	"errors"
	"net/http"
	"pd2/backend/data"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type newUserRequest struct {
	authRequest
	Role string `json:"role" binding:"required,oneof=player admin"`
}

type roleRequest struct {
	Role string `json:"role" binding:"required,oneof=player admin"`
}

type wordRequest struct {
	Word string `json:"word" binding:"required"`
}

// Lygiai 5 lietuviškos raidės (tas pats kaip cleanWord admin.js)
var wordRe = regexp.MustCompile(`^[a-ząčęėįšųūž]{5}$`)

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"success": false, "message": msg})
}

// Paverčia DB klaidas į HTTP atsakymus
func adminError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, data.ErrNotFound):
		fail(c, http.StatusNotFound, "Not found")
	case errors.Is(err, data.ErrUsernameTaken):
		fail(c, http.StatusConflict, "Toks vartotojo vardas jau yra.")
	case errors.Is(err, data.ErrWordTaken):
		fail(c, http.StatusConflict, "Toks žodis jau yra.")
	case errors.Is(err, data.ErrWordInUse):
		fail(c, http.StatusConflict, "Žodis jau buvo žaistas, jo ištrinti negalima.")
	default:
		fail(c, http.StatusInternalServerError, "Internal error")
	}
}

// Rolė tikrinama DB, ne slapuke, kad pažemintas adminas iškart prarastų prieigą
func (h *Handler) RequireAdmin(c *gin.Context) {
	u, err := GetSession(c)
	if err != nil {
		fail(c, http.StatusUnauthorized, "Not logged in")
		return
	}
	role, err := h.db.Role(c.Request.Context(), u.ID)
	if err != nil || role != "admin" {
		fail(c, http.StatusForbidden, "Admins only")
		return
	}
	c.Set("adminID", u.ID)
}

func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "Invalid id")
		return 0, false
	}
	return id, true
}

// Neleidžiam adminui ištrinti ar pažeminti savęs (kitaip gali nelikti nė vieno admino)
func notSelf(c *gin.Context, id int64) bool {
	if id == c.GetInt64("adminID") {
		fail(c, http.StatusBadRequest, "Negalima keisti savo paskyros.")
		return false
	}
	return true
}

func (h *Handler) AdminListUsers(c *gin.Context) {
	users, err := h.db.ListUsers(c.Request.Context())
	if err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "users": users})
}

func (h *Handler) AdminCreateUser(c *gin.Context) {
	var req newUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "Vardas 3-32 simboliai, slaptažodis 8-72 simboliai.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		adminError(c, err)
		return
	}
	user, err := h.db.CreateUser(c.Request.Context(), strings.TrimSpace(req.Username), string(hash), req.Role)
	if err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "user": user})
}

func (h *Handler) AdminSetRole(c *gin.Context) {
	id, ok := paramID(c)
	if !ok || !notSelf(c, id) {
		return
	}
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "Invalid role")
		return
	}
	if err := h.db.SetRole(c.Request.Context(), id, req.Role); err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) AdminDeleteUser(c *gin.Context) {
	id, ok := paramID(c)
	if !ok || !notSelf(c, id) {
		return
	}
	if err := h.db.DeleteUser(c.Request.Context(), id); err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) AdminListWords(c *gin.Context) {
	words, err := h.db.ListWords(c.Request.Context())
	if err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "words": words})
}

func bindWord(c *gin.Context) (string, bool) {
	var req wordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "Invalid word")
		return "", false
	}
	word := strings.ToLower(strings.TrimSpace(req.Word))
	if !wordRe.MatchString(word) {
		fail(c, http.StatusBadRequest, "Žodyje galima naudoti tik raides; jis turi būti lygiai 5 raidžių.")
		return "", false
	}
	return word, true
}

func (h *Handler) AdminAddWord(c *gin.Context) {
	word, ok := bindWord(c)
	if !ok {
		return
	}
	w, err := h.db.AddWord(c.Request.Context(), word)
	if err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "word": w})
}

func (h *Handler) AdminUpdateWord(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	word, ok := bindWord(c)
	if !ok {
		return
	}
	if err := h.db.UpdateWord(c.Request.Context(), id, word); err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) AdminDeleteWord(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := h.db.DeleteWord(c.Request.Context(), id); err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
