package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	SandboxNomWeb   = "sandbox"
	SandboxPassword = "Sandbox2026!"
)

type sandboxCoachSpec struct {
	nom           string
	cognoms       string
	email         string
	isTenantAdmin bool
}

var sandboxExtraCoaches = []sandboxCoachSpec{
	{nom: "Entrenador", cognoms: "Trail", email: "entrenadortrail@gmail.com", isTenantAdmin: false},
	{nom: "Eric", cognoms: "Zapater", email: "ezapaterm@gmail.com", isTenantAdmin: true},
}

// SeedSandboxTenant crea de forma idempotent un tenant «sandbox» amb dades realistes
// a tots els mòduls (coaches, atletes, disponibilitat, facturació, formularis, acadèmia i club)
// pensat per fer demostracions quan DUMMIE_DATA=true.
func SeedSandboxTenant(ctx context.Context, pool *pgxpool.Pool) error {
	var existingTenantID string
	err := pool.QueryRow(ctx, `SELECT id FROM tenants WHERE nom_web = $1`, SandboxNomWeb).Scan(&existingTenantID)
	if err == nil {
		if err := ensureSandboxExtraCoaches(ctx, pool, existingTenantID); err != nil {
			return err
		}
		slog.Info("sandbox_seed_already_exists", slog.String("nom_web", SandboxNomWeb))
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("check sandbox tenant: %w", err)
	}

	pwHashBytes, err := bcrypt.GenerateFromPassword([]byte(SandboxPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash sandbox password: %w", err)
	}
	pwHash := string(pwHashBytes)

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin sandbox seed tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Tenant Sandbox
	var tenantID string
	err = tx.QueryRow(ctx, `
		INSERT INTO tenants (
			nom_comercial, nom_web, color_primari, color_secundari, idioma_defecte, actiu,
			max_active_athletes, max_coaches, max_storage_mb
		)
		VALUES ('Club Trail Montseny (Demo)', $1, '#1e3a5f', '#0d9488', 'ca', TRUE, 50, 5, 500)
		RETURNING id
	`, SandboxNomWeb).Scan(&tenantID)
	if err != nil {
		return fmt.Errorf("insert sandbox tenant: %w", err)
	}

	// 2. Entrenadors (2 Admins + 2 Estàndard)
	var adminCoachID, coach2ID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES ($1, 'Marc', 'Vila Serra', 'marc.vila@sandbox.hercules.cat', $2, 'coach', TRUE, 'ca', FALSE, TRUE)
		RETURNING id
	`, tenantID, pwHash).Scan(&adminCoachID)
	if err != nil {
		return fmt.Errorf("insert sandbox admin coach: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES ($1, 'Laia', 'Soler Prat', 'laia.soler@sandbox.hercules.cat', $2, 'coach', FALSE, 'ca', FALSE, TRUE)
		RETURNING id
	`, tenantID, pwHash).Scan(&coach2ID)
	if err != nil {
		return fmt.Errorf("insert sandbox coach 2: %w", err)
	}
	for _, c := range sandboxExtraCoaches {
		tag, err := tx.Exec(ctx, `
			INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
			VALUES ($1, $2, $3, $4, $5, 'coach', $6, 'ca', FALSE, TRUE)
			ON CONFLICT DO NOTHING
		`, tenantID, c.nom, c.cognoms, c.email, pwHash, c.isTenantAdmin)
		if err != nil {
			return fmt.Errorf("insert sandbox coach %s: %w", c.email, err)
		}
		if tag.RowsAffected() == 0 {
			slog.Info("sandbox_seed_coach_exists", slog.String("email", c.email))
		}
	}

	// 3. Articles i Quotes
	var artMensualID, artTrimID, artStageID string
	err = tx.QueryRow(ctx, `
		INSERT INTO articles (tenant_id, codi, nom, descripcio, categoria, periodicitat_mesos, preu_base, iva_percentatge, preu_pvp, actiu)
		VALUES ($1, 'Q-MENSUAL', 'Quota Entrenament Mensual', 'Planificació setmanal personalitzada, seguiment de càrrega i accés a sortides socials.', 'quota_recurrent', 1, 55.00, 21.00, 66.55, TRUE)
		RETURNING id
	`, tenantID).Scan(&artMensualID)
	if err != nil {
		return fmt.Errorf("insert article mensual: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO articles (tenant_id, codi, nom, descripcio, categoria, periodicitat_mesos, preu_base, iva_percentatge, preu_pvp, actiu)
		VALUES ($1, 'Q-TRIM', 'Quota Entrenament Trimestral', 'Tarifa trimestral amb descompte per a esportistes del club.', 'quota_recurrent', 3, 150.00, 21.00, 181.50, TRUE)
		RETURNING id
	`, tenantID).Scan(&artTrimID)
	if err != nil {
		return fmt.Errorf("insert article trimestral: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO articles (tenant_id, codi, nom, descripcio, categoria, periodicitat_mesos, preu_base, iva_percentatge, preu_pvp, actiu)
		VALUES ($1, 'EVT-STAGE', 'Stage Cap de Setmana Pirineus', 'Estada tècnica de 2 dies al Ripollès amb avituallaments i entrenadors.', 'esdeveniment', NULL, 120.00, 21.00, 145.20, TRUE)
		RETURNING id
	`, tenantID).Scan(&artStageID)
	if err != nil {
		return fmt.Errorf("insert article stage: %w", err)
	}

	// 4. Atletes (5 actius + 1 inactiu) i clients fiscals
	type seedAthlete struct {
		nom, cognoms, email, dob, nif, poblacio, notes string
		coachID, articleID                             string
		actiu                                          bool
	}
	athletesSpec := []seedAthlete{
		{"Anna", "Puig Ferrer", "anna.puig@sandbox.hercules.cat", "1993-04-12", "47654321A", "Granollers", "Preparant Ultra Pirineu 42K. Bona tolerància al volum.", adminCoachID, artMensualID, true},
		{"Jordi", "Serra Casals", "jordi.serra@sandbox.hercules.cat", "1989-11-03", "39876543B", "Vic", "Objectiu Marató de Muntanya del Montseny. Treballar baixades tècniques.", adminCoachID, artMensualID, true},
		{"Clara", "Martí Roca", "clara.marti@sandbox.hercules.cat", "1996-07-22", "48112233C", "Sabadell", "Perfil ràpid en 10K i mitja marató. Introduint desnivell progressiu.", coach2ID, artTrimID, true},
		{"Pol", "Ribas Vidal", "pol.ribas@sandbox.hercules.cat", "1991-02-19", "46223344D", "Girona", "Triatleta fent transició a trail de primavera.", coach2ID, artMensualID, true},
		{"Marta", "Camps Solà", "marta.camps@sandbox.hercules.cat", "1998-09-08", "49334455E", "Sant Celoni", "Primera temporada al club. Molt constant amb força.", adminCoachID, artMensualID, true},
		{"David", "Pons Prat", "david.pons@sandbox.hercules.cat", "1987-05-30", "38445566F", "Mataró", "Baixa temporal per tendinitis rotuliana.", adminCoachID, artMensualID, false},
	}

	athleteIDs := make([]string, len(athletesSpec))
	athleteUserIDs := make([]string, len(athletesSpec))
	clientIDs := make([]string, len(athletesSpec))

	for i, a := range athletesSpec {
		var uid, aid, cid string
		err = tx.QueryRow(ctx, `
			INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
			VALUES ($1, $2, $3, $4, $5, 'athlete', FALSE, 'ca', FALSE, $6)
			RETURNING id
		`, tenantID, a.nom, a.cognoms, a.email, pwHash, a.actiu).Scan(&uid)
		if err != nil {
			return fmt.Errorf("insert athlete user %s: %w", a.email, err)
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO athletes (tenant_id, user_id, coach_id, data_naixement, notes_entrenador, article_quota_id, actiu)
			VALUES ($1, $2, $3, $4::date, $5, $6, $7)
			RETURNING id
		`, tenantID, uid, a.coachID, a.dob, a.notes, a.articleID, a.actiu).Scan(&aid)
		if err != nil {
			return fmt.Errorf("insert athlete %s: %w", a.email, err)
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO billing_clients (tenant_id, athlete_id, nom_fiscal, tipus_id_fiscal, nif_cif, adreca, cp, poblacio, provincia, pais, email, telefon, forma_pagament, actiu)
			VALUES ($1, $2, $3, 'NIF', $4, 'Carrer Major, 14', '08401', $5, 'Barcelona', 'ES', $6, '+34 600 123 456', 'transferencia', $7)
			RETURNING id
		`, tenantID, aid, a.nom+" "+a.cognoms, a.nif, a.poblacio, a.email, a.actiu).Scan(&cid)
		if err != nil {
			return fmt.Errorf("insert billing client %s: %w", a.email, err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO athlete_status_history (tenant_id, athlete_id, accio, motiu, observacions, changed_by_user_id)
			VALUES ($1, $2, 'activated', NULL, 'Alta inicial al club', $3)
		`, tenantID, aid, adminCoachID)
		if err != nil {
			return fmt.Errorf("insert athlete history %s: %w", a.email, err)
		}
		if !a.actiu {
			_, err = tx.Exec(ctx, `
				INSERT INTO athlete_status_history (tenant_id, athlete_id, accio, motiu, observacions, changed_by_user_id)
				VALUES ($1, $2, 'deactivated', 'lesio', 'Pausa per recuperació de genoll', $3)
			`, tenantID, aid, adminCoachID)
			if err != nil {
				return fmt.Errorf("insert athlete deactivation history: %w", err)
			}
		}
		athleteIDs[i] = aid
		athleteUserIDs[i] = uid
		clientIDs[i] = cid
	}

	// 5. Disponibilitat (activitats, cron, 2 setmanes, registres i plantilla)
	var actCursaID, actSeriesID, actForcaID, actMuntanyaID string
	acts := []struct {
		nom, icona, color string
		ordre             int
		target            *string
	}{
		{"Cursa contínua", "directions_run", "#2563eb", 0, &actCursaID},
		{"Sèries / Qualitat", "speed", "#dc2626", 1, &actSeriesID},
		{"Força / Gimnàs", "fitness_center", "#7c3aed", 2, &actForcaID},
		{"Sortida llarga muntanya", "terrain", "#0d9488", 3, &actMuntanyaID},
	}
	for _, act := range acts {
		if err := tx.QueryRow(ctx, `
			INSERT INTO availability_activities (tenant_id, nom, icona, color, ordre, activa)
			VALUES ($1, $2, $3, $4, $5, TRUE)
			RETURNING id
		`, tenantID, act.nom, act.icona, act.color, act.ordre).Scan(act.target); err != nil {
			return fmt.Errorf("insert activity %s: %w", act.nom, err)
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO availability_cron_config (tenant_id, activat, dia_setmana, hora)
		VALUES ($1, TRUE, 4, '18:00')
	`, tenantID)
	if err != nil {
		return fmt.Errorf("insert cron config: %w", err)
	}

	now := time.Now().UTC()
	daysSinceMonday := (int(now.Weekday()) + 6) % 7
	currentMonday := time.Date(now.Year(), now.Month(), now.Day()-daysSinceMonday, 0, 0, 0, 0, time.UTC)
	prevMonday := currentMonday.AddDate(0, 0, -7)

	var openWeekID, closedWeekID string
	err = tx.QueryRow(ctx, `
		INSERT INTO availability_weeks (tenant_id, week_start, estat)
		VALUES ($1, $2::date, 'oberta') RETURNING id
	`, tenantID, currentMonday.Format("2006-01-02")).Scan(&openWeekID)
	if err != nil {
		return fmt.Errorf("insert open week: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO availability_weeks (tenant_id, week_start, estat)
		VALUES ($1, $2::date, 'tancada') RETURNING id
	`, tenantID, prevMonday.Format("2006-01-02")).Scan(&closedWeekID)
	if err != nil {
		return fmt.Errorf("insert closed week: %w", err)
	}

	// Emplenar disponibilitat per a Anna (completada + gestionada), Jordi (completada) i Clara (esborrany)
	var awAnna, awJordi, awClara string
	err = tx.QueryRow(ctx, `
		INSERT INTO availability_athlete_weeks (tenant_id, week_id, athlete_id, estat_atleta, notes_generals, gestionada, gestionada_by, gestionada_at)
		VALUES ($1, $2, $3, 'completada', 'Dijous només tinc 1h al migdia, diumenge disponible tot el matí per muntanya.', TRUE, $4, now())
		RETURNING id
	`, tenantID, openWeekID, athleteIDs[0], adminCoachID).Scan(&awAnna)
	if err != nil {
		return fmt.Errorf("insert aw anna: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO availability_athlete_weeks (tenant_id, week_id, athlete_id, estat_atleta, notes_generals)
		VALUES ($1, $2, $3, 'completada', 'Cames carregades del cap de setmana, prefereixo sèries dimecres.')
		RETURNING id
	`, tenantID, openWeekID, athleteIDs[1]).Scan(&awJordi)
	if err != nil {
		return fmt.Errorf("insert aw jordi: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO availability_athlete_weeks (tenant_id, week_id, athlete_id, estat_atleta, notes_generals)
		VALUES ($1, $2, $3, 'esborrany', 'Pendent de confirmar reunió de divendres.')
		RETURNING id
	`, tenantID, openWeekID, athleteIDs[2]).Scan(&awClara)
	if err != nil {
		return fmt.Errorf("insert aw clara: %w", err)
	}

	entries := []struct {
		awID, actID string
		dia         int
		hores       float64
		notes       string
	}{
		{awAnna, actCursaID, 1, 1.0, "Matí abans de treballar"},
		{awAnna, actSeriesID, 2, 1.5, "Pista d'atletisme"},
		{awAnna, actForcaID, 3, 1.0, "Gimnàs migdia"},
		{awAnna, actMuntanyaID, 6, 3.5, "Sortida pel Montseny"},
		{awJordi, actForcaID, 0, 1.0, "Sessió core i força"},
		{awJordi, actSeriesID, 2, 1.0, "Canvis de ritme"},
		{awJordi, actMuntanyaID, 5, 2.5, "Pujada al Sui"},
		{awClara, actCursaID, 1, 1.0, "Rodatge suau"},
		{awClara, actForcaID, 3, 1.0, "Força funcional"},
	}
	for idx, e := range entries {
		if _, err := tx.Exec(ctx, `
			INSERT INTO availability_entries (tenant_id, athlete_week_id, dia, ordre, activity_id, durada_hores, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, tenantID, e.awID, e.dia, idx, e.actID, e.hores, e.notes); err != nil {
			return fmt.Errorf("insert availability entry: %w", err)
		}
	}

	// 6. Facturació (config fiscal, impostos, sèries i 3 factures d'exemple)
	_, err = tx.Exec(ctx, `
		INSERT INTO tenant_billing_config (
			tenant_id, rao_social, nom_comercial_fiscal, nif_cif, adreca, cp, poblacio, provincia, pais,
			email_administracio, telefon, iban_principal, peu_legal, iva_defecte, dia_limit_pagament
		)
		VALUES (
			$1, 'Club Esportiu Trail Montseny', 'Club Trail Montseny', 'G67123456',
			'Avinguda del Montseny, 28', '08470', 'Sant Celoni', 'Barcelona', 'ES',
			'facturacio@sandbox.hercules.cat', '+34 938 000 111', 'ES9121000418450200051332',
			'Club inscrit al Registre d''Entitats Esportives de la Generalitat de Catalunya.', 21.00, 5
		)
	`, tenantID)
	if err != nil {
		return fmt.Errorf("insert billing config: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO billing_taxes (tenant_id, nom, percentatge, causa_exempcio, per_defecte, actiu)
		VALUES
			($1, 'IVA General 21%', 21.00, '', TRUE, TRUE),
			($1, 'IVA Reduït 10%', 10.00, '', FALSE, TRUE),
			($1, 'Exempt IVA 0%', 0.00, 'Art. 20.1.13 LIVA — Serveis esportius', FALSE, TRUE)
	`, tenantID)
	if err != nil {
		return fmt.Errorf("insert billing taxes: %w", err)
	}

	fiscalYear := now.Year()
	var serieOrdID string
	err = tx.QueryRow(ctx, `
		INSERT INTO billing_series (tenant_id, codi, descripcio, tipus, any_fiscal, prefix, ultim_numero, activa)
		VALUES ($1, $2, 'Facturació ordinària anual', 'ordinaria', $3, $4, 2, TRUE)
		RETURNING id
	`, tenantID, fmt.Sprintf("F%d", fiscalYear), fiscalYear, fmt.Sprintf("F%d-", fiscalYear)).Scan(&serieOrdID)
	if err != nil {
		return fmt.Errorf("insert ordinary series: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO billing_series (tenant_id, codi, descripcio, tipus, any_fiscal, prefix, ultim_numero, activa)
		VALUES ($1, $2, 'Factures rectificatives', 'rectificativa', $3, $4, 0, TRUE)
	`, tenantID, fmt.Sprintf("R%d", fiscalYear), fiscalYear, fmt.Sprintf("R%d-", fiscalYear))
	if err != nil {
		return fmt.Errorf("insert rectificative series: %w", err)
	}

	emissorSnap, _ := json.Marshal(map[string]any{
		"rao_social":           "Club Esportiu Trail Montseny",
		"nom_comercial_fiscal": "Club Trail Montseny",
		"nif_cif":              "G67123456",
		"adreca":               "Avinguda del Montseny, 28",
		"cp":                   "08470",
		"poblacio":             "Sant Celoni",
		"provincia":            "Barcelona",
		"pais":                 "ES",
	})
	prevMonth := now.AddDate(0, -1, 0)
	prevPeriode := prevMonth.Format("2006-01")
	curPeriode := now.Format("2006-01")

	for idx, inv := range []struct {
		clientIdx int
		numero    *string
		estat     string
		cobrament string
		periode   string
		articleID string
		desc      string
		base      float64
		iva       float64
		total     float64
	}{
		{0, ptrStr(fmt.Sprintf("F%d-00001", fiscalYear)), "emesa", "pagada", prevPeriode, artMensualID, "Quota Entrenament Mensual — " + prevPeriode, 55.00, 11.55, 66.55},
		{1, ptrStr(fmt.Sprintf("F%d-00002", fiscalYear)), "emesa", "pendent", prevPeriode, artMensualID, "Quota Entrenament Mensual — " + prevPeriode, 55.00, 11.55, 66.55},
		{2, nil, "esborrany", "pendent", curPeriode, artTrimID, "Quota Entrenament Trimestral — " + curPeriode, 150.00, 31.50, 181.50},
	} {
		a := athletesSpec[inv.clientIdx]
		cSnap, _ := json.Marshal(map[string]any{
			"nom_fiscal": a.nom + " " + a.cognoms,
			"nif_cif":    a.nif,
			"adreca":     "Carrer Major, 14",
			"cp":         "08401",
			"poblacio":   a.poblacio,
			"provincia":  "Barcelona",
			"pais":       "ES",
			"email":      a.email,
		})
		var invID string
		var emesaAt any
		var dataCobrament any
		if inv.estat == "emesa" {
			emesaAt = prevMonth
		}
		if inv.cobrament == "pagada" {
			dataCobrament = prevMonth.Format("2006-01-02")
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO invoices (
				tenant_id, client_id, serie_id, numero_factura, tipus_factura, estat,
				data_emissio, emesa_at, periode, forma_pagament,
				base_imposable, total_iva, total, estat_cobrament, data_cobrament,
				emissor_snapshot, client_snapshot
			)
			VALUES ($1, $2, $3, $4, 'F1', $5, $6::date, $7, $8, 'transferencia', $9, $10, $11, $12, $13::date, $14::jsonb, $15::jsonb)
			RETURNING id
		`, tenantID, clientIDs[inv.clientIdx], serieOrdID, inv.numero, inv.estat,
			prevMonth.Format("2006-01-02"), emesaAt, inv.periode,
			inv.base, inv.iva, inv.total, inv.cobrament, dataCobrament, emissorSnap, cSnap,
		).Scan(&invID)
		if err != nil {
			return fmt.Errorf("insert sandbox invoice %d: %w", idx, err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO invoice_lines (tenant_id, invoice_id, ordre, article_id, descripcio, quantitat, preu_unitari, iva_percentatge, base_linia, iva_linia, total_linia)
			VALUES ($1, $2, 1, $3, $4, 1, $5, 21.00, $5, $6, $7)
		`, tenantID, invID, inv.articleID, inv.desc, inv.base, inv.iva, inv.total)
		if err != nil {
			return fmt.Errorf("insert sandbox invoice line %d: %w", idx, err)
		}
	}

	// 7. Formularis públics + 2 respostes d'exemple
	var formID string
	err = tx.QueryRow(ctx, `
		INSERT INTO forms (tenant_id, slug, titol, descripcio, actiu, notificar_entrenadors)
		VALUES (
			$1, 'inscripcio-temporada-2026', 'Sol·licitud d''alta — Temporada 2026',
			'Omple aquest formulari si vols entrenar amb el Club Trail Montseny. Un entrenador es posarà en contacte amb tu en menys de 48h.',
			TRUE, TRUE
		)
		RETURNING id
	`, tenantID).Scan(&formID)
	if err != nil {
		return fmt.Errorf("insert sandbox form: %w", err)
	}

	var q1ID, q2ID, q3ID, q4ID string
	err = tx.QueryRow(ctx, `
		INSERT INTO form_questions (tenant_id, form_id, ordre, pregunta, tipus, obligatori)
		VALUES ($1, $2, 0, 'Quin és el teu objectiu principal aquesta temporada?', 'text', TRUE) RETURNING id
	`, tenantID, formID).Scan(&q1ID)
	if err != nil {
		return fmt.Errorf("insert q1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO form_questions (tenant_id, form_id, ordre, pregunta, tipus, opcions, obligatori)
		VALUES ($1, $2, 1, 'Nivell actual de trail / running', 'select', '["Iniciació", "Intermedi", "Avançat"]'::jsonb, TRUE) RETURNING id
	`, tenantID, formID).Scan(&q2ID)
	if err != nil {
		return fmt.Errorf("insert q2: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO form_questions (tenant_id, form_id, ordre, pregunta, tipus, opcions, obligatori)
		VALUES ($1, $2, 2, 'Dies disponibles habitualment', 'multiselect', '["Dilluns", "Dimarts", "Dimecres", "Dijous", "Divendres", "Cap de setmana"]'::jsonb, FALSE) RETURNING id
	`, tenantID, formID).Scan(&q3ID)
	if err != nil {
		return fmt.Errorf("insert q3: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO form_questions (tenant_id, form_id, ordre, pregunta, tipus, obligatori)
		VALUES ($1, $2, 3, 'Lesions recents o comentaris addicionals', 'textarea', FALSE) RETURNING id
	`, tenantID, formID).Scan(&q4ID)
	if err != nil {
		return fmt.Errorf("insert q4: %w", err)
	}

	ans1, _ := json.Marshal(map[string]any{
		q1ID: "Acabar la Mitja Marató del Montseny per sota de 2h15",
		q2ID: "Intermedi",
		q3ID: []string{"Dimarts", "Dijous", "Cap de setmana"},
		q4ID: "Cap lesió actual, vinc de fer asfalt 3 dies per setmana.",
	})
	ans2, _ := json.Marshal(map[string]any{
		q1ID: "Preparar la meva primera cursa de 25K",
		q2ID: "Iniciació",
		q3ID: []string{"Dilluns", "Dimecres", "Cap de setmana"},
		q4ID: "M'agradaria millorar la tècnica amb bastons.",
	})
	_, err = tx.Exec(ctx, `
		INSERT INTO form_responses (tenant_id, form_id, nom, cognoms, email, estat, assigned_coach_id, notes_internes, answers)
		VALUES
			($1, $2, 'Oriol', 'Boada Font', 'oriol.boada@example.com', 'pendent', NULL, '', $3::jsonb),
			($1, $2, 'Núria', 'Rovira Mas', 'nuria.rovira@example.com', 'contactat', $4, 'Trucada feta, vindrà a provar la sortida de dissabte.', $5::jsonb)
	`, tenantID, formID, ans1, coach2ID, ans2)
	if err != nil {
		return fmt.Errorf("insert sandbox form responses: %w", err)
	}

	// 8. Acadèmia (2 categories, 3 lliçons publicades, checklist, vídeo YouTube i progrés)
	var catTecnicaID, catNutriID string
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_categories (tenant_id, nom, ordre) VALUES ($1, 'Tècnica de Trail', 0) RETURNING id
	`, tenantID).Scan(&catTecnicaID)
	if err != nil {
		return fmt.Errorf("insert academy cat 1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_categories (tenant_id, nom, ordre) VALUES ($1, 'Nutrició i Recuperació', 1) RETURNING id
	`, tenantID).Scan(&catNutriID)
	if err != nil {
		return fmt.Errorf("insert academy cat 2: %w", err)
	}

	var lesson1ID, lesson2ID, lesson3ID string
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lessons (tenant_id, categoria_id, titol, descripcio, tags, ordre, publicada)
		VALUES (
			$1, $2, 'Tècnica de baixada segura en terreny tècnic',
			E'## Objectiu de la lliçó\nAprendre a baixar més ràpid i amb menys impacte excèntric sobre els quàdriceps.\n\n### 3 claus fonamentals\n- **Mirada avançada:** llegeix el terreny 3-5 metres per davant.\n- **Cadència alta:** passos curts i reactius eviten derrapades.\n- **Braços oberts:** utilitza''ls com a estabilitzadors naturals.',
			ARRAY['trail', 'baixades', 'tecnica'], 0, TRUE
		) RETURNING id
	`, tenantID, catTecnicaID).Scan(&lesson1ID)
	if err != nil {
		return fmt.Errorf("insert lesson 1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lessons (tenant_id, categoria_id, titol, descripcio, tags, ordre, publicada)
		VALUES (
			$1, $2, 'Ús eficient dels bastons en pujades llargues',
			E'## Quan treure els bastons\nA partir d''un **12-15% de pendent** l''estalvi energètic als bessons i quàdriceps és significatiu.\n\n### Tècnica alterna vs doble empenta\nPractica les transicions sense aturar la marxa.',
			ARRAY['bastons', 'pujades', 'ultra'], 1, TRUE
		) RETURNING id
	`, tenantID, catTecnicaID).Scan(&lesson2ID)
	if err != nil {
		return fmt.Errorf("insert lesson 2: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lessons (tenant_id, categoria_id, titol, descripcio, tags, ordre, publicada)
		VALUES (
			$1, $2, 'Estratègia d''hidratació i carbohidrats en cursa',
			E'## Regla base per a curses > 2 hores\n- **60 a 90 g de carbohidrats/hora** (entrenats prèviament en entrenaments llargs).\n- **500 ml d''aigua + sals/hora** adaptats a temperatura i humitat.',
			ARRAY['nutricio', 'hidratacio', 'competicio'], 0, TRUE
		) RETURNING id
	`, tenantID, catNutriID).Scan(&lesson3ID)
	if err != nil {
		return fmt.Errorf("insert lesson 3: %w", err)
	}

	var chk1ID, chk2ID string
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lesson_checklist_items (tenant_id, lesson_id, text, ordre)
		VALUES ($1, $2, 'Practicar 10 minuts de baixada amb cadència > 180 ppm', 0) RETURNING id
	`, tenantID, lesson1ID).Scan(&chk1ID)
	if err != nil {
		return fmt.Errorf("insert chk1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lesson_checklist_items (tenant_id, lesson_id, text, ordre)
		VALUES ($1, $2, 'Revisar el tancament de cordons abans de la baixada', 1) RETURNING id
	`, tenantID, lesson1ID).Scan(&chk2ID)
	if err != nil {
		return fmt.Errorf("insert chk2: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO academy_athlete_progress (tenant_id, lesson_id, athlete_id, first_viewed_at, last_viewed_at, completed, completed_at)
		VALUES
			($1, $2, $3, now() - interval '2 days', now() - interval '1 day', TRUE, now() - interval '1 day'),
			($1, $2, $4, now() - interval '1 day', now(), FALSE, NULL)
	`, tenantID, lesson1ID, athleteIDs[0], athleteIDs[1])
	if err != nil {
		return fmt.Errorf("insert academy progress: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO academy_athlete_checklist_progress (tenant_id, lesson_id, checklist_item_id, athlete_id, completed)
		VALUES ($1, $2, $3, $4, TRUE), ($1, $2, $5, $4, TRUE)
	`, tenantID, lesson1ID, chk1ID, athleteIDs[0], chk2ID)
	if err != nil {
		return fmt.Errorf("insert academy checklist progress: %w", err)
	}

	// 9. Club: 2 esdeveniments oberts amb modalitats, track GPX realista del Montseny i inscripcions
	var event1ID, event2ID string
	nextSat := currentMonday.AddDate(0, 0, 5).Add(8 * time.Hour)
	inTwoWeeks := currentMonday.AddDate(0, 0, 19).Add(9 * time.Hour)

	err = tx.QueryRow(ctx, `
		INSERT INTO club_events (tenant_id, tipus, titol, descripcio, esport, data_hora, punt_trobada, google_maps_url, limit_places, estat)
		VALUES (
			$1, 'sortida', 'Sortida Social: Matagalls Express',
			'Sortida social en dos grups de ritme sortint de Collformic. Avituallament líquid al cim i esmorzar opcional en acabar.',
			'trail', $2, 'Aparcament de Collformic (BV-5301)', 'https://maps.google.com/?q=41.8027,2.3469', 25, 'oberta'
		) RETURNING id
	`, tenantID, nextSat).Scan(&event1ID)
	if err != nil {
		return fmt.Errorf("insert club event 1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO club_events (tenant_id, tipus, titol, descripcio, esport, data_hora, punt_trobada, limit_places, estat)
		VALUES (
			$1, 'cursa', 'Cursa Social: Vertical Sant Jeroni',
			'Cronoescalada amistosa del club amb sortida individual cada 30 segons. Oberta a tots els nivells.',
			'trail', $2, 'Monestir de Montserrat (Plaça)', 40, 'oberta'
		) RETURNING id
	`, tenantID, inTwoWeeks).Scan(&event2ID)
	if err != nil {
		return fmt.Errorf("insert club event 2: %w", err)
	}

	gpxTrackJSON, _ := json.Marshal(map[string]any{
		"summary": map[string]any{
			"distance_km":      14.2,
			"elevation_gain_m": 640,
			"min_elevation_m":  1145.0,
			"max_elevation_m":  1697.0,
			"has_elevation":    true,
			"points_count":     7,
		},
		"bounds": map[string]any{
			"min_lat": 41.8027,
			"max_lat": 41.8165,
			"min_lon": 2.3469,
			"max_lon": 2.3822,
		},
		"points": []map[string]any{
			{"lat": 41.8027, "lon": 2.3469, "ele": 1145.0, "dist_km": 0.0},
			{"lat": 41.8065, "lon": 2.3540, "ele": 1290.0, "dist_km": 2.1},
			{"lat": 41.8110, "lon": 2.3635, "ele": 1465.0, "dist_km": 4.4},
			{"lat": 41.8165, "lon": 2.3822, "ele": 1697.0, "dist_km": 7.1},
			{"lat": 41.8112, "lon": 2.3640, "ele": 1470.0, "dist_km": 9.8},
			{"lat": 41.8068, "lon": 2.3545, "ele": 1295.0, "dist_km": 12.1},
			{"lat": 41.8027, "lon": 2.3469, "ele": 1145.0, "dist_km": 14.2},
		},
	})

	var mod1ID, mod2ID, mod3ID string
	err = tx.QueryRow(ctx, `
		INSERT INTO club_event_modalities (
			tenant_id, event_id, nom, color_hex, distancia_km, desnivell_positiu, nivell,
			gpx_filename, gpx_track_json, has_elevation, ordre
		)
		VALUES ($1, $2, 'Grup Ràpid 14K', '#dc2626', 14.20, 640, 'avancat', 'matagalls_14k.gpx', $3::jsonb, TRUE, 0)
		RETURNING id
	`, tenantID, event1ID, gpxTrackJSON).Scan(&mod1ID)
	if err != nil {
		return fmt.Errorf("insert modality 1: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO club_event_modalities (tenant_id, event_id, nom, color_hex, distancia_km, desnivell_positiu, nivell, ordre)
		VALUES ($1, $2, 'Grup Social 10K', '#0d9488', 10.00, 420, 'intermedi', 1)
		RETURNING id
	`, tenantID, event1ID).Scan(&mod2ID)
	if err != nil {
		return fmt.Errorf("insert modality 2: %w", err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO club_event_modalities (tenant_id, event_id, nom, color_hex, distancia_km, desnivell_positiu, nivell, ordre)
		VALUES ($1, $2, 'Vertical 5K +550m', '#2563eb', 5.00, 550, 'obert', 0)
		RETURNING id
	`, tenantID, event2ID).Scan(&mod3ID)
	if err != nil {
		return fmt.Errorf("insert modality 3: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO club_event_registrations (tenant_id, event_id, modality_id, user_id)
		VALUES
			($1, $2, $3, $6),
			($1, $2, $3, $7),
			($1, $2, $4, $8),
			($1, $2, $4, $9),
			($1, $5, $10, $6)
	`, tenantID, event1ID, mod1ID, mod2ID, event2ID,
		athleteUserIDs[0], athleteUserIDs[1], athleteUserIDs[2], athleteUserIDs[4], mod3ID)
	if err != nil {
		return fmt.Errorf("insert club registrations: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit sandbox seed tx: %w", err)
	}

	slog.Info("sandbox_seed_created", slog.String("nom_web", SandboxNomWeb))
	return nil
}

func ensureSandboxExtraCoaches(ctx context.Context, pool *pgxpool.Pool, tenantID string) error {
	var pwHash string
	for _, c := range sandboxExtraCoaches {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE LOWER(email) = LOWER($1))`, c.email).Scan(&exists); err != nil {
			return fmt.Errorf("check sandbox coach %s: %w", c.email, err)
		}
		if exists {
			continue
		}
		if pwHash == "" {
			pwHashBytes, err := bcrypt.GenerateFromPassword([]byte(SandboxPassword), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("hash sandbox password: %w", err)
			}
			pwHash = string(pwHashBytes)
		}
		tag, err := pool.Exec(ctx, `
			INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
			VALUES ($1, $2, $3, $4, $5, 'coach', $6, 'ca', FALSE, TRUE)
			ON CONFLICT DO NOTHING
		`, tenantID, c.nom, c.cognoms, c.email, pwHash, c.isTenantAdmin)
		if err != nil {
			return fmt.Errorf("insert sandbox coach %s: %w", c.email, err)
		}
		if tag.RowsAffected() > 0 {
			slog.Info("sandbox_seed_demo_user_added",
				slog.String("nom_web", SandboxNomWeb),
				slog.String("email", c.email),
				slog.Bool("is_tenant_admin", c.isTenantAdmin),
			)
		}
	}
	return nil
}

func ptrStr(s string) *string { return &s }
