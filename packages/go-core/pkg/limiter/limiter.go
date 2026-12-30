package limiter

import (
	"container/list"
	"context"
	"sync"
	"time"
)

const (
	defaultMaxEntries      = 10_000
	defaultEntryTTL        = 15 * time.Minute
	defaultCleanupInterval = time.Minute
)

// RateLimiter manages failed attempt counters and lockout periods.
type RateLimiter interface {
	RecordFailedAttempt(ctx context.Context, key string, maxAttempts int, lockDuration time.Duration) (attempts int, remaining int, lockedUntil *time.Time, err error)
	CheckLockout(ctx context.Context, key string) (isLocked bool, lockedUntil *time.Time, err error)
	Reset(ctx context.Context, key string) error
}

type attemptRecord struct {
	key         string
	count       int
	lockedUntil *time.Time
	updatedAt   time.Time
	elem        *list.Element
}

// MemoryOption configures MemoryRateLimiter.
type MemoryOption func(*MemoryRateLimiter)

// WithMaxEntries sets the maximum number of tracked keys before the oldest entry is evicted.
func WithMaxEntries(max int) MemoryOption {
	return func(m *MemoryRateLimiter) {
		if max > 0 {
			m.maxEntries = max
		}
	}
}

// WithEntryTTL sets how long an idle or expired-lockout entry is retained before eviction.
func WithEntryTTL(ttl time.Duration) MemoryOption {
	return func(m *MemoryRateLimiter) {
		if ttl > 0 {
			m.entryTTL = ttl
		}
	}
}

// WithCleanupInterval sets the minimum interval between periodic stale-entry sweeps.
func WithCleanupInterval(interval time.Duration) MemoryOption {
	return func(m *MemoryRateLimiter) {
		if interval > 0 {
			m.cleanupInterval = interval
		}
	}
}

// WithNow overrides the clock used by MemoryRateLimiter (intended for tests).
func WithNow(now func() time.Time) MemoryOption {
	return func(m *MemoryRateLimiter) {
		if now != nil {
			m.now = now
		}
	}
}

// MemoryRateLimiter is an in-memory thread-safe rate limiter with bounded size and TTL eviction.
type MemoryRateLimiter struct {
	mu              sync.RWMutex
	records         map[string]*attemptRecord
	order           *list.List // front = most recently updated, back = oldest
	maxEntries      int
	entryTTL        time.Duration
	cleanupInterval time.Duration
	lastCleanup     time.Time
	now             func() time.Time
}

// NewMemoryRateLimiter creates a new MemoryRateLimiter instance.
func NewMemoryRateLimiter(opts ...MemoryOption) *MemoryRateLimiter {
	m := &MemoryRateLimiter{
		records:         make(map[string]*attemptRecord),
		order:           list.New(),
		maxEntries:      defaultMaxEntries,
		entryTTL:        defaultEntryTTL,
		cleanupInterval: defaultCleanupInterval,
		now:             time.Now,
	}
	for _, opt := range opts {
		opt(m)
	}
	m.lastCleanup = m.now()
	return m
}

// RecordFailedAttempt increments the failure count and locks if maxAttempts is reached.
func (m *MemoryRateLimiter) RecordFailedAttempt(
	_ context.Context,
	key string,
	maxAttempts int,
	lockDuration time.Duration,
) (int, int, *time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	if now.Sub(m.lastCleanup) >= m.cleanupInterval {
		m.evictExpiredLocked(now)
		m.lastCleanup = now
	}

	rec, exists := m.records[key]
	if !exists {
		if len(m.records) >= m.maxEntries {
			m.evictExpiredLocked(now)
		}
		for len(m.records) >= m.maxEntries {
			m.evictOldestLocked()
		}
		rec = &attemptRecord{key: key}
		rec.elem = m.order.PushFront(rec)
		m.records[key] = rec
	} else {
		m.order.MoveToFront(rec.elem)
	}

	// If previously locked but lock expired, reset
	if rec.lockedUntil != nil && now.After(*rec.lockedUntil) {
		rec.count = 0
		rec.lockedUntil = nil
	}

	rec.count++
	rec.updatedAt = now

	remaining := maxAttempts - rec.count
	if remaining < 0 {
		remaining = 0
	}

	if rec.count >= maxAttempts {
		until := now.Add(lockDuration)
		rec.lockedUntil = &until
		return rec.count, 0, rec.lockedUntil, nil
	}

	return rec.count, remaining, nil, nil
}

// CheckLockout checks if a key is currently locked out.
func (m *MemoryRateLimiter) CheckLockout(_ context.Context, key string) (bool, *time.Time, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rec, exists := m.records[key]
	if !exists || rec.lockedUntil == nil {
		return false, nil, nil
	}

	now := m.now()
	if now.Before(*rec.lockedUntil) {
		return true, rec.lockedUntil, nil
	}

	return false, nil, nil
}

// Reset clears the record for a key upon successful login.
func (m *MemoryRateLimiter) Reset(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if rec, exists := m.records[key]; exists {
		m.order.Remove(rec.elem)
		delete(m.records, key)
	}
	return nil
}

// Len returns the number of entries currently tracked by the limiter.
func (m *MemoryRateLimiter) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.records)
}

func (m *MemoryRateLimiter) evictExpiredLocked(now time.Time) {
	for e := m.order.Back(); e != nil; {
		prev := e.Prev()
		rec := e.Value.(*attemptRecord)
		if !m.isExpired(rec, now) {
			// order is sorted by updatedAt descending; once we hit a non-expired
			// entry whose updatedAt is within entryTTL, older ones might still have
			// active locks if lockDuration > entryTTL, so continue only if needed.
			e = prev
			continue
		}
		m.order.Remove(e)
		delete(m.records, rec.key)
		e = prev
	}
}

func (m *MemoryRateLimiter) isExpired(rec *attemptRecord, now time.Time) bool {
	if rec.lockedUntil != nil {
		if now.Before(*rec.lockedUntil) {
			return false
		}
		return now.Sub(*rec.lockedUntil) >= m.entryTTL
	}
	return now.Sub(rec.updatedAt) >= m.entryTTL
}

func (m *MemoryRateLimiter) evictOldestLocked() {
	back := m.order.Back()
	if back == nil {
		return
	}
	rec := back.Value.(*attemptRecord)
	m.order.Remove(back)
	delete(m.records, rec.key)
}
