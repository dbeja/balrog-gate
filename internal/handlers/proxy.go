package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"balrog-gate/internal/models"
	"balrog-gate/internal/ratelimiter"

	"github.com/gin-gonic/gin"
)

type ProxyHandler struct {
	limiter *ratelimiter.Limiter
	client  *http.Client
}

func NewProxyHandler(limiter *ratelimiter.Limiter) *ProxyHandler {
	return &ProxyHandler{
		limiter: limiter,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ProxyRequest handles proxying requests to any URL with optional rate limiting
func (h *ProxyHandler) ProxyRequest(c *gin.Context) {
	// Get target URL from query parameter
	targetURL := c.Query("url")
	if targetURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url parameter is required"})
		return
	}

	// Validate URL
	if !isValidURL(targetURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid URL format"})
		return
	}

	// Read request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	// Check if we have a rate limit configuration for this URL
	// Use the hostname as the API ID for rate limiting
	parsedURL, _ := url.Parse(targetURL)
	apiID := parsedURL.Host

	// Try to get existing configuration
	config, err := h.limiter.GetRedisClient().GetAPIConfig(c.Request.Context(), apiID)
	if err != nil {
		// If no config exists, create a default one with no rate limiting
		config = &models.APIConfig{
			ID:           apiID,
			Name:         "Dynamic API: " + apiID,
			BaseURL:      parsedURL.Scheme + "://" + parsedURL.Host,
			RatePerMin:   0, // No rate limiting by default
			RatePerSec:   0,
		}
		// Add debug header to show we're using default config
		c.Header("X-Rate-Limit-Default-Config", "true")
		c.Header("X-Rate-Limit-Error", err.Error())
	} else if config == nil {
		// Config not found
		config = &models.APIConfig{
			ID:           apiID,
			Name:         "Dynamic API: " + apiID,
			BaseURL:      parsedURL.Scheme + "://" + parsedURL.Host,
			RatePerMin:   0, // No rate limiting by default
			RatePerSec:   0,
		}
		c.Header("X-Rate-Limit-Config-Not-Found", "true")
	} else {
		// Add debug header to show we found existing config
		c.Header("X-Rate-Limit-Found-Config", "true")
	}

	// Process request with rate limiting
	h.processRequestWithRateLimit(c, config, targetURL, body)
}

// isValidURL validates if the provided string is a valid URL
func isValidURL(rawURL string) bool {
	_, err := url.ParseRequestURI(rawURL)
	return err == nil
}

// processRequestWithRateLimit processes requests with rate limiting
func (h *ProxyHandler) processRequestWithRateLimit(c *gin.Context, config *models.APIConfig, targetURL string, body []byte) {
	// Calculate delay based on rate limits
	delay := h.calculateDelay(c.Request.Context(), config)
	
	// Debug logging
	c.Header("X-Rate-Limit-Config-ID", config.ID)
	c.Header("X-Rate-Limit-Per-Min", fmt.Sprintf("%d", config.RatePerMin))
	c.Header("X-Rate-Limit-Per-Sec", fmt.Sprintf("%.2f", config.RatePerSec))
	c.Header("X-Rate-Limit-Delay", delay.String())
	
	if delay > 0 {
		// Log the delay for debugging
		time.Sleep(delay)
	}

	// Record the request
	h.limiter.GetRedisClient().SetLastRequestTime(c.Request.Context(), config.ID, time.Now())
	h.limiter.GetRedisClient().AddRequest(c.Request.Context(), config.ID)

	// Create request to target API
	proxyReq, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create proxy request"})
		return
	}

	// Copy headers (exclude some that shouldn't be forwarded)
	for key, values := range c.Request.Header {
		// Skip headers that should not be forwarded
		if key == "Host" || key == "Content-Length" {
			continue
		}
		if len(values) > 0 {
			proxyReq.Header.Set(key, values[0])
		}
	}

	// Make request to target API
	resp, err := h.client.Do(proxyReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach target API"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
}

// processRequestDirect processes requests directly without rate limiting
func (h *ProxyHandler) processRequestDirect(c *gin.Context, targetURL string, body []byte) {
	// Create request to target API
	proxyReq, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create proxy request"})
		return
	}

	// Copy headers (exclude some that shouldn't be forwarded)
	for key, values := range c.Request.Header {
		// Skip headers that should not be forwarded
		if key == "Host" || key == "Content-Length" {
			continue
		}
		if len(values) > 0 {
			proxyReq.Header.Set(key, values[0])
		}
	}

	// Make request to target API
	resp, err := h.client.Do(proxyReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach target API"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
}

func (h *ProxyHandler) processRequest(c *gin.Context, config *models.APIConfig, body []byte) {
	// Calculate delay based on rate limits
	delay := h.calculateDelay(c.Request.Context(), config)
	
	if delay > 0 {
		time.Sleep(delay)
	}

	// Record the request
	h.limiter.GetRedisClient().SetLastRequestTime(c.Request.Context(), config.ID, time.Now())
	h.limiter.GetRedisClient().AddRequest(c.Request.Context(), config.ID)

	// Build target URL
	targetURL := config.BaseURL + c.Param("path")
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	// Create request to target API
	proxyReq, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create proxy request"})
		return
	}

	// Copy headers
	for key, values := range c.Request.Header {
		if len(values) > 0 {
			proxyReq.Header.Set(key, values[0])
		}
	}

	// Make request to target API
	resp, err := h.client.Do(proxyReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach target API"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
}

func (h *ProxyHandler) calculateDelay(ctx context.Context, config *models.APIConfig) time.Duration {
	// If no rate limiting is configured, return 0
	if config.RatePerSec <= 0 && config.RatePerMin <= 0 {
		return 0
	}

	lastRequest, err := h.limiter.GetRedisClient().GetLastRequestTime(ctx, config.ID)
	if err != nil {
		return 0
	}

	if lastRequest.IsZero() {
		return 0
	}

	now := time.Now()
	timeSinceLastRequest := now.Sub(lastRequest)

	// Calculate minimum interval based on rate limits
	var minInterval time.Duration
	
	if config.RatePerSec > 0 {
		intervalPerSec := time.Second / time.Duration(config.RatePerSec)
		minInterval = intervalPerSec
	}
	
	if config.RatePerMin > 0 {
		intervalPerMin := time.Minute / time.Duration(config.RatePerMin)
		if minInterval == 0 || intervalPerMin < minInterval {
			minInterval = intervalPerMin
		}
	}

	if minInterval == 0 {
		return 0
	}

	if timeSinceLastRequest >= minInterval {
		return 0
	}

	return minInterval - timeSinceLastRequest
}
