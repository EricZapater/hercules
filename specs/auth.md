# Spec — Mòdul `auth` (Web)

> **Estat**: **Aprovat (Checkpoint 1)** — 2026-12-21.
> **Font de veritat**: [product-functional-spec.md](../product-functional-spec.md) i [constitution.md](../constitution.md).
> **Plataforma**: Backend (Go/Gin/PostgreSQL) + Frontend Web (React/TS/MUI). Sense app mòbil nativa en v1.
> **Entitats sensibles**: `users` (hash segur de contrasenya, soft-delete per defecte).

---

## 1. Context i objectiu

Proporciona autenticació segura, gestió de sessió JWT (amb refresc i revocació real en logout), recuperació de contrasenya per SMTP, canvi de contrasenya (voluntari o obligatori) i edició del perfil propi (incloent preferència d'idioma `ca`/`es`/`en`) per als 3 rols base d'Hercules (`platform_admin`, `coach`, `athlete`) i el permís compatible `is_tenant_admin` sobre `coach`.

---

## 2. Històries d'usuari

### US-AUTH-01 — Inici de sessió (`/login` neutre i `/t/:nom_web/login` personalitzat)
**Com a** usuari registrat (de qualsevol rol),
**vull** iniciar sessió amb el meu email i contrasenya des del portal neutre o des de la pàgina del meu club,
**per** accedir a les meves funcionalitats segons el meu rol i tenant.

**Criteris d'acceptació**:
- [ ] `/login` mostra la imatge neutra d'Hercules. `/t/:nom_web/login` carrega el branding públic del tenant (logo, colors MUI i idioma per defecte); si el `nom_web` no existeix o el tenant està inactiu, mostra avís clar i ofereix tornar a `/login`.
- [ ] L'API accepta `email` i `password` i valida les credencials contra hash `bcrypt` o `argon2` (mai comparació en clar).
- [ ] Si les credencials són incorrectes, l'usuari està inactiu (`actiu = false`) o el seu tenant està inactiu (`actiu = false`), retorna **`401 Unauthorized`** amb missatge genèric (sense revelar si l'email existeix ni el motiu exacte de rebuig).
- [ ] En cas d'èxit, retorna un `access_token` JWT (incloent `sub`, `role`, `is_tenant_admin`, `tenant_id` nullable només per `platform_admin`), gestiona el `refresh_token` revocable (emmagatzemat com a hash a PostgreSQL) i retorna les dades de l'usuari + branding del tenant (si aplica).
- [ ] Si l'usuari té `must_change_password = true`, la UI el força immediatament a la pantalla de canvi de contrasenya abans de permetre navegar.
- [ ] Redirecció post-login segons rol: `platform_admin` → panell de tenants; `coach` (amb o sense `is_tenant_admin`) / `athlete` → vista principal del tenant.
- [ ] En v1, no hi ha registre públic anònim (les altes es fan des dels panells de `platform_admin` o `coach`).

### US-AUTH-02 — Renovació de sessió (Refresh Token)
**Com a** usuari amb sessió activa,
**vull** que la meva sessió es renovi transparentment quan caduqui el token d'accés,
**per** no perdre la feina ni haver de tornar a entrar constantment.

**Criteris d'acceptació**:
- [ ] L'endpoint de refresc verifica que el `refresh_token` existeix (hash a BD), no està revocat ni caducat, i que tant l'usuari com el seu tenant continuen actius.
- [ ] Aplica **rotació de refresh token** (invalida l'anterior i n'emet un de nou).
- [ ] Si el token és invàlid, caducat o revocat, retorna `401` i el client Axios redirigeix a `/login` netejant l'estat local.

### US-AUTH-03 — Tancament de sessió (Logout amb revocació real)
**Com a** usuari autenticat,
**vull** tancar la meva sessió de manera segura,
**per** assegurar que ningú pugui reutilitzar la meva sessió des d'aquell navegador.

**Criteris d'acceptació**:
- [ ] L'endpoint de logout revoca el `refresh_token` a PostgreSQL (invalidació real comprovable: intentar refrescar amb el token antic retorna `401`).
- [ ] La UI neteja el token en memòria/store i redirigeix a `/login` (o `/t/:nom_web/login` si coneix el tenant).

### US-AUTH-04 — Consultar la sessió actual (`GET /auth/me`)
**Com a** usuari autenticat que recarrega el navegador,
**vull** recuperar les meves dades, rol, idioma i branding del tenant,
**per** restaurar la interfície coherentment.

**Criteris d'acceptació**:
- [ ] Retorna: `id`, `nom`, `cognoms`, `email`, `role`, `is_tenant_admin`, `idioma`, `must_change_password`, `tenant` (objecte de branding o `null` si és `platform_admin`).
- [ ] Mai retorna `password_hash` ni camps interns no declarats al contracte OpenAPI.
- [ ] Si l'usuari o el tenant s'han desactivat des de l'emissió del JWT, retorna `401`.

### US-AUTH-05 — Canviar la contrasenya (voluntari i obligatori)
**Com a** usuari autenticat,
**vull** canviar la meva contrasenya,
**per** complir el primer accés obligatori o reforçar la seguretat del meu compte.

**Criteris d'acceptació**:
- [ ] Requereix `current_password` i `new_password` (mínim 8 caràcters, validat al backend i per UX al frontend).
- [ ] Si `current_password` no coincideix, retorna `400`/`401` amb error controlat.
- [ ] Actualitza el hash, posa `must_change_password = false` i revoca altres `refresh_tokens` actius de l'usuari (mantenint opcionalment la sessió actual o demanant re-login).
- [ ] Si `must_change_password = true`, la UI bloqueja l'accés a la resta de rutes (i el backend bloqueja endpoints de negoci amb `403` `PASSWORD_CHANGE_REQUIRED`, permetent només `/auth/me`, `/auth/change-password` i `/auth/logout`).

### US-AUTH-06 — Recuperació de contrasenya per email (SMTP)
**Com a** usuari que ha oblidat la contrasenya,
**vull** demanar un enllaç de restabliment al meu correu electrònic,
**per** recuperar l'accés al meu compte de forma autònoma.

**Criteris d'acceptació**:
- [ ] `POST /auth/forgot-password` retorna **sempre** la mateixa resposta `200`/`202` i el mateix text tant si l'email existeix com si no (protecció estricta contra enumeració d'usuaris).
- [ ] Si l'usuari existeix i és actiu (i el seu tenant també), genera un token aleatori segur d'un sol ús, en desa només el **hash** a PostgreSQL amb expiració curta (p. ex. 30–60 minuts) i envia email SMTP en l'idioma de l'usuari (`ca`/`es`/`en`).
- [ ] `POST /auth/reset-password` valida el token (no caducat, no usat) i la nova contrasenya (mínim 8 caràcters), marca el token com a consumit, actualitza el hash, posa `must_change_password = false` i revoca els `refresh_tokens` existents.
- [ ] Si el token no és vàlid, ha caducat o ja s'ha usat, retorna `400` amb missatge clar.
- [ ] Respecta `DISABLE_MAIL=true` en entorns locals/preproducció (registra log controlat sense enviar correu).

### US-AUTH-07 — Editar perfil propi i preferència d'idioma
**Com a** usuari autenticat,
**vull** actualitzar el meu nom, cognoms i idioma preferit (`ca`, `es`, `en`),
**per** veure la interfície i rebre els correus en el meu idioma.

**Criteris d'acceptació**:
- [ ] `PUT /auth/me` permet actualitzar `nom`, `cognoms` i `idioma` (`ca`|`es`|`en`). *(No permet canviar `rol`, `tenant_id` ni `actiu`.)*
- [ ] En canviar l'idioma, la UI canvia immediatament amb `i18next` i persisteix la preferència a BD (i `localStorage`).
- [ ] Mostrat feedback visual d'èxit o error de validació.

### US-AUTH-08 — Canvi d'email propi amb verificació
**Com a** usuari autenticat,
**vull** canviar la meva adreça d'email confirmant-la mitjançant un enllaç enviat al nou correu,
**per** mantenir actualitzat el meu compte de forma segura sense risc de perdre'n l'accés.

**Criteris d'acceptació**:
- [ ] `POST /auth/me/email-change` requereix `current_password` i `new_email` (format vàlid, diferent de l'actual i únic globalment; `409` si ja està en ús).
- [ ] L'email actual **no** canvia fins que no es verifica el nou correu. Mentrestant, la resposta de `GET /auth/me` pot mostrar `pending_email` (si n'hi ha una sol·licitud activa).
- [ ] Genera un token aleatori segur d'un sol ús (emmagatzemat com a hash a BD, expiració curta p. ex. 60 minuts) i envia email SMTP de verificació a `new_email` en l'idioma de l'usuari (`DISABLE_MAIL=true` respectat).
- [ ] `POST /auth/verify-email-change` valida el token, comprova novament que `new_email` continuï disponible (`409` si algú l'ha pres mentrestant), actualitza `users.email`, invalida el token i notifica opcionalment a l'adreça antiga.
- [ ] Si el token és invàlid, caducat o ja s'ha usat, retorna `400` amb missatge clar.

### US-AUTH-09 — Recuperació de contrasenya assistida (`coach` amb o sense `is_tenant_admin`)
**Com a** `coach` (amb o sense `is_tenant_admin = true`),
**vull** enviar un enllaç de recuperació de contrasenya per email a un usuari que gestiono,
**per** ajudar-lo a recuperar l'accés sense conèixer ni establir la seva contrasenya.

**Criteris d'acceptació**:
- [ ] Endpoint dedicat (p. ex. `POST /auth/assisted-password-reset` o `POST /users/:id/send-password-reset`).
- [ ] Un `coach` amb `is_tenant_admin = true` pot disparar-lo per a entrenadors (`coach`, amb o sense `is_tenant_admin`) i atletes (`athlete`) del seu propi tenant.
- [ ] Un `coach` estàndard pot disparar-lo **només** per als seus atletes assignats dins del seu tenant (`403` si intenta enviar-lo a un entrenador o a un atleta d'un altre coach).
- [ ] Si l'usuari indicat pertany a un altre tenant o no existeix, retorna **`404`** (protecció cross-tenant).
- [ ] Si l'usuari està inactiu (`actiu = false`), retorna `400`/`409`.
- [ ] Reutilitza el mateix mecanisme segur de token d'un sol ús d'`US-AUTH-06` i respecta `DISABLE_MAIL=true`. Mai retorna el token ni la contrasenya a la resposta HTTP.

---

## 3. Pantalles candidates per a Mockup (Web)

Un cop aprovat el **Checkpoint 1**, l'Agent Mockup generarà els següents mockups HTML+CSS autocontinguts (`mockups/auth/`):

1. `login-web.html` — Pantalla de login (variant neutra `/login` i variant amb branding del tenant `/t/:nom_web/login`, estat d'error de credencials i enllaç a recuperació de contrasenya).
2. `forgot-password-web.html` — Formulari de sol·licitud de recuperació i estat de confirmació genèric (sense enumeració).
3. `reset-password-web.html` — Formulari de nova contrasenya via enllaç (happy path, error de validació i estat de token caducat/invàlid).
4. `force-change-password-web.html` — Pantalla bloquejant de canvi obligatori de contrasenya (`must_change_password = true`).
5. `profile-web.html` — Perfil propi: dades bàsiques, selector d'idioma (`ca`/`es`/`en`), secció de canvi d'email amb estat pendent de verificació i secció de canvi voluntari de contrasenya.
6. `verify-email-change-web.html` — Confirmació de canvi d'email via enllaç (estats: processant, èxit, token invàlid/caducat i conflicte d'email ja en ús).

---

## 4. Decisions tancades (Checkpoint 1 — 2026-12-21)

1. **Durada dels tokens**: `access_token` JWT de **15 minuts** + `refresh_token` revocable (cookie `HttpOnly`, `SameSite=Lax`, `Secure` en producció) de **7 dies** amb rotació en refresc.
2. **Recuperació de contrasenya assistida**: Sí — `coach` amb `is_tenant_admin = true` (sobre entrenadors i atletes del seu tenant) i `coach` estàndard (sobre els seus atletes assignats) poden enviar l'enllaç de recuperació via SMTP sense veure ni establir contrasenyes (`US-AUTH-09`).
3. **Canvi d'email propi**: Permès amb verificació per token d'un sol ús enviat a la nova adreça (`US-AUTH-08`).

---

## 5. Requisits de testing del mòdul

- **Backend (Go — `go test -race ./...`)**:
  - Tests unitaris de `service` i `handler`: hashing/verificació `bcrypt`/`argon2`, emissió i caducitat d'`access_token` (15 min), rotació i revocació real de `refresh_token` (7 dies), bloqueig amb `401` per usuari o tenant inactiu, bloqueig amb `403` (`PASSWORD_CHANGE_REQUIRED`) quan `must_change_password = true`, resposta idèntica a `forgot-password` (anti-enumeració), validació de tokens de reset i canvi d'email (vàlid, caducat, reutilitzat, conflicte `409`).
  - Tests d'integració/RBAC: `US-AUTH-09` comprovant que `coach` no pot disparar reset a entrenadors ni a atletes d'altres coaches, i **`404` cross-tenant**.
- **Frontend (Vitest + React Testing Library — `pnpm test`)**:
  - Tests de l'interceptor Axios (refresc transparent en `401`, redirecció a `/login` si falla), store d'auth i guarda de `must_change_password`.
  - Tests de vistes: login neutre i `/t/:nom_web/login` (branding + error genèric), `forgot-password` (confirmació anti-enumeració), `reset-password` (validació + token caducat), `force-change-password`, `profile` (idioma, canvi de contrasenya i sol·licitud d'email pendent) i `verify-email-change`.
