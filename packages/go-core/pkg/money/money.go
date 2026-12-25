// Package money provides an integer rupiah value object.
//
// Amounts are whole rupiah stored as int64 (BIGINT in PostgreSQL, integer in
// the API). Amounts may be negative: refunds, adjustments, variances, and
// journal lines need signed values. Arithmetic never uses floating point;
// multiplying by a rate uses shopspring/decimal with an explicit rounding mode
// chosen by the caller from the PRD's business rules (money-precision.md).
package money

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/shopspring/decimal"
)

// ErrInvalidValue is returned when a database or JSON value cannot be read as an amount.
var ErrInvalidValue = errors.New("money: invalid value")

// Rounding selects how a fractional rupiah result is rounded to a whole rupiah.
type Rounding int

const (
	// RoundHalfUp rounds to the nearest rupiah, halves away from zero (2.5 → 3, -2.5 → -3).
	RoundHalfUp Rounding = iota
	// RoundDown truncates toward zero (2.9 → 2, -2.9 → -2).
	RoundDown
	// RoundUp rounds away from zero (2.1 → 3, -2.1 → -3).
	RoundUp
	// RoundHalfEven rounds to the nearest rupiah, halves to the even neighbour (2.5 → 2, 3.5 → 4).
	RoundHalfEven
)

// Money is an amount of rupiah. The zero value is Rp0.
type Money struct {
	amount int64
}

// IDR returns an amount of rupiah.
func IDR(amount int64) Money {
	return Money{amount: amount}
}

// Zero returns Rp0.
func Zero() Money {
	return Money{}
}

// Amount returns the amount in whole rupiah.
func (m Money) Amount() int64 { return m.amount }

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.amount == 0 }

// IsNegative reports whether the amount is below zero.
func (m Money) IsNegative() bool { return m.amount < 0 }

// IsPositive reports whether the amount is above zero.
func (m Money) IsPositive() bool { return m.amount > 0 }

// Add returns m + other.
func (m Money) Add(other Money) Money { return Money{amount: m.amount + other.amount} }

// Sub returns m - other. The result may be negative.
func (m Money) Sub(other Money) Money { return Money{amount: m.amount - other.amount} }

// Neg returns -m.
func (m Money) Neg() Money { return Money{amount: -m.amount} }

// Abs returns the absolute amount.
func (m Money) Abs() Money {
	if m.amount < 0 {
		return Money{amount: -m.amount}
	}
	return m
}

// MulInt returns m multiplied by a whole number, such as a count of items.
func (m Money) MulInt(n int64) Money { return Money{amount: m.amount * n} }

// MulDecimal returns m multiplied by a decimal factor (for example a quantity
// of 1.5 or a rate of 0.11), rounded to a whole rupiah with the given mode.
func (m Money) MulDecimal(factor decimal.Decimal, mode Rounding) Money {
	result := decimal.NewFromInt(m.amount).Mul(factor)
	return Money{amount: round(result, mode)}
}

// Percent returns pct percent of m (Percent(decimal.NewFromInt(10), ...) is 10%),
// rounded to a whole rupiah with the given mode.
func (m Money) Percent(pct decimal.Decimal, mode Rounding) Money {
	return m.MulDecimal(pct.Div(decimal.NewFromInt(100)), mode)
}

// Cmp returns -1, 0, or 1 when m is less than, equal to, or greater than other.
func (m Money) Cmp(other Money) int {
	switch {
	case m.amount < other.amount:
		return -1
	case m.amount > other.amount:
		return 1
	default:
		return 0
	}
}

// Equal reports whether both amounts are the same.
func (m Money) Equal(other Money) bool { return m.amount == other.amount }

// GreaterThan reports whether m > other.
func (m Money) GreaterThan(other Money) bool { return m.amount > other.amount }

// LessThan reports whether m < other.
func (m Money) LessThan(other Money) bool { return m.amount < other.amount }

// String returns the plain amount, for logs and debugging (for example "-12500").
func (m Money) String() string { return strconv.FormatInt(m.amount, 10) }

// FormatIDR returns an Indonesian display string such as "Rp12.500" or "-Rp12.500".
// Use it for documents rendered on the server (PDF, print); web apps format on their own.
func (m Money) FormatIDR() string {
	n := m.amount
	sign := ""
	if n < 0 {
		sign = "-"
	}
	digits := strconv.FormatInt(n, 10)
	if n < 0 {
		digits = digits[1:]
	}

	out := make([]byte, 0, len(digits)+len(digits)/3)
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, digits[i])
	}
	return sign + "Rp" + string(out)
}

// MarshalJSON encodes the amount as a JSON integer.
func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(m.amount, 10)), nil
}

// UnmarshalJSON decodes a JSON integer. Fractional numbers and strings are rejected.
func (m *Money) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || (data[0] != '-' && (data[0] < '0' || data[0] > '9')) {
		return fmt.Errorf("%w: %s", ErrInvalidValue, string(data))
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidValue, string(data))
	}
	v, err := n.Int64()
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidValue, string(data))
	}
	m.amount = v
	return nil
}

// Value stores the amount as BIGINT.
func (m Money) Value() (driver.Value, error) {
	return m.amount, nil
}

// Scan reads a BIGINT column.
func (m *Money) Scan(src any) error {
	switch v := src.(type) {
	case int64:
		m.amount = v
	case int32:
		m.amount = int64(v)
	case []byte:
		n, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidValue, string(v))
		}
		m.amount = n
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidValue, v)
		}
		m.amount = n
	case nil:
		m.amount = 0
	default:
		return fmt.Errorf("%w: unsupported type %T", ErrInvalidValue, src)
	}
	return nil
}

func round(d decimal.Decimal, mode Rounding) int64 {
	switch mode {
	case RoundDown:
		d = d.Truncate(0)
	case RoundUp:
		if d.IsNegative() {
			d = d.Floor()
		} else {
			d = d.Ceil()
		}
	case RoundHalfEven:
		d = d.RoundBank(0)
	default:
		d = d.Round(0)
	}
	return d.IntPart()
}
