package algorithms

import (
	"context"
	"fmt"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
)

type SlidingWindow struct {
	storage     storage.Storage
	window      time.Duration
	maxRequests int64
}

func NewSlidingWindow(storage storage.Storage, window time.Duration, maxRequests int64) *SlidingWindow {
	return &SlidingWindow{
		storage:     storage,
		window:      window,
		maxRequests: maxRequests,
	}
}

func (sw *SlidingWindow) Allow(ctx context.Context, key string, tokens int64) (bool, int64, time.Duration, error) {
	now := time.Now()
	windowStart := now.Add(-sw.window)

	redisKey := fmt.Sprintf("ratelimit:sw:%s", key)

	script := `
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window_start = tonumber(ARGV[2])
		local max_requests = tonumber(ARGV[3])
		local window_seconds = tonumber(ARGV[4])

		redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)

		local current_count = redis.call('ZCARD', key)

		if current_count < max_requests then
			redis.call('ZADD', key, now, now)
			redis.call('EXPIRE', key, window_seconds + 1)
			return {1, max_requests - current_count - 1}
		else
			return {0, 0}
		end
	`

	result, err := sw.storage.Eval(ctx, script, []string{redisKey},
		float64(now.UnixNano())/1e9,
		float64(windowStart.UnixNano())/1e9,
		sw.maxRequests,
		int(sw.window.Seconds()))
	if err != nil {
		return false, 0, 0, err
	}

	resultArray := result.([]interface{})
	allowed := resultArray[0].(int64) == 1
	remaining := resultArray[1].(int64)

	var retryAfter time.Duration
	if !allowed {
		retryAfter = sw.window
	}

	return allowed, remaining, retryAfter, nil
}

func (sw *SlidingWindow) GetInfo(ctx context.Context, key string) (int64, error) {
	redisKey := fmt.Sprintf("ratelimit:sw:%s", key)
	windowStart := time.Now().Add(-sw.window)

	if err := sw.storage.ZRemRangeByScore(ctx, redisKey, "-inf", fmt.Sprintf("%f", float64(windowStart.UnixNano())/1e9)); err != nil {
		return 0, err
	}

	count, err := sw.storage.ZCard(ctx, redisKey)
	if err != nil {
		return 0, err
	}

	return sw.maxRequests - count, nil
}

func (sw *SlidingWindow) Reset(ctx context.Context, key string) error {
	redisKey := fmt.Sprintf("ratelimit:sw:%s", key)
	return sw.storage.Del(ctx, redisKey)
}
