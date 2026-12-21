// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// CacheProvider is a store ExecuteCached answers from: WithCache gives a client one. A value
// is a serialized answer; ttl is how long the operation's answer stays good, which the api
// reference names. A provider shared by several clients keeps their answers apart by key:
// it starts with the api's base url and the client's customer handle. That handle is an
// identifier, not a secret, so anyone who knows it can derive the key: it separates
// customers in a store you control, and is no boundary against someone who can already
// read the store.
//
// An error from Get or Put is returned by ExecuteCached: nothing is sent when Get fails, and
// the answer comes back with the error when Put does.
type CacheProvider interface {
	// Get returns the value stored under key, and false when there is none or it expired.
	Get(ctx context.Context, key string) (value string, found bool, err error)
	// Put stores value under key for ttl.
	Put(ctx context.Context, key string, value string, ttl time.Duration) error
}

// InMemoryCache is the provider a client has unless WithCache gives it another: a map with
// expiry on read, private to the client. It is unbounded on purpose - the cached operations
// read reference data, with few distinct keys. Share one between clients by giving each the
// same with WithCache.
type InMemoryCache struct {
	mu      sync.Mutex
	entries map[string]inMemoryEntry
}

type inMemoryEntry struct {
	expiresAt time.Time
	value     string
}

// NewInMemoryCache returns an empty InMemoryCache.
func NewInMemoryCache() *InMemoryCache {
	return &InMemoryCache{entries: map[string]inMemoryEntry{}}
}

// Get returns the value stored under key, unless it expired.
func (c *InMemoryCache) Get(_ context.Context, key string) (string, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, found := c.entries[key]
	if !found {
		return "", false, nil
	}
	if !time.Now().Before(entry.expiresAt) {
		delete(c.entries, key)
		return "", false, nil
	}
	return entry.value, true, nil
}

// Put stores value under key for ttl.
func (c *InMemoryCache) Put(_ context.Context, key string, value string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = inMemoryEntry{expiresAt: time.Now().Add(ttl), value: value}
	return nil
}

// Clear empties the cache.
func (c *InMemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]inMemoryEntry{}
}

// rtrCacheKey is `server|customer|operation|<the arguments as one json array>`. In json an
// argument stays one element whatever it holds, a `|` or a quote included; an absent one is
// null, and a pointer is written as what it points to.
func rtrCacheKey(server string, customer string, operation string, arguments ...any) string {
	// the base url first: one store can hold the answers of two environments for one customer handle
	if arguments == nil {
		arguments = []any{}
	}
	// strings, integers, booleans and pointers to them: they always marshal
	encoded, _ := json.Marshal(arguments)
	return server + "|" + customer + "|" + operation + "|" + string(encoded)
}

// rtrCachePut stores an answer, serialized, for ttl seconds. An answer that does not
// serialize is not stored.
func rtrCachePut(ctx context.Context, provider CacheProvider, key string, answer any, ttl int) error {
	encoded, err := json.Marshal(answer)
	if err != nil {
		return nil
	}
	return provider.Put(ctx, key, string(encoded), time.Duration(ttl)*time.Second)
}
