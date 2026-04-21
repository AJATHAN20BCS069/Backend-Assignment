package service

import (
	"rate-limiter/internal/store"
	"testing"
	"time"
)

func TestRateLimiterService_Scenarios(t *testing.T) {
	s := store.NewInMemoryStore()
	svc := NewRateLimiterService(s)
	userID := "test_user"

	// 1. Scenario: Burst of 5 requests
	for i := 1; i <= 5; i++ {
		allowed, _ := svc.IsAllowed(userID)
		if !allowed {
			t.Errorf("Request %d should have been allowed", i)
		}
	}

	// 6th request should be blocked
	allowed, _ := svc.IsAllowed(userID)
	if allowed {
		t.Error("Request 6 should have been blocked")
	}

	// 2. Scenario: Window Reset
	// We simulate time passing by manually updating the ResetTime in the store
	userData, _ := s.GetUser(userID)
	userData.ResetTime = time.Now().Add(-1 * time.Second) // Make it expired
	s.UpdateUser(userID, *userData)

	// Now it should be allowed again
	allowed, _ = svc.IsAllowed(userID)
	if !allowed {
		t.Error("Request should be allowed after window reset")
	}

	// 3. Scenario: Counter reset after window expiration
	data, _ := s.GetUser(userID)
	if data.Count != 1 {
		t.Errorf("Counter should have been reset to 1, got %d", data.Count)
	}
}

func TestRateLimiterService_Concurrency(t *testing.T) {
	s := store.NewInMemoryStore()
	svc := NewRateLimiterService(s)
	userID := "concurrent_user"

	const concurrentRequests = 20
	results := make(chan bool, concurrentRequests)

	for i := 0; i < concurrentRequests; i++ {
		go func() {
			allowed, _ := svc.IsAllowed(userID)
			results <- allowed
		}()
	}

	successCount := 0
	for i := 0; i < concurrentRequests; i++ {
		if <-results {
			successCount++
		}
	}

	if successCount != 5 {
		t.Errorf("Expected exactly 5 successful requests in a burst, got %d", successCount)
	}
}
