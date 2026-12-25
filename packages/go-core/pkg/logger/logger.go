// Package logger builds the Zap logger (go-logging.md).
//
// Production writes JSON to stdout so the platform collects it; development
// writes human-readable console output. Pass the returned *zap.Logger into
// constructors; business logic never uses a package-level logger.
package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config configures the logger.
type Config struct {
	// Env is "development" for console output and debug level; anything else is production.
	Env string
	// Level overrides the default level ("debug", "info", "warn", "error"). Empty keeps the default.
	Level string
	// Service is added to every entry as the "service" field, for example "warehouse-api".
	Service string
}

// New builds a logger from cfg.
func New(cfg Config) (*zap.Logger, error) {
	dev := cfg.Env == "development"

	level := zapcore.InfoLevel
	if dev {
		level = zapcore.DebugLevel
	}
	if cfg.Level != "" {
		parsed, err := zapcore.ParseLevel(cfg.Level)
		if err != nil {
			return nil, err
		}
		level = parsed
	}

	var encoder zapcore.Encoder
	if dev {
		encCfg := zap.NewDevelopmentEncoderConfig()
		encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
		encCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encCfg)
	} else {
		encCfg := zap.NewProductionEncoderConfig()
		encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
		encCfg.TimeKey = "time"
		encoder = zapcore.NewJSONEncoder(encCfg)
	}

	core := zapcore.NewCore(encoder, zapcore.Lock(os.Stdout), level)
	opts := []zap.Option{zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel)}
	log := zap.New(core, opts...)
	if cfg.Service != "" {
		log = log.With(zap.String("service", cfg.Service))
	}
	return log, nil
}

// Nop returns a logger that discards everything, for tests.
func Nop() *zap.Logger { return zap.NewNop() }
