# QA — Informe Consolidat (Hercules v1 — 9 mòduls)

**Veredicte global**: **APTE** *(pendent únicament del commit inicial a `main` i bump de `VERSION` al Checkpoint 5)*
**Data**: 2026-12-23 (revalidació post-correccions)
**Àmbit**: `backend/` (Go) i `frontend/` (React/TS) — sense `mobile/` a la v1 segons `constitution.md` §8.

## Veredicte per mòdul

| Mòdul | Veredicte | Estat post-correccions |
|---|---|---|
| `tenant` | **APTE** | Fluxos i branding OK; `users(LOWER(email))` únic case-insensitive; Prettier/ESLint nets. |
| `auth` | **APTE** | Login, cookie `HttpOnly`, logout real, `must_change_password`, forgot-password i rate limiting OK. |
| `athlete` | **APTE** | CRUD, scoping coach (`403`), cross-tenant (`404`), soft-delete `confirm: true`, perfil fiscal sense `notes_entrenador` OK. |
| `availability` | **APTE** | **`TouchReminder` corregit** (`202` → `429` verificat contra PostgreSQL real); `availability_template_entries` amb `tenant_id` i índex verificat en creació+aplicació de plantilles; warning de MUI Select eliminat; `RequireTenantUser()` afegit al router. |
| `article` | **APTE** | CRUD, validacions i `CHANGELOG.md` actualitzat. |
| `billing` | **APTE** | Config, impostos, sèries, clients, factures esborrany→emesa→immutable→rectificativa `R1`, portal atleta i `CERT_ENCRYPTION_KEY` validada en producció. |
| `form` | **APTE** | Creació, públic, Open Graph `/share` anti-XSS, respostes i export CSV anti-fórmules OK. |
| `academy` | **APTE** | Categories, lliçons, vídeos externs, `http.MaxBytesReader` en pujades, catàleg i completat atleta OK. |
| `club` | **APTE** | Esdeveniments, modalitats, GPX anti-XXE, mapa Leaflet, perfil altimètric i inscripcions OK. |
| **CI & Release** | **APTE** | `gofmt`, `go vet`, `go test -race`, `go build`, `pnpm format:check`, `pnpm typecheck`, `pnpm lint` (0 errors, 0 warnings), `pnpm test` (46/46), `pnpm build` i `CHANGELOG.md` complets. |

## Entorn de proves (revalidació)
- **Base de dades local**: PostgreSQL `17-alpine` efímer (`hercules-qa-pg`, port `5439`, eliminat en acabar) — 8/8 migracions aplicades netament.
- **Backend engegat**: SÍ — `go run ./cmd/api` a `:8080` (`GET /api/health` → `200 ok`).
- **Frontend web engegat**: SÍ — `pnpm dev` a `:5173`.
- **Dades de prova**: Creades i eliminades dins el contenidor efímer `hercules-qa-pg` + `/tmp/hercules-qa-uploads`.

## Qualitat de codi i verificacions
- [OK] Backend: `gofmt -l .` net, `go vet ./...` net, `go test -race -count=1 ./...` 100% verd (incloent nous tests a `shared/middleware`), `go build` net.
- [OK] Frontend: `pnpm format:check` 0 incidències, `pnpm typecheck` 0 errors, `pnpm lint` 0 errors / 0 warnings, `pnpm test` 12/12 fitxers (46/46 tests, sense warnings MUI), `pnpm build` verd.
- [OK] Contractes i tipus: 170/170 endpoints alineats amb `contracts/*.openapi.yaml`; 0 drift a `pnpm gen:types`; 1.172/1.172 claus i18n sincronitzades a `ca`/`es`/`en`.
- [OK] CI actualitzat ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)): afegeix `golangci-lint` i comprovació de drift de `pnpm gen:types`.
- [OK] `backend/.dockerignore` exclou el binari local `api`.

## Notes pendents per al Checkpoint 5 (decisió humana)
- El repositori encara no té el primer commit a `main` ni el bump de `VERSION` (p. ex. `0.1.0` o `1.0.0`), que correspon fer en el moment del Checkpoint 5 abans de fer push/tag.
