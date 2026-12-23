# Spec — Mòdul `availability` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-22.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) (§5.4), [constitution.md](../constitution.md), [specs/tenant.md](./tenant.md), [specs/auth.md](./auth.md) i [specs/athlete.md](./athlete.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.

---

## 1. Context i objectiu

El mòdul `availability` permet que els atletes indiquin setmana a setmana en quines activitats i durant quantes hores estan disponibles, i que els entrenadors ho consultin i gestionin des d'una matriu.

- **Aïllament multi-tenant**: `tenant_id` sempre del JWT; accés cross-tenant → `404`.
- **Rols**:
  - `coach` amb `is_tenant_admin = true`: tot el de `coach` + gestió del catàleg d'activitats i configuració del cron setmanal; veu la matriu de tots els atletes del tenant.
  - `coach` estàndard: crea/obre setmanes, veu la matriu **només dels seus atletes assignats** (`403` sobre els d'altres), marca gestionada/absent i envia recordatoris. Lectura del catàleg.
  - `athlete`: edita **només** el seu calendari setmanal i les seves plantilles. Lectura d'activitats actives.
  - `platform_admin`: sense accés (`403`).
- **Dependències**: `athlete.Service` (resolució d'atleta/entrenador, mai `athlete.Repository`), servei SMTP asíncron existent.

---

## 2. Històries d'usuari

### US-AVA-01 — Gestionar el catàleg d'activitats
**Com a** `coach` amb `is_tenant_admin = true`, **vull** crear, editar, ordenar i desactivar activitats del club, **per** definir les opcions que els atletes poden planificar.

**Criteris d'acceptació**:
- [ ] Camps: `nom` (obligatori, únic per tenant entre actives), `icona`, `color` (hex), `ordre`, `activa`.
- [ ] Desactivar = soft-delete (`activa = false`) amb `confirm: true`; mai `DELETE` físic. Les entrades existents conserven la referència.
- [ ] Reordenar activitats persisteix `ordre`.
- [ ] `coach` estàndard i `athlete`: lectura (només actives per a `athlete`); escriptura → `403`.

### US-AVA-02 — Obrir i tancar setmanes
**Com a** `coach` (amb o sense `is_tenant_admin`), **vull** obrir una setmana manualment i tancar-la, **per** controlar quan els atletes poden planificar.

**Criteris d'acceptació**:
- [ ] `week_start` ha de ser dilluns (`YYYY-MM-DD`), sinó `400`. Únic per tenant (`409` si ja existeix).
- [ ] Estats: `oberta` → `tancada` (reobrible per `coach`). El tancament és **només manual** (cap tancament automàtic).
- [ ] No es poden obrir setmanes amb `week_start` anterior a la setmana actual (`400`); sí setmanes futures, sense límit.
- [ ] Llistat de setmanes del tenant (més recents primer) amb estat i recompte d'atletes que han completat.
- [ ] Una setmana `tancada` no admet canvis dels atletes (`409 WEEK_CLOSED`).

### US-AVA-03 — Cron setmanal opcional
**Com a** `coach` amb `is_tenant_admin = true`, **vull** configurar que s'obri automàticament la setmana següent, **per** no haver-ho de fer manualment.

**Criteris d'acceptació**:
- [ ] Configuració per tenant: `activat`, `dia_setmana` (0..6) i `hora` (HH:MM), interpretats sempre a `Europe/Madrid` (fix).
- [ ] El job és idempotent: si la setmana ja existeix, no la duplica ni falla.
- [ ] El job no s'executa per a tenants amb cron desactivat ni per a tenants inactius.

### US-AVA-04 — Calendari setmanal de l'atleta
**Com a** `athlete`, **vull** seleccionar una setmana oberta i assignar activitats per dia amb durada i notes, **per** comunicar la meva disponibilitat.

**Criteris d'acceptació**:
- [ ] Només setmanes `oberta` són editables; les altres en lectura.
- [ ] Entrada (slot): `dia` (0..6), `ordre`, `activitat_id` (activa del tenant), `durada_hores` (múltiple de 0,5, > 0; la suma de durades d'un dia ≤ 24 h, sinó `400`), `notes`. Més `notes_generals` de la setmana.
- [ ] Afegir, editar, reordenar i esborrar slots; desar tot el dia/setmana de forma atòmica.
- [ ] Acció **"Copiar dia"**: copia els slots d'un dia a altres dies seleccionats (substitueix el contingut dels dies destí, amb confirmació).
- [ ] Marcar la setmana com a **completada** (`esborrany` → `completada`). Si l'atleta edita una setmana `completada` (oberta), torna automàticament a `esborrany`.
- [ ] Un atleta mai veu ni edita dades d'altres atletes (`403`/`404`).

### US-AVA-05 — Plantilles de setmana
**Com a** `athlete`, **vull** desar la meva setmana com a plantilla i aplicar-la a altres setmanes, **per** no repetir feina.

**Criteris d'acceptació**:
- [ ] Desar la configuració actual com a plantilla amb `nom` (únic per atleta).
- [ ] Aplicar una plantilla a una setmana oberta, **ometent** slots amb activitats inactives i informant de quants s'han omès.
- [ ] Llistar i esborrar plantilles pròpies (esborrat físic permès: no és entitat sensible).
- [ ] Les plantilles són privades de cada atleta.

### US-AVA-06 — Matriu de disponibilitats de l'entrenador
**Com a** `coach`, **vull** veure per a una setmana tots els meus atletes amb els seus slots i estat, **per** planificar els entrenaments.

**Criteris d'acceptació**:
- [ ] Selector de setmana; taula d'atletes amb filtre actius/inactius, absents i estat (`sense omplir` / `esborrany` / `completada`, `gestionada`, `absent`).
- [ ] Visualització dels slots i notes de cada atleta (detall expandible).
- [ ] `coach` estàndard: només els seus atletes; `coach` amb `is_tenant_admin`: tots, amb filtre per entrenador.
- [ ] Paginació `page` / `page_size` (`10`|`20`|`50`).

### US-AVA-07 — Marcar setmana com a gestionada
**Com a** `coach`, **vull** marcar/desmarcar la setmana d'un atleta com a **gestionada/planificada**, **per** saber quins atletes ja he atès.

**Criteris d'acceptació**:
- [ ] Alterna `gestionada` per atleta i setmana; registra `gestionada_by` i data.
- [ ] Opció `send_email` per avisar l'atleta (idioma de l'atleta, respectant `DISABLE_MAIL=true`, enviament asíncron).
- [ ] `403` si l'atleta no és del coach (estàndard); `404` cross-tenant.

### US-AVA-08 — Marcar atleta com a absent
**Com a** `coach`, **vull** marcar un atleta com a **absent** una setmana, **per** excloure'l de recordatoris.

**Criteris d'acceptació**:
- [ ] Alterna `absent` per atleta i setmana.
- [ ] Un atleta absent no rep recordatoris (manuals ni automàtics) i es pot filtrar a la matriu.

### US-AVA-09 — Recordatori per email
**Com a** `coach`, **vull** enviar un recordatori a un atleta que encara no ha completat la setmana, **per** que ho ompli.

**Criteris d'acceptació**:
- [ ] Només per a atletes actius, no absents i amb setmana no `completada`; sinó `409`.
- [ ] Email multilingüe (`ca`/`es`/`en`) asíncron, amb enllaç al calendari.
- [ ] Només recordatoris **manuals** en aquesta èpica (sense automàtics). Límit d'1 recordatori cada 24 h per atleta i setmana (`429`) — supòsit per defecte, no confirmat explícitament.
- [ ] Mai revela dades d'altres atletes.

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el Checkpoint 1, a `mockups/availability/`:

1. `activities-catalog-web.html` — catàleg d'activitats (llista ordenable, modal crear/editar, confirmació de desactivació) + configuració del cron.
2. `weeks-list-web.html` — llistat de setmanes, obrir/tancar, estats buit/error.
3. `athlete-week-calendar-web.html` — calendari setmanal de l'atleta (7 dies, slots, copiar dia, notes, completar, setmana tancada en lectura).
4. `athlete-templates-web.html` — plantilles: desar, aplicar (amb avís d'activitats omeses) i esborrar.
5. `coach-matrix-web.html` — matriu d'entrenador (filtres, detall de slots, gestionada, absent, recordatori).

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-22)

1. **Q1**: l'atleta pot editar una setmana `completada` mentre és oberta; torna a `esborrany`.
2. **Q2**: cron amb dia + hora, zona fixa `Europe/Madrid`.
3. **Q3**: `durada_hores` en passos de 0,5; màxim 24 h per dia.
4. **Q4**: tancament de setmanes només manual.
5. **Q5**: recordatoris només manuals de moment (el límit de 24 h és un supòsit per defecte).
6. **Q6**: no es poden obrir setmanes en el passat; sí en el futur.
7. **Q7**: atleta inactiu: les setmanes es conserven i queda fora de la matriu per defecte (filtre actius/inactius).
