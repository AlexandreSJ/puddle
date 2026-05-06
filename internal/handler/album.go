package handler

import (
	"net/http"

	"puddle/internal/model"
	"puddle/internal/store"

	"github.com/gin-gonic/gin"
)

// AlbumHandler handles album-related HTTP requests.
type AlbumHandler struct {
	store *store.AlbumStore
}

// NewAlbumHandler creates a new AlbumHandler with the given store.
func NewAlbumHandler(s *store.AlbumStore) *AlbumHandler {
	return &AlbumHandler{store: s}
}

// GetAllAlbums responds with the list of all albums as JSON.
func (h *AlbumHandler) GetAllAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, h.store.GetAll())
}

// GetAlbumByID responds with a single album by ID.
func (h *AlbumHandler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	album, ok := h.store.GetByID(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
		return
	}
	c.IndentedJSON(http.StatusOK, album)
}

// CreateAlbum creates a new album from the JSON body.
func (h *AlbumHandler) CreateAlbum(c *gin.Context) {
	var newAlbum model.Album
	if err := c.BindJSON(&newAlbum); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	album := h.store.Create(newAlbum)
	c.IndentedJSON(http.StatusCreated, album)
}

// DeleteAlbum removes an album by ID.
func (h *AlbumHandler) DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	if !h.store.Delete(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
