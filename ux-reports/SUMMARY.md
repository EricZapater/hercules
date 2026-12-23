# UX — Informe Consolidat (Hercules v1 — Web)

**Veredicte global**: **APTE**
**Data**: 2026-12-23 (revalidació post-correccions al navegador)
**Plataforma**: Web (`http://localhost:5173`, verificat a escriptori `1280×800` i mòbil `390×844`).

## Fluxos revalidats
- **Coach Admin (`1280×800`)**: `AppBar` d'una sola línia sense desbordament (`header 1280×65px`), marca `Club Trail Alpha` en una línia, tots els 10 enllaços visibles amb indicador de ruta activa, i `"Tancar sessió"` completament visible dins `1280px`.
- **Coach Admin (`390×844`)**: 0 desbordament horitzontal; botó hamburguesa (`Obrir menú de navegació`) obre un `Drawer` net amb branding, xip de rol, els 10 enllaços i `"Tancar sessió"`.
- **Atleta (`390×844`)**: 0 desbordament horitzontal a `/availability`; botó hamburguesa i `Drawer` (`270×844`) amb branding, xip `Atleta`, els 6 enllaços (ruta activa marcada) i `"Tancar sessió"`.
- **Formulari públic (`/t/club-a/forms/inscripcio-qa`, `390×844`)**: Etiqueta accessible verificada (`textbox "Objectiu temporada"`), XSS renderitzat com a text literal, layout mòbil net.
- **Branding (`/tenant/branding`)**: `"Botó principal"` a la vista prèvia renderitza en `#0f766e` correctament, i `"Pujar nou logo"` és un botó net sense botons imbricats.
- **Club (`/club`)**: Clicar directament el títol `"Sortida Collserola"` navega al detall `/club/:id`; mapa Leaflet i perfil altimètric SVG nets.
- **Paginació MUI**: Localitzada en català/castellà/anglès via `createTenantTheme.ts` (`@mui/material/locale` + `labelDisplayedRows` amb `"de"` / `"of"`).

## Resum dels 6 eixos
- **Usabilitat**: [OK] Fluxos àgils, navegació clara i títols clicables.
- **Fidelitat al mockup aprovat**: [OK] Totes les pantalles revisades respecten l'estructura aprovada; vista prèvia de branding alineada amb el color configurat.
- **Consistència visual**: [OK] MUI coherent, ruta activa destacada, paginació localitzada.
- **Responsive/mòbil**: [OK] 0 desbordament horitzontal en escriptori (`1280px`) i mòbil (`390px`) per a tots els rols.
- **Feedback a l'usuari**: [OK] Estats d'error, càrrega i buits clars; deduplicació d'arrencada en StrictMode.
- **Accessibilitat bàsica**: [OK] Contrast bo, etiquetes accessibles a preguntes dinàmiques i eliminació de botó imbricat a branding.

## Incidències pendents
Cap incidència crítica ni notable pendent.
