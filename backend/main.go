package main

import (
	"context"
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

	// Numatytoji 'admin' paskyra; slaptažodis atnaujinamas kiekvieną paleidimą
	if pw := os.Getenv("ADMIN_PASSWORD"); pw != "" {
		if err := db.EnsureAdmin(context.Background(), pw); err != nil {
			log.Fatal(err)
		}
	}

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

	admin := router.Group("/admin", h.RequireAdmin)
	admin.GET("/users", h.AdminListUsers)
	admin.POST("/users", h.AdminCreateUser)
	admin.PATCH("/users/:id", h.AdminSetRole)
	admin.DELETE("/users/:id", h.AdminDeleteUser)
	admin.GET("/words", h.AdminListWords)
	admin.POST("/words", h.AdminAddWord)
	admin.PATCH("/words/:id", h.AdminUpdateWord)
	admin.DELETE("/words/:id", h.AdminDeleteWord)

	log.Fatal(router.Run(":8080"))
}
