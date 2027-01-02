// Package platform provides shared infrastructure helpers for system backend apps
// (docs/architecture/platform.md section 9).
package platform

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/docnumber"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

const requestIDHeader = "X-Request-ID"

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,100}$`)

// App holds the shared HTTP server, database, and platform services started by a system API binary.
type App struct {
	Config    config.Config
	Log       *zap.Logger
	DB        *gorm.DB
	Tx        trx.Manager
	Outbox    outbox.Publisher
	Audit     audit.Recorder
	DocNumber docnumber.Generator
	Services  *Services
	HTTP      *fiber.App
	API       fiber.Router
}

// NewApp constructs an App with global recovery, request ID, security headers, request logging,
// health probes, and the /api/v1 router group.
func NewApp(cfg config.Config, log *zap.Logger, db *gorm.DB) *App {
	if log == nil {
		log = zap.NewNop()
	}

	fiberCfg := fiber.Config{
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		BodyLimit:    cfg.HTTP.BodyLimit,
		ErrorHandler: errorHandler(log),
	}
	if len(cfg.HTTP.TrustedProxies) > 0 {
		fiberCfg.TrustProxy = true
		fiberCfg.ProxyHeader = fiber.HeaderXForwardedFor
		fiberCfg.EnableIPValidation = true
		fiberCfg.TrustProxyConfig = fiber.TrustProxyConfig{
			Proxies: cfg.HTTP.TrustedProxies,
		}
	}

	httpApp := fiber.New(fiberCfg)

	httpApp.Use(recover.New())
	httpApp.Use(requestIDMiddleware())
	httpApp.Use(securityHeadersMiddleware())
	httpApp.Use(requestLoggerMiddleware(log))

	httpApp.Get("/healthz", healthzHandler())
	httpApp.Get("/readyz", readyzHandler(db, log))

	return &App{
		Config:    cfg,
		Log:       log,
		DB:        db,
		Tx:        trx.NewGormManager(db),
		Outbox:    outbox.NewPublisher(db),
		Audit:     audit.NewRecorder(db),
		DocNumber: docnumber.NewGenerator(db, cfg.App.Timezone),
		Services:  NewServices(),
		HTTP:      httpApp,
		API:       httpApp.Group("/api/v1"),
	}
}

// Listen starts the HTTP server and blocks until ctx is canceled or the server exits.
// On context cancellation, it performs a graceful shutdown within Config.App.ShutdownTimeout.
func (a *App) Listen(ctx context.Context) error {
	if ctx.Err() != nil {
		return nil
	}

	ln, err := net.Listen("tcp", a.Config.HTTP.Addr)
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.HTTP.Listener(ln, fiber.ListenConfig{
			DisableStartupMessage: true,
		})
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownErr := a.HTTP.ShutdownWithTimeout(a.Config.App.ShutdownTimeout)
		_ = ln.Close()
		<-errCh
		return shutdownErr
	}
}

func requestIDMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		reqID := strings.TrimSpace(c.Get(requestIDHeader))
		if !requestIDPattern.MatchString(reqID) {
			reqID = idgen.New()
		}
		c.Set(requestIDHeader, reqID)
		contextutil.SetRequestID(c, reqID)
		return c.Next()
	}
}

func requestLoggerMiddleware(log *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		status := c.Response().StatusCode()
		if err != nil {
			var fe *fiber.Error
			if errors.As(err, &fe) {
				status = fe.Code
			} else {
				status = fiber.StatusInternalServerError
			}
		}

		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Int64("latency_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", contextutil.RequestID(c.Context())),
		}

		if status >= fiber.StatusInternalServerError {
			log.Error("http request", fields...)
		} else {
			log.Info("http request", fields...)
		}

		return err
	}
}
