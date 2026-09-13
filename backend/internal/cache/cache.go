// Package cache is a small in-process, per-key TTL cache. It backs every
// external-API client this project calls (Viator, Wikipedia, Geoapify) -
// each of those used to hand-roll its own mutex+map+expiry struct
// (internal/viator/client.go, httpapi/wiki.go, httpapi/hotels.go all had a
// near-identical copy before this package existed). Deliberately not
// persisted or shared across replicas: every entry here is a cheap-to-refetch
// mirror of a third-party response, not data of record, so losing it on a
// restart or in a multi-instance deploy just costs one extra upstream call,
// never correctness.
package cache

import (
	"sync"
	"time"
)

type entry[V any] struct {
	value     V
	expiresAt time.Time
}

// TTLCache maps K to V, evicting a key lazily (on its next Get/GetOrLoad)
// once its entry is older than the cache's ttl. Safe for concurrent use.
type TTLCache[K comparable, V any] struct {
	ttl time.Duration

	mu    sync.Mutex
	items map[K]entry[V]
}

// New builds a TTLCache. Every entry set on it expires ttl after its Set
// call, regardless of key - construct a second TTLCache for a different
// lifetime rather than trying to vary it per key.
func New[K comparable, V any](ttl time.Duration) *TTLCache[K, V] {
	return &TTLCache[K, V]{ttl: ttl, items: make(map[K]entry[V])}
}

// Get reports the cached value for key, and whether it was present and not
// yet expired.
func (c *TTLCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.expiresAt) {
		var zero V
		return zero, false
	}
	return e.value, true
}

// Set stores value under key, resetting its expiry to now+ttl.
func (c *TTLCache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry[V]{value: value, expiresAt: time.Now().Add(c.ttl)}
}

// GetOrLoad returns the cached value for key when present, otherwise calls
// load to fetch it, caching the result only on success (an upstream error
// is never cached, so the next call retries rather than repeating the
// failure until the entry would have expired).
//
// load runs outside the cache's lock, so two concurrent misses for the same
// key each run their own load - harmless duplicate work at this project's
// traffic, not a single-flight cache. Add that here first if it stops being
// harmless.
func (c *TTLCache[K, V]) GetOrLoad(key K, load func() (V, error)) (V, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}
	v, err := load()
	if err != nil {
		var zero V
		return zero, err
	}
	c.Set(key, v)
	return v, nil
}
