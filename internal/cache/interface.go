package cache

import (
	"context"
	"time"
)

type Cache interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (interface{}, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Clear(ctx context.Context) error
}

type CacheItem struct {
	Value      interface{}
	Expiration time.Time
}

func (item *CacheItem) IsExpired() bool {
	return time.Now().After(item.Expiration)
}