ALTER TABLE platform.outbox
    ALTER COLUMN created_at SET DEFAULT now();
