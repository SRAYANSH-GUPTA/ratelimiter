package algorithms

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/srayansh/ratelimiter/internal/storage"
)

type FixedWindow struct {
	storage     storage.Storage
	window      time.Duration
	maxRequests int64
}

func NewFixedWindow(storage storage.Storage, window time.Duration, maxRequests int64) *FixedWindow {
	return &FixedWindow{
		storage:     storage,
		window:      window,
		maxRequests: maxRequests,
	}
}

func (fw *FixedWindow) Allow(ctx context.Context, key string, tokens int64) (bool, int64, time.Duration, error) {
	now := time.Now()
	windowKey := now.Truncate(fw.window).Unix()
	redisKey := fmt.Sprintf("ratelimit:fw:%s:%d", key, windowKey)

	count, err := fw.storage.Incr(ctx, redisKey)
	if err != nil {
		return false, 0, 0, err
	}

	if count == 1 {
		if err := fw.storage.Expire(ctx, redisKey, fw.window); err != nil {
			return false, 0, 0, err
		}
	}

	if count <= fw.maxRequests {
		remaining := fw.maxRequests - count
		return true, remaining, 0, nil
	}

	nextWindow := now.Truncate(fw.window).Add(fw.window)
	retryAfter := time.Until(nextWindow)

	return false, 0, retryAfter, nil
}

func (fw *FixedWindow) GetInfo(ctx context.Context, key string) (int64, error) {
	now := time.Now()
	windowKey := now.Truncate(fw.window).Unix()
	redisKey := fmt.Sprintf("ratelimit:fw:%s:%d", key, windowKey)

	val, err := fw.storage.Get(ctx, redisKey)
	if err == redis.Nil {
		return fw.maxRequests, nil
	}
	if err != nil {
		return 0, err
	}

	var count int64
	fmt.Sscanf(val, "%d", &count)

	remaining := fw.maxRequests - count
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

func (fw *FixedWindow) Reset(ctx context.Context, key string) error {
	now := time.Now()
	windowKey := now.Truncate(fw.window).Unix()
	redisKey := fmt.Sprintf("ratelimit:fw:%s:%d", key, windowKey)
	return fw.storage.Del(ctx, redisKey)
}
