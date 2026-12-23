-- Èpica 5: form (migració 000006)
-- Constructor de formularis, preguntes, vista pública i respostes amb bloqueig estructural (Q4-B)
-- i unicitat per email i formulari (Q5-B).

CREATE TABLE IF NOT EXISTS forms (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID NOT NULL REFERENCES tenants(id),
    slug                  TEXT NOT NULL,
    titol                 TEXT NOT NULL,
    descripcio            TEXT NOT NULL DEFAULT '',
    imatge_portada_url    TEXT,
    imatge_portada_key    TEXT,
    actiu                 BOOLEAN NOT NULL DEFAULT TRUE,
    notificar_entrenadors BOOLEAN NOT NULL DEFAULT TRUE,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_forms_tenant_slug
    ON forms(tenant_id, LOWER(slug));
CREATE INDEX IF NOT EXISTS idx_forms_tenant_actiu
    ON forms(tenant_id, actiu);

CREATE TABLE IF NOT EXISTS form_questions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    form_id    UUID NOT NULL REFERENCES forms(id) ON DELETE CASCADE,
    ordre      INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    pregunta   TEXT NOT NULL,
    tipus      TEXT NOT NULL CHECK (tipus IN ('text', 'textarea', 'number', 'select', 'multiselect', 'boolean')),
    opcions    JSONB,
    obligatori BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_form_questions_tenant_form_ordre
    ON form_questions(tenant_id, form_id, ordre);

CREATE TABLE IF NOT EXISTS form_responses (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID NOT NULL REFERENCES tenants(id),
    form_id           UUID NOT NULL REFERENCES forms(id) ON DELETE RESTRICT,
    nom               TEXT NOT NULL,
    cognoms           TEXT NOT NULL DEFAULT '',
    email             TEXT NOT NULL,
    estat             TEXT NOT NULL DEFAULT 'pendent' CHECK (estat IN ('pendent', 'contactat', 'acceptat', 'descartat')),
    assigned_coach_id UUID REFERENCES users(id),
    athlete_id        UUID REFERENCES athletes(id),
    notes_internes    TEXT NOT NULL DEFAULT '',
    answers           JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_form_responses_tenant_form_email
    ON form_responses(tenant_id, form_id, LOWER(email));
CREATE INDEX IF NOT EXISTS idx_form_responses_tenant_form_created
    ON form_responses(tenant_id, form_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_form_responses_tenant_form_estat
    ON form_responses(tenant_id, form_id, estat);
CREATE INDEX IF NOT EXISTS idx_form_responses_tenant_form_coach
    ON form_responses(tenant_id, form_id, assigned_coach_id);
