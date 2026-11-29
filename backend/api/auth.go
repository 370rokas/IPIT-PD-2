package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"pd2/backend/data"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordChangeRequest struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

const sessionCookie = "auth"

func sessionToken(c *gin.Context) string {
	token, _ := c.Cookie(sessionCookie)
	return token
}

// Slapuke tik atsitiktinis žetonas. maxAge < 0 slapuką ištrina.
func (h *Handler) setCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// Pradeda naują sesiją; ankstesnė šios naršyklės sesija panaikinama
func (h *Handler) startSession(c *gin.Context, u data.User) error {
	token, err := h.db.NewSession(c.Request.Context(), u.ID, sessionToken(c))
	if err != nil {
		return err
	}
	h.setCookie(c, token, int(data.SessionTTL.Seconds()))
	log.Printf("prisijungė vartotojas id=%d ip=%s", u.ID, c.ClientIP())
	return nil
}

// Prisijungęs vartotojas. Nepavykus pats išsiunčia klaidos atsakymą.
func (h *Handler) currentUser(c *gin.Context) (data.User, bool) {
	token := sessionToken(c)
	u, err := h.db.SessionUser(c.Request.Context(), token)
	if errors.Is(err, data.ErrNotFound) {
		if token != "" {
			h.setCookie(c, "", -1)
		}
		fail(c, http.StatusUnauthorized, "Neprisijungta.")
		return data.User{}, false
	}
	if err != nil {
		respondError(c, err)
		return data.User{}, false
	}
	return u, true
}

// Patikrina slaptažodį, ribodama bandymus. Nepavykus pati išsiunčia klaidos
// atsakymą; neteisingo slaptažodžio atsakymą nurodo wrong.
func (h *Handler) checkPassword(c *gin.Context, username, password string, wrong func()) (data.User, bool) {
	username = strings.TrimSpace(username)
	key := limiterKey(strings.ToLower(username), c.ClientIP())
	if wait := h.logins.take(key, time.Now()); wait > 0 {
		log.Printf("per daug prisijungimo bandymų ip=%s", c.ClientIP())
		c.Header("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		fail(c, http.StatusTooManyRequests,
			fmt.Sprintf("Per daug bandymų. Bandyk vėl po %d min.", int(wait.Minutes())+1))
		return data.User{}, false
	}

	u, err := h.db.CheckPassword(c.Request.Context(), username, password)
	if errors.Is(err, data.ErrInvalidLogin) {
		// Vardas nerašomas: per klaidą jame kartais įvedamas slaptažodis
		log.Printf("neteisingas slaptažodis ip=%s", c.ClientIP())
		wrong()
		return data.User{}, false
	}
	if err != nil {
		respondError(c, err)
		return data.User{}, false
	}
	h.logins.reset(key)
	return u.User, true
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (h *Handler) Register(c *gin.Context) {
	var req authRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	fields := fieldErrors{}
	fields.username(req.Username)
	fields.password(req.Password)
	if !fields.ok(c) {
		return
	}

	// 'admin' rezervuotas EnsureAdmin: kitaip užsiregistravęs juo vėliau taptų adminu
	if strings.EqualFold(req.Username, "admin") {
		respondError(c, data.ErrUsernameTaken)
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	user, err := h.db.CreateUser(c.Request.Context(), req.Username, hash, "player")
	if err != nil {
		respondError(c, err)
		return
	}
	if err := h.startSession(c, user.User); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "user": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req authRequest
	if !bindJSON(c, &req) {
		return
	}
	// Formatas čia netikrinamas, kad galėtų prisijungti ir senesnio formato vardai
	fields := fieldErrors{}
	if strings.TrimSpace(req.Username) == "" {
		fields["username"] = "Įvesk vartotojo vardą."
	}
	if req.Password == "" {
		fields["password"] = "Įvesk slaptažodį."
	}
	if !fields.ok(c) {
		return
	}

	user, ok := h.checkPassword(c, req.Username, req.Password, func() { respondError(c, data.ErrInvalidLogin) })
	if !ok {
		return
	}
	if err := h.startSession(c, user); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "user": user})
}

func (h *Handler) Logout(c *gin.Context) {
	if err := h.db.DeleteSession(c.Request.Context(), sessionToken(c)); err != nil {
		respondError(c, err)
		return
	}
	h.setCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Keičia savo slaptažodį. Visos sesijos užbaigiamos, šiai naršyklei sukuriama nauja.
func (h *Handler) ChangePassword(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	var req passwordChangeRequest
	if !bindJSON(c, &req) {
		return
	}
	fields := fieldErrors{}
	if req.Current == "" {
		fields["current"] = "Įvesk dabartinį slaptažodį."
	}
	fields.password(req.Password)
	if !fields.ok(c) {
		return
	}
	if _, ok := h.checkPassword(c, u.Name, req.Current, func() {
		fieldErrors{"current": "Neteisingas dabartinis slaptažodis."}.ok(c)
	}); !ok {
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := h.db.SetPassword(c.Request.Context(), u.ID, hash); err != nil {
		respondError(c, err)
		return
	}
	log.Printf("vartotojas id=%d pasikeitė slaptažodį", u.ID)
	if err := h.startSession(c, u); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Neprisijungusiam - user: null, o ne 401: svečiui tai ne klaida
func (h *Handler) WhoAmI(c *gin.Context) {
	token := sessionToken(c)
	u, err := h.db.SessionUser(c.Request.Context(), token)
	if errors.Is(err, data.ErrNotFound) {
		if token != "" {
			h.setCookie(c, "", -1)
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "user": nil})
		return
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "user": u})
}
