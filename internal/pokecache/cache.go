// Package pokecache provides a thread-safe, self-cleaning in-memory cache
// mechanism for raw data payloads.
package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	results map[string]cacheEntry
	mu      sync.RWMutex
}

type cacheEntry struct {
	createsAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		results: make(map[string]cacheEntry),
		mu:      sync.RWMutex{},
	}

	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			cache.reapLoop(interval)
		}
	}()

	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results[key] = cacheEntry{
		createsAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if entry, ok := c.results[key]; !ok {
		return nil, false
	} else {
		return entry.val, true
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, item := range c.results {
		if time.Since(item.createsAt) > interval {
			delete(c.results, key)
		}
	}
}
