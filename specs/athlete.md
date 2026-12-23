# Spec — Mòdul `athlete` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-21.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md), [constitution.md](../constitution.md), [specs/tenant.md](./tenant.md) i [specs/auth.md](./auth.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.
> **Entitats sensibles**: `athletes`, `users` (soft-delete per defecte amb confirmació explícita; mai `DELETE` físic).

---

## 1. Context i objectiu

El mòdul `athlete` gestiona els atletes de cada club (tenant), la seva vinculació amb un entrenador (`role = 'coach'`), l'historial d'activació/desactivació i les seves dades econòmiques/fiscals (preparant la facturació de l'Èpica 4 `article` + `billing`).

- **Aïllament multi-tenant**: totes les consultes i mutacions resolen `tenant_id` exclusivament des del JWT i filtren per `AND tenant_id = $tenant_id` (retornant `404` davant accessos cross-tenant).
- **Rols compatibles**:
  - `coach` amb `is_tenant_admin = true` (*Admin del club*): gestiona **tots** els atletes del seu tenant, pot reassignar-los entre entrenadors i edita la seva secció econòmica/fiscal.
  - `coach` (`is_tenant_admin = false`): veu i gestiona **només els seus atletes assignats** (`403` si intenta accedir a un atleta d'un altre coach del mateix tenant; `404` cross-tenant). No pot editar `pausat_facturacio`, `article_quota_id` ni reassignar atletes a un altre entrenador.
  - `athlete`: consulta el seu entrenador assignat i les seves condicions econòmiques, i pot editar les seves pròpies dades fiscals.
  - `platform_admin`: sense accés (`403`).

---

## 2. Històries d'usuari

### US-ATH-01 — Llistar, cercar i filtrar atletes
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** veure un llistat paginat dels atletes amb cerca per nom, cognoms o email i filtre per estat (`actiu`/`inactiu`/`tots`),
**per** gestionar ràpidament el meu grup d'atletes (o tot el club si sóc Admin del club).

**Criteris d'acceptació**:
- [ ] Accessible per a `coach` (amb o sense `is_tenant_admin`). `403` per a `athlete` i `platform_admin`; `401` sense sessió.
- [ ] Un `coach` amb `is_tenant_admin = true` veu tots els atletes del seu tenant i disposa d'un **filtre opcional per entrenador**.
- [ ] Un `coach` estàndard veu i gestiona **només els seus atletes assignats** (`403` sobre atletes d'altres entrenadors del mateix tenant).
- [ ] Paginació amb `page` i `page_size` (`10` | `20` | `50`).
- [ ] Cada fila mostra: nom i cognoms, data de naixement (si s'ha informat), email, entrenador assignat, idioma, estat (`actiu`/`inactiu`), indicador de `pausat_facturacio` (visible per a `is_tenant_admin = true`) i accions ràpides.
- [ ] Estat buit clar quan no hi ha atletes o no coincideixen filtres, i estat d'error amb botó de reintentar.

### US-ATH-02 — Alta manual d'atleta
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** donar d'alta un nou atleta manualment al club,
**per** incorporar-lo sense esperar que ompli un formulari públic.

**Criteris d'acceptació**:
- [ ] Transacció PostgreSQL atòmica que crea `users` (`role = 'athlete'`, `is_tenant_admin = false`, `must_change_password = true`, `actiu = true`) i `athletes` vinculat al `tenant_id` del JWT i al `coach_id`.
- [ ] Camps obligatoris: `nom`, `email` (únic globalment; `409 EMAIL_TAKEN` si ja existeix), `temporary_password` (mínim 8 caràcters). Opcionals: `cognoms`, `data_naixement` (`YYYY-MM-DD`), `notes_entrenador` (text intern privat, mai visible per a l'atleta), `idioma` (`ca`|`es`|`en`, per defecte idioma del tenant), `send_welcome_email` (booleà, per defecte `true`, respectant `DISABLE_MAIL=true`).
- [ ] Assignació d'entrenador: si qui crea és `coach` estàndard, s'assigna obligatòriament a si mateix. Si és `coach` amb `is_tenant_admin = true`, pot triar qualsevol `coach` actiu del mateix tenant (`400`/`404` si l'entrenador és inactiu o d'un altre tenant).
- [ ] Registra una entrada inicial a `athlete_status_history` (`accio = 'activated'`).
- [ ] Opcionalment retorna o redirigeix a la fitxa del nou atleta.

### US-ATH-03 — Consultar i editar dades personals d'un atleta
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** veure la fitxa d'un atleta i editar les seves dades personals bàsiques,
**per** mantenir actualitzada la informació del club.

**Criteris d'acceptació**:
- [ ] Si l'atleta no existeix o pertany a un altre tenant, retorna **`404`** (protecció cross-tenant).
- [ ] Si un `coach` estàndard intenta veure o editar un atleta assignat a un altre entrenador, retorna **`403`**.
- [ ] Camps editables: `nom`, `cognoms`, `data_naixement` (`YYYY-MM-DD`, opcional), `notes_entrenador` (text intern privat, **mai** exposat a endpoints accessibles per `role = 'athlete'`), `idioma` (`ca`|`es`|`en`). *(L'email és només lectura aquí; l'atleta el pot canviar amb verificació via `US-AUTH-08`.)*
- [ ] Validacions controlades (`400`) i missatge clar d'èxit en desar.

### US-ATH-04 — Reassignar entrenador d'un atleta (`is_tenant_admin = true`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** reassignar un atleta a un altre entrenador actiu del meu club,
**per** equilibrar càrregues o cobrir baixes de l'equip tècnic.

**Criteris d'acceptació**:
- [ ] Només accessible per a `coach` amb `is_tenant_admin = true` (`403` per a `coach` estàndard, `athlete` i `platform_admin`).
- [ ] Valida que l'entrenador destí (`new_coach_id`) sigui un usuari amb `role = 'coach'` i `actiu = true` dins del mateix `tenant_id` (`404`/`400` en cas contrari).
- [ ] Registra el canvi a `athlete_status_history` (`accio = 'coach_reassigned'`, amb `changed_by` i `observacions`).
- [ ] Actualitza immediatament el nom de l'entrenador mostrat a la fitxa i al llistat.

### US-ATH-05 — Activar o desactivar atleta (soft-delete amb historial)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** desactivar o reactivar un atleta indicant-ne el motiu i observacions,
**per** gestionar baixes temporals o definitives sense perdre l'històric ni les factures.

**Criteris d'acceptació**:
- [ ] **Soft-delete obligatori**: mai s'executa `DELETE` físic sobre `athletes` ni `users`.
- [ ] Desactivar requereix **`confirm: true`** al backend i modal de confirmació explícita a la UI.
- [ ] En desactivar (`actiu = false`), s'actualitzen `users.actiu = false` i `athletes.actiu = false` en una transacció atòmica, bloquejant immediatament el login i refresc de l'atleta.
- [ ] `motiu` és una **llista tancada obligatòria en desactivar**: `baixa_voluntaria` | `lesio` | `impagament` | `altres`. S'acompanya d'`observacions` (text lliure opcional).
- [ ] Cada canvi d'estat s'enregistra a `athlete_status_history` (`accio`: `activated` | `deactivated`, `motiu`, `observacions`, `changed_by`, `created_at`) i és visible en ordre cronològic invers dins la fitxa de l'atleta.
- [ ] `404` cross-tenant; `403` si un `coach` estàndard intenta actuar sobre un atleta d'un altre coach.

### US-ATH-06 — Gestionar dades econòmiques i fiscals de l'atleta (`is_tenant_admin = true`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** consultar i editar les dades fiscals, la forma de pagament, la quota assignada i la pausa de facturació d'un atleta,
**per** tenir-lo llest per a la facturació mensual del club.

**Criteris d'acceptació**:
- [ ] Edició exclusiva per a `coach` amb `is_tenant_admin = true` (`403` per a `coach` estàndard i `athlete` sobre aquest endpoint admin).
- [ ] Camps fiscals: `nom_fiscal`, `tipus_id_fiscal` (`NIF` | `NIE` | `CIF` | `Passaport` | `Altre`), `nif_cif`, `adreca`, `cp`, `poblacio`, `provincia`, `pais` (per defecte `ES`), `telefon`.
- [ ] Camps econòmics: `forma_pagament` (`transferencia` | `sepa` | `targeta` | `efectiu`), `iban` (opcional, validació bàsica de format), `article_quota_id` (UUID nullable preparat per enllaçar amb `article` a l'Èpica 4) i `pausat_facturacio` (booleà).
- [ ] Quan canvia `pausat_facturacio`, es registra auditoria bàsica (`pausat_facturacio_at` i `pausat_facturacio_by`).
- [ ] `404` cross-tenant.

### US-ATH-07 — Consulta i auto-edició de dades fiscals pròpies (`athlete`)
**Com a** `athlete`,
**vull** veure qui és el meu entrenador assignat i actualitzar les meves dades fiscals,
**per** assegurar que les meves factures s'emetin correctament.

**Criteris d'acceptació**:
- [ ] Accessible només per a `role = 'athlete'` (`GET/PUT /athletes/me/billing-profile` o equivalent al contracte).
- [ ] L'atleta veu: nom de l'entrenador assignat, `data_naixement` (només lectura), forma de pagament, estat `pausat_facturacio` (només lectura) i les seves dades fiscals. **Mai** es retorna `notes_entrenador` a l'atleta.
- [ ] L'atleta pot editar **només** les seves dades fiscals (`nom_fiscal`, `tipus_id_fiscal`, `nif_cif`, `adreca`, `cp`, `poblacio`, `provincia`, `pais`, `telefon`). No pot modificar `pausat_facturacio`, `article_quota_id`, `forma_pagament`, `iban` ni `coach_id`.

### US-ATH-08 — Recuperació de contrasenya assistida d'un atleta
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** enviar un enllaç de restabliment de contrasenya a un atleta que gestiono des del llistat o la fitxa,
**per** ajudar-lo a recuperar l'accés sense conèixer ni establir la seva contrasenya.

**Criteris d'acceptació**:
- [ ] Reutilitza l'endpoint existent `POST /auth/assisted-password-reset` (`US-AUTH-09`).
- [ ] S'actualitza la comprovació a `auth.Service` (consumint un mètode de `athlete.Service`, mai `athlete.Repository`) perquè un **`coach` estàndard** pugui disparar el reset **només** per als seus atletes assignats (`403` per a atletes d'un altre coach o altres entrenadors; `404` cross-tenant).
- [ ] Un `coach` amb `is_tenant_admin = true` pot disparar-lo per a qualsevol atleta o entrenador actiu del seu tenant.
- [ ] Mai retorna el token ni la contrasenya a la resposta HTTP.

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el **Checkpoint 1**, l'Agent Mockup generarà 4 pantalles HTML+CSS autocontingudes a `mockups/athlete/`:

1. `athletes-list-web.html` — Taula paginada d'atletes (cerca, filtres d'estat i d'entrenador per `is_tenant_admin`, indicador de facturació pausada, estats buit/error i modal de confirmació de desactivació amb motiu i observacions).
2. `athlete-create-web.html` — Formulari/modal d'alta manual d'atleta (selector d'entrenador visible per a `is_tenant_admin`, contrasenya temporal, opció email de benvinguda, errors `400`/`409`).
3. `athlete-detail-web.html` — Fitxa d'atleta amb pestanyes: **Dades personals** (incloent reassignació d'entrenador i acció de reset assistit), **Historial d'estats** i **Dades econòmiques/fiscals** (visible/editable per a `is_tenant_admin`).
4. `athlete-my-billing-profile-web.html` — Vista pròpia de l'atleta (`athlete`): entrenador assignat, resum econòmic de només lectura i formulari editable de dades fiscals.

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-21)

1. **Visibilitat entre entrenadors estàndard (`1-A`)**: cada `coach` estàndard (`is_tenant_admin = false`) veu i gestiona **només els seus atletes assignats** (`403` sobre atletes d'altres entrenadors del mateix tenant; `404` cross-tenant). Un `coach` amb `is_tenant_admin = true` veu i gestiona tots els atletes del tenant.
2. **Format del `motiu` en desactivar (`2-B`)**: llista tancada obligatòria en desactivar (`baixa_voluntaria` | `lesio` | `impagament` | `altres`) + `observacions` (text lliure opcional).
3. **Camps addicionals (`3-B`)**: s'afegeixen `data_naixement` (`YYYY-MM-DD`, opcional, visible per l'atleta en lectura) i `notes_entrenador` (text intern privat, **mai** exposat a l'atleta).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - Tests unitaris de `service` i `handler`: alta atòmica `users` + `athletes`, validació d'email/contrasenya/IBAN/tipus ID fiscal, validació del format `data_naixement` (`YYYY-MM-DD`), validació estricta de l'enum `motiu` (obligatori en desactivar), `confirm: true` en desactivació, registre a `athlete_status_history`, reassignació d'entrenador (rebutjant coach inactiu o d'un altre tenant), pausa de facturació amb auditoria, auto-edició restringida de l'atleta i **verificació explícita que `notes_entrenador` mai es retorna a endpoints d'`athlete`**.
  - Tests d'integració/RBAC i **aïllament cross-tenant**: `404` en accedir/editar/desactivar/reassignar atletes d'un altre tenant; `403` si un `coach` estàndard intenta veure/editar/enviar reset a un atleta d'un altre coach; `403` si `athlete` o `coach` estàndard intenten editar dades econòmiques admin.
  - Tests actualitzats a `auth`: verificar que `US-AUTH-09` ara permet al `coach` estàndard enviar reset als seus atletes assignats i continua bloquejant (`403`) altres coaches i atletes aliens.
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i crides `api.ts`.
  - Tests de vistes: llistat d'atletes (cerca, filtres, estat buit, modal de desactivació amb selector tancat de `motiu`), formulari d'alta (`409 EMAIL_TAKEN`, `data_naixement`, `notes_entrenador`), fitxa amb pestanyes (edició, reassignació, historial d'estats, dades fiscals i reset assistit) i vista de dades fiscals pròpies de l'atleta (verificant absència de `notes_entrenador`).
