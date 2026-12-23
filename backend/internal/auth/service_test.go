package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/tenant"
)

type fakeMailer struct {
	resetURLs  []string
	verifyURLs []string
}

func (m *fakeMailer) SendWelcome(string, string, string, string, string) {}
func (m *fakeMailer) SendPasswordReset(_, _, _, resetURL string) {
	m.resetURLs = append(m.resetURLs, resetURL)
}
func (m *fakeMailer) SendEmailChangeVerification(_, _, _, verifyURL string) {
	m.verifyURLs = append(m.verifyURLs, verifyURL)
}

type fakeTenantLookup struct {
	items map[string]tenant.BrandingWithStatus
}

func (f *fakeTenantLookup) GetBrandingAndStatus(_ context.Context, tenantID string) (tenant.BrandingWithStatus, error) {
	res, ok := f.items[tenantID]
	if !ok {
		return tenant.BrandingWithStatus{}, tenant.ErrNotFound
	}
	return res, nil
}

type memAuthRepo struct {
	users   map[string]UserRecord
	refresh map[string]RefreshTokenRecord
	resets  map[string]PasswordResetTokenRecord
	emails  map[string]EmailChangeTokenRecord
}

func newMemAuthRepo() *memAuthRepo {
	return &memAuthRepo{
		users:   make(map[string]UserRecord),
		refresh: make(map[string]RefreshTokenRecord),
		resets:  make(map[string]PasswordResetTokenRecord),
		emails:  make(map[string]EmailChangeTokenRecord),
	}
}

func (r *memAuthRepo) CountPlatformAdmins(_ context.Context) (int, error) {
	n := 0
	for _, u := range r.users {
		if u.Role == authctx.RolePlatformAdmin {
			n++
		}
	}
	return n, nil
}
func (r *memAuthRepo) CreatePlatformAdmin(_ context.Context, email, passwordHash string) error {
	r.users["admin-1"] = UserRecord{ID: "admin-1", Email: email, PasswordHash: passwordHash, Role: authctx.RolePlatformAdmin, Idioma: "ca", Actiu: true}
	return nil
}
func (r *memAuthRepo) GetUserByEmail(_ context.Context, email string) (UserRecord, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return UserRecord{}, ErrNotFound
}
func (r *memAuthRepo) GetUserByID(_ context.Context, userID string) (UserRecord, error) {
	u, ok := r.users[userID]
	if !ok {
		return UserRecord{}, ErrNotFound
	}
	return u, nil
}
func (r *memAuthRepo) GetUserAuthStatus(_ context.Context, userID string) (authctx.UserStatus, error) {
	u, ok := r.users[userID]
	if !ok {
		return authctx.UserStatus{}, ErrNotFound
	}
	return authctx.UserStatus{
		Active:             u.Actiu,
		TenantActive:       true,
		Role:               u.Role,
		IsTenantAdmin:      u.IsTenantAdmin,
		TenantID:           u.TenantID,
		MustChangePassword: u.MustChangePassword,
	}, nil
}
func (r *memAuthRepo) GetUserByIDInTenant(_ context.Context, tenantID, userID string) (UserRecord, error) {
	u, ok := r.users[userID]
	if !ok || u.TenantID == nil || *u.TenantID != tenantID {
		return UserRecord{}, ErrNotFound
	}
	return u, nil
}
func (r *memAuthRepo) GetPendingEmail(_ context.Context, userID string, now time.Time) (*string, error) {
	for _, rec := range r.emails {
		if rec.UserID == userID && rec.UsedAt == nil && rec.ExpiresAt.After(now) {
			e := rec.NewEmail
			return &e, nil
		}
	}
	return nil, nil
}
func (r *memAuthRepo) EmailExistsForOther(_ context.Context, email, excludeUserID string) (bool, error) {
	for _, u := range r.users {
		if u.Email == email && u.ID != excludeUserID {
			return true, nil
		}
	}
	return false, nil
}
func (r *memAuthRepo) UpdateProfile(_ context.Context, userID string, req UpdateProfileRequest) (UserRecord, error) {
	u := r.users[userID]
	u.Nom = req.Nom
	u.Cognoms = req.Cognoms
	u.Idioma = req.Idioma
	r.users[userID] = u
	return u, nil
}
func (r *memAuthRepo) UpdatePassword(_ context.Context, userID, newHash string) error {
	u := r.users[userID]
	u.PasswordHash = newHash
	u.MustChangePassword = false
	r.users[userID] = u
	return nil
}
func (r *memAuthRepo) StoreRefreshToken(_ context.Context, userID, tokenHash string, expiresAt time.Time) error {
	r.refresh[tokenHash] = RefreshTokenRecord{UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}
	return nil
}
func (r *memAuthRepo) GetRefreshToken(_ context.Context, tokenHash string) (RefreshTokenRecord, error) {
	rec, ok := r.refresh[tokenHash]
	if !ok {
		return RefreshTokenRecord{}, ErrNotFound
	}
	return rec, nil
}
func (r *memAuthRepo) ConsumeRefreshToken(_ context.Context, tokenHash string, now time.Time) (string, bool, error) {
	rec, ok := r.refresh[tokenHash]
	if !ok {
		return "", false, ErrNotFound
	}
	if rec.RevokedAt != nil {
		return rec.UserID, true, ErrNotFound
	}
	if !rec.ExpiresAt.After(now) {
		return "", false, ErrNotFound
	}
	rec.RevokedAt = &now
	r.refresh[tokenHash] = rec
	return rec.UserID, false, nil
}
func (r *memAuthRepo) RevokeRefreshToken(_ context.Context, tokenHash string, now time.Time) error {
	if rec, ok := r.refresh[tokenHash]; ok {
		rec.RevokedAt = &now
		r.refresh[tokenHash] = rec
	}
	return nil
}
func (r *memAuthRepo) RevokeAllUserRefreshTokens(_ context.Context, userID string, now time.Time) error {
	for k, rec := range r.refresh {
		if rec.UserID == userID && rec.RevokedAt == nil {
			rec.RevokedAt = &now
			r.refresh[k] = rec
		}
	}
	return nil
}
func (r *memAuthRepo) StorePasswordResetToken(_ context.Context, userID, tokenHash string, expiresAt time.Time) error {
	r.resets[tokenHash] = PasswordResetTokenRecord{UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}
	return nil
}
func (r *memAuthRepo) GetPasswordResetToken(_ context.Context, tokenHash string) (PasswordResetTokenRecord, error) {
	rec, ok := r.resets[tokenHash]
	if !ok {
		return PasswordResetTokenRecord{}, ErrNotFound
	}
	return rec, nil
}
func (r *memAuthRepo) MarkPasswordResetTokenUsed(_ context.Context, tokenHash string, now time.Time) error {
	if rec, ok := r.resets[tokenHash]; ok {
		rec.UsedAt = &now
		r.resets[tokenHash] = rec
	}
	return nil
}
func (r *memAuthRepo) CompletePasswordReset(_ context.Context, tokenHash, newPasswordHash string, now time.Time) (string, error) {
	rec, ok := r.resets[tokenHash]
	if !ok || rec.UsedAt != nil || !rec.ExpiresAt.After(now) {
		return "", ErrInvalidToken
	}
	rec.UsedAt = &now
	r.resets[tokenHash] = rec
	u, ok := r.users[rec.UserID]
	if !ok {
		return "", ErrNotFound
	}
	u.PasswordHash = newPasswordHash
	u.MustChangePassword = false
	r.users[rec.UserID] = u
	for k, rt := range r.refresh {
		if rt.UserID == rec.UserID && rt.RevokedAt == nil {
			rt.RevokedAt = &now
			r.refresh[k] = rt
		}
	}
	return rec.UserID, nil
}
func (r *memAuthRepo) StoreEmailChangeToken(_ context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error {
	r.emails[tokenHash] = EmailChangeTokenRecord{UserID: userID, NewEmail: newEmail, TokenHash: tokenHash, ExpiresAt: expiresAt}
	return nil
}
func (r *memAuthRepo) GetEmailChangeToken(_ context.Context, tokenHash string) (EmailChangeTokenRecord, error) {
	rec, ok := r.emails[tokenHash]
	if !ok {
		return EmailChangeTokenRecord{}, ErrNotFound
	}
	return rec, nil
}
func (r *memAuthRepo) CompleteEmailChange(_ context.Context, tokenHash, userID, newEmail string, now time.Time) error {
	rec, ok := r.emails[tokenHash]
	if !ok || rec.UsedAt != nil || !rec.ExpiresAt.After(now) {
		return ErrInvalidToken
	}
	rec.UsedAt = &now
	r.emails[tokenHash] = rec
	u := r.users[userID]
	u.Email = newEmail
	r.users[userID] = u
	return nil
}

func extractToken(rawURL string) string {
	parts := strings.Split(rawURL, "token=")
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func TestAuthLifecycleRotationAndFlows(t *testing.T) {
	repo := newMemAuthRepo()
	tid1 := "tenant-1"
	tid2 := "tenant-2"
	tenants := &fakeTenantLookup{
		items: map[string]tenant.BrandingWithStatus{
			tid1: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-1", NomComercial: "Club 1", ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "ca"}},
			tid2: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-2", NomComercial: "Club 2", ColorPrimari: "#111111", ColorSecundari: "#222222", IdiomaDefecte: "es"}},
		},
	}
	mail := &fakeMailer{}
	svc := NewService(repo, tenants, mail, "jwt-secret-long-enough-for-testing-1234", "http://localhost:5173")
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("initialPass1"), bcrypt.DefaultCost)
	repo.users["u1"] = UserRecord{ID: "u1", TenantID: &tid1, Nom: "Marta", Email: "marta@club1.cat", PasswordHash: string(hash), Role: authctx.RoleCoach, IsTenantAdmin: true, Idioma: "ca", MustChangePassword: true, Actiu: true}
	repo.users["u2"] = UserRecord{ID: "u2", TenantID: &tid1, Nom: "Pau", Email: "pau@club1.cat", PasswordHash: string(hash), Role: authctx.RoleCoach, IsTenantAdmin: false, Idioma: "ca", Actiu: true}
	repo.users["u3"] = UserRecord{ID: "u3", TenantID: &tid2, Nom: "Other", Email: "other@club2.cat", PasswordHash: string(hash), Role: authctx.RoleCoach, IsTenantAdmin: false, Idioma: "es", Actiu: true}

	// Bootstrap idempotent
	if err := svc.EnsureBootstrapPlatformAdmin(ctx, "root@hercules.app", "rootpass123"); err != nil {
		t.Fatalf("bootstrap failed: %v", err)
	}
	if err := svc.EnsureBootstrapPlatformAdmin(ctx, "other@hercules.app", "otherpass123"); err != nil {
		t.Fatalf("second bootstrap should be noop: %v", err)
	}
	if _, err := repo.GetUserByEmail(ctx, "other@hercules.app"); !errors.Is(err, ErrNotFound) {
		t.Fatal("second bootstrap should not create another admin")
	}

	// Login & refresh rotation & logout revocation
	session, refresh1, err := svc.Login(ctx, LoginRequest{Email: "marta@club1.cat", Password: "initialPass1"})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if session.ExpiresIn != 900 || !session.User.MustChangePassword {
		t.Fatalf("unexpected session: %+v", session)
	}

	_, refresh2, err := svc.Refresh(ctx, refresh1)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if _, _, err := svc.Refresh(ctx, refresh1); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("old rotated refresh token must be rejected")
	}
	if err := svc.Logout(ctx, refresh2); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
	if _, _, err := svc.Refresh(ctx, refresh2); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("revoked refresh token after logout must be rejected")
	}

	// Forgot password anti-enumeration
	if err := svc.ForgotPassword(ctx, ForgotPasswordRequest{Email: "ghost@nowhere.cat"}); err != nil {
		t.Fatalf("expected nil for unknown email, got %v", err)
	}
	if len(mail.resetURLs) != 0 {
		t.Fatal("no email should be sent for unknown email")
	}

	// Assisted password reset RBAC & cross-tenant 404
	actorAdmin := authctx.AuthUser{ID: "u1", Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &tid1}
	actorCoach := authctx.AuthUser{ID: "u2", Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &tid1}
	if err := svc.AssistedPasswordReset(ctx, actorCoach, "u1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("standard coach should get ErrForbidden for another coach, got %v", err)
	}
	if err := svc.AssistedPasswordReset(ctx, actorAdmin, "u3"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant assisted reset must return ErrNotFound, got %v", err)
	}
	if err := svc.AssistedPasswordReset(ctx, actorAdmin, "u2"); err != nil {
		t.Fatalf("tenant admin assisted reset should succeed: %v", err)
	}
	resetTok := extractToken(mail.resetURLs[0])
	if err := svc.ResetPassword(ctx, ResetPasswordRequest{Token: resetTok, NewPassword: "newPassword99"}); err != nil {
		t.Fatalf("reset password failed: %v", err)
	}
	if err := svc.ResetPassword(ctx, ResetPasswordRequest{Token: resetTok, NewPassword: "anotherPassword99"}); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("reused reset token must fail")
	}

	// Email change with verification
	resp, err := svc.RequestEmailChange(ctx, "u1", RequestEmailChangeRequest{CurrentPassword: "initialPass1", NewEmail: "marta.new@club1.cat"})
	if err != nil {
		t.Fatalf("request email change failed: %v", err)
	}
	if resp.PendingEmail != "marta.new@club1.cat" {
		t.Fatalf("unexpected pending email: %s", resp.PendingEmail)
	}
	me, _ := svc.GetMe(ctx, "u1")
	if me.Email != "marta@club1.cat" || me.PendingEmail == nil || *me.PendingEmail != "marta.new@club1.cat" {
		t.Fatalf("email must not change before verification: %+v", me)
	}
	verifyTok := extractToken(mail.verifyURLs[0])
	vResp, err := svc.VerifyEmailChange(ctx, VerifyEmailChangeRequest{Token: verifyTok})
	if err != nil || vResp.Email != "marta.new@club1.cat" {
		t.Fatalf("verify email change failed: %+v err=%v", vResp, err)
	}
	if _, err := svc.VerifyEmailChange(ctx, VerifyEmailChangeRequest{Token: verifyTok}); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("reused email verify token must fail")
	}
}

type fakeAthleteOwnershipChecker struct {
	assigned map[string]string // athleteUserID -> coachUserID
}

func (f *fakeAthleteOwnershipChecker) IsCoachAssignedToAthleteUser(_ context.Context, _, coachUserID, athleteUserID string) (bool, error) {
	owner, ok := f.assigned[athleteUserID]
	return ok && owner == coachUserID, nil
}

func TestAssistedPasswordResetCoachAthleteScoping(t *testing.T) {
	ctx := context.Background()
	repo := newMemAuthRepo()
	mail := &fakeMailer{}
	tid1 := "tenant-1"
	tid2 := "tenant-2"
	tenants := &fakeTenantLookup{
		items: map[string]tenant.BrandingWithStatus{
			tid1: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-1", NomComercial: "Club 1", ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "ca"}},
		},
	}

	repo.users["coach-a"] = UserRecord{ID: "coach-a", TenantID: &tid1, Nom: "Pau", Email: "pau@club1.cat", Role: authctx.RoleCoach, IsTenantAdmin: false, Idioma: "ca", Actiu: true}
	repo.users["coach-b"] = UserRecord{ID: "coach-b", TenantID: &tid1, Nom: "Anna", Email: "anna@club1.cat", Role: authctx.RoleCoach, IsTenantAdmin: false, Idioma: "ca", Actiu: true}
	repo.users["ath-assigned"] = UserRecord{ID: "ath-assigned", TenantID: &tid1, Nom: "Laia", Email: "laia@club1.cat", Role: authctx.RoleAthlete, Idioma: "ca", Actiu: true}
	repo.users["ath-inactive"] = UserRecord{ID: "ath-inactive", TenantID: &tid1, Nom: "Nuria", Email: "nuria@club1.cat", Role: authctx.RoleAthlete, Idioma: "ca", Actiu: false}
	repo.users["ath-other-coach"] = UserRecord{ID: "ath-other-coach", TenantID: &tid1, Nom: "Oriol", Email: "oriol@club1.cat", Role: authctx.RoleAthlete, Idioma: "ca", Actiu: true}
	repo.users["ath-other-tenant"] = UserRecord{ID: "ath-other-tenant", TenantID: &tid2, Nom: "Marc", Email: "marc@club2.cat", Role: authctx.RoleAthlete, Idioma: "ca", Actiu: true}

	svc := NewService(repo, tenants, mail, "jwt-secret-long-enough-for-testing-1234", "http://localhost:5173")
	svc.SetAthleteOwnershipChecker(&fakeAthleteOwnershipChecker{
		assigned: map[string]string{
			"ath-assigned":    "coach-a",
			"ath-inactive":    "coach-a",
			"ath-other-coach": "coach-b",
		},
	})

	actorCoachA := authctx.AuthUser{ID: "coach-a", Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &tid1}

	if err := svc.AssistedPasswordReset(ctx, actorCoachA, "ath-assigned"); err != nil {
		t.Fatalf("expected nil for assigned athlete, got %v", err)
	}
	if len(mail.resetURLs) != 1 {
		t.Fatalf("expected 1 reset email sent, got %d", len(mail.resetURLs))
	}
	if err := svc.AssistedPasswordReset(ctx, actorCoachA, "ath-other-coach"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for unassigned athlete, got %v", err)
	}
	if err := svc.AssistedPasswordReset(ctx, actorCoachA, "coach-b"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for another coach, got %v", err)
	}
	if err := svc.AssistedPasswordReset(ctx, actorCoachA, "ath-other-tenant"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant athlete, got %v", err)
	}
	if err := svc.AssistedPasswordReset(ctx, actorCoachA, "ath-inactive"); !errors.Is(err, ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive for inactive assigned athlete, got %v", err)
	}
}
