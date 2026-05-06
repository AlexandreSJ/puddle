package router

import (
	"puddle/internal/handler"

	gindocs "github.com/MUKE-coder/gin-docs/gindocs"
	"github.com/gin-gonic/gin"
)

func SetupRouter(albumHandler *handler.AlbumHandler) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", handler.Ping)

		v1.GET("/albums", albumHandler.GetAllAlbums)
		v1.GET("/albums/:id", albumHandler.GetAlbumByID)
		v1.POST("/albums", albumHandler.CreateAlbum)
		v1.DELETE("/albums/:id", albumHandler.DeleteAlbum)
	}

	gindocs.Mount(r, nil, gindocs.Config{
		Title:       "Puddle API",
		Description: "REST API for the Puddle application",
		Version:     "1.0.0",
		UI:          gindocs.UISwagger,
		DevMode:     true,
		Servers: []gindocs.ServerInfo{
			{URL: "http://localhost:8081", Description: "Local development"},
		},
		Auth: gindocs.AuthConfig{
			Type: gindocs.AuthNone,
		},
	})

	return r
}
