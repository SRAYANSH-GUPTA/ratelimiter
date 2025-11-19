package algorithms

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
)

type LeakyBucket struct {
	storage      storage.Storage
	leakRate     float64
	capacity     int64
}

func NewLeakyBucket(storage storage.Storage, leakRate float64, capacity int64) *LeakyBucket {
	return &LeakyBucket{
		storage:      storage,
		leakRate:     leakRate,
		capacity:     capacity,
	}
}

func (lb *LeakyBucket) Allow(ctx context.Context, key string, tokens int64) (bool, int64, time.Duration, error) {
	now := time.Now().UnixNano()

	queueKey := fmt.Sprintf("ratelimit:lb:%s:queue", key)
	lastLeakKey := fmt.Sprintf("ratelimit:lb:%s:last_leak", key)

	script := `
		local queue_key = KEYS[1]
		local last_leak_key = KEYS[2]
		local now = tonumber(ARGV[1])
		local capacity = tonumber(ARGV[2])
		local leak_rate = tonumber(ARGV[3])
		local requested = tonumber(ARGV[4])

		local queue_size = tonumber(redis.call('GET', queue_key))
		local last_leak = tonumber(redis.call('GET', last_leak_key))

		if not queue_size then
			queue_size = 0
			last_leak = now
		end

		local elapsed = (now - last_leak) / 1e9
		local leaked = math.floor(elapsed * leak_rate)
		queue_size = math.max(0, queue_size - leaked)

		if queue_size + requested <= capacity then
			queue_size = queue_size + requested
			redis.call('SET', queue_key, queue_size, 'EX', 3600)
			redis.call('SET', last_leak_key, now, 'EX', 3600)
			return {1, capacity - queue_size}
		else
			redis.call('SET', queue_key, queue_size, 'EX', 3600)
			redis.call('SET', last_leak_key, now, 'EX', 3600)
			return {0, capacity - queue_size}
		end
	`

	result, err := lb.storage.Eval(ctx, script, []string{queueKey, lastLeakKey}, now, lb.capacity, lb.leakRate, tokens)
	if err != nil {
		return false, 0, 0, err
	}

	resultArray := result.([]interface{})
	allowed := resultArray[0].(int64) == 1
	remaining := resultArray[1].(int64)

	var retryAfter time.Duration
	if !allowed {
		retryAfter = time.Duration(float64(tokens)/lb.leakRate) * time.Second
	}

	return allowed, remaining, retryAfter, nil
}

func (lb *LeakyBucket) GetInfo(ctx context.Context, key string) (int64, error) {
	queueKey := fmt.Sprintf("ratelimit:lb:%s:queue", key)
	val, err := lb.storage.Get(ctx, queueKey)
	if err != nil {
		return lb.capacity, nil
	}

	queueSize, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return lb.capacity, nil
	}

	return lb.capacity - queueSize, nil
}

func (lb *LeakyBucket) Reset(ctx context.Context, key string) error {
	queueKey := fmt.Sprintf("ratelimit:lb:%s:queue", key)
	lastLeakKey := fmt.Sprintf("ratelimit:lb:%s:last_leak", key)
	return lb.storage.Del(ctx, queueKey, lastLeakKey)
}
