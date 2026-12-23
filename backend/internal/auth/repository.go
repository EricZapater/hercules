package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"hercules/backend/internal/shared/authctx"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already taken")
)

type Repository interface {
	CountPlatformAdmins(ctx context.Context) (int, error)
	CreatePlatformAdmin(ctx context.Context, email, passwordHash string) error
	GetUserByEmail(ctx context.Context, email string) (UserRecord, error)
	GetUserByID(ctx context.Context, userID string) (UserRecord, error)
	GetUserAuthStatus(ctx context.Context, userID string) (authctx.UserStatus, error)
	GetUserByIDInTenant(ctx context.Context, tenantID, userID string) (UserRecord, error)
	GetPendingEmail(ctx context.Context, userID string, now time.Time) (*string, error)
	EmailExistsForOther(ctx context.Context, email, excludeUserID string) (bool, error)
	UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (UserRecord, error)
	UpdatePassword(ctx context.Context, userID, newPasswordHash string) error

	StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (RefreshTokenRecord, error)
	ConsumeRefreshToken(ctx context.Context, tokenHash string, now time.Time) (userID string, reused bool, err error)
	RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID string, now time.Time) error

	StorePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	GetPasswordResetToken(ctx context.Context, tokenHash string) (PasswordResetTokenRecord, error)
	MarkPasswordResetTokenUsed(ctx context.Context, tokenHash string, now time.Time) error
	CompletePasswordReset(ctx context.Context, tokenHash, newPasswordHash string, now time.Time) (string, error)

	StoreEmailChangeToken(ctx context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error
	GetEmailChangeToken(ctx context.Context, tokenHash string) (EmailChangeTokenRecord, error)
	CompleteEmailChange(ctx context.Context, tokenHash, userID, newEmail string, now time.Time) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CountPlatformAdmins(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM users WHERE role = 'platform_admin'`).Scan(&n)
	return n, err
}

func (r *PostgresRepository) CreatePlatformAdmin(ctx context.Context, email, passwordHash string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu)
		VALUES (NULL, 'Platform', 'Admin', $1, $2, 'platform_admin', FALSE, 'ca', FALSE, TRUE)
		ON CONFLICT (email) DO NOTHING
	`, email, passwordHash)
	return err
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (UserRecord, error) {
	return r.scanUser(r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu, created_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`, email))
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, userID string) (UserRecord, error) {
	return r.scanUser(r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu, created_at
		FROM users
		WHERE id = $1
	`, userID))
}

func (r *PostgresRepository) GetUserAuthStatus(ctx context.Context, userID string) (authctx.UserStatus, error) {
	var st authctx.UserStatus
	err := r.pool.QueryRow(ctx, `
		SELECT u.actiu, COALESCE(t.actiu, TRUE), u.role, u.is_tenant_admin, u.tenant_id, u.must_change_password
		FROM users u
		LEFT JOIN tenants t ON t.id = u.tenant_id
		WHERE u.id = $1
	`, userID).Scan(&st.Active, &st.TenantActive, &st.Role, &st.IsTenantAdmin, &st.TenantID, &st.MustChangePassword)
	if errors.Is(err, pgx.ErrNoRows) {
		return authctx.UserStatus{}, ErrNotFound
	}
	return st, err
}

func (r *PostgresRepository) GetUserByIDInTenant(ctx context.Context, tenantID, userID string) (UserRecord, error) {
	return r.scanUser(r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu, created_at
		FROM users
		WHERE id = $1 AND tenant_id = $2
	`, userID, tenantID))
}

func (r *PostgresRepository) GetPendingEmail(ctx context.Context, userID string, now time.Time) (*string, error) {
	var email string
	err := r.pool.QueryRow(ctx, `
		SELECT new_email
		FROM email_change_tokens
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > $2
		ORDER BY created_at DESC
		LIMIT 1
	`, userID, now).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &email, nil
}

func (r *PostgresRepository) EmailExistsForOther(ctx context.Context, email, excludeUserID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE LOWER(email) = LOWER($1) AND id <> $2)
	`, email, excludeUserID).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (UserRecord, error) {
	return r.scanUser(r.pool.QueryRow(ctx, `
		UPDATE users
		SET nom = $2, cognoms = $3, idioma = $4, updated_at = now()
		WHERE id = $1
		RETURNING id, tenant_id, nom, cognoms, email, password_hash, role, is_tenant_admin, idioma, must_change_password, actiu, created_at
	`, userID, req.Nom, req.Cognoms, req.Idioma))
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, userID, newPasswordHash string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, must_change_password = FALSE, updated_at = now()
		WHERE id = $1
	`, userID, newPasswordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

func (r *PostgresRepository) GetRefreshToken(ctx context.Context, tokenHash string) (RefreshTokenRecord, error) {
	var rec RefreshTokenRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&rec.ID, &rec.UserID, &rec.TokenHash, &rec.ExpiresAt, &rec.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return RefreshTokenRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) ConsumeRefreshToken(ctx context.Context, tokenHash string, now time.Time) (string, bool, error) {
	var userID string
	err := r.pool.QueryRow(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2
		RETURNING user_id
	`, tokenHash, now).Scan(&userID)
	if err == nil {
		return userID, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, err
	}

	var existingUserID string
	var revokedAt *time.Time
	err = r.pool.QueryRow(ctx, `
		SELECT user_id, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&existingUserID, &revokedAt)
	if err == nil && revokedAt != nil {
		return existingUserID, true, ErrNotFound
	}
	return "", false, ErrNotFound
}

func (r *PostgresRepository) RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash, now)
	return err
}

func (r *PostgresRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID string, now time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID, now)
	return err
}

func (r *PostgresRepository) StorePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

func (r *PostgresRepository) GetPasswordResetToken(ctx context.Context, tokenHash string) (PasswordResetTokenRecord, error) {
	var rec PasswordResetTokenRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, used_at
		FROM password_reset_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&rec.ID, &rec.UserID, &rec.TokenHash, &rec.ExpiresAt, &rec.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return PasswordResetTokenRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) MarkPasswordResetTokenUsed(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL
	`, tokenHash, now)
	return err
}

func (r *PostgresRepository) CompletePasswordReset(ctx context.Context, tokenHash, newPasswordHash string, now time.Time) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2
		RETURNING user_id
	`, tokenHash, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidToken
	}
	if err != nil {
		return "", err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, must_change_password = FALSE, updated_at = $3
		WHERE id = $1
	`, userID, newPasswordHash, now)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "", ErrNotFound
	}

	if _, err := tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID, now); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return userID, nil
}

func (r *PostgresRepository) StoreEmailChangeToken(ctx context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO email_change_tokens (user_id, new_email, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)
	`, userID, newEmail, tokenHash, expiresAt)
	return err
}

func (r *PostgresRepository) GetEmailChangeToken(ctx context.Context, tokenHash string) (EmailChangeTokenRecord, error) {
	var rec EmailChangeTokenRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, new_email, token_hash, expires_at, used_at
		FROM email_change_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&rec.ID, &rec.UserID, &rec.NewEmail, &rec.TokenHash, &rec.ExpiresAt, &rec.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return EmailChangeTokenRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) CompleteEmailChange(ctx context.Context, tokenHash, userID, newEmail string, now time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE email_change_tokens
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2
	`, tokenHash, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidToken
	}

	_, err = tx.Exec(ctx, `
		UPDATE users SET email = $2, updated_at = $3 WHERE id = $1
	`, userID, newEmail, now)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "email") {
			return ErrEmailTaken
		}
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) scanUser(row pgx.Row) (UserRecord, error) {
	var u UserRecord
	err := row.Scan(
		&u.ID, &u.TenantID, &u.Nom, &u.Cognoms, &u.Email, &u.PasswordHash,
		&u.Role, &u.IsTenantAdmin, &u.Idioma, &u.MustChangePassword, &u.Actiu, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserRecord{}, ErrNotFound
	}
	return u, err
}
