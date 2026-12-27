CREATE TABLE platform.outbox (
    id UUID PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    version INT NOT NULL DEFAULT 1,
    company_id UUID NOT NULL,
    outlet_id UUID NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    payload JSONB NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ NULL
);

CREATE INDEX outbox_unpublished_idx ON platform.outbox (created_at) WHERE published_at IS NULL;
