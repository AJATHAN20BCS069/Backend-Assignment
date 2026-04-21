package main

import (
	"log"
	"rate-limiter/internal/handler"
	"rate-limiter/internal/service"
	"rate-limiter/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize components
	userStore := store.NewInMemoryStore()
	limiterSvc := service.NewRateLimiterService(userStore)
	limiterHandler := handler.NewLimiterHandler(limiterSvc)

	// Setup Gin router
	router := gin.Default()

	// Register routes
	router.POST("/request", limiterHandler.PostRequest)
	router.GET("/stats", limiterHandler.GetStats)

	// Start server
	log.Println("Rate-Limited API Service (Go/Gin) starting on :8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("could not run server: %v", err)
	}
}
