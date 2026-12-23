ALTER TABLE tenants
    DROP COLUMN IF EXISTS smtp_from,
    DROP COLUMN IF EXISTS smtp_pass_nonce,
    DROP COLUMN IF EXISTS smtp_pass_encrypted,
    DROP COLUMN IF EXISTS smtp_user,
    DROP COLUMN IF EXISTS smtp_port,
    DROP COLUMN IF EXISTS smtp_host,
    DROP COLUMN IF EXISTS storage_used_bytes,
    DROP COLUMN IF EXISTS max_storage_mb,
    DROP COLUMN IF EXISTS max_coaches,
    DROP COLUMN IF EXISTS max_active_athletes;
