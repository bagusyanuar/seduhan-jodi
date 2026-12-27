package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

func mapLookup(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestLoadFrom_Defaults(t *testing.T) {
	t.Parallel()

	cfg, err := config.LoadFrom(mapLookup(map[string]string{
		"APP_NAME":     "warehouse-api",
		"DATABASE_URL": "postgres://user:pass@localhost:5432/yuli?sslmode=disable",
	}))
	require.NoError(t, err)

	jakarta, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)

	assert.Equal(t, "development", cfg.App.Env)
	assert.Equal(t, "warehouse-api", cfg.App.Name)
	assert.Equal(t, jakarta, cfg.App.Timezone)
	assert.Equal(t, 15*time.Second, cfg.App.ShutdownTimeout)

	assert.Equal(t, ":8080", cfg.HTTP.Addr)
	assert.Equal(t, 15*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.HTTP.WriteTimeout)
	assert.Equal(t, 4194304, cfg.HTTP.BodyLimit)

	assert.Equal(t, "postgres://user:pass@localhost:5432/yuli?sslmode=disable", cfg.DB.URL)
	assert.Equal(t, 20, cfg.DB.MaxOpenConns)
	assert.Equal(t, 5, cfg.DB.MaxIdleConns)
	assert.Equal(t, 30*time.Minute, cfg.DB.ConnMaxLifetime)

	assert.Empty(t, cfg.Log.Level)

	assert.Equal(t, time.Second, cfg.Outbox.PollInterval)
	assert.Equal(t, 100, cfg.Outbox.BatchSize)
	assert.Equal(t, 10, cfg.Outbox.MaxAttempts)
	assert.Equal(t, 2*time.Second, cfg.Outbox.BackoffBase)
	assert.Equal(t, 10*time.Minute, cfg.Outbox.BackoffMax)
}

func TestLoadFrom_AllSet(t *testing.T) {
	t.Parallel()

	cfg, err := config.LoadFrom(mapLookup(map[string]string{
		"APP_ENV":              "production",
		"APP_NAME":             "cafe-api",
		"APP_TIMEZONE":         "Asia/Makassar",
		"SHUTDOWN_TIMEOUT":     "25s",
		"HTTP_ADDR":            ":9090",
		"HTTP_READ_TIMEOUT":    "10s",
		"HTTP_WRITE_TIMEOUT":   "45s",
		"HTTP_BODY_LIMIT":      "8388608",
		"DATABASE_URL":         "postgres://app:secret@db.internal:5432/cafe",
		"DB_MAX_OPEN_CONNS":    "50",
		"DB_MAX_IDLE_CONNS":    "15",
		"DB_CONN_MAX_LIFETIME": "1h",
		"LOG_LEVEL":            "info",
		"OUTBOX_POLL_INTERVAL": "500ms",
		"OUTBOX_BATCH_SIZE":    "250",
		"OUTBOX_MAX_ATTEMPTS":  "5",
		"OUTBOX_BACKOFF_BASE":  "5s",
		"OUTBOX_BACKOFF_MAX":   "5m",
	}))
	require.NoError(t, err)

	makassar, err := time.LoadLocation("Asia/Makassar")
	require.NoError(t, err)

	assert.Equal(t, "production", cfg.App.Env)
	assert.Equal(t, "cafe-api", cfg.App.Name)
	assert.Equal(t, makassar, cfg.App.Timezone)
	assert.Equal(t, 25*time.Second, cfg.App.ShutdownTimeout)

	assert.Equal(t, ":9090", cfg.HTTP.Addr)
	assert.Equal(t, 10*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, 45*time.Second, cfg.HTTP.WriteTimeout)
	assert.Equal(t, 8388608, cfg.HTTP.BodyLimit)

	assert.Equal(t, "postgres://app:secret@db.internal:5432/cafe", cfg.DB.URL)
	assert.Equal(t, 50, cfg.DB.MaxOpenConns)
	assert.Equal(t, 15, cfg.DB.MaxIdleConns)
	assert.Equal(t, time.Hour, cfg.DB.ConnMaxLifetime)

	assert.Equal(t, "info", cfg.Log.Level)

	assert.Equal(t, 500*time.Millisecond, cfg.Outbox.PollInterval)
	assert.Equal(t, 250, cfg.Outbox.BatchSize)
	assert.Equal(t, 5, cfg.Outbox.MaxAttempts)
	assert.Equal(t, 5*time.Second, cfg.Outbox.BackoffBase)
	assert.Equal(t, 5*time.Minute, cfg.Outbox.BackoffMax)
}

func TestLoadFrom_MissingRequired(t *testing.T) {
	t.Parallel()

	_, err := config.LoadFrom(mapLookup(map[string]string{}))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_NAME")
	assert.Contains(t, err.Error(), "DATABASE_URL")
}

func TestLoadFrom_InvalidValues(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		env     map[string]string
		wantVar string
	}{
		{
			name: "bad duration",
			env: map[string]string{
				"APP_NAME":          "warehouse-api",
				"DATABASE_URL":      "postgres://u:p@h/db",
				"HTTP_READ_TIMEOUT": "abc",
			},
			wantVar: "HTTP_READ_TIMEOUT",
		},
		{
			name: "bad integer",
			env: map[string]string{
				"APP_NAME":        "warehouse-api",
				"DATABASE_URL":    "postgres://u:p@h/db",
				"HTTP_BODY_LIMIT": "not-an-int",
			},
			wantVar: "HTTP_BODY_LIMIT",
		},
		{
			name: "non-positive integer",
			env: map[string]string{
				"APP_NAME":          "warehouse-api",
				"DATABASE_URL":      "postgres://u:p@h/db",
				"OUTBOX_BATCH_SIZE": "0",
			},
			wantVar: "OUTBOX_BATCH_SIZE",
		},
		{
			name: "unknown APP_ENV",
			env: map[string]string{
				"APP_NAME":     "warehouse-api",
				"DATABASE_URL": "postgres://u:p@h/db",
				"APP_ENV":      "qa",
			},
			wantVar: "APP_ENV",
		},
		{
			name: "unknown timezone",
			env: map[string]string{
				"APP_NAME":     "warehouse-api",
				"DATABASE_URL": "postgres://u:p@h/db",
				"APP_TIMEZONE": "Mars/Olympus",
			},
			wantVar: "APP_TIMEZONE",
		},
		{
			name: "idle conns greater than open conns",
			env: map[string]string{
				"APP_NAME":          "warehouse-api",
				"DATABASE_URL":      "postgres://u:p@h/db",
				"DB_MAX_OPEN_CONNS": "10",
				"DB_MAX_IDLE_CONNS": "20",
			},
			wantVar: "DB_MAX_IDLE_CONNS",
		},
		{
			name: "zero duration",
			env: map[string]string{
				"APP_NAME":             "warehouse-api",
				"DATABASE_URL":         "postgres://u:p@h/db",
				"OUTBOX_POLL_INTERVAL": "0s",
			},
			wantVar: "OUTBOX_POLL_INTERVAL",
		},
		{
			name: "negative duration",
			env: map[string]string{
				"APP_NAME":         "warehouse-api",
				"DATABASE_URL":     "postgres://u:p@h/db",
				"SHUTDOWN_TIMEOUT": "-5s",
			},
			wantVar: "SHUTDOWN_TIMEOUT",
		},
		{
			name: "negative DB_CONN_MAX_LIFETIME",
			env: map[string]string{
				"APP_NAME":             "warehouse-api",
				"DATABASE_URL":         "postgres://u:p@h/db",
				"DB_CONN_MAX_LIFETIME": "-1m",
			},
			wantVar: "DB_CONN_MAX_LIFETIME",
		},
		{
			name: "unknown LOG_LEVEL",
			env: map[string]string{
				"APP_NAME":     "warehouse-api",
				"DATABASE_URL": "postgres://u:p@h/db",
				"LOG_LEVEL":    "verbose",
			},
			wantVar: "LOG_LEVEL",
		},
		{
			name: "backoff base greater than max",
			env: map[string]string{
				"APP_NAME":            "warehouse-api",
				"DATABASE_URL":        "postgres://u:p@h/db",
				"OUTBOX_BACKOFF_BASE": "15m",
				"OUTBOX_BACKOFF_MAX":  "5m",
			},
			wantVar: "OUTBOX_BACKOFF_BASE",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := config.LoadFrom(mapLookup(tc.env))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantVar)
		})
	}
}

func TestLoadFrom_ZeroConnMaxLifetimeAllowed(t *testing.T) {
	t.Parallel()

	cfg, err := config.LoadFrom(mapLookup(map[string]string{
		"APP_NAME":             "warehouse-api",
		"DATABASE_URL":         "postgres://u:p@h/db",
		"DB_CONN_MAX_LIFETIME": "0s",
	}))
	require.NoError(t, err)
	assert.Equal(t, time.Duration(0), cfg.DB.ConnMaxLifetime)
}

func TestLoadFrom_DoesNotLeakDatabaseURL(t *testing.T) {
	t.Parallel()

	_, err := config.LoadFrom(mapLookup(map[string]string{
		"APP_NAME":          "warehouse-api",
		"DATABASE_URL":      "postgres://u:s3cret@h/db",
		"DB_MAX_OPEN_CONNS": "0",
	}))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DB_MAX_OPEN_CONNS")
	assert.False(t, strings.Contains(err.Error(), "s3cret"), "error must not leak DATABASE_URL secret")
}

func TestLoadFrom_DatabaseURLWithEncodedSpecialChars(t *testing.T) {
	t.Parallel()

	// Password `P@ss:w/rd#1?%&$ 'x"!\` percent-encoded.
	dbURL := `postgres://app:P%40ss%3Aw%2Frd%231%3F%25&$%20'x%22%21%5C@db.internal:5432/yuli?sslmode=require`
	cfg, err := config.LoadFrom(mapLookup(map[string]string{
		"APP_NAME":     "warehouse-api",
		"DATABASE_URL": dbURL,
	}))
	require.NoError(t, err)
	assert.Equal(t, dbURL, cfg.DB.URL, "DATABASE_URL must be passed through unchanged")
}

func TestLoadFrom_InvalidDatabaseURL(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		url     string
		secret  string
		wantMsg string
	}{
		{name: "raw slash in password", url: "postgres://app:ab/cd@localhost:5432/yuli", secret: "ab/cd", wantMsg: "percent-encode"},
		{name: "raw hash in password", url: "postgres://app:ab#cd@localhost:5432/yuli", secret: "ab#cd", wantMsg: "percent-encode"},
		{name: "raw question mark in password", url: "postgres://app:ab?cd@localhost:5432/yuli", secret: "ab?cd", wantMsg: "percent-encode"},
		{name: "numeric password with raw slash parses as host app", url: "postgres://app:12/34@localhost:5432/yuli", secret: "12/34", wantMsg: "not encoded"},
		{name: "numeric password with raw question mark", url: "postgres://app:12?34@localhost:5432/yuli", secret: "12?34", wantMsg: "not encoded"},
		{name: "numeric password with raw hash", url: "postgres://app:12#34@localhost:5432/yuli", secret: "12#34", wantMsg: "not encoded"},
		{name: "raw @ and slash in password", url: "postgres://app:P@ss/w0rd@localhost:5432/yuli", secret: "ss/w0rd", wantMsg: "not encoded"},
		{name: "raw @ and question mark in password", url: "postgres://app:P@ss?w0rd@localhost:5432/yuli", secret: "ss?w0rd", wantMsg: "not encoded"},
		{name: "raw @ and hash in password", url: "postgres://app:P@ss#w0rd@localhost:5432/yuli", secret: "ss#w0rd", wantMsg: "not encoded"},
		{name: "numeric password with raw question mark and equals", url: "postgres://app:12?c=d@localhost:5432/yuli", secret: "12?c=d", wantMsg: "not encoded"},
		{name: "raw @, question mark and equals in password", url: "postgres://app:P@ss?c=d@localhost:5432/yuli", secret: "ss?c=d", wantMsg: "not encoded"},
		{name: "raw @ in a query value", url: "postgres://localhost:5432/yuli?application_name=a@b", wantMsg: "%40"},
		{name: "invalid percent escape", url: "postgres://app:ab%zzcd@localhost:5432/yuli", secret: "ab%zzcd", wantMsg: "percent-encode"},
		{name: "wrong scheme", url: "mysql://app:s3cret@localhost:3306/yuli", secret: "s3cret", wantMsg: "scheme"},
		{name: "key-value DSN", url: "host=localhost user=app password=s3cret dbname=yuli", secret: "s3cret", wantMsg: "scheme"},
		{name: "missing host", url: "postgres:///yuli", wantMsg: "host"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := config.LoadFrom(mapLookup(map[string]string{
				"APP_NAME":     "warehouse-api",
				"DATABASE_URL": tc.url,
			}))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "DATABASE_URL")
			assert.Contains(t, err.Error(), tc.wantMsg)
			if tc.secret != "" {
				assert.NotContains(t, err.Error(), tc.secret, "error must not leak the password")
			}
		})
	}
}

func TestLoadFrom_ValidDatabaseURLs(t *testing.T) {
	t.Parallel()

	urls := map[string]string{
		// Output of the encode command in docs/architecture/platform.md section 3 for
		// the password `P@ss:w/rd#1?%&$ 'x"!\~[]{}+=,;<>|^` + "`" + `€`.
		"documented encode command":  "postgres://app:P%40ss%3Aw%2Frd%231%3F%25%26%24%20%27x%22%21%5C~%5B%5D%7B%7D%2B%3D%2C%3B%3C%3E%7C%5E%60%E2%82%AC@localhost:5432/yuli",
		"postgresql scheme":          "postgresql://app:secret@localhost:5432/yuli",
		"IPv6 host":                  "postgres://app:secret@[::1]:5432/yuli",
		"multiple hosts":             "postgres://app:secret@h1:5432,h2:5432/yuli?target_session_attrs=read-write",
		"raw @ in password":          "postgres://app:p@ss@localhost:5432/yuli",
		"no password":                "postgres://app@localhost:5432/yuli",
		"unix socket in host query":  "postgres://app:secret@/yuli?host=/var/run/postgresql",
		"socket without user info":   "postgres:///yuli?host=/tmp",
		"encoded database name":      "postgres://app:secret@localhost:5432/db%40x",
		"encoded @ in a query value": "postgres://localhost:5432/yuli?application_name=a%40b",
	}
	for name, dbURL := range urls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := config.LoadFrom(mapLookup(map[string]string{
				"APP_NAME":     "warehouse-api",
				"DATABASE_URL": dbURL,
			}))
			require.NoError(t, err)
		})
	}
}
