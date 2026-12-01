package api

import (
	"fmt"
	"log"
	"net/http"
	"pd2/backend/data"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type newUserRequest struct {
	authRequest
	Role string `json:"role"`
}

type roleRequest struct {
	Role string `json:"role"`
}

type passwordRequest struct {
	Password string `json:"password"`
}

type usernameRequest struct {
	Username string `json:"username"`
}

type wordRequest struct {
	Word       string `json:"word"`
	Definition string `json:"definition"` // neprivalomas
}

// Praleidžia tik administratorius ir registruoja jų pakeitimus
func (h *Handler) RequireAdmin(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	if u.Role != "admin" {
		log.Printf("neleista prieiga: vartotojas id=%d %s %s", u.ID, c.Request.Method, c.Request.URL.Path)
		fail(c, http.StatusForbidden, "Prieiga tik administratoriams.")
		return
	}
	c.Set("adminID", u.ID)
	c.Next()

	if c.Request.Method != http.MethodGet {
		created := ""
		if id := c.GetInt64("createdID"); id != 0 {
			created = fmt.Sprintf(", sukurtas id=%d", id)
		}
		log.Printf("administratorius id=%d: %s %s -> %d%s",
			u.ID, c.Request.Method, c.Request.URL.Path, c.Writer.Status(), created)
	}
}

func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "Netinkamas ID.")
		return 0, false
	}
	return id, true
}

// Neleidžiam adminui ištrinti ar pažeminti savęs (kitaip gali nelikti nė vieno admino);
// savo slaptažodis keičiamas per /auth/password, nurodant dabartinį
func notSelf(c *gin.Context, id int64) bool {
	if id == c.GetInt64("adminID") {
		fail(c, http.StatusBadRequest, "Savo paskyros čia keisti negalima.")
		return false
	}
	return true
}

func (h *Handler) AdminListUsers(c *gin.Context) {
	var f data.UserFilter
	if !bindFilter(c, &f) {
		return
	}
	users, err := h.db.ListUsers(c.Request.Context(), f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "users": users})
}

func (h *Handler) AdminCreateUser(c *gin.Context) {
	var req newUserRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	fields := fieldErrors{}
	fields.username(req.Username)
	fields.password(req.Password)
	fields.role(req.Role)
	if !fields.ok(c) {
		return
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	user, err := h.db.CreateUser(c.Request.Context(), req.Username, hash, req.Role)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Set("createdID", user.ID)
	c.JSON(http.StatusCreated, gin.H{"success": true, "user": user})
}

func (h *Handler) AdminSetRole(c *gin.Context) {
	id, ok := paramID(c)
	if !ok || !notSelf(c, id) {
		return
	}
	var req roleRequest
	if !bindJSON(c, &req) {
		return
	}
	fields := fieldErrors{}
	fields.role(req.Role)
	if !fields.ok(c) {
		return
	}
	if err := h.db.SetRole(c.Request.Context(), id, req.Role); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) AdminSetPassword(c *gin.Context) {
	id, ok := paramID(c)
	if !ok || !notSelf(c, id) {
		return
	}
	var req passwordRequest
	if !bindJSON(c, &req) {
		return
	}
	fields := fieldErrors{}
	fields.password(req.Password)
	if !fields.ok(c) {
		return
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := h.db.SetPassword(c.Request.Context(), id, hash); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Sesijos paliekamos: jos susietos su vartotojo id, ne vardu
func (h *Handler) AdminRenameUser(c *gin.Context) {
	id, ok := paramID(c)
	if !ok || !notSelf(c, id) {
		return
	}
	var req usernameRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	fields := fieldErrors{}
	fields.username(req.Username)
	if !fields.ok(c) {
		return
	}
	// 'admin' rezervuotas EnsureAdmin (žr. Register): juo pervadintą paskyrą perkrovus
	// serverį perimtų ADMIN_PASSWORD, o pervadinus pačią 'admin' būtų sukurta dar viena
	if strings.EqualFold(req.Username, "admin") {
		respondError(c, data.ErrUsernameTaken)
		return
	}
	old, err := h.db.Username(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	if strings.EqualFold(old, "admin") {
		fieldErrors{"username": "Paskyros „admin“ pervadinti negalima."}.ok(c)
		return
	}
	if err := h.db.RenameUser(c.Request.Context(), id, req.Username); err != nil {
		respondError(c, err)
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
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) AdminListWords(c *gin.Context) {
	var f data.WordFilter
	if !bindFilter(c, &f) {
		return
	}
	words, err := h.db.ListWords(c.Request.Context(), f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "words": words})
}

func bindWord(c *gin.Context) (wordRequest, bool) {
	var req wordRequest
	if !bindJSON(c, &req) {
		return req, false
	}
	req.Word = strings.ToLower(strings.TrimSpace(req.Word))
	req.Definition = strings.TrimSpace(req.Definition)
	fields := fieldErrors{}
	if !wordRe.MatchString(req.Word) {
		fields["word"] = "Lygiai 5 raidės, be skaičių ir kitų ženklų."
	}
	if utf8.RuneCountInString(req.Definition) > 200 {
		fields["definition"] = "Daugiausiai 200 simbolių."
	}
	return req, fields.ok(c)
}

func (h *Handler) AdminAddWord(c *gin.Context) {
	req, ok := bindWord(c)
	if !ok {
		return
	}
	w, err := h.db.AddWord(c.Request.Context(), req.Word, req.Definition)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Set("createdID", w.ID)
	c.JSON(http.StatusCreated, gin.H{"success": true, "word": w})
}

func (h *Handler) AdminUpdateWord(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	req, ok := bindWord(c)
	if !ok {
		return
	}
	if err := h.db.UpdateWord(c.Request.Context(), id, req.Word, req.Definition); err != nil {
		respondError(c, err)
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
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
