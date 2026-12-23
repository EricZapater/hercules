# Spec — Mòdul `tenant` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-21.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) i [constitution.md](../constitution.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.
> **Entitats sensibles**: `tenants`, `users` (soft-delete per defecte; mai `DELETE` físic).

---

## 1. Context i objectiu

Permet que **Hercules** operi com a plataforma SaaS **multi-tenant** amb aïllament estricte de dades per club:
- El **`platform_admin`** (`tenant_id IS NULL`) és l'únic rol que crea, edita i activa/desactiva tenants i gestiona el seu primer entrenador administrador (`coach` amb `is_tenant_admin = true`). No accedeix a dades operatives internes dels tenants.
- Un **`coach` amb `is_tenant_admin = true`** (*Admin del club*) és plenament compatible amb el rol d'entrenador (conserva tots els permisos de `coach`) i a més gestiona la imatge de marca (branding), l'idioma per defecte i els entrenadors del seu propi tenant.
- El **`coach`** estàndard (`is_tenant_admin = false`) i l'**`athlete`** només poden llegir el branding del seu propi tenant.
- Les pantalles públiques (p. ex. `/t/:nom_web/login`) poden consultar únicament metadades públiques de branding mitjançant **`nom_web`**.

---

## 2. Històries d'usuari

### US-TEN-01 — Llistar i cercar tenants (`platform_admin`)
**Com a** `platform_admin`,
**vull** veure un llistat paginat de tots els tenants amb cerca per nom o `nom_web` ("Nom web") i filtre per estat (`actiu`/`inactiu`/`tots`),
**per** supervisar els clubs donats d'alta a la plataforma.

**Criteris d'acceptació**:
- [ ] Només accessible per a `platform_admin` (`403` per a `coach` —amb o sense `is_tenant_admin`— i `athlete`; `401` sense sessió).
- [ ] Cada fila mostra: nom comercial, `nom_web` ("Nom web"), logo (si n'hi ha), idioma per defecte, estat (`actiu`/`inactiu`), data de creació i comptador bàsic d'entrenadors/usuaris (sense exposar dades operatives ni factures).
- [ ] Permet cerca per text (`nom_comercial`/`nom_web`) i filtre per `actiu` (`true`/`false`/tots).
- [ ] Estat buit clar quan no hi ha coincidències o encara no existeixen tenants.
- [ ] Si falla la càrrega, es mostra un avís d'error comprensible amb opció de reintentar.

### US-TEN-02 — Crear un nou tenant i el seu primer entrenador admin (`platform_admin`)
**Com a** `platform_admin`,
**vull** crear un nou tenant juntament amb el seu primer entrenador administrador (`role = 'coach'`, `is_tenant_admin = true`),
**per** posar en marxa un nou club de manera atòmica.

**Criteris d'acceptació**:
- [ ] Només accessible per a `platform_admin` (`403` per a la resta de rols).
- [ ] Camps del tenant: `nom_comercial` (obligatori), `nom_web` (obligatori, format `^[a-z0-9-]+$`, únic globalment), `idioma_defecte` (`ca`|`es`|`en`, per defecte `ca`), `color_primari` i `color_secundari` (hex `#RRGGBB` opcionals amb valors per defecte).
- [ ] Camps del primer entrenador administrador (`role = 'coach'`, `is_tenant_admin = true`): `nom` (obligatori), `cognoms` (opcional), `email` (obligatori, format vàlid, únic globalment), `temporary_password` (contrasenya temporal, mínim 8 caràcters) que estableix `must_change_password = true`.
- [ ] L'operació s'executa en una **transacció PostgreSQL atòmica**: o es creen tenant i entrenador admin conjuntament, o no es crea res.
- [ ] Errors de validació controlats (`400`) i conflictes de `nom_web` o `email` duplicat (`409`) amb missatge clar al formulari.
- [ ] Un cop creat, envia notificació de benvinguda via SMTP (respectant `DISABLE_MAIL=true`).

### US-TEN-03 — Editar dades bàsiques d'un tenant (`platform_admin`)
**Com a** `platform_admin`,
**vull** editar el nom comercial, `nom_web` ("Nom web") o idioma per defecte d'un tenant existent,
**per** corregir errades administratives d'alta.

**Criteris d'acceptació**:
- [ ] Només accessible per a `platform_admin`.
- [ ] Si el tenant no existeix, retorna `404`.
- [ ] Si el nou `nom_web` ja existeix o no compleix `^[a-z0-9-]+$`, retorna `409` / `400`.
- [ ] No permet modificar dades fiscals de facturació ni certificats digitals (responsabilitat exclusiva d'un `coach` amb `is_tenant_admin = true`).

### US-TEN-04 — Activar o desactivar un tenant (`platform_admin`)
**Com a** `platform_admin`,
**vull** desactivar (soft-delete) o reactivar un tenant,
**per** suspendre o recuperar l'accés d'un club sense perdre el seu històric.

**Criteris d'acceptació**:
- [ ] Mai s'executa un `DELETE` físic sobre `tenants`.
- [ ] Desactivar un tenant requereix confirmació explícita a la UI i al backend (`confirm: true` o acció dedicada).
- [ ] Mentre un tenant estigui `actiu = false`:
  - cap usuari d'aquell tenant pot iniciar sessió ni renovar el token;
  - el seu endpoint públic de branding retorna `404`.
- [ ] Reactivar el tenant restableix immediatament l'accés dels usuaris actius d'aquell tenant.

### US-TEN-05 — Consultar i actualitzar el branding del propi tenant (`coach` amb `is_tenant_admin = true`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** personalitzar el nom comercial, el logo, els colors base i l'idioma per defecte del meu club,
**per** oferir una imatge coherent als meus entrenadors i atletes.

**Criteris d'acceptació**:
- [ ] Només un `coach` amb `is_tenant_admin = true` pot editar el branding (`403` per a `coach` estàndard, `athlete` i `platform_admin`).
- [ ] El `tenant_id` es resol **sempre des del JWT** (mai del body/URL).
- [ ] Camps editables: `nom_comercial` (obligatori), `color_primari` (`#RRGGBB`), `color_secundari` (`#RRGGBB`), `idioma_defecte` (`ca`|`es`|`en`), `logo_url` (o pujada de fitxer).
- [ ] La vista ofereix **previsualització en directe** dels colors i el logo aplicats al tema MUI abans de desar.
- [ ] En desar, el tema MUI i la capçalera de l'app s'actualitzen immediatament sense haver de tancar sessió.

### US-TEN-06 — Pujar el logo del tenant a Cloudflare R2 (`coach` amb `is_tenant_admin = true`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** pujar una imatge de logo per al meu club,
**per** mostrar-la al login del club, a la barra de navegació i a les factures.

**Criteris d'acceptació**:
- [ ] Només accessible per a `coach` amb `is_tenant_admin = true`.
- [ ] Validació estricta al backend de tipus MIME (`image/png`, `image/jpeg`, `image/webp`) i mida màxima (p. ex. 2 MB). Rebutja altres tipus (inclòs SVG no sanititzat) amb `400`.
- [ ] S'emmagatzema a Cloudflare R2 sota `tenants/<tenant_id>/branding/<uuid>.<ext>` (fallback local `/api/uploads/...` només en desenvolupament si no hi ha credencials R2).
- [ ] Mostra estat de càrrega i error clar si la pujada falla.

### US-TEN-07 — Consultar branding públic per `nom_web` (Sense autenticació)
**Com a** usuari no autenticat que visita `/t/:nom_web/login`,
**vull** veure el logo i els colors del meu club abans d'iniciar sessió,
**per** reconèixer fàcilment que estic al portal correcte.

**Criteris d'acceptació**:
- [ ] Endpoint públic `GET /public/tenants/:nom_web/branding`.
- [ ] Retorna **únicament** dades no sensibles: `nom_web`, `nom_comercial`, `logo_url`, `color_primari`, `color_secundari`, `idioma_defecte`.
- [ ] Si el `nom_web` no existeix o el tenant està `actiu = false`, retorna `404` (sense diferenciar els dos casos).

### US-TEN-08 — Gestionar entrenadors del propi tenant (`coach` amb `is_tenant_admin = true`)
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** llistar, donar d'alta, editar, activar/desactivar el permís compatible `is_tenant_admin` i activar/desactivar entrenadors del meu tenant,
**per** organitzar el meu equip tècnic sabent que un entrenador pot ser també administrador del club.

**Criteris d'acceptació**:
- [ ] Només accessible per a `coach` amb `is_tenant_admin = true` (`403` per a `coach` estàndard, `athlete` i `platform_admin`).
- [ ] Totes les consultes filtren per `tenant_id` del JWT. Intentar editar o desactivar un entrenador d'un altre tenant retorna `404`.
- [ ] Llistat paginat/cercable amb filtre `actiu`/`inactiu`/`tots`, mostrant nom, cognoms, email, permís `is_tenant_admin` ("Admin del club") i estat. Tots són `role = 'coach'`.
- [ ] Alta de nou entrenador: email únic globalment (`409` si ja existeix), `is_tenant_admin` (`true`/`false`, per defecte `false`), idioma (`ca`|`es`|`en`), contrasenya temporal amb `must_change_password = true`, enviament de correu de benvinguda via SMTP (`DISABLE_MAIL=true` respectat).
- [ ] **Recuperació assistida**: el `coach` amb `is_tenant_admin = true` disposa d'una acció per enviar un email de recuperació de contrasenya a qualsevol entrenador del seu tenant (sense veure ni establir la seva contrasenya; veure `US-AUTH-09`).
- [ ] **Salvaguarda obligatòria**: el backend rebutja amb `409` qualsevol intent de desactivar o treure `is_tenant_admin` a l'**últim `coach` actiu amb `is_tenant_admin = true`** del tenant.
- [ ] Soft-delete (`actiu = false`); mai `DELETE` físic. Un entrenador desactivat perd l'accés al login immediatament.

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el **Checkpoint 1**, l'Agent Mockup generarà els següents mockups HTML+CSS autocontinguts (`mockups/tenant/`):

1. `tenants-list-web.html` — Taula global de tenants (`platform_admin`) amb cerca, filtre d'estat, estats buit/error i modal/acció d'activar-desactivar amb confirmació.
2. `tenant-create-edit-web.html` — Formulari/modal de creació i edició de tenant (+ dades del primer entrenador admin `coach` + `is_tenant_admin` en creació, validacions i error de conflicte de `nom-web`).
3. `tenant-branding-web.html` — Configuració de branding del tenant (`coach` + `is_tenant_admin`): pujada de logo, selectors de color primari/secundari, idioma per defecte i vista prèvia en directe.
4. `tenant-coaches-web.html` — Gestió d'entrenadors del tenant (`coach` + `is_tenant_admin`): taula, alta/edició, toggle `is_tenant_admin`, confirmació de desactivació i alerta de salvaguarda de l'últim entrenador admin.

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-21)

1. **Bootstrap del primer `platform_admin`**: Variables d'entorn d'arrencada idempotents (`BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`) que creen el primer `platform_admin` només si encara no n'existeix cap (mai sobreescriuen un admin existent).
2. **Activació inicial de nous entrenadors (amb o sense `is_tenant_admin`)**: Contrasenya temporal + `must_change_password = true` (canvi obligatori al primer login) + email de benvinguda SMTP (`DISABLE_MAIL=true` respectat).
3. **Identificador públic**: `nom_web` ("Nom web") en lloc de `slug`.
4. **Rols compatibles**: `coach` i administrador del club (`is_tenant_admin: bool`) són compatibles (`CHECK (NOT is_tenant_admin OR role = 'coach')`).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - Tests unitaris de `service` i `handler`: validació de `nom_web` i colors hex, transacció atòmica en creació de tenant + primer `coach` amb `is_tenant_admin = true`, bootstrap idempotent, RBAC (`platform_admin`, `coach`+`is_tenant_admin`, `coach`, `athlete`), restricció de compatibilitat `is_tenant_admin` només per a `coach`, salvaguarda de l'últim entrenador admin actiu, validació de MIME/mida del logo (rebuig d'SVG/fitxers no permesos).
  - Tests d'integració de `repository`/endpoints: unicitat de `nom_web` i `email` (`409`), soft-delete (`actiu = false`), bloqueig de branding públic per a tenants inactius (`404`), i **proves d'aïllament cross-tenant** (un entrenador admin no pot llegir/editar/desactivar entrenadors d'un altre tenant → `404`).
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i crides `api.ts` (happy path i errors `400`/`403`/`404`/`409`).
  - Tests de vistes: llistat de tenants (cerca per `nom_web`, filtre, estat buit, confirmació de desactivació), formulari crear/editar tenant, pantalla de branding (previsualització i validació de colors), i taula d'entrenadors (alta, toggle `is_tenant_admin` i avís de salvaguarda).
