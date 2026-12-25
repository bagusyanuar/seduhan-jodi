package quantity_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/quantity"
)

func TestParse(t *testing.T) {
	q, err := quantity.Parse("0.25")
	require.NoError(t, err)
	assert.Equal(t, "0.2500", q.String())

	q, err = quantity.Parse("-1.5")
	require.NoError(t, err)
	assert.True(t, q.IsNegative())

	_, err = quantity.Parse("0.12345")
	assert.ErrorIs(t, err, quantity.ErrInvalidValue, "more than 4 decimals is rejected")

	_, err = quantity.Parse("abc")
	assert.ErrorIs(t, err, quantity.ErrInvalidValue)
}

func TestArithmetic(t *testing.T) {
	// 2 cartons × 12000 ml per carton = 24000 ml (BR-WH-001 example)
	cartons := quantity.FromInt(2)
	factor := quantity.MustParse("12000")
	assert.Equal(t, "24000.0000", cartons.Mul(factor).String())

	balance := quantity.MustParse("10000")
	balance = balance.Add(quantity.MustParse("24000")).Sub(quantity.MustParse("6000"))
	assert.Equal(t, "28000.0000", balance.String())

	// Multiplication is rounded to 4 places, half away from zero.
	assert.Equal(t, "0.3333", quantity.MustParse("0.6666").Mul(quantity.MustParse("0.5")).String())
	assert.Equal(t, "0.0002", quantity.MustParse("0.0003").Mul(quantity.MustParse("0.5")).String())

	third, err := quantity.FromInt(1).Div(quantity.FromInt(3))
	require.NoError(t, err)
	assert.Equal(t, "0.3333", third.String())

	_, err = quantity.FromInt(1).Div(quantity.Zero())
	assert.ErrorIs(t, err, quantity.ErrInvalidValue)

	assert.Equal(t, "-5.0000", quantity.FromInt(5).Neg().String())
	assert.Equal(t, "5.0000", quantity.FromInt(-5).Abs().String())
	assert.True(t, quantity.Zero().IsZero())
	assert.True(t, quantity.FromInt(1).IsPositive())
	assert.Equal(t, -1, quantity.FromInt(1).Cmp(quantity.FromInt(2)))
	assert.True(t, quantity.MustParse("1.50").Equal(quantity.MustParse("1.5")))
}

func TestJSON(t *testing.T) {
	type payload struct {
		Qty quantity.Quantity `json:"qty"`
	}

	b, err := json.Marshal(payload{Qty: quantity.MustParse("0.25")})
	require.NoError(t, err)
	assert.JSONEq(t, `{"qty":"0.2500"}`, string(b))

	var p payload
	require.NoError(t, json.Unmarshal([]byte(`{"qty":"12.5"}`), &p))
	assert.Equal(t, "12.5000", p.Qty.String())

	assert.Error(t, json.Unmarshal([]byte(`{"qty":12.5}`), &p), "JSON numbers are rejected")
	assert.Error(t, json.Unmarshal([]byte(`{"qty":"1.23456"}`), &p))
}

func TestSQL(t *testing.T) {
	v, err := quantity.MustParse("3.75").Value()
	require.NoError(t, err)
	assert.Equal(t, "3.7500", v)

	var q quantity.Quantity
	require.NoError(t, q.Scan([]byte("12.3400")))
	assert.Equal(t, "12.3400", q.String())
	require.NoError(t, q.Scan(int64(7)))
	assert.Equal(t, "7.0000", q.String())
	require.NoError(t, q.Scan(nil))
	assert.True(t, q.IsZero())
	assert.ErrorIs(t, q.Scan(1.5), quantity.ErrInvalidValue)
}
