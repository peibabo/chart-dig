package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCache(t *testing.T) {
	cache := NewMemoryCache()
	defer cache.Stop()

	ctx := context.Background()

	t.Run("Set and Get", func(t *testing.T) {
		key := "test_key"
		value := "test_value"
		ttl := 5 * time.Minute

		err := cache.Set(ctx, key, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		retrieved, err := cache.Get(ctx, key)
		if err != nil {
			t.Fatalf("Failed to get cache: %v", err)
		}

		if retrieved != value {
			t.Fatalf("Expected %v, got %v", value, retrieved)
		}
	})

	t.Run("Exists", func(t *testing.T) {
		key := "exists_key"
		value := "exists_value"
		ttl := 5 * time.Minute

		exists, err := cache.Exists(ctx, key)
		if err != nil {
			t.Fatalf("Failed to check exists: %v", err)
		}
		if exists {
			t.Fatalf("Key should not exist yet")
		}

		err = cache.Set(ctx, key, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		exists, err = cache.Exists(ctx, key)
		if err != nil {
			t.Fatalf("Failed to check exists: %v", err)
		}
		if !exists {
			t.Fatalf("Key should exist")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		key := "delete_key"
		value := "delete_value"
		ttl := 5 * time.Minute

		err := cache.Set(ctx, key, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		err = cache.Delete(ctx, key)
		if err != nil {
			t.Fatalf("Failed to delete cache: %v", err)
		}

		_, err = cache.Get(ctx, key)
		if err != ErrCacheKeyNotFound {
			t.Fatalf("Expected ErrCacheKeyNotFound, got %v", err)
		}
	})

	t.Run("Expiration", func(t *testing.T) {
		key := "expire_key"
		value := "expire_value"
		ttl := 100 * time.Millisecond

		err := cache.Set(ctx, key, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		retrieved, err := cache.Get(ctx, key)
		if err != nil {
			t.Fatalf("Failed to get cache: %v", err)
		}
		if retrieved != value {
			t.Fatalf("Expected %v, got %v", value, retrieved)
		}

		time.Sleep(150 * time.Millisecond)

		_, err = cache.Get(ctx, key)
		if err != ErrCacheKeyNotFound {
			t.Fatalf("Expected ErrCacheKeyNotFound after expiration, got %v", err)
		}
	})

	t.Run("Clear", func(t *testing.T) {
		key1 := "clear_key1"
		key2 := "clear_key2"
		value := "clear_value"
		ttl := 5 * time.Minute

		err := cache.Set(ctx, key1, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		err = cache.Set(ctx, key2, value, ttl)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		err = cache.Clear(ctx)
		if err != nil {
			t.Fatalf("Failed to clear cache: %v", err)
		}

		_, err = cache.Get(ctx, key1)
		if err != ErrCacheKeyNotFound {
			t.Fatalf("Expected ErrCacheKeyNotFound after clear, got %v", err)
		}

		_, err = cache.Get(ctx, key2)
		if err != ErrCacheKeyNotFound {
			t.Fatalf("Expected ErrCacheKeyNotFound after clear, got %v", err)
		}
	})
}