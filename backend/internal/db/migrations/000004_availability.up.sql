CREATE TABLE IF NOT EXISTS availability_activities (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    nom        TEXT NOT NULL,
    icona      TEXT,
    color      TEXT NOT NULL CHECK (color ~ '^#[0-9a-fA-F]{6}$'),
    ordre      INTEGER NOT NULL DEFAULT 0,
    activa     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_availability_activities_name_active
    ON availability_activities(tenant_id, lower(nom)) WHERE activa;
CREATE INDEX IF NOT EXISTS idx_availability_activities_tenant ON availability_activities(tenant_id, ordre);

CREATE TABLE IF NOT EXISTS availability_cron_config (
    tenant_id   UUID PRIMARY KEY REFERENCES tenants(id),
    activat     BOOLEAN NOT NULL DEFAULT FALSE,
    dia_setmana INTEGER NOT NULL DEFAULT 4 CHECK (dia_setmana BETWEEN 0 AND 6),
    hora        TEXT NOT NULL DEFAULT '18:00' CHECK (hora ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS availability_weeks (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    week_start DATE NOT NULL CHECK (EXTRACT(ISODOW FROM week_start) = 1),
    estat      TEXT NOT NULL DEFAULT 'oberta' CHECK (estat IN ('oberta', 'tancada')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, week_start)
);

CREATE TABLE IF NOT EXISTS availability_athlete_weeks (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id),
    week_id          UUID NOT NULL REFERENCES availability_weeks(id),
    athlete_id       UUID NOT NULL REFERENCES athletes(id),
    estat_atleta     TEXT NOT NULL DEFAULT 'esborrany' CHECK (estat_atleta IN ('esborrany', 'completada')),
    notes_generals   TEXT,
    gestionada       BOOLEAN NOT NULL DEFAULT FALSE,
    gestionada_by    UUID REFERENCES users(id),
    gestionada_at    TIMESTAMPTZ,
    absent           BOOLEAN NOT NULL DEFAULT FALSE,
    last_reminder_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (week_id, athlete_id)
);
CREATE INDEX IF NOT EXISTS idx_availability_athlete_weeks_athlete ON availability_athlete_weeks(tenant_id, athlete_id);

CREATE TABLE IF NOT EXISTS availability_entries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id),
    athlete_week_id UUID NOT NULL REFERENCES availability_athlete_weeks(id) ON DELETE CASCADE,
    dia             INTEGER NOT NULL CHECK (dia BETWEEN 0 AND 6),
    ordre           INTEGER NOT NULL DEFAULT 0,
    activity_id     UUID NOT NULL REFERENCES availability_activities(id),
    durada_hores    NUMERIC(4,1) NOT NULL CHECK (durada_hores >= 0.5 AND durada_hores <= 24),
    notes           TEXT
);
CREATE INDEX IF NOT EXISTS idx_availability_entries_aw ON availability_entries(athlete_week_id);

CREATE TABLE IF NOT EXISTS availability_templates (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    athlete_id UUID NOT NULL REFERENCES athletes(id),
    nom        TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (athlete_id, nom)
);

CREATE TABLE IF NOT EXISTS availability_template_entries (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id),
    template_id  UUID NOT NULL REFERENCES availability_templates(id) ON DELETE CASCADE,
    dia          INTEGER NOT NULL CHECK (dia BETWEEN 0 AND 6),
    ordre        INTEGER NOT NULL DEFAULT 0,
    activity_id  UUID NOT NULL REFERENCES availability_activities(id),
    durada_hores NUMERIC(4,1) NOT NULL CHECK (durada_hores >= 0.5 AND durada_hores <= 24),
    notes        TEXT
);
CREATE INDEX IF NOT EXISTS idx_availability_template_entries_template ON availability_template_entries(tenant_id, template_id);
