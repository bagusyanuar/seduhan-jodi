package docnumber_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/docnumber"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

func openMigratedDB(t *testing.T) (*gorm.DB, trx.Manager) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             dsn,
		MaxOpenConns:    60,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)

	runner, err := migrate.New(sqlDB, []migrate.Module{migrations.Module("platform")}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	return db, trx.NewGormManager(db)
}

func cleanupSequences(t *testing.T, db *gorm.DB, companyIDs ...string) {
	t.Helper()
	t.Cleanup(func() {
		if len(companyIDs) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.doc_sequences WHERE company_id IN ?", companyIDs).Error
	})
}

func mustJakarta(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	return loc
}

func TestFormat(t *testing.T) {
	t.Parallel()

	wib := mustJakarta(t)
	jan2027 := time.Date(2027, time.January, 15, 10, 0, 0, 0, wib)

	cases := []struct {
		name   string
		prefix string
		t      time.Time
		loc    *time.Location
		n      int64
		want   string
	}{
		{
			name:   "padded 4 digits",
			prefix: "PO",
			t:      jan2027,
			loc:    wib,
			n:      3,
			want:   "PO-2701-0003",
		},
		{
			name:   "expands past 9999",
			prefix: "PO",
			t:      jan2027,
			loc:    wib,
			n:      10000,
			want:   "PO-2701-10000",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, docnumber.Format(tc.prefix, tc.t, tc.loc, tc.n))
		})
	}
}

func TestPeriod_UsesBusinessTimeZone(t *testing.T) {
	t.Parallel()

	wib := mustJakarta(t)
	// 2026-12-31 17:30 UTC is 2027-01-01 00:30 WIB.
	ts := time.Date(2026, time.December, 31, 17, 30, 0, 0, time.UTC)

	assert.Equal(t, "PO-2701-0001", docnumber.Format("PO", ts, wib, 1))
	assert.Equal(t, "PO-2612-0001", docnumber.Format("PO", ts, time.UTC, 1))
}

func TestNext_NoTransaction(t *testing.T) {
	t.Parallel()

	gen := docnumber.NewGenerator(nil, mustJakarta(t))
	_, err := gen.Next(context.Background(), idgen.New(), "PO", time.Now())
	require.ErrorIs(t, err, docnumber.ErrNoTransaction)
}

func TestNext_InvalidInput(t *testing.T) {
	t.Parallel()

	gen := docnumber.NewGenerator(nil, mustJakarta(t))
	validCompany := idgen.New()
	now := time.Now()

	cases := []struct {
		name      string
		companyID string
		prefix    string
	}{
		{name: "empty companyID", companyID: "", prefix: "PO"},
		{name: "whitespace companyID", companyID: "   ", prefix: "PO"},
		{name: "non-uuid companyID", companyID: "not-a-uuid", prefix: "PO"},
		{name: "empty prefix", companyID: validCompany, prefix: ""},
		{name: "prefix too short", companyID: validCompany, prefix: "P"},
		{name: "prefix too long", companyID: validCompany, prefix: "ABCDEFGHIJK"},
		{name: "lowercase prefix", companyID: validCompany, prefix: "po"},
		{name: "prefix with digits", companyID: validCompany, prefix: "PO1"},
		{name: "prefix with dash", companyID: validCompany, prefix: "PO-"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := gen.Next(context.Background(), tc.companyID, tc.prefix, now)
			require.ErrorIs(t, err, docnumber.ErrInvalidInput)
		})
	}
}

func TestNewGenerator_NilLocationPanics(t *testing.T) {
	t.Parallel()

	require.Panics(t, func() {
		docnumber.NewGenerator(nil, nil)
	})
}

func TestFormat_NilLocationPanics(t *testing.T) {
	t.Parallel()

	require.Panics(t, func() {
		docnumber.Format("PO", time.Now(), nil, 1)
	})
}

func TestNext_Sequential(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	wib := mustJakarta(t)
	gen := docnumber.NewGenerator(db, wib)

	companyID := idgen.New()
	cleanupSequences(t, db, companyID)

	ts := time.Date(2027, time.January, 5, 9, 0, 0, 0, wib)
	var got []string

	err := txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		for range 3 {
			num, err := gen.Next(txCtx, companyID, "PO", ts)
			if err != nil {
				return err
			}
			got = append(got, num)
		}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"PO-2701-0001", "PO-2701-0002", "PO-2701-0003"}, got)
}

func TestNext_Concurrent50(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	wib := mustJakarta(t)
	gen := docnumber.NewGenerator(db, wib)

	companyID := idgen.New()
	cleanupSequences(t, db, companyID)

	ts := time.Date(2027, time.January, 10, 12, 0, 0, 0, wib)
	const workers = 50

	results := make([]string, workers)
	errs := make([]error, workers)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			errs[idx] = txMgr.Execute(context.Background(), func(txCtx context.Context) error {
				num, err := gen.Next(txCtx, companyID, "PO", ts)
				if err != nil {
					return err
				}
				results[idx] = num
				return nil
			})
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "worker %d failed", i)
	}

	slices.Sort(results)
	expected := make([]string, workers)
	for i := range workers {
		expected[i] = fmt.Sprintf("PO-2701-%04d", i+1)
	}
	assert.Equal(t, expected, results)
}

func TestNext_RollbackLeavesNoGap(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	wib := mustJakarta(t)
	gen := docnumber.NewGenerator(db, wib)

	companyID := idgen.New()
	cleanupSequences(t, db, companyID)

	ts := time.Date(2027, time.January, 12, 8, 0, 0, 0, wib)
	sentinelErr := errors.New("force rollback")

	err := txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		num, err := gen.Next(txCtx, companyID, "PO", ts)
		if err != nil {
			return err
		}
		assert.Equal(t, "PO-2701-0001", num)
		return sentinelErr
	})
	require.ErrorIs(t, err, sentinelErr)

	var committed string
	err = txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		var nextErr error
		committed, nextErr = gen.Next(txCtx, companyID, "PO", ts)
		return nextErr
	})
	require.NoError(t, err)
	assert.Equal(t, "PO-2701-0001", committed)
}

func TestNext_NewPeriodRestarts(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	wib := mustJakarta(t)
	gen := docnumber.NewGenerator(db, wib)

	companyID := idgen.New()
	cleanupSequences(t, db, companyID)

	jan := time.Date(2027, time.January, 20, 10, 0, 0, 0, wib)
	feb := time.Date(2027, time.February, 1, 10, 0, 0, 0, wib)

	var janNum, febNum string
	err := txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		var nextErr error
		janNum, nextErr = gen.Next(txCtx, companyID, "PO", jan)
		if nextErr != nil {
			return nextErr
		}
		febNum, nextErr = gen.Next(txCtx, companyID, "PO", feb)
		return nextErr
	})
	require.NoError(t, err)
	assert.Equal(t, "PO-2701-0001", janNum)
	assert.Equal(t, "PO-2702-0001", febNum)
}

func TestNext_SeparateCounters(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	wib := mustJakarta(t)
	gen := docnumber.NewGenerator(db, wib)

	companyA := idgen.New()
	companyB := idgen.New()
	cleanupSequences(t, db, companyA, companyB)

	ts := time.Date(2027, time.January, 25, 11, 0, 0, 0, wib)

	var aPO1, aPO2, aGR1, bPO1 string
	err := txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		var err error
		if aPO1, err = gen.Next(txCtx, companyA, "PO", ts); err != nil {
			return err
		}
		if aPO2, err = gen.Next(txCtx, companyA, "PO", ts); err != nil {
			return err
		}
		if aGR1, err = gen.Next(txCtx, companyA, "GR", ts); err != nil {
			return err
		}
		bPO1, err = gen.Next(txCtx, companyB, "PO", ts)
		return err
	})
	require.NoError(t, err)
	assert.Equal(t, "PO-2701-0001", aPO1)
	assert.Equal(t, "PO-2701-0002", aPO2)
	assert.Equal(t, "GR-2701-0001", aGR1)
	assert.Equal(t, "PO-2701-0001", bPO1)
}
