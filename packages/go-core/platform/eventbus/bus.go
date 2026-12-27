// Package eventbus delivers domain events from platform.outbox to subscribed
// consumers with at-least-once delivery, per-aggregate ordering, and retry backoff.
package eventbus

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

var consumerNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)

// Handler processes a single outbox event inside the dispatcher's transaction.
// Repositories called by a Handler must use trx.GetDB(ctx, db) so their effects
// commit or roll back atomically with platform.processed_events.
type Handler func(ctx context.Context, e outbox.Event) error

// Bus relays unpublished outbox events into deliveries and dispatches them to consumers.
type Bus struct {
	db  *gorm.DB
	tx  trx.Manager
	cfg config.Outbox
	log *zap.Logger

	mu       sync.RWMutex
	started  bool
	handlers map[string]map[string]Handler
}

// New constructs a Bus for the given database, transaction manager, outbox config, and logger.
func New(db *gorm.DB, tx trx.Manager, cfg config.Outbox, log *zap.Logger) *Bus {
	if log == nil {
		log = zap.NewNop()
	}
	return &Bus{
		db:       db,
		tx:       tx,
		cfg:      cfg,
		log:      log,
		handlers: make(map[string]map[string]Handler),
	}
}

// Subscribe registers a consumer handler for eventType.
// Consumer names must match <module>.<name> (lowercase snake_case).
// Subscribing after Run has started or registering a duplicate (eventType, consumer) pair panics.
func (b *Bus) Subscribe(eventType, consumer string, h Handler) {
	if strings.TrimSpace(eventType) == "" {
		panic("eventbus: eventType must not be empty")
	}
	if !consumerNamePattern.MatchString(consumer) {
		panic(fmt.Sprintf("eventbus: invalid consumer name %q (must match <module>.<name>)", consumer))
	}
	if h == nil {
		panic(fmt.Sprintf("eventbus: nil handler for (%s, %s)", eventType, consumer))
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.started {
		panic("eventbus: Subscribe called after Run started")
	}

	consumers, ok := b.handlers[eventType]
	if !ok {
		consumers = make(map[string]Handler)
		b.handlers[eventType] = consumers
	}
	if _, exists := consumers[consumer]; exists {
		panic(fmt.Sprintf("eventbus: duplicate subscription for (%s, %s)", eventType, consumer))
	}
	consumers[consumer] = h
}

// Run starts the outbox relay and delivery dispatcher goroutines and blocks until
// ctx is cancelled and any in-flight transactions finish.
func (b *Bus) Run(ctx context.Context) error {
	b.mu.Lock()
	b.started = true
	b.mu.Unlock()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		b.relayLoop(ctx)
	}()

	go func() {
		defer wg.Done()
		b.dispatcherLoop(ctx)
	}()

	wg.Wait()
	return nil
}

func (b *Bus) consumersFor(eventType string) []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	consumers := b.handlers[eventType]
	if len(consumers) == 0 {
		return nil
	}
	names := make([]string, 0, len(consumers))
	for name := range consumers {
		names = append(names, name)
	}
	return names
}

func (b *Bus) handlerFor(eventType, consumer string) (Handler, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	consumers := b.handlers[eventType]
	if consumers == nil {
		return nil, false
	}
	h, ok := consumers[consumer]
	return h, ok
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
