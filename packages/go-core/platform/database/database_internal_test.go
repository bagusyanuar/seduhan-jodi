package database

import (
	"errors"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// strongPassword holds every character class a generated strong password may use.
const strongPassword = `P@ss:w/rd#1?%&$ 'x"!\~[]{}+=,;<>|^` + "`"

func TestDriverDecodesPercentEncodedPassword(t *testing.T) {
	t.Parallel()

	dsn := "postgres://" + url.UserPassword("app", strongPassword).String() + "@localhost:5432/yuli?sslmode=disable"
	cfg, err := pgconn.ParseConfig(dsn)
	require.NoError(t, err)
	assert.Equal(t, strongPassword, cfg.Password)
	assert.Equal(t, "app", cfg.User)
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, "yuli", cfg.Database)
}

func TestRawPassword(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"postgres://app:P%40ss%2Fw@localhost:5432/yuli": "P%40ss%2Fw",
		"postgres://app:p@ss@localhost/yuli?x=1":        "p@ss",
		"postgres://app@localhost/yuli":                 "",
		"postgres://localhost/yuli":                     "",
		"host=localhost password=x":                     "",
	}
	for dsn, want := range cases {
		assert.Equal(t, want, rawPassword(dsn), dsn)
	}
}

func TestSanitizeError_RedactsDecodedAndEncodedPassword(t *testing.T) {
	t.Parallel()

	dsn := "postgres://app:P%40ss%2Fw0rd@localhost:5432/yuli"
	err := sanitizeError("database: open", errors.New("auth failed for P@ss/w0rd (raw P%40ss%2Fw0rd)"), dsn)
	assert.NotContains(t, err.Error(), "P@ss/w0rd")
	assert.NotContains(t, err.Error(), "P%40ss%2Fw0rd")
	assert.Contains(t, err.Error(), "[REDACTED]")
}
