-- Èpica 6: academy (migració 000007)
-- Categories (Q2-C: categoria_id obligatori, ON DELETE RESTRICT), lliçons Markdown,
-- multimèdia R2 / YouTube / Vimeo (Q3-A), tokens pre-signats, checklist i progrés d'atleta (Q4-A).

CREATE TABLE IF NOT EXISTS academy_categories (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    nom        TEXT NOT NULL,
    ordre      INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_academy_categories_tenant_nom
    ON academy_categories(tenant_id, LOWER(TRIM(nom)));
CREATE INDEX IF NOT EXISTS idx_academy_categories_tenant_ordre
    ON academy_categories(tenant_id, ordre, created_at);

CREATE TABLE IF NOT EXISTS academy_lessons (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id),
    categoria_id UUID NOT NULL REFERENCES academy_categories(id) ON DELETE RESTRICT,
    titol        TEXT NOT NULL,
    descripcio   TEXT NOT NULL DEFAULT '',
    tags         TEXT[] NOT NULL DEFAULT '{}',
    ordre        INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    publicada    BOOLEAN NOT NULL DEFAULT FALSE,
    portada_url  TEXT,
    portada_key  TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_lessons_tenant_ordre
    ON academy_lessons(tenant_id, ordre, created_at);
CREATE INDEX IF NOT EXISTS idx_academy_lessons_tenant_categoria
    ON academy_lessons(tenant_id, categoria_id);
CREATE INDEX IF NOT EXISTS idx_academy_lessons_tenant_publicada
    ON academy_lessons(tenant_id, publicada);
CREATE INDEX IF NOT EXISTS idx_academy_lessons_tags
    ON academy_lessons USING GIN(tags);

CREATE TABLE IF NOT EXISTS academy_lesson_images (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    lesson_id  UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    url        TEXT NOT NULL,
    r2_key     TEXT NOT NULL,
    peu        TEXT,
    ordre      INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_lesson_images_tenant_lesson_ordre
    ON academy_lesson_images(tenant_id, lesson_id, ordre);

CREATE TABLE IF NOT EXISTS academy_lesson_documents (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    lesson_id  UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    nom_fitxer TEXT NOT NULL,
    url        TEXT NOT NULL,
    r2_key     TEXT NOT NULL,
    mime_type  TEXT NOT NULL,
    mida_bytes BIGINT NOT NULL CHECK (mida_bytes >= 0),
    ordre      INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_lesson_documents_tenant_lesson_ordre
    ON academy_lesson_documents(tenant_id, lesson_id, ordre);

CREATE TABLE IF NOT EXISTS academy_lesson_videos (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id),
    lesson_id    UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    titol        TEXT NOT NULL,
    source       TEXT NOT NULL CHECK (source IN ('youtube', 'vimeo', 'r2')),
    external_url TEXT,
    embed_url    TEXT,
    playback_url TEXT NOT NULL,
    r2_key       TEXT,
    mime_type    TEXT,
    mida_bytes   BIGINT CHECK (mida_bytes IS NULL OR mida_bytes >= 0),
    ordre        INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_lesson_videos_tenant_lesson_ordre
    ON academy_lesson_videos(tenant_id, lesson_id, ordre);

CREATE TABLE IF NOT EXISTS academy_video_upload_tokens (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id),
    lesson_id           UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    titol               TEXT NOT NULL,
    r2_key              TEXT NOT NULL,
    mime_type           TEXT NOT NULL,
    expected_size_bytes BIGINT NOT NULL CHECK (expected_size_bytes > 0),
    mode                TEXT NOT NULL CHECK (mode IN ('r2', 'local')),
    expires_at          TIMESTAMPTZ NOT NULL,
    consumed_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_video_upload_tokens_tenant_lesson
    ON academy_video_upload_tokens(tenant_id, lesson_id);

CREATE TABLE IF NOT EXISTS academy_lesson_checklist_items (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    lesson_id  UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    ordre      INT NOT NULL DEFAULT 0 CHECK (ordre >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_academy_lesson_checklist_tenant_lesson_ordre
    ON academy_lesson_checklist_items(tenant_id, lesson_id, ordre);

CREATE TABLE IF NOT EXISTS academy_athlete_progress (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id),
    lesson_id       UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    athlete_id      UUID NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    first_viewed_at TIMESTAMPTZ,
    last_viewed_at  TIMESTAMPTZ,
    completed       BOOLEAN NOT NULL DEFAULT FALSE,
    completed_at    TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, lesson_id, athlete_id)
);

CREATE INDEX IF NOT EXISTS idx_academy_athlete_progress_tenant_lesson
    ON academy_athlete_progress(tenant_id, lesson_id);
CREATE INDEX IF NOT EXISTS idx_academy_athlete_progress_tenant_athlete
    ON academy_athlete_progress(tenant_id, athlete_id);

CREATE TABLE IF NOT EXISTS academy_athlete_checklist_progress (
    tenant_id         UUID NOT NULL REFERENCES tenants(id),
    lesson_id         UUID NOT NULL REFERENCES academy_lessons(id) ON DELETE CASCADE,
    checklist_item_id UUID NOT NULL REFERENCES academy_lesson_checklist_items(id) ON DELETE CASCADE,
    athlete_id        UUID NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    completed         BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, checklist_item_id, athlete_id)
);

CREATE INDEX IF NOT EXISTS idx_academy_athlete_checklist_tenant_lesson_athlete
    ON academy_athlete_checklist_progress(tenant_id, lesson_id, athlete_id);
