// Package platform wires shared backend infrastructure (config, database, outbox, eventbus).
package platform

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/eventbus"
)

// Worker runs background outbox relay and eventbus consumers for a system process.
type Worker struct {
	Config   config.Config
	Log      *zap.Logger
	DB       *gorm.DB
	Tx       trx.Manager
	Bus      *eventbus.Bus
	Services *Services
}

// NewWorker constructs a Worker from loaded configuration, logger, and database connection.
func NewWorker(cfg config.Config, log *zap.Logger, db *gorm.DB) *Worker {
	if log == nil {
		log = zap.NewNop()
	}
	tx := trx.NewGormManager(db)
	return &Worker{
		Config:   cfg,
		Log:      log,
		DB:       db,
		Tx:       tx,
		Bus:      eventbus.New(db, tx, cfg.Outbox, log),
		Services: NewServices(),
	}
}

// Run executes Bus.Run until ctx is cancelled, then waits up to ShutdownTimeout for
// in-flight work to finish.
func (w *Worker) Run(ctx context.Context) error {
	done := make(chan error, 1)
	go func() {
		done <- w.Bus.Run(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}

	timeout := w.Config.App.ShutdownTimeout
	if timeout <= 0 {
		return <-done
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case err := <-done:
		return err
	case <-timer.C:
		return fmt.Errorf("platform: worker shutdown timed out after %s", timeout)
	}
}
