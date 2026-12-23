# Spec — Mòdul `form` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-23.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§5.7, §6.2, §6.3), [constitution.md](../constitution.md) (§8), [specs/tenant.md](./tenant.md), [specs/auth.md](./auth.md) i [specs/athlete.md](./athlete.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.

---

## 1. Context i objectiu

El mòdul `form` / `forms` ofereix un constructor de formularis personalitzables per club, una vista pública compartible amb branding del tenant i previsualització Open Graph, la gestió de respostes (estats, assignació a entrenador i notes internes), exportació a CSV i la conversió directa de respostes en atletes del club.

- **Aïllament multi-tenant**:
  - En rutes autenticades, el `tenant_id` es resol sempre des del JWT i totes les consultes filtren explícitament per `AND tenant_id = $tenant_id` (accés cross-tenant per ID → **`404`**).
  - En rutes públiques, el tenant es resol pel `nom_web` actiu; si el tenant no existeix o està inactiu → **`404`**.
- **Rols (RBAC)**:
  - `coach` (amb o sense `is_tenant_admin = true`): lectura i escriptura completa de tots els formularis i respostes del seu tenant (**Q3-A**). En «Crear atleta des de resposta» es manté la regla d'`athlete` (`coach` estàndard s'assigna l'atleta a si mateix; `is_tenant_admin` pot triar qualsevol coach actiu del tenant).
  - `athlete`: pot omplir formularis públics del seu tenant (amb preompliment i vinculació automàtica al seu `athlete_id` si té sessió iniciada); sense accés al constructor ni a la gestió de respostes (**`403`**).
  - `platform_admin`: sense accés (**`403`**).
- **Dependències entre mòduls**:
  - `tenant.Service`: branding públic per `nom_web` i llista d'entrenadors actius del tenant per a notificacions i assignació (mai importar `tenant.Repository`).
  - `athlete.Service`: resolució d'`athlete_id` per `user_id` en enviament autenticat i alta atòmica d'atleta des de resposta (mai importar `athlete.Repository`).
  - `storage.Uploader`: imatge de portada a Cloudflare R2 sota `tenants/<tenant_id>/form/<uuid>.<ext>` (amb fallback a disc local en desenvolupament).
  - `mailer.Sender`: notificació SMTP asíncrona multilingüe (`ca`/`es`/`en`) als entrenadors actius del tenant quan `notificar_entrenadors = true`, respectant `DISABLE_MAIL=true`.

---

## 2. Històries d'usuari

### US-FRM-01 — Llistar, cercar, filtrar i gestionar l'estat dels formularis
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** veure un llistat paginat dels formularis del club amb cerca i filtres,
**per** consultar-los, activar-los/desactivar-los i copiar-ne ràpidament l'enllaç públic.

**Criteris d'acceptació**:
- [ ] Accessible per a `coach` (amb o sense `is_tenant_admin`). `403` per a `athlete` i `platform_admin`; `401` sense sessió.
- [ ] Paginació amb `page` i `page_size` (`10` | `20` | `50`).
- [ ] Cerca per `titol` i filtre per `actiu` (`true` | `false` | `tots`).
- [ ] Cada fila mostra: `titol`, `slug`, estat `actiu`, indicador `notificar_entrenadors`, recompte de respostes (total i `pendent`), data d'actualització i accions ràpides (respostes, editar, clonar, copiar enllaç públic `/t/:nom_web/forms/:slug`, activar/desactivar, i esborrar només quan `responses_count == 0`).
- [ ] L'esborrat físic (amb `confirm: true` i modal de confirmació) només està permès si el formulari té `0` respostes; si ja té respostes → **`409 FORM_HAS_RESPONSES`** (cal desactivar-lo o clonar-lo).
- [ ] Estat buit clar quan no hi ha formularis o no coincideixen filtres, i estat d'error amb botó de reintentar.

### US-FRM-02 — Crear i editar formularis (constructor amb preguntes reordenables i portada R2)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** crear i editar formularis amb portada, configuració de notificacions i preguntes dinàmiques reordenables,
**per** captar informació d'atletes o persones interessades.

**Criteris d'acceptació**:
- [ ] Camps de capçalera:
  - `titol` (obligatori, 2–150 caràcters).
  - `slug` (obligatori, format `^[a-z0-9-]+$`, únic per tenant → **`409 FORM_SLUG_TAKEN`**, auto-generat a partir de `titol` i editable).
  - `descripcio` (opcional).
  - `imatge_portada_url` (pujada a R2 validant MIME d'imatge JPEG/PNG/WebP i mida màxima, amb opció de substituir o eliminar la portada).
  - `actiu` (booleà, per defecte `true`).
  - `notificar_entrenadors` (booleà, per defecte `true`).
- [ ] Preguntes reordenables (`ordre` enter >= 0, mínim 1 pregunta per guardar):
  - `pregunta` (text obligatori).
  - `tipus`: `text` | `textarea` | `number` | `select` | `multiselect` | `boolean`.
  - `opcions`: llista no buida d'strings obligatòria per a `select` i `multiselect`; buida/`null` per a la resta de tipus.
  - `obligatori` (booleà).
- [ ] **Bloqueig estructural amb respostes (Q4-B)**: un cop el formulari té `>= 1` resposta, queda **bloquejada qualsevol modificació estructural** de les preguntes (afegir, eliminar, reordenar o canviar `tipus`/`opcions`/`obligatori` → **`409 FORM_HAS_RESPONSES`**) i queda bloquejat l'esborrat físic. Només es permet editar metadades (`titol`, `descripcio`, `imatge_portada_url`, `actiu`, `notificar_entrenadors`). La UI mostra un avís clar amb acció ràpida **«Clonar formulari»** per crear una nova versió.
- [ ] Validacions controlades (`400`) i aïllament cross-tenant (`404`).

### US-FRM-03 — Clonar un formulari existent
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** clonar un formulari existent del meu club,
**per** reutilitzar-ne l'estructura sense tornar a crear totes les preguntes.

**Criteris d'acceptació**:
- [ ] Crea una còpia dins el mateix `tenant_id` amb títol derivat (p. ex. `<titol> (còpia)`), un nou `slug` únic per tenant (p. ex. `<slug>-copia`, `<slug>-copia-2`), totes les preguntes amb el seu `ordre`, `tipus`, `opcions` i `obligatori`, i el valor de `notificar_entrenadors` copiat.
- [ ] La còpia es crea amb `actiu = false` per defecte (per revisar abans de publicar), `0` respostes (no copia respostes) i estructura desbloquejada editable.
- [ ] Conserva una referència segura a la imatge de portada sense trencar l'original si un dels dos s'elimina.
- [ ] `404` cross-tenant; `403` per a `athlete` i `platform_admin`.

### US-FRM-04 — Vista pública del formulari i enviament de respostes
**Com a** persona externa o `athlete` del club,
**vull** obrir l'enllaç públic d'un formulari, omplir-lo i enviar la meva resposta,
**per** inscriure'm o fer arribar informació als entrenadors.

**Criteris d'acceptació**:
- [ ] Accessible sense login obligatori via URL pública **`/t/:nom_web/forms/:slug`** (**Q1-A**).
- [ ] Aplica dinàmicament el branding del tenant (`nom_comercial`, `logo_url`, `color_primari`, `color_secundari`, `idioma_defecte`).
- [ ] Si el tenant no existeix o està inactiu, o el formulari no existeix o té `actiu = false` → **`404`** / pantalla clara de formulari no disponible (sense filtrar informació d'altres tenants).
- [ ] **Camps fixos de capçalera (Q2-A)**: en tots els formularis s'inclouen `nom` (obligatori), `cognoms` (opcional) i `email` (obligatori i validat).
- [ ] Validació estricta al backend de totes les preguntes `obligatori` i dels tipus (`number` numèric vàlid, `boolean` booleà, `select` dins `opcions`, `multiselect` subconjunt no buit si obligatori dins `opcions`).
- [ ] Si l'usuari ja té sessió iniciada (`Authorization: Bearer` opcional) **dins del mateix tenant**: preomple `nom`, `cognoms` i `email` a la UI i el backend vincula automàticament la resposta al seu `athlete_id` (si té rol `athlete`; si és `coach` del mateix tenant, preomple nom/email sense `athlete_id`). Si la sessió pertany a un altre tenant, s'ignora silenciosament la vinculació i es tracta com un enviament públic.
- [ ] Si `notificar_entrenadors = true`, envia un email SMTP asíncron multilingüe (`ca`/`es`/`en` segons idioma de cada entrenador) als entrenadors actius del tenant (`role = 'coach'`, `actiu = true`), respectant `DISABLE_MAIL=true`.
- [ ] **Anti-spam i unicitat per email (Q5-B)**:
  - Rate limiting per IP al backend (màx. **10 enviaments/hora per IP i formulari** → **`429`**).
  - Camp *honeypot* ocult (si ve omplert, l'enviament es descarta silenciosament sense desar-lo ni enviar notificacions).
  - **Màxim 1 resposta per email normalitzat (`lower(trim(email))`) i formulari** → **`409 FORM_ALREADY_SUBMITTED`**.
- [ ] Confirmació visual clara en enviar correctament.

### US-FRM-05 — Previsualització Open Graph dinàmica
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** que en compartir l'enllaç del formulari per WhatsApp o xarxes socials aparegui la targeta amb títol, descripció i imatge de portada del formulari,
**per** millorar la presentació i conversió.

**Criteris d'acceptació**:
- [ ] Ruta compartible / Open Graph basada en `nom_web` + `slug` (**Q1-A**): endpoint backend `/api/public/tenants/:nom_web/forms/:slug/share` (i suport opcional de proxy per a crawlers/bots a `nginx.conf` sobre `/t/:nom_web/forms/:slug`).
- [ ] Retorna HTML vàlid amb meta tags Open Graph dinàmics (`og:title`, `og:description`, `og:image`, `og:url`, `og:type="website"`, més `twitter:card="summary_large_image"`).
- [ ] Si el formulari no té `imatge_portada_url`, fa fallback al `logo_url` del tenant (si existeix).
- [ ] Escapat HTML estricte de tots els valors dinàmics (`html/template`) per prevenir XSS.
- [ ] Redirecció automàtica cap a `/t/:nom_web/forms/:slug` per a navegadors humans.
- [ ] Si el tenant o formulari no existeix o no és actiu → **`404`**.

### US-FRM-06 — Llistar, filtrar i gestionar respostes
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** consultar les respostes rebudes d'un formulari, canviar-ne l'estat, assignar-les a un entrenador i afegir-hi notes internes,
**per** fer seguiment dels interessats i atletes.

**Criteris d'acceptació**:
- [ ] Tots els `coach` del tenant (amb o sense `is_tenant_admin`) veuen i gestionen totes les respostes del club (**Q3-A**).
- [ ] Taula paginada (`page`, `page_size`: `10` | `20` | `50`) ordenada de més recent a més antiga.
- [ ] Filtres per `estat` (`pendent` | `contactat` | `acceptat` | `descartat` | `tots`), per `assigned_coach_id` (incloent opció «Sense assignar») i cerca per nom o email del respondent.
- [ ] Vista de detall de la resposta amb totes les respostes a les preguntes, indicador de si ja està vinculada a un `athlete_id` (amb enllaç a la fitxa d'atleta si el coach hi té accés), selector d'`estat`, selector d'entrenador actiu del tenant (`assigned_coach_id` nullable; valida que el coach pertanyi al mateix tenant i estigui actiu) i `notes_internes` (mai exposades públicament ni a l'atleta).
- [ ] Aïllament cross-tenant (`404`); `403` per a `athlete` i `platform_admin`.

### US-FRM-07 — Exportar respostes a CSV
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** exportar les respostes d'un formulari a un fitxer CSV,
**per** treballar-les fora de l'aplicació o compartir-les internament.

**Criteris d'acceptació**:
- [ ] Genera un fitxer CSV UTF-8 (amb BOM opcional per compatibilitat amb Excel) descarregable (`Content-Type: text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="..."`).
- [ ] Respecta els filtres actius del llistat (`estat`, `assigned_coach_id`, cerca).
- [ ] Columnes fixes (data d'enviament, estat, nom, cognoms, email, entrenador assignat, vinculat a atleta, notes internes) + una columna per cada pregunta del formulari (estructura sempre consistent gràcies al bloqueig **Q4-B**).
- [ ] **Seguretat CSV**: escapat RFC 4180 i protecció contra *CSV Formula Injection* (neutralitzar valors que comencin per `=`, `+`, `-`, `@`, `\t` o `\r`).
- [ ] `403` per a `athlete` i `platform_admin`; `404` cross-tenant.

### US-FRM-08 — Crear atleta des d'una resposta
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** donar d'alta un nou atleta directament a partir d'una resposta de formulari,
**per** evitar copiar dades manualment i mantenir la traçabilitat.

**Criteris d'acceptació**:
- [ ] Disponible per a respostes que encara no tenen `athlete_id` vinculat (si ja està vinculada → **`409 RESPONSE_ALREADY_LINKED`**).
- [ ] Consumeix **`athlete.Service`** (mai `athlete.Repository`) per crear atòmicament `users` + `athletes` dins del `tenant_id` del JWT i registrar l'entrada inicial a `athlete_status_history`.
- [ ] **Flux modal preomplert (Q6-A)**:
  - Preomple `nom`, `cognoms` i `email` des de la resposta (editables abans de confirmar).
  - Camp `temporary_password` (amb botó de generació aleatòria, mín. 8 caràcters, `must_change_password = true`).
  - Selector d'entrenador (`coach_id`): editable per `is_tenant_admin = true` (qualsevol `coach` actiu del tenant); fixat al propi `coach` per a `coach` estàndard (**Q3-A**).
  - Camps opcionals/addicionals: `idioma` (per defecte idioma del tenant), `data_naixement`, `notes_entrenador` i `send_welcome_email` (booleà, per defecte `true`, respectant `DISABLE_MAIL=true`).
- [ ] Vincula `response.athlete_id` al nou atleta creat i passa automàticament `response.estat` a **`acceptat`** (**Q6-A**).
- [ ] Si l'email ja existeix globalment → **`409 EMAIL_TAKEN`**. `404` cross-tenant; `403` per a `athlete` i `platform_admin`.

---

## 3. Pantalles candidates per a Mockup (Web)

A `mockups/form/`:

1. `forms-list-web.html` — Llistat paginat de formularis (cerca, filtre d'estat, `slug`, recomptes de respostes, accions ràpides de copiar enllaç públic, clonar, activar/desactivar, esborrar si `0` respostes, estats buit i error).
2. `form-builder-web.html` — Constructor de formularis (títol, `slug`, descripció, pujada/previsualització de portada R2, toggles `actiu` i `notificar_entrenadors`, avís de camps fixos `nom`/`cognoms`/`email`, llista reordenable de preguntes amb tots els 6 tipus i opcions, estat bloquejat amb respostes + CTA «Clonar», previsualització Open Graph i errors de validació).
3. `form-public-web.html` — Vista pública del formulari amb branding dinàmic del tenant, portada, camps de contacte fixos (estat anònim i estat preomplert amb sessió iniciada), preguntes dinàmiques, confirmació post-enviament, errors (`400`, `409 FORM_ALREADY_SUBMITTED`, `429`) i estat formulari no disponible (`404`).
4. `form-responses-web.html` — Taula paginada de respostes amb filtres (estat, entrenador, cerca), exportació CSV, detall de resposta (estat, assignació a entrenador, notes internes, enllaç a atleta si vinculat) i modal **«Crear atleta des de resposta»**.

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-23)

1. **Q1 (`1-A`) — URL pública i Open Graph**: `/t/:nom_web/forms/:slug` (`slug` únic per tenant, auto-generat del títol i editable) + ruta `/api/public/tenants/:nom_web/forms/:slug/share` (i suport opcional de proxy a `nginx.conf` per a crawlers/bots) amb redirecció automàtica a l'SPA per a humans.
2. **Q2 (`2-A`) — Camps de contacte del respondent**: fixos en tots els formularis (`nom` obligatori, `cognoms` opcional, `email` obligatori i validat).
3. **Q3 (`3-A`) — Visibilitat entre `coach` estàndard i `is_tenant_admin`**: tots els `coach` del tenant veuen i gestionen tots els formularis i respostes; en «Crear atleta des de resposta» es manté la regla d'`athlete` (`coach` estàndard s'assigna l'atleta a si mateix; `is_tenant_admin` pot triar qualsevol coach actiu del tenant).
4. **Q4 (`4-B`) — Edició de preguntes i esborrat amb respostes**: un cop un formulari té `>= 1` resposta, es bloqueja qualsevol modificació estructural de les preguntes i l'esborrat físic (`409 FORM_HAS_RESPONSES`); només es poden editar metadades o desactivar-lo, i cal clonar-lo per crear una nova versió. L'esborrat físic (`confirm: true`) només es permet amb `0` respostes.
5. **Q5 (`5-B`) — Anti-spam i respostes múltiples**: rate limiting per IP (10 enviaments/hora per IP i formulari → `429`) + camp *honeypot* ocult + **màxim 1 resposta per email normalitzat i formulari** (`409 FORM_ALREADY_SUBMITTED`).
6. **Q6 (`6-A`) — Flux de «Crear atleta des de resposta»**: modal preomplert (`nom`, `cognoms`, `email`) + `temporary_password` (amb botó de generació aleatòria, mín. 8 caràcters, `must_change_password = true`), selector d'entrenador (si `is_tenant_admin`), `idioma`, `data_naixement`, `notes_entrenador` i `send_welcome_email` (per defecte `true`), via `athlete.Service`. Vincula `athlete_id` i passa automàticament l'estat de la resposta a `acceptat`.

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - CRUD i clonació de formularis (`service`, `handler`, `repository`), incloent unicitat de `slug` per tenant (`409 FORM_SLUG_TAKEN`).
  - Bloqueig estructural i d'esborrat quan el formulari té respostes (`409 FORM_HAS_RESPONSES`); esborrat físic permès amb `0` respostes i `confirm: true`.
  - Pujada i validació MIME/mida de portada R2 (`tenants/<tenant_id>/form/<uuid>.<ext>`).
  - Validació dels 6 tipus de pregunta (`text`, `textarea`, `number`, `select`, `multiselect`, `boolean`), `opcions` i obligatorietat.
  - Enviament públic anònim i autenticat (vinculació automàtica a `athlete_id` del mateix tenant; ignorar silenciosament sessió d'un altre tenant).
  - Unicitat per email normalitzat i formulari (`409 FORM_ALREADY_SUBMITTED`), rate limit (`429`) i *honeypot*.
  - Notificació SMTP asíncrona multilingüe als entrenadors actius quan `notificar_entrenadors = true` (respectant `DISABLE_MAIL=true`).
  - Renderitzat Open Graph amb fallback al logo del tenant i escapat HTML (anti-XSS).
  - Gestió de respostes: paginació, filtres (`estat`, `assigned_coach_id`, cerca), assignació validant coach actiu del mateix tenant, actualització de `notes_internes`.
  - Exportació CSV amb escapat RFC 4180 i protecció contra *CSV Formula Injection*.
  - Integració **«Crear atleta des de resposta»** via `athlete.Service` (`409 RESPONSE_ALREADY_LINKED`, `409 EMAIL_TAKEN`, vinculació d'`athlete_id` i transició automàtica a `acceptat`).
  - RBAC (`403` per a `athlete` i `platform_admin`) i aïllament cross-tenant (`404`).
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i crides `api.ts`.
  - Tests de les vistes: llistat de formularis (cerca, filtre, copiar enllaç, clonar, esborrat només amb 0 respostes, estats buit/error), constructor (reordenació, tipus condicionals d'`opcions`, portada, estat bloquejat amb respostes i CTA «Clonar», validacions), vista pública (branding dinàmic, preompliment amb sessió iniciada, confirmació, `409 FORM_ALREADY_SUBMITTED`, `429` i `404`), gestió de respostes (filtres, detall, CSV i modal de conversió a atleta).
