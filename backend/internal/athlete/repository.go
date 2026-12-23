package athlete

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrEmailTaken          = errors.New("email already taken")
	ErrAthleteLimitReached = errors.New("active athlete limit reached for this tenant")
)

type Repository interface {
	ListAthletes(ctx context.Context, tenantID string, f ListFilter) ([]AthleteRecord, int, error)
	GetAthleteByID(ctx context.Context, tenantID, athleteID string) (AthleteRecord, error)
	GetAthleteByUserID(ctx context.Context, tenantID, userID string) (AthleteRecord, error)
	ListActiveAthletes(ctx context.Context, tenantID string, coachID *string) ([]AthleteRecord, error)
	GetCoachIDsByAthleteIDs(ctx context.Context, tenantID string, athleteIDs []string) (map[string]string, error)
	CreateAthlete(ctx context.Context, params CreateAthleteParams) (AthleteRecord, error)
	UpdateAthletePersonal(ctx context.Context, tenantID, athleteID string, params UpdatePersonalParams) (AthleteRecord, error)
	ReassignCoach(ctx context.Context, tenantID, athleteID, newCoachID, changedByUserID, observacions string) (AthleteRecord, error)
	UpdateAthleteStatus(ctx context.Context, tenantID, athleteID string, actiu bool, motiu *string, observacions, changedByUserID string, recordHistory bool) (AthleteRecord, error)
	ListStatusHistory(ctx context.Context, tenantID, athleteID string) ([]AthleteStatusHistoryItem, error)
	UpdateAthleteBilling(ctx context.Context, tenantID, athleteID string, params UpdateBillingParams) (AthleteRecord, error)
	UpdateAthleteSelfFiscal(ctx context.Context, tenantID, athleteID string, fiscal AthleteFiscalData) (AthleteRecord, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const athleteSelectSQL = `
	SELECT
		a.id,
		a.user_id,
		a.tenant_id,
		u.nom,
		u.cognoms,
		u.email,
		CASE WHEN a.data_naixement IS NULL THEN NULL ELSE TO_CHAR(a.data_naixement, 'YYYY-MM-DD') END,
		u.idioma,
		a.coach_id,
		TRIM(cu.nom || CASE WHEN cu.cognoms <> '' THEN ' ' || cu.cognoms ELSE '' END),
		a.notes_entrenador,
		COALESCE(bc.nom_fiscal, ''),
		COALESCE(bc.tipus_id_fiscal, 'NIF'),
		COALESCE(bc.nif_cif, ''),
		COALESCE(bc.adreca, ''),
		COALESCE(bc.cp, ''),
		COALESCE(bc.poblacio, ''),
		COALESCE(bc.provincia, ''),
		COALESCE(bc.pais, 'ES'),
		COALESCE(bc.telefon, ''),
		COALESCE(bc.forma_pagament, 'transferencia'),
		bc.iban,
		a.article_quota_id,
		a.pausat_facturacio,
		a.pausat_facturacio_at,
		a.pausat_facturacio_by,
		CASE WHEN pu.id IS NULL THEN NULL ELSE TRIM(pu.nom || CASE WHEN pu.cognoms <> '' THEN ' ' || pu.cognoms ELSE '' END) END,
		a.actiu,
		a.created_at,
		a.updated_at
	FROM athletes a
	JOIN users u ON u.id = a.user_id
	JOIN users cu ON cu.id = a.coach_id
	LEFT JOIN users pu ON pu.id = a.pausat_facturacio_by
	LEFT JOIN billing_clients bc ON bc.athlete_id = a.id AND bc.tenant_id = a.tenant_id
`

func scanAthleteRecord(row pgx.Row) (AthleteRecord, error) {
	var rec AthleteRecord
	err := row.Scan(
		&rec.ID,
		&rec.UserID,
		&rec.TenantID,
		&rec.Nom,
		&rec.Cognoms,
		&rec.Email,
		&rec.DataNaixement,
		&rec.Idioma,
		&rec.CoachID,
		&rec.CoachNom,
		&rec.NotesEntrenador,
		&rec.NomFiscal,
		&rec.TipusIDFiscal,
		&rec.NIFCIF,
		&rec.Adreca,
		&rec.CP,
		&rec.Poblacio,
		&rec.Provincia,
		&rec.Pais,
		&rec.Telefon,
		&rec.FormaPagament,
		&rec.IBAN,
		&rec.ArticleQuotaID,
		&rec.PausatFacturacio,
		&rec.PausatFacturacioAt,
		&rec.PausatFacturacioBy,
		&rec.PausatFacturacioByNom,
		&rec.Actiu,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	)
	return rec, err
}

func (r *PostgresRepository) ListAthletes(ctx context.Context, tenantID string, f ListFilter) ([]AthleteRecord, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM athletes a
		JOIN users u ON u.id = a.user_id
		WHERE a.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(u.nom) LIKE $2 OR LOWER(u.cognoms) LIKE $2 OR LOWER(u.nom || ' ' || u.cognoms) LIKE $2 OR LOWER(u.email) LIKE $2)
		  AND ($3::boolean IS NULL OR a.actiu = $3)
		  AND ($4::uuid IS NULL OR a.coach_id = $4)
	`, tenantID, pattern, f.Actiu, f.CoachID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, athleteSelectSQL+`
		WHERE a.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(u.nom) LIKE $2 OR LOWER(u.cognoms) LIKE $2 OR LOWER(u.nom || ' ' || u.cognoms) LIKE $2 OR LOWER(u.email) LIKE $2)
		  AND ($3::boolean IS NULL OR a.actiu = $3)
		  AND ($4::uuid IS NULL OR a.coach_id = $4)
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $5 OFFSET $6
	`, tenantID, pattern, f.Actiu, f.CoachID, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]AthleteRecord, 0)
	for rows.Next() {
		rec, err := scanAthleteRecord(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, rec)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) GetAthleteByID(ctx context.Context, tenantID, athleteID string) (AthleteRecord, error) {
	rec, err := scanAthleteRecord(r.pool.QueryRow(ctx, athleteSelectSQL+`
		WHERE a.tenant_id = $1 AND a.id = $2
	`, tenantID, athleteID))
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) GetAthleteByUserID(ctx context.Context, tenantID, userID string) (AthleteRecord, error) {
	rec, err := scanAthleteRecord(r.pool.QueryRow(ctx, athleteSelectSQL+`
		WHERE a.tenant_id = $1 AND a.user_id = $2
	`, tenantID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) ListActiveAthletes(ctx context.Context, tenantID string, coachID *string) ([]AthleteRecord, error) {
	query := athleteSelectSQL + ` WHERE a.tenant_id = $1 AND a.actiu = TRUE`
	args := []any{tenantID}
	if coachID != nil && strings.TrimSpace(*coachID) != "" {
		query += ` AND a.coach_id = $2`
		args = append(args, strings.TrimSpace(*coachID))
	}
	query += ` ORDER BY LOWER(u.nom), LOWER(u.cognoms), LOWER(u.email)`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]AthleteRecord, 0)
	for rows.Next() {
		rec, err := scanAthleteRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, rec)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) CreateAthlete(ctx context.Context, params CreateAthleteParams) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var maxActive *int
	err = tx.QueryRow(ctx, `SELECT max_active_athletes FROM tenants WHERE id = $1 FOR UPDATE`, params.TenantID).Scan(&maxActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	if err != nil {
		return AthleteRecord{}, err
	}
	if maxActive != nil {
		var activeCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*)::int FROM athletes WHERE tenant_id = $1 AND actiu = TRUE`, params.TenantID).Scan(&activeCount); err != nil {
			return AthleteRecord{}, err
		}
		if activeCount >= *maxActive {
			return AthleteRecord{}, ErrAthleteLimitReached
		}
	}

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES ($1, $2, $3, $4, $5, 'athlete', FALSE, $6, TRUE, TRUE)
		RETURNING id
	`, params.TenantID, params.Nom, params.Cognoms, params.Email, params.PasswordHash, params.Idioma).Scan(&userID)
	if err != nil {
		if isUniqueViolation(err) {
			return AthleteRecord{}, ErrEmailTaken
		}
		return AthleteRecord{}, fmt.Errorf("insert athlete user: %w", err)
	}

	nomFiscal := strings.TrimSpace(params.Nom + " " + params.Cognoms)
	var athleteID string
	err = tx.QueryRow(ctx, `
		INSERT INTO athletes (tenant_id, user_id, coach_id, data_naixement, notes_entrenador, actiu)
		VALUES ($1, $2, $3, $4::date, $5, TRUE)
		RETURNING id
	`, params.TenantID, userID, params.CoachID, params.DataNaixement, params.NotesEntrenador).Scan(&athleteID)
	if err != nil {
		return AthleteRecord{}, fmt.Errorf("insert athlete: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO billing_clients (tenant_id, athlete_id, nom_fiscal, email, pais, forma_pagament, actiu)
		VALUES ($1, $2, $3, $4, 'ES', 'transferencia', TRUE)
	`, params.TenantID, athleteID, nomFiscal, params.Email)
	if err != nil {
		return AthleteRecord{}, fmt.Errorf("insert initial billing client: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO athlete_status_history (tenant_id, athlete_id, accio, motiu, observacions, changed_by_user_id)
		VALUES ($1, $2, 'activated', NULL, '', $3)
	`, params.TenantID, athleteID, params.CreatedByUserID)
	if err != nil {
		return AthleteRecord{}, fmt.Errorf("insert initial athlete history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, params.TenantID, athleteID)
}

func (r *PostgresRepository) UpdateAthletePersonal(ctx context.Context, tenantID, athleteID string, params UpdatePersonalParams) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE athletes
		SET data_naixement = $3::date,
		    notes_entrenador = $4,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
		RETURNING user_id
	`, tenantID, athleteID, params.DataNaixement, params.NotesEntrenador).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	if err != nil {
		return AthleteRecord{}, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET nom = $3,
		    cognoms = $4,
		    idioma = $5,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, userID, params.Nom, params.Cognoms, params.Idioma)
	if err != nil {
		return AthleteRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, tenantID, athleteID)
}

func (r *PostgresRepository) ReassignCoach(ctx context.Context, tenantID, athleteID, newCoachID, changedByUserID, observacions string) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE athletes
		SET coach_id = $3,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, athleteID, newCoachID)
	if err != nil {
		return AthleteRecord{}, err
	}
	if tag.RowsAffected() == 0 {
		return AthleteRecord{}, ErrNotFound
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO athlete_status_history (tenant_id, athlete_id, accio, motiu, observacions, changed_by_user_id)
		VALUES ($1, $2, 'coach_reassigned', NULL, $3, $4)
	`, tenantID, athleteID, observacions, changedByUserID)
	if err != nil {
		return AthleteRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, tenantID, athleteID)
}

func (r *PostgresRepository) UpdateAthleteStatus(ctx context.Context, tenantID, athleteID string, actiu bool, motiu *string, observacions, changedByUserID string, recordHistory bool) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if actiu {
		var maxActive *int
		err = tx.QueryRow(ctx, `SELECT max_active_athletes FROM tenants WHERE id = $1 FOR UPDATE`, tenantID).Scan(&maxActive)
		if errors.Is(err, pgx.ErrNoRows) {
			return AthleteRecord{}, ErrNotFound
		}
		if err != nil {
			return AthleteRecord{}, err
		}
		var curActiu bool
		err = tx.QueryRow(ctx, `SELECT actiu FROM athletes WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, athleteID).Scan(&curActiu)
		if errors.Is(err, pgx.ErrNoRows) {
			return AthleteRecord{}, ErrNotFound
		}
		if err != nil {
			return AthleteRecord{}, err
		}
		if !curActiu && maxActive != nil {
			var activeCount int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*)::int FROM athletes WHERE tenant_id = $1 AND actiu = TRUE`, tenantID).Scan(&activeCount); err != nil {
				return AthleteRecord{}, err
			}
			if activeCount >= *maxActive {
				return AthleteRecord{}, ErrAthleteLimitReached
			}
		}
	}

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE athletes
		SET actiu = $3,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
		RETURNING user_id
	`, tenantID, athleteID, actiu).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	if err != nil {
		return AthleteRecord{}, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET actiu = $3,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, userID, actiu)
	if err != nil {
		return AthleteRecord{}, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE billing_clients
		SET actiu = $3,
		    updated_at = now()
		WHERE tenant_id = $1 AND athlete_id = $2
	`, tenantID, athleteID, actiu)
	if err != nil {
		return AthleteRecord{}, err
	}

	if recordHistory {
		action := ActionActivated
		var reason *string
		if !actiu {
			action = ActionDeactivated
			reason = motiu
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO athlete_status_history (tenant_id, athlete_id, accio, motiu, observacions, changed_by_user_id)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, tenantID, athleteID, action, reason, observacions, changedByUserID)
		if err != nil {
			return AthleteRecord{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, tenantID, athleteID)
}

func (r *PostgresRepository) ListStatusHistory(ctx context.Context, tenantID, athleteID string) ([]AthleteStatusHistoryItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			h.id,
			h.athlete_id,
			h.accio,
			h.motiu,
			h.observacions,
			h.changed_by_user_id,
			TRIM(cb.nom || CASE WHEN cb.cognoms <> '' THEN ' ' || cb.cognoms ELSE '' END),
			h.created_at
		FROM athlete_status_history h
		JOIN users cb ON cb.id = h.changed_by_user_id
		WHERE h.tenant_id = $1 AND h.athlete_id = $2
		ORDER BY h.created_at DESC, h.id DESC
	`, tenantID, athleteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]AthleteStatusHistoryItem, 0)
	for rows.Next() {
		var item AthleteStatusHistoryItem
		if err := rows.Scan(
			&item.ID,
			&item.AthleteID,
			&item.Accio,
			&item.Motiu,
			&item.Observacions,
			&item.ChangedByUserID,
			&item.ChangedByNom,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) UpdateAthleteBilling(ctx context.Context, tenantID, athleteID string, params UpdateBillingParams) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userEmail string
	var actiu bool
	err = tx.QueryRow(ctx, `
		UPDATE athletes a
		SET article_quota_id = $3,
		    pausat_facturacio = $4,
		    pausat_facturacio_at = $5,
		    pausat_facturacio_by = $6,
		    updated_at = now()
		FROM users u
		WHERE a.tenant_id = $1 AND a.id = $2 AND u.id = a.user_id
		RETURNING u.email, a.actiu
	`,
		tenantID,
		athleteID,
		params.ArticleQuotaID,
		params.PausatFacturacio,
		params.PausatFacturacioAt,
		params.PausatFacturacioBy,
	).Scan(&userEmail, &actiu)
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	if err != nil {
		return AthleteRecord{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO billing_clients (
			tenant_id, athlete_id, nom_fiscal, tipus_id_fiscal, nif_cif,
			adreca, cp, poblacio, provincia, pais, email, telefon,
			forma_pagament, iban, actiu, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, now())
		ON CONFLICT (tenant_id, athlete_id) WHERE athlete_id IS NOT NULL
		DO UPDATE SET
			nom_fiscal = EXCLUDED.nom_fiscal,
			tipus_id_fiscal = EXCLUDED.tipus_id_fiscal,
			nif_cif = EXCLUDED.nif_cif,
			adreca = EXCLUDED.adreca,
			cp = EXCLUDED.cp,
			poblacio = EXCLUDED.poblacio,
			provincia = EXCLUDED.provincia,
			pais = EXCLUDED.pais,
			email = EXCLUDED.email,
			telefon = EXCLUDED.telefon,
			forma_pagament = EXCLUDED.forma_pagament,
			iban = EXCLUDED.iban,
			updated_at = now()
	`,
		tenantID,
		athleteID,
		params.Fiscal.NomFiscal,
		params.Fiscal.TipusIDFiscal,
		params.Fiscal.NIFCIF,
		params.Fiscal.Adreca,
		params.Fiscal.CP,
		params.Fiscal.Poblacio,
		params.Fiscal.Provincia,
		params.Fiscal.Pais,
		userEmail,
		params.Fiscal.Telefon,
		params.FormaPagament,
		params.IBAN,
		actiu,
	)
	if err != nil {
		return AthleteRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, tenantID, athleteID)
}

func (r *PostgresRepository) UpdateAthleteSelfFiscal(ctx context.Context, tenantID, athleteID string, fiscal AthleteFiscalData) (AthleteRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AthleteRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userEmail string
	var actiu bool
	err = tx.QueryRow(ctx, `
		UPDATE athletes a
		SET updated_at = now()
		FROM users u
		WHERE a.tenant_id = $1 AND a.id = $2 AND u.id = a.user_id
		RETURNING u.email, a.actiu
	`, tenantID, athleteID).Scan(&userEmail, &actiu)
	if errors.Is(err, pgx.ErrNoRows) {
		return AthleteRecord{}, ErrNotFound
	}
	if err != nil {
		return AthleteRecord{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO billing_clients (
			tenant_id, athlete_id, nom_fiscal, tipus_id_fiscal, nif_cif,
			adreca, cp, poblacio, provincia, pais, email, telefon,
			forma_pagament, actiu, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'transferencia', $13, now())
		ON CONFLICT (tenant_id, athlete_id) WHERE athlete_id IS NOT NULL
		DO UPDATE SET
			nom_fiscal = EXCLUDED.nom_fiscal,
			tipus_id_fiscal = EXCLUDED.tipus_id_fiscal,
			nif_cif = EXCLUDED.nif_cif,
			adreca = EXCLUDED.adreca,
			cp = EXCLUDED.cp,
			poblacio = EXCLUDED.poblacio,
			provincia = EXCLUDED.provincia,
			pais = EXCLUDED.pais,
			email = EXCLUDED.email,
			telefon = EXCLUDED.telefon,
			updated_at = now()
	`,
		tenantID,
		athleteID,
		fiscal.NomFiscal,
		fiscal.TipusIDFiscal,
		fiscal.NIFCIF,
		fiscal.Adreca,
		fiscal.CP,
		fiscal.Poblacio,
		fiscal.Provincia,
		fiscal.Pais,
		userEmail,
		fiscal.Telefon,
		actiu,
	)
	if err != nil {
		return AthleteRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AthleteRecord{}, err
	}
	return r.GetAthleteByID(ctx, tenantID, athleteID)
}

func (r *PostgresRepository) GetCoachIDsByAthleteIDs(ctx context.Context, tenantID string, athleteIDs []string) (map[string]string, error) {
	out := make(map[string]string, len(athleteIDs))
	if len(athleteIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, coach_id
		FROM athletes
		WHERE tenant_id = $1 AND id = ANY($2::uuid[])
	`, tenantID, athleteIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, coachID string
		if err := rows.Scan(&id, &coachID); err != nil {
			return nil, err
		}
		out[id] = coachID
	}
	return out, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
