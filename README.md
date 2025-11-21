# RateLimiter

A production-grade, horizontally scalable rate limiting service built with Go, Redis, and gRPC. Supports multiple rate limiting algorithms and provides both gRPC and REST APIs with real-time monitoring.

## Features

- **4 Rate Limiting Algorithms**: Token Bucket, Sliding Window, Leaky Bucket, Fixed Window
- **Dual API Support**: gRPC (high-performance) and REST (universal compatibility)
- **Distributed State**: Redis-backed for horizontal scaling
- **Client Libraries**: Go HTTP middleware and gRPC interceptor
- **Production Ready**: Prometheus metrics, health checks, graceful shutdown
- **Container Ready**: Docker and Kubernetes deployment configs included
- **Monitoring**: Pre-configured Grafana dashboards

## Quick Start

### Prerequisites

- Go 1.21+
- Redis 7.0+
- Docker (optional)
- Kubernetes (optional)

### Running Locally

```bash
make deps
make build
./bin/server
```

### Using Docker Compose

```bash
cd deployments/docker
docker-compose up -d
```

This starts:
- RateLimiter service (ports 8080, 8081)
- Redis
- Prometheus (port 9090)
- Grafana (port 3000)

## API Usage

### REST API

```bash
curl -X POST http://localhost:8081/v1/check \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user123",
    "namespace": "api",
    "algorithm": "token_bucket",
    "rate": 10,
    "capacity": 100
  }'
```

### Response

```json
{
  "allowed": true,
  "remaining": 99,
  "reset_after": 3600,
  "retry_after": 0
}
```

## Algorithms

### Token Bucket
Smooth rate limiting with burst capacity. Configure with `rate` and `capacity`.

```json
{
  "algorithm": "token_bucket",
  "rate": 10.0,
  "capacity": 100
}
```

### Sliding Window
Precise rate limiting without boundary issues. Configure with `max_requests` and `window_seconds`.

```json
{
  "algorithm": "sliding_window",
  "max_requests": 100,
  "window_seconds": 60
}
```

### Fixed Window
Simple counter-based limiting. Configure with `max_requests` and `window_seconds`.

```json
{
  "algorithm": "fixed_window",
  "max_requests": 1000,
  "window_seconds": 3600
}
```

### Leaky Bucket
Constant output rate with queue. Configure with `rate` and `capacity`.

```json
{
  "algorithm": "leaky_bucket",
  "rate": 5.0,
  "capacity": 50
}
```

## Client Integration

### HTTP Middleware

```go
import middleware "github.com/srayansh/ratelimiter/pkg/middleware/http"

config := middleware.Config{
    ServiceURL: "http://localhost:8081",
    Key:        "user123",
    Namespace:  "api",
    Algorithm:  "token_bucket",
    Rate:       10,
    Capacity:   100,
}

handler := middleware.RateLimitMiddleware(config)(yourHandler)
```

### gRPC Interceptor

```go
import grpcmw "github.com/srayansh/ratelimiter/pkg/middleware/grpc"

config := grpcmw.Config{
    Client:      rateLimiterClient,
    Key:         "service1",
    Namespace:   "internal",
    Algorithm:   pb.AlgorithmType_TOKEN_BUCKET,
    Rate:        100,
    Capacity:    1000,
}

server := grpc.NewServer(
    grpc.UnaryInterceptor(grpcmw.UnaryInterceptor(config)),
)
```

## Configuration

Edit `config.yaml`:

```yaml
server:
  grpc_port: 8080
  http_port: 8081
  read_timeout: 5s
  write_timeout: 10s

redis:
  addr: localhost:6379
  password: ""
  db: 0

limits:
  fail_open: false
```

## Deployment

### Kubernetes

```bash
make k8s-deploy
```

Or manually:

```bash
kubectl apply -f deployments/kubernetes/
```

### Docker

```bash
make docker-build
make docker-up
```

## Monitoring

Access Grafana at `http://localhost:3000` (admin/admin) to view:
- Request rate
- Allowed vs rejected requests
- Request duration (p95, p99)
- Redis operations

Prometheus metrics available at `http://localhost:8081/metrics`

## Development

### Run Tests

```bash
make test
```

### Run Benchmarks

```bash
make benchmark
```

### Generate Protobuf

```bash
make proto
```

## Performance

Typical performance characteristics:
- Latency: p99 < 5ms
- Throughput: 10,000+ req/sec per instance
- Redis operations: Optimized with Lua scripts

## Architecture

```
Client → [gRPC/REST API] → [Rate Limiter Core] → [Redis] → [Metrics]
```

The service uses Redis for distributed state management, allowing multiple instances to share rate limit counters. Each algorithm is implemented with atomic Lua scripts for consistency.

## License

MIT
