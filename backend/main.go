package main

import (
	"log"
	"net/http"
	"pd2/backend/api"
	"pd2/backend/data"

	"github.com/gin-gonic/gin"
)

func getPing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func main() {
	db, err := data.Open("app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	h := api.New(db)

	router := gin.Default()

	router.POST("/auth/register", h.Register)
	router.POST("/auth/login", h.Login)

	log.Fatal(router.Run(":8080"))
}
