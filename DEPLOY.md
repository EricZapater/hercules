# Desplegament — Hercules

Mateix patró que `recomp`: imatges a GHCR, Traefik al VPS i **PostgreSQL compartit ja existent**.

| Element | Valor |
|---|---|
| URL pública | `https://hercules.ericzapater.cat` |
| Directori al VPS | `/opt/apps/hercules` |
| Imatges | `ghcr.io/ericzapater/hercules-backend`, `ghcr.io/ericzapater/hercules-frontend` |
| Xarxes Docker externes | `proxy` (Traefik), `db` (PostgreSQL compartit, host `postgres`) |
| Compose producció | [`docker-compose.yml`](./docker-compose.yml) (sense contenidor de BD) |
| Compose local | [`docker-compose.dev.yml`](./docker-compose.dev.yml) (amb `postgres:17-alpine` propi) |

## 1. Preparació única al VPS

### 1.1 DNS
Registre `A`/`CNAME` de `hercules.ericzapater.cat` apuntant al VPS (Traefik emet el certificat amb el resolver `le`).

### 1.2 Base de dades al PostgreSQL existent
Hercules fa servir una **BD i un usuari propis** dins del servidor compartit (no toca les BD d'altres apps):

```sql
-- Executar com a superusuari al contenidor `postgres` existent
CREATE ROLE hercules WITH LOGIN PASSWORD '<contrasenya_forta>';
CREATE DATABASE hercules OWNER hercules;
\c hercules
-- La migració 000001 executa CREATE EXTENSION pgcrypto (extensió "trusted" a PG13+,
-- però la deixem creada per si el rol no en té permís):
CREATE EXTENSION IF NOT EXISTS pgcrypto;
```

Exemple: `docker exec -it postgres psql -U <superuser>`.

Les migracions (`golang-migrate`, taula `schema_migrations`) s'apliquen **automàticament** quan arrenca el backend.

### 1.3 Fitxer d'entorn
```bash
mkdir -p /opt/apps/hercules && cd /opt/apps/hercules
# Copiar .env.backend.example → .env.backend i omplir valors reals
chmod 600 .env.backend
```
Claus obligatòries: `DB_HOST` (`postgres`), `DB_PORT` (`5432`), `DB_USER`, `DB_PASS`, `DB_NAME`, `DB_SSLMODE`, `JWT_SECRET` (≥ 32 caràcters), `CERT_ENCRYPTION_KEY` (32 bytes), `FRONTEND_URL` i `ALLOWED_ORIGINS` = `https://hercules.ericzapater.cat`, `BOOTSTRAP_ADMIN_*` (primer arrencada), R2 (obligatori en producció) i SMTP.

Variables opcionals d'observabilitat: `LOG_FORMAT` (`json` per defecte o `text`), `LOG_LEVEL` (`debug`/`info`/`warn`/`error`, per defecte `info`) i `METRICS_TOKEN` (recomanat per habilitar scraping extern a `/metrics` i `/api/metrics` amb `Authorization: Bearer <token>` o `X-Metrics-Token`; sense token només es permet xarxa interna directa).

El workflow de deploy **falla expressament** si `.env.backend` no existeix o és buit.

## 2. Secrets de GitHub (repo `hercules`)

| Secret | Ús |
|---|---|
| `SSH_HOST`, `SSH_USER`, `SSH_KEY`, `SSH_PORT` (opcional) | Accés SSH al VPS (els mateixos que `recomp`) |
| `RAWCRAFT_API_KEY` | Registre de desplegaments a RawCraft Monitor |

`GITHUB_TOKEN` es fa servir automàticament per publicar i baixar de GHCR.
Es recomana configurar l'environment `production` amb *required reviewers* (Checkpoint 6 de la constitution).

## 3. Pipelines
- [`ci.yml`](./.github/workflows/ci.yml): a cada push a `main`/`feat/*` i PR → `gofmt`, `go vet`, `go test -race`, build Go; `prettier`, `typecheck`, `eslint`, `vitest`, build Vite.
- [`deploy.yml`](./.github/workflows/deploy.yml): a push a `main`, tags `v*.*.*` o manual → build & push a GHCR → `scp docker-compose.yml` + `docker compose pull && up -d` al VPS → registre a RawCraft Monitor.

## 4. Verificació post-deploy
```bash
cd /opt/apps/hercules && docker compose ps
curl -fsS https://hercules.ericzapater.cat/api/health   # {"status":"ok","database":"connected","uptime_seconds":...}
curl -fsS -H "Authorization: Bearer $METRICS_TOKEN" "https://hercules.ericzapater.cat/api/metrics?format=json"
curl -fsS -H "X-Metrics-Token: $METRICS_TOKEN" "https://hercules.ericzapater.cat/metrics?format=json"
docker logs hercules-backend --tail 50
```
