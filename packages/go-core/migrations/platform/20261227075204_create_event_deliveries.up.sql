CREATE TABLE IF NOT EXISTS platform.event_deliveries (
    event_id UUID NOT NULL REFERENCES platform.outbox(id),
    consumer VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_created_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(50) NOT NULL CHECK (status IN ('pending', 'done', 'dead')),
    attempts INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL,
    last_error TEXT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, consumer)
);

CREATE INDEX IF NOT EXISTS event_deliveries_due_idx
    ON platform.event_deliveries (status, next_attempt_at)
    WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS event_deliveries_order_idx
    ON platform.event_deliveries (consumer, aggregate_id, event_created_at);

CREATE TABLE IF NOT EXISTS platform.processed_events (
    consumer VARCHAR(100) NOT NULL,
    event_id UUID NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);
