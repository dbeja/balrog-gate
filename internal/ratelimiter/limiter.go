package ratelimiter

import (
	"context"
	"fmt"
	"sync"
	"time"

	"balrog-gate/internal/models"
	"balrog-gate/internal/redis"
)

type Limiter struct {
	redisClient *redis.Client
	queues      map[string]chan *models.RequestQueue
	queuesMutex sync.RWMutex
	workers     map[string]*Worker
	workersMutex sync.RWMutex
}

type Worker struct {
	APIID     string
	Queue     chan *models.RequestQueue
	Quit      chan bool
	IsRunning bool
	Mutex     sync.Mutex
}

func NewLimiter(redisClient *redis.Client) *Limiter {
	return &Limiter{
		redisClient: redisClient,
		queues:      make(map[string]chan *models.RequestQueue),
		workers:     make(map[string]*Worker),
	}
}

func (l *Limiter) StartWorker(apiID string) error {
	l.workersMutex.Lock()
	defer l.workersMutex.Unlock()

	if _, exists := l.workers[apiID]; exists {
		return nil // Worker already exists
	}

	queue := make(chan *models.RequestQueue, 1000)
	worker := &Worker{
		APIID:     apiID,
		Queue:     queue,
		Quit:      make(chan bool),
		IsRunning: false,
	}

	l.queues[apiID] = queue
	l.workers[apiID] = worker

	go l.runWorker(worker)
	return nil
}

func (l *Limiter) StopWorker(apiID string) {
	l.workersMutex.Lock()
	defer l.workersMutex.Unlock()

	if worker, exists := l.workers[apiID]; exists {
		worker.Quit <- true
		close(worker.Queue)
		delete(l.workers, apiID)
		delete(l.queues, apiID)
	}
}

func (l *Limiter) runWorker(worker *Worker) {
	worker.Mutex.Lock()
	worker.IsRunning = true
	worker.Mutex.Unlock()

	defer func() {
		worker.Mutex.Lock()
		worker.IsRunning = false
		worker.Mutex.Unlock()
	}()

	for {
		select {
		case req := <-worker.Queue:
			l.processRequest(worker.APIID, req)
		case <-worker.Quit:
			return
		}
	}
}

func (l *Limiter) processRequest(apiID string, req *models.RequestQueue) {
	ctx := context.Background()
	
	// Get API configuration
	config, err := l.redisClient.GetAPIConfig(ctx, apiID)
	if err != nil || config == nil {
		return
	}

	// Calculate delay based on rate limits
	delay := l.calculateDelay(ctx, config)
	
	if delay > 0 {
		time.Sleep(delay)
	}

	// Record the request
	l.redisClient.SetLastRequestTime(ctx, apiID, time.Now())
	l.redisClient.AddRequest(ctx, apiID)

	// Mark request as processed
	req.Processed = true
}

func (l *Limiter) calculateDelay(ctx context.Context, config *models.APIConfig) time.Duration {
	lastRequest, err := l.redisClient.GetLastRequestTime(ctx, config.ID)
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

func (l *Limiter) QueueRequest(apiID string, req *models.RequestQueue) error {
	l.queuesMutex.RLock()
	queue, exists := l.queues[apiID]
	l.queuesMutex.RUnlock()

	if !exists {
		return fmt.Errorf("no worker found for API %s", apiID)
	}

	select {
	case queue <- req:
		return nil
	default:
		return fmt.Errorf("queue is full for API %s", apiID)
	}
}

func (l *Limiter) GetStats(ctx context.Context, apiID string) (*models.RateLimitStats, error) {
	config, err := l.redisClient.GetAPIConfig(ctx, apiID)
	if err != nil || config == nil {
		return nil, fmt.Errorf("API not found")
	}

	lastRequest, err := l.redisClient.GetLastRequestTime(ctx, apiID)
	if err != nil {
		lastRequest = time.Time{}
	}

	// Get request history for average calculation
	history, err := l.redisClient.GetRequestHistory(ctx, apiID, 100)
	if err != nil {
		history = []time.Time{}
	}

	var averageInterval float64
	var currentRate float64

	if len(history) > 1 {
		var totalInterval time.Duration
		for i := 1; i < len(history); i++ {
			totalInterval += history[i-1].Sub(history[i])
		}
		averageInterval = float64(totalInterval) / float64(len(history)-1) / float64(time.Millisecond)
		currentRate = 1000.0 / averageInterval
	}

	// Check if currently throttled
	delay := l.calculateDelay(ctx, config)
	isThrottled := delay > 0

	// Get queue length
	l.queuesMutex.RLock()
	queue, exists := l.queues[apiID]
	queueLength := 0
	if exists {
		queueLength = len(queue)
	}
	l.queuesMutex.RUnlock()

	return &models.RateLimitStats{
		APIID:           apiID,
		LastRequest:     lastRequest,
		RequestsInQueue: queueLength,
		AverageInterval: averageInterval,
		CurrentRate:     currentRate,
		IsThrottled:     isThrottled,
	}, nil
}

func (l *Limiter) GetAllStats(ctx context.Context) (map[string]*models.RateLimitStats, error) {
	configs, err := l.redisClient.GetAllAPIConfigs(ctx)
	if err != nil {
		return nil, err
	}

	stats := make(map[string]*models.RateLimitStats)
	for _, config := range configs {
		stat, err := l.GetStats(ctx, config.ID)
		if err != nil {
			continue
		}
		stats[config.ID] = stat
	}

	return stats, nil
}

// GetRedisClient returns the Redis client for external access
func (l *Limiter) GetRedisClient() *redis.Client {
	return l.redisClient
}
