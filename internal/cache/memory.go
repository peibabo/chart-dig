package cache

import (
	"context"
	"sync"
	"time"
)

type MemoryCache struct {
	data      map[string]*CacheItem
	mutex     sync.RWMutex
	cleanupCh chan struct{}
	stopCh    chan struct{}
}

func NewMemoryCache() *MemoryCache {
	cache := &MemoryCache{
		data:      make(map[string]*CacheItem),
		cleanupCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}

	go cache.cleanup()

	return cache
}

func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	expiration := time.Now().Add(ttl)
	c.data[key] = &CacheItem{
		Value:      value,
		Expiration: expiration,
	}

	select {
	case c.cleanupCh <- struct{}{}:
	default:
	}

	return nil
}

func (c *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.data[key]
	if !exists {
		return nil, ErrCacheKeyNotFound
	}

	if item.IsExpired() {
		delete(c.data, key)
		return nil, ErrCacheKeyNotFound
	}

	return item.Value, nil
}

func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.data, key)
	return nil
}

func (c *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.data[key]
	if !exists {
		return false, nil
	}

	if item.IsExpired() {
		delete(c.data, key)
		return false, nil
	}

	return true, nil
}

func (c *MemoryCache) Clear(ctx context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data = make(map[string]*CacheItem)
	return nil
}

func (c *MemoryCache) Stop() {
	close(c.stopCh)
}

func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.cleanupExpired()
		case <-c.cleanupCh:
			c.cleanupExpired()
		}
	}
}

func (c *MemoryCache) cleanupExpired() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for key, item := range c.data {
		if now.After(item.Expiration) {
			delete(c.data, key)
		}
	}
}