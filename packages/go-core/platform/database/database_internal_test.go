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

func TestDriverDecodesDocumentedEncodeCommandOutput(t *testing.T) {
	t.Parallel()

	// Output of the encode command in docs/architecture/platform.md section 3, which encodes
	// more characters than url.UserPassword (for example ! $ & ' + = , ;).
	const encoded = "P%40ss%3Aw%2Frd%231%3F%25%26%24%20%27x%22%21%5C~%5B%5D%7B%7D%2B%3D%2C%3B%3C%3E%7C%5E%60%E2%82%AC"
	cfg, err := pgconn.ParseConfig("postgres://app:" + encoded + "@localhost:5432/yuli?sslmode=disable")
	require.NoError(t, err)
	assert.Equal(t, `P@ss:w/rd#1?%&$ 'x"!\~[]{}+=,;<>|^`+"`"+"€", cfg.Password)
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

func TestSanitizeError_EncodedFormContainsDecodedPassword(t *testing.T) {
	t.Parallel()

	// Password Xy9%2 is written Xy9%252: redacting the decoded form first would leave "52".
	dsn := "postgres://app:Xy9%252@localhost:5432/yuli"
	err := sanitizeError("database: open", errors.New("dial postgres://app:Xy9%252@localhost failed"), dsn)
	assert.NotContains(t, err.Error(), "Xy9")
	assert.NotContains(t, err.Error(), "]52")
}
