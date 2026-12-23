# Spec — Mòdul `academy` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-23.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§5.8, §6.2, §7), [constitution.md](../constitution.md) (§8), [specs/tenant.md](./tenant.md), [specs/auth.md](./auth.md) i [specs/athlete.md](./athlete.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.

---

## 1. Context i objectiu

El mòdul `academy` (nom invariant tant al backend `backend/internal/academy/` com al frontend `frontend/src/modules/academy/`) permet als entrenadors crear, organitzar i publicar continguts formatius en **Markdown** amb suport multimèdia (portada, galeria d'imatges, documents adjunts i vídeos YouTube/Vimeo o pujats a Cloudflare R2) i checklists accionables, i als atletes consultar-los i registrar-ne el seu progrés bàsic (`vista`, `completada` i ítems del checklist).

- **Aïllament multi-tenant**:
  - En totes les rutes autenticades, el `tenant_id` es resol sempre des del JWT i totes les consultes filtren explícitament per `AND tenant_id = $tenant_id` (accés cross-tenant per ID → **`404`**).
- **Rols (RBAC)**:
  - `coach` (amb o sense `is_tenant_admin = true`): lectura i escriptura completa de categories i lliçons del tenant, més vista de resum de seguiment d'atletes (**Q1-A**: el `coach` estàndard només veu els seus atletes actius assignats; `is_tenant_admin = true` veu tots els atletes actius del tenant amb filtre opcional per entrenador).
  - `athlete`: lectura de categories i lliçons publicades (`publicada = true`), i gestió del seu propi progrés (`vista`, `completada`, estat dels ítems del checklist). Sense accés a lliçons en esborrany (**`404`**) ni a gestió o progrés d'altres atletes (**`403`**).
  - `platform_admin`: sense accés (**`403`**).
- **Dependències entre mòduls**:
  - `athlete.Service`: resolució d'`athlete_id` per `user_id` i llistat d'atletes actius del tenant / assignats al coach per al resum de seguiment (mai importar `athlete.Repository`).
  - `storage.Service`: pujada d'imatges (portada i galeria), documents adjunts i vídeos (URL pre-signada R2 amb fallback local en desenvolupament) sota `tenants/<tenant_id>/academy/...`.
- **Fora d'abast explícit (v1)**:
  - Magic links de l'Acadèmia amb lead-gate.
  - Analítica segon a segon de reproducció de vídeo.

---

## 2. Històries d'usuari

### US-ACA-01 — Gestionar categories de l'Acadèmia
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** crear, editar, reordenar i esborrar categories de l'Acadèmia del meu club,
**per** organitzar les lliçons de manera clara per als atletes.

**Criteris d'acceptació**:
- [ ] CRUD de categories del tenant: `nom` (obligatori, 2–100 caràcters, únic per tenant normalitzat → **`409 CATEGORY_NAME_TAKEN`**) i `ordre` (enter >= 0).
- [ ] Reordenació persistent de categories (`ordre`).
- [ ] `categoria_id` és **obligatori** (`NOT NULL`) a totes les lliçons, i esborrar una categoria amb lliçons associades queda bloquejat amb **`409 CATEGORY_HAS_LESSONS`** (**Q2-C**).
- [ ] `athlete`: només lectura de categories (per filtrar el catàleg); qualsevol operació d'escriptura → **`403`**.
- [ ] `platform_admin` → **`403`**; cross-tenant → **`404`**.

### US-ACA-02 — Llistar, filtrar, reordenar i publicar/despublicar lliçons (gestió)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** veure el llistat paginat de lliçons del club amb cerca, filtres i accions ràpides,
**per** gestionar-ne l'estat de publicació, l'ordre i fer-ne el seguiment bàsic.

**Criteris d'acceptació**:
- [ ] Accessible per a `coach` (amb o sense `is_tenant_admin`); `athlete` i `platform_admin` → **`403`**; sense sessió → **`401`**.
- [ ] Llistat paginat (`page`, `page_size`: `10` | `20` | `50`), ordenable per `ordre` o `updated_at`.
- [ ] Cerca per text (`titol`/`descripcio`), filtre per `categoria_id`, filtre per `tag` i filtre per estat (`publicada` | `esborrany` | `totes`).
- [ ] Cada fila/targeta mostra: portada (si en té), `titol`, categoria, tags, estat (`publicada`/`esborrany`), recompte ràpid de recursos (vídeos, documents, checklist) i resum de seguiment (quants atletes actius l'han `vista`/`completada`).
- [ ] Accions ràpides: publicar/despublicar (`publicada`), reordenar (`ordre`), editar, veure resum d'atletes i esborrar físicament amb `confirm: true` (**Q4-A**: cascada sobre el progrés i neteja best-effort dels fitxers R2; la UI recomana despublicar si es vol conservar l'historial).
- [ ] Si una lliçó publicada es passa a `publicada = false`, deixa de ser visible per als atletes (**`404`** per ID), conservant el progrés històric per si es torna a publicar.
- [ ] Estats buit i error clars amb opció de reintentar.

### US-ACA-03 — Crear i editar una lliçó (Markdown, tags i checklist)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** crear i editar lliçons amb contingut Markdown, categoria, tags i checklist opcional,
**per** preparar formacions estructurades i accionables per als atletes.

**Criteris d'acceptació**:
- [ ] Camps:
  - `titol` (obligatori, 2–200 caràcters).
  - `descripcio` (contingut en **Markdown**, opcional o amb longitud mínima validada si escau).
  - `categoria_id` (**obligatori**, `NOT NULL`, categoria del mateix tenant — **Q2-C**).
  - `tags` (llista d'etiquetes normalitzades, sense duplicats).
  - `ordre` (enter >= 0).
  - `publicada` (booleà, per defecte `false` com a esborrany en crear).
- [ ] Previsualització segura del Markdown a l'editor (sense HTML cru / XSS).
- [ ] Checklist opcional d'ítems accionables (`text` obligatori, `ordre`): afegibles, editables, reordenables i eliminables dins la lliçó.
- [ ] Validacions controlades (**`400`**), aïllament cross-tenant (**`404`**) i RBAC (**`403`** per a `athlete` i `platform_admin`).

### US-ACA-04 — Gestionar multimèdia i adjunts d'una lliçó (R2 + YouTube/Vimeo)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** afegir portada, galeria d'imatges, documents adjunts i vídeos (YouTube/Vimeo o fitxers propis) a una lliçó,
**per** enriquir el contingut formatiu sense sortir de la plataforma.

**Criteris d'acceptació**:
- [ ] **Portada**: pujada a Cloudflare R2 (`tenants/<tenant_id>/academy/<uuid>.<ext>`, amb fallback local en desenvolupament), validació real de MIME (`JPEG`/`PNG`/`WebP`) i mida màxima, substitució i eliminació.
- [ ] **Galeria d'imatges**: pujada de múltiples imatges a R2 amb peu/títol opcional i `ordre`, reordenables i eliminables.
- [ ] **Documents adjunts**: pujada de PDF i altres documents a R2 (`nom_fitxer`, `mime_type`, `mida_bytes`, `ordre`), descarregables i eliminables.
- [ ] **Vídeos**: suport tant per **URL externa incrustada (YouTube / Vimeo)** (validant domini/URL segura i extraient embed segur) com per **pujada de fitxer a Cloudflare R2 mitjançant URL pre-signada** (flux: sol·licitar URL pre-signada validant MIME/mida → `PUT` directe del navegador a R2 o endpoint local autenticat en dev → confirmar registre del vídeo a la lliçó).
- [ ] Múltiples vídeos ordenables per lliçó (**Q3-A**): URL externa YouTube/Vimeo o fitxer R2 mitjançant URL pre-signada de `15 min` (amb endpoint local autenticat en desenvolupament). Límits de pujada: imatges (`JPEG`/`PNG`/`WebP`, màx. `5 MB`), documents (`PDF`/`DOCX`/`XLSX`/`PPTX`/`TXT`/`CSV`, màx. `20 MB`), vídeos R2 (`MP4`/`WebM`/`MOV`, màx. `500 MB`).
- [ ] `403` per a `athlete` i `platform_admin`; `404` cross-tenant.

### US-ACA-05 — Catàleg de l'Acadèmia per a l'atleta
**Com a** `athlete`,
**vull** navegar pel catàleg de lliçons publicades filtrant per categoria, tag, text o el meu estat,
**per** trobar fàcilment els continguts formatius disponibles i veure el meu progrés.

**Criteris d'acceptació**:
- [ ] Mostra únicament lliçons del seu tenant amb `publicada = true`, paginades i ordenades per `ordre`.
- [ ] Filtres per `categoria_id`, `tag` i cerca de text (`titol`/`descripcio`), més filtre opcional pel propi estat (`totes` | `pendents` | `vistes` | `completades`).
- [ ] Cada targeta mostra portada, `titol`, categoria, tags, indicadors de recursos (vídeo/documents/checklist) i l'estat propi de l'atleta (`pendent` / `vista` / `completada` + progrés del checklist si en té).
- [ ] Estats buit i error clars amb opció de reintentar.

### US-ACA-06 — Detall de lliçó i seguiment de progrés per a l'atleta
**Com a** `athlete`,
**vull** obrir una lliçó publicada, consultar-ne el contingut, marcar els ítems del checklist i marcar-la com a completada,
**per** completar la meva formació i portar el seguiment del que ja he treballat.

**Criteris d'acceptació**:
- [ ] Accés només a lliçons del seu tenant amb `publicada = true` (esborrany o cross-tenant → **`404`**).
- [ ] Renderitzat segur del contingut Markdown (`react-markdown` sense HTML cru, enllaços restringits a `http`/`https`).
- [ ] Visualització de vídeos (iframe segur YouTube/Vimeo i reproductor HTML5 per a vídeos R2), galeria d'imatges (amb vista ampliada/lightbox), descàrrega de documents adjunts i checklist interactiu.
- [ ] **Marcatge automàtic de `vista`**: en obrir el detall de la lliçó, el sistema registra/marca la lliçó com a `vista` (idempotent, desant `first_viewed_at` i `last_viewed_at`).
- [ ] **Checklist interactiu**: marcar/desmarcar cada ítem de forma persistent per a l'atleta.
- [ ] **Marcatge de `completada`**: acció sempre **manual i reversible** per marcar/desmarcar la lliçó com a `completada`, independent del checklist (**Q4-A**).
- [ ] Un atleta mai veu ni modifica el progrés d'altres atletes (**`403`**/**`404`**).

### US-ACA-07 — Resum de seguiment d'atletes per a entrenadors
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** consultar quins atletes actius han vist i completat cada lliçó,
**per** fer seguiment de la participació i detectar qui té continguts pendents.

**Criteris d'acceptació**:
- [ ] Per a cada lliçó, mostra comptadors d'atletes actius que l'han `vista` i `completada` respecte al total d'atletes actius a l'abast del coach (**Q1-A**: propis assignats per a `coach` estàndard; tots els del tenant per a `is_tenant_admin = true`).
- [ ] Vista de detall del seguiment d'una lliçó: llistat paginat d'atletes actius (obtinguts via `athlete.Service`) amb filtre per estat (`tots` | `no_vista` | `vista` | `completada`), cerca per nom/email (i filtre per entrenador per a `is_tenant_admin = true` — **Q1-A**), mostrant estat, dates (`viewed_at`, `completed_at`) i recompte d'ítems del checklist completats.
- [ ] `athlete` i `platform_admin` → **`403`**; cross-tenant → **`404`**.

---

## 3. Pantalles candidates per a Mockup (Web)

A `mockups/academy/`:

1. `academy-manage-list-web.html` — Gestió de l'Acadèmia (`coach`): llistat paginat de lliçons (cerca, filtres per categoria/tag/estat, reordenació, publicar/despublicar, resum ràpid vista/completada, esborrat) + panell/pestanya de CRUD i reordenació de categories.
2. `academy-lesson-editor-web.html` — Creació i edició de lliçó (`coach`): metadades, editor Markdown amb previsualització, portada i galeria R2, documents adjunts R2, vídeos (YouTube/Vimeo + pujada R2 amb barra de progrés), constructor de checklist ordenable i estats d'error/validació.
3. `academy-lesson-progress-web.html` — Resum de seguiment d'una lliçó (`coach`): KPIs (`vistes`, `completades`, `pendents`), taula paginada d'atletes actius amb filtres i detall de dates/checklist.
4. `academy-catalog-web.html` — Catàleg de l'Acadèmia (`athlete`): graella de lliçons publicades, filtres (categoria, tag, cerca, estat propi), targetes amb estat `pendent`/`vista`/`completada` i progrés del checklist, estats buit i error.
5. `academy-lesson-detail-web.html` — Detall de lliçó (`athlete`): portada, renderitzat Markdown, vídeos (embed YouTube/Vimeo i reproductor R2), galeria d'imatges, descàrrega de documents, checklist interactiu, indicador automàtic `vista` i botó manual `Marcar com a completada`.

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-23)

1. **Q1 (`1-A`) — Abast d'atletes al resum de seguiment**: tots els `coach` gestionen totes les categories i lliçons del club, però al resum de progrés cada `coach` estàndard només veu els **seus atletes actius assignats** (`is_tenant_admin = true` veu tots els atletes actius del tenant amb filtre opcional per entrenador).
2. **Q2 (`2-C`) — `categoria_id` i esborrat d'una categoria amb lliçons**: `categoria_id` és **obligatori** (`NOT NULL`) a totes les lliçons, i l'esborrat d'una categoria amb lliçons associades queda bloquejat amb **`409 CATEGORY_HAS_LESSONS`**.
3. **Q3 (`3-A`) — Vídeos per lliçó i límits de pujada R2**: múltiples vídeos ordenables per lliçó (URL externa YouTube/Vimeo o fitxer R2 via URL pre-signada de `15 min` + endpoint local autenticat en dev). Límits: imatges (`JPEG`/`PNG`/`WebP`, màx. `5 MB`), documents (`PDF`/`DOCX`/`XLSX`/`PPTX`/`TXT`/`CSV`, màx. `20 MB`), vídeos R2 (`MP4`/`WebM`/`MOV`, màx. `500 MB`).
4. **Q4 (`4-A`) — Relació checklist ↔ `completada` i esborrat de lliçons amb progrés**: `completada` sempre **manual i reversible** (independent del checklist), i les lliçons es poden esborrar físicament amb `confirm: true` (cascada sobre el progrés i neteja best-effort dels fitxers R2; recomanant despublicar si es vol conservar l'historial).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - CRUD i reordenació de categories (`service`, `handler`, `repository`), unicitat de `nom` per tenant (`409 CATEGORY_NAME_TAKEN`) i bloqueig d'esborrat amb lliçons (`409 CATEGORY_HAS_LESSONS`, **Q2-C**).
  - CRUD, filtratge, paginació, reordenació i publicació/despublicació de lliçons; validació de `categoria_id` obligatori, Markdown/tags/checklist i esborrat físic amb `confirm: true` en cascada (**Q4-A**).
  - Pujada a R2 (`tenants/<tenant_id>/academy/...`) i URLs pre-signades de vídeo (`15 min`, validació MIME/mida + fallback local en dev) + validació d'URLs segures YouTube/Vimeo (**Q3-A**).
  - Catàleg i detall d'atleta (només `publicada = true`, esborrany → `404`, `vista` automàtica idempotent, `completada` manual i reversible independent del checklist, checklist per atleta i aïllament entre atletes).
  - Resum de seguiment via `athlete.Service` (**Q1-A**: scoping per entrenador per a `coach` estàndard; tots + filtre per entrenador per a `is_tenant_admin = true`), filtres i paginació.
  - RBAC (`403` `athlete` en gestió, `403` `platform_admin`) i aïllament cross-tenant (`404`).
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i crides `api.ts`.
  - Vistes de gestió: llistat de lliçons, filtres, reordenació, publicar/despublicar, gestió de categories, editor Markdown amb previsualització + multimèdia + checklist i resum de seguiment d'atletes.
  - Vistes d'atleta: catàleg amb filtres (categoria, tag, cerca, estat propi), detall amb renderitzat Markdown segur (sense HTML cru), vídeos/galeria/documents, checklist interactiu i marcatge `completada`.
