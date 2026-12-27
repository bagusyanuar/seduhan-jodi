// Package docnumber generates sequential, gap-free document numbers per company, prefix, and period
// (docs/architecture/platform.md section 8).
package docnumber

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
)

var (
	// ErrNoTransaction is returned when Next is called outside an active pkg/trx transaction.
	ErrNoTransaction = errors.New("docnumber: next requires an active transaction")

	// ErrInvalidInput is returned when companyID is empty or prefix does not match ^[A-Z]{2,10}$.
	ErrInvalidInput = errors.New("docnumber: invalid input")
)

var prefixPattern = regexp.MustCompile(`^[A-Z]{2,10}$`)

const upsertSequenceSQL = `
INSERT INTO platform.doc_sequences (company_id, prefix, period, last_value, updated_at)
VALUES (?, ?, ?, 1, now())
ON CONFLICT (company_id, prefix, period)
DO UPDATE SET last_value = platform.doc_sequences.last_value + 1, updated_at = now()
RETURNING last_value`

// Generator produces sequential document numbers inside the caller's database transaction.
type Generator interface {
	// Next returns the next document number for prefix in the period of t (in the business time zone),
	// e.g. "PO-2701-0003".
	Next(ctx context.Context, companyID, prefix string, t time.Time) (string, error)
}

type gormGenerator struct {
	db  *gorm.DB
	loc *time.Location
}

// NewGenerator creates a PostgreSQL-backed document number Generator using loc as the business time zone.
func NewGenerator(db *gorm.DB, loc *time.Location) Generator {
	if loc == nil {
		loc = time.UTC
	}
	return &gormGenerator{
		db:  db,
		loc: loc,
	}
}

// Next increments the sequence for (companyID, prefix, period) inside the active transaction
// and returns the formatted document number.
func (g *gormGenerator) Next(ctx context.Context, companyID, prefix string, t time.Time) (string, error) {
	if err := validateInput(companyID, prefix); err != nil {
		return "", err
	}

	if !trx.InTransaction(ctx) {
		return "", ErrNoTransaction
	}

	period := t.In(g.loc).Format("0601")

	var n int64
	if err := trx.GetDB(ctx, g.db).Raw(upsertSequenceSQL, companyID, prefix, period).Scan(&n).Error; err != nil {
		return "", fmt.Errorf("docnumber: next: %w", err)
	}

	return Format(prefix, t, g.loc, n), nil
}

// Format builds a document number in the form PREFIX-YYMM-NNNN.
// Sequence numbers above 9999 expand naturally without truncation (e.g. PO-2701-10000).
func Format(prefix string, t time.Time, loc *time.Location, n int64) string {
	if loc == nil {
		loc = time.UTC
	}
	period := t.In(loc).Format("0601")
	return fmt.Sprintf("%s-%s-%04d", prefix, period, n)
}

func validateInput(companyID, prefix string) error {
	if strings.TrimSpace(companyID) == "" {
		return fmt.Errorf("%w: companyID is required", ErrInvalidInput)
	}
	if !prefixPattern.MatchString(prefix) {
		return fmt.Errorf("%w: prefix must match ^[A-Z]{2,10}$", ErrInvalidInput)
	}
	return nil
}
