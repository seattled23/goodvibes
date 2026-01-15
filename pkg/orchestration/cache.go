package orchestration

import (
	"sync"
	"time"
)

// Cache provides thread-safe storage for artifact processing results
type Cache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
}

type CacheEntry struct {
	Value     interface{}
	Timestamp time.Time
}

func NewCache() *Cache {
	return &Cache{
		entries: make(map[string]*CacheEntry),
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}
	return entry.Value, true
}

func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = &CacheEntry{
		Value:     value,
		Timestamp: time.Now(),
	}
}

