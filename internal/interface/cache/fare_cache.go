package cache

import (
	"context"
	"time"
)

// FareCache caches fare results.
type FareCache interface {
	GetRaw(ctx context.Context, key string) (string, error)
	SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type FareCacheBackend interface {
	GetRawBytes(ctx context.Context, key string) ([]byte, error)
	SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
