package cache

import (
	"container/list"
	"context"
	"sync"
	"time"

	itime "github.com/project-t/projectt/internal/time"
)

// entry is a single cached value with its expiry time.
type entry struct {
	key       string
	value     []byte
	expiresAt time.Time
}

// MemoryCache is an in-memory LRU cache with TTL-based expiry. It is safe for
// concurrent use by multiple goroutines. Eviction is least-recently-used:
// when MaxEntries is exceeded the least recently accessed entry is removed.
type MemoryCache struct {
	mu         sync.RWMutex
	entries    map[string]*list.Element
	order      *list.List
	maxEntries int
	defaultTTL time.Duration
	clock      itime.Clock
}

// NewMemoryCache creates a MemoryCache with the given options and clock. The
// clock controls expiry evaluation so TTL behaviour can be tested
// deterministically with a MockClock.
func NewMemoryCache(opts Options, clock itime.Clock) *MemoryCache {
	maxEntries := opts.MaxEntries
	if maxEntries < 0 {
		maxEntries = 0
	}
	return &MemoryCache{
		entries:    make(map[string]*list.Element),
		order:      list.New(),
		maxEntries: maxEntries,
		defaultTTL: opts.DefaultTTL,
		clock:      clock,
	}
}

// Get returns the value for key and true when present and unexpired. On a hit
// the entry is moved to the most-recently-used position. Expired entries are
// removed lazily on access.
func (m *MemoryCache) Get(ctx context.Context, key string) (value []byte, ok bool, err error) {
	_ = ctx // context reserved for future tracing/cancellation hooks

	m.mu.Lock()
	defer m.mu.Unlock()

	el, found := m.entries[key]
	if !found {
		return nil, false, nil
	}

	e := el.Value.(*entry)
	if m.isExpired(e) {
		m.removeElement(el)
		return nil, false, nil
	}

	m.order.MoveToFront(el)
	return e.value, true, nil
}

// Set stores value under key with the given ttl. A zero ttl applies the
// cache's default TTL. When the key already exists its value and expiry are
// updated and it is moved to the most-recently-used position. When the cache
// is at capacity the least-recently-used entry is evicted first.
func (m *MemoryCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	_ = ctx // context reserved for future tracing/cancellation hooks

	m.mu.Lock()
	defer m.mu.Unlock()

	if ttl <= 0 {
		ttl = m.defaultTTL
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = m.clock.Now().Add(ttl)
	} else {
		// A zero or negative default TTL means entries never expire.
		expiresAt = time.Time{}
	}

	if el, ok := m.entries[key]; ok {
		e := el.Value.(*entry)
		e.value = value
		e.expiresAt = expiresAt
		m.order.MoveToFront(el)
		return nil
	}

	e := &entry{key: key, value: value, expiresAt: expiresAt}
	el := m.order.PushFront(e)
	m.entries[key] = el

	if m.maxEntries > 0 && m.order.Len() > m.maxEntries {
		m.evictOldest()
	}

	return nil
}

// Delete removes key. It is not an error when the key is absent.
func (m *MemoryCache) Delete(ctx context.Context, key string) error {
	_ = ctx // context reserved for future tracing/cancellation hooks

	m.mu.Lock()
	defer m.mu.Unlock()

	if el, ok := m.entries[key]; ok {
		m.removeElement(el)
	}
	return nil
}

// Has reports whether key is present and unexpired. It does not update the
// recency of the entry.
func (m *MemoryCache) Has(ctx context.Context, key string) (bool, error) {
	_ = ctx // context reserved for future tracing/cancellation hooks

	m.mu.RLock()
	defer m.mu.RUnlock()

	el, ok := m.entries[key]
	if !ok {
		return false, nil
	}
	return !m.isExpired(el.Value.(*entry)), nil
}

// Len returns the number of entries currently in the cache, including any
// that have expired but not yet been lazily evicted.
func (m *MemoryCache) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.order.Len()
}

// Clear removes all entries from the cache.
func (m *MemoryCache) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = make(map[string]*list.Element)
	m.order = list.New()
}

// isExpired reports whether e has passed its expiry time. A zero expiresAt
// means the entry never expires. The caller must hold at least a read lock.
func (m *MemoryCache) isExpired(e *entry) bool {
	if e.expiresAt.IsZero() {
		return false
	}
	return !m.clock.Now().Before(e.expiresAt)
}

// evictOldest removes the least-recently-used entry. The caller must hold the
// write lock.
func (m *MemoryCache) evictOldest() {
	el := m.order.Back()
	if el == nil {
		return
	}
	m.removeElement(el)
}

// removeElement removes a list element and its map entry. The caller must hold
// the write lock.
func (m *MemoryCache) removeElement(el *list.Element) {
	e := el.Value.(*entry)
	m.order.Remove(el)
	delete(m.entries, e.key)
}
