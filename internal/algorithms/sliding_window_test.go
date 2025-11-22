package algorithms

import (
	"context"
	"testing"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
	"github.com/stretchr/testify/assert"
)

func TestSlidingWindowAllow(t *testing.T) {
	store := setupRedis(t)
	defer store.Close()

	sw := NewSlidingWindow(store, 1*time.Minute, 10)
	ctx := context.Background()
	key := "test:user3"

	defer sw.Reset(ctx, key)

	for i := 0; i < 10; i++ {
		allowed, _, _, err := sw.Allow(ctx, key, 1)
		assert.NoError(t, err)
		assert.True(t, allowed)
	}

	allowed, _, _, err := sw.Allow(ctx, key, 1)
	assert.NoError(t, err)
	assert.False(t, allowed)
}

func BenchmarkSlidingWindow(b *testing.B) {
	store, err := storage.NewRedisStorage("localhost:6379", "", 0)
	if err != nil {
		b.Skipf("Redis not available: %v", err)
	}
	defer store.Close()

	sw := NewSlidingWindow(store, 1*time.Minute, 10000)
	ctx := context.Background()
	key := "bench:user"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sw.Allow(ctx, key, 1)
	}
}
