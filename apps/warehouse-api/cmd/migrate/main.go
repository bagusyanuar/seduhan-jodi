// Command migrate runs per-module database migrations for warehouse-api.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/bootstrap"
	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

const usageText = `Usage:
  migrate up
  migrate status
  migrate down <module> <steps> [--yes-production]
  migrate force <module> <version> [--yes-production]`

type migrateAction string

const (
	actionUp     migrateAction = "up"
	actionStatus migrateAction = "status"
	actionDown   migrateAction = "down"
	actionForce  migrateAction = "force"
)

type migrateCommand struct {
	action  migrateAction
	module  string
	steps   int
	version int
}

var errUsage = errors.New("invalid arguments")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintf(os.Stderr, "%v\n\n%s\n", err, usageText)
		} else {
			fmt.Fprintf(os.Stderr, "warehouse-migrate: %v\n", err)
		}
		os.Exit(1)
	}
}

func parseMigrateArgs(args []string, appEnv string) (migrateCommand, error) {
	var yesProduction bool
	positional := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--yes-production" {
			yesProduction = true
			continue
		}
		if strings.HasPrefix(arg, "-") {
			return migrateCommand{}, fmt.Errorf("%w: unknown flag %q", errUsage, arg)
		}
		positional = append(positional, arg)
	}

	if len(positional) == 0 {
		return migrateCommand{}, fmt.Errorf("%w: missing subcommand", errUsage)
	}

	switch migrateAction(positional[0]) {
	case actionUp:
		if len(positional) != 1 {
			return migrateCommand{}, fmt.Errorf("%w: up takes no arguments", errUsage)
		}
		return migrateCommand{action: actionUp}, nil

	case actionStatus:
		if len(positional) != 1 {
			return migrateCommand{}, fmt.Errorf("%w: status takes no arguments", errUsage)
		}
		return migrateCommand{action: actionStatus}, nil

	case actionDown:
		if len(positional) != 3 {
			return migrateCommand{}, fmt.Errorf("%w: down requires <module> <steps>", errUsage)
		}
		steps, err := strconv.Atoi(positional[2])
		if err != nil || steps <= 0 {
			return migrateCommand{}, fmt.Errorf("%w: steps must be a positive integer", errUsage)
		}
		if appEnv == "production" && !yesProduction {
			return migrateCommand{}, errors.New("down is refused when APP_ENV=production without --yes-production")
		}
		return migrateCommand{
			action: actionDown,
			module: positional[1],
			steps:  steps,
		}, nil

	case actionForce:
		if len(positional) != 3 {
			return migrateCommand{}, fmt.Errorf("%w: force requires <module> <version>", errUsage)
		}
		version, err := strconv.Atoi(positional[2])
		if err != nil {
			return migrateCommand{}, fmt.Errorf("%w: version must be an integer", errUsage)
		}
		if appEnv == "production" && !yesProduction {
			return migrateCommand{}, errors.New("force is refused when APP_ENV=production without --yes-production")
		}
		return migrateCommand{
			action:  actionForce,
			module:  positional[1],
			version: version,
		}, nil

	default:
		return migrateCommand{}, fmt.Errorf("%w: unknown subcommand %q", errUsage, positional[0])
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Validate subcommand shape early before loading full config when args are empty or malformed.
	if _, err := parseMigrateArgs(args, os.Getenv("APP_ENV")); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	cmd, err := parseMigrateArgs(args, cfg.App.Env)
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

	sqlDB, err := db.DB()
	if err != nil {
		log.Error("failed to get sql.DB", zap.Error(err))
		return err
	}

	runner, err := migrate.New(sqlDB, bootstrap.Migrations(), log)
	if err != nil {
		log.Error("failed to create migration runner", zap.Error(err))
		return err
	}

	switch cmd.action {
	case actionUp:
		return runner.Up(ctx)
	case actionStatus:
		statuses, err := runner.Status(ctx)
		if err != nil {
			return err
		}
		for _, s := range statuses {
			if _, err := fmt.Fprintf(os.Stdout, "%s\tversion=%d\tdirty=%t\n", s.Module, s.Version, s.Dirty); err != nil {
				return err
			}
		}
		return nil
	case actionDown:
		return runner.Down(ctx, cmd.module, cmd.steps)
	case actionForce:
		return runner.Force(ctx, cmd.module, cmd.version)
	default:
		return fmt.Errorf("%w: unknown subcommand %q", errUsage, cmd.action)
	}
}
