package outbox_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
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
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

func validTestEvent(t *testing.T) outbox.Event {
	t.Helper()
	ev, err := outbox.NewEvent(
		"sales.order_paid",
		1,
		idgen.New(),
		"sales.order",
		idgen.New(),
		time.Now(),
		map[string]string{"field": "value"},
	)
	require.NoError(t, err)
	return ev
}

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
		MaxOpenConns:    5,
		MaxIdleConns:    2,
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

func cleanupOutboxRows(t *testing.T, db *gorm.DB, ids ...string) {
	t.Helper()
	t.Cleanup(func() {
		if len(ids) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.outbox WHERE id IN ?", ids).Error
	})
}

func TestPublish_NoTransaction(t *testing.T) {
	t.Parallel()

	pub := outbox.NewPublisher(nil)
	err := pub.Publish(context.Background(), validTestEvent(t))
	require.ErrorIs(t, err, outbox.ErrNoTransaction)
}

func TestPublish_ZeroEventsNoop(t *testing.T) {
	t.Parallel()

	pub := outbox.NewPublisher(nil)
	require.NoError(t, pub.Publish(context.Background()))
}

func TestPublish_InvalidEvent(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	cases := []struct {
		name   string
		mutate func(*outbox.Event)
	}{
		{name: "empty ID", mutate: func(e *outbox.Event) { e.ID = "" }},
		{name: "empty Type", mutate: func(e *outbox.Event) { e.Type = "" }},
		{name: "version < 1", mutate: func(e *outbox.Event) { e.Version = 0 }},
		{name: "empty CompanyID", mutate: func(e *outbox.Event) { e.CompanyID = "" }},
		{name: "empty AggregateType", mutate: func(e *outbox.Event) { e.AggregateType = "" }},
		{name: "empty AggregateID", mutate: func(e *outbox.Event) { e.AggregateID = "" }},
		{name: "zero OccurredAt", mutate: func(e *outbox.Event) { e.OccurredAt = time.Time{} }},
		{name: "invalid JSON payload", mutate: func(e *outbox.Event) { e.Payload = json.RawMessage(`{bad`) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := validTestEvent(t)
			tc.mutate(&ev)

			err := txMgr.Execute(context.Background(), func(txCtx context.Context) error {
				return pub.Publish(txCtx, ev)
			})
			require.ErrorIs(t, err, outbox.ErrInvalidEvent)
		})
	}
}

func TestPublish_CommitStoresRows(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	ev1 := validTestEvent(t)
	ev1.OutletID = idgen.New()
	ev2 := validTestEvent(t)
	ev2.OutletID = idgen.New()
	cleanupOutboxRows(t, db, ev1.ID, ev2.ID)

	ctx := context.Background()
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		return pub.Publish(txCtx, ev1, ev2)
	})
	require.NoError(t, err)

	type row struct {
		ID          string     `gorm:"column:id"`
		Field       string     `gorm:"column:field"`
		PublishedAt *time.Time `gorm:"column:published_at"`
	}
	var rows []row
	err = db.WithContext(ctx).
		Raw("SELECT id, payload->>'field' AS field, published_at FROM platform.outbox WHERE id IN ? ORDER BY id", []string{ev1.ID, ev2.ID}).
		Scan(&rows).Error
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for _, r := range rows {
		assert.Equal(t, "value", r.Field)
		assert.Nil(t, r.PublishedAt)
	}
}

func TestPublish_RollbackStoresNothing(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	ev := validTestEvent(t)
	cleanupOutboxRows(t, db, ev.ID)

	ctx := context.Background()
	sentinelErr := errors.New("business failure")
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		if pubErr := pub.Publish(txCtx, ev); pubErr != nil {
			return pubErr
		}
		return sentinelErr
	})
	require.ErrorIs(t, err, sentinelErr)

	var count int64
	err = db.WithContext(ctx).Raw("SELECT COUNT(*) FROM platform.outbox WHERE id = ?", ev.ID).Scan(&count).Error
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestPublish_OutletIDNullable(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	ev := validTestEvent(t)
	ev.OutletID = ""
	cleanupOutboxRows(t, db, ev.ID)

	ctx := context.Background()
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		return pub.Publish(txCtx, ev)
	})
	require.NoError(t, err)

	var outletID *string
	err = db.WithContext(ctx).Raw("SELECT outlet_id FROM platform.outbox WHERE id = ?", ev.ID).Scan(&outletID).Error
	require.NoError(t, err)
	assert.Nil(t, outletID)
}

func TestPublish_LargeBatchChunks(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	const totalEvents = 6000
	events := make([]outbox.Event, totalEvents)
	ids := make([]string, totalEvents)
	for i := range events {
		events[i] = validTestEvent(t)
		ids[i] = events[i].ID
	}
	cleanupOutboxRows(t, db, ids...)

	ctx := context.Background()
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		return pub.Publish(txCtx, events...)
	})
	require.NoError(t, err)

	var count int64
	err = db.WithContext(ctx).Raw("SELECT COUNT(*) FROM platform.outbox WHERE id IN ?", ids).Scan(&count).Error
	require.NoError(t, err)
	assert.Equal(t, int64(totalEvents), count)
}

func TestPublish_CreatedAtFromDatabase(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	pub := outbox.NewPublisher(db)

	ev1 := validTestEvent(t)
	ev2 := validTestEvent(t)
	ev3 := validTestEvent(t)
	cleanupOutboxRows(t, db, ev1.ID, ev2.ID, ev3.ID)

	ctx := context.Background()
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		return pub.Publish(txCtx, ev1, ev2, ev3)
	})
	require.NoError(t, err)

	type row struct {
		ID        string    `gorm:"column:id"`
		CreatedAt time.Time `gorm:"column:created_at"`
	}
	var rows []row
	err = db.WithContext(ctx).
		Raw("SELECT id, created_at FROM platform.outbox WHERE id IN ? ORDER BY created_at ASC, id ASC", []string{ev1.ID, ev2.ID, ev3.ID}).
		Scan(&rows).Error
	require.NoError(t, err)
	require.Len(t, rows, 3)

	gotIDs := make([]string, len(rows))
	for i, r := range rows {
		assert.False(t, r.CreatedAt.IsZero())
		gotIDs[i] = r.ID
	}
	assert.Equal(t, []string{ev1.ID, ev2.ID, ev3.ID}, gotIDs)
}
