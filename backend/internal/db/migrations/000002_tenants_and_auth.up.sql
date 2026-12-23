CREATE TABLE IF NOT EXISTS tenants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nom_comercial   TEXT NOT NULL,
    nom_web         TEXT NOT NULL UNIQUE CHECK (nom_web ~ '^[a-z0-9-]+$'),
    logo_url        TEXT,
    logo_r2_key     TEXT NOT NULL DEFAULT '',
    color_primari   TEXT NOT NULL DEFAULT '#1e3a5f' CHECK (color_primari ~ '^#[0-9a-fA-F]{6}$'),
    color_secundari TEXT NOT NULL DEFAULT '#0d9488' CHECK (color_secundari ~ '^#[0-9a-fA-F]{6}$'),
    idioma_defecte  TEXT NOT NULL DEFAULT 'ca' CHECK (idioma_defecte IN ('ca', 'es', 'en')),
    actiu           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tenants_actiu ON tenants(actiu);

CREATE TABLE IF NOT EXISTS users (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID REFERENCES tenants(id),
    nom                  TEXT NOT NULL,
    cognoms              TEXT NOT NULL DEFAULT '',
    email                TEXT NOT NULL UNIQUE,
    password_hash        TEXT NOT NULL,
    role                 TEXT NOT NULL CHECK (role IN ('platform_admin', 'coach', 'athlete')),
    is_tenant_admin      BOOLEAN NOT NULL DEFAULT FALSE,
    idioma               TEXT NOT NULL DEFAULT 'ca' CHECK (idioma IN ('ca', 'es', 'en')),
    must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    actiu                BOOLEAN NOT NULL DEFAULT TRUE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_users_tenant_role CHECK (
        (role = 'platform_admin' AND tenant_id IS NULL) OR
        (role IN ('coach', 'athlete') AND tenant_id IS NOT NULL)
    ),
    CONSTRAINT chk_users_tenant_admin_coach CHECK (NOT is_tenant_admin OR role = 'coach')
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower ON users(LOWER(email));
CREATE INDEX IF NOT EXISTS idx_users_tenant_role ON users(tenant_id, role);
CREATE INDEX IF NOT EXISTS idx_users_tenant_active_admin
    ON users(tenant_id)
    WHERE role = 'coach' AND is_tenant_admin = TRUE AND actiu = TRUE;

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_user ON password_reset_tokens(user_id);

CREATE TABLE IF NOT EXISTS email_change_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    new_email  TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_email_change_tokens_user ON email_change_tokens(user_id);
