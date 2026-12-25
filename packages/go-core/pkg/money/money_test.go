package money_test

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/money"
)

func TestMoney_Arithmetic(t *testing.T) {
	a := money.IDR(12500)
	b := money.IDR(20000)

	assert.Equal(t, int64(32500), a.Add(b).Amount())
	assert.Equal(t, int64(-7500), a.Sub(b).Amount(), "subtraction may go negative")
	assert.True(t, a.Sub(b).IsNegative())
	assert.Equal(t, int64(7500), a.Sub(b).Abs().Amount())
	assert.Equal(t, int64(-12500), a.Neg().Amount())
	assert.Equal(t, int64(37500), a.MulInt(3).Amount())
	assert.True(t, money.Zero().IsZero())
	assert.Equal(t, -1, a.Cmp(b))
	assert.Equal(t, 1, b.Cmp(a))
	assert.Equal(t, 0, a.Cmp(money.IDR(12500)))
	assert.True(t, b.GreaterThan(a))
	assert.True(t, a.LessThan(b))
	assert.True(t, a.Equal(money.IDR(12500)))
}

func TestMoney_MulDecimalRounding(t *testing.T) {
	// 12.345 * 0.11 = 1357.95
	m := money.IDR(12345)
	rate := decimal.RequireFromString("0.11")

	tests := []struct {
		name string
		mode money.Rounding
		want int64
	}{
		{"half up", money.RoundHalfUp, 1358},
		{"down", money.RoundDown, 1357},
		{"up", money.RoundUp, 1358},
		{"half even", money.RoundHalfEven, 1358},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, m.MulDecimal(rate, tt.mode).Amount())
		})
	}

	// Exact halves: 5 * 0.5 = 2.5
	half := money.IDR(5)
	h := decimal.RequireFromString("0.5")
	assert.Equal(t, int64(3), half.MulDecimal(h, money.RoundHalfUp).Amount())
	assert.Equal(t, int64(2), half.MulDecimal(h, money.RoundHalfEven).Amount())
	assert.Equal(t, int64(-3), half.Neg().MulDecimal(h, money.RoundHalfUp).Amount())
	assert.Equal(t, int64(-2), half.Neg().MulDecimal(h, money.RoundDown).Amount())
	assert.Equal(t, int64(-3), money.IDR(-21).MulDecimal(decimal.RequireFromString("0.1"), money.RoundUp).Amount())
}

func TestMoney_Percent(t *testing.T) {
	// 10% of 25.555 = 2555.5
	m := money.IDR(25555)
	assert.Equal(t, int64(2556), m.Percent(decimal.NewFromInt(10), money.RoundHalfUp).Amount())
	assert.Equal(t, int64(2555), m.Percent(decimal.NewFromInt(10), money.RoundDown).Amount())
}

func TestMoney_FormatIDR(t *testing.T) {
	assert.Equal(t, "Rp0", money.Zero().FormatIDR())
	assert.Equal(t, "Rp500", money.IDR(500).FormatIDR())
	assert.Equal(t, "Rp12.500", money.IDR(12500).FormatIDR())
	assert.Equal(t, "Rp1.250.000", money.IDR(1250000).FormatIDR())
	assert.Equal(t, "-Rp12.500", money.IDR(-12500).FormatIDR())
	assert.Equal(t, "12500", money.IDR(12500).String())
}

func TestMoney_JSON(t *testing.T) {
	type payload struct {
		Total money.Money `json:"total"`
	}

	b, err := json.Marshal(payload{Total: money.IDR(-1500)})
	require.NoError(t, err)
	assert.JSONEq(t, `{"total":-1500}`, string(b))

	var p payload
	require.NoError(t, json.Unmarshal([]byte(`{"total":25000}`), &p))
	assert.Equal(t, int64(25000), p.Total.Amount())

	assert.Error(t, json.Unmarshal([]byte(`{"total":12.5}`), &p), "fractions are rejected")
	assert.Error(t, json.Unmarshal([]byte(`{"total":"100"}`), &p), "strings are rejected")
}

func TestMoney_SQL(t *testing.T) {
	v, err := money.IDR(-700).Value()
	require.NoError(t, err)
	assert.Equal(t, int64(-700), v)

	var m money.Money
	require.NoError(t, m.Scan(int64(900)))
	assert.Equal(t, int64(900), m.Amount())
	require.NoError(t, m.Scan([]byte("1200")))
	assert.Equal(t, int64(1200), m.Amount())
	require.NoError(t, m.Scan(nil))
	assert.True(t, m.IsZero())
	assert.ErrorIs(t, m.Scan(1.5), money.ErrInvalidValue)
	assert.ErrorIs(t, m.Scan("abc"), money.ErrInvalidValue)
}
