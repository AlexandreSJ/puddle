package store

import "puddle/internal/model"

// AlbumStore manages album data in memory.
type AlbumStore struct {
	albums []model.Album
}

// NewAlbumStore creates a store seeded with default data.
func NewAlbumStore() *AlbumStore {
	return &AlbumStore{
		albums: []model.Album{
			{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
			{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
			{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
		},
	}
}

// GetAll returns all albums.
func (s *AlbumStore) GetAll() []model.Album {
	return s.albums
}

// GetByID returns an album by its ID.
func (s *AlbumStore) GetByID(id string) (model.Album, bool) {
	for _, a := range s.albums {
		if a.ID == id {
			return a, true
		}
	}
	return model.Album{}, false
}

// Create adds a new album and returns it.
func (s *AlbumStore) Create(a model.Album) model.Album {
	s.albums = append(s.albums, a)
	return a
}

// Delete removes an album by ID. Returns true if found and removed.
func (s *AlbumStore) Delete(id string) bool {
	for i, a := range s.albums {
		if a.ID == id {
			s.albums = append(s.albums[:i], s.albums[i+1:]...)
			return true
		}
	}
	return false
}
