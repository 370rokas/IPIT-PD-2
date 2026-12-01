package api

import (
	"fmt"
	"log"
	"net/http"
	"pd2/backend/data"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db           *data.DB
	cookieSecure bool
	logins       *limiter
}

func NewRouter(db *data.DB, cookieSecure bool) *gin.Engine {
	h := &Handler{db: db, cookieSecure: cookieSecure, logins: newLimiter()}

	router := gin.New()
	router.Use(
		gin.Logger(),
		// Stack trace lieka serverio žurnale, klientas gauna tik bendrą pranešimą.
		// nil: pats gin nerašo, nes jo žurnale atsidurtų ir sesijos slapukas.
		gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, v any) {
			respondError(c, fmt.Errorf("panic: %v\n%s", v, debug.Stack()))
		}),
		limitBody,
		rejectCrossOrigin,
	)
	router.HandleMethodNotAllowed = true
	router.NoMethod(func(c *gin.Context) { fail(c, http.StatusMethodNotAllowed, "Toks veiksmas šiuo adresu negalimas.") })
	router.NoRoute(func(c *gin.Context) { fail(c, http.StatusNotFound, "Adresas nerastas.") })

	router.POST("/auth/register", h.Register)
	router.POST("/auth/login", h.Login)
	router.POST("/auth/logout", h.Logout)
	router.POST("/auth/password", h.ChangePassword)
	router.GET("/auth/me", h.WhoAmI)

	router.POST("/game", h.StartGame)
	router.POST("/game/guess", h.SubmitGuess)
	router.GET("/games", h.ListGames)
	router.GET("/games/:id", h.GetGame)
	router.GET("/leaderboard", h.Leaderboard)

	admin := router.Group("/admin", h.RequireAdmin)
	admin.GET("/users", h.AdminListUsers)
	admin.POST("/users", h.AdminCreateUser)
	admin.PATCH("/users/:id", h.AdminSetRole)
	admin.PUT("/users/:id/password", h.AdminSetPassword)
	admin.PUT("/users/:id/username", h.AdminRenameUser)
	admin.DELETE("/users/:id", h.AdminDeleteUser)
	admin.GET("/words", h.AdminListWords)
	admin.POST("/words", h.AdminAddWord)
	admin.PATCH("/words/:id", h.AdminUpdateWord)
	admin.DELETE("/words/:id", h.AdminDeleteWord)

	return router
}

var crossOrigin = http.NewCrossOriginProtection()

// CSRF apsauga: būseną keičiančios užklausos iš kitų svetainių atmetamos
func rejectCrossOrigin(c *gin.Context) {
	if err := crossOrigin.Check(c.Request); err != nil {
		log.Printf("atmesta %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		fail(c, http.StatusForbidden, "Užklausa iš kitos svetainės atmesta.")
	}
}
