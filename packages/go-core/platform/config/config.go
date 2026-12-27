// Package config loads process configuration from the environment (docs/architecture/platform.md section 3).
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

// Config holds shared platform configuration for a backend process.
type Config struct {
	App    App
	HTTP   HTTP
	DB     DB
	Log    Log
	Outbox Outbox
}

// App holds application-level identity and lifecycle settings.
type App struct {
	Env             string         // "development" | "staging" | "production"
	Name            string         // service name in logs, e.g. "warehouse-api"
	Timezone        *time.Location // business timezone, for document number periods
	ShutdownTimeout time.Duration
}

// HTTP holds HTTP server listener and timeout settings.
type HTTP struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	BodyLimit    int // bytes
}

// DB holds PostgreSQL connection and pool settings.
type DB struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// Log holds logging configuration.
type Log struct {
	Level string // empty = pkg/logger default
}

// Outbox holds outbox relay and dispatcher polling settings.
type Outbox struct {
	PollInterval time.Duration
	BatchSize    int
	MaxAttempts  int
	BackoffBase  time.Duration
	BackoffMax   time.Duration
}

// Load reads configuration from the process environment, applies defaults, and validates all fields.
// Any error returned names every missing required or invalid variable.
func Load() (Config, error) {
	return LoadFrom(os.LookupEnv)
}

// LoadFrom is identical to Load, using lookup as the variable source (for tests).
func LoadFrom(lookup func(key string) (string, bool)) (Config, error) {
	if lookup == nil {
		lookup = func(string) (string, bool) { return "", false }
	}

	var errs []error

	appEnv := stringOrDefault(lookup, "APP_ENV", "development")
	switch appEnv {
	case "development", "staging", "production":
	default:
		errs = append(errs, fmt.Errorf("config: APP_ENV: must be development, staging, or production, got %q", appEnv))
	}

	appName := requiredString(lookup, "APP_NAME", &errs)
	appTimezone := locationOrDefault(lookup, "APP_TIMEZONE", "Asia/Jakarta", &errs)
	shutdownTimeout, _ := durationOrDefault(lookup, "SHUTDOWN_TIMEOUT", 15*time.Second, false, &errs)

	httpAddr := stringOrDefault(lookup, "HTTP_ADDR", ":8080")
	httpReadTimeout, _ := durationOrDefault(lookup, "HTTP_READ_TIMEOUT", 15*time.Second, false, &errs)
	httpWriteTimeout, _ := durationOrDefault(lookup, "HTTP_WRITE_TIMEOUT", 30*time.Second, false, &errs)
	httpBodyLimit, _ := positiveIntOrDefault(lookup, "HTTP_BODY_LIMIT", 4194304, &errs)

	dbURL := requiredString(lookup, "DATABASE_URL", &errs)
	if dbURL != "" {
		if err := validateDatabaseURL(dbURL); err != nil {
			errs = append(errs, err)
		}
	}
	dbMaxOpenConns, openOK := positiveIntOrDefault(lookup, "DB_MAX_OPEN_CONNS", 20, &errs)
	dbMaxIdleConns, idleOK := positiveIntOrDefault(lookup, "DB_MAX_IDLE_CONNS", 5, &errs)
	if openOK && idleOK && dbMaxIdleConns > dbMaxOpenConns {
		errs = append(errs, fmt.Errorf("config: DB_MAX_IDLE_CONNS (%d) must not exceed DB_MAX_OPEN_CONNS (%d)", dbMaxIdleConns, dbMaxOpenConns))
	}
	dbConnMaxLifetime, _ := durationOrDefault(lookup, "DB_CONN_MAX_LIFETIME", 30*time.Minute, true, &errs)

	logLevel := stringOrDefault(lookup, "LOG_LEVEL", "")
	switch logLevel {
	case "", "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("config: LOG_LEVEL: must be debug, info, warn, or error, got %q", logLevel))
	}

	outboxPollInterval, _ := durationOrDefault(lookup, "OUTBOX_POLL_INTERVAL", time.Second, false, &errs)
	outboxBatchSize, _ := positiveIntOrDefault(lookup, "OUTBOX_BATCH_SIZE", 100, &errs)
	outboxMaxAttempts, _ := positiveIntOrDefault(lookup, "OUTBOX_MAX_ATTEMPTS", 10, &errs)
	outboxBackoffBase, baseOK := durationOrDefault(lookup, "OUTBOX_BACKOFF_BASE", 2*time.Second, false, &errs)
	outboxBackoffMax, maxOK := durationOrDefault(lookup, "OUTBOX_BACKOFF_MAX", 10*time.Minute, false, &errs)
	if baseOK && maxOK && outboxBackoffBase > outboxBackoffMax {
		errs = append(errs, fmt.Errorf("config: OUTBOX_BACKOFF_BASE (%s) must not exceed OUTBOX_BACKOFF_MAX (%s)", outboxBackoffBase, outboxBackoffMax))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return Config{
		App: App{
			Env:             appEnv,
			Name:            appName,
			Timezone:        appTimezone,
			ShutdownTimeout: shutdownTimeout,
		},
		HTTP: HTTP{
			Addr:         httpAddr,
			ReadTimeout:  httpReadTimeout,
			WriteTimeout: httpWriteTimeout,
			BodyLimit:    httpBodyLimit,
		},
		DB: DB{
			URL:             dbURL,
			MaxOpenConns:    dbMaxOpenConns,
			MaxIdleConns:    dbMaxIdleConns,
			ConnMaxLifetime: dbConnMaxLifetime,
		},
		Log: Log{
			Level: logLevel,
		},
		Outbox: Outbox{
			PollInterval: outboxPollInterval,
			BatchSize:    outboxBatchSize,
			MaxAttempts:  outboxMaxAttempts,
			BackoffBase:  outboxBackoffBase,
			BackoffMax:   outboxBackoffMax,
		},
	}, nil
}

func stringOrDefault(lookup func(string) (string, bool), key, def string) string {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return def
	}
	return val
}

func requiredString(lookup func(string) (string, bool), key string, errs *[]error) string {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		*errs = append(*errs, fmt.Errorf("config: %s is required", key))
		return ""
	}
	return val
}

func positiveIntOrDefault(lookup func(string) (string, bool), key string, def int, errs *[]error) (int, bool) {
	raw, ok := lookup(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return def, true
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("config: %s: invalid integer %q: %w", key, raw, err))
		return 0, false
	}
	if val <= 0 {
		*errs = append(*errs, fmt.Errorf("config: %s: must be greater than 0, got %d", key, val))
		return 0, false
	}
	return val, true
}

func durationOrDefault(lookup func(string) (string, bool), key string, def time.Duration, allowZero bool, errs *[]error) (time.Duration, bool) {
	raw, ok := lookup(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return def, true
	}
	val, err := time.ParseDuration(raw)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("config: %s: invalid duration %q: %w", key, raw, err))
		return 0, false
	}
	if allowZero && val < 0 {
		*errs = append(*errs, fmt.Errorf("config: %s: must not be negative, got %s", key, val))
		return 0, false
	}
	if !allowZero && val <= 0 {
		*errs = append(*errs, fmt.Errorf("config: %s: must be greater than 0, got %s", key, val))
		return 0, false
	}
	return val, true
}

func locationOrDefault(lookup func(string) (string, bool), key, def string, errs *[]error) *time.Location {
	raw, ok := lookup(key)
	if !ok || strings.TrimSpace(raw) == "" {
		raw = def
	}
	loc, err := time.LoadLocation(raw)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("config: %s: invalid timezone %q: %w", key, raw, err))
		return nil
	}
	return loc
}

// databaseURLHint explains how to put reserved characters into DATABASE_URL credentials.
const databaseURLHint = "percent-encode reserved characters in the user name and password " +
	"(for example @ as %40, : as %3A, / as %2F, ? as %3F, # as %23, % as %25, space as %20)"

// validateDatabaseURL checks that raw is a postgres:// URL with a host (in the authority, or a
// unix socket directory in the host query parameter). Its errors never include raw or any part
// of it, because the URL holds the database password.
func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		// url.Parse errors quote the URL or the fragment around the password; drop them.
		return fmt.Errorf("config: DATABASE_URL: not a valid URL; %s", databaseURLHint)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return errors.New("config: DATABASE_URL: scheme must be postgres:// or postgresql://")
	}
	if credentialsSpilled(u) {
		return fmt.Errorf("config: DATABASE_URL: credentials are not encoded; %s", databaseURLHint)
	}
	if u.Host == "" && u.Query().Get("host") == "" {
		return errors.New("config: DATABASE_URL: host is missing")
	}
	return nil
}

// credentialsSpilled reports whether an unencoded / ? or # in the password ended the authority
// early, which pushes the rest of the credentials and the real @host into the path, query, or
// fragment. It runs even when the URL has user info: in P@ss/w0rd the first @ fills the user info
// with password P and host ss, and the real @localhost still lands in the path. An @ after = in the first query parameter is a parameter value
// (for example application_name=a@b), not spilled credentials.
func credentialsSpilled(u *url.URL) bool {
	if strings.Contains(u.EscapedPath(), "@") || strings.Contains(u.Fragment, "@") {
		return true
	}
	first, _, _ := strings.Cut(u.RawQuery, "&")
	at := strings.Index(first, "@")
	return at >= 0 && !strings.Contains(first[:at], "=")
}
