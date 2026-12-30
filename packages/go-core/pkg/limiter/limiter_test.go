package limiter_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/limiter"
)

func TestMemoryRateLimiter(t *testing.T) {
	ctx := context.Background()
	lim := limiter.NewMemoryRateLimiter()
	key := "login:127.0.0.1"

	locked, _, err := lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.False(t, locked)

	attempts, remaining, until, err := lim.RecordFailedAttempt(ctx, key, 2, time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, attempts)
	assert.Equal(t, 1, remaining)
	assert.Nil(t, until)

	attempts, remaining, until, err = lim.RecordFailedAttempt(ctx, key, 2, time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 2, attempts)
	assert.Equal(t, 0, remaining)
	assert.NotNil(t, until)

	locked, _, err = lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.True(t, locked)

	assert.NoError(t, lim.Reset(ctx, key))
	locked, _, err = lim.CheckLockout(ctx, key)
	assert.NoError(t, err)
	assert.False(t, locked)
}

func TestMemoryRateLimiter_EvictsStaleAndCapsEntries(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	lim := limiter.NewMemoryRateLimiter(
		limiter.WithMaxEntries(3),
		limiter.WithEntryTTL(5*time.Minute),
		limiter.WithCleanupInterval(time.Minute),
		limiter.WithNow(func() time.Time { return now }),
	)

	// Fill up to maxEntries (3).
	for i := range 3 {
		_, _, _, err := lim.RecordFailedAttempt(ctx, fmt.Sprintf("k%d", i), 5, 5*time.Minute)
		assert.NoError(t, err)
		now = now.Add(time.Second)
	}
	assert.Equal(t, 3, lim.Len())

	// Adding a 4th key evicts the oldest (k0).
	_, _, _, err := lim.RecordFailedAttempt(ctx, "k3", 5, 5*time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 3, lim.Len())

	// k0 was evicted, so recording k0 starts from attempt 1 again.
	attempts, _, _, err := lim.RecordFailedAttempt(ctx, "k0", 5, 5*time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, attempts)
	assert.Equal(t, 3, lim.Len())

	// Advance past entryTTL + cleanupInterval; stale entries are swept on next write.
	now = now.Add(10 * time.Minute)
	_, _, _, err = lim.RecordFailedAttempt(ctx, "fresh", 5, 5*time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, lim.Len())
}

func TestMemoryRateLimiter_DoesNotEvictActiveLockOnSweep(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	lim := limiter.NewMemoryRateLimiter(
		limiter.WithMaxEntries(10),
		limiter.WithEntryTTL(2*time.Minute),
		limiter.WithCleanupInterval(time.Minute),
		limiter.WithNow(func() time.Time { return now }),
	)

	// Lock key "locked" for 10 minutes.
	_, _, until, err := lim.RecordFailedAttempt(ctx, "locked", 1, 10*time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, until)

	// Advance 3 minutes (> entryTTL, but < lockDuration).
	now = now.Add(3 * time.Minute)
	_, _, _, err = lim.RecordFailedAttempt(ctx, "other", 5, 10*time.Minute)
	assert.NoError(t, err)

	locked, _, err := lim.CheckLockout(ctx, "locked")
	assert.NoError(t, err)
	assert.True(t, locked)
	assert.Equal(t, 2, lim.Len())

	// Advance past lock expiry + entryTTL; now "locked" is swept.
	now = now.Add(10 * time.Minute)
	_, _, _, err = lim.RecordFailedAttempt(ctx, "another", 5, 10*time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, lim.Len())
}
