package tenant

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"hercules/backend/internal/shared/storage"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrNomWebTaken       = errors.New("nom_web already taken")
	ErrEmailTaken        = errors.New("email already taken")
	ErrCoachLimitReached = errors.New("coach limit reached for this tenant")
)

type Repository interface {
	GetPublicBrandingByNomWeb(ctx context.Context, nomWeb string) (PublicBranding, error)
	GetActiveTenantByNomWeb(ctx context.Context, nomWeb string) (PublicTenantInfo, error)
	GetBrandingWithStatusByID(ctx context.Context, tenantID string) (BrandingWithStatus, error)
	ListTenants(ctx context.Context, f ListFilter) ([]TenantSummary, int, error)
	GetTenantByID(ctx context.Context, tenantID string) (TenantSummary, error)
	GetTenantSMTPData(ctx context.Context, tenantID string) (TenantSMTPData, error)
	CreateTenantWithAdmin(ctx context.Context, req CreateTenantRequest, passwordHash string) (TenantSummary, Coach, error)
	UpdateTenantBasic(ctx context.Context, tenantID string, req UpdateTenantBasicRequest) (TenantSummary, error)
	UpdateTenantStatus(ctx context.Context, tenantID string, actiu bool) (TenantSummary, error)
	UpdateTenantBranding(ctx context.Context, tenantID string, req UpdateTenantBrandingRequest) (PublicBranding, error)
	UpdateTenantLogo(ctx context.Context, tenantID, logoURL, logoKey string) error
	ListCoaches(ctx context.Context, tenantID string, f ListFilter) ([]Coach, int, int, error)
	ListActiveCoaches(ctx context.Context, tenantID string) ([]Coach, error)
	GetCoachByID(ctx context.Context, tenantID, coachID string) (Coach, error)
	CountActiveTenantAdmins(ctx context.Context, tenantID string) (int, error)
	CreateCoach(ctx context.Context, tenantID string, req CreateCoachRequest, passwordHash string) (Coach, error)
	UpdateCoach(ctx context.Context, tenantID, coachID string, req UpdateCoachRequest) (Coach, error)
	UpdateCoachStatus(ctx context.Context, tenantID, coachID string, actiu bool) (Coach, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetPublicBrandingByNomWeb(ctx context.Context, nomWeb string) (PublicBranding, error) {
	info, err := r.GetActiveTenantByNomWeb(ctx, nomWeb)
	if err != nil {
		return PublicBranding{}, err
	}
	return info.Branding, nil
}

func (r *PostgresRepository) GetActiveTenantByNomWeb(ctx context.Context, nomWeb string) (PublicTenantInfo, error) {
	var info PublicTenantInfo
	err := r.pool.QueryRow(ctx, `
		SELECT id, nom_web, nom_comercial, logo_url, color_primari, color_secundari, idioma_defecte
		FROM tenants
		WHERE nom_web = $1 AND actiu = TRUE
	`, nomWeb).Scan(
		&info.TenantID,
		&info.Branding.NomWeb,
		&info.Branding.NomComercial,
		&info.Branding.LogoURL,
		&info.Branding.ColorPrimari,
		&info.Branding.ColorSecundari,
		&info.Branding.IdiomaDefecte,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicTenantInfo{}, ErrNotFound
	}
	return info, err
}

func (r *PostgresRepository) GetBrandingWithStatusByID(ctx context.Context, tenantID string) (BrandingWithStatus, error) {
	var res BrandingWithStatus
	err := r.pool.QueryRow(ctx, `
		SELECT nom_web, nom_comercial, logo_url, color_primari, color_secundari, idioma_defecte, actiu
		FROM tenants
		WHERE id = $1
	`, tenantID).Scan(
		&res.Branding.NomWeb,
		&res.Branding.NomComercial,
		&res.Branding.LogoURL,
		&res.Branding.ColorPrimari,
		&res.Branding.ColorSecundari,
		&res.Branding.IdiomaDefecte,
		&res.Actiu,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BrandingWithStatus{}, ErrNotFound
	}
	return res, err
}

func (r *PostgresRepository) ListTenants(ctx context.Context, f ListFilter) ([]TenantSummary, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM tenants t
		WHERE ($1 = '%%' OR LOWER(t.nom_comercial) LIKE $1 OR LOWER(t.nom_web) LIKE $1)
		  AND ($2::boolean IS NULL OR t.actiu = $2)
	`, pattern, f.Actiu).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT
			t.id, t.nom_comercial, t.nom_web, t.logo_url, t.color_primari,
			t.color_secundari, t.idioma_defecte, t.actiu,
			COUNT(u.id) FILTER (WHERE u.role = 'coach' AND u.actiu = TRUE)::int AS coaches_count,
			COUNT(u.id) FILTER (WHERE u.role = 'athlete' AND u.actiu = TRUE)::int AS active_athletes_count,
			COUNT(u.id)::int AS users_count,
			t.max_active_athletes, t.max_coaches, t.max_storage_mb, t.storage_used_bytes,
			t.smtp_host, t.smtp_port, t.smtp_user, t.smtp_from,
			(t.smtp_pass_encrypted IS NOT NULL AND octet_length(t.smtp_pass_encrypted) > 0) AS smtp_pass_configured,
			t.created_at
		FROM tenants t
		LEFT JOIN users u ON u.tenant_id = t.id
		WHERE ($1 = '%%' OR LOWER(t.nom_comercial) LIKE $1 OR LOWER(t.nom_web) LIKE $1)
		  AND ($2::boolean IS NULL OR t.actiu = $2)
		GROUP BY t.id
		ORDER BY t.created_at DESC
		LIMIT $3 OFFSET $4
	`, pattern, f.Actiu, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]TenantSummary, 0)
	for rows.Next() {
		var t TenantSummary
		if err := rows.Scan(
			&t.ID, &t.NomComercial, &t.NomWeb, &t.LogoURL, &t.ColorPrimari,
			&t.ColorSecundari, &t.IdiomaDefecte, &t.Actiu,
			&t.CoachesCount, &t.ActiveAthletesCount, &t.UsersCount,
			&t.MaxActiveAthletes, &t.MaxCoaches, &t.MaxStorageMB, &t.StorageUsedBytes,
			&t.SMTPHost, &t.SMTPPort, &t.SMTPUser, &t.SMTPFrom, &t.SMTPPassConfigured,
			&t.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) GetTenantByID(ctx context.Context, tenantID string) (TenantSummary, error) {
	var t TenantSummary
	err := r.pool.QueryRow(ctx, `
		SELECT
			t.id, t.nom_comercial, t.nom_web, t.logo_url, t.color_primari,
			t.color_secundari, t.idioma_defecte, t.actiu,
			COUNT(u.id) FILTER (WHERE u.role = 'coach' AND u.actiu = TRUE)::int AS coaches_count,
			COUNT(u.id) FILTER (WHERE u.role = 'athlete' AND u.actiu = TRUE)::int AS active_athletes_count,
			COUNT(u.id)::int AS users_count,
			t.max_active_athletes, t.max_coaches, t.max_storage_mb, t.storage_used_bytes,
			t.smtp_host, t.smtp_port, t.smtp_user, t.smtp_from,
			(t.smtp_pass_encrypted IS NOT NULL AND octet_length(t.smtp_pass_encrypted) > 0) AS smtp_pass_configured,
			t.created_at
		FROM tenants t
		LEFT JOIN users u ON u.tenant_id = t.id
		WHERE t.id = $1
		GROUP BY t.id
	`, tenantID).Scan(
		&t.ID, &t.NomComercial, &t.NomWeb, &t.LogoURL, &t.ColorPrimari,
		&t.ColorSecundari, &t.IdiomaDefecte, &t.Actiu,
		&t.CoachesCount, &t.ActiveAthletesCount, &t.UsersCount,
		&t.MaxActiveAthletes, &t.MaxCoaches, &t.MaxStorageMB, &t.StorageUsedBytes,
		&t.SMTPHost, &t.SMTPPort, &t.SMTPUser, &t.SMTPFrom, &t.SMTPPassConfigured,
		&t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantSummary{}, ErrNotFound
	}
	return t, err
}

func (r *PostgresRepository) GetTenantSMTPData(ctx context.Context, tenantID string) (TenantSMTPData, error) {
	var d TenantSMTPData
	err := r.pool.QueryRow(ctx, `
		SELECT smtp_host, smtp_port, smtp_user, smtp_pass_encrypted, smtp_pass_nonce, smtp_from
		FROM tenants
		WHERE id = $1
	`, tenantID).Scan(&d.Host, &d.Port, &d.User, &d.PassEncrypted, &d.PassNonce, &d.From)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantSMTPData{}, ErrNotFound
	}
	return d, err
}

func (r *PostgresRepository) CheckStorageAvailable(ctx context.Context, tenantID string, deltaBytes int64) error {
	if deltaBytes <= 0 {
		return nil
	}
	var allowed bool
	err := r.pool.QueryRow(ctx, `
		SELECT (max_storage_mb IS NULL OR storage_used_bytes + $2 <= max_storage_mb::bigint * 1048576)
		FROM tenants
		WHERE id = $1
	`, tenantID, deltaBytes).Scan(&allowed)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !allowed {
		return storage.ErrStorageLimitExceeded
	}
	return nil
}

func (r *PostgresRepository) CheckAndReserveStorage(ctx context.Context, tenantID string, deltaBytes int64) error {
	if deltaBytes <= 0 {
		return nil
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE tenants
		SET storage_used_bytes = storage_used_bytes + $2, updated_at = now()
		WHERE id = $1
		  AND (max_storage_mb IS NULL OR storage_used_bytes + $2 <= max_storage_mb::bigint * 1048576)
	`, tenantID, deltaBytes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrStorageLimitExceeded
	}
	return nil
}

func (r *PostgresRepository) ReleaseStorage(ctx context.Context, tenantID string, bytes int64) error {
	if bytes <= 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE tenants
		SET storage_used_bytes = GREATEST(0, storage_used_bytes - $2), updated_at = now()
		WHERE id = $1
	`, tenantID, bytes)
	return err
}

func (r *PostgresRepository) CreateTenantWithAdmin(ctx context.Context, req CreateTenantRequest, passwordHash string) (TenantSummary, Coach, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantSummary{}, Coach{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	smtpPort := 587
	if req.SMTPPort != nil && *req.SMTPPort > 0 {
		smtpPort = *req.SMTPPort
	}

	var t TenantSummary
	err = tx.QueryRow(ctx, `
		INSERT INTO tenants (
			nom_comercial, nom_web, color_primari, color_secundari, idioma_defecte,
			max_active_athletes, max_coaches, max_storage_mb,
			smtp_host, smtp_port, smtp_user, smtp_pass_encrypted, smtp_pass_nonce, smtp_from
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING
			id, nom_comercial, nom_web, logo_url, color_primari, color_secundari, idioma_defecte, actiu,
			max_active_athletes, max_coaches, max_storage_mb, storage_used_bytes,
			smtp_host, smtp_port, smtp_user, smtp_from,
			(smtp_pass_encrypted IS NOT NULL AND octet_length(smtp_pass_encrypted) > 0),
			created_at
	`, req.NomComercial, req.NomWeb, req.ColorPrimari, req.ColorSecundari, req.IdiomaDefecte,
		req.MaxActiveAthletes, req.MaxCoaches, req.MaxStorageMB,
		req.SMTPHost, smtpPort, req.SMTPUser, req.SMTPPassEncrypted, req.SMTPPassNonce, req.SMTPFrom,
	).Scan(
		&t.ID, &t.NomComercial, &t.NomWeb, &t.LogoURL, &t.ColorPrimari,
		&t.ColorSecundari, &t.IdiomaDefecte, &t.Actiu,
		&t.MaxActiveAthletes, &t.MaxCoaches, &t.MaxStorageMB, &t.StorageUsedBytes,
		&t.SMTPHost, &t.SMTPPort, &t.SMTPUser, &t.SMTPFrom, &t.SMTPPassConfigured,
		&t.CreatedAt,
	)
	if err != nil {
		return TenantSummary{}, Coach{}, mapUniqueErr(err, "tenants_nom_web_key", ErrNomWebTaken)
	}

	var c Coach
	err = tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES ($1, $2, $3, $4, $5, 'coach', TRUE, $6, TRUE, TRUE)
		RETURNING id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
	`, t.ID, req.InitialAdmin.Nom, req.InitialAdmin.Cognoms, req.InitialAdmin.Email, passwordHash, req.IdiomaDefecte).Scan(
		&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt,
	)
	if err != nil {
		return TenantSummary{}, Coach{}, mapUniqueErr(err, "users_email_key", ErrEmailTaken)
	}

	if err := tx.Commit(ctx); err != nil {
		return TenantSummary{}, Coach{}, err
	}
	t.CoachesCount = 1
	t.UsersCount = 1
	return t, c, nil
}

func (r *PostgresRepository) UpdateTenantBasic(ctx context.Context, tenantID string, req UpdateTenantBasicRequest) (TenantSummary, error) {
	updatePass := len(req.SMTPPassEncrypted) > 0
	tag, err := r.pool.Exec(ctx, `
		UPDATE tenants
		SET
			nom_comercial       = COALESCE($2, nom_comercial),
			nom_web             = COALESCE($3, nom_web),
			idioma_defecte      = COALESCE($4, idioma_defecte),
			max_active_athletes = CASE WHEN $5 THEN NULL WHEN $6::int IS NOT NULL THEN $6 ELSE max_active_athletes END,
			max_coaches         = CASE WHEN $7 THEN NULL WHEN $8::int IS NOT NULL THEN $8 ELSE max_coaches END,
			max_storage_mb      = CASE WHEN $9 THEN NULL WHEN $10::int IS NOT NULL THEN $10 ELSE max_storage_mb END,
			smtp_host           = COALESCE($11, smtp_host),
			smtp_port           = COALESCE($12, smtp_port),
			smtp_user           = COALESCE($13, smtp_user),
			smtp_from           = COALESCE($14, smtp_from),
			smtp_pass_encrypted = CASE WHEN $15 THEN NULL WHEN $16 THEN $17 ELSE smtp_pass_encrypted END,
			smtp_pass_nonce     = CASE WHEN $15 THEN NULL WHEN $16 THEN $18 ELSE smtp_pass_nonce END,
			updated_at          = now()
		WHERE id = $1
	`, tenantID, req.NomComercial, req.NomWeb, req.IdiomaDefecte,
		req.ClearMaxActiveAthletes, req.MaxActiveAthletes,
		req.ClearMaxCoaches, req.MaxCoaches,
		req.ClearMaxStorageMB, req.MaxStorageMB,
		req.SMTPHost, req.SMTPPort, req.SMTPUser, req.SMTPFrom,
		req.ClearSMTPPass, updatePass, req.SMTPPassEncrypted, req.SMTPPassNonce,
	)
	if err != nil {
		return TenantSummary{}, mapUniqueErr(err, "tenants_nom_web_key", ErrNomWebTaken)
	}
	if tag.RowsAffected() == 0 {
		return TenantSummary{}, ErrNotFound
	}
	return r.GetTenantByID(ctx, tenantID)
}

func (r *PostgresRepository) UpdateTenantStatus(ctx context.Context, tenantID string, actiu bool) (TenantSummary, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE tenants
		SET actiu = $2, updated_at = now()
		WHERE id = $1
	`, tenantID, actiu)
	if err != nil {
		return TenantSummary{}, err
	}
	if tag.RowsAffected() == 0 {
		return TenantSummary{}, ErrNotFound
	}
	return r.GetTenantByID(ctx, tenantID)
}

func (r *PostgresRepository) UpdateTenantBranding(ctx context.Context, tenantID string, req UpdateTenantBrandingRequest) (PublicBranding, error) {
	var b PublicBranding
	err := r.pool.QueryRow(ctx, `
		UPDATE tenants
		SET
			nom_comercial   = $2,
			color_primari   = $3,
			color_secundari = $4,
			idioma_defecte  = $5,
			logo_url        = CASE WHEN $6 THEN NULL ELSE logo_url END,
			logo_r2_key     = CASE WHEN $6 THEN '' ELSE logo_r2_key END,
			updated_at      = now()
		WHERE id = $1
		RETURNING nom_web, nom_comercial, logo_url, color_primari, color_secundari, idioma_defecte
	`, tenantID, req.NomComercial, req.ColorPrimari, req.ColorSecundari, req.IdiomaDefecte, req.RemoveLogo).Scan(
		&b.NomWeb, &b.NomComercial, &b.LogoURL, &b.ColorPrimari, &b.ColorSecundari, &b.IdiomaDefecte,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicBranding{}, ErrNotFound
	}
	return b, err
}

func (r *PostgresRepository) UpdateTenantLogo(ctx context.Context, tenantID, logoURL, logoKey string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE tenants
		SET logo_url = $2, logo_r2_key = $3, updated_at = now()
		WHERE id = $1
	`, tenantID, logoURL, logoKey)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListCoaches(ctx context.Context, tenantID string, f ListFilter) ([]Coach, int, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"

	var total, activeAdmins int
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (
				WHERE ($2 = '%%' OR LOWER(nom) LIKE $2 OR LOWER(cognoms) LIKE $2 OR LOWER(email) LIKE $2)
				  AND ($3::boolean IS NULL OR actiu = $3)
			)::int AS total,
			COUNT(*) FILTER (WHERE is_tenant_admin = TRUE AND actiu = TRUE)::int AS active_admins
		FROM users
		WHERE tenant_id = $1 AND role = 'coach'
	`, tenantID, pattern, f.Actiu).Scan(&total, &activeAdmins)
	if err != nil {
		return nil, 0, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
		FROM users
		WHERE tenant_id = $1
		  AND role = 'coach'
		  AND ($2 = '%%' OR LOWER(nom) LIKE $2 OR LOWER(cognoms) LIKE $2 OR LOWER(email) LIKE $2)
		  AND ($3::boolean IS NULL OR actiu = $3)
		ORDER BY is_tenant_admin DESC, created_at DESC
		LIMIT $4 OFFSET $5
	`, tenantID, pattern, f.Actiu, f.PageSize, offset)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	items := make([]Coach, 0)
	for rows.Next() {
		var c Coach
		if err := rows.Scan(&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt); err != nil {
			return nil, 0, 0, err
		}
		items = append(items, c)
	}
	return items, total, activeAdmins, rows.Err()
}

func (r *PostgresRepository) GetCoachByID(ctx context.Context, tenantID, coachID string) (Coach, error) {
	var c Coach
	err := r.pool.QueryRow(ctx, `
		SELECT id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
		FROM users
		WHERE id = $1 AND tenant_id = $2 AND role = 'coach'
	`, coachID, tenantID).Scan(&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Coach{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) CountActiveTenantAdmins(ctx context.Context, tenantID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM users
		WHERE tenant_id = $1 AND role = 'coach' AND is_tenant_admin = TRUE AND actiu = TRUE
	`, tenantID).Scan(&n)
	return n, err
}

func (r *PostgresRepository) CreateCoach(ctx context.Context, tenantID string, req CreateCoachRequest, passwordHash string) (Coach, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Coach{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var maxCoaches *int
	err = tx.QueryRow(ctx, `SELECT max_coaches FROM tenants WHERE id = $1 FOR UPDATE`, tenantID).Scan(&maxCoaches)
	if errors.Is(err, pgx.ErrNoRows) {
		return Coach{}, ErrNotFound
	}
	if err != nil {
		return Coach{}, err
	}
	if maxCoaches != nil {
		var activeCoaches int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM users WHERE tenant_id = $1 AND role = 'coach' AND actiu = TRUE
		`, tenantID).Scan(&activeCoaches); err != nil {
			return Coach{}, err
		}
		if activeCoaches >= *maxCoaches {
			return Coach{}, ErrCoachLimitReached
		}
	}

	var c Coach
	err = tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES ($1, $2, $3, $4, $5, 'coach', $6, $7, TRUE, TRUE)
		RETURNING id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
	`, tenantID, req.Nom, req.Cognoms, req.Email, passwordHash, req.IsTenantAdmin, req.Idioma).Scan(
		&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt,
	)
	if err != nil {
		return Coach{}, mapUniqueErr(err, "users_email_key", ErrEmailTaken)
	}
	if err := tx.Commit(ctx); err != nil {
		return Coach{}, err
	}
	return c, nil
}

func (r *PostgresRepository) UpdateCoach(ctx context.Context, tenantID, coachID string, req UpdateCoachRequest) (Coach, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Coach{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if req.IsTenantAdmin != nil && !*req.IsTenantAdmin {
		// Bloquejar el tenant per evitar TOCTOU deixant el club sense cap admin actiu.
		if _, err := tx.Exec(ctx, `SELECT id FROM tenants WHERE id = $1 FOR UPDATE`, tenantID); err != nil {
			return Coach{}, err
		}
		var curAdmin, curActiu bool
		err := tx.QueryRow(ctx, `
			SELECT is_tenant_admin, actiu FROM users WHERE id = $1 AND tenant_id = $2 AND role = 'coach' FOR UPDATE
		`, coachID, tenantID).Scan(&curAdmin, &curActiu)
		if errors.Is(err, pgx.ErrNoRows) {
			return Coach{}, ErrNotFound
		}
		if err != nil {
			return Coach{}, err
		}
		if curAdmin && curActiu {
			var activeAdmins int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*)::int FROM users WHERE tenant_id = $1 AND role = 'coach' AND is_tenant_admin = TRUE AND actiu = TRUE
			`, tenantID).Scan(&activeAdmins); err != nil {
				return Coach{}, err
			}
			if activeAdmins <= 1 {
				return Coach{}, ErrLastTenantAdmin
			}
		}
	}

	var c Coach
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET
			nom             = COALESCE($3, nom),
			cognoms         = COALESCE($4, cognoms),
			idioma          = COALESCE($5, idioma),
			is_tenant_admin = COALESCE($6, is_tenant_admin),
			updated_at      = now()
		WHERE id = $1 AND tenant_id = $2 AND role = 'coach'
		RETURNING id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
	`, coachID, tenantID, req.Nom, req.Cognoms, req.Idioma, req.IsTenantAdmin).Scan(
		&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Coach{}, ErrNotFound
	}
	if err != nil {
		return Coach{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Coach{}, err
	}
	return c, nil
}

func (r *PostgresRepository) UpdateCoachStatus(ctx context.Context, tenantID, coachID string, actiu bool) (Coach, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Coach{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if !actiu {
		if _, err := tx.Exec(ctx, `SELECT id FROM tenants WHERE id = $1 FOR UPDATE`, tenantID); err != nil {
			return Coach{}, err
		}
		var curAdmin, curActiu bool
		err := tx.QueryRow(ctx, `
			SELECT is_tenant_admin, actiu FROM users WHERE id = $1 AND tenant_id = $2 AND role = 'coach' FOR UPDATE
		`, coachID, tenantID).Scan(&curAdmin, &curActiu)
		if errors.Is(err, pgx.ErrNoRows) {
			return Coach{}, ErrNotFound
		}
		if err != nil {
			return Coach{}, err
		}
		if curAdmin && curActiu {
			var activeAdmins int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*)::int FROM users WHERE tenant_id = $1 AND role = 'coach' AND is_tenant_admin = TRUE AND actiu = TRUE
			`, tenantID).Scan(&activeAdmins); err != nil {
				return Coach{}, err
			}
			if activeAdmins <= 1 {
				return Coach{}, ErrLastTenantAdmin
			}
		}
	} else {
		// En reactivar un coach inactiu, verificar el límit max_coaches del tenant.
		var maxCoaches *int
		if err := tx.QueryRow(ctx, `SELECT max_coaches FROM tenants WHERE id = $1 FOR UPDATE`, tenantID).Scan(&maxCoaches); err != nil {
			return Coach{}, err
		}
		var curActiu bool
		err := tx.QueryRow(ctx, `
			SELECT actiu FROM users WHERE id = $1 AND tenant_id = $2 AND role = 'coach' FOR UPDATE
		`, coachID, tenantID).Scan(&curActiu)
		if errors.Is(err, pgx.ErrNoRows) {
			return Coach{}, ErrNotFound
		}
		if err != nil {
			return Coach{}, err
		}
		if !curActiu && maxCoaches != nil {
			var activeCoaches int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*)::int FROM users WHERE tenant_id = $1 AND role = 'coach' AND actiu = TRUE
			`, tenantID).Scan(&activeCoaches); err != nil {
				return Coach{}, err
			}
			if activeCoaches >= *maxCoaches {
				return Coach{}, ErrCoachLimitReached
			}
		}
	}

	var c Coach
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET actiu = $3, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND role = 'coach'
		RETURNING id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
	`, coachID, tenantID, actiu).Scan(
		&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Coach{}, ErrNotFound
	}
	if err != nil {
		return Coach{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Coach{}, err
	}
	return c, nil
}

func (r *PostgresRepository) ListActiveCoaches(ctx context.Context, tenantID string) ([]Coach, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, nom, cognoms, email, idioma, is_tenant_admin, actiu, created_at
		FROM users
		WHERE tenant_id = $1 AND role = 'coach' AND actiu = TRUE
		ORDER BY nom ASC, cognoms ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	coaches := make([]Coach, 0)
	for rows.Next() {
		var c Coach
		if err := rows.Scan(&c.ID, &c.Nom, &c.Cognoms, &c.Email, &c.Idioma, &c.IsTenantAdmin, &c.Actiu, &c.CreatedAt); err != nil {
			return nil, err
		}
		coaches = append(coaches, c)
	}
	return coaches, rows.Err()
}

func mapUniqueErr(err error, constraint string, target error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if constraint == "" || strings.Contains(pgErr.ConstraintName, constraint) {
			return target
		}
		return fmt.Errorf("%w: %s", target, pgErr.ConstraintName)
	}
	return err
}
