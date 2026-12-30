package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

func TestNormalizeHelpers(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "jodi.admin", domain.NormalizeUsername("  Jodi.Admin "))
	assert.Equal(t, "jodi@example.id", domain.NormalizeEmail("  JODI@Example.ID "))
	assert.Equal(t, "jodi@example.id", domain.NormalizeIdentifier(" Jodi@Example.id "))
}

func TestTaxStatus_PPNApplies(t *testing.T) {
	t.Parallel()

	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		jakarta = time.FixedZone("WIB", 7*3600)
	}
	since := time.Date(2026, 1, 10, 0, 0, 0, 0, jakarta)

	assert.False(t, (domain.TaxStatus{IsPKP: false, PKPSince: &since}).PPNApplies(since))
	assert.False(t, (domain.TaxStatus{IsPKP: true, PKPSince: nil}).PPNApplies(since))

	ts := domain.TaxStatus{IsPKP: true, PKPSince: &since}
	assert.False(t, ts.PPNApplies(time.Date(2026, 1, 9, 23, 59, 59, 0, jakarta)))
	assert.True(t, ts.PPNApplies(time.Date(2026, 1, 10, 0, 0, 0, 0, jakarta)))
	assert.True(t, ts.PPNApplies(time.Date(2026, 1, 11, 12, 0, 0, 0, jakarta)))
}

func TestSession_IsActive(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	idle := time.Hour

	s := domain.Session{
		LastUsedAt: now.Add(-30 * time.Minute),
		ExpiresAt:  now.Add(2 * time.Hour),
	}
	assert.True(t, s.IsActive(now, idle))

	// Idle exceeded
	sIdle := s
	sIdle.LastUsedAt = now.Add(-2 * time.Hour)
	assert.False(t, sIdle.IsActive(now, idle))

	// Expired
	sExp := s
	sExp.ExpiresAt = now.Add(-time.Minute)
	assert.False(t, sExp.IsActive(now, idle))

	// Revoked
	rev := now.Add(-time.Minute)
	sRev := s
	sRev.RevokedAt = &rev
	assert.False(t, sRev.IsActive(now, idle))
}
