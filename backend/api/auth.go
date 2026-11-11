package api

import (
	"errors"
	"net/http"
	"pd2/backend/data"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type authRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

var ErrFailToGetSession = errors.New("fail to get session")

func getSession(c *gin.Context) (data.User, error) {
	session := sessions.Default(c)

	id := session.Get("id")
	name := session.Get("name")
	role := session.Get("role")

	if id == nil || name == nil || role == nil {
		return data.User{}, ErrFailToGetSession
	}

	return data.User{}, nil
}

func clearSession(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
}

func setSession(c *gin.Context, u *data.User) {
	session := sessions.Default(c)
	session.Set("id", u.ID)
	session.Set("name", u.Name)
	session.Set("role", u.Role)
	session.Save()
}

func (h *Handler) Register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid username or password"})
		return
	}

	ctx := c.Request.Context()

	taken, err := h.db.IsUsernameTaken(ctx, req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Internal error"})
		return
	}
	if taken {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": "Account with this username already exists"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Internal error"})
		return
	}

	user, err := h.db.CreateUser(ctx, req.Username, string(hash))
	if errors.Is(err, data.ErrUsernameTaken) {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Account with this username already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Internal error"})
		return
	}

	setSession(c, &user)

	c.JSON(http.StatusCreated, gin.H{"success": true, "user": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid username or password"})
		return
	}

	ctx := c.Request.Context()

	user, err := h.db.CheckPassword(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, data.ErrInvalidLogin) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Incorrect login"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Internal error"})
		}
		return
	}

	setSession(c, &user)

	c.JSON(http.StatusOK, gin.H{"success": true, "user": user})
}

func (h *Handler) Logout(c *gin.Context) {
	clearSession(c)
	c.JSON(http.StatusOK, gin.H{"success": true})
}
