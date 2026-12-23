-- Quotes per tenant (atletes actius, entrenadors, emmagatzematge) i configuració SMTP pròpia per club.

ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS max_active_athletes INTEGER CHECK (max_active_athletes IS NULL OR max_active_athletes >= 0),
    ADD COLUMN IF NOT EXISTS max_coaches         INTEGER CHECK (max_coaches IS NULL OR max_coaches >= 1),
    ADD COLUMN IF NOT EXISTS max_storage_mb      INTEGER CHECK (max_storage_mb IS NULL OR max_storage_mb >= 0),
    ADD COLUMN IF NOT EXISTS storage_used_bytes  BIGINT  NOT NULL DEFAULT 0 CHECK (storage_used_bytes >= 0),
    ADD COLUMN IF NOT EXISTS smtp_host           VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS smtp_port           INTEGER NOT NULL DEFAULT 587 CHECK (smtp_port >= 1 AND smtp_port <= 65535),
    ADD COLUMN IF NOT EXISTS smtp_user           VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS smtp_pass_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS smtp_pass_nonce     BYTEA,
    ADD COLUMN IF NOT EXISTS smtp_from           VARCHAR(255) NOT NULL DEFAULT '';
