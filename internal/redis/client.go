package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"balrog-gate/internal/models"

	"github.com/go-redis/redis/v8"
)

type Client struct {
	rdb *redis.Client
}

func NewClient(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})

	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

// API Configuration methods
func (c *Client) SaveAPIConfig(ctx context.Context, config *models.APIConfig) error {
	key := fmt.Sprintf("api:config:%s", config.ID)
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal API config: %w", err)
	}

	return c.rdb.Set(ctx, key, data, 0).Err()
}

func (c *Client) GetAPIConfig(ctx context.Context, apiID string) (*models.APIConfig, error) {
	key := fmt.Sprintf("api:config:%s", apiID)
	data, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get API config: %w", err)
	}

	var config models.APIConfig
	if err := json.Unmarshal([]byte(data), &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal API config: %w", err)
	}

	return &config, nil
}

func (c *Client) GetAllAPIConfigs(ctx context.Context) ([]*models.APIConfig, error) {
	pattern := "api:config:*"
	keys, err := c.rdb.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get API config keys: %w", err)
	}

	var configs []*models.APIConfig
	for _, key := range keys {
		data, err := c.rdb.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var config models.APIConfig
		if err := json.Unmarshal([]byte(data), &config); err != nil {
			continue
		}

		configs = append(configs, &config)
	}

	return configs, nil
}

func (c *Client) DeleteAPIConfig(ctx context.Context, apiID string) error {
	key := fmt.Sprintf("api:config:%s", apiID)
	return c.rdb.Del(ctx, key).Err()
}

// Rate limiting methods
func (c *Client) GetLastRequestTime(ctx context.Context, apiID string) (time.Time, error) {
	key := fmt.Sprintf("api:last_request:%s", apiID)
	data, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}

	return time.Parse(time.RFC3339, data)
}

func (c *Client) SetLastRequestTime(ctx context.Context, apiID string, t time.Time) error {
	key := fmt.Sprintf("api:last_request:%s", apiID)
	return c.rdb.Set(ctx, key, t.Format(time.RFC3339), 24*time.Hour).Err()
}

func (c *Client) GetRequestCount(ctx context.Context, apiID string, window time.Duration) (int, error) {
	key := fmt.Sprintf("api:requests:%s", apiID)
	now := time.Now()
	cutoff := now.Add(-window)

	// Remove old entries
	c.rdb.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", cutoff.Unix()))

	// Count current requests
	count, err := c.rdb.ZCard(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func (c *Client) AddRequest(ctx context.Context, apiID string) error {
	key := fmt.Sprintf("api:requests:%s", apiID)
	now := time.Now()
	
	// Add current request with timestamp as score
	return c.rdb.ZAdd(ctx, key, &redis.Z{
		Score:  float64(now.Unix()),
		Member: now.Format(time.RFC3339Nano),
	}).Err()
}

func (c *Client) GetRequestHistory(ctx context.Context, apiID string, limit int) ([]time.Time, error) {
	key := fmt.Sprintf("api:requests:%s", apiID)
	
	// Get recent requests
	results, err := c.rdb.ZRevRangeByScore(ctx, key, &redis.ZRangeBy{
		Min:    "0",
		Max:    "+inf",
		Offset: 0,
		Count:  int64(limit),
	}).Result()
	
	if err != nil {
		return nil, err
	}

	var times []time.Time
	for _, result := range results {
		if t, err := time.Parse(time.RFC3339Nano, result); err == nil {
			times = append(times, t)
		}
	}

	return times, nil
}
