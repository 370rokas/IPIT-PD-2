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

func GetSession(c *gin.Context) (data.User, error) {
	session := sessions.Default(c)

	id, ok1 := session.Get("id").(int64)
	name, ok2 := session.Get("name").(string)
	role, ok3 := session.Get("role").(string)

	if !ok1 || !ok2 || !ok3 {
		return data.User{}, ErrFailToGetSession
	}

	return data.User{ID: id, Name: name, Role: role}, nil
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

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Internal error"})
		return
	}

	user, err := h.db.CreateUser(ctx, req.Username, string(hash), "player")
	if errors.Is(err, data.ErrUsernameTaken) {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "Account with this username already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Internal error"})
		return
	}

	setSession(c, &user.User)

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

	setSession(c, &user.User)

	c.JSON(http.StatusOK, gin.H{"success": true, "user": user})
}

func (h *Handler) Logout(c *gin.Context) {
	clearSession(c)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *Handler) WhoAmI(c *gin.Context) {
	u, err := GetSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Not logged in"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "user": u})
}
