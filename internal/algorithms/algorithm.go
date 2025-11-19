package algorithms

import (
	"context"
	"time"
)

type Algorithm interface {
	Allow(ctx context.Context, key string, tokens int64) (allowed bool, remaining int64, retryAfter time.Duration, err error)
	GetInfo(ctx context.Context, key string) (int64, error)
	Reset(ctx context.Context, key string) error
}
