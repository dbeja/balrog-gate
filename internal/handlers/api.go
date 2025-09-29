package handlers

import (
	"net/http"
	"time"

	"balrog-gate/internal/models"
	"balrog-gate/internal/ratelimiter"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type APIHandler struct {
	limiter *ratelimiter.Limiter
}

func NewAPIHandler(limiter *ratelimiter.Limiter) *APIHandler {
	return &APIHandler{limiter: limiter}
}

// CreateAPIConfig creates a new API configuration
func (h *APIHandler) CreateAPIConfig(c *gin.Context) {
	var config models.APIConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate ID if not provided
	if config.ID == "" {
		config.ID = uuid.New().String()
	}

	// Validate required fields
	if config.Name == "" || config.BaseURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and baseUrl are required"})
		return
	}

	// Validate rate limits
	if config.RatePerSec <= 0 && config.RatePerMin <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one rate limit must be specified"})
		return
	}

	// Set timestamps
	now := time.Now()
	config.CreatedAt = now
	config.UpdatedAt = now

	// Save to Redis
	ctx := c.Request.Context()
	if err := h.limiter.GetRedisClient().SaveAPIConfig(ctx, &config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save API config"})
		return
	}

	// Start worker for this API
	if err := h.limiter.StartWorker(config.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start worker"})
		return
	}

	c.JSON(http.StatusCreated, config)
}

// GetAPIConfigs retrieves all API configurations
func (h *APIHandler) GetAPIConfigs(c *gin.Context) {
	ctx := c.Request.Context()
	configs, err := h.limiter.GetRedisClient().GetAllAPIConfigs(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve API configs"})
		return
	}

	// Return empty array instead of nil
	if configs == nil {
		configs = []*models.APIConfig{}
	}

	c.JSON(http.StatusOK, configs)
}

// GetAPIConfig retrieves a specific API configuration
func (h *APIHandler) GetAPIConfig(c *gin.Context) {
	apiID := c.Param("id")
	ctx := c.Request.Context()
	
	config, err := h.limiter.GetRedisClient().GetAPIConfig(ctx, apiID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve API config"})
		return
	}

	if config == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API not found"})
		return
	}

	c.JSON(http.StatusOK, config)
}

// UpdateAPIConfig updates an existing API configuration
func (h *APIHandler) UpdateAPIConfig(c *gin.Context) {
	apiID := c.Param("id")
	ctx := c.Request.Context()

	// Get existing config
	existingConfig, err := h.limiter.GetRedisClient().GetAPIConfig(ctx, apiID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve API config"})
		return
	}

	if existingConfig == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API not found"})
		return
	}

	// Bind update data
	var updateData models.APIConfig
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if updateData.Name != "" {
		existingConfig.Name = updateData.Name
	}
	if updateData.BaseURL != "" {
		existingConfig.BaseURL = updateData.BaseURL
	}
	if updateData.RatePerSec > 0 {
		existingConfig.RatePerSec = updateData.RatePerSec
	}
	if updateData.RatePerMin > 0 {
		existingConfig.RatePerMin = updateData.RatePerMin
	}

	existingConfig.UpdatedAt = time.Now()

	// Save updated config
	if err := h.limiter.GetRedisClient().SaveAPIConfig(ctx, existingConfig); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update API config"})
		return
	}

	c.JSON(http.StatusOK, existingConfig)
}

// DeleteAPIConfig deletes an API configuration
func (h *APIHandler) DeleteAPIConfig(c *gin.Context) {
	apiID := c.Param("id")
	ctx := c.Request.Context()

	// Check if API exists
	config, err := h.limiter.GetRedisClient().GetAPIConfig(ctx, apiID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve API config"})
		return
	}

	if config == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API not found"})
		return
	}

	// Stop worker
	h.limiter.StopWorker(apiID)

	// Delete from Redis
	if err := h.limiter.GetRedisClient().DeleteAPIConfig(ctx, apiID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete API config"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API configuration deleted successfully"})
}

// GetStats retrieves rate limiting statistics
func (h *APIHandler) GetStats(c *gin.Context) {
	ctx := c.Request.Context()
	
	apiID := c.Query("apiId")
	if apiID != "" {
		// Get stats for specific API
		stats, err := h.limiter.GetStats(ctx, apiID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, stats)
		return
	}

	// Get stats for all APIs
	stats, err := h.limiter.GetAllStats(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve stats"})
		return
	}

	// Return empty object instead of nil
	if stats == nil {
		stats = make(map[string]*models.RateLimitStats)
	}

	c.JSON(http.StatusOK, stats)
}

// HealthCheck provides a simple health check endpoint
func (h *APIHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "balrog-gate",
	})
}
