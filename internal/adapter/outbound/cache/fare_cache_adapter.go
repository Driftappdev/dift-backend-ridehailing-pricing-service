package cacheadapter

import (
	"context"
	"time"

	cacheport "dift_backend_go/pricing-service/internal/interface/cache"
)

// FareCacheAdapter bridges integration fare cache to fare cache port.
type FareCacheAdapter struct {
	store cacheport.FareCacheBackend
}

var _ cacheport.FareCache = (*FareCacheAdapter)(nil)

func NewFareCacheAdapter(store cacheport.FareCacheBackend) *FareCacheAdapter {
	return &FareCacheAdapter{store: store}
}

func (a *FareCacheAdapter) GetRaw(ctx context.Context, key string) (string, error) {
	raw, err := a.store.GetRawBytes(ctx, key)
	if err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "", nil
	}
	return string(raw), nil
}

func (a *FareCacheAdapter) SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return a.store.SetWithTTL(ctx, key, value, ttl)
}
