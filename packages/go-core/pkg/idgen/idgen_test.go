package idgen_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

func TestNew_IsV7AndOrdered(t *testing.T) {
	a := idgen.New()
	b := idgen.New()

	parsed, err := uuid.Parse(a)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(7), parsed.Version())
	assert.NotEqual(t, a, b)
	assert.LessOrEqual(t, a, b, "v7 ids sort by creation time")
}

func TestParseAndValidate(t *testing.T) {
	id, err := idgen.Parse("0190A5B2-7C3E-7A10-8000-000000000001")
	require.NoError(t, err)
	assert.Equal(t, "0190a5b2-7c3e-7a10-8000-000000000001", id)

	_, err = idgen.Parse("not-a-uuid")
	assert.Error(t, err)
	assert.True(t, idgen.IsValid(id))
	assert.False(t, idgen.IsValid("x"))
}

func TestOrDefault(t *testing.T) {
	given := idgen.New()
	assert.Equal(t, given, idgen.OrDefault(given), "client id is kept")
	assert.True(t, idgen.IsValid(idgen.OrDefault("")))
	assert.True(t, idgen.IsValid(idgen.OrDefault("garbage")))
}
