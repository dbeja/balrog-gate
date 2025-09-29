package models

import (
	"time"
)

// APIConfig represents the configuration for a rate-limited API
type APIConfig struct {
	ID          string    `json:"id" redis:"id"`
	Name        string    `json:"name" redis:"name"`
	BaseURL     string    `json:"baseUrl" redis:"base_url"`
	RatePerSec  float64   `json:"ratePerSec" redis:"rate_per_sec"`
	RatePerMin  int       `json:"ratePerMin" redis:"rate_per_min"`
	CreatedAt   time.Time `json:"createdAt" redis:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" redis:"updated_at"`
}

// RateLimitStats represents current rate limiting statistics
type RateLimitStats struct {
	APIID           string    `json:"apiId"`
	LastRequest     time.Time `json:"lastRequest"`
	RequestsInQueue int       `json:"requestsInQueue"`
	AverageInterval float64   `json:"averageInterval"`
	CurrentRate     float64   `json:"currentRate"`
	IsThrottled     bool      `json:"isThrottled"`
}

// RequestQueue represents a queued request
type RequestQueue struct {
	ID        string    `json:"id"`
	APIID     string    `json:"apiId"`
	Path      string    `json:"path"`
	Method    string    `json:"method"`
	Headers   map[string]string `json:"headers"`
	Body      []byte    `json:"body"`
	QueuedAt  time.Time `json:"queuedAt"`
	Processed bool      `json:"processed"`
}
