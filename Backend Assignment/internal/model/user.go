package model

import "time"

// UserData stores the request count and the time when the window resets.
type UserData struct {
	Count     int       `json:"request_count"`
	ResetTime time.Time `json:"reset_time"`
}

// RequestBody represents the POST /request payload.
type RequestBody struct {
	UserID  string `json:"user_id" binding:"required"`
	Payload string `json:"payload"`
}

// StatsResponse represents the GET /stats response for a single user.
type UserStats struct {
	UserID string `json:"user_id"`
	UserData
}

// StatsResponse represents the entire response for GET /stats.
type StatsResponse struct {
	Users []UserStats `json:"users"`
}
