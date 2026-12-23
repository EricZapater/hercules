# Product Functional Spec — Hercules

> Font de veritat funcional per al projecte **Hercules**, complementària a [constitution.md](./constitution.md). Qualsevol dubte funcional que no estigui resolt aquí s'escala a l'Orquestrador i a l'humà abans d'implementar.

---

## 1. Visió i objectiu del producte

**Hercules** és una plataforma web **SaaS multi-tenant** per a clubs i equips d'entrenament esportiu que ofereix el nucli essencial de gestió diària (inspirada en una versió lleugera i modular de `trainee`), sense la sobrecàrrega d'un ERP complet ni de mòduls socials pesats.

- **Públic objectiu**: administradors de plataforma, entrenadors i atletes. **Usuari final no tècnic**: la UI web (MUI) ha de ser clara, consistent i usable sense formació prèvia.
- **Plataformes v1**: Backend API (Go + PostgreSQL) + Frontend web (React + TypeScript + Vite + MUI + Zustand). **Sense app mòbil nativa en v1**.
- **Idiomes**: Multiidioma **CAT (`ca`) / ESP (`es`) / ENG (`en`)** tant a la interfície web com a les plantilles de correu SMTP.

---

## 2. Arquitectura Multi-tenant i Aïllament

- **Model de dades**: Base de dades PostgreSQL compartida amb discriminador obligatori **`tenant_id UUID NOT NULL REFERENCES tenants(id)`** a totes les taules de domini (tret de `tenants` i de l'usuari `platform_admin`, on `users.tenant_id` és `NULL`).
- **Resolució del tenant**:
  - En rutes autenticades, el `tenant_id` **s'extreu sempre del JWT** validat al backend. Mai es confia en un `tenant_id` enviat al body, query o path per a operacions d'un usuari de tenant.
  - Totes les consultes per identificador (`GET/PUT/PATCH/DELETE .../:id`) han de filtrar explícitament per `AND tenant_id = $tenant_id`. Si el recurs existeix però pertany a un altre tenant, el backend retorna **`404 Not Found`** (mai `403`, per evitar filtració d'existència cross-tenant / IDOR).
- **Nom web i accés públic**:
  - Cada tenant disposa d'un `nom_web` únic (`^[a-z0-9-]+$`, a la UI *"Nom web"*) per identificar-lo en rutes públiques com `/t/:nom_web/login` (branding del club abans del login) i enllaços públics de formularis.
- **Unicitat d'emails**:
  - En v1, `users.email` és únic globalment (`UNIQUE(email)`), cosa que permet un login simple (email + contrasenya) sense requerir que l'usuari sàpiga ni escrigui el `nom_web` del seu club.
- **Emmagatzematge d'arxius (Cloudflare R2) i certificats digitals**:
  - Totes les imatges i fitxers multimèdia/documents (logos de tenant, portades de formularis/acadèmia/esdeveniments, documents adjunts i tracks GPX) es pugen a Cloudflare R2 sota el prefix `tenants/<tenant_id>/<modul>/...`.
  - Els **certificats digitals** (`.p12`/`.pfx`) per a Veri*factu **mai** van al bucket públic d'imatges: s'emmagatzemen sempre **xifrats a nivell d'aplicació (AES-256-GCM)** en un espai estrictament privat (bucket privat dedicat a R2 o `BYTEA` xifrat a PostgreSQL).

---

## 3. Rols i Matriu de Permisos (RBAC)

El sistema defineix **3 rols base** i un **permís compatible d'administrador del club (`is_tenant_admin`)** aplicable a entrenadors:

| Rol / Permís | Abast (`tenant_id`) | Responsabilitats principals |
|---|---|---|
| `platform_admin` | `NULL` (global) | Únic rol que pot crear, editar i activar/desactivar tenants, i crear/gestionar l'entrenador administrador inicial de cada tenant (`coach` amb `is_tenant_admin = true`). **No accedeix** a les dades operatives internes dels tenants. |
| `coach` + `is_tenant_admin = true` *(Admin del club)* | Tenant propi | **Compatibilitat total amb `coach`**: conserva totes les funcions d'entrenador (atletes assignats, disponibilitat, aparèixer al selector d'entrenadors) **i a més** gestiona la imatge/branding del tenant (nom comercial, logo, colors base), dades fiscals i facturació del tenant, gestió del **certificat digital** del tenant (pujada, consulta de metadades/caducitat, substitució i desactivació), gestió dels entrenadors del tenant (alta/baixa i flag `is_tenant_admin`, amb salvaguarda de mínim 1 `coach` actiu amb `is_tenant_admin = true`) i configuració d'activitats i cron del tenant. Restricció a BD: `CHECK (NOT is_tenant_admin OR role = 'coach')`. |
| `coach` (`is_tenant_admin = false`) | Tenant propi | Gestió dels seus atletes assignats, setmanes i matriu de disponibilitat, formularis i respostes, continguts de l'Acadèmia i sortides/esdeveniments del Club. **Sense accés** a branding, facturació ni certificats del tenant. |
| `athlete` | Tenant propi | Disponibilitat setmanal i plantilles pròpies, perfil/idioma/dades fiscals i descàrrega de les seves factures, catàleg i progrés de l'Acadèmia, consulta i inscripció a esdeveniments del Club. |

### Matriu resum de permisos per mòdul

| Mòdul | `platform_admin` | `coach` (`is_tenant_admin = true`) | `coach` | `athlete` |
|---|---|---|---|---|
| `tenant` (CRUD global) | Lectura/Escriptura | — | — | — |
| `tenant` (branding i entrenadors propis) | — | Lectura/Escriptura | Només lectura branding | Només lectura branding |
| `auth` (sessió i perfil propi) | Sí | Sí | Sí | Sí |
| `athlete` | — | Tots els del tenant | Només els assignats (o crear nous) | Només el seu perfil propi |
| `availability` (catàleg activitats i cron) | — | Lectura/Escriptura | Lectura | Lectura (actives) |
| `availability` (setmanes i matriu) | — | Totes / Equip | Propis atletes | Pròpia disponibilitat i plantilles |
| `article` | — | Lectura/Escriptura | — | — |
| `billing` (config, sèries, clients, factures, certificats) | — | Lectura/Escriptura | — | Només les seves factures i dades fiscals |
| `form` | — | Lectura/Escriptura | Lectura/Escriptura | Omplir públic/autenticat |
| `academy` | — | Lectura/Escriptura | Lectura/Escriptura | Lectura i progrés propi |
| `club` | — | Lectura/Escriptura | Lectura/Escriptura | Lectura i inscripció pròpia |

---

## 4. Política de Dades Sensibles i Seguretat

### Entitats marcades com a sensibles
Les següents entitats tenen consideració explícita de **dada sensible** (d'acord amb la secció 4 de [constitution.md](./constitution.md)):
- `tenants`
- `users`
- `athletes`
- `billing_clients`
- `invoices`
- `tenant_billing_config`
- `tenant_certificates` *(nivell crític)*

### Regles obligatòries
1. **Soft-delete per defecte**: Sobre les entitats sensibles no s'executen `DELETE` físics; s'aplica desactivació (`actiu = false` o `deleted_at`). Qualsevol operació destructiva excepcional requereix confirmació explícita al backend i mai pot trencar integritat històrica o fiscal.
2. **Immutabilitat fiscal**: Un cop una factura passa a estat `emesa`, queda congelada (no es pot editar ni eliminar mai). Els snapshots fiscals d'emissor i client es guarden en JSONB al moment d'emetre. Qualsevol correcció s'ha de fer mitjançant una **factura rectificativa (`R1`)** vinculada a la factura origen.
3. **Autenticació segura**:
   - Contrasenyes emmagatzemades amb `bcrypt` o `argon2`.
   - Tokens JWT amb expiració real i mecanisme de refresc/invalidació en logout.
   - Recuperació de contrasenya sense enumeració d'emails (resposta idèntica existeixi o no el correu).
4. **Control d'arxius pujats**: Validació de tipus MIME i mida màxima al backend abans de generar URL signada o pujar a Cloudflare R2.
5. **SQL segur**: Consultes explícites amb paràmetres posicionals (`$1, $2...`) i sempre acotades al `tenant_id` resolt pel middleware.
6. **Certificats digitals (Veri\*factu friendly)**:
   - Pujada validada al backend: es comprova que el fitxer `.p12`/`.pfx` i la contrasenya obren correctament un certificat X.509 amb clau privada vàlida, i se n'extreuen les metadades (titular/`subject`, NIF, emissor/`issuer`, número de sèrie, empremta SHA-256, `valid_from` i `valid_until`).
   - **Xifratge en repòs obligatori**: tant el binari del certificat com la seva contrasenya es xifren amb **AES-256-GCM** usant una clau mestra injectada per variable d'entorn (`CERT_ENCRYPTION_KEY`, mai al codi ni a la BD).
   - **Zero exposició per API**: cap endpoint retorna mai el fitxer `.p12`/`.pfx`, la clau privada ni la contrasenya (només metadades i estat de caducitat). Ni `platform_admin`, ni un `coach` sense `is_tenant_admin`, ni `athlete` tenen accés a aquest recurs; només un `coach` amb `is_tenant_admin = true` del mateix tenant.
   - En substituir un certificat, l'anterior passa a `actiu = false` per conservar traçabilitat històrica.

---

## 5. Definició Funcional dels Mòduls

Nomenclatura estricta segons [constitution.md](./constitution.md): **singular** al backend (`backend/internal/<domini>/`) i **plural** al frontend (`frontend/src/modules/<dominis>/`, tret d'invariants com `auth`, `availability`, `billing`, `academy`, `club`).

### 5.1. `tenant` / `tenants`
- **Gestió global (`platform_admin`)**:
  - Llistar, cercar i filtrar tenants (actius/inactius).
  - Crear un nou tenant (nom, `nom_web`, idioma per defecte `ca|es|en`, colors inicials) conjuntament amb el seu primer entrenador administrador (`coach` amb `is_tenant_admin = true`; nom, cognoms, email, contrasenya temporal amb canvi obligatori i email de benvinguda).
  - Activar/desactivar un tenant (soft-delete). Un tenant desactivat impedeix el login dels seus usuaris.
- **Branding i configuració del tenant (`coach` amb `is_tenant_admin = true`)**:
  - Editar nom comercial, logo (imatge a Cloudflare R2), color primari i color secundari (hex vàlids). El frontend aplica aquests colors i logo dinàmicament sobre el tema MUI en carregar la sessió o en rutes `/t/:nom_web/login`.
  - Idioma per defecte del tenant (`ca`, `es`, `en`).
- **Gestió d'entrenadors del tenant (`coach` amb `is_tenant_admin = true`)**:
  - Llistar entrenadors del tenant, donar d'alta nous entrenadors (`role = 'coach'` amb permís opcional `is_tenant_admin`), editar-los, activar/desactivar-los i activar/desactivar el permís `is_tenant_admin`.
  - **Salvaguarda**: el sistema impedeix desactivar o treure `is_tenant_admin` a l'últim `coach` actiu amb `is_tenant_admin = true` del tenant.
- **Endpoint públic de branding**:
  - `GET /public/tenants/:nom_web/branding` retorna únicament informació no sensible (`nom_comercial`, `nom_web`, `logo_url`, `color_primari`, `color_secundari`, `idioma_defecte`) per a `/t/:nom_web/login`.

### 5.2. `auth` / `auth`
- Login amb email i contrasenya (retorna `access_token` JWT de **15 minuts** + `refresh_token` revocable de **7 dies** en cookie `HttpOnly`, `SameSite=Lax`, `Secure` en producció + dades de l'usuari i branding del seu tenant).
- Rotació de `refresh_token` en renovació i revocació real en logout.
- Canvi de contrasenya (incloent flux de canvi obligatori en primer accés si `must_change_password = true`).
- Recuperació de contrasenya via email SMTP amb token d'un sol ús i expiració curta (sense enumeració d'emails).
- **Recuperació de contrasenya assistida**: un `coach` amb `is_tenant_admin = true` (sobre entrenadors i atletes del seu tenant) i un `coach` estàndard (sobre els seus atletes assignats) poden disparar l'enviament de l'enllaç de recuperació via SMTP sense veure ni establir la contrasenya.
- `GET /auth/me` i `PUT /auth/me` (nom, cognoms, idioma preferit `ca|es|en`).
- **Canvi d'email propi amb verificació**: sol·licitud validant contrasenya actual i unicitat global, enviament de token d'un sol ús a la nova adreça via SMTP i actualització efectiva només en confirmar el token.
- **Nota sobre registre públic**: en v1, l'alta de nous atletes es realitza per un entrenador (`coach`, amb o sense `is_tenant_admin`) o des del flux **"Crear atleta des de resposta de formulari"**, evitant registres anònims sense control en un entorn multi-tenant.

### 5.3. `athlete` / `athletes`
- Llistat paginat i cercable (nom, cognoms, email) amb filtre per estat (`actiu` / `inactiu` / `tots`) i per entrenador (si és `coach` amb `is_tenant_admin = true`).
- Alta manual d'atleta per part de `coach` (amb o sense `is_tenant_admin`; assignació d'entrenador + email opcional de benvinguda).
- Fitxa d'atleta:
  - Dades personals (nom, cognoms, email, `data_naixement` opcional, idioma, entrenador assignat amb opció de reassignació per `coach` amb `is_tenant_admin = true`) i `notes_entrenador` (text intern privat, mai visible per a l'atleta).
  - Estat actiu/inactiu (soft-delete) amb registre bàsic d'historial (`accio`, `motiu` tancat: `baixa_voluntaria` | `lesio` | `impagament` | `altres`, `observacions`, `changed_by`, `created_at`).
  - **Secció econòmica** (visible/editable per `coach` amb `is_tenant_admin = true` i de lectura per al propi atleta): dades fiscals (nom fiscal, NIF/CIF, adreça, CP, població, província, país, telèfon), article/quota assignat, forma de pagament (`transferencia`, `sepa`, `targeta`, `efectiu`), IBAN opcional i flag `pausat_facturacio`.

### 5.4. `availability` / `availability`
- **Catàleg d'activitats del tenant**: `nom`, `icona`, `color`, `ordre`, `activa` (soft-delete). Gestionable per `coach` amb `is_tenant_admin = true`.
- **Setmanes gestionades**:
  - `week_start` (sempre dilluns, format `YYYY-MM-DD`), `estat` (`oberta` | `tancada`).
  - Creació manual per part d'entrenador (`coach`, amb o sense `is_tenant_admin`) i **cron setmanal opcional** configurable per tenant per obrir la setmana següent automàticament.
- **Vista Atleta (Calendari setmanal)**:
  - Selecció de setmana oberta i assignació d'entrades (slots) per dia (`0..6`, ordre, `activitat_id`, `durada_hores`, `notes`) + notes generals de la setmana.
  - Acció **"Copiar dia"** a la resta de dies seleccionats.
  - **Plantilles de setmana**: desar la configuració actual com a plantilla reutilitzable, aplicar-la a una setmana oberta (ometent activitats inactives) i esborrar-la.
  - Marcar la setmana com a completada (`estat`: `esborrany` → `completada`).
- **Vista Entrenador (Matriu de disponibilitats)**:
  - Taula d'atletes per setmana seleccionada (amb filtre actius/inactius, absents i estat).
  - Visualització dels slots i notes de cada atleta.
  - Marcar/desmarcar la setmana d'un atleta com a **`gestionada/planificada`** (amb enviament opcional d'email d'avís a l'atleta).
  - Marcar/desmarcar un atleta com a **`absent`** aquella setmana (exclou l'atleta de recordatoris).
  - Botó per enviar un **recordatori manual per email** a un atleta pendent.

### 5.5. `article` / `articles`
- Catàleg unificat d'articles, serveis i quotes de facturació del tenant (`coach` amb `is_tenant_admin = true`):
  - `codi` (opcional, únic per tenant si s'informa), `nom`, `descripcio`.
  - `categoria`: `quota_recurrent` | `puntual` | `esdeveniment`.
  - `periodicitat_mesos`: `1` | `3` | `6` | `12` (obligatori si `quota_recurrent`, `null` en la resta).
  - `preu_base`, `iva_percentatge`, `preu_pvp` (calculats/consistents al backend).
  - `actiu` (soft-delete).
- Serveix tant per assignar quotes recurrents als atletes com per afegir conceptes a les factures de venda.

### 5.6. `billing` / `billing` *(només vendes)*
- **Configuració fiscal del tenant** (`tenant_billing_config`): raó social, nom comercial fiscal, NIF/CIF, adreça, CP, població, província, país, email d'administració, telèfon, IBAN principal, peu legal, IVA per defecte i dia límit de pagament.
- **Impostos (IVA)**: catàleg configurable per tenant (`nom`, `percentatge`, `causa_exempcio`, `per_defecte`, `actiu`).
- **Sèries de facturació**: configurables per tenant (`codi`, `descripcio`, `tipus`: `ordinaria` | `rectificativa`, `any_fiscal`, `prefix`, `ultim_numero`, `activa`). Numeració seqüencial **atòmica** per tenant i sèrie en emetre una factura.
- **Clients de facturació** (`billing_clients`): vinculats automàticament amb els atletes del tenant (1:1 opcional) + possibilitat d'alta manual de clients externs puntuals.
- **Graella de facturació mensual en bloc**:
  - Per un mes (`YYYY-MM`), mostra els atletes actius amb quota assignada no pausada i que no tinguin encara factura emesa per aquell període.
  - Permet revisar imports, marcar/desmarcar i emetre en bloc totes les factures seleccionades (en estat `esborrany` o directament `emesa`).
- **Factures de venda** (`invoices`) — *Veri\*factu friendly*:
  - Creació manual (seleccionant article o concepte lliure) amb una o diverses línies (o estructura simple coherent definida al contracte OpenAPI).
  - Cicle documental: **`esborrany`** (editable i esborrable) → **`emesa`** (immutable, numeració seqüencial atòmica sense salts per tenant i sèrie, `tipus_factura` `F1`/`R1`, `emesa_at` en UTC, `causa_exempcio` i snapshots fiscals JSONB congelats d'emissor i client).
  - Camps reservats per a **Veri\*factu** a `invoices`: `verifactu_estat` (`no_aplicable` | `pendent` | `enviada` | `acceptada` | `rebutjada`; per defecte `no_aplicable` en v1), `verifactu_hash`, `verifactu_prev_hash`, `verifactu_qr_data`, `verifactu_sent_at` i `verifactu_response_ref`.
  - Estats de cobrament: `pendent` | `pagada` | `impagada` (amb `data_cobrament` i notes).
  - **Factures rectificatives (`R1`)**: creació d'abonament total o parcial referenciant `factura_origen_id` i `motiu_rectificacio`.
  - **Renderitzat imprimible / PDF**: generació de factura neta en HTML imprimible / PDF descarregable amb el logo i dades fiscals congelades del tenant, i bloc reservat per al codi **QR Veri\*factu** quan `verifactu_qr_data` estigui informat.
  - **Portal de l'atleta**: vista "Les meves factures" (només factures emeses pròpies) + descàrrega PDF + edició de les seves dades fiscals al perfil.
- **Certificats digitals del tenant** (`tenant_certificates`):
  - Gestió exclusiva per **`coach` amb `is_tenant_admin = true`** del propi tenant (sense accés per a `platform_admin`, `coach` estàndard ni `athlete`).
  - Permet pujar un certificat `.p12`/`.pfx` + contrasenya (validat i xifrat amb AES-256-GCM al backend), consultar les metadades del certificat actiu (titular, NIF, emissor, número de sèrie, empremta SHA-256, dates de validesa i avís visual quan quedin < 30 dies o estigui caducat), substituir-lo per un de nou (marcant l'anterior com a `actiu = false`) o desactivar-lo.
  - Mai exposa el binari del certificat, la clau privada ni la contrasenya per API.

### 5.7. `form` / `forms`
- **Constructor de formularis** (`coach`, amb o sense `is_tenant_admin`):
  - `titol`, `descripcio`, `imatge_portada_url` (Cloudflare R2), `actiu`, `notificar_entrenadors` (booleà: envia email als entrenadors actius del tenant en rebre resposta).
  - Preguntes reordenables (`ordre`): `pregunta`, `tipus` (`text`, `textarea`, `number`, `select`, `multiselect`, `boolean`), `opcions`, `obligatori`.
  - Opció de clonar formulari existent dins del mateix tenant.
- **Formulari públic**:
  - URL compartible per tenant/formulari (sense login obligatori).
  - Endpoint de previsualització amb meta tags **Open Graph** dinàmics (`og:title`, `og:description`, `og:image`, `og:url`) perquè es vegi bé en compartir-lo per WhatsApp o xarxes.
  - Si l'usuari ja té sessió iniciada dins del mateix tenant, preomple nom i email i vincula automàticament la resposta al seu `athlete_id`.
- **Gestió de respostes**:
  - Taula paginada de respostes amb estats (`pendent`, `contactat`, `acceptat`, `descartat`), assignació opcional a un entrenador del tenant i notes internes.
  - Exportació a **CSV**.
  - Acció **"Crear atleta des de resposta"** (crea usuari + atleta al tenant, vincula la resposta i pot enviar email de benvinguda).

### 5.8. `academy` / `academy`
- **Categories** per tenant: `nom`, `ordre`, CRUD senzill (`coach`, amb o sense `is_tenant_admin`).
- **Lliçons** per tenant:
  - `titol`, `descripcio` (contingut en **Markdown**), `categoria_id`, `tags`, `ordre`, `publicada` (esborrany/publicada).
  - Portada i galeria d'imatges a **Cloudflare R2**.
  - Documents adjunts (PDF o altres) a **Cloudflare R2**.
  - Vídeos: suport tant per **URL externa incrustada (YouTube / Vimeo)** com per **pujada de fitxer a Cloudflare R2** (URL pre-signada).
  - Checklist opcional d'ítems accionables dins la lliçó.
- **Experiència atleta**:
  - Catàleg filtrable per categoria, tag i cerca de text (només lliçons `publicada = true`).
  - Vista de detall amb renderitzat Markdown, vídeo(s), imatges, descàrrega de documents i checklist interactiu.
  - Seguiment bàsic: marcar lliçó com a `vista` (automàtic en obrir) i `completada` (manual) + estat dels ítems del checklist.
- **Resum per entrenadors**:
  - Vista de gestió amb comptador/llistat bàsic de quins atletes actius han vist/completat cada lliçó.

### 5.9. `club` / `club`
Unificat en un sol mòdul net per a **sortides i esdeveniments interns del club** amb GPX:
- **Esdeveniments** (`club_events`):
  - `tipus`: `sortida` | `cursa` | `esdeveniment`.
  - `titol`, `descripcio`, `esport`, `data_hora`, `punt_trobada`, `google_maps_url`, `limit_places` (opcional), `portada_url` (Cloudflare R2), `estat` (`esborrany`, `oberta`, `tancada`, `realitzada`).
- **Modalitats / Distàncies** (`club_event_modalities`, 1 o més per esdeveniment):
  - `nom`, `color_hex`, `distancia_km`, `desnivell_positiu`, `nivell`, `gpx_url` / `gpx_r2_key` (fitxer `.gpx` a Cloudflare R2), `enllac_extern` (opcional), `ordre`.
  - Visualització del track **GPX en mapa i perfil altimètric** (Leaflet) + descàrrega del fitxer `.gpx`.
- **Inscripcions internes**:
  - Els atletes del tenant (i entrenadors) poden inscriure's/cancel·lar la inscripció triant modalitat mentre l'estat sigui `oberta` i no s'hagi arribat al límit de places.
  - Llista de participants visible dins del detall de l'esdeveniment.

---

## 6. Requisits Transversals

### 6.1. Multiidioma (`ca`, `es`, `en`)
- Tots els textos de la UI del frontend han d'anar externalitzats a fitxers de traducció (`ca`, `es`, `en`) amb `i18next` / `react-i18next`.
- La selecció d'idioma segueix la prioritat: preferència de l'usuari loguejat → idioma per defecte del tenant → idioma del navegador → `ca` com a fallback.
- Les plantilles d'email SMTP disposen de versió en `ca`, `es` i `en` segons l'idioma del destinatari.

### 6.2. Cloudflare R2 (imatges i fitxers) i magatzem privat de certificats
- Totes les imatges i fitxers de l'aplicació s'emmagatzemen a Cloudflare R2 amb estructura de claus `tenants/<tenant_id>/<modul>/<uuid>.<ext>`.
- En entorn local de desenvolupament (si no hi ha credencials R2 configurades), el servei pot fer fallback transparent a disc local (`/api/uploads/...`). En staging/producció, R2 és obligatori.
- **Excepció de seguretat — certificats digitals**: els fitxers `.p12`/`.pfx` **mai** es desen en un bucket públic ni amb URL pública. Si es guarden a R2, s'han d'ubicar en un bucket/espai estrictament privat i sempre pre-xifrats amb AES-256-GCM (o alternativament com a `BYTEA` xifrat a PostgreSQL).

### 6.3. Enviament de correus SMTP
- Servei SMTP asíncron (no bloqueja la resposta HTTP) amb plantilles HTML multilingües (`ca`, `es`, `en`):
  - Benvinguda i activació de nou tenant (primer `coach` admin) / nou entrenador / nou atleta.
  - Recuperació de contrasenya.
  - Nova resposta en un formulari (quan `notificar_entrenadors = true`).
  - Recordatori manual (i opcional automàtic) de disponibilitat setmanal.
  - Avís a l'atleta quan la seva setmana ha estat marcada com a `gestionada/planificada`.
- Variable d'entorn `DISABLE_MAIL=true` per seguretat en entorns locals/preproducció.

### 6.4. Testing obligatori
- Cap mòdul es considera acabat sense tests automatitzats que cobreixin happy paths, errors de validació, permisos RBAC i aïllament cross-tenant:
  - **Backend (Go)**: tests unitaris (`service`, `handler`, `shared`) i d'integració (`repository`/endpoints contra PostgreSQL de prova o capa de test equivalent) executats amb `go test -race ./...`.
  - **Frontend (React/TS)**: tests unitaris i de components/stores amb **Vitest** + **React Testing Library** executats amb `pnpm test`.

---

## 7. Fora d'abast explícit (v1)

No s'implementa en aquesta primera versió (ni s'ha d'anticipar amb taules o abstraccions especulatives):
- App mòbil nativa (`mobile/` / React Native / Expo).
- Compres, proveïdors, despeses operatives, P&L, cashflow dinàmic i conciliació bancària CSV.
- Cobraments parcials múltiples per factura i liquidacions/comissions entre entrenadors.
- Enviament telemàtic en temps real a l'AEAT (Veri\*factu). *(Sí que s'inclouen en v1 el model de factures **Veri\*factu friendly** amb camps reservats i l'emmagatzematge xifrat de certificats digitals per tenant, preparant la Fase 2.)*
- Competicions individuals d'atleta (A/B/C), planificació de macrocicles, tests/proves físiques, Wellness (Hooper) i plans de nutrició.
- Inscripció d'externs als esdeveniments del Club, CRM d'externs, carpooling (compartir cotxe), àlbum de fotos tipus Hoffman i estudis econòmics de Training Camps.
- Missatgeria/xat intern, notificacions Web Push (VAPID), tauler d'anuncis, bústia de feedback/tiquets i catàleg/botiga de roba o material amb talles.
- Magic links de l'Acadèmia amb lead-gate ni analítica segon a segon de reproducció de vídeo.
- Sincronització amb Brevo, impersonació d'usuaris i estadístiques avançades (MRR/churn).

---

## 8. Roadmap d'Èpiques

Cada èpica segueix el flux de [constitution.md](./constitution.md) (Spec + CP1 → Mockups + CP2 → OpenAPI + CP3 → Backend/Frontend → QA + Security + UX + CP4/CP5 → Infra/CP6):

1. **Èpica 0 — Scaffolding**: estructura del monorepo (`backend/`, `frontend/`, `pnpm-workspace.yaml`, `docker-compose.yml`, ESLint/Prettier, `golangci-lint`, `/health`, client Axios, setup i18n i tema MUI dinàmic base).
2. **Èpica 1 — `tenant` + `auth`**: multi-tenancy, gestió de tenants per `platform_admin`, branding i entrenadors per `coach` amb `is_tenant_admin = true`, login/sessió JWT, recuperació de contrasenya SMTP i pujada de logos a R2.
3. **Èpica 2 — `athlete`**: gestió d'atletes per tenant, assignació a entrenadors, historial d'estat i dades econòmiques/fiscals.
4. **Èpica 3 — `availability`**: catàleg d'activitats, setmanes (manual + cron opcional), calendari setmanal d'atleta amb plantilles i matriu d'entrenador (gestionada/absent/recordatori).
5. **Èpica 4 — `article` + `billing`**: catàleg d'articles/quotes, config fiscal/sèries/IVA, clients, graella de facturació mensual, factures de venda + rectificatives (amb camps **Veri\*factu friendly** i espai QR), gestió segura de **certificats digitals** per tenant (`tenant_certificates`), PDF imprimible i portal de factures de l'atleta.
6. **Èpica 5 — `form`**: constructor de formularis, vista pública amb Open Graph, gestió de respostes, exportació CSV i conversió a atleta.
7. **Èpica 6 — `academy`**: categories, lliçons Markdown amb R2 (imatges/docs/vídeo) i embeds YouTube/Vimeo, checklist i seguiment `vista`/`completada`.
8. **Èpica 7 — `club`**: sortides/esdeveniments amb modalitats, tracks GPX a R2 (mapa + perfil altimètric) i inscripcions internes.
