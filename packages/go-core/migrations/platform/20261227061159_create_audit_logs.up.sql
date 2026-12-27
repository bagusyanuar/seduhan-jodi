CREATE TABLE IF NOT EXISTS platform.audit_logs (
    id UUID PRIMARY KEY,
    company_id UUID NOT NULL,
    outlet_id UUID NULL,
    actor_id UUID NULL,
    approver_id UUID NULL,
    action VARCHAR(150) NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID NOT NULL,
    before JSONB NULL,
    after JSONB NULL,
    reason TEXT NULL,
    request_id VARCHAR(100) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON platform.audit_logs (company_id, entity_type, entity_id, created_at);
CREATE INDEX IF NOT EXISTS audit_logs_actor_idx ON platform.audit_logs (company_id, actor_id, created_at);
