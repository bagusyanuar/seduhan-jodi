// Package quantity provides decimal quantities with a fixed scale of 4 decimal
// places, for stock quantities, recipe portions, UoM conversion factors, and
// thresholds (money-precision.md). Stored as NUMERIC(14,4) and sent over the
// API as a decimal string such as "0.2500".
package quantity

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

// Scale is the number of decimal places kept for every quantity.
const Scale int32 = 4

// ErrInvalidValue is returned when a value cannot be read as a quantity.
var ErrInvalidValue = errors.New("quantity: invalid value")

// Quantity is a decimal amount rounded to Scale decimal places (half away from zero).
// The zero value is 0.0000.
type Quantity struct {
	d decimal.Decimal
}

// New wraps a decimal, rounding it to Scale places.
func New(d decimal.Decimal) Quantity {
	return Quantity{d: d.Round(Scale)}
}

// FromInt returns a whole quantity.
func FromInt(n int64) Quantity {
	return Quantity{d: decimal.NewFromInt(n)}
}

// Parse reads a decimal string such as "12", "0.25", or "-1.5".
// More than Scale decimal places are rejected rather than silently rounded.
func Parse(s string) (Quantity, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return Quantity{}, fmt.Errorf("%w: %q", ErrInvalidValue, s)
	}
	if !d.Equal(d.Round(Scale)) {
		return Quantity{}, fmt.Errorf("%w: %q has more than %d decimal places", ErrInvalidValue, s, Scale)
	}
	return Quantity{d: d}, nil
}

// MustParse is Parse that panics on error. Use only for constants and tests.
func MustParse(s string) Quantity {
	q, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return q
}

// Zero returns 0.0000.
func Zero() Quantity { return Quantity{} }

// Decimal returns the underlying decimal, for calculations that need it (for example money.MulDecimal).
func (q Quantity) Decimal() decimal.Decimal { return q.d }

// Add returns q + other.
func (q Quantity) Add(other Quantity) Quantity { return Quantity{d: q.d.Add(other.d)} }

// Sub returns q - other. The result may be negative.
func (q Quantity) Sub(other Quantity) Quantity { return Quantity{d: q.d.Sub(other.d)} }

// Mul returns q * other rounded to Scale places, for example a purchase
// quantity times a conversion factor to the base unit.
func (q Quantity) Mul(other Quantity) Quantity { return New(q.d.Mul(other.d)) }

// Div returns q / other rounded to Scale places. Dividing by zero returns an error.
func (q Quantity) Div(other Quantity) (Quantity, error) {
	if other.d.IsZero() {
		return Quantity{}, fmt.Errorf("%w: division by zero", ErrInvalidValue)
	}
	return Quantity{d: q.d.DivRound(other.d, Scale)}, nil
}

// Neg returns -q.
func (q Quantity) Neg() Quantity { return Quantity{d: q.d.Neg()} }

// Abs returns the absolute value.
func (q Quantity) Abs() Quantity { return Quantity{d: q.d.Abs()} }

// IsZero reports whether q is zero.
func (q Quantity) IsZero() bool { return q.d.IsZero() }

// IsNegative reports whether q is below zero.
func (q Quantity) IsNegative() bool { return q.d.IsNegative() }

// IsPositive reports whether q is above zero.
func (q Quantity) IsPositive() bool { return q.d.IsPositive() }

// Cmp returns -1, 0, or 1 when q is less than, equal to, or greater than other.
func (q Quantity) Cmp(other Quantity) int { return q.d.Cmp(other.d) }

// Equal reports whether both quantities are numerically equal.
func (q Quantity) Equal(other Quantity) bool { return q.d.Equal(other.d) }

// String returns the value with exactly Scale decimal places, such as "0.2500".
func (q Quantity) String() string { return q.d.StringFixed(Scale) }

// MarshalJSON encodes the quantity as a decimal string ("0.2500").
func (q Quantity) MarshalJSON() ([]byte, error) {
	return json.Marshal(q.String())
}

// UnmarshalJSON decodes a decimal string. JSON numbers are rejected so precision
// is never lost in a client's float conversion.
func (q *Quantity) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("%w: expected a decimal string, got %s", ErrInvalidValue, string(data))
	}
	parsed, err := Parse(s)
	if err != nil {
		return err
	}
	*q = parsed
	return nil
}

// Value stores the quantity as a NUMERIC string.
func (q Quantity) Value() (driver.Value, error) {
	return q.String(), nil
}

// Scan reads a NUMERIC column.
func (q *Quantity) Scan(src any) error {
	var s string
	switch v := src.(type) {
	case []byte:
		s = string(v)
	case string:
		s = v
	case int64:
		*q = FromInt(v)
		return nil
	case nil:
		*q = Zero()
		return nil
	default:
		return fmt.Errorf("%w: unsupported type %T", ErrInvalidValue, src)
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidValue, s)
	}
	*q = New(d)
	return nil
}
