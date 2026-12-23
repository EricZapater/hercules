-- Revert Èpica 4: article + billing (migració 000005)

-- Re-afegir columnes fiscals i de pagament a athletes
ALTER TABLE athletes
    ADD COLUMN IF NOT EXISTS nom_fiscal      TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tipus_id_fiscal TEXT NOT NULL DEFAULT 'NIF' CHECK (tipus_id_fiscal IN ('NIF', 'NIE', 'CIF', 'Passaport', 'Altre')),
    ADD COLUMN IF NOT EXISTS nif_cif         TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS adreca          TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS cp              TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS poblacio        TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS provincia       TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pais            TEXT NOT NULL DEFAULT 'ES',
    ADD COLUMN IF NOT EXISTS telefon         TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS forma_pagament  TEXT NOT NULL DEFAULT 'transferencia' CHECK (forma_pagament IN ('transferencia', 'sepa', 'targeta', 'efectiu')),
    ADD COLUMN IF NOT EXISTS iban            TEXT;

UPDATE athletes a
SET nom_fiscal      = bc.nom_fiscal,
    tipus_id_fiscal = bc.tipus_id_fiscal,
    nif_cif         = bc.nif_cif,
    adreca          = bc.adreca,
    cp              = bc.cp,
    poblacio        = bc.poblacio,
    provincia       = bc.provincia,
    pais            = bc.pais,
    telefon         = bc.telefon,
    forma_pagament  = bc.forma_pagament,
    iban            = bc.iban
FROM billing_clients bc
WHERE bc.athlete_id = a.id AND bc.tenant_id = a.tenant_id;

ALTER TABLE athletes
    DROP CONSTRAINT IF EXISTS fk_athletes_article_quota;

DROP TABLE IF EXISTS tenant_certificates;
DROP TABLE IF EXISTS invoice_lines;
DROP TABLE IF EXISTS invoices;
DROP TABLE IF EXISTS billing_clients;
DROP TABLE IF EXISTS billing_series;
DROP TABLE IF EXISTS billing_taxes;
DROP TABLE IF EXISTS tenant_billing_config;
DROP TABLE IF EXISTS articles;
