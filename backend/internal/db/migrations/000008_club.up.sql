-- Èpica 7: club (migració 000008)
-- Sortides, curses i esdeveniments interns del club, modalitats/distàncies amb tracks GPX
-- (Q3-A: enums tancats esport/nivell + resum geomètric JSONB) i inscripcions internes (Q1-A, Q2-A, Q4-A).

CREATE TABLE IF NOT EXISTS club_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id),
    tipus           TEXT NOT NULL CHECK (tipus IN ('sortida', 'cursa', 'esdeveniment')),
    titol           TEXT NOT NULL,
    descripcio      TEXT NOT NULL DEFAULT '',
    esport          TEXT NOT NULL CHECK (esport IN ('running', 'trail', 'ciclisme', 'btt', 'gravel', 'natacio', 'triatlo', 'senderisme', 'altres')),
    data_hora       TIMESTAMPTZ NOT NULL,
    punt_trobada    TEXT,
    google_maps_url TEXT,
    limit_places    INT CHECK (limit_places IS NULL OR limit_places >= 1),
    portada_url     TEXT,
    portada_key     TEXT,
    estat           TEXT NOT NULL DEFAULT 'esborrany' CHECK (estat IN ('esborrany', 'oberta', 'tancada', 'realitzada')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_club_events_tenant_data_hora
    ON club_events(tenant_id, data_hora);
CREATE INDEX IF NOT EXISTS idx_club_events_tenant_estat_data_hora
    ON club_events(tenant_id, estat, data_hora);
CREATE INDEX IF NOT EXISTS idx_club_events_tenant_tipus
    ON club_events(tenant_id, tipus);
CREATE INDEX IF NOT EXISTS idx_club_events_tenant_esport
    ON club_events(tenant_id, esport);

CREATE TABLE IF NOT EXISTS club_event_modalities (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID NOT NULL REFERENCES tenants(id),
    event_id           UUID NOT NULL REFERENCES club_events(id) ON DELETE CASCADE,
    nom                TEXT NOT NULL,
    color_hex          TEXT NOT NULL CHECK (color_hex ~ '^#[0-9A-Fa-f]{6}$'),
    distancia_km       NUMERIC(8, 2) CHECK (distancia_km IS NULL OR distancia_km >= 0),
    desnivell_positiu  INT CHECK (desnivell_positiu IS NULL OR desnivell_positiu >= 0),
    nivell             TEXT NOT NULL CHECK (nivell IN ('iniciacio', 'intermedi', 'avancat', 'obert')),
    enllac_extern      TEXT,
    gpx_url            TEXT,
    gpx_r2_key         TEXT,
    gpx_filename       TEXT,
    gpx_size_bytes     BIGINT CHECK (gpx_size_bytes IS NULL OR gpx_size_bytes >= 0),
    gpx_track_json     JSONB,
    has_elevation      BOOLEAN NOT NULL DEFAULT FALSE,
    ordre              INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_club_event_modalities_tenant_event_ordre
    ON club_event_modalities(tenant_id, event_id, ordre, created_at);

CREATE TABLE IF NOT EXISTS club_event_registrations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id),
    event_id    UUID NOT NULL REFERENCES club_events(id) ON DELETE CASCADE,
    modality_id UUID NOT NULL REFERENCES club_event_modalities(id) ON DELETE RESTRICT,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, event_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_club_event_registrations_tenant_event
    ON club_event_registrations(tenant_id, event_id, created_at);
CREATE INDEX IF NOT EXISTS idx_club_event_registrations_tenant_modality
    ON club_event_registrations(tenant_id, modality_id);
CREATE INDEX IF NOT EXISTS idx_club_event_registrations_tenant_user
    ON club_event_registrations(tenant_id, user_id);
