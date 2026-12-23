# Security — Informe Consolidat (Hercules v1 — 9 mòduls + Infra)

**Veredicte global**: **SEGUR**
**Data**: 2026-12-23 (revalidació post-correccions)
**Àmbit**: `backend/`, `frontend/`, `frontend/nginx.conf`, `Dockerfiles`, `docker-compose*.yml`, `.github/workflows/`.

## Veredicte per àmbit

| Àmbit | Veredicte | Estat post-correccions |
|---|---|---|
| Autenticació i sessió (`auth`) | **SEGUR** | bcrypt, JWT 15m, cookie `HttpOnly`/`SameSite=Lax`/`Secure` en prod, revocació real en logout, `must_change_password`, sense enumeració, **rate limiting actiu** a `/auth/login` i `/auth/forgot-password`. |
| Aïllament Multi-tenant i RBAC (9 mòduls) | **SEGUR** | 100% proves cross-tenant → `404`; RBAC/IDOR → `403`; `RequireTenantUser()` afegit a `/availability`; `availability_template_entries` amb `tenant_id`. |
| Validació d'entrada i injecció | **SEGUR** | SQL parametritzat, OG `/share` anti-XSS, CSV anti-fórmules (`'`), GPX anti-XXE (`400`), whitelist vídeos externs, **`http.MaxBytesReader` afegit a `academy/handler.go`**, rate limiting a enviament de formularis públics. |
| Dades sensibles i crypto (`billing`, `athlete`) | **SEGUR** | AES-256-GCM verificat, immutabilitat de factures emeses verificada, **`CERT_ENCRYPTION_KEY` validada fail-fast a l'arrencada en producció**. |
| Dependències (`pnpm audit --prod`) | **SEGUR** | **`0` vulnerabilitats** (`i18next` actualitzat a `>=26.3.4`). |
| Infraestructura, Nginx i CD (`infra`) | **SEGUR** | R2 obligatori en prod i `/api/uploads` deshabilitat en prod; capçaleres de seguretat HTTP al backend i `nginx.conf`; `X-Forwarded-Proto` preservat; `frontend/Dockerfile` no-root (`nginx-unprivileged`) amb `HEALTHCHECK`; `deploy.yml` amb gate de tests, tag exacte de release (`HERCULES_IMAGE_TAG`) i secrets passats via `envs:`; `SetTrustedProxies` i timeouts d'`http.Server` configurats. |

## Proves d'atac revalidades en local
- Capçaleres de seguretat a `GET /api/health`: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy` presents (**PASS**).
- CORS bloqueja orígens no autoritzats (**PASS**).
- Revocació de sessió post-logout (`204` → `401`) (**PASS**).
- Bloqueig `must_change_password` (`403`) (**PASS**).
- Escalada RBAC (`coach` ras → `403`, `platform_admin` a `/availability/activities` → `403`, `athlete` a `/athletes` → `403`) (**PASS**).
- IDOR mateix tenant (`403`) i aïllament cross-tenant (`404`) als 9 mòduls (**PASS**).
- Immutabilitat de factura emesa (`400`) i rebuig de `.p12` malformat (`400`) (**PASS**).
- XSS a Open Graph `/share` escapat (`&lt;script&gt;`) i neutralització d'injecció CSV (`'=HYPERLINK`, `'=cmd`) (**PASS**).
- Whitelist vídeos externs (`javascript:` → `400`) i anti-XXE GPX (`400`) (**PASS**).
- `pnpm audit --prod`: `No known vulnerabilities found` (**PASS**).

## Observacions menors no bloquejants
- `govulncheck` no està instal·lat a l'entorn local (es recomana afegir-lo opcionalment a CI en una iteració futura).
