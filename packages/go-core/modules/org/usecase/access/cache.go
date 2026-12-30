// Package access implements the org AccessResolver and its per-process access cache.
package access

import (
	"fmt"
	"sync"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

var _ domain.AccessInvalidator = (*Cache)(nil)

type cacheEntry struct {
	companyID string
	userID    string
	access    middleware.Access
	expiresAt time.Time
}

// CacheOption configures a Cache.
type CacheOption func(*Cache)

// WithClock overrides the clock used by Cache for TTL checks (intended for tests).
func WithClock(now func() time.Time) CacheOption {
	return func(c *Cache) {
		if now != nil {
			c.now = now
		}
	}
}

// Cache is a concurrency-safe, per-process access cache with TTL and generation
// counters to prevent stale database reads from overwriting newer invalidations.
type Cache struct {
	mu         sync.RWMutex
	ttl        time.Duration
	now        func() time.Time
	entries    map[string]cacheEntry
	userGen    map[string]uint64
	companyGen map[string]uint64
}

// NewCache constructs a Cache with the given maximum entry TTL.
func NewCache(ttl time.Duration, opts ...CacheOption) *Cache {
	c := &Cache{
		ttl:        ttl,
		now:        func() time.Time { return time.Now().UTC() },
		entries:    make(map[string]cacheEntry),
		userGen:    make(map[string]uint64),
		companyGen: make(map[string]uint64),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// InvalidateUser bumps the user's generation counter and evicts their cached entries.
func (c *Cache) InvalidateUser(companyID, userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.userGen[userKey(companyID, userID)]++
	now := c.now()
	for k, v := range c.entries {
		if (v.companyID == companyID && v.userID == userID) || !now.Before(v.expiresAt) {
			delete(c.entries, k)
		}
	}
}

// InvalidateCompany bumps the company's generation counter and evicts all entries for that company.
func (c *Cache) InvalidateCompany(companyID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.companyGen[companyID]++
	now := c.now()
	for k, v := range c.entries {
		if v.companyID == companyID || !now.Before(v.expiresAt) {
			delete(c.entries, k)
		}
	}
}

func (c *Cache) getWithGenerations(s middleware.Subject) (middleware.Access, bool, uint64, uint64) {
	key := subjectKey(s)
	uk := userKey(s.CompanyID, s.UserID)

	c.mu.RLock()
	uGen := c.userGen[uk]
	cGen := c.companyGen[s.CompanyID]

	if c.ttl <= 0 {
		c.mu.RUnlock()
		return middleware.Access{}, false, uGen, cGen
	}

	entry, ok := c.entries[key]
	now := c.now()
	if ok && now.Before(entry.expiresAt) {
		c.mu.RUnlock()
		return entry.access, true, uGen, cGen
	}
	c.mu.RUnlock()

	if ok {
		// Evict expired entry under write lock so expired sessions do not accumulate.
		c.mu.Lock()
		if cur, exists := c.entries[key]; exists && !c.now().Before(cur.expiresAt) {
			delete(c.entries, key)
		}
		uGen = c.userGen[uk]
		cGen = c.companyGen[s.CompanyID]
		c.mu.Unlock()
	}

	return middleware.Access{}, false, uGen, cGen
}

func (c *Cache) storeIfCurrent(s middleware.Subject, access middleware.Access, uGenBefore, cGenBefore uint64) {
	if c.ttl <= 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.userGen[userKey(s.CompanyID, s.UserID)] != uGenBefore {
		return
	}
	if c.companyGen[s.CompanyID] != cGenBefore {
		return
	}

	now := c.now()
	if len(c.entries) >= 256 {
		for k, v := range c.entries {
			if !now.Before(v.expiresAt) {
				delete(c.entries, k)
			}
		}
	}
	c.entries[subjectKey(s)] = cacheEntry{
		companyID: s.CompanyID,
		userID:    s.UserID,
		access:    access,
		expiresAt: now.Add(c.ttl),
	}
}

func subjectKey(s middleware.Subject) string {
	return fmt.Sprintf("%s:%s:%s:%s", s.CompanyID, s.UserID, s.SessionID, s.OutletID)
}

func userKey(companyID, userID string) string {
	return companyID + ":" + userID
}
