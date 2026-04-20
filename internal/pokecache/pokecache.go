// Package pokecache implements a thread-safe in-memory cache with time-based eviction.
package pokecache

import (
	"sync"
	"time"
)

// Cache stores arbitrary byte slices keyed by string with mutex-protected access.
type Cache struct {
	cache map[string]cacheEntry
	mux   *sync.Mutex
}

// cacheEntry holds cached payload bytes and the UTC time the entry was created.
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

// NewCache creates a cache and starts a background goroutine that removes stale entries every interval.
func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
		mux:   &sync.Mutex{},
	}

	go c.reapLoop(interval)

	return c
}

// Add stores a copy of value under key, replacing any existing entry.
func (c *Cache) Add(key string, value []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.cache[key] = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       value,
	}
}

// Get returns the cached value and whether key was present.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	val, ok := c.cache[key]
	return val.val, ok
}

// reapLoop periodically invokes reap to drop entries older than interval.
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

// reap deletes cache entries whose createdAt is before now minus last.
func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mux.Lock()
	defer c.mux.Unlock()
	for k, v := range c.cache {
		if v.createdAt.Before(now.Add(-last)) {
			delete(c.cache, k)
		}
	}
}
