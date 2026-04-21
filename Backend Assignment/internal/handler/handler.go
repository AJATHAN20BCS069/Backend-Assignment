package handler

import (
	"net/http"
	"rate-limiter/internal/model"
	"rate-limiter/internal/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// LimiterHandler handles HTTP requests for the rate limiter.
type LimiterHandler struct {
	svc *service.RateLimiterService
}

// NewLimiterHandler initializes a new LimiterHandler.
func NewLimiterHandler(svc *service.RateLimiterService) *LimiterHandler {
	return &LimiterHandler{
		svc: svc,
	}
}

// PostRequest handles POST /request.
func (h *LimiterHandler) PostRequest(c *gin.Context) {
	var body model.RequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: user_id and payload are required"})
		return
	}

	allowed, resetTime := h.svc.IsAllowed(body.UserID)
	if !allowed {
		// Calculate seconds until reset
		retryAfter := int(time.Until(resetTime).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}

		c.Header("Retry-After", strconv.Itoa(retryAfter)) // Standard header
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":       "Rate limit exceeded. Maximum 5 requests per minute.",
			"retry_after": retryAfter, // Seconds remaining
			"reset_time":  resetTime.Format(http.TimeFormat),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Request processed successfully.",
		"user_id": body.UserID,
		"payload": body.Payload,
	})
}

// GetStats handles GET /stats.
func (h *LimiterHandler) GetStats(c *gin.Context) {
	stats := h.svc.GetStats()
	c.JSON(http.StatusOK, model.StatsResponse{Users: stats})
}
