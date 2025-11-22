package algorithms

import (
	"context"
	"testing"
	"time"

	"github.com/srayansh/ratelimiter/internal/storage"
	"github.com/stretchr/testify/assert"
)

func TestFixedWindowAllow(t *testing.T) {
	store := setupRedis(t)
	defer store.Close()

	fw := NewFixedWindow(store, 1*time.Minute, 5)
	ctx := context.Background()
	key := "test:user4"

	defer fw.Reset(ctx, key)

	for i := 0; i < 5; i++ {
		allowed, remaining, _, err := fw.Allow(ctx, key, 1)
		assert.NoError(t, err)
		assert.True(t, allowed)
		assert.Equal(t, int64(4-i), remaining)
	}

	allowed, _, _, err := fw.Allow(ctx, key, 1)
	assert.NoError(t, err)
	assert.False(t, allowed)
}

func BenchmarkFixedWindow(b *testing.B) {
	store, err := storage.NewRedisStorage("localhost:6379", "", 0)
	if err != nil {
		b.Skipf("Redis not available: %v", err)
	}
	defer store.Close()

	fw := NewFixedWindow(store, 1*time.Minute, 10000)
	ctx := context.Background()
	key := "bench:user"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fw.Allow(ctx, key, 1)
	}
}
