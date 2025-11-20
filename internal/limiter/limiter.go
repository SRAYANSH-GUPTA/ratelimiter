package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/srayansh/ratelimiter/internal/algorithms"
	"github.com/srayansh/ratelimiter/internal/storage"
)

type AlgorithmType int

const (
	TokenBucket AlgorithmType = iota
	SlidingWindow
	LeakyBucket
	FixedWindow
)

type Config struct {
	Algorithm    AlgorithmType
	MaxRequests  int64
	Window       time.Duration
	Rate         float64
	Capacity     int64
}

type Limiter struct {
	storage storage.Storage
}

func NewLimiter(storage storage.Storage) *Limiter {
	return &Limiter{
		storage: storage,
	}
}

func (l *Limiter) Allow(ctx context.Context, key string, namespace string, tokens int64, config Config) (bool, int64, time.Duration, error) {
	fullKey := fmt.Sprintf("%s:%s", namespace, key)

	var algo algorithms.Algorithm

	switch config.Algorithm {
	case TokenBucket:
		algo = algorithms.NewTokenBucket(l.storage, config.Rate, config.Capacity)
	case SlidingWindow:
		algo = algorithms.NewSlidingWindow(l.storage, config.Window, config.MaxRequests)
	case LeakyBucket:
		algo = algorithms.NewLeakyBucket(l.storage, config.Rate, config.Capacity)
	case FixedWindow:
		algo = algorithms.NewFixedWindow(l.storage, config.Window, config.MaxRequests)
	default:
		return false, 0, 0, fmt.Errorf("unknown algorithm type: %d", config.Algorithm)
	}

	return algo.Allow(ctx, fullKey, tokens)
}

func (l *Limiter) GetInfo(ctx context.Context, key string, namespace string, config Config) (int64, error) {
	fullKey := fmt.Sprintf("%s:%s", namespace, key)

	var algo algorithms.Algorithm

	switch config.Algorithm {
	case TokenBucket:
		algo = algorithms.NewTokenBucket(l.storage, config.Rate, config.Capacity)
	case SlidingWindow:
		algo = algorithms.NewSlidingWindow(l.storage, config.Window, config.MaxRequests)
	case LeakyBucket:
		algo = algorithms.NewLeakyBucket(l.storage, config.Rate, config.Capacity)
	case FixedWindow:
		algo = algorithms.NewFixedWindow(l.storage, config.Window, config.MaxRequests)
	default:
		return 0, fmt.Errorf("unknown algorithm type: %d", config.Algorithm)
	}

	return algo.GetInfo(ctx, fullKey)
}

func (l *Limiter) Reset(ctx context.Context, key string, namespace string, config Config) error {
	fullKey := fmt.Sprintf("%s:%s", namespace, key)

	var algo algorithms.Algorithm

	switch config.Algorithm {
	case TokenBucket:
		algo = algorithms.NewTokenBucket(l.storage, config.Rate, config.Capacity)
	case SlidingWindow:
		algo = algorithms.NewSlidingWindow(l.storage, config.Window, config.MaxRequests)
	case LeakyBucket:
		algo = algorithms.NewLeakyBucket(l.storage, config.Rate, config.Capacity)
	case FixedWindow:
		algo = algorithms.NewFixedWindow(l.storage, config.Window, config.MaxRequests)
	default:
		return fmt.Errorf("unknown algorithm type: %d", config.Algorithm)
	}

	return algo.Reset(ctx, fullKey)
}
