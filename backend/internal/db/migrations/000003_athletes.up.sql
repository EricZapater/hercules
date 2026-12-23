CREATE TABLE IF NOT EXISTS athletes (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID NOT NULL REFERENCES tenants(id),
    user_id              UUID NOT NULL UNIQUE REFERENCES users(id),
    coach_id             UUID NOT NULL REFERENCES users(id),
    data_naixement       DATE,
    notes_entrenador     TEXT NOT NULL DEFAULT '',
    nom_fiscal           TEXT NOT NULL DEFAULT '',
    tipus_id_fiscal      TEXT NOT NULL DEFAULT 'NIF' CHECK (tipus_id_fiscal IN ('NIF', 'NIE', 'CIF', 'Passaport', 'Altre')),
    nif_cif              TEXT NOT NULL DEFAULT '',
    adreca               TEXT NOT NULL DEFAULT '',
    cp                   TEXT NOT NULL DEFAULT '',
    poblacio             TEXT NOT NULL DEFAULT '',
    provincia            TEXT NOT NULL DEFAULT '',
    pais                 TEXT NOT NULL DEFAULT 'ES',
    telefon              TEXT NOT NULL DEFAULT '',
    forma_pagament       TEXT NOT NULL DEFAULT 'transferencia' CHECK (forma_pagament IN ('transferencia', 'sepa', 'targeta', 'efectiu')),
    iban                 TEXT,
    article_quota_id     UUID,
    pausat_facturacio    BOOLEAN NOT NULL DEFAULT FALSE,
    pausat_facturacio_at TIMESTAMPTZ,
    pausat_facturacio_by UUID REFERENCES users(id),
    actiu                BOOLEAN NOT NULL DEFAULT TRUE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_athletes_tenant_actiu ON athletes(tenant_id, actiu);
CREATE INDEX IF NOT EXISTS idx_athletes_tenant_coach ON athletes(tenant_id, coach_id);
CREATE INDEX IF NOT EXISTS idx_athletes_tenant_user ON athletes(tenant_id, user_id);

CREATE TABLE IF NOT EXISTS athlete_status_history (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID NOT NULL REFERENCES tenants(id),
    athlete_id         UUID NOT NULL REFERENCES athletes(id),
    accio              TEXT NOT NULL CHECK (accio IN ('activated', 'deactivated', 'coach_reassigned')),
    motiu              TEXT CHECK (motiu IS NULL OR motiu IN ('baixa_voluntaria', 'lesio', 'impagament', 'altres')),
    observacions       TEXT NOT NULL DEFAULT '',
    changed_by_user_id UUID NOT NULL REFERENCES users(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_athlete_history_deactivation_motiu CHECK (
        (accio = 'deactivated' AND motiu IS NOT NULL) OR
        (accio IN ('activated', 'coach_reassigned'))
    )
);

CREATE INDEX IF NOT EXISTS idx_athlete_status_history_tenant_athlete
    ON athlete_status_history(tenant_id, athlete_id, created_at DESC);
