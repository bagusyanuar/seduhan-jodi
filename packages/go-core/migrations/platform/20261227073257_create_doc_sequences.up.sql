CREATE TABLE platform.doc_sequences (
    company_id UUID NOT NULL,
    prefix VARCHAR(20) NOT NULL,
    period CHAR(4) NOT NULL,
    last_value BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (company_id, prefix, period)
);
