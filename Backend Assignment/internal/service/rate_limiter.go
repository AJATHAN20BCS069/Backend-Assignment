package service

import (
	"rate-limiter/internal/model"
	"rate-limiter/internal/store"
	"sync"
	"time"
)

const (
	MaxRequests = 5
	WindowSize  = time.Minute
)

// RateLimiterService handles the logic for checking and updating rate limits.
type RateLimiterService struct {
	store store.UserStore
	mu    sync.Mutex // Protects the read-modify-write cycle
}

// NewRateLimiterService initializes a new RateLimiterService.
func NewRateLimiterService(s store.UserStore) *RateLimiterService {
	return &RateLimiterService{
		store: s,
	}
}

// IsAllowed checks if a request from a user is within the rate limit.
// Returns true if allowed, false otherwise, and the reset time.
func (s *RateLimiterService) IsAllowed(userID string) (bool, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	data, exists := s.store.GetUser(userID)

	if !exists || now.After(data.ResetTime) {
		// New window or first request
		newData := model.UserData{
			Count:     1,
			ResetTime: now.Add(WindowSize),
		}
		s.store.UpdateUser(userID, newData)
		return true, newData.ResetTime
	}

	if data.Count < MaxRequests {
		data.Count++
		s.store.UpdateUser(userID, *data)
		return true, data.ResetTime
	}

	return false, data.ResetTime
}

// GetStats returns request statistics for all users.
func (s *RateLimiterService) GetStats() []model.UserStats {
	return s.store.GetAllStats()
}
