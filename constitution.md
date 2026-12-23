# Constitution — Felag

Aquest document és la font de veritat per a qualsevol agent que treballi en
aquest projecte. No es pot saltar ni reinterpretar sense actualitzar aquest
fitxer primer. **És un document plantilla, agnòstic de producte**: no conté
res específic d'un domini de negoci concret. 

## 0. Com s'usa aquesta plantilla

- Aquest fitxer i els nou fitxers d'agent de `.agent/` defineixen un
  sistema multiagent reutilitzable per a qualsevol projecte amb stack
  Go + React + React Native.
- **El que no canvia entre projectes**: l'stack tecnològic (secció 1), els
  rols i límits de cada agent, els checkpoints humans, el format dels
  informes.
- **El que sí canvia per projecte**: el domini de negoci, les entitats, els
  fluxos concrets, i qualsevol decisió llistada a la secció 8. Això viu a
  `product-functional-spec.md` (que cada projecte escriu abans de començar)
  i als `specs/<modul>.md` que genera l'Orquestrador per a cada èpica.

## 1. Stack tecnològic (no negociable, vàlid per a tots els projectes)

### Backend
- **Llenguatge**: Go (versió estable més recent, 1.26+)
- **Framework HTTP**: Gin
- **Base de dades**: PostgreSQL
- **Accés a dades**: SQL pur, sense ORM. Les queries viuen a la capa
  `repository` de cada mòdul, mai embegudes a handlers ni a la capa de
  servei.
- **Migracions**: `golang-migrate`, fitxers SQL explícits amb up/down, mai
  auto-generació d'esquema.
- **Arquitectura: modular per domini (screaming architecture)**, NO per
  capes planes. Cada domini de negoci és un paquet propi dins `internal/`,
  en **singular**, amb les seves pròpies capes a dins:
  ```
  backend/
    cmd/api
    internal/
      <domini>/
        handler.go       -> capa HTTP (Gin), sense lògica de negoci
        service.go        -> lògica de negoci
        repository.go     -> queries SQL d'aquest domini
        model.go            -> structs de domini
      shared/
        -> codi transversal real: middleware, response helpers, errors,
           validació genèrica. Només allò veritablement compartit per
           ≥2 mòduls.
      db/
        -> connexió, pool, migracions
  ```
- **Regla de dependència entre mòduls**: un mòdul pot dependre de `shared`,
  però mai importa directament el `repository` d'un altre mòdul. Si
  necessita dades d'un altre domini, ho fa via el `service` d'aquell
  domini.
- **Nomenclatura de nous mòduls**: singular, nom del domini de negoci, no
  de la taula (`enrollment`, no `enrollments_table`).

### Frontend web
- **Framework**: React (funcional, Hooks)
- **Build tool**: Vite
- **Llenguatge**: TypeScript per defecte
- **Gestor de paquets**: **pnpm únicament** (mai `npm install` ni `yarn`;
  si apareix un `package-lock.json` o un `yarn.lock`, és un error a
  corregir)
- **Gestió d'estat**: Zustand — un store per mòdul
- **Routing**: React Router
- **Component library**: MUI (Material UI)
- **HTTP client**: Axios, centralitzat a `src/api/client.ts` amb
  interceptors d'auth/errors
- **Arquitectura: modular per domini, en plural**:
  ```
  frontend/
    src/
      modules/
        <dominis>/
          views/          -> pàgines/rutes d'aquest mòdul
          components/     -> components NOMÉS usats dins d'aquest mòdul
          store.ts         -> store Zustand del mòdul
          api.ts            -> crides Axios específiques del mòdul
          types.ts           -> tipus TS (generats del contracte OpenAPI)
      components/
        -> components genuïnament compartits entre ≥2 mòduls
      hooks/
        -> lògica reutilitzable no visual (ex. useDebounce, usePagination)
      router/
      api/
        -> client.ts (Axios amb interceptors), config base
  ```

### Mobile
- **Framework**: React Native amb **Expo** (managed workflow per defecte;
  sortir-ne — "bare workflow" o mòduls natius custom — requereix
  confirmació humana explícita, no és una decisió que prengui l'agent
  mòbil sol)
- **Llenguatge**: TypeScript per defecte
- **Gestor de paquets**: pnpm (workspace compartit amb `frontend/`)
- **Navegació**: React Navigation
- **Gestió d'estat**: Zustand — un store per mòdul, mateix patró que el
  frontend web
- **Component library**: React Native Paper (Material Design, mateixa
  família visual que MUI al web, per facilitar coherència entre
  plataformes sense ser idèntiques)
- **HTTP client**: Axios, centralitzat a `src/api/client.ts` amb
  interceptors, mateix patró que el frontend web
- **Arquitectura: modular per domini, en plural**:
  ```
  mobile/
    src/
      modules/
        <dominis>/
          screens/        -> pantalles d'aquest mòdul
          components/     -> components NOMÉS usats dins d'aquest mòdul
          store.ts         -> store Zustand del mòdul
          api.ts            -> crides Axios específiques del mòdul
          types.ts           -> tipus TS (generats del contracte OpenAPI)
      components/
      hooks/
      navigation/
      api/
        -> client.ts
  ```

### Monorepo i eines transversals
- Un únic repositori a l'arrel amb `backend/`, `frontend/`, `mobile/`,
  `contracts/`, `specs/`, `mockups/`, `qa-reports/`, `ux-reports/`.
- `pnpm-workspace.yaml` a l'arrel, cobrint `frontend/` i `mobile/`
  (`backend/` no hi entra, és Go). Configuració compartida d'ESLint i
  Prettier a l'arrel del workspace JS.
- Els tipus TypeScript de `frontend/` i `mobile/` es generen del mateix
  contracte OpenAPI (`openapi-typescript` o equivalent), mai transcrits a
  mà per separat — evita que web i mòbil divergeixin del contracte real.

## 2. Regles d'arquitectura

- Separació estricta handler → service → repository **dins de cada mòdul**
  backend. Un handler mai fa una query SQL directament.
- Queries SQL explícites (no query builders dinàmics), amb paràmetres
  posicionals (`$1, $2...`).
- Un mòdul nou (backend, frontend o mobile) es crea només quan hi ha un
  domini de negoci clar. No crear mòduls per una sola pantalla o un sol
  endpoint si no representen un domini propi.
- Cap lògica de negoci crítica duplicada al frontend/mobile — el backend
  és sempre l'última paraula en validació. Frontend i mobile validen
  només per UX (feedback immediat), no per seguretat.
- El contracte OpenAPI (`contracts/<modul>.openapi.yaml`) és l'única font
  de veritat de la interfície entre backend i **tots dos** clients (web i
  mòbil). Cap dels dos client-side agents pot inventar-se camps,
  endpoints o codis d'error que no hi siguin.
- Autenticació: JWT o sessió — a decidir a l'spec de la primera feature
  d'auth de cada projecte, no assumit aquí.
- **Regla per decidir on viu un component** (frontend i mobile): si dubtes
  si és "compartit" o "del mòdul", la resposta per defecte és que viu al
  mòdul. Es promou a `/components` només quan un segon mòdul el necessita
  de veritat.

## 3. Convencions de codi

- Go: `gofmt` + `golangci-lint` obligatoris abans de donar per tancada una
  tasca.
- React/React Native + TS: ESLint + Prettier (config compartida a l'arrel
  del workspace); cap agent introdueix codi que trenqui el lint.
- Noms de taules i columnes a Postgres: `snake_case`. Noms de variables Go:
  convenció estàndard (`camelCase`/`PascalCase`). Noms de variables/funcions
  TS: `camelCase`; components React: `PascalCase`.
- Commits atòmics per tasca, missatges descriptius (mai "wip" ni "fix
  stuff").

## 4. Principis del projecte

- **Simplicitat abans que flexibilitat prematura**: no afegir capes
  d'abstracció (interfaces, factories) fins que hi hagi una necessitat
  real de substituir la implementació.
- **L'usuari final pot no ser tècnic**: qualsevol UI (web o mòbil) ha de
  ser clara sense necessitat d'explicació prèvia, tret que l'spec del
  projecte digui explícitament que el públic és tècnic.
- **Dades sensibles**: si `product-functional-spec.md` d'un projecte marca
  alguna entitat com a sensible (dades d'usuari, dades acadèmiques,
  financeres...), cap operació destructiva sobre aquesta entitat es fa
  sense confirmació explícita al backend (soft-delete per defecte, mai
  DELETE físic sense flag de confirmació). Si l'spec no diu res, no
  s'assumeix cap regla especial.

## 5. Quan un agent ha de generar spec/pla abans de codi

- Tasca simple (fix, ajust visual, canvi de text): pot anar directe a
  codi.
- Tasca que toca model de dades, afegeix un endpoint nou, o introdueix una
  entitat de domini nova: requereix spec + contracte OpenAPI abans
  d'implementar.
- Tasca ambigua o que afecta més d'un mòdul o més d'una plataforma
  (backend + web + mòbil alhora): requereix spec + contracte + revisió
  humana explícita abans d'implementar (veure Checkpoints, secció 7).

### Fitxers d'especificació per agent

```
<nom-projecte>/
  constitution.md            -> aquest document (regles globals, agnòstiques)
  product-functional-spec.md -> espec de producte d'AQUEST projecte concret
                                 (a escriure abans de començar; no la genera
                                 cap agent, la proporciona l'humà/producte)
  VERSION
  CHANGELOG.md
  .agent/
    orchestrator.md
    mockup-agent.md
    backend-agent.md
    frontend-agent.md
    mobile-agent.md
    qa-agent.md
    ux-agent.md
    infra-agent.md
    security-agent.md
  backend/
    Dockerfile                -> escrit per l'agent Infra
    ...
  frontend/
    Dockerfile                -> escrit per l'agent Infra
    ...
  mobile/
    eas.json / app.json       -> escrit per l'agent Infra
    ...
  pnpm-workspace.yaml
  docker-compose.yml          -> escrit per l'agent Infra
  .github/
    workflows/                 -> escrit per l'agent Infra
  contracts/
    <modul>.openapi.yaml       -> contracte validat del mòdul
  specs/
    <modul>.md                  -> èpica + històries d'usuari del mòdul
  mockups/
    <modul>/
      <pantalla>.html            -> mockup HTML+CSS autocontingut
      <pantalla>.jpg              -> captura estàtica (si cal compartir fora)
    approvals.md                 -> registre d'aprovació humana per pantalla
  qa-reports/
    <modul>.md                   -> informe QA (APTE/NO APTE)
  ux-reports/
    <modul>.md                   -> informe UX (APTE/A MILLORAR)
  security-reports/
    <modul>.md                   -> informe Security (SEGUR/NO SEGUR)
```

Cada fitxer d'agent respon, com a mínim: àmbit d'escriptura, font de
veritat, output esperat, i quan s'atura i pregunta en lloc de decidir sol.

## 6. Control de versions i changelog

- Semantic Versioning (`MAJOR.MINOR.PATCH`) al fitxer `VERSION` a l'arrel.
- **Únic responsable de pujar de versió i mantenir `CHANGELOG.md`:
  l'Orquestrador.** Cap altre agent (picacodis ni Infra) hi toca
  directament.
- `CHANGELOG.md` en format [Keep a Changelog](https://keepachangelog.com/).
- **Quan es puja de versió**: al Checkpoint 5 (merge a la branca principal
  d'un mòdul complet i validat), no abans.
- **Criteri de bump**:
  - `PATCH`: correccions sense canvi de contracte ni de comportament
    visible.
  - `MINOR`: mòdul o funcionalitat nova que no trenca cap contracte
    existent.
  - `MAJOR`: canvi que trenca un contracte OpenAPI ja validat i en ús.
    Requereix validació humana explícita abans de fer-se, com qualsevol
    canvi de contracte.
- Els tags de Git (`vMAJOR.MINOR.PATCH`) es creen alhora que es puja
  `VERSION`.

## 7. Flux de treball multiagent (nou rols)

El flux, de cap a cap, per a qualsevol èpica nova:

```
Humà envia èpica
   → Orquestrador (històries d'usuari, escala dubtes/buits, no inventa)
   → [Checkpoint 1: humà valida històries]
   → Agent Mockup (HTML+CSS, happy path + estats de notificació/error,
     sense codi d'aplicació, per a web i mòbil)
   → [Checkpoint 2: humà valida cada pantalla — si KO, torna a Mockup]
   → Orquestrador (contracte OpenAPI a partir d'històries + mockups aprovats)
   → [Checkpoint 3: humà valida el contracte — si KO, torna a l'Orquestrador]
   → Backend + Frontend + Mobile (en paral·lel, contra el mateix contracte
     i els mateixos mockups aprovats)
   → Agent QA + Agent Security (en paral·lel, cadascun executant l'app de
     veritat en local; tots dos són gates bloquejants)
   → [Checkpoint 4: veredicte QA (APTE/NO APTE) + veredicte Security
     (SEGUR/NO SEGUR) — qualsevol dels dos negatiu bloqueja i torna a
     l'agent d'implementació corresponent]
   → Agent UX (en paral·lel a QA/Security o just després, compara amb els
     mockups aprovats — el seu informe és consultiu, no bloqueja)
   → [Checkpoint 5: humà revisa i decideix el merge, amb informes QA +
     Security + UX com a input]
   → Agent Infra (pipeline, build, un cop mergejat)
   → [Checkpoint 6: humà valida abans de desplegament real a staging/
     producció o publicació a stores]
```

Nota important sobre l'ordre real: QA i Security **poden córrer en
paral·lel** entre ells (tots dos necessiten l'aplicació engegada en
local, i cap dels dos escriu codi, així que no hi ha conflicte d'àmbit).
L'UX pot començar tan aviat com hi hagi una versió funcional, sense
esperar el veredicte de cap dels altres dos. Però el Checkpoint 5 (merge)
**no es pot superar** fins que QA sigui APTE **i** Security sigui SEGUR —
l'informe UX hi és com a input, no com a bloqueig.

Si a qualsevol punt un agent es troba amb una ambigüitat que els fitxers
que té no resolen, **no improvisa**: escala a l'Orquestrador, que ho eleva
a l'humà si cal. Un "torna enrere" en aquest flux mai el decideix un agent
sol — sempre és una resposta humana explícita (KO) a un checkpoint.

### Rol 1 — Orquestrador
Tradueix èpiques en històries d'usuari (mai n'inventa cap per omplir buits
— escala), dissenya el contracte OpenAPI un cop els mockups estan
aprovats, dispara els agents d'implementació, recull informes de QA/UX,
i és l'únic que toca `VERSION`/`CHANGELOG.md`. Àmbit d'escriptura:
`specs/`, `contracts/`, `VERSION`, `CHANGELOG.md`. Mai codi.

### Rol 2 — Agent Mockup
Produeix mockups HTML+CSS autocontinguts de cada pantalla (web i mòbil),
mostrant el happy path i els estats de notificació/error rellevants. No
escriu codi d'aplicació ni interactivitat real. Bloqueja l'entrega a
qualsevol agent d'implementació fins a l'aprovació humana explícita per
pantalla. Àmbit d'escriptura: `mockups/`.

### Rol 3 — Agent Backend
Implementa el backend Go seguint el contracte OpenAPI validat. Àmbit:
`backend/`. Branca: `feat/<modul>-backend`.

### Rol 4 — Agent Frontend
Implementa el frontend React seguint el mateix contracte. Àmbit:
`frontend/`. Branca: `feat/<modul>-frontend`.

### Rol 5 — Agent Mobile
Implementa l'app React Native seguint el mateix contracte. Àmbit:
`mobile/`. Branca: `feat/<modul>-mobile`.

### Rol 6 — Agent QA
Valida compliment funcional, qualitat de codi i homogeneïtat dels tres
codebases, executant-los de veritat en local (backend, web, i mòbil via
simulador/emulador o Expo Go). Àmbit d'escriptura: `qa-reports/`.
Veredicte: APTE / NO APTE.

### Rol 7 — Agent UX
Valida experiència d'ús real en web i mòbil, comparant amb els mockups
aprovats i entre plataformes. Àmbit d'escriptura: `ux-reports/`.
Veredicte: APTE / A MILLORAR.

### Rol 8 — Agent Infra
Responsable de Docker/CI-CD per a backend i frontend, i de la
configuració de build/publicació per a mòbil (EAS o equivalent). Mai
lògica de negoci. Àmbit: `backend/Dockerfile`, `frontend/Dockerfile`,
`mobile/eas.json`/`app.json`, `docker-compose.yml`,
`.github/workflows/`. Mai desplegament real sense Checkpoint 6.

### Rol 9 — Agent Security
Valida seguretat dels tres codebases mitjançant revisió i **proves
d'atac reals contra l'app engegada en local** (autenticació, autorització/
IDOR, injecció, exposició de dades/secrets, dependències vulnerables).
Àmbit d'escriptura: `security-reports/`. Veredicte: SEGUR / NO SEGUR —
**bloqueja el merge igual que el QA**, en paral·lel a ell.

### Checkpoints humans (resum)
- **Checkpoint 1**: històries d'usuari.
- **Checkpoint 2**: cada pantalla de mockup (web i mòbil).
- **Checkpoint 3**: contracte OpenAPI.
- **Checkpoint 4**: veredictes QA + Security (bloqueig automàtic per
  procés si algun dels dos és negatiu; no cal que l'humà intervingui
  perquè el bloqueig ja és efectiu, però qualsevol reobertura de
  l'ambigüitat s'eleva a l'humà).
- **Checkpoint 5**: merge a la branca principal (requereix QA APTE +
  Security SEGUR; informe UX com a suport, no com a bloqueig).
- **Checkpoint 6**: primer desplegament real a staging/producció o
  primera publicació a stores.

## 8. Fora d'abast / decisions específiques del projecte

Les decisions detallades de producte i domini viuen a
[`product-functional-spec.md`](./product-functional-spec.md). Aquest resum
fixa les decisions arquitectòniques i els límits d'abast específics
d'**Hercules**:

### Decisions actives (v1)
- **Sense app mòbil nativa inicialment**: `mobile/` no s'implementa a la v1.
  Els checkpoints, mockups i informes de QA/UX/Security s'apliquen únicament
  a `backend/` i `frontend/`.
- **Arquitectura multi-tenant**:
  - Base de dades PostgreSQL compartida amb `tenant_id UUID NOT NULL`
    obligatori a totes les taules de domini.
  - El `tenant_id` es resol sempre des del JWT al backend (mai del payload
    o query en rutes de tenant). Totes les consultes per ID filtren per
    `AND tenant_id = $tenant_id` (retornant `404` davant accessos
    cross-tenant).
  - Rols base: `platform_admin` (`tenant_id IS NULL`, únic rol que crea
    tenants), `coach` (entrenador del tenant) i `athlete` (atleta del
    tenant). El permís d'administrador del club (`is_tenant_admin: bool`)
    és **compatible amb `coach`**: un `coach` amb `is_tenant_admin = true`
    conserva totes les funcions d'entrenador i a més gestiona branding,
    facturació, certificats digitals i entrenadors del seu tenant
    (`CHECK (NOT is_tenant_admin OR role = 'coach')`).
  - Identificador públic del tenant: `nom_web` (format `^[a-z0-9-]+$`,
    únic globalment, URL `/t/:nom_web/login`).
  - Emails d'usuari únics globalment en v1.
- **Multiidioma**: suport complet a `ca`, `es` i `en` tant a la UI web
  (`i18next`/`react-i18next`) com a les plantilles d'email SMTP.
- **Integracions externes aprovades**:
  - **Cloudflare R2** per a totes les imatges i fitxers (logos, portades,
    documents adjunts, vídeos opcionals i tracks GPX), prefixats per
    `tenants/<tenant_id>/<modul>/...`, amb fallback a disc local només en
    desenvolupament local si no hi ha credencials R2. Els **certificats
    digitals** (`.p12`/`.pfx`) mai van en un bucket públic: si s'emmagatzemen
    a R2, van a un bucket estrictament privat i pre-xifrats (o com a `BYTEA`
    xifrat a PostgreSQL).
  - **SMTP** per a correus transaccionals asíncrons (amb flag
    `DISABLE_MAIL=true` per a entorns locals/preproducció).
- **Autenticació**: JWT (`access_token` de **15 minuts**, incloent `sub`,
  `role`, `is_tenant_admin` i `tenant_id`) + `refresh_token` revocable
  (**7 dies**, cookie `HttpOnly`, `SameSite=Lax`, `Secure` en producció)
  amb rotació en refresc i revocació real en logout; contrasenyes amb
  `bcrypt` o `argon2`; recuperació de contrasenya sense enumeració
  d'emails (i recuperació assistida per `coach` amb
  `is_tenant_admin = true` o `coach` sobre els seus atletes); canvi
  d'email propi amb verificació per token SMTP d'un sol ús.
- **Testing obligatori (tots els mòduls)**:
  - **Backend (Go)**: tests unitaris (`service`, `handler`, `shared`) i
    d'integració (`repository`/endpoints, incloent proves d'aïllament
    cross-tenant i RBAC) obligatoris a cada mòdul, executant
    `go test -race ./...`.
  - **Frontend (React/TS)**: tests unitaris i de components/stores amb
    **Vitest** + **React Testing Library** obligatoris a cada mòdul,
    executant `pnpm test`.
- **Política de dades sensibles**: `tenants`, `users`, `athletes`,
  `billing_clients`, `invoices`, `tenant_billing_config` i
  `tenant_certificates` (nivell crític) són entitats sensibles amb
  **soft-delete per defecte**. Les factures en estat `emesa` són
  **immutables** (qualsevol correcció es fa via factura rectificativa
  `R1`) i inclouen camps reservats **Veri\*factu friendly** (hash,
  hash anterior, estat, QR, timestamp UTC i referència de resposta). Els
  certificats digitals `.p12`/`.pfx` i la seva contrasenya es xifren en
  repòs amb **AES-256-GCM** usant `CERT_ENCRYPTION_KEY` (mai al codi ni a
  la BD) i mai s'exposen per API.
- **Llibreries clau pre-aprovades**:
  - Backend (Go): `pgx/v5`, `golang-jwt/v5`, `golang.org/x/crypto`,
    `aws-sdk-go-v2` (client S3/R2), `robfig/cron/v3`, `google/uuid`,
    `software.sslmate.com/src/go-pkcs12` (validació i lectura de
    certificats `.p12`/`.pfx` amb PBES2/AES-256-CBC).
  - Frontend (TS/React): `react-i18next`, `i18next`, `openapi-typescript`,
    `leaflet` + `@types/leaflet` (mapes GPX), `react-markdown` (lliçons
    d'Acadèmia), `vitest`, `@testing-library/react`,
    `@testing-library/jest-dom`, `@testing-library/user-event`, `jsdom`.

### Fora d'abast explícit (v1)
- App mòbil nativa (`mobile/` / React Native / Expo).
- Compres, proveïdors, despeses operatives, P&L, cashflow dinàmic i
  conciliació bancària CSV.
- Cobraments parcials múltiples i comissions/liquidacions entre entrenadors.
- Enviament telemàtic en temps real a l'AEAT (Veri\*factu — Fase 2; la v1
  sí que inclou l'esquema Veri\*factu friendly i el magatzem xifrat de
  certificats digitals per tenant).
- Competicions individuals d'atleta, planificació de macrocicles, tests
  físics, Wellness (Hooper) i plans de nutrició.
- Inscripcions públiques d'externs al Club, CRM d'externs, carpooling,
  àlbum de fotos tipus Hoffman i estudis econòmics de Training Camps.
- Missatgeria/xat intern, Web Push (VAPID), tauler d'anuncis, bústia de
  feedback i catàleg/botiga de material o roba amb talles.
- Magic links de l'Acadèmia amb lead-gate i analítica segon a segon de
  reproducció de vídeo.
- Integració amb Brevo, impersonació d'usuaris i estadístiques avançades
  (MRR/churn).
