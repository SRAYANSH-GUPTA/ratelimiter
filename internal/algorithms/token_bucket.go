package algorithms

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
)

type TokenBucket struct {
	storage     storage.Storage
	rate        float64
	capacity    int64
	refillRate  float64
}

func NewTokenBucket(storage storage.Storage, rate float64, capacity int64) *TokenBucket {
	return &TokenBucket{
		storage:     storage,
		rate:        rate,
		capacity:    capacity,
		refillRate:  rate,
	}
}

func (tb *TokenBucket) Allow(ctx context.Context, key string, tokens int64) (bool, int64, time.Duration, error) {
	now := time.Now().UnixNano()

	tokensKey := fmt.Sprintf("ratelimit:tb:%s:tokens", key)
	lastRefillKey := fmt.Sprintf("ratelimit:tb:%s:last_refill", key)

	script := `
		local tokens_key = KEYS[1]
		local last_refill_key = KEYS[2]
		local now = tonumber(ARGV[1])
		local capacity = tonumber(ARGV[2])
		local refill_rate = tonumber(ARGV[3])
		local requested = tonumber(ARGV[4])

		local current_tokens = tonumber(redis.call('GET', tokens_key))
		local last_refill = tonumber(redis.call('GET', last_refill_key))

		if not current_tokens then
			current_tokens = capacity
			last_refill = now
		end

		local elapsed = (now - last_refill) / 1e9
		local refilled = math.floor(elapsed * refill_rate)
		current_tokens = math.min(capacity, current_tokens + refilled)

		if current_tokens >= requested then
			current_tokens = current_tokens - requested
			redis.call('SET', tokens_key, current_tokens, 'EX', 3600)
			redis.call('SET', last_refill_key, now, 'EX', 3600)
			return {1, current_tokens}
		else
			redis.call('SET', tokens_key, current_tokens, 'EX', 3600)
			redis.call('SET', last_refill_key, now, 'EX', 3600)
			return {0, current_tokens}
		end
	`

	result, err := tb.storage.Eval(ctx, script, []string{tokensKey, lastRefillKey}, now, tb.capacity, tb.refillRate, tokens)
	if err != nil {
		return false, 0, 0, err
	}

	resultArray := result.([]interface{})
	allowed := resultArray[0].(int64) == 1
	remaining := resultArray[1].(int64)

	var retryAfter time.Duration
	if !allowed {
		tokensNeeded := float64(tokens - remaining)
		retryAfter = time.Duration(tokensNeeded/tb.refillRate) * time.Second
	}

	return allowed, remaining, retryAfter, nil
}

func (tb *TokenBucket) GetInfo(ctx context.Context, key string) (int64, error) {
	tokensKey := fmt.Sprintf("ratelimit:tb:%s:tokens", key)
	val, err := tb.storage.Get(ctx, tokensKey)
	if err != nil {
		return tb.capacity, nil
	}

	tokens, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return tb.capacity, nil
	}

	return tokens, nil
}

func (tb *TokenBucket) Reset(ctx context.Context, key string) error {
	tokensKey := fmt.Sprintf("ratelimit:tb:%s:tokens", key)
	lastRefillKey := fmt.Sprintf("ratelimit:tb:%s:last_refill", key)
	return tb.storage.Del(ctx, tokensKey, lastRefillKey)
}
