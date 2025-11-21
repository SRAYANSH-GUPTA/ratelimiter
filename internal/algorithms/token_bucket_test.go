package algorithms

import (
	"context"
	"testing"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
	"github.com/stretchr/testify/assert"
)

func setupRedis(t *testing.T) storage.Storage {
	store, err := storage.NewRedisStorage("localhost:6379", "", 0)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	return store
}

func TestTokenBucketAllow(t *testing.T) {
	store := setupRedis(t)
	defer store.Close()

	tb := NewTokenBucket(store, 10, 100)
	ctx := context.Background()
	key := "test:user1"

	defer tb.Reset(ctx, key)

	allowed, remaining, _, err := tb.Allow(ctx, key, 1)
	assert.NoError(t, err)
	assert.True(t, allowed)
	assert.Equal(t, int64(99), remaining)

	allowed, remaining, _, err = tb.Allow(ctx, key, 50)
	assert.NoError(t, err)
	assert.True(t, allowed)
	assert.Equal(t, int64(49), remaining)
}

func TestTokenBucketExceedsCapacity(t *testing.T) {
	store := setupRedis(t)
	defer store.Close()

	tb := NewTokenBucket(store, 10, 10)
	ctx := context.Background()
	key := "test:user2"

	defer tb.Reset(ctx, key)

	allowed, _, _, err := tb.Allow(ctx, key, 15)
	assert.NoError(t, err)
	assert.False(t, allowed)
}

func BenchmarkTokenBucket(b *testing.B) {
	store, err := storage.NewRedisStorage("localhost:6379", "", 0)
	if err != nil {
		b.Skipf("Redis not available: %v", err)
	}
	defer store.Close()

	tb := NewTokenBucket(store, 1000, 10000)
	ctx := context.Background()
	key := "bench:user"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tb.Allow(ctx, key, 1)
	}
}
