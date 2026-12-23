package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/mailer"
	"hercules/backend/internal/tenant"
)

const (
	RefreshTokenDuration    = 7 * 24 * time.Hour
	OneTimeTokenDuration    = 60 * time.Minute
	EmailChangeExpiryMin    = 60
	GenericForgotMsg        = "If an active account exists for this email, a password reset link has been sent."
	InvalidCredentialsError = "Invalid email or password"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrForbidden          = errors.New("forbidden")
	ErrUserInactive       = errors.New("user is inactive")
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// TenantLookup evita acoblar auth a tenant.Repository (només via tenant.Service).
type TenantLookup interface {
	GetBrandingAndStatus(ctx context.Context, tenantID string) (tenant.BrandingWithStatus, error)
}

// AthleteOwnershipChecker evita acoblar auth a athlete.Repository (només via athlete.Service).
type AthleteOwnershipChecker interface {
	IsCoachAssignedToAthleteUser(ctx context.Context, tenantID, coachUserID, athleteUserID string) (bool, error)
}

type Service struct {
	repo           Repository
	tenants        TenantLookup
	athleteChecker AthleteOwnershipChecker
	mailer         mailer.Sender
	jwtSecret      string
	frontendURL    string
	now            func() time.Time
}

// SetAthleteOwnershipChecker injecta la comprovació d'assignació coach→atleta per a US-ATH-08.
func (s *Service) SetAthleteOwnershipChecker(checker AthleteOwnershipChecker) {
	s.athleteChecker = checker
}

func NewService(repo Repository, tenants TenantLookup, mailSender mailer.Sender, jwtSecret, frontendURL string) *Service {
	return &Service{
		repo:        repo,
		tenants:     tenants,
		mailer:      mailSender,
		jwtSecret:   jwtSecret,
		frontendURL: strings.TrimRight(frontendURL, "/"),
		now:         time.Now,
	}
}

// EnsureBootstrapPlatformAdmin crea el primer platform_admin de forma idempotent.
func (s *Service) EnsureBootstrapPlatformAdmin(ctx context.Context, email, password string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return nil
	}
	count, err := s.repo.CountPlatformAdmins(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if !isValidEmail(email) || len(password) < 8 {
		return errors.New("bootstrap admin email must be valid and password at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.CreatePlatformAdmin(ctx, email, string(hash))
}

// CheckUserStatus implementa authctx.StatusChecker per validar en temps real usuari i tenant.
func (s *Service) CheckUserStatus(ctx context.Context, userID string) (authctx.UserStatus, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return authctx.UserStatus{}, err
	}
	tenantActive := true
	if u.TenantID != nil {
		tb, err := s.tenants.GetBrandingAndStatus(ctx, *u.TenantID)
		if err != nil {
			tenantActive = false
		} else {
			tenantActive = tb.Actiu
		}
	}
	return authctx.UserStatus{
		Active:             u.Actiu,
		TenantActive:       tenantActive,
		Role:               u.Role,
		IsTenantAdmin:      u.IsTenantAdmin,
		TenantID:           u.TenantID,
		MustChangePassword: u.MustChangePassword,
	}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (AuthSessionResponse, string, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if !isValidEmail(email) || req.Password == "" {
		return AuthSessionResponse{}, "", &ValidationError{
			Message: "Valid email and password are required",
			Fields:  map[string]string{"email": "Required"},
		}
	}

	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}
	if !u.Actiu {
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}

	var branding *tenant.PublicBranding
	if u.TenantID != nil {
		tb, err := s.tenants.GetBrandingAndStatus(ctx, *u.TenantID)
		if err != nil || !tb.Actiu {
			return AuthSessionResponse{}, "", ErrInvalidCredentials
		}
		b := tb.Branding
		branding = &b
	}

	return s.issueSession(ctx, u, branding)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (AuthSessionResponse, string, error) {
	if rawRefreshToken == "" {
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}

	now := s.now()
	oldHash := hashToken(rawRefreshToken)
	rec, err := s.repo.GetRefreshToken(ctx, oldHash)
	if err != nil || rec.RevokedAt != nil || !rec.ExpiresAt.After(now) {
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}

	u, err := s.repo.GetUserByID(ctx, rec.UserID)
	if err != nil || !u.Actiu {
		_ = s.repo.RevokeRefreshToken(ctx, oldHash, now)
		return AuthSessionResponse{}, "", ErrInvalidCredentials
	}

	var branding *tenant.PublicBranding
	if u.TenantID != nil {
		tb, err := s.tenants.GetBrandingAndStatus(ctx, *u.TenantID)
		if err != nil || !tb.Actiu {
			_ = s.repo.RevokeRefreshToken(ctx, oldHash, now)
			return AuthSessionResponse{}, "", ErrInvalidCredentials
		}
		b := tb.Branding
		branding = &b
	}

	if err := s.repo.RevokeRefreshToken(ctx, oldHash, now); err != nil {
		return AuthSessionResponse{}, "", err
	}

	return s.issueSession(ctx, u, branding)
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return nil
	}
	return s.repo.RevokeRefreshToken(ctx, hashToken(rawRefreshToken), s.now())
}

func (s *Service) GetMe(ctx context.Context, userID string) (AuthUser, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return AuthUser{}, err
	}
	return s.toAuthUser(ctx, u)
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (AuthUser, error) {
	fields := make(map[string]string)
	req.Nom = strings.TrimSpace(req.Nom)
	req.Cognoms = strings.TrimSpace(req.Cognoms)

	if req.Nom == "" || len(req.Nom) > 100 {
		fields["nom"] = "Must be between 1 and 100 characters"
	}
	if len(req.Cognoms) > 150 {
		fields["cognoms"] = "Must be at most 150 characters"
	}
	if !isValidLanguage(req.Idioma) {
		fields["idioma"] = "Must be ca, es, or en"
	}
	if len(fields) > 0 {
		return AuthUser{}, &ValidationError{Message: "Invalid profile payload", Fields: fields}
	}

	u, err := s.repo.UpdateProfile(ctx, userID, req)
	if err != nil {
		return AuthUser{}, err
	}
	return s.toAuthUser(ctx, u)
}

func (s *Service) ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error {
	if req.CurrentPassword == "" || len(req.NewPassword) < 8 || len(req.NewPassword) > 128 {
		return &ValidationError{
			Message: "Current password is required and new password must be 8 to 128 characters",
			Fields:  map[string]string{"new_password": "Must be between 8 and 128 characters"},
		}
	}

	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return ErrInvalidCredentials
	}
	if req.CurrentPassword == req.NewPassword {
		return &ValidationError{
			Message: "New password must be different from current password",
			Fields:  map[string]string{"new_password": "Must differ from current password"},
		}
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(newHash)); err != nil {
		return err
	}
	return s.repo.RevokeAllUserRefreshTokens(ctx, userID, s.now())
}

func (s *Service) ForgotPassword(ctx context.Context, req ForgotPasswordRequest) error {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if !isValidEmail(email) {
		return &ValidationError{
			Message: "Valid email is required",
			Fields:  map[string]string{"email": "Must be a valid email address"},
		}
	}

	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil || !u.Actiu {
		// Anti-enumeració: resposta idèntica existeixi o no l'usuari.
		return nil
	}
	if u.TenantID != nil {
		tb, err := s.tenants.GetBrandingAndStatus(ctx, *u.TenantID)
		if err != nil || !tb.Actiu {
			return nil
		}
	}

	rawToken, err := generateOpaqueToken()
	if err != nil {
		return err
	}
	if err := s.repo.StorePasswordResetToken(ctx, u.ID, hashToken(rawToken), s.now().Add(OneTimeTokenDuration)); err != nil {
		return err
	}
	if s.mailer != nil {
		resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, rawToken)
		s.mailer.SendPasswordReset(u.Email, u.Nom, u.Idioma, resetURL)
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	if len(req.Token) < 16 || len(req.NewPassword) < 8 || len(req.NewPassword) > 128 {
		return &ValidationError{
			Message: "Valid token and password (8 to 128 characters) are required",
			Fields:  map[string]string{"new_password": "Must be between 8 and 128 characters"},
		}
	}

	now := s.now()
	tHash := hashToken(req.Token)
	rec, err := s.repo.GetPasswordResetToken(ctx, tHash)
	if err != nil || rec.UsedAt != nil || !rec.ExpiresAt.After(now) {
		return ErrInvalidToken
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, rec.UserID, string(newHash)); err != nil {
		return err
	}
	if err := s.repo.MarkPasswordResetTokenUsed(ctx, tHash, now); err != nil {
		return err
	}
	return s.repo.RevokeAllUserRefreshTokens(ctx, rec.UserID, now)
}

func (s *Service) AssistedPasswordReset(ctx context.Context, actor authctx.AuthUser, targetUserID string) error {
	if actor.Role != authctx.RoleCoach || actor.TenantID == nil {
		return ErrForbidden
	}
	if strings.TrimSpace(targetUserID) == "" {
		return &ValidationError{Message: "user_id is required", Fields: map[string]string{"user_id": "Required"}}
	}

	target, err := s.repo.GetUserByIDInTenant(ctx, *actor.TenantID, targetUserID)
	if err != nil {
		// Cross-tenant o inexistent: sempre 404.
		return ErrNotFound
	}
	if !actor.IsTenantAdmin {
		// Un coach estàndard només pot enviar reset als seus atletes assignats (US-ATH-08).
		if target.Role != authctx.RoleAthlete || s.athleteChecker == nil {
			return ErrForbidden
		}
		assigned, err := s.athleteChecker.IsCoachAssignedToAthleteUser(ctx, *actor.TenantID, actor.ID, target.ID)
		if err != nil {
			return err
		}
		if !assigned {
			return ErrForbidden
		}
	}
	if !target.Actiu {
		return ErrUserInactive
	}

	rawToken, err := generateOpaqueToken()
	if err != nil {
		return err
	}
	if err := s.repo.StorePasswordResetToken(ctx, target.ID, hashToken(rawToken), s.now().Add(OneTimeTokenDuration)); err != nil {
		return err
	}
	if s.mailer != nil {
		resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, rawToken)
		s.mailer.SendPasswordReset(target.Email, target.Nom, target.Idioma, resetURL)
	}
	return nil
}

func (s *Service) RequestEmailChange(ctx context.Context, userID string, req RequestEmailChangeRequest) (RequestEmailChangeResponse, error) {
	newEmail := strings.TrimSpace(strings.ToLower(req.NewEmail))
	if !isValidEmail(newEmail) || len(newEmail) > 255 || req.CurrentPassword == "" {
		return RequestEmailChangeResponse{}, &ValidationError{
			Message: "Valid new email and current password are required",
			Fields:  map[string]string{"new_email": "Must be a valid email address"},
		}
	}

	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return RequestEmailChangeResponse{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return RequestEmailChangeResponse{}, ErrInvalidCredentials
	}
	if newEmail == u.Email {
		return RequestEmailChangeResponse{}, &ValidationError{
			Message: "New email must differ from current email",
			Fields:  map[string]string{"new_email": "Must differ from current email"},
		}
	}

	taken, err := s.repo.EmailExistsForOther(ctx, newEmail, userID)
	if err != nil {
		return RequestEmailChangeResponse{}, err
	}
	if taken {
		return RequestEmailChangeResponse{}, ErrEmailTaken
	}

	rawToken, err := generateOpaqueToken()
	if err != nil {
		return RequestEmailChangeResponse{}, err
	}
	if err := s.repo.StoreEmailChangeToken(ctx, userID, newEmail, hashToken(rawToken), s.now().Add(OneTimeTokenDuration)); err != nil {
		return RequestEmailChangeResponse{}, err
	}
	if s.mailer != nil {
		verifyURL := fmt.Sprintf("%s/verify-email-change?token=%s", s.frontendURL, rawToken)
		s.mailer.SendEmailChangeVerification(newEmail, u.Nom, u.Idioma, verifyURL)
	}

	return RequestEmailChangeResponse{
		PendingEmail:     newEmail,
		ExpiresInMinutes: EmailChangeExpiryMin,
		Message:          "Verification email sent to the new address",
	}, nil
}

func (s *Service) VerifyEmailChange(ctx context.Context, req VerifyEmailChangeRequest) (VerifyEmailChangeResponse, error) {
	if len(req.Token) < 16 {
		return VerifyEmailChangeResponse{}, ErrInvalidToken
	}

	now := s.now()
	tHash := hashToken(req.Token)
	rec, err := s.repo.GetEmailChangeToken(ctx, tHash)
	if err != nil || rec.UsedAt != nil || !rec.ExpiresAt.After(now) {
		return VerifyEmailChangeResponse{}, ErrInvalidToken
	}

	taken, err := s.repo.EmailExistsForOther(ctx, rec.NewEmail, rec.UserID)
	if err != nil {
		return VerifyEmailChangeResponse{}, err
	}
	if taken {
		return VerifyEmailChangeResponse{}, ErrEmailTaken
	}

	if err := s.repo.CompleteEmailChange(ctx, tHash, rec.UserID, rec.NewEmail, now); err != nil {
		return VerifyEmailChangeResponse{}, err
	}

	return VerifyEmailChangeResponse{
		Email:   rec.NewEmail,
		Message: "Email address verified and updated",
	}, nil
}

func (s *Service) issueSession(ctx context.Context, u UserRecord, branding *tenant.PublicBranding) (AuthSessionResponse, string, error) {
	now := s.now()
	accessToken, err := authctx.SignAccessToken(s.jwtSecret, u.ID, u.Role, u.IsTenantAdmin, u.TenantID, now)
	if err != nil {
		return AuthSessionResponse{}, "", err
	}

	rawRefresh, err := generateOpaqueToken()
	if err != nil {
		return AuthSessionResponse{}, "", err
	}
	if err := s.repo.StoreRefreshToken(ctx, u.ID, hashToken(rawRefresh), now.Add(RefreshTokenDuration)); err != nil {
		return AuthSessionResponse{}, "", err
	}

	pending, _ := s.repo.GetPendingEmail(ctx, u.ID, now)
	return AuthSessionResponse{
		AccessToken: accessToken,
		ExpiresIn:   int(authctx.AccessTokenDuration.Seconds()),
		User: AuthUser{
			ID:                 u.ID,
			Nom:                u.Nom,
			Cognoms:            u.Cognoms,
			Email:              u.Email,
			PendingEmail:       pending,
			Role:               u.Role,
			IsTenantAdmin:      u.IsTenantAdmin,
			Idioma:             u.Idioma,
			MustChangePassword: u.MustChangePassword,
			Tenant:             branding,
		},
	}, rawRefresh, nil
}

func (s *Service) toAuthUser(ctx context.Context, u UserRecord) (AuthUser, error) {
	var branding *tenant.PublicBranding
	if u.TenantID != nil {
		tb, err := s.tenants.GetBrandingAndStatus(ctx, *u.TenantID)
		if err == nil {
			b := tb.Branding
			branding = &b
		}
	}
	pending, _ := s.repo.GetPendingEmail(ctx, u.ID, s.now())
	return AuthUser{
		ID:                 u.ID,
		Nom:                u.Nom,
		Cognoms:            u.Cognoms,
		Email:              u.Email,
		PendingEmail:       pending,
		Role:               u.Role,
		IsTenantAdmin:      u.IsTenantAdmin,
		Idioma:             u.Idioma,
		MustChangePassword: u.MustChangePassword,
		Tenant:             branding,
	}, nil
}

func generateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func isValidLanguage(s string) bool {
	return s == "ca" || s == "es" || s == "en"
}

func isValidEmail(s string) bool {
	if s == "" || len(s) > 255 {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}
