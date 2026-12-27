// Command worker runs the warehouse-api outbox relay and event consumers.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/bootstrap"
	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "warehouse-worker: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log, err := logger.New(logger.Config{
		Env:     cfg.App.Env,
		Level:   cfg.Log.Level,
		Service: cfg.App.Name,
	})
	if err != nil {
		return err
	}
	defer func() { _ = log.Sync() }()

	db, err := database.Open(ctx, cfg.DB, log)
	if err != nil {
		log.Error("failed to open database", zap.Error(err))
		return err
	}
	defer func() {
		if closeErr := database.Close(db); closeErr != nil {
			log.Error("failed to close database", zap.Error(closeErr))
		}
	}()

	w := platform.NewWorker(cfg.Config, log, db)
	if err := bootstrap.RegisterConsumers(w); err != nil {
		log.Error("failed to register consumers", zap.Error(err))
		return err
	}

	if err := w.Run(ctx); err != nil {
		log.Error("worker exited with error", zap.Error(err))
		return err
	}

	return nil
}
