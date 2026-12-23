package tenant

import (
	"context"
	"errors"
	"testing"
	"time"

	"hercules/backend/internal/shared/storage"
)

type fakeMail struct {
	welcomeSent int
}

func (f *fakeMail) SendWelcome(string, string, string, string, string) { f.welcomeSent++ }
func (f *fakeMail) SendPasswordReset(string, string, string, string)   {}
func (f *fakeMail) SendEmailChangeVerification(string, string, string, string) {
}

type fakeUploader struct {
	err error
}

func (f *fakeUploader) UploadTenantLogo(_ context.Context, tenantID string, _ []byte) (storage.UploadResult, error) {
	if f.err != nil {
		return storage.UploadResult{}, f.err
	}
	return storage.UploadResult{Key: "tenants/" + tenantID + "/branding/logo.png", URL: "/api/uploads/tenants/" + tenantID + "/branding/logo.png"}, nil
}

type memRepo struct {
	tenants map[string]TenantSummary
	coaches map[string]map[string]Coach // tenantID -> coachID -> Coach
	emails  map[string]bool
	nomWebs map[string]string
}

func newMemRepo() *memRepo {
	return &memRepo{
		tenants: make(map[string]TenantSummary),
		coaches: make(map[string]map[string]Coach),
		emails:  make(map[string]bool),
		nomWebs: make(map[string]string),
	}
}

func (m *memRepo) GetPublicBrandingByNomWeb(_ context.Context, nomWeb string) (PublicBranding, error) {
	info, err := m.GetActiveTenantByNomWeb(context.Background(), nomWeb)
	if err != nil {
		return PublicBranding{}, err
	}
	return info.Branding, nil
}

func (m *memRepo) GetActiveTenantByNomWeb(_ context.Context, nomWeb string) (PublicTenantInfo, error) {
	id, ok := m.nomWebs[nomWeb]
	if !ok {
		return PublicTenantInfo{}, ErrNotFound
	}
	t := m.tenants[id]
	if !t.Actiu {
		return PublicTenantInfo{}, ErrNotFound
	}
	return PublicTenantInfo{
		TenantID: t.ID,
		Branding: PublicBranding{
			NomWeb: t.NomWeb, NomComercial: t.NomComercial, LogoURL: t.LogoURL,
			ColorPrimari: t.ColorPrimari, ColorSecundari: t.ColorSecundari, IdiomaDefecte: t.IdiomaDefecte,
		},
	}, nil
}

func (m *memRepo) ListActiveCoaches(_ context.Context, tenantID string) ([]Coach, error) {
	out := make([]Coach, 0)
	for _, c := range m.coaches[tenantID] {
		if c.Actiu {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *memRepo) GetBrandingWithStatusByID(_ context.Context, tenantID string) (BrandingWithStatus, error) {
	t, ok := m.tenants[tenantID]
	if !ok {
		return BrandingWithStatus{}, ErrNotFound
	}
	return BrandingWithStatus{
		Branding: PublicBranding{
			NomWeb: t.NomWeb, NomComercial: t.NomComercial, LogoURL: t.LogoURL,
			ColorPrimari: t.ColorPrimari, ColorSecundari: t.ColorSecundari, IdiomaDefecte: t.IdiomaDefecte,
		},
		Actiu: t.Actiu,
	}, nil
}

func (m *memRepo) ListTenants(_ context.Context, _ ListFilter) ([]TenantSummary, int, error) {
	out := make([]TenantSummary, 0, len(m.tenants))
	for _, t := range m.tenants {
		out = append(out, t)
	}
	return out, len(out), nil
}

func (m *memRepo) GetTenantByID(_ context.Context, tenantID string) (TenantSummary, error) {
	t, ok := m.tenants[tenantID]
	if !ok {
		return TenantSummary{}, ErrNotFound
	}
	return t, nil
}

func (m *memRepo) GetTenantSMTPData(_ context.Context, _ string) (TenantSMTPData, error) {
	return TenantSMTPData{}, nil
}

func (m *memRepo) CreateTenantWithAdmin(_ context.Context, req CreateTenantRequest, _ string) (TenantSummary, Coach, error) {
	if _, exists := m.nomWebs[req.NomWeb]; exists {
		return TenantSummary{}, Coach{}, ErrNomWebTaken
	}
	if m.emails[req.InitialAdmin.Email] {
		return TenantSummary{}, Coach{}, ErrEmailTaken
	}
	tid := "tenant-1"
	t := TenantSummary{
		ID: tid, NomComercial: req.NomComercial, NomWeb: req.NomWeb,
		ColorPrimari: req.ColorPrimari, ColorSecundari: req.ColorSecundari,
		IdiomaDefecte: req.IdiomaDefecte, Actiu: true, CoachesCount: 1, UsersCount: 1, CreatedAt: time.Now(),
	}
	c := Coach{
		ID: "coach-1", Nom: req.InitialAdmin.Nom, Cognoms: req.InitialAdmin.Cognoms,
		Email: req.InitialAdmin.Email, Idioma: req.IdiomaDefecte, IsTenantAdmin: true, Actiu: true, CreatedAt: time.Now(),
	}
	m.tenants[tid] = t
	m.nomWebs[req.NomWeb] = tid
	m.emails[c.Email] = true
	m.coaches[tid] = map[string]Coach{c.ID: c}
	return t, c, nil
}

func (m *memRepo) UpdateTenantBasic(_ context.Context, tenantID string, req UpdateTenantBasicRequest) (TenantSummary, error) {
	t, ok := m.tenants[tenantID]
	if !ok {
		return TenantSummary{}, ErrNotFound
	}
	if req.NomWeb != nil {
		if existing, taken := m.nomWebs[*req.NomWeb]; taken && existing != tenantID {
			return TenantSummary{}, ErrNomWebTaken
		}
		delete(m.nomWebs, t.NomWeb)
		t.NomWeb = *req.NomWeb
		m.nomWebs[t.NomWeb] = tenantID
	}
	if req.NomComercial != nil {
		t.NomComercial = *req.NomComercial
	}
	if req.IdiomaDefecte != nil {
		t.IdiomaDefecte = *req.IdiomaDefecte
	}
	m.tenants[tenantID] = t
	return t, nil
}

func (m *memRepo) UpdateTenantStatus(_ context.Context, tenantID string, actiu bool) (TenantSummary, error) {
	t, ok := m.tenants[tenantID]
	if !ok {
		return TenantSummary{}, ErrNotFound
	}
	t.Actiu = actiu
	m.tenants[tenantID] = t
	return t, nil
}

func (m *memRepo) UpdateTenantBranding(_ context.Context, tenantID string, req UpdateTenantBrandingRequest) (PublicBranding, error) {
	t, ok := m.tenants[tenantID]
	if !ok {
		return PublicBranding{}, ErrNotFound
	}
	t.NomComercial = req.NomComercial
	t.ColorPrimari = req.ColorPrimari
	t.ColorSecundari = req.ColorSecundari
	t.IdiomaDefecte = req.IdiomaDefecte
	if req.RemoveLogo {
		t.LogoURL = nil
	}
	m.tenants[tenantID] = t
	return PublicBranding{
		NomWeb: t.NomWeb, NomComercial: t.NomComercial, LogoURL: t.LogoURL,
		ColorPrimari: t.ColorPrimari, ColorSecundari: t.ColorSecundari, IdiomaDefecte: t.IdiomaDefecte,
	}, nil
}

func (m *memRepo) UpdateTenantLogo(_ context.Context, tenantID, logoURL, _ string) error {
	t, ok := m.tenants[tenantID]
	if !ok {
		return ErrNotFound
	}
	t.LogoURL = &logoURL
	m.tenants[tenantID] = t
	return nil
}

func (m *memRepo) ListCoaches(_ context.Context, tenantID string, _ ListFilter) ([]Coach, int, int, error) {
	cm := m.coaches[tenantID]
	out := make([]Coach, 0, len(cm))
	admins := 0
	for _, c := range cm {
		out = append(out, c)
		if c.IsTenantAdmin && c.Actiu {
			admins++
		}
	}
	return out, len(out), admins, nil
}

func (m *memRepo) GetCoachByID(_ context.Context, tenantID, coachID string) (Coach, error) {
	c, ok := m.coaches[tenantID][coachID]
	if !ok {
		return Coach{}, ErrNotFound
	}
	return c, nil
}

func (m *memRepo) CountActiveTenantAdmins(_ context.Context, tenantID string) (int, error) {
	n := 0
	for _, c := range m.coaches[tenantID] {
		if c.IsTenantAdmin && c.Actiu {
			n++
		}
	}
	return n, nil
}

func (m *memRepo) CreateCoach(_ context.Context, tenantID string, req CreateCoachRequest, _ string) (Coach, error) {
	if m.emails[req.Email] {
		return Coach{}, ErrEmailTaken
	}
	id := "coach-2"
	c := Coach{ID: id, Nom: req.Nom, Cognoms: req.Cognoms, Email: req.Email, Idioma: req.Idioma, IsTenantAdmin: req.IsTenantAdmin, Actiu: true, CreatedAt: time.Now()}
	m.emails[req.Email] = true
	if m.coaches[tenantID] == nil {
		m.coaches[tenantID] = make(map[string]Coach)
	}
	m.coaches[tenantID][id] = c
	return c, nil
}

func (m *memRepo) UpdateCoach(_ context.Context, tenantID, coachID string, req UpdateCoachRequest) (Coach, error) {
	c, ok := m.coaches[tenantID][coachID]
	if !ok {
		return Coach{}, ErrNotFound
	}
	if req.Nom != nil {
		c.Nom = *req.Nom
	}
	if req.Cognoms != nil {
		c.Cognoms = *req.Cognoms
	}
	if req.Idioma != nil {
		c.Idioma = *req.Idioma
	}
	if req.IsTenantAdmin != nil {
		c.IsTenantAdmin = *req.IsTenantAdmin
	}
	m.coaches[tenantID][coachID] = c
	return c, nil
}

func (m *memRepo) UpdateCoachStatus(_ context.Context, tenantID, coachID string, actiu bool) (Coach, error) {
	c, ok := m.coaches[tenantID][coachID]
	if !ok {
		return Coach{}, ErrNotFound
	}
	c.Actiu = actiu
	m.coaches[tenantID][coachID] = c
	return c, nil
}

func TestCreateTenantAndLastAdminSafeguard(t *testing.T) {
	repo := newMemRepo()
	mail := &fakeMail{}
	svc := NewService(repo, &fakeUploader{}, mail, "http://localhost:5173")
	ctx := context.Background()

	// Invalid nom_web rejected
	_, err := svc.CreateTenant(ctx, CreateTenantRequest{
		NomComercial: "Club X",
		NomWeb:       "Invalid Space!",
		InitialAdmin: InitialTenantAdminInput{Nom: "Marta", Email: "marta@club.cat", TemporaryPassword: "password123"},
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected validation error, got %v", err)
	}

	// Valid creation
	res, err := svc.CreateTenant(ctx, CreateTenantRequest{
		NomComercial: "Club Trail Montseny",
		NomWeb:       "trail-montseny",
		InitialAdmin: InitialTenantAdminInput{Nom: "Marta", Email: "marta@club.cat", TemporaryPassword: "password123"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.InitialAdmin.IsTenantAdmin || mail.welcomeSent != 1 {
		t.Fatalf("expected initial admin flag and welcome email sent, got %+v mail=%d", res.InitialAdmin, mail.welcomeSent)
	}

	// Duplicate nom_web -> ErrNomWebTaken
	_, err = svc.CreateTenant(ctx, CreateTenantRequest{
		NomComercial: "Altre Club",
		NomWeb:       "trail-montseny",
		InitialAdmin: InitialTenantAdminInput{Nom: "Pau", Email: "pau@club.cat", TemporaryPassword: "password123"},
	})
	if !errors.Is(err, ErrNomWebTaken) {
		t.Fatalf("expected ErrNomWebTaken, got %v", err)
	}

	// Safeguard: cannot demote last active admin
	falseVal := false
	_, err = svc.UpdateCoach(ctx, res.Tenant.ID, res.InitialAdmin.ID, UpdateCoachRequest{IsTenantAdmin: &falseVal})
	if !errors.Is(err, ErrLastTenantAdmin) {
		t.Fatalf("expected ErrLastTenantAdmin on demote, got %v", err)
	}

	// Safeguard: deactivate without confirm fails with validation error
	_, err = svc.UpdateTenantStatus(ctx, res.Tenant.ID, UpdateTenantStatusRequest{Actiu: &falseVal, Confirm: false})
	if !errors.As(err, &valErr) {
		t.Fatalf("expected confirmation validation error, got %v", err)
	}

	// Cross-tenant coach access -> ErrNotFound
	_, err = svc.UpdateCoach(ctx, "other-tenant", res.InitialAdmin.ID, UpdateCoachRequest{IsTenantAdmin: &falseVal})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant access, got %v", err)
	}

	// Inactive tenant public branding -> ErrNotFound
	if _, err := svc.UpdateTenantStatus(ctx, res.Tenant.ID, UpdateTenantStatusRequest{Actiu: &falseVal, Confirm: true}); err != nil {
		t.Fatalf("deactivate tenant: %v", err)
	}
	if _, err := svc.GetPublicBranding(ctx, "trail-montseny"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for inactive tenant branding, got %v", err)
	}

	// Adding a second admin allows demoting the first
	trueVal := true
	_, err = svc.UpdateTenantStatus(ctx, res.Tenant.ID, UpdateTenantStatusRequest{Actiu: &trueVal})
	if err != nil {
		t.Fatalf("reactivate tenant: %v", err)
	}
	_, err = svc.CreateCoach(ctx, res.Tenant.ID, CreateCoachRequest{
		Nom: "Pau", Email: "pau2@club.cat", IsTenantAdmin: true, TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("create second admin: %v", err)
	}
	updated, err := svc.UpdateCoach(ctx, res.Tenant.ID, res.InitialAdmin.ID, UpdateCoachRequest{IsTenantAdmin: &falseVal})
	if err != nil || updated.IsTenantAdmin {
		t.Fatalf("expected demote to succeed with 2 admins, got %+v err=%v", updated, err)
	}
}
