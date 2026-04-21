package store

import (
	"rate-limiter/internal/model"
	"sync"
)

// UserStore defines the interface for interacting with user data.
type UserStore interface {
	GetUser(userID string) (*model.UserData, bool)
	UpdateUser(userID string, data model.UserData)
	GetAllStats() []model.UserStats
}

// InMemoryStore implements the UserStore interface using a map and a mutex.
type InMemoryStore struct {
	mu    sync.RWMutex
	users map[string]model.UserData
}

// NewInMemoryStore initializes a new InMemoryStore.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users: make(map[string]model.UserData),
	}
}

// GetUser retrieves user data from the store in a thread-safe manner.
func (s *InMemoryStore) GetUser(userID string) (*model.UserData, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, ok := s.users[userID]
	if !ok {
		return nil, false
	}
	return &data, true
}

// UpdateUser saves user data to the store in a thread-safe manner.
func (s *InMemoryStore) UpdateUser(userID string, data model.UserData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[userID] = data
}

// GetAllStats returns all user data stored in the map.
func (s *InMemoryStore) GetAllStats() []model.UserStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var stats []model.UserStats
	for userID, data := range s.users {
		stats = append(stats, model.UserStats{
			UserID:   userID,
			UserData: data,
		})
	}
	return stats
}
