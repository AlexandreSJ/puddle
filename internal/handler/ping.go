package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Ping handles the GET /ping route.
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}
