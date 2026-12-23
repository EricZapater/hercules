package athlete

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/tenant"
)

type fakeMailer struct {
	welcomes []string
}

func (m *fakeMailer) SendWelcome(to, _, _, _, _ string) {
	m.welcomes = append(m.welcomes, to)
}
func (m *fakeMailer) SendPasswordReset(string, string, string, string)           {}
func (m *fakeMailer) SendEmailChangeVerification(string, string, string, string) {}

type fakeTenantLookup struct {
	brandings map[string]tenant.BrandingWithStatus
	coaches   map[string]map[string]tenant.Coach // tenantID -> coachID -> Coach
}

func (f *fakeTenantLookup) GetBrandingAndStatus(_ context.Context, tenantID string) (tenant.BrandingWithStatus, error) {
	b, ok := f.brandings[tenantID]
	if !ok {
		return tenant.BrandingWithStatus{}, tenant.ErrNotFound
	}
	return b, nil
}

func (f *fakeTenantLookup) GetCoach(_ context.Context, tenantID, coachID string) (tenant.Coach, error) {
	m, ok := f.coaches[tenantID]
	if !ok {
		return tenant.Coach{}, tenant.ErrNotFound
	}
	c, ok := m[coachID]
	if !ok {
		return tenant.Coach{}, tenant.ErrNotFound
	}
	return c, nil
}

type memAthleteRepo struct {
	mu      sync.Mutex
	records map[string]AthleteRecord
	emails  map[string]string // email -> userID
	history []AthleteStatusHistoryItem
	names   map[string]string // userID -> display name
	seq     int
}

func newMemAthleteRepo(names map[string]string) *memAthleteRepo {
	n := make(map[string]string)
	for k, v := range names {
		n[k] = v
	}
	return &memAthleteRepo{
		records: make(map[string]AthleteRecord),
		emails:  make(map[string]string),
		names:   n,
	}
}

func (r *memAthleteRepo) ListAthletes(_ context.Context, tenantID string, f ListFilter) ([]AthleteRecord, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	pat := strings.ToLower(strings.TrimSpace(f.Search))
	matched := make([]AthleteRecord, 0)
	for _, rec := range r.records {
		if rec.TenantID != tenantID {
			continue
		}
		if f.Actiu != nil && rec.Actiu != *f.Actiu {
			continue
		}
		if f.CoachID != nil && rec.CoachID != *f.CoachID {
			continue
		}
		if pat != "" {
			hay := strings.ToLower(rec.Nom + " " + rec.Cognoms + " " + rec.Email)
			if !strings.Contains(hay, pat) {
				continue
			}
		}
		matched = append(matched, rec)
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []AthleteRecord{}, total, nil
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (r *memAthleteRepo) GetAthleteByID(_ context.Context, tenantID, athleteID string) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	return rec, nil
}

func (r *memAthleteRepo) GetAthleteByUserID(_ context.Context, tenantID, userID string) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rec := range r.records {
		if rec.TenantID == tenantID && rec.UserID == userID {
			return rec, nil
		}
	}
	return AthleteRecord{}, ErrNotFound
}

func (r *memAthleteRepo) ListActiveAthletes(_ context.Context, tenantID string, coachID *string) ([]AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]AthleteRecord, 0)
	for _, rec := range r.records {
		if rec.TenantID != tenantID || !rec.Actiu {
			continue
		}
		if coachID != nil && *coachID != "" && rec.CoachID != *coachID {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Nom) < strings.ToLower(out[j].Nom)
	})
	return out, nil
}

func (r *memAthleteRepo) GetCoachIDsByAthleteIDs(_ context.Context, tenantID string, athleteIDs []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(athleteIDs))
	for _, id := range athleteIDs {
		if rec, ok := r.records[id]; ok && rec.TenantID == tenantID {
			out[id] = rec.CoachID
		}
	}
	return out, nil
}

func (r *memAthleteRepo) CreateAthlete(_ context.Context, p CreateAthleteParams) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.emails[p.Email]; exists {
		return AthleteRecord{}, ErrEmailTaken
	}
	r.seq++
	now := time.Now().UTC().Add(time.Duration(r.seq) * time.Millisecond)
	aid := uuid.NewString()
	uid := uuid.NewString()
	r.emails[p.Email] = uid
	r.names[uid] = strings.TrimSpace(p.Nom + " " + p.Cognoms)

	rec := AthleteRecord{
		ID:              aid,
		UserID:          uid,
		TenantID:        p.TenantID,
		Nom:             p.Nom,
		Cognoms:         p.Cognoms,
		Email:           p.Email,
		DataNaixement:   p.DataNaixement,
		Idioma:          p.Idioma,
		CoachID:         p.CoachID,
		CoachNom:        r.names[p.CoachID],
		NotesEntrenador: p.NotesEntrenador,
		NomFiscal:       strings.TrimSpace(p.Nom + " " + p.Cognoms),
		TipusIDFiscal:   FiscalIDTypeNIF,
		Pais:            DefaultCountry,
		FormaPagament:   PaymentTransferencia,
		Actiu:           true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	r.records[aid] = rec
	r.history = append(r.history, AthleteStatusHistoryItem{
		ID:              uuid.NewString(),
		AthleteID:       aid,
		Accio:           ActionActivated,
		ChangedByUserID: p.CreatedByUserID,
		ChangedByNom:    r.names[p.CreatedByUserID],
		CreatedAt:       now,
	})
	return rec, nil
}

func (r *memAthleteRepo) UpdateAthletePersonal(_ context.Context, tenantID, athleteID string, p UpdatePersonalParams) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	rec.Nom = p.Nom
	rec.Cognoms = p.Cognoms
	rec.DataNaixement = p.DataNaixement
	rec.Idioma = p.Idioma
	rec.NotesEntrenador = p.NotesEntrenador
	rec.UpdatedAt = time.Now().UTC()
	r.records[athleteID] = rec
	return rec, nil
}

func (r *memAthleteRepo) ReassignCoach(_ context.Context, tenantID, athleteID, newCoachID, changedByUserID, observacions string) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	rec.CoachID = newCoachID
	rec.CoachNom = r.names[newCoachID]
	rec.UpdatedAt = time.Now().UTC()
	r.records[athleteID] = rec
	r.history = append(r.history, AthleteStatusHistoryItem{
		ID:              uuid.NewString(),
		AthleteID:       athleteID,
		Accio:           ActionCoachReassigned,
		Observacions:    observacions,
		ChangedByUserID: changedByUserID,
		ChangedByNom:    r.names[changedByUserID],
		CreatedAt:       rec.UpdatedAt,
	})
	return rec, nil
}

func (r *memAthleteRepo) UpdateAthleteStatus(_ context.Context, tenantID, athleteID string, actiu bool, motiu *string, observacions, changedByUserID string, recordHistory bool) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	rec.Actiu = actiu
	rec.UpdatedAt = time.Now().UTC()
	r.records[athleteID] = rec
	if recordHistory {
		accio := ActionActivated
		var reason *string
		if !actiu {
			accio = ActionDeactivated
			reason = motiu
		}
		r.history = append(r.history, AthleteStatusHistoryItem{
			ID:              uuid.NewString(),
			AthleteID:       athleteID,
			Accio:           accio,
			Motiu:           reason,
			Observacions:    observacions,
			ChangedByUserID: changedByUserID,
			ChangedByNom:    r.names[changedByUserID],
			CreatedAt:       rec.UpdatedAt,
		})
	}
	return rec, nil
}

func (r *memAthleteRepo) ListStatusHistory(_ context.Context, tenantID, athleteID string) ([]AthleteStatusHistoryItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return nil, ErrNotFound
	}
	out := make([]AthleteStatusHistoryItem, 0)
	for i := len(r.history) - 1; i >= 0; i-- {
		if r.history[i].AthleteID == athleteID {
			out = append(out, r.history[i])
		}
	}
	return out, nil
}

func (r *memAthleteRepo) UpdateAthleteBilling(_ context.Context, tenantID, athleteID string, p UpdateBillingParams) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	rec.NomFiscal = p.Fiscal.NomFiscal
	rec.TipusIDFiscal = p.Fiscal.TipusIDFiscal
	rec.NIFCIF = p.Fiscal.NIFCIF
	rec.Adreca = p.Fiscal.Adreca
	rec.CP = p.Fiscal.CP
	rec.Poblacio = p.Fiscal.Poblacio
	rec.Provincia = p.Fiscal.Provincia
	rec.Pais = p.Fiscal.Pais
	rec.Telefon = p.Fiscal.Telefon
	rec.FormaPagament = p.FormaPagament
	rec.IBAN = p.IBAN
	rec.ArticleQuotaID = p.ArticleQuotaID
	rec.PausatFacturacio = p.PausatFacturacio
	rec.PausatFacturacioAt = p.PausatFacturacioAt
	rec.PausatFacturacioBy = p.PausatFacturacioBy
	if p.PausatFacturacioBy != nil {
		n := r.names[*p.PausatFacturacioBy]
		rec.PausatFacturacioByNom = &n
	}
	rec.UpdatedAt = time.Now().UTC()
	r.records[athleteID] = rec
	return rec, nil
}

func (r *memAthleteRepo) UpdateAthleteSelfFiscal(_ context.Context, tenantID, athleteID string, f AthleteFiscalData) (AthleteRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[athleteID]
	if !ok || rec.TenantID != tenantID {
		return AthleteRecord{}, ErrNotFound
	}
	rec.NomFiscal = f.NomFiscal
	rec.TipusIDFiscal = f.TipusIDFiscal
	rec.NIFCIF = f.NIFCIF
	rec.Adreca = f.Adreca
	rec.CP = f.CP
	rec.Poblacio = f.Poblacio
	rec.Provincia = f.Provincia
	rec.Pais = f.Pais
	rec.Telefon = f.Telefon
	rec.UpdatedAt = time.Now().UTC()
	r.records[athleteID] = rec
	return rec, nil
}

func setupAthleteTestEnv() (*Service, *memAthleteRepo, *fakeMailer, string, string, string, string, string, string) {
	t1 := uuid.NewString()
	t2 := uuid.NewString()
	adminID := uuid.NewString()
	coachBID := uuid.NewString()
	inactiveCoachID := uuid.NewString()
	otherTenantCoachID := uuid.NewString()

	repo := newMemAthleteRepo(map[string]string{
		adminID:            "Marta Soler",
		coachBID:           "Pau Ribas",
		inactiveCoachID:    "Joan Inactiu",
		otherTenantCoachID: "Extern Club",
	})
	mail := &fakeMailer{}
	tenants := &fakeTenantLookup{
		brandings: map[string]tenant.BrandingWithStatus{
			t1: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-1", NomComercial: "Club 1", ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "ca"}},
			t2: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-2", NomComercial: "Club 2", ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "es"}},
		},
		coaches: map[string]map[string]tenant.Coach{
			t1: {
				adminID:         {ID: adminID, Nom: "Marta", Cognoms: "Soler", Actiu: true, IsTenantAdmin: true},
				coachBID:        {ID: coachBID, Nom: "Pau", Cognoms: "Ribas", Actiu: true, IsTenantAdmin: false},
				inactiveCoachID: {ID: inactiveCoachID, Nom: "Joan", Cognoms: "Inactiu", Actiu: false, IsTenantAdmin: false},
			},
			t2: {
				otherTenantCoachID: {ID: otherTenantCoachID, Nom: "Extern", Cognoms: "Club", Actiu: true, IsTenantAdmin: true},
			},
		},
	}

	svc := NewService(repo, tenants, mail, "http://localhost:5173")
	return svc, repo, mail, t1, t2, adminID, coachBID, inactiveCoachID, otherTenantCoachID
}

func TestAthleteCreateScopingAndValidations(t *testing.T) {
	ctx := context.Background()
	svc, _, mail, t1, t2, adminID, coachBID, inactiveCoachID, otherTenantCoachID := setupAthleteTestEnv()

	admin := authctx.AuthUser{ID: adminID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coachB := authctx.AuthUser{ID: coachBID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}
	otherAdmin := authctx.AuthUser{ID: otherTenantCoachID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2}

	badDate := "14/99/2020"
	if _, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom: "Bad", Email: "bad@club.cat", TemporaryPassword: "password123", DataNaixement: &badDate,
	}); err == nil {
		t.Fatal("expected validation error for invalid birth date")
	}

	// Inactive coach rejected
	if _, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom: "InactiveCoach", Email: "ic@club.cat", TemporaryPassword: "password123", CoachID: &inactiveCoachID,
	}); err == nil {
		t.Fatal("expected validation error for inactive coach")
	}

	// Cross-tenant coach rejected with 404
	if _, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom: "Cross", Email: "cross@club.cat", TemporaryPassword: "password123", CoachID: &otherTenantCoachID,
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant coach, got %v", err)
	}

	// Standard coach cannot assign to another coach
	if _, err := svc.CreateAthlete(ctx, coachB, CreateAthleteRequest{
		Nom: "Nope", Email: "nope@club.cat", TemporaryPassword: "password123", CoachID: &adminID,
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden when standard coach assigns another coach, got %v", err)
	}

	birth := "1994-05-14"
	laia, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom:               "Laia",
		Cognoms:           "Pujol",
		Email:             "LAIA@club.cat",
		DataNaixement:     &birth,
		NotesEntrenador:   "Nota secreta molt privada",
		TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if laia.Email != "laia@club.cat" || laia.CoachID != adminID || laia.PausatFacturacio == nil {
		t.Fatalf("unexpected created athlete: %+v", laia)
	}
	if len(mail.welcomes) != 1 || mail.welcomes[0] != "laia@club.cat" {
		t.Fatalf("expected welcome email sent, got %v", mail.welcomes)
	}

	// Duplicate email returns 409 EMAIL_TAKEN
	if _, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom: "Dup", Email: "laia@club.cat", TemporaryPassword: "password123",
	}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}

	// Standard coach creates own athlete
	oriol, err := svc.CreateAthlete(ctx, coachB, CreateAthleteRequest{
		Nom: "Oriol", Email: "oriol@club.cat", TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("coach create failed: %v", err)
	}
	if oriol.CoachID != coachBID || oriol.PausatFacturacio != nil {
		t.Fatalf("expected self-assigned athlete with nil pausat_facturacio for standard coach, got %+v", oriol)
	}

	// Visibility scoping
	listB, err := svc.ListAthletes(ctx, coachB, ListFilter{Page: 1, PageSize: 10})
	if err != nil || listB.Total != 1 || listB.Items[0].ID != oriol.ID {
		t.Fatalf("standard coach should only see assigned athlete, got %+v err=%v", listB, err)
	}
	if _, err := svc.GetAthlete(ctx, coachB, laia.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for unassigned athlete in same tenant, got %v", err)
	}
	if _, err := svc.GetAthlete(ctx, otherAdmin, laia.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant athlete, got %v", err)
	}

	// Ownership checker for US-ATH-08
	assigned, err := svc.IsCoachAssignedToAthleteUser(ctx, t1, coachBID, oriol.UserID)
	if err != nil || !assigned {
		t.Fatalf("expected coachB assigned to oriol, got assigned=%v err=%v", assigned, err)
	}
	assigned, err = svc.IsCoachAssignedToAthleteUser(ctx, t1, coachBID, laia.UserID)
	if err != nil || assigned {
		t.Fatalf("expected coachB NOT assigned to laia, got assigned=%v err=%v", assigned, err)
	}
}

func TestAthleteStatusReassignBillingAndSelfProfile(t *testing.T) {
	ctx := context.Background()
	svc, _, _, t1, _, adminID, coachBID, _, _ := setupAthleteTestEnv()
	admin := authctx.AuthUser{ID: adminID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coachB := authctx.AuthUser{ID: coachBID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}

	ath, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom:               "Laia",
		Cognoms:           "Pujol",
		Email:             "laia@club.cat",
		NotesEntrenador:   "SECRET_COACH_NOTE_XYZ",
		TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Deactivation requires confirm: true and valid closed reason
	f := false
	if _, err := svc.UpdateAthleteStatus(ctx, admin, ath.ID, UpdateAthleteStatusRequest{Actiu: &f, Confirm: false}); err == nil {
		t.Fatal("expected error without confirm: true")
	}
	badReason := "vacances"
	if _, err := svc.UpdateAthleteStatus(ctx, admin, ath.ID, UpdateAthleteStatusRequest{Actiu: &f, Confirm: true, Motiu: &badReason}); err == nil {
		t.Fatal("expected error for invalid deactivation reason")
	}
	lesio := ReasonLesio
	deact, err := svc.UpdateAthleteStatus(ctx, admin, ath.ID, UpdateAthleteStatusRequest{
		Actiu: &f, Confirm: true, Motiu: &lesio, Observacions: "Turmell",
	})
	if err != nil || deact.Actiu {
		t.Fatalf("deactivate failed: %+v err=%v", deact, err)
	}

	// Reassign coach (blocked for standard coach)
	if _, err := svc.ReassignCoach(ctx, coachB, ath.ID, ReassignAthleteCoachRequest{NewCoachID: coachBID}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("standard coach cannot reassign, got %v", err)
	}
	reassigned, err := svc.ReassignCoach(ctx, admin, ath.ID, ReassignAthleteCoachRequest{NewCoachID: coachBID, Observacions: "Canvi grup"})
	if err != nil || reassigned.CoachID != coachBID {
		t.Fatalf("reassign failed: %+v err=%v", reassigned, err)
	}

	hist, err := svc.ListStatusHistory(ctx, admin, ath.ID)
	if err != nil || len(hist.Items) != 3 || hist.Items[0].Accio != ActionCoachReassigned || hist.Items[1].Accio != ActionDeactivated {
		t.Fatalf("unexpected history: %+v err=%v", hist, err)
	}

	// Billing admin only
	if _, err := svc.GetAthleteBilling(ctx, coachB, ath.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("standard coach cannot access admin billing, got %v", err)
	}
	badIBAN := "NOT-AN-IBAN"
	paused := true
	if _, err := svc.UpdateAthleteBilling(ctx, admin, ath.ID, UpdateAthleteBillingRequest{
		Fiscal: &AthleteFiscalData{
			NomFiscal: "Laia", TipusIDFiscal: FiscalIDTypeNIF, Pais: "ES",
		},
		FormaPagament:    PaymentSEPA,
		IBAN:             &badIBAN,
		PausatFacturacio: &paused,
	}); err == nil {
		t.Fatal("expected IBAN validation error")
	}
	goodIBAN := "es91 2100 0418 4502 0005 1332"
	billing, err := svc.UpdateAthleteBilling(ctx, admin, ath.ID, UpdateAthleteBillingRequest{
		Fiscal: &AthleteFiscalData{
			NomFiscal: "Laia Pujol Ferrer", TipusIDFiscal: FiscalIDTypeNIF, NIFCIF: "12345678Z",
			Adreca: "C/ Major 1", CP: "08470", Poblacio: "Sant Celoni", Provincia: "Barcelona", Pais: "ES", Telefon: "600111222",
		},
		FormaPagament:    PaymentSEPA,
		IBAN:             &goodIBAN,
		PausatFacturacio: &paused,
	})
	if err != nil || !billing.PausatFacturacio || billing.PausatFacturacioAt == nil || billing.PausatFacturacioByNom == nil || *billing.IBAN != "ES9121000418450200051332" {
		t.Fatalf("unexpected billing: %+v err=%v", billing, err)
	}

	// Self billing profile (athlete only, no notes_entrenador, no iban)
	athleteUser := authctx.AuthUser{ID: ath.UserID, Role: authctx.RoleAthlete, TenantID: &t1}
	self, err := svc.UpdateMyBillingProfile(ctx, athleteUser, UpdateAthleteSelfFiscalRequest{
		Fiscal: &AthleteFiscalData{
			NomFiscal: "Laia Pujol", TipusIDFiscal: FiscalIDTypeNIF, NIFCIF: "12345678Z",
			Adreca: "Nova adreça 5", CP: "08001", Poblacio: "Barcelona", Provincia: "Barcelona", Pais: "ES", Telefon: "699888777",
		},
	})
	if err != nil || self.Fiscal.Poblacio != "Barcelona" || !self.PausatFacturacio {
		t.Fatalf("self billing update failed: %+v err=%v", self, err)
	}
	raw, _ := json.Marshal(self)
	if strings.Contains(string(raw), "SECRET_COACH_NOTE_XYZ") || strings.Contains(string(raw), "notes_entrenador") || strings.Contains(string(raw), "iban") {
		t.Fatalf("sensitive field leaked in self billing profile JSON: %s", string(raw))
	}
}

type stubQuotaValidator struct {
	validID string
}

func (s stubQuotaValidator) ValidateQuotaArticle(_ context.Context, _, articleID string) error {
	if articleID != s.validID {
		return errors.New("invalid quota article")
	}
	return nil
}

func TestAthleteBillingQuotaValidation(t *testing.T) {
	svc, _, _, t1, _, adminID, _, _, _ := setupAthleteTestEnv()
	validQuota := uuid.NewString()
	invalidQuota := uuid.NewString()
	svc.SetQuotaValidator(stubQuotaValidator{validID: validQuota})
	admin := authctx.AuthUser{ID: adminID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	ctx := context.Background()

	ath, err := svc.CreateAthlete(ctx, admin, CreateAthleteRequest{
		Nom:               "Quota",
		Cognoms:           "Test",
		Email:             "quota.test@example.com",
		TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("create athlete: %v", err)
	}
	paused := false
	if _, err := svc.UpdateAthleteBilling(ctx, admin, ath.ID, UpdateAthleteBillingRequest{
		Fiscal: &AthleteFiscalData{
			NomFiscal: "Quota Test", TipusIDFiscal: FiscalIDTypeNIF, NIFCIF: "12345678Z", Pais: "ES",
		},
		FormaPagament:    PaymentTransferencia,
		ArticleQuotaID:   &invalidQuota,
		PausatFacturacio: &paused,
	}); err == nil {
		t.Fatal("expected validation error for invalid quota article")
	}
	billing, err := svc.UpdateAthleteBilling(ctx, admin, ath.ID, UpdateAthleteBillingRequest{
		Fiscal: &AthleteFiscalData{
			NomFiscal: "Quota Test", TipusIDFiscal: FiscalIDTypeNIF, NIFCIF: "12345678Z", Pais: "ES",
		},
		FormaPagament:    PaymentTransferencia,
		ArticleQuotaID:   &validQuota,
		PausatFacturacio: &paused,
	})
	if err != nil || billing.ArticleQuotaID == nil || *billing.ArticleQuotaID != validQuota {
		t.Fatalf("expected valid quota saved, got %+v err=%v", billing, err)
	}
}
