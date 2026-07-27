package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data     map[string]cacheEntry
	mutex    *sync.Mutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mutex.Lock()
		for key, value := range c.data {
			if time.Since(value.createdAt) > c.interval {
				delete(c.data, key)
			}
		}
		c.mutex.Unlock()
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	value, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return value.val, true
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		data:     make(map[string]cacheEntry),
		mutex:    &sync.Mutex{},
		interval: interval,
	}
	go cache.reapLoop()
	return cache
}
