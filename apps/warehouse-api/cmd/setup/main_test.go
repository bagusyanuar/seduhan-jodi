package main

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/apps/warehouse-api/internal/bootstrap"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org"
)

type fakeSetupRunner struct {
	runSetupFn  func(ctx context.Context, opts org.Options, in org.SetupInput) (org.SetupResult, error)
	reconcileFn func(ctx context.Context, opts org.Options) ([]string, error)
}

func (f fakeSetupRunner) RunSetup(ctx context.Context, opts org.Options, in org.SetupInput) (org.SetupResult, error) {
	return f.runSetupFn(ctx, opts, in)
}

func (f fakeSetupRunner) ReconcileBuiltinRoles(ctx context.Context, opts org.Options) ([]string, error) {
	return f.reconcileFn(ctx, opts)
}

func TestParseFlags(t *testing.T) {
	t.Run("missing required flags", func(t *testing.T) {
		var stderr bytes.Buffer
		_, err := parseFlags([]string{"--company-name", "Yuli"}, &stderr)
		require.Error(t, err)
		assert.ErrorIs(t, err, errUsage)
	})

	t.Run("valid setup flags", func(t *testing.T) {
		var stderr bytes.Buffer
		f, err := parseFlags([]string{
			"--company-name", "Yuli",
			"--location-code", "GDG",
			"--location-name", "Gudang Utama",
			"--owner-name", "Owner",
			"--owner-username", "owner",
			"--owner-email", "owner@yuli.id",
		}, &stderr)
		require.NoError(t, err)
		assert.Equal(t, "Yuli", f.companyName)
		assert.Equal(t, "GDG", f.locationCode)
		assert.Equal(t, "Gudang Utama", f.locationName)
		assert.Equal(t, "Owner", f.ownerName)
		assert.Equal(t, "owner", f.ownerUsername)
		assert.Equal(t, "owner@yuli.id", f.ownerEmail)
		assert.False(t, f.reconcile)
	})

	t.Run("reconcile does not require setup flags", func(t *testing.T) {
		var stderr bytes.Buffer
		f, err := parseFlags([]string{"--reconcile"}, &stderr)
		require.NoError(t, err)
		assert.True(t, f.reconcile)
	})
}

func TestExecute(t *testing.T) {
	opts := bootstrap.OrgOptions()

	t.Run("prints temporary password once with warning", func(t *testing.T) {
		var stdout bytes.Buffer
		runner := fakeSetupRunner{
			runSetupFn: func(_ context.Context, gotOpts org.Options, in org.SetupInput) (org.SetupResult, error) {
				assert.Equal(t, opts.BuiltinRoles, gotOpts.BuiltinRoles)
				assert.Equal(t, opts.LocationType, in.LocationType)
				return org.SetupResult{
					CompanyID:         "comp-1",
					LocationID:        "loc-1",
					OwnerID:           "owner-1",
					TemporaryPassword: "Abc#2345XyZw",
				}, nil
			},
		}

		err := execute(context.Background(), setupFlags{
			companyName:   "Yuli",
			locationCode:  "GDG",
			locationName:  "Gudang Utama",
			ownerName:     "Owner",
			ownerUsername: "owner",
		}, runner, opts, &stdout)
		require.NoError(t, err)
		out := stdout.String()
		assert.Contains(t, out, "Abc#2345XyZw")
		assert.Contains(t, out, "will not be shown again")
	})

	t.Run("propagates ErrAlreadySetUp", func(t *testing.T) {
		var stdout bytes.Buffer
		runner := fakeSetupRunner{
			runSetupFn: func(context.Context, org.Options, org.SetupInput) (org.SetupResult, error) {
				return org.SetupResult{}, org.ErrAlreadySetUp
			},
		}

		err := execute(context.Background(), setupFlags{
			companyName:   "Yuli",
			locationCode:  "GDG",
			locationName:  "Gudang Utama",
			ownerName:     "Owner",
			ownerUsername: "owner",
		}, runner, opts, &stdout)
		assert.True(t, errors.Is(err, org.ErrAlreadySetUp))
		assert.Empty(t, stdout.String())
	})

	t.Run("reconcile prints created roles", func(t *testing.T) {
		var stdout bytes.Buffer
		runner := fakeSetupRunner{
			reconcileFn: func(context.Context, org.Options) ([]string, error) {
				return []string{"finance", "purchasing"}, nil
			},
		}

		err := execute(context.Background(), setupFlags{reconcile: true}, runner, opts, &stdout)
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "finance, purchasing")
	})

	t.Run("reconcile prints no-op message", func(t *testing.T) {
		var stdout bytes.Buffer
		runner := fakeSetupRunner{
			reconcileFn: func(context.Context, org.Options) ([]string, error) {
				return nil, nil
			},
		}

		err := execute(context.Background(), setupFlags{reconcile: true}, runner, opts, &stdout)
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "No missing built-in roles.")
	})
}
