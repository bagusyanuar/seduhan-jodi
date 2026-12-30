// Command setup bootstraps the initial company, warehouse location, built-in roles,
// and first owner user for warehouse-api, or reconciles missing built-in roles.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/bootstrap"
	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
)

var errUsage = errors.New("invalid arguments")

type setupFlags struct {
	companyName   string
	locationCode  string
	locationName  string
	ownerName     string
	ownerUsername string
	ownerEmail    string
	reconcile     bool
}

type setupRunner interface {
	RunSetup(ctx context.Context, opts org.Options, in org.SetupInput) (org.SetupResult, error)
	ReconcileBuiltinRoles(ctx context.Context, opts org.Options) ([]string, error)
}

type dbSetupRunner struct {
	db *gorm.DB
}

func (r dbSetupRunner) RunSetup(ctx context.Context, opts org.Options, in org.SetupInput) (org.SetupResult, error) {
	return org.RunSetup(ctx, r.db, opts, in)
}

func (r dbSetupRunner) ReconcileBuiltinRoles(ctx context.Context, opts org.Options) ([]string, error) {
	return org.ReconcileBuiltinRoles(ctx, r.db, opts)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintf(os.Stderr, "%v\n", err)
		} else if errors.Is(err, org.ErrAlreadySetUp) {
			fmt.Fprintln(os.Stderr, "warehouse-setup: system is already set up (users already exist); no changes made")
		} else {
			fmt.Fprintf(os.Stderr, "warehouse-setup: %v\n", err)
		}
		os.Exit(1)
	}
}

func parseFlags(args []string, stderr io.Writer) (setupFlags, error) {
	var f setupFlags
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.companyName, "company-name", "", "Company display name (required)")
	fs.StringVar(&f.locationCode, "location-code", "", "Initial warehouse code, 2-10 uppercase alphanumeric chars (required)")
	fs.StringVar(&f.locationName, "location-name", "", "Initial warehouse name (required)")
	fs.StringVar(&f.ownerName, "owner-name", "", "First owner display name (required)")
	fs.StringVar(&f.ownerUsername, "owner-username", "", "First owner username (required)")
	fs.StringVar(&f.ownerEmail, "owner-email", "", "First owner email (optional)")
	fs.BoolVar(&f.reconcile, "reconcile", false, "Create missing built-in roles for the existing company")

	if err := fs.Parse(args); err != nil {
		return setupFlags{}, fmt.Errorf("%w: %v", errUsage, err)
	}
	if fs.NArg() > 0 {
		return setupFlags{}, fmt.Errorf("%w: unexpected positional arguments %v", errUsage, fs.Args())
	}

	if !f.reconcile {
		var missing []string
		if strings.TrimSpace(f.companyName) == "" {
			missing = append(missing, "--company-name")
		}
		if strings.TrimSpace(f.locationCode) == "" {
			missing = append(missing, "--location-code")
		}
		if strings.TrimSpace(f.locationName) == "" {
			missing = append(missing, "--location-name")
		}
		if strings.TrimSpace(f.ownerName) == "" {
			missing = append(missing, "--owner-name")
		}
		if strings.TrimSpace(f.ownerUsername) == "" {
			missing = append(missing, "--owner-username")
		}
		if len(missing) > 0 {
			return setupFlags{}, fmt.Errorf("%w: missing required flags: %s", errUsage, strings.Join(missing, ", "))
		}
	}

	return f, nil
}

func run(args []string, stdout, stderr io.Writer) error {
	flags, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}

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

	// Setup does not need JWT keys; do not load authkeys here.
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

	return execute(ctx, flags, dbSetupRunner{db: db}, bootstrap.OrgOptions(), stdout)
}

func execute(ctx context.Context, flags setupFlags, runner setupRunner, opts org.Options, stdout io.Writer) error {
	if flags.reconcile {
		created, err := runner.ReconcileBuiltinRoles(ctx, opts)
		if err != nil {
			return err
		}
		if len(created) == 0 {
			_, err = fmt.Fprintln(stdout, "No missing built-in roles.")
			return err
		}
		_, err = fmt.Fprintf(stdout, "Created built-in roles: %s\n", strings.Join(created, ", "))
		return err
	}

	res, err := runner.RunSetup(ctx, opts, org.SetupInput{
		CompanyName:   flags.companyName,
		LocationCode:  flags.locationCode,
		LocationName:  flags.locationName,
		LocationType:  opts.LocationType,
		OwnerName:     flags.ownerName,
		OwnerUsername: flags.ownerUsername,
		OwnerEmail:    flags.ownerEmail,
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(stdout,
		"Setup complete.\n"+
			"Company ID:  %s\n"+
			"Location ID: %s\n"+
			"Owner ID:    %s\n"+
			"Temporary Password: %s\n"+
			"IMPORTANT: Store this temporary password now. It will not be shown again, and the owner must change it on first login.\n",
		res.CompanyID,
		res.LocationID,
		res.OwnerID,
		res.TemporaryPassword,
	)
	return err
}
