# Spec — Mòdul `article` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-23.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§5.5), [constitution.md](../constitution.md), [specs/tenant.md](./tenant.md) i [specs/athlete.md](./athlete.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.

---

## 1. Context i objectiu

El mòdul `article` defineix el catàleg unificat d'articles, serveis i quotes de facturació de cada club (tenant). S'utilitza tant per assignar quotes recurrents als atletes (`athletes.article_quota_id`, ja preparat a la migració `000003_athletes`) com per afegir conceptes a les factures de venda del mòdul `billing`.

- **Aïllament multi-tenant**: totes les consultes i mutacions resolen `tenant_id` exclusivament des del JWT i filtren per `AND tenant_id = $tenant_id`. Accés cross-tenant per ID → **`404`**.
- **Rols (RBAC)**:
  - `coach` amb `is_tenant_admin = true`: lectura i escriptura completa dins el seu tenant.
  - `coach` estàndard (`is_tenant_admin = false`), `athlete` i `platform_admin`: sense accés (**`403`**).
- **Dependències entre mòduls**:
  - `article.Service` exposa mètodes de lectura i validació perquè `athlete.Service` validi `article_quota_id` i `billing.Service` consulti articles per a la graella mensual i factures (mai importar `article.Repository` directament des d'un altre mòdul).

---

## 2. Històries d'usuari

### US-ART-01 — Llistar, cercar i filtrar articles del catàleg
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** veure un llistat paginat dels articles i quotes del meu club amb cerca i filtres,
**per** consultar i mantenir fàcilment l'oferta de facturació.

**Criteris d'acceptació**:
- [ ] Accessible només per a `coach` amb `is_tenant_admin = true` (`403` per a `coach` estàndard, `athlete` i `platform_admin`; `401` sense sessió).
- [ ] Paginació amb `page` i `page_size` (`10` | `20` | `50`).
- [ ] Cerca per `codi` o `nom`.
- [ ] Filtres per `categoria` (`quota_recurrent` | `puntual` | `esdeveniment` | totes) i `actiu` (`true` | `false` | tots).
- [ ] Columnes: `codi`, `nom`, `categoria`, `periodicitat_mesos` (si aplica), `preu_base`, `iva_percentatge`, `preu_pvp`, `actiu` i accions ràpides (editar, desactivar/reactivar).
- [ ] Estat buit clar quan no hi ha articles o no coincideixen filtres, i estat d'error amb botó de reintentar.

### US-ART-02 — Crear i editar articles i quotes
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** crear i editar articles, serveis i quotes de facturació del club,
**per** tenir conceptes estandarditzats per assignar als atletes i afegir a les factures.

**Criteris d'acceptació**:
- [ ] Camps:
  - `codi` (opcional, *trim*, únic per tenant si s'informa → `409 ARTICLE_CODE_TAKEN`).
  - `nom` (obligatori).
  - `descripcio` (opcional).
  - `categoria` (`quota_recurrent` | `puntual` | `esdeveniment`, obligatori).
  - `periodicitat_mesos` (`1` | `3` | `6` | `12`, obligatori si `categoria = 'quota_recurrent'`; ha de ser `null` en `puntual` i `esdeveniment` → `400`).
  - `preu_base` (>= 0, arrodonit a 2 decimals).
  - `iva_percentatge` (>= 0 i <= 100, 2 decimals; seleccionable del catàleg d'impostos del tenant o valor vàlid).
  - `preu_pvp` (calculat i validat com a consistent al backend a 2 decimals: `preu_base * (1 + iva_percentatge / 100)`).
- [ ] Entrada bidireccional a la UI (`preu_base` ↔ `preu_pvp`); `preu_base` i `iva_percentatge` són la font de veritat i el backend calcula i valida `preu_pvp` a 2 decimals de forma consistent.
- [ ] Editar un article **mai** altera les factures ja emeses (aquestes conserven la còpia pròpia de cada línia).
- [ ] Validacions controlades (`400`) i feedback clar d'èxit/error.

### US-ART-03 — Desactivar / reactivar articles (soft-delete) i integració amb `athlete`
**Com a** `coach` amb `is_tenant_admin = true`,
**vull** desactivar o reactivar articles i assignar quotes actives des de la fitxa de cada atleta,
**per** retirar tarifes antigues sense perdre l'històric ni trencar referències existents.

**Criteris d'acceptació**:
- [ ] **Soft-delete obligatori**: desactivar posa `actiu = false` i requereix `confirm: true` al backend i modal de confirmació explícita a la UI; mai `DELETE` físic. Reactivació permesa (`actiu = true`).
- [ ] Si un article `quota_recurrent` està assignat a atletes actius (`athletes.article_quota_id`), la UI mostra quants atletes el tenen assignat abans de confirmar la desactivació. Les referències històriques es conserven.
- [ ] **Integració amb `athlete` (`US-ATH-06`)**:
  - `athlete.Service` valida `article_quota_id` via `article.Service` comprovant que pertany al mateix `tenant_id`, té `actiu = true` i `categoria = 'quota_recurrent'` (error `400`/`404` en cas contrari).
  - A la pestanya econòmica de la fitxa d'atleta (`AthleteDetailView`), el camp de quota substitueix l'entrada lliure per un selector d'articles `quota_recurrent` actius del tenant (mostrant també l'actual en lectura si s'ha desactivat).

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el **Checkpoint 1**, a `mockups/article/`:

1. `articles-list-web.html` — Catàleg paginat d'articles amb cerca, filtres de categoria/estat, modal crear/editar (amb càlcul base/IVA/PVP i selector condicional de `periodicitat_mesos`), modal de confirmació de desactivació amb avís d'atletes vinculats, i estats buit/error.

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-23)

1. **Q1** (*Entrada de preus*): entrada bidireccional `preu_base` ↔ `preu_pvp` a la UI, guardant `preu_base` i `iva_percentatge` com a font de veritat i calculant/validant `preu_pvp` al backend (2 decimals).

La taula unificada de decisions tancades de l'Èpica 4 (`Q1`–`Q9`) es recull a [specs/billing.md](./billing.md#4-decisions-tancades-checkpoint-1--2026-12-23).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - CRUD complet d'articles (`service`, `handler`, `repository`).
  - Unicitat de `codi` per tenant (`409 ARTICLE_CODE_TAKEN`, permetent `NULL`/buit duplicat i mateix `codi` en tenants diferents).
  - Regla de `periodicitat_mesos` segons `categoria` (`quota_recurrent` obligatori; `puntual`/`esdeveniment` ha de ser `null`).
  - Consistència i arrodoniment a 2 decimals de `preu_base`, `iva_percentatge` i `preu_pvp`.
  - Soft-delete amb `confirm: true` (i rebuig sense confirmació) + reactivació.
  - RBAC (`403` per a `coach` estàndard, `athlete` i `platform_admin`) i aïllament cross-tenant (`404`).
  - Tests d'integració a `athlete.Service` validant `article_quota_id` via `article.Service` (acceptant quota activa del tenant; rebutjant inactiva, no recurrent o d'un altre tenant).
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests del store Zustand i `api.ts`.
  - Tests de la vista d'articles (cerca, filtres, estat buit/error, modal crear/editar amb selector condicional de periodicitat i càlcul base/IVA/PVP, confirmació de desactivació amb avís d'atletes vinculats).
  - Tests de la pestanya econòmica d'`AthleteDetailView` amb el selector de quota.
