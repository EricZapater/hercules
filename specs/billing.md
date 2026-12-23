# Spec — Mòdul `billing` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-23.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§4, §5.6, §6.2), [constitution.md](../constitution.md) (§8), [specs/tenant.md](./tenant.md), [specs/athlete.md](./athlete.md) i [specs/article.md](./article.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.
> **Entitats sensibles**: `tenant_billing_config`, `billing_clients`, `invoices`, `tenant_certificates` *(nivell crític)*.

---

## 1. Context i objectiu

El mòdul `billing` gestiona la **facturació de vendes** del club: configuració fiscal del tenant, impostos (IVA), sèries de facturació, clients de facturació, graella de facturació mensual en bloc, factures ordinàries (`F1`) i rectificatives (`R1`), estats de cobrament, document imprimible/PDF, portal de factures de l'atleta i gestió segura de **certificats digitals** per tenant.

- **Fora d'abast explícit (v1)**: compres, proveïdors, despeses operatives, P&L, cashflow dinàmic, conciliació bancària CSV, cobraments parcials múltiples, liquidacions/comissions entre entrenadors i enviament telemàtic en temps real a l'AEAT (Veri\*factu — Fase 2).
- **Veri\*factu friendly**: les factures incorporen els camps reservats per a la Fase 2, el PDF/imprimible reserva l'espai del codi QR i els certificats digitals `.p12`/`.pfx` s'emmagatzemen sempre xifrats amb **AES-256-GCM**.
- **Aïllament multi-tenant**: totes les consultes i mutacions resolen `tenant_id` exclusivament des del JWT i filtren per `AND tenant_id = $tenant_id`. Accés cross-tenant per ID → **`404`**.
- **Rols (RBAC)**:
  - `coach` amb `is_tenant_admin = true`: lectura i escriptura completa de configuració fiscal, impostos, sèries, clients, graella mensual, factures (`F1`/`R1`), cobraments i certificats digitals del seu tenant.
  - `athlete`: **només** lectura de les seves pròpies factures en estat `emesa` + descàrrega/impressió PDF (**`403`** a tota la resta d'endpoints de `billing`; mai veu esborranys ni factures d'altres atletes).
  - `coach` estàndard (`is_tenant_admin = false`) i `platform_admin`: sense accés (**`403`**) a tot el mòdul, inclosos certificats digitals.
- **Dependències entre mòduls**: `tenant.Service` (branding/logo), `athlete.Service` (dades fiscals/econòmiques i resolució d'atleta) i `article.Service` (quotes i articles). Mai importar `repository` d'altres mòduls.

---

## 2. Històries d'usuari

### US-BIL-01 — Configuració fiscal del tenant (`tenant_billing_config`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** configurar les dades fiscals i de cobrament del meu club,
**per** poder emetre factures legals i consistents.

**Criteris d'acceptació**:
- [ ] Camps: `rao_social`, `nom_comercial_fiscal`, `nif_cif`, `adreca`, `cp`, `poblacio`, `provincia`, `pais` (per defecte `ES`), `email_administracio`, `telefon`, `iban_principal`, `peu_legal`, `iva_defecte` i `dia_limit_pagament` (1..31).
- [ ] Validacions de format al backend (`email_administracio`, `iban_principal`, `dia_limit_pagament`).
- [ ] Avís visual clar a la UI si falten els camps mínims obligatoris per emetre factures (`rao_social`, `nif_cif`, `adreca`, `cp`, `poblacio`, `pais`). Si s'intenta emetre una factura sense aquesta configuració mínima, el backend retorna **`409 BILLING_CONFIG_INCOMPLETE`**.
- [ ] Entitat sensible: sense `DELETE` físic.

### US-BIL-02 — Catàleg d'impostos (IVA)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** gestionar els tipus d'IVA i causes d'exempció del meu club,
**per** aplicar-los de forma consistent als articles i factures.

**Criteris d'acceptació**:
- [ ] Camps: `nom` (obligatori), `percentatge` (`0..100`, 2 decimals), `causa_exempcio` (opcional; recomanada/obligatòria quan `percentatge = 0`), `per_defecte` (booleà), `actiu` (soft-delete amb `confirm: true`).
- [ ] Màxim **1 impost `per_defecte`** actiu per tenant (actualització atòmica en marcar-ne un de nou).
- [ ] Salvaguarda: impedeix desactivar l'impost `per_defecte` sense assignar-ne prèviament un altre (`409`).
- [ ] **Seed automàtic editable**: cada tenant s'inicialitza amb impostos per defecte (`IVA General 21%` marcat `per_defecte`, `IVA Reduït 10%`, `IVA Superreduït 4%`, `Exempt 0%`), editables i desactivables per l'admin del tenant.

### US-BIL-03 — Sèries de facturació
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** crear i gestionar sèries de facturació ordinàries i rectificatives per any fiscal,
**per** mantenir una numeració seqüencial ordenada i sense salts.

**Criteris d'acceptació**:
- [ ] Camps: `codi` (únic per tenant i `any_fiscal` → `409`), `descripcio`, `tipus` (`ordinaria` | `rectificativa`), `any_fiscal` (enter), `prefix`, `ultim_numero` (enter >= 0; **només lectura** un cop la sèrie té factures emeses), `activa` (soft-delete amb `confirm: true`).
- [ ] Impedeix modificar `tipus`, `any_fiscal` o `prefix` si la sèrie ja té factures emeses (`409 SERIES_IN_USE`).
- [ ] Format de `numero_factura`: `<prefix><00001>` (**5 dígits** amb zeros a l'esquerra, p. ex. `F2026-00001` o `R2026-00001`), configurable via `prefix`.

### US-BIL-04 — Clients de facturació (`billing_clients`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** gestionar els clients de facturació del club (atletes vinculats i clients externs puntuals),
**per** facturar tant quotes d'atletes com serveis o col·laboracions externes.

**Criteris d'acceptació**:
- [ ] Llistat paginat (`page`, `page_size`), cerca (`nom_fiscal`, `nif_cif`, `email`), filtres per `tipus` (`atleta` | `extern` | `tots`) i `actiu` (`true` | `false` | `tots`).
- [ ] Vinculació 1:1 opcional amb `athletes` (`athlete_id` únic per tenant quan no és `NULL`).
- [ ] Alta/edició manual de clients externs puntuals (`nom_fiscal`, `tipus_id_fiscal`, `nif_cif`, `adreca`, `cp`, `poblacio`, `provincia`, `pais`, `email`, `telefon`, `forma_pagament`, `iban`).
- [ ] **Soft-delete obligatori** (`actiu = false`, `confirm: true`); mai `DELETE` físic.
- [ ] **Una sola taula de dades fiscals (`billing_clients`, Opció A)**: font única de veritat de dades fiscals i de pagament tant per a atletes vinculats (1:1 via `athlete_id`) com per a clients externs puntuals (`athlete_id IS NULL`). Les columnes fiscals i de pagament actuals d'`athletes` es migren a `billing_clients` mantenint els endpoints existents d'`athlete` (`US-ATH-06` i `US-ATH-07`) 100% retrocompatibles, sense duplicació ni divergència.

### US-BIL-05 — Factures de venda manuals: crear, editar i gestionar esborranys
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** crear i editar factures manuals en estat `esborrany` (o emetre-les directament),
**per** facturar conceptes puntuals, esdeveniments o serveis fora de la quota mensual.

**Criteris d'acceptació**:
- [ ] Camps de capçalera: `client_id`, `serie_id` (`tipus = 'ordinaria'`), `data_emissio`, `data_venciment`, `forma_pagament`, `periode` opcional (`YYYY-MM`), `notes`.
- [ ] **1 o més línies**: `article_id` opcional (si s'informa, preomple camps del catàleg però permet ajustar descripció/preu), `descripcio` (obligatòria), `quantitat` (> 0), `preu_unitari`, `iva_percentatge`, `causa_exempcio` (opcional).
- [ ] Tots els imports per línia i totals (`base_imposable`, `total_iva`, `total`) es calculen sempre al backend a 2 decimals.
- [ ] Edició permesa **únicament** mentre `estat = 'esborrany'`. Intentar editar una factura `emesa` retorna **`409 INVOICE_IMMUTABLE`**.
- [ ] Esborrat d'esborranys (`estat = 'esborrany'`, sense número fiscal): `DELETE` físic permès **únicament** en estat `esborrany` amb `confirm: true` al backend i modal de confirmació a la UI. Les factures `emesa` són sempre immutables i no s'esborren mai.

### US-BIL-06 — Emetre factura (immutabilitat fiscal, numeració atòmica i camps Veri\*factu)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** emetre una factura en esborrany amb numeració seqüencial garantida,
**per** obtenir un document fiscal immutable i preparat per a Veri\*factu.

**Criteris d'acceptació**:
- [ ] Transició `esborrany` → `emesa` dins d'una **transacció PostgreSQL atòmica**:
  - Bloqueig `SELECT ... FOR UPDATE` sobre la fila de la sèrie.
  - Increment seqüencial sense salts d'`ultim_numero` i assignació de `numero_factura`.
- [ ] Valida que existeix la configuració fiscal mínima del tenant (`409 BILLING_CONFIG_INCOMPLETE`) i les dades fiscals mínimes del client (`nom_fiscal`, `nif_cif` → `409 CLIENT_FISCAL_DATA_INCOMPLETE`).
- [ ] Congela snapshots JSONB:
  - `emissor_snapshot`: dades fiscals del tenant + `logo_url` del branding.
  - `client_snapshot`: dades fiscals completes del client.
- [ ] Assigna `tipus_factura` (`F1` o `R1`), `emesa_at` en UTC, `causa_exempcio` (agregada/per línia) i `estat_cobrament = 'pendent'`.
- [ ] Inicialitza els camps reservats **Veri\*factu**:
  - `verifactu_estat`: enum `no_aplicable` | `pendent` | `enviada` | `acceptada` | `rebutjada` (per defecte **`no_aplicable`** en v1).
  - `verifactu_hash`, `verifactu_prev_hash`, `verifactu_qr_data`, `verifactu_sent_at`, `verifactu_response_ref` (`NULL` en v1).
- [ ] **Immutabilitat estricta**: un cop `emesa`, qualsevol intent de modificar camps fiscals/línies o esborrar retorna **`409 INVOICE_IMMUTABLE`**.

### US-BIL-07 — Graella de facturació mensual en bloc
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** revisar tots els atletes elegibles d'un mes concret i generar o emetre les seves factures en bloc,
**per** facturar les quotes recurrents del club en pocs clics sense duplicats.

**Criteris d'acceptació**:
- [ ] Selector de mes (`periode`, format `YYYY-MM`).
- [ ] Llista atletes del tenant que compleixin: `actiu = true`, `article_quota_id IS NOT NULL`, `pausat_facturacio = false` i sense factura ordinària ja creada per aquell `periode`.
- [ ] Mostra per fila: atleta, article/quota, `periodicitat_mesos`, base, IVA, total, forma de pagament i avís si falten dades fiscals mínimes del client/atleta.
- [ ] Permet selecció múltiple (marcar/desmarcar files), escollir sèrie `ordinaria`, `data_emissio` i mode de creació (`esborrany` o `emesa`).
- [ ] Protecció contra duplicats al backend per `(tenant_id, athlete_id, periode)` (només factures ordinàries no anul·lades/no rectificatives).
- [ ] Retorna un resum detallat per atleta: creades/emeses vs omeses/errors (sense perdre les que sí s'han pogut processar si una fila concreta té dades fiscals incompletes).
- [ ] **Quotes plurimensuals (`periodicitat_mesos`: `3`, `6`, `12`)**: la graella mensual mostra totes les quotes actives no pausades sense factura ordinària aquell mes, amb etiqueta de periodicitat (`Mensual` / `Trimestral` / `Semestral` / `Anual`) i la **data de la darrera factura emesa** perquè l'admin decideixi si marcar-les.

### US-BIL-08 — Llistat de factures, detall i estats de cobrament
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** filtrar les factures del club, consultar-ne el detall complet i actualitzar-ne l'estat de cobrament,
**per** controlar pendents, pagades i impagades.

**Criteris d'acceptació**:
- [ ] Llistat paginat (`page`, `page_size`) amb cerca (`numero_factura`, nom fiscal client, NIF/CIF) i filtres (`estat`: `esborrany`/`emesa`; `tipus_factura`: `F1`/`R1`; `estat_cobrament`: `pendent`/`pagada`/`impagada`; `serie_id`; rang de dates; `client_id`).
- [ ] Vista de detall complet: snapshots congelats d'emissor i client, línies, desglossament d'IVA, estat de cobrament, enllaç a la factura origen o rectificatives vinculades i bloc reservat d'estat **Veri\*factu**.
- [ ] Actualització d'`estat_cobrament` (`pendent` | `pagada` | `impagada`), `data_cobrament` i `notes_cobrament` **només** sobre factures `emesa` (`400`/`409` en esborranys). Aquesta acció **mai** modifica camps fiscals ni snapshots.

### US-BIL-09 — Factures rectificatives (`R1`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** crear una factura rectificativa (total o parcial) vinculada a una factura emesa,
**per** corregir imports o emetre abonaments respectant la immutabilitat fiscal.

**Criteris d'acceptació**:
- [ ] Es crea a partir d'una factura `F1` en estat `emesa` del mateix tenant, informant `factura_origen_id`, `motiu_rectificacio` (obligatori) i una sèrie amb `tipus = 'rectificativa'`.
- [ ] No es pot rectificar un esborrany ni una altra rectificativa (`409`), ni superar l'import pendent de rectificar de la factura origen (`400`/`409`).
- [ ] En emetre-la, aplica numeració atòmica de la sèrie rectificativa, `tipus_factura = 'R1'`, snapshots congelats i immutabilitat.
- [ ] **Signe i efecte sobre l'origen**: les rectificatives `R1` registren els imports **en negatiu** (abonament per diferències) i **no** modifiquen automàticament l'`estat_cobrament` de la factura origen (l'admin el gestiona explícitament).

### US-BIL-10 — Renderitzat imprimible / PDF i Portal de factures de l'atleta
**Com a** `coach` amb `is_tenant_admin = true` o `athlete`,
**vull** visualitzar i descarregar/imprimir una factura en format net,
**per** conservar-la o lliurar-la al client/atleta.

**Criteris d'acceptació**:
- [ ] Document net amb: logo del tenant (`emissor_snapshot`), dades fiscals congelades d'emissor i client, `numero_factura`, dates, línies, desglossament d'IVA, `causa_exempcio` si aplica, forma de pagament / IBAN, `peu_legal` i **bloc reservat per al codi QR Veri\*factu** (mostrat quan `verifactu_qr_data` estigui informat).
- [ ] **Portal de l'atleta (`role = 'athlete'`)**:
  - Vista **"Les meves factures"** amb llistat paginat **únicament** de les seves pròpies factures `emesa` (mai esborranys ni factures d'altres atletes).
  - Filtres per any i `estat_cobrament`.
  - Vista de detall i descàrrega/impressió PDF.
  - Enllaç directe al perfil fiscal propi (`athlete-my-billing-profile`).
- [ ] Intent d'un atleta d'accedir a una factura aliena o en esborrany → **`404`** (o `403` si és ruta admin).
- [ ] Renderitzat imprimible/PDF implementat com a **vista HTML imprimible neta (`@media print` → "Imprimir / Desar PDF") al frontend** en v1 (sense dependència binària pesada al backend), deixant la porta oberta a endpoint PDF servidor si cal en Fase 2.

### US-BIL-11 — Gestió segura de certificats digitals (`tenant_certificates` — nivell crític)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** pujar, consultar, substituir i desactivar el certificat digital `.p12`/`.pfx` del meu club de manera segura,
**per** tenir el tenant preparat per a Veri\*factu sense exposar mai la clau privada.

**Criteris d'acceptació**:
- [ ] Accés **exclusiu** per a `coach` amb `is_tenant_admin = true` del propi tenant (**`403`** per a `platform_admin`, `coach` estàndard i `athlete`; **`404`** cross-tenant).
- [ ] Pujada `multipart/form-data` (fitxer `.p12`/`.pfx`, mida màx. 5 MB) + `password`:
  - Validació PKCS#12 al backend (`software.sslmate.com/src/go-pkcs12`): comprova que s'obre un certificat X.509 amb clau privada vàlida (**`400 INVALID_CERTIFICATE`** si el fitxer o la contrasenya no són vàlids).
  - Extracció automàtica de metadades: `subject` (titular), `nif`, `issuer` (emissor), `serial_number`, `sha256_fingerprint`, `valid_from`, `valid_until`.
  - **Xifratge obligatori en repòs (AES-256-GCM)**: tant el binari del certificat com la contrasenya es xifren amb `CERT_ENCRYPTION_KEY` (mai al codi, BD en clar ni logs). Si `CERT_ENCRYPTION_KEY` no està configurada o és invàlida → **`503`** controlat.
  - **Substitució atòmica**: en pujar un certificat nou, l'anterior actiu passa a `actiu = false` conservant traçabilitat històrica.
- [ ] Consulta del certificat actiu i històric: retorna **només** metadades i estat de caducitat calculat (`vigent` | `proper_a_caducar` quan queden < 30 dies | `caducat`).
- [ ] **Zero exposició per API**: cap endpoint retorna mai el fitxer `.p12`/`.pfx`, la clau privada ni la contrasenya.
- [ ] Desactivació manual (`actiu = false`) amb `confirm: true`.
- [ ] **Magatzem i caducitat**: el certificat `.p12`/`.pfx` i la seva contrasenya es desen xifrats amb AES-256-GCM com a **`BYTEA` dins PostgreSQL** (simple, atòmic i sense risc de bucket públic). Si el certificat ja està caducat (`valid_until <= now()`), el backend rebutja la pujada amb **`400 CERTIFICATE_EXPIRED`**.

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el **Checkpoint 1**, a `mockups/billing/`:

1. `billing-settings-web.html` — Configuració fiscal del tenant (`tenant_billing_config`), catàleg d'impostos (IVA), sèries de facturació i **certificat digital** (estat, avís < 30 dies / caducat, pujada `.p12`/`.pfx` + contrasenya, substitució, desactivació i històric).
2. `billing-clients-web.html` — Llistat paginat de clients de facturació (atletes vinculats + externs), filtres, modal crear/editar client extern i confirmació soft-delete.
3. `billing-monthly-grid-web.html` — Graella de facturació mensual en bloc (selector de mes, taula d'atletes elegibles amb avisos fiscals, selecció múltiple, acció crear esborranys / emetre en bloc i resum del resultat).
4. `invoices-list-web.html` — Llistat paginat de factures amb filtres (`estat`, `tipus_factura`, `estat_cobrament`, sèrie, dates), estats buit/error i accions ràpides.
5. `invoice-form-detail-web.html` — Creació/edició de factura manual (línies dinàmiques, selector d'article/concepte lliure, totals) i vista de detall de factura emesa (immutable, snapshots congelats, gestió de cobrament, modal rectificativa `R1`, botó PDF/imprimir i bloc Veri\*factu).
6. `athlete-my-invoices-web.html` — Portal "Les meves factures" per a `athlete` (només emeses, filtres, descàrrega/impressió PDF i enllaç directe a dades fiscals).

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-23)

| ID | Mòdul / US | Decisió aprovada |
|---|---|---|
| **Q1** | `article` / `US-ART-02` | Entrada bidireccional `preu_base` ↔ `preu_pvp` a la UI; `preu_base` i `iva_percentatge` com a font de veritat i càlcul/validació consistent de `preu_pvp` (2 decimals) al backend. |
| **Q2** | `billing` / `US-BIL-02` | Seed automàtic d'impostos inicials per tenant (`21%` marcat `per_defecte`, `10%`, `4%`, `Exempt 0%`), editables i desactivables per l'admin del tenant. |
| **Q3** | `billing` / `US-BIL-03` | Format de `numero_factura`: `<prefix><00001>` (**5 dígits** amb zeros a l'esquerra, p. ex. `F2026-00001`, `R2026-00001`). |
| **Q4** | `billing` / `US-BIL-04` | **Opció A — Taula única `billing_clients`**: font única de veritat de dades fiscals i de pagament tant per a atletes vinculats (1:1 via `athlete_id`) com per a clients externs puntuals (`athlete_id IS NULL`). Les columnes fiscals d'`athletes` es migren a `billing_clients` mantenint els endpoints d'`athlete` (`US-ATH-06` i `US-ATH-07`) 100% retrocompatibles. |
| **Q5** | `billing` / `US-BIL-05` | `DELETE` físic permès **només** per a esborranys (`estat = 'esborrany'`, sense número fiscal) amb `confirm: true`; factures `emesa` sempre immutables. |
| **Q6** | `billing` / `US-BIL-07` | La graella mensual mostra totes les quotes actives no pausades sense factura ordinària aquell mes, amb etiqueta de periodicitat (`Mensual`/`Trimestral`/`Semestral`/`Anual`) i la data de la darrera factura emesa. |
| **Q7** | `billing` / `US-BIL-09` | Rectificatives `R1` amb imports **en negatiu** (abonament per diferències); no canvia automàticament l'`estat_cobrament` de la factura origen. |
| **Q8** | `billing` / `US-BIL-10` | Vista HTML imprimible neta (`@media print` → "Imprimir / Desar PDF") al frontend en v1 (amb logo, snapshots congelats i bloc QR Veri\*factu). |
| **Q9** | `billing` / `US-BIL-11` | Certificat `.p12`/`.pfx` emmagatzemat com a **`BYTEA` xifrat amb AES-256-GCM dins PostgreSQL**; **rebutjar amb `400 CERTIFICATE_EXPIRED`** qualsevol certificat ja caducat. |

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - `tenant_billing_config`: validacions de format, detecció de configuració incompleta (`409 BILLING_CONFIG_INCOMPLETE`).
  - `taxes` (IVA): unicitat atòmica de `per_defecte`, salvaguarda en desactivar l'impost per defecte (`409`).
  - `series`: unicitat `(tenant_id, any_fiscal, codi)`, bloqueig d'edició si està en ús (`409 SERIES_IN_USE`), **numeració atòmica concurrent sense salts**.
  - `billing_clients`: vinculació 1:1 amb atleta, CRUD d'externs, soft-delete amb `confirm: true`.
  - `invoices`: càlculs de línies/totals al backend, transició `esborrany` → `emesa`, snapshots JSONB congelats, camps Veri\*factu inicials, **immutabilitat `409 INVOICE_IMMUTABLE`**, rectificatives `R1` (validació d'origen i límit d'import), actualització d'`estat_cobrament` sense alterar dades fiscals.
  - Graella mensual: filtratge d'atletes elegibles, protecció contra duplicats per `(tenant_id, athlete_id, periode)` i resum parcial d'èxits/errors.
  - `tenant_certificates`: validació PKCS#12 (vàlid, fitxer corrupte, contrasenya incorrecta), xifratge/desxifratge AES-256-GCM rodó, substitució atòmica (`actiu = false` a l'anterior), `503` sense `CERT_ENCRYPTION_KEY`, i **verificació explícita que cap endpoint ni log exposa el binari `.p12`/`.pfx`, la clau privada ni la contrasenya**.
  - RBAC i aïllament: **`403`** per a `platform_admin` i `coach` estàndard a tot el mòdul (inclosos certificats); `athlete` només accedeix a les seves factures `emesa` (mai esborranys ni alienes); **`404`** en qualsevol accés cross-tenant.
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Stores Zustand i crides `api.ts`.
  - Vistes: configuració fiscal + impostos + sèries + certificats digitals (avís caducitat < 30 dies, pujada, substitució, desactivació), clients, graella mensual (selecció, avisos fiscals, resum), llistat/creació/edició/detall/rectificativa de factures i portal "Les meves factures" de l'atleta.
