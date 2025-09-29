package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"balrog-gate/internal/handlers"
	"balrog-gate/internal/ratelimiter"
	"balrog-gate/internal/redis"

	"github.com/gin-gonic/gin"
)

func main() {
	// Get configuration from environment
	redisURL := getEnv("REDIS_URL", "localhost:6379")
	port := getEnv("PORT", "8080")

	// Initialize Redis client
	redisClient, err := redis.NewClient(redisURL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize rate limiter
	limiter := ratelimiter.NewLimiter(redisClient)

	// Start existing workers for configured APIs
	ctx := context.Background()
	configs, err := limiter.GetRedisClient().GetAllAPIConfigs(ctx)
	if err != nil {
		log.Printf("Warning: Failed to load existing API configs: %v", err)
	} else {
		for _, config := range configs {
			if err := limiter.StartWorker(config.ID); err != nil {
				log.Printf("Warning: Failed to start worker for API %s: %v", config.ID, err)
			}
		}
	}

	// Initialize handlers
	apiHandler := handlers.NewAPIHandler(limiter)
	proxyHandler := handlers.NewProxyHandler(limiter)

	// Setup Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	router.GET("/health", apiHandler.HealthCheck)

	// API management endpoints
	api := router.Group("/api")
	{
		api.GET("/configs", apiHandler.GetAPIConfigs)
		api.POST("/configs", apiHandler.CreateAPIConfig)
		api.GET("/configs/:id", apiHandler.GetAPIConfig)
		api.PUT("/configs/:id", apiHandler.UpdateAPIConfig)
		api.DELETE("/configs/:id", apiHandler.DeleteAPIConfig)
		api.GET("/stats", apiHandler.GetStats)
	}

	// Proxy endpoints
	router.Any("/proxy", proxyHandler.ProxyRequest)

	// Start server
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on port %s", port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
