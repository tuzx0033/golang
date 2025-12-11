package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	r := gin.Default()

	// Define a simple ping route
	r.GET("/ping", Pong)

	return r
}

func Pong(c *gin.Context) {
	// Return JSON response
	c.JSON(http.StatusOK, gin.H{
		"message": "pong...ping",
	})
}
