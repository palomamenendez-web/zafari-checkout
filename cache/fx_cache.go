package cache

import (
	"sync"
	"time"
)

// CachedRates holds a snapshot of USD-based exchange rates with a timestamp.
type CachedRates struct {
	Rates     map[string]float64
	FetchedAt time.Time
}

// FXCache is a thread-safe in-memory cache for FX rates with TTL expiry.
// Uses sync.RWMutex to allow concurrent reads while serializing writes.
type FXCache struct {
	mu   sync.RWMutex
	data *CachedRates
	ttl  time.Duration
}

func NewFXCache(ttl time.Duration) *FXCache {
	return &FXCache{
		ttl: ttl,
	}
}

// Get returns cached rates if they exist and are within the TTL window.
// Returns (nil, false) if cache is empty or expired.
func (c *FXCache) Get() (*CachedRates, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil {
		return nil, false
	}
	if time.Since(c.data.FetchedAt) > c.ttl {
		return nil, false
	}
	return c.data, true
}

// GetStale returns cached rates regardless of TTL expiry, for use as a
// fallback when the external FX API is unreachable. Returns nil if cache
// has never been populated.
func (c *FXCache) GetStale() *CachedRates {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data
}

// Set stores fresh rates in the cache with the current timestamp.
func (c *FXCache) Set(rates map[string]float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = &CachedRates{
		Rates:     rates,
		FetchedAt: time.Now(),
	}
}

// GetTimestamp returns the time when rates were last fetched.
func (c *FXCache) GetTimestamp() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.data == nil {
		return time.Time{}
	}
	return c.data.FetchedAt
}
