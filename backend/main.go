package main

import (
	"log"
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
	if ok == false {
		log.Fatal("Coult not read COOKIE_SECRET_KEY env var.")
	}
	cookieStore := cookie.NewStore([]byte(cookieSignKey))

	h := api.New(db)

	router := gin.Default()
	router.Use(sessions.Sessions("auth", cookieStore))

	router.POST("/auth/register", h.Register)
	router.POST("/auth/login", h.Login)
	router.GET("/auth/logout", h.Logout)

	log.Fatal(router.Run(":8080"))
}
