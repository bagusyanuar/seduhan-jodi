package eventbus_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/eventbus"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

func testOutboxConfig() config.Outbox {
	return config.Outbox{
		PollInterval: 20 * time.Millisecond,
		BatchSize:    10,
		MaxAttempts:  3,
		BackoffBase:  10 * time.Millisecond,
		BackoffMax:   50 * time.Millisecond,
	}
}

var isolatedEventbusDSN string

// TestMain provisions an isolated PostgreSQL database per test run so parallel
// packages sharing TEST_DATABASE_URL never interfere via platform.outbox.
// TEST_DATABASE_URL must be a postgres:// (or postgresql://) URL whose role has CREATEDB.
func TestMain(m *testing.M) {
	baseDSN := os.Getenv("TEST_DATABASE_URL")
	if baseDSN == "" {
		os.Exit(m.Run())
	}

	u, err := url.Parse(baseDSN)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		fmt.Fprintf(os.Stderr, "eventbus_test: TEST_DATABASE_URL must be a postgres:// URL with CREATEDB privilege (got %q)\n", baseDSN)
		os.Exit(1)
	}

	dbName := fmt.Sprintf("test_eventbus_%d", time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	adminDB, err := database.Open(ctx, config.DB{
		URL:             baseDSN,
		MaxOpenConns:    2,
		MaxIdleConns:    1,
		ConnMaxLifetime: time.Minute,
	}, zap.NewNop())
	if err != nil {
		cancel()
		fmt.Fprintf(os.Stderr, "eventbus_test: open admin db: %v\n", err)
		os.Exit(1)
	}

	if err := adminDB.WithContext(ctx).Exec("CREATE DATABASE " + dbName).Error; err != nil {
		cancel()
		_ = database.Close(adminDB)
		fmt.Fprintf(os.Stderr, "eventbus_test: create isolated db: %v\n", err)
		os.Exit(1)
	}
	cancel()

	u.Path = "/" + dbName
	isolatedEventbusDSN = u.String()

	code := m.Run()

	dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
	_ = adminDB.WithContext(dropCtx).Exec("DROP DATABASE IF EXISTS " + dbName + " WITH (FORCE)").Error
	dropCancel()
	_ = database.Close(adminDB)

	os.Exit(code)
}

func openMigratedDB(t *testing.T) (*gorm.DB, trx.Manager) {
	t.Helper()
	if isolatedEventbusDSN == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             isolatedEventbusDSN,
		MaxOpenConns:    10,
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

func cleanupEvents(t *testing.T, db *gorm.DB, eventIDs ...string) {
	t.Helper()
	t.Cleanup(func() {
		if len(eventIDs) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.processed_events WHERE event_id IN ?", eventIDs).Error
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.event_deliveries WHERE event_id IN ?", eventIDs).Error
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.outbox WHERE id IN ?", eventIDs).Error
	})
}

func publishOne(t *testing.T, db *gorm.DB, txMgr trx.Manager, eventType, aggregateID string) outbox.Event {
	t.Helper()
	pub := outbox.NewPublisher(db)
	ev, err := outbox.NewEvent(
		eventType,
		1,
		idgen.New(),
		"sales.order",
		aggregateID,
		time.Now(),
		map[string]string{"k": "v"},
	)
	require.NoError(t, err)

	cleanupEvents(t, db, ev.ID)

	require.NoError(t, txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		return pub.Publish(txCtx, ev)
	}))
	return ev
}

func startBus(t *testing.T, bus *eventbus.Bus) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- bus.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})
	return cancel
}

type deliveryRow struct {
	EventID       string    `gorm:"column:event_id"`
	Consumer      string    `gorm:"column:consumer"`
	Status        string    `gorm:"column:status"`
	Attempts      int       `gorm:"column:attempts"`
	NextAttemptAt time.Time `gorm:"column:next_attempt_at"`
	LastError     *string   `gorm:"column:last_error"`
}

func getDelivery(t *testing.T, db *gorm.DB, eventID, consumer string) (deliveryRow, bool) {
	t.Helper()
	var rows []deliveryRow
	err := db.Raw(
		"SELECT event_id, consumer, status, attempts, next_attempt_at, last_error FROM platform.event_deliveries WHERE event_id = ? AND consumer = ?",
		eventID, consumer,
	).Scan(&rows).Error
	require.NoError(t, err)
	if len(rows) == 0 {
		return deliveryRow{}, false
	}
	return rows[0], true
}

func TestSubscribe_DuplicatePanics(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(nil, nil, testOutboxConfig(), zap.NewNop())
	h := func(context.Context, outbox.Event) error { return nil }
	bus.Subscribe("sales.order_paid", "inventory.deduct_stock", h)

	require.Panics(t, func() {
		bus.Subscribe("sales.order_paid", "inventory.deduct_stock", h)
	})
}

func TestSubscribe_BadConsumerNamePanics(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(nil, nil, testOutboxConfig(), zap.NewNop())
	h := func(context.Context, outbox.Event) error { return nil }

	badNames := []string{"", "nodot", "Inventory.deduct", "inventory.Deduct", "inventory.a.b", "1bad.name", "inv-1.name"}
	for _, name := range badNames {
		t.Run(fmt.Sprintf("name=%q", name), func(t *testing.T) {
			t.Parallel()
			require.Panics(t, func() {
				bus.Subscribe("sales.order_paid", name, h)
			})
		})
	}
}

func TestSubscribe_AfterRunPanics(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(nil, nil, testOutboxConfig(), zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, bus.Run(ctx))

	require.Panics(t, func() {
		bus.Subscribe("sales.order_paid", "inventory.deduct_stock", func(context.Context, outbox.Event) error {
			return nil
		})
	})
}

func TestBus_EndToEnd_DeliversOnce(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	var calls atomic.Int32
	eventType := "test_e2e.order_paid"
	consumer := "inventory.e2e_deduct"

	bus.Subscribe(eventType, consumer, func(_ context.Context, e outbox.Event) error {
		calls.Add(1)
		return nil
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	assert.Equal(t, int32(1), calls.Load())

	var publishedAt *time.Time
	require.NoError(t, db.Raw("SELECT published_at FROM platform.outbox WHERE id = ?", ev.ID).Scan(&publishedAt).Error)
	assert.NotNil(t, publishedAt)

	var processedCount int64
	require.NoError(t, db.Raw(
		"SELECT COUNT(*) FROM platform.processed_events WHERE consumer = ? AND event_id = ?",
		consumer, ev.ID,
	).Scan(&processedCount).Error)
	assert.Equal(t, int64(1), processedCount)
}

func TestBus_EventWithoutConsumer_MarkedPublished(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, "test_noconsumer.something_happened", idgen.New())

	require.Eventually(t, func() bool {
		var publishedAt *time.Time
		if err := db.Raw("SELECT published_at FROM platform.outbox WHERE id = ?", ev.ID).Scan(&publishedAt).Error; err != nil {
			return false
		}
		return publishedAt != nil
	}, 5*time.Second, 20*time.Millisecond)

	var deliveryCount int64
	require.NoError(t, db.Raw("SELECT COUNT(*) FROM platform.event_deliveries WHERE event_id = ?", ev.ID).Scan(&deliveryCount).Error)
	assert.Zero(t, deliveryCount)
}

func TestBus_TwoConsumers_BothReceive(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	eventType := "test_twoconsumers.order_paid"
	c1 := "inventory.two_c1"
	c2 := "finance.two_c2"
	var c1Calls, c2Calls atomic.Int32

	bus.Subscribe(eventType, c1, func(context.Context, outbox.Event) error {
		c1Calls.Add(1)
		return nil
	})
	bus.Subscribe(eventType, c2, func(context.Context, outbox.Event) error {
		c2Calls.Add(1)
		return nil
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		r1, ok1 := getDelivery(t, db, ev.ID, c1)
		r2, ok2 := getDelivery(t, db, ev.ID, c2)
		return ok1 && ok2 && r1.Status == "done" && r2.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	assert.Equal(t, int32(1), c1Calls.Load())
	assert.Equal(t, int32(1), c2Calls.Load())
}

func TestBus_OneConsumerFails_OtherUnaffected(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	eventType := "test_onefails.order_paid"
	cGood := "inventory.good_consumer"
	cBad := "finance.bad_consumer"

	bus.Subscribe(eventType, cGood, func(context.Context, outbox.Event) error {
		return nil
	})
	bus.Subscribe(eventType, cBad, func(context.Context, outbox.Event) error {
		return errors.New("always fails")
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		rGood, ok1 := getDelivery(t, db, ev.ID, cGood)
		rBad, ok2 := getDelivery(t, db, ev.ID, cBad)
		return ok1 && ok2 && rGood.Status == "done" && rBad.Status == "dead"
	}, 5*time.Second, 20*time.Millisecond)
}

func TestBus_DuplicateDelivery_EffectOnce(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	eventType := "test_dup.order_paid"
	consumer := "inventory.dup_check"
	var calls atomic.Int32

	bus.Subscribe(eventType, consumer, func(context.Context, outbox.Event) error {
		calls.Add(1)
		return nil
	})

	ev := publishOne(t, db, txMgr, eventType, idgen.New())
	require.NoError(t, db.Exec(
		"INSERT INTO platform.processed_events (consumer, event_id) VALUES (?, ?)",
		consumer, ev.ID,
	).Error)

	startBus(t, bus)

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	assert.Zero(t, calls.Load())
}

func TestBus_HandlerEffectRollsBackOnError(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.MaxAttempts = 1
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_rollback.order_paid"
	consumer := "inventory.rollback_check"
	effectConsumer := "test.effect_marker"

	bus.Subscribe(eventType, consumer, func(txCtx context.Context, e outbox.Event) error {
		txDB := trx.GetDB(txCtx, db)
		if err := txDB.Exec(
			"INSERT INTO platform.processed_events (consumer, event_id) VALUES (?, ?)",
			effectConsumer, e.ID,
		).Error; err != nil {
			return err
		}
		return errors.New("boom after effect")
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "dead"
	}, 5*time.Second, 20*time.Millisecond)

	var effectCount int64
	require.NoError(t, db.Raw(
		"SELECT COUNT(*) FROM platform.processed_events WHERE consumer = ? AND event_id = ?",
		effectConsumer, ev.ID,
	).Scan(&effectCount).Error)
	assert.Zero(t, effectCount)
}

func TestBus_RetryWithBackoff(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.MaxAttempts = 4
	cfg.BackoffBase = 25 * time.Millisecond
	cfg.BackoffMax = 100 * time.Millisecond
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_retry.order_paid"
	consumer := "inventory.retry_consumer"

	var attempts atomic.Int32
	var mu sync.Mutex
	var attemptTimes []time.Time

	bus.Subscribe(eventType, consumer, func(context.Context, outbox.Event) error {
		mu.Lock()
		attemptTimes = append(attemptTimes, time.Now())
		mu.Unlock()

		n := attempts.Add(1)
		if n <= 2 {
			return fmt.Errorf("transient error %d", n)
		}
		return nil
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	row, ok := getDelivery(t, db, ev.ID, consumer)
	require.True(t, ok)
	assert.Equal(t, 2, row.Attempts)
	assert.Equal(t, int32(3), attempts.Load())

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, attemptTimes, 3)
	firstGap := attemptTimes[1].Sub(attemptTimes[0])
	secondGap := attemptTimes[2].Sub(attemptTimes[1])
	assert.GreaterOrEqual(t, firstGap, 20*time.Millisecond)
	assert.GreaterOrEqual(t, secondGap, 40*time.Millisecond)
}

func TestBus_DeadAfterMaxAttempts_LogsEventID(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	core, logs := observer.New(zapcore.WarnLevel)
	obsLog := zap.New(core)

	cfg := testOutboxConfig()
	cfg.MaxAttempts = 2
	bus := eventbus.New(db, txMgr, cfg, obsLog)

	eventType := "test_dead.order_paid"
	consumer := "inventory.dead_consumer"

	bus.Subscribe(eventType, consumer, func(context.Context, outbox.Event) error {
		return errors.New("permanent failure")
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "dead"
	}, 5*time.Second, 20*time.Millisecond)

	row, ok := getDelivery(t, db, ev.ID, consumer)
	require.True(t, ok)
	assert.Equal(t, 2, row.Attempts)
	require.NotNil(t, row.LastError)
	assert.Contains(t, *row.LastError, "permanent failure")

	errLogs := logs.FilterLevelExact(zapcore.ErrorLevel).All()
	var matched int
	for _, entry := range errLogs {
		fields := entry.ContextMap()
		if fields["event_id"] == ev.ID {
			matched++
			assert.Equal(t, eventType, fields["event_type"])
			assert.Equal(t, consumer, fields["consumer"])
		}
	}
	assert.Equal(t, 1, matched)
}

func TestBus_OrderPerAggregate(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.MaxAttempts = 3
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_order.order_updated"
	consumer := "inventory.order_consumer"
	aggID := idgen.New()

	var e1ID string
	var e1Attempts atomic.Int32
	var mu sync.Mutex
	var handledOrder []string

	bus.Subscribe(eventType, consumer, func(_ context.Context, e outbox.Event) error {
		if e.ID == e1ID && e1Attempts.Add(1) == 1 {
			return errors.New("fail e1 once")
		}
		mu.Lock()
		handledOrder = append(handledOrder, e.ID)
		mu.Unlock()
		return nil
	})

	pub := outbox.NewPublisher(db)
	e1, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggID, time.Now(), map[string]int{"seq": 1})
	require.NoError(t, err)
	e2, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggID, time.Now(), map[string]int{"seq": 2})
	require.NoError(t, err)
	e1ID = e1.ID
	cleanupEvents(t, db, e1.ID, e2.ID)

	require.NoError(t, txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		return pub.Publish(txCtx, e1, e2)
	}))

	startBus(t, bus)

	require.Eventually(t, func() bool {
		r1, ok1 := getDelivery(t, db, e1.ID, consumer)
		r2, ok2 := getDelivery(t, db, e2.ID, consumer)
		return ok1 && ok2 && r1.Status == "done" && r2.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{e1.ID, e2.ID}, handledOrder)
}

func TestBus_SameCreatedAt_OrderedByEventID(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.BatchSize = 1
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_tiebreak.order_updated"
	consumer := "inventory.tiebreak_consumer"
	aggID := idgen.New()

	var mu sync.Mutex
	var handledOrder []string
	bus.Subscribe(eventType, consumer, func(_ context.Context, e outbox.Event) error {
		mu.Lock()
		handledOrder = append(handledOrder, e.ID)
		mu.Unlock()
		return nil
	})

	pub := outbox.NewPublisher(db)
	e1, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggID, time.Now(), map[string]int{"seq": 1})
	require.NoError(t, err)
	e2, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggID, time.Now(), map[string]int{"seq": 2})
	require.NoError(t, err)
	if e1.ID > e2.ID {
		e1, e2 = e2, e1
	}
	cleanupEvents(t, db, e1.ID, e2.ID)

	require.NoError(t, txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		return pub.Publish(txCtx, e1, e2)
	}))

	fixedTime := time.Now().UTC().Truncate(time.Millisecond)
	require.NoError(t, db.Exec("UPDATE platform.outbox SET created_at = ? WHERE id IN ?", fixedTime, []string{e1.ID, e2.ID}).Error)

	startBus(t, bus)

	require.Eventually(t, func() bool {
		r1, ok1 := getDelivery(t, db, e1.ID, consumer)
		r2, ok2 := getDelivery(t, db, e2.ID, consumer)
		return ok1 && ok2 && r1.Status == "done" && r2.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{e1.ID, e2.ID}, handledOrder)
}

func TestBus_RelayLockHeld_SkipsRound(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	eventType := "test_lock.order_paid"
	consumer := "inventory.lock_consumer"
	bus.Subscribe(eventType, consumer, func(context.Context, outbox.Event) error {
		return nil
	})

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	lockHeld := make(chan struct{})
	releaseLock := make(chan struct{})
	lockDone := make(chan error, 1)
	go func() {
		lockDone <- txMgr.Execute(context.Background(), func(txCtx context.Context) error {
			var got bool
			if err := trx.GetDB(txCtx, db).Raw("SELECT pg_try_advisory_xact_lock(hashtext('platform.outbox_relay'))").Scan(&got).Error; err != nil {
				return err
			}
			if !got {
				return errors.New("expected advisory lock to be free")
			}
			close(lockHeld)
			<-releaseLock
			return nil
		})
	}()
	<-lockHeld

	startBus(t, bus)
	time.Sleep(80 * time.Millisecond)

	_, exists := getDelivery(t, db, ev.ID, consumer)
	assert.False(t, exists, "delivery should not be created while relay advisory lock is held")

	close(releaseLock)
	require.NoError(t, <-lockDone)

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)
}

func TestBus_DeadHoldsBackSameAggregate_OthersContinue(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.MaxAttempts = 1
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_deadhold.order_updated"
	consumer := "inventory.deadhold_consumer"
	aggBlocked := idgen.New()
	aggOther := idgen.New()

	var e1ID string
	bus.Subscribe(eventType, consumer, func(_ context.Context, e outbox.Event) error {
		if e.ID == e1ID {
			return errors.New("fatal for e1")
		}
		return nil
	})

	pub := outbox.NewPublisher(db)
	e1, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggBlocked, time.Now(), map[string]int{"seq": 1})
	require.NoError(t, err)
	e2, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggBlocked, time.Now(), map[string]int{"seq": 2})
	require.NoError(t, err)
	eOther, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", aggOther, time.Now(), map[string]int{"seq": 1})
	require.NoError(t, err)
	e1ID = e1.ID
	cleanupEvents(t, db, e1.ID, e2.ID, eOther.ID)

	require.NoError(t, txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		return pub.Publish(txCtx, e1, e2, eOther)
	}))

	startBus(t, bus)

	require.Eventually(t, func() bool {
		r1, ok1 := getDelivery(t, db, e1.ID, consumer)
		rOther, okOther := getDelivery(t, db, eOther.ID, consumer)
		return ok1 && okOther && r1.Status == "dead" && rOther.Status == "done"
	}, 5*time.Second, 20*time.Millisecond)

	time.Sleep(60 * time.Millisecond)
	r2, ok2 := getDelivery(t, db, e2.ID, consumer)
	require.True(t, ok2)
	assert.Equal(t, "pending", r2.Status)
}

func TestBus_PanicTreatedAsError(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	cfg.MaxAttempts = 1
	bus := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_panic.order_paid"
	consumer := "inventory.panic_consumer"

	bus.Subscribe(eventType, consumer, func(context.Context, outbox.Event) error {
		panic("unexpected nil deref")
	})
	startBus(t, bus)

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	require.Eventually(t, func() bool {
		row, ok := getDelivery(t, db, ev.ID, consumer)
		return ok && row.Status == "dead"
	}, 5*time.Second, 20*time.Millisecond)

	row, ok := getDelivery(t, db, ev.ID, consumer)
	require.True(t, ok)
	require.NotNil(t, row.LastError)
	assert.Contains(t, *row.LastError, "unexpected nil deref")
}

func TestBus_TwoRelaysNoDuplicateDeliveries(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	cfg := testOutboxConfig()
	bus1 := eventbus.New(db, txMgr, cfg, zap.NewNop())
	bus2 := eventbus.New(db, txMgr, cfg, zap.NewNop())

	eventType := "test_tworelays.order_paid"
	consumer := "inventory.tworelays_consumer"
	var calls atomic.Int32

	h := func(context.Context, outbox.Event) error {
		calls.Add(1)
		return nil
	}
	bus1.Subscribe(eventType, consumer, h)
	bus2.Subscribe(eventType, consumer, h)

	startBus(t, bus1)
	startBus(t, bus2)

	const total = 10
	ids := make([]string, 0, total)
	pub := outbox.NewPublisher(db)
	events := make([]outbox.Event, 0, total)
	for i := 0; i < total; i++ {
		ev, err := outbox.NewEvent(eventType, 1, idgen.New(), "sales.order", idgen.New(), time.Now(), map[string]int{"i": i})
		require.NoError(t, err)
		events = append(events, ev)
		ids = append(ids, ev.ID)
	}
	cleanupEvents(t, db, ids...)

	require.NoError(t, txMgr.Execute(context.Background(), func(txCtx context.Context) error {
		return pub.Publish(txCtx, events...)
	}))

	require.Eventually(t, func() bool {
		var doneCount int64
		if err := db.Raw(
			"SELECT COUNT(*) FROM platform.event_deliveries WHERE event_id IN ? AND status = 'done'",
			ids,
		).Scan(&doneCount).Error; err != nil {
			return false
		}
		return doneCount == total
	}, 5*time.Second, 20*time.Millisecond)

	var totalDeliveries int64
	require.NoError(t, db.Raw("SELECT COUNT(*) FROM platform.event_deliveries WHERE event_id IN ?", ids).Scan(&totalDeliveries).Error)
	assert.Equal(t, int64(total), totalDeliveries)
	assert.Equal(t, int32(total), calls.Load())
}

func TestBus_InFlightHandlerFinishesOnCancel(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	bus := eventbus.New(db, txMgr, testOutboxConfig(), zap.NewNop())

	eventType := "test_inflight.order_paid"
	consumer := "inventory.inflight_consumer"

	inHandler := make(chan struct{})
	releaseHandler := make(chan struct{})

	bus.Subscribe(eventType, consumer, func(txCtx context.Context, _ outbox.Event) error {
		close(inHandler)
		<-releaseHandler
		return txCtx.Err()
	})

	runCtx, runCancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- bus.Run(runCtx)
	}()

	ev := publishOne(t, db, txMgr, eventType, idgen.New())

	select {
	case <-inHandler:
	case <-time.After(5 * time.Second):
		runCancel()
		t.Fatal("handler did not start in time")
	}

	runCancel()
	time.Sleep(50 * time.Millisecond)
	close(releaseHandler)

	select {
	case err := <-runDone:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("bus.Run did not finish in time")
	}

	row, ok := getDelivery(t, db, ev.ID, consumer)
	require.True(t, ok)
	assert.Equal(t, "done", row.Status)
	assert.Equal(t, 0, row.Attempts)
}
