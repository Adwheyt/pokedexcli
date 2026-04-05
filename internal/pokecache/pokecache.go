package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	cacheMap map[string]cacheEntry
	mu *sync.Mutex
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{cacheMap: make(map[string]cacheEntry), mu: &sync.Mutex{}}
	go cache.reapLoop(interval)
	return cache
}

func (cache *Cache) Add(key string, input []byte) {
	ce := cacheEntry{val: input, createdAt: time.Now()}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.cacheMap[key] = ce
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	
	if cash, ok := cache.cacheMap[key]; ok {
		return cash.val, true
	} else {
		return nil, false
	}
}

func (cache *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		cache.mu.Lock()
		
		now := time.Now()
		for key, ce := range cache.cacheMap {
			if now.Sub(ce.createdAt) > interval {
				delete(cache.cacheMap, key)
			}
		}
		cache.mu.Unlock()
	}
}
