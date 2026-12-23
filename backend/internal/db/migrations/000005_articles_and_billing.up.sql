-- Èpica 4: article + billing (migració 000005)
-- Q4 Opció A: billing_clients és la font única de dades fiscals/pagament per a atletes i clients externs.

-- 1. Catàleg d'articles, serveis i quotes
CREATE TABLE IF NOT EXISTS articles (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID NOT NULL REFERENCES tenants(id),
    codi               TEXT,
    nom                TEXT NOT NULL,
    descripcio         TEXT NOT NULL DEFAULT '',
    categoria          TEXT NOT NULL CHECK (categoria IN ('quota_recurrent', 'puntual', 'esdeveniment')),
    periodicitat_mesos INT CHECK (periodicitat_mesos IS NULL OR periodicitat_mesos IN (1, 3, 6, 12)),
    preu_base          NUMERIC(12, 2) NOT NULL CHECK (preu_base >= 0),
    iva_percentatge    NUMERIC(5, 2) NOT NULL CHECK (iva_percentatge >= 0 AND iva_percentatge <= 100),
    preu_pvp           NUMERIC(12, 2) NOT NULL CHECK (preu_pvp >= 0),
    actiu              BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_article_periodicity CHECK (
        (categoria = 'quota_recurrent' AND periodicitat_mesos IS NOT NULL) OR
        (categoria <> 'quota_recurrent' AND periodicitat_mesos IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_articles_tenant_actiu ON articles(tenant_id, actiu);
CREATE INDEX IF NOT EXISTS idx_articles_tenant_categoria ON articles(tenant_id, categoria);
CREATE UNIQUE INDEX IF NOT EXISTS uq_articles_tenant_codi
    ON articles(tenant_id, LOWER(codi))
    WHERE codi IS NOT NULL AND codi <> '';

-- Enllaçar athletes.article_quota_id amb articles(id)
ALTER TABLE athletes
    ADD CONSTRAINT fk_athletes_article_quota
    FOREIGN KEY (article_quota_id) REFERENCES articles(id);

-- 2. Configuració fiscal del tenant
CREATE TABLE IF NOT EXISTS tenant_billing_config (
    tenant_id            UUID PRIMARY KEY REFERENCES tenants(id),
    rao_social           TEXT NOT NULL DEFAULT '',
    nom_comercial_fiscal TEXT NOT NULL DEFAULT '',
    nif_cif              TEXT NOT NULL DEFAULT '',
    adreca               TEXT NOT NULL DEFAULT '',
    cp                   TEXT NOT NULL DEFAULT '',
    poblacio             TEXT NOT NULL DEFAULT '',
    provincia            TEXT NOT NULL DEFAULT '',
    pais                 TEXT NOT NULL DEFAULT 'ES',
    email_administracio  TEXT NOT NULL DEFAULT '',
    telefon              TEXT NOT NULL DEFAULT '',
    iban_principal       TEXT,
    peu_legal            TEXT NOT NULL DEFAULT '',
    iva_defecte          NUMERIC(5, 2) NOT NULL DEFAULT 21.00 CHECK (iva_defecte >= 0 AND iva_defecte <= 100),
    dia_limit_pagament   INT NOT NULL DEFAULT 5 CHECK (dia_limit_pagament BETWEEN 1 AND 31),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3. Catàleg d'impostos (IVA)
CREATE TABLE IF NOT EXISTS billing_taxes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id),
    nom            TEXT NOT NULL,
    percentatge    NUMERIC(5, 2) NOT NULL CHECK (percentatge >= 0 AND percentatge <= 100),
    causa_exempcio TEXT NOT NULL DEFAULT '',
    per_defecte    BOOLEAN NOT NULL DEFAULT FALSE,
    actiu          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_billing_taxes_tenant ON billing_taxes(tenant_id, actiu);
CREATE UNIQUE INDEX IF NOT EXISTS uq_billing_taxes_tenant_default
    ON billing_taxes(tenant_id)
    WHERE per_defecte = TRUE AND actiu = TRUE;
CREATE UNIQUE INDEX IF NOT EXISTS uq_billing_taxes_tenant_nom_active
    ON billing_taxes(tenant_id, LOWER(nom))
    WHERE actiu = TRUE;

-- 4. Sèries de facturació
CREATE TABLE IF NOT EXISTS billing_series (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id),
    codi         TEXT NOT NULL,
    descripcio   TEXT NOT NULL DEFAULT '',
    tipus        TEXT NOT NULL CHECK (tipus IN ('ordinaria', 'rectificativa')),
    any_fiscal   INT NOT NULL CHECK (any_fiscal BETWEEN 2000 AND 2100),
    prefix       TEXT NOT NULL,
    ultim_numero INT NOT NULL DEFAULT 0 CHECK (ultim_numero >= 0),
    activa       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_billing_series_tenant_year_codi UNIQUE (tenant_id, any_fiscal, codi)
);

CREATE INDEX IF NOT EXISTS idx_billing_series_tenant ON billing_series(tenant_id, activa, tipus);

-- 5. Clients de facturació (font única de veritat de dades fiscals/pagament — Q4 Opció A)
CREATE TABLE IF NOT EXISTS billing_clients (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id),
    athlete_id      UUID REFERENCES athletes(id),
    nom_fiscal      TEXT NOT NULL DEFAULT '',
    tipus_id_fiscal TEXT NOT NULL DEFAULT 'NIF' CHECK (tipus_id_fiscal IN ('NIF', 'NIE', 'CIF', 'Passaport', 'Altre')),
    nif_cif         TEXT NOT NULL DEFAULT '',
    adreca          TEXT NOT NULL DEFAULT '',
    cp              TEXT NOT NULL DEFAULT '',
    poblacio        TEXT NOT NULL DEFAULT '',
    provincia       TEXT NOT NULL DEFAULT '',
    pais            TEXT NOT NULL DEFAULT 'ES',
    email           TEXT NOT NULL DEFAULT '',
    telefon         TEXT NOT NULL DEFAULT '',
    forma_pagament  TEXT NOT NULL DEFAULT 'transferencia' CHECK (forma_pagament IN ('transferencia', 'sepa', 'targeta', 'efectiu')),
    iban            TEXT,
    actiu           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_billing_clients_tenant_athlete
    ON billing_clients(tenant_id, athlete_id)
    WHERE athlete_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_billing_clients_tenant_actiu ON billing_clients(tenant_id, actiu);

-- Backfill de les dades fiscals existents d'athletes cap a billing_clients
INSERT INTO billing_clients (
    tenant_id,
    athlete_id,
    nom_fiscal,
    tipus_id_fiscal,
    nif_cif,
    adreca,
    cp,
    poblacio,
    provincia,
    pais,
    email,
    telefon,
    forma_pagament,
    iban,
    actiu,
    created_at,
    updated_at
)
SELECT
    a.tenant_id,
    a.id,
    COALESCE(NULLIF(a.nom_fiscal, ''), TRIM(u.nom || CASE WHEN u.cognoms <> '' THEN ' ' || u.cognoms ELSE '' END)),
    a.tipus_id_fiscal,
    a.nif_cif,
    a.adreca,
    a.cp,
    a.poblacio,
    a.provincia,
    a.pais,
    u.email,
    a.telefon,
    a.forma_pagament,
    a.iban,
    a.actiu,
    a.created_at,
    a.updated_at
FROM athletes a
JOIN users u ON u.id = a.user_id
ON CONFLICT DO NOTHING;

-- Eliminació de columnes duplicades d'athletes
ALTER TABLE athletes
    DROP COLUMN nom_fiscal,
    DROP COLUMN tipus_id_fiscal,
    DROP COLUMN nif_cif,
    DROP COLUMN adreca,
    DROP COLUMN cp,
    DROP COLUMN poblacio,
    DROP COLUMN provincia,
    DROP COLUMN pais,
    DROP COLUMN telefon,
    DROP COLUMN forma_pagament,
    DROP COLUMN iban;

-- 6. Factures de venda (F1 / R1 — Veri*factu friendly)
CREATE TABLE IF NOT EXISTS invoices (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID NOT NULL REFERENCES tenants(id),
    client_id             UUID NOT NULL REFERENCES billing_clients(id),
    serie_id              UUID NOT NULL REFERENCES billing_series(id),
    numero_factura        TEXT,
    tipus_factura         TEXT NOT NULL CHECK (tipus_factura IN ('F1', 'R1')),
    estat                 TEXT NOT NULL CHECK (estat IN ('esborrany', 'emesa')),
    data_emissio          DATE NOT NULL,
    data_venciment        DATE,
    emesa_at              TIMESTAMPTZ,
    periode               TEXT CHECK (periode IS NULL OR periode ~ '^\d{4}-(0[1-9]|1[0-2])$'),
    forma_pagament        TEXT NOT NULL CHECK (forma_pagament IN ('transferencia', 'sepa', 'targeta', 'efectiu')),
    notes                 TEXT NOT NULL DEFAULT '',
    base_imposable        NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total_iva             NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total                 NUMERIC(12, 2) NOT NULL DEFAULT 0,
    causa_exempcio        TEXT NOT NULL DEFAULT '',
    estat_cobrament       TEXT NOT NULL DEFAULT 'pendent' CHECK (estat_cobrament IN ('pendent', 'pagada', 'impagada')),
    data_cobrament        DATE,
    notes_cobrament       TEXT NOT NULL DEFAULT '',
    emissor_snapshot      JSONB,
    client_snapshot       JSONB,
    factura_origen_id     UUID REFERENCES invoices(id),
    motiu_rectificacio    TEXT,
    verifactu_estat       TEXT NOT NULL DEFAULT 'no_aplicable' CHECK (verifactu_estat IN ('no_aplicable', 'pendent', 'enviada', 'acceptada', 'rebutjada')),
    verifactu_hash        TEXT,
    verifactu_prev_hash   TEXT,
    verifactu_qr_data     TEXT,
    verifactu_sent_at     TIMESTAMPTZ,
    verifactu_response_ref TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_invoices_tenant_numero
    ON invoices(tenant_id, numero_factura)
    WHERE numero_factura IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_invoices_tenant_client_periode_f1
    ON invoices(tenant_id, client_id, periode)
    WHERE tipus_factura = 'F1' AND periode IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_estat_date ON invoices(tenant_id, estat, data_emissio DESC);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_client ON invoices(tenant_id, client_id, data_emissio DESC);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_origen ON invoices(tenant_id, factura_origen_id) WHERE factura_origen_id IS NOT NULL;

-- 7. Línies de factura
CREATE TABLE IF NOT EXISTS invoice_lines (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id),
    invoice_id     UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    ordre          INT NOT NULL,
    article_id     UUID REFERENCES articles(id),
    descripcio     TEXT NOT NULL,
    quantitat      NUMERIC(12, 2) NOT NULL CHECK (quantitat > 0),
    preu_unitari   NUMERIC(12, 2) NOT NULL,
    iva_percentatge NUMERIC(5, 2) NOT NULL CHECK (iva_percentatge >= 0 AND iva_percentatge <= 100),
    causa_exempcio TEXT NOT NULL DEFAULT '',
    base_linia     NUMERIC(12, 2) NOT NULL,
    iva_linia      NUMERIC(12, 2) NOT NULL,
    total_linia    NUMERIC(12, 2) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_invoice_lines_tenant_invoice ON invoice_lines(tenant_id, invoice_id, ordre);

-- 8. Certificats digitals del tenant (nivell crític — Q9: BYTEA xifrat AES-256-GCM)
CREATE TABLE IF NOT EXISTS tenant_certificates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id),
    subject             TEXT NOT NULL,
    nif                 TEXT NOT NULL DEFAULT '',
    issuer              TEXT NOT NULL,
    serial_number       TEXT NOT NULL,
    sha256_fingerprint  TEXT NOT NULL,
    valid_from          TIMESTAMPTZ NOT NULL,
    valid_until         TIMESTAMPTZ NOT NULL,
    p12_ciphertext      BYTEA NOT NULL,
    p12_nonce           BYTEA NOT NULL,
    password_ciphertext BYTEA NOT NULL,
    password_nonce      BYTEA NOT NULL,
    actiu               BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    deactivated_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_tenant_certificates_active
    ON tenant_certificates(tenant_id)
    WHERE actiu = TRUE;
CREATE INDEX IF NOT EXISTS idx_tenant_certificates_tenant_created
    ON tenant_certificates(tenant_id, created_at DESC);
