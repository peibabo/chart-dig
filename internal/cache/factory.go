package cache

type CacheType string

const (
	MemoryCacheType CacheType = "memory"
)

func NewCache(cacheType CacheType) Cache {
	switch cacheType {
	case MemoryCacheType:
		return NewMemoryCache()
	default:
		return NewMemoryCache()
	}
}