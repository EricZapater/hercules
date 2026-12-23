# Spec — Mòdul `club` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-23.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§5.9, §6.2, §7), [constitution.md](../constitution.md) (§8), [specs/tenant.md](./tenant.md), [specs/auth.md](./auth.md) i [specs/athlete.md](./athlete.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI + Leaflet). Sense app mòbil nativa en v1.

---

## 1. Context i objectiu

El mòdul `club` (nom invariant tant al backend `backend/internal/club/` com al frontend `frontend/src/modules/club/`) unifica en un sol domini net les **sortides, curses i esdeveniments interns del club** amb una o més modalitats/distàncies, visualització interactiva de tracks **GPX** (mapa Leaflet i perfil altimètric), descàrrega del fitxer `.gpx` i inscripcions internes dels membres del tenant.

- **Aïllament multi-tenant**:
  - En totes les rutes autenticades, el `tenant_id` es resol sempre des del JWT i totes les consultes filtren explícitament per `AND tenant_id = $tenant_id` (accés cross-tenant per ID → **`404`**).
- **Rols (RBAC)**:
  - `coach` (amb o sense `is_tenant_admin = true`): lectura i escriptura completa d'esdeveniments, modalitats, portada i tracks GPX del seu tenant, consulta de participants, inscripció pròpia i retirada o canvi de modalitat de qualsevol participant (**Q1-A**).
  - `athlete`: lectura d'esdeveniments no esborrany (`oberta`, `tancada`, `realitzada`; accés per ID a `esborrany` → **`404`**), visualització del mapa GPX i perfil altimètric, descàrrega de `.gpx`, consulta de la llista de participants i autoinscripció/cancel·lació mentre `estat = oberta`. Sense accés a endpoints de gestió (**`403`**).
  - `platform_admin`: sense accés (**`403`**).
- **Dependències entre mòduls**:
  - `storage.Service`: pujada de portada (`JPEG`/`PNG`/`WebP`, màx. `5 MB`) i fitxers `.gpx` (màx. `10 MB`) a Cloudflare R2 sota `tenants/<tenant_id>/club/...` (amb fallback a disc local en desenvolupament).
  - Resolució de dades d'usuari per a inscripcions/participants respectant la regla de no importar el `repository` d'altres mòduls (via el servei del domini corresponent o consulta pròpia sobre dades del tenant segons el disseny del contracte OpenAPI).
- **Fora d'abast explícit (v1)**:
  - Inscripció pública d'externs als esdeveniments del Club i CRM d'externs.
  - Carpooling (compartir cotxe).
  - Àlbum de fotos tipus Hoffman.
  - Estudis econòmics de Training Camps.
  - Correus SMTP associats a esdeveniments del Club.

---

## 2. Històries d'usuari

### US-CLB-01 — Llistar, cercar i filtrar esdeveniments del Club
**Com a** `coach` o `athlete` del club,
**vull** consultar el llistat paginat d'esdeveniments del meu club amb cerca i filtres,
**per** descobrir les properes sortides, curses i esdeveniments o revisar els passats.

**Criteris d'acceptació**:
- [ ] `coach` (amb o sense `is_tenant_admin = true`) veu tots els estats (`esborrany`, `oberta`, `tancada`, `realitzada`).
- [ ] `athlete` veu únicament esdeveniments en estat `oberta`, `tancada` i `realitzada` (mai `esborrany`).
- [ ] `platform_admin` → **`403`**; sense sessió → **`401`**.
- [ ] Paginació amb `page` i `page_size` (`10` | `20` | `50`).
- [ ] Filtres per `tipus` (`sortida` | `cursa` | `esdeveniment`), `estat`, `esport`, àmbit temporal (`propers` | `passats` | `tots`) i cerca de text (`titol` / `punt_trobada`).
- [ ] Cada targeta/fila mostra: portada (si en té), `tipus`, `estat`, `titol`, `esport`, `data_hora`, `punt_trobada`, resum de modalitats, comptador d'inscrits respecte a `limit_places` (si està definit) i indicador de si l'usuari actual hi està inscrit.
- [ ] Estats buit i error clars amb opció de reintentar.

### US-CLB-02 — Crear, editar, canviar estat i esborrar esdeveniments del Club
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** crear, editar, publicar/tancar i esborrar esdeveniments del meu club,
**per** organitzar l'agenda interna de sortides, curses i activitats.

**Criteris d'acceptació**:
- [ ] Accessible només per a `coach` (amb o sense `is_tenant_admin`); `athlete` i `platform_admin` → **`403`**; cross-tenant → **`404`**.
- [ ] Camps de l'esdeveniment:
  - `tipus` (obligatori): `sortida` | `cursa` | `esdeveniment`.
  - `titol` (obligatori, 2–200 caràcters).
  - `descripcio` (opcional).
  - `esport` (obligatori, enum tancat — **Q3-A**): `running` | `trail` | `ciclisme` | `btt` | `gravel` | `natacio` | `triatlo` | `senderisme` | `altres`.
  - `data_hora` (obligatori, timestamp ISO 8601).
  - `punt_trobada` (opcional).
  - `google_maps_url` (opcional, validat com a URL segura `http`/`https`).
  - `limit_places` (opcional, enter `>= 1` si s'informa; **global a l'esdeveniment — Q1-A**).
  - `portada_url` (imatge a Cloudflare R2, `JPEG`/`PNG`/`WebP`, màx. `5 MB`, substituïble i eliminable).
  - `estat`: `esborrany` | `oberta` | `tancada` | `realitzada` (per defecte `esborrany` en crear).
- [ ] Un esdeveniment requereix **mínim 1 modalitat** per poder passar a estat `oberta`.
- [ ] **Transicions d'estat i esborrat físic (Q2-A)**: `coach` pot aplicar transicions lliures d'estat (exigint mínim 1 modalitat per a `oberta`). L'esborrat físic (`confirm: true`) només està permès si l'esdeveniment té `0` inscripcions; si en té → **`409 EVENT_HAS_REGISTRATIONS`** (la UI recomana passar-lo a `tancada`).
- [ ] Validacions controlades (**`400`**) i aïllament cross-tenant (**`404`**).

### US-CLB-03 — Gestionar modalitats/distàncies i pujar tracks GPX
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** afegir, editar, reordenar i esborrar modalitats/distàncies dins un esdeveniment i pujar el fitxer `.gpx` de cada una,
**per** oferir diferents opcions de recorregut als membres del club.

**Criteris d'acceptació**:
- [ ] Cada esdeveniment admet 1 o més modalitats ordenables (`ordre >= 0`):
  - `nom` (obligatori, 2–120 caràcters).
  - `color_hex` (color hexadecimal `#RRGGBB` per identificar la traça al mapa i als badges).
  - `distancia_km` (decimal `>= 0`).
  - `desnivell_positiu` (enter `>= 0`).
  - `nivell` (enum — **Q3-A**): `iniciacio` | `intermedi` | `avancat` | `obert`.
  - `enllac_extern` (opcional, validat `http`/`https`).
  - `gpx_url` / `gpx_r2_key` (fitxer `.gpx` opcional pujat a R2).
- [ ] Pujada de fitxer `.gpx` (màx. `10 MB`) a Cloudflare R2 (`tenants/<tenant_id>/club/...`, fallback local en desenvolupament) amb validació real XML/GPX i protecció anti-XXE, substitució i eliminació.
- [ ] **Extracció i càlcul automàtic GPX (Q3-A)**: en pujar un `.gpx`, el backend n'extreu la geometria i el perfil altimètric i preomple automàticament `distancia_km` i `desnivell_positiu` si venen buits (mantenint-los sempre editables).
- [ ] Bloqueig d'esborrat d'una modalitat si té inscripcions actives (**`409 MODALITY_HAS_REGISTRATIONS`**) o si és l'última modalitat d'un esdeveniment en estat `oberta` (**`409 EVENT_REQUIRES_MODALITY`**).
- [ ] `403` per a `athlete` i `platform_admin`; `404` cross-tenant.

### US-CLB-04 — Consultar detall d'esdeveniment, visualitzar track GPX i descarregar `.gpx`
**Com a** `coach` o `athlete` del club,
**vull** obrir el detall d'un esdeveniment, explorar el track GPX al mapa i al perfil altimètric i descarregar el fitxer `.gpx`,
**per** conèixer el recorregut i preparar-me per a la sortida o cursa.

**Criteris d'acceptació**:
- [ ] Accessible per a `coach` (qualsevol estat) i `athlete` (estats `oberta`, `tancada`, `realitzada`; `esborrany` → **`404`**). Cross-tenant → **`404`**; `platform_admin` → **`403`**.
- [ ] Visualització de totes les metadades de l'esdeveniment (portada, tipus, estat, data/hora, punt de trobada, enllaç extern segur `google_maps_url`, descripció i limitació de places).
- [ ] Mapa interactiu amb **Leaflet** mostrant el track GPX de la modalitat seleccionada amb el seu `color_hex`, marcadors d'inici i final, ajust automàtic de zoom (`fitBounds`) i selector per canviar o comparar modalitats.
- [ ] Perfil altimètric (distància vs elevació) sincronitzat amb la modalitat seleccionada (estat clar si el track no conté dades d'elevació o la modalitat no té GPX).
- [ ] Descàrrega directa del fitxer `.gpx` acotada al tenant i a la visibilitat de l'estat de l'esdeveniment.
- [ ] Tots els enllaços externs (`google_maps_url`, `enllac_extern`) validats i renderitzats de manera segura (`http`/`https`, `rel="noopener noreferrer"`).

### US-CLB-05 — Inscripció interna i cancel·lació
**Com a** `athlete` o `coach` del club,
**vull** inscriure'm a una modalitat d'un esdeveniment obert i poder cancel·lar la meva inscripció,
**per** confirmar la meva assistència a l'activitat del club.

**Criteris d'acceptació**:
- [ ] Només es permet inscriure's (o cancel·lar) mentre l'esdeveniment estigui en estat `oberta`; en qualsevol altre estat → **`409 EVENT_NOT_OPEN`**.
- [ ] Control atòmic de capacitat a base de dades quan hi ha `limit_places` definit → **`409 EVENT_FULL`** (sense sobreinscripcions en peticions concurrents).
- [ ] Màxim **1 inscripció activa per usuari i esdeveniment**.
- [ ] La modalitat seleccionada ha de pertànyer al mateix esdeveniment i tenant (sinó **`404`** / **`400`**).
- [ ] **Canvi de modalitat i gestió per `coach` (Q1-A)**: un inscrit pot canviar directament de modalitat o cancel·lar la seva inscripció mentre `estat = oberta` (sense alliberar plaça en canviar de modalitat). Els `coach` poden inscriure's ells mateixos i retirar o canviar la modalitat de qualsevol participant.
- [ ] **Inscripció neta (Q4-A)**: només s'informa `modality_id` (sense camp de comentari lliure, coherent amb carpooling i xat fora d'abast).
- [ ] Cross-tenant → **`404`**; `platform_admin` → **`403`**.

### US-CLB-06 — Llista de participants dins del detall de l'esdeveniment
**Com a** `coach` o `athlete` del club,
**vull** veure la llista de participants inscrits a l'esdeveniment i el recompte per modalitat,
**per** saber qui hi assistirà.

**Criteris d'acceptació**:
- [ ] Mostra el total d'inscrits (i places disponibles si `limit_places` està informat) més el desglossament per modalitat.
- [ ] Filtre de la llista de participants per modalitat (`totes` o una modalitat concreta).
- [ ] Accessible dins el detall de l'esdeveniment per a `coach` (tots els estats) i `athlete` (estats `oberta`, `tancada`, `realitzada`; `esborrany` → **`404`**).
- [ ] **Privacitat i dades visibles (Q4-A)**: la llista de participants mostra únicament `nom`, `cognoms`, rol (`coach`/`athlete`) i modalitat triada (mai email ni altres dades personals sensibles a altres atletes).
- [ ] **Accions de `coach` (Q1-A)**: dins la llista de participants, un `coach` disposa d'accions per canviar la modalitat o retirar la inscripció d'un participant.

---

## 3. Pantalles candidates per a Mockup (Web)

A `mockups/club/`:

1. `club-events-list-web.html` — Llistat d'esdeveniments del Club (adaptat per rol `coach`/`athlete`: botó de creació i accés a esborranys per a `coach`, filtres per tipus/estat/esport/àmbit temporal/cerca, paginació, targetes amb portada, modalitats, ocupació, badge d'inscrit, estats buit i error).
2. `club-event-editor-web.html` — Creació i edició d'esdeveniment i modalitats (`coach`: metadades, pujada/substitució de portada R2, selector d'estat, llista reordenable de modalitats amb color/distància/desnivell/nivell/enllaç extern, pujada/substitució/eliminació de `.gpx`, errors de validació i bloqueig d'esborrat).
3. `club-event-detail-web.html` — Detall d'esdeveniment (`athlete` i `coach`: portada i metadades, mapa Leaflet interactiu + perfil altimètric + descàrrega `.gpx`, caixa d'inscripció/cancel·lació en estats `oberta`/`ple`/`tancada`/`realitzada`/`esborrany` i llista de participants filtrable per modalitat).

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-23)

1. **Q1 (`1-A`) — Límit de places, canvi de modalitat i gestió d'inscripcions per `coach`**: `limit_places` global a l'esdeveniment; un inscrit pot canviar de modalitat o cancel·lar mentre `estat = oberta`; els `coach` poden inscriure's ells mateixos i retirar/canviar la modalitat d'un participant.
2. **Q2 (`2-A`) — Transicions d'estat i esborrat d'esdeveniments amb inscripcions**: `athlete` veu `oberta`, `tancada` i `realitzada` (`esborrany` → `404`); transicions lliures per `coach` (exigint mínim 1 modalitat per passar a `oberta`); esborrat físic (`confirm: true`) només permès amb `0` inscripcions (`409 EVENT_HAS_REGISTRATIONS` si en té, recomanant passar-lo a `tancada`).
3. **Q3 (`3-A`) — Catàleg d'`esport` / `nivell` i processament de fitxers GPX**: `esport` enum tancat (`running` | `trail` | `ciclisme` | `btt` | `gravel` | `natacio` | `triatlo` | `senderisme` | `altres`) i `nivell` enum (`iniciacio` | `intermedi` | `avancat` | `obert`); en pujar un `.gpx` (màx. `10 MB`, validat com a XML GPX real sense XXE), el backend extreu la geometria/perfil i preomple automàticament `distancia_km` i `desnivell_positiu` si venen buits (mantenint-los editables).
4. **Q4 (`4-A`) — Llista de participants, privacitat i comentari d'inscripció**: la llista de participants mostra únicament `nom`, `cognoms`, rol (`coach`/`athlete`) i modalitat triada (mai email ni dades personals sensibles a altres atletes), filtrable per modalitat; inscripció neta només amb `modality_id` (sense comentari lliure, coherent amb carpooling/xat fora d'abast).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - CRUD, filtratge, paginació i gestió d'estats d'esdeveniments (`service`, `handler`, `repository`), incloent visibilitat d'`athlete` (`esborrany` → `404`), exigència de mínim 1 modalitat per a `oberta` i regles d'esborrat (`confirm: true` i decisió **Q2**).
  - CRUD, reordenació i bloqueig d'esborrat de modalitats (`409 MODALITY_HAS_REGISTRATIONS`, `409 EVENT_REQUIRES_MODALITY`).
  - Pujada i validació R2 (`tenants/<tenant_id>/club/...`) de portada (`JPEG`/`PNG`/`WebP`, màx. `5 MB`) i `.gpx` (màx. `10 MB`, validació XML GPX real amb protecció anti-XXE i càlcul segons **Q3**).
  - Descàrrega `.gpx` acotada al tenant i a la visibilitat de l'estat de l'esdeveniment.
  - Inscripció i cancel·lació: bloqueig fora d'`oberta` (`409 EVENT_NOT_OPEN`), control atòmic i proves de concurrència de `limit_places` (`409 EVENT_FULL`), màxim 1 inscripció activa per usuari i esdeveniment, i regles de **Q1**/**Q4**.
  - RBAC (`403` per a `athlete` en gestió i `403` per a `platform_admin`) i aïllament cross-tenant (`404`).
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i crides `api.ts`.
  - Llistat d'esdeveniments: diferències per rol (`coach`/`athlete`), filtres (`tipus`, `estat`, `esport`, temporal, cerca), paginació i estats buit/error.
  - Editor d'esdeveniment: metadades, portada, modalitats ordenables, càrrega/substitució de `.gpx`, validacions i bloqueigs d'esborrat.
  - Detall d'esdeveniment: mapa Leaflet (mockejat en `jsdom`), perfil altimètric, descàrrega `.gpx`, flux d'inscripció/cancel·lació (incloent estats `ple`/`tancada`) i llista de participants filtrable per modalitat.
