package main

import (
	"log"
	"net/http"
	"os"
	"pd2/backend/api"
	"pd2/backend/data"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := data.Open("app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	cookieSignKey, ok := os.LookupEnv("COOKIE_SECRET_KEY")
	if !ok {
		log.Fatal("Coult not read COOKIE_SECRET_KEY env var.")
	}

	cookieStore := cookie.NewStore([]byte(cookieSignKey))
	cookieStore.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // Sesijos galioja 7 dienas
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	h := api.New(db)

	router := gin.Default()
	router.Use(sessions.Sessions("auth", cookieStore))

	router.POST("/auth/register", h.Register)
	router.POST("/auth/login", h.Login)
	router.POST("/auth/logout", h.Logout)
	router.GET("/auth/me", h.WhoAmI)

	router.POST("/game", h.StartGame)
	router.POST("/game/guess", h.SubmitGuess)
	router.GET("/leaderboard", h.Leaderboard)

	log.Fatal(router.Run(":8080"))
}
