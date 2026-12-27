// Package database opens and manages the PostgreSQL GORM connection pool (docs/architecture/platform.md section 4.1).
package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

const slowQueryThreshold = 200 * time.Millisecond

func init() {
	// GORM's Scan() temporarily replaces db.Logger with logger.Recorder, which delegates
	// parameter filtering to RecorderParamsFilter.
	gormlogger.RecorderParamsFilter = func(_ context.Context, sql string, _ ...any) (string, []any) {
		return sql, nil
	}
}

// Open opens a PostgreSQL connection via GORM, configures the connection pool from cfg,
// attaches a Zap-backed GORM logger, and verifies connectivity with PingContext.
func Open(ctx context.Context, cfg config.DB, log *zap.Logger) (*gorm.DB, error) {
	if log == nil {
		log = zap.NewNop()
	}

	db, err := gorm.Open(postgres.Open(cfg.URL), &gorm.Config{
		Logger:               newZapGormLogger(log),
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, sanitizeError("database: open", err, cfg.URL)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, sanitizeError("database: open", err, cfg.URL)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, sanitizeError("database: open", err, cfg.URL)
	}

	return db, nil
}

// Ping verifies database connectivity for readiness checks (/readyz).
func Ping(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New("database: ping: db is nil")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("database: ping: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database: ping: %w", err)
	}
	return nil
}

// Close closes the underlying database connection pool.
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("database: close: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("database: close: %w", err)
	}
	return nil
}

func sanitizeError(prefix string, err error, dsn string) error {
	msg := err.Error()
	redacted := false

	if dsn != "" && strings.Contains(msg, dsn) {
		msg = strings.ReplaceAll(msg, dsn, "[REDACTED]")
		redacted = true
	}

	if parsed, parseErr := url.Parse(dsn); parseErr == nil && parsed.User != nil {
		// Redact both the decoded password and its percent-encoded form as written in dsn,
		// longer first: one can contain the other (password Xy9%2 is written Xy9%252).
		if pass, hasPass := parsed.User.Password(); hasPass && pass != "" {
			secrets := []string{pass, rawPassword(dsn)}
			if len(secrets[1]) > len(secrets[0]) {
				secrets[0], secrets[1] = secrets[1], secrets[0]
			}
			for _, secret := range secrets {
				if secret != "" && strings.Contains(msg, secret) {
					msg = strings.ReplaceAll(msg, secret, "[REDACTED]")
					redacted = true
				}
			}
		}
	}

	if redacted {
		return fmt.Errorf("%s: %s", prefix, msg)
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// rawPassword returns the password exactly as written (still percent-encoded) in a URL DSN,
// or "" when there is none.
func rawPassword(dsn string) string {
	_, rest, ok := strings.Cut(dsn, "://")
	if !ok {
		return ""
	}
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	at := strings.LastIndex(rest, "@")
	if at < 0 {
		return ""
	}
	_, pass, ok := strings.Cut(rest[:at], ":")
	if !ok {
		return ""
	}
	return pass
}

type zapGormLogger struct {
	log   *zap.Logger
	level gormlogger.LogLevel
}

func newZapGormLogger(log *zap.Logger) *zapGormLogger {
	return &zapGormLogger{
		log:   log,
		level: gormlogger.Info,
	}
}

func (l *zapGormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	cp := *l
	cp.level = level
	return &cp
}

func (l *zapGormLogger) Info(_ context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Info {
		l.log.Info(fmt.Sprintf(msg, data...))
	}
}

func (l *zapGormLogger) Warn(_ context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Warn {
		l.log.Warn(fmt.Sprintf(msg, data...))
	}
}

func (l *zapGormLogger) Error(_ context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Error {
		l.log.Error(fmt.Sprintf(msg, data...))
	}
}

func (l *zapGormLogger) Trace(_ context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if l.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound) && l.level >= gormlogger.Error:
		l.log.Error("gorm query error",
			zap.Error(err),
			zap.Duration("elapsed", elapsed),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	case elapsed > slowQueryThreshold && l.level >= gormlogger.Warn:
		l.log.Warn("gorm slow query",
			zap.Duration("elapsed", elapsed),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	case l.level >= gormlogger.Info:
		l.log.Debug("gorm query",
			zap.Duration("elapsed", elapsed),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	}
}

// ParamsFilter strips bound parameter values so secrets and PII are never written to SQL logs.
func (l *zapGormLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}
