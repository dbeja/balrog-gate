# Balrog Gate

A lightweight API rate-limit proxy built with Go, React, and Redis. Perfect for managing API calls with configurable rate limits across multiple services.

## Overview

Balrog Gate acts as a smart proxy between your applications and external APIs, automatically enforcing rate limits to prevent hitting API quotas. It's designed to be simple to use while being robust enough for production workloads.

The system consists of three main components:
- **Go Backend**: Handles rate limiting logic and request proxying
- **React Frontend**: Provides a web interface for managing API configurations
- **Redis**: Stores rate limit data and API configurations

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   React App     │    │   Go Proxy      │    │     Redis       │
│   (Frontend)    │◄──►│   (Backend)     │◄──►│   (Storage)     │
│   Port: 3000    │    │   Port: 8080    │    │   Port: 6379    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

The Go backend uses goroutines and channels to handle concurrent requests efficiently. Each configured API gets its own worker that processes requests according to the rate limits. Redis stores the rate limit state, allowing multiple proxy instances to share the same limits.

## Features

- **Flexible Rate Limiting**: Configure per-second or per-minute limits for any API
- **Universal Proxy**: Works with any HTTP API using URL parameters
- **Real-time Monitoring**: Live dashboard showing request rates and queue status
- **Docker Support**: Easy deployment with Docker Compose
- **Concurrent Processing**: Efficient request handling with Go's goroutines
- **Persistent Configuration**: API settings stored in Redis

## Quick Start

### Using Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd balrog-gate

# Start all services
docker-compose up
```

### Manual Setup

```bash
# Start Redis
docker-compose up redis

# Start Go backend
go run cmd/server/main.go

# Start React frontend
cd frontend
npm install
npm start
```

### Access the Application

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

## API Endpoints

### Configuration Management
- `GET /api/configs` - List all API configurations
- `POST /api/configs` - Create new API configuration
- `GET /api/configs/{id}` - Get specific API configuration
- `PUT /api/configs/{id}` - Update API configuration
- `DELETE /api/configs/{id}` - Delete API configuration

### Proxy and Monitoring
- `ANY /proxy?url={target_url}` - Proxy requests to any URL with rate limiting
- `GET /api/stats` - Get rate limiting statistics
- `GET /health` - Health check

### Example Usage

```bash
# Configure an API with rate limits
curl -X POST http://localhost:8080/api/configs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "JSONPlaceholder API",
    "baseUrl": "https://jsonplaceholder.typicode.com",
    "ratePerMin": 60
  }'

# Make a proxied request
curl "http://localhost:8080/proxy?url=https://jsonplaceholder.typicode.com/posts"

# Check statistics
curl http://localhost:8080/api/stats
```

## Why Go

Go was chosen for this project because of its excellent concurrency primitives and performance characteristics:

- **Goroutines**: Lightweight threads that make it easy to handle thousands of concurrent requests
- **Channels**: Built-in communication mechanism for coordinating between goroutines
- **Mutexes**: Simple synchronization for shared resources
- **Performance**: Fast compilation and execution, low memory footprint
- **Simplicity**: Clean, readable code that's easy to maintain and debug

The rate limiting logic benefits from Go's concurrency model, allowing each API to have its own worker goroutine that processes requests independently while sharing rate limit state through Redis.

## Development

### Project Structure

```
balrog-gate/
├── cmd/server/          # Go application entry point
├── internal/            # Internal Go packages
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Data models
│   ├── redis/           # Redis client
│   └── ratelimiter/     # Rate limiting logic
├── frontend/            # React application
├── docker-compose.yml   # Docker services
└── Dockerfile.*         # Docker configurations
```

### Building

```bash
# Build Go binary
go build -o main cmd/server/main.go

# Build frontend
cd frontend
npm run build
```

### Testing

```bash
# Test rate limiting
curl "http://localhost:8080/proxy?url=https://jsonplaceholder.typicode.com/posts"

# Test with delay (should wait 1 minute between requests)
time curl "http://localhost:8080/proxy?url=https://jsonplaceholder.typicode.com/posts"
```

## License

MIT License - see LICENSE file for details.