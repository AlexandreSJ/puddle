package main

import (
	"log"
	"puddle/internal/handler"
	"puddle/internal/router"
	"puddle/internal/store"
)

func main() {
	// Initialize store (data layer)
	albumStore := store.NewAlbumStore()

	// Initialize handlers (presentation layer) with injected dependencies
	albumHandler := handler.NewAlbumHandler(albumStore)

	// Setup router and start server
	r := router.SetupRouter(albumHandler)

	if err := r.Run(":8081"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
