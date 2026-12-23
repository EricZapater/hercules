package form

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/storage"
	"hercules/backend/internal/tenant"
)

type fakeTenantLookup struct {
	byNomWeb map[string]tenant.PublicTenantInfo
	coaches  map[string][]tenant.Coach
}

func (f *fakeTenantLookup) GetActiveTenantByNomWeb(_ context.Context, nomWeb string) (tenant.PublicTenantInfo, error) {
	info, ok := f.byNomWeb[nomWeb]
	if !ok {
		return tenant.PublicTenantInfo{}, tenant.ErrNotFound
	}
	return info, nil
}

func (f *fakeTenantLookup) ListActiveCoaches(_ context.Context, tenantID string) ([]tenant.Coach, error) {
	out := make([]tenant.Coach, 0)
	for _, c := range f.coaches[tenantID] {
		if c.Actiu {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeTenantLookup) GetCoach(_ context.Context, tenantID, coachID string) (tenant.Coach, error) {
	for _, c := range f.coaches[tenantID] {
		if c.ID == coachID {
			return c, nil
		}
	}
	return tenant.Coach{}, tenant.ErrNotFound
}

type fakeAthleteIntegrator struct {
	mu           sync.Mutex
	byUser       map[string]athlete.Ref
	coachByAthID map[string]string
	emails       map[string]bool
	lastCreate   athlete.CreateAthleteRequest
}

func (f *fakeAthleteIntegrator) GetRefByUserID(_ context.Context, tenantID, userID string) (athlete.Ref, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ref, ok := f.byUser[tenantID+"|"+userID]; ok {
		return ref, nil
	}
	return athlete.Ref{}, athlete.ErrNotFound
}

func (f *fakeAthleteIntegrator) GetCoachIDsByAthleteIDs(_ context.Context, _ string, athleteIDs []string) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]string)
	for _, id := range athleteIDs {
		if c, ok := f.coachByAthID[id]; ok {
			out[id] = c
		}
	}
	return out, nil
}

func (f *fakeAthleteIntegrator) CreateAthlete(_ context.Context, actor authctx.AuthUser, req athlete.CreateAthleteRequest) (athlete.AthleteDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if f.emails[email] {
		return athlete.AthleteDetail{}, athlete.ErrEmailTaken
	}
	f.lastCreate = req
	id := uuid.NewString()
	f.emails[email] = true
	cid := actor.ID
	if req.CoachID != nil && *req.CoachID != "" {
		cid = *req.CoachID
	}
	f.coachByAthID[id] = cid
	return athlete.AthleteDetail{
		ID: id, Email: email, Nom: req.Nom, CoachID: cid,
	}, nil
}

type fakeCoverUploader struct {
	err error
}

func (f *fakeCoverUploader) UploadFormCover(_ context.Context, tenantID string, _ []byte) (storage.UploadResult, error) {
	if f.err != nil {
		return storage.UploadResult{}, f.err
	}
	key := "tenants/" + tenantID + "/form/cover.png"
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

type sentFormMail struct {
	to, lang, title, respondentName, respondentEmail, url string
}

type fakeFormMailer struct {
	mu   sync.Mutex
	sent []sentFormMail
}

func (m *fakeFormMailer) SendFormResponseNotification(to, _, lang, formTitle, respondentName, respondentEmail, responsesURL string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentFormMail{
		to: to, lang: lang, title: formTitle, respondentName: respondentName, respondentEmail: respondentEmail, url: responsesURL,
	})
}

type memFormRepo struct {
	mu        sync.Mutex
	forms     map[string]FormRecord
	responses map[string]ResponseRecord
	nomWebByT map[string]string
}

func newMemFormRepo(nomWebByT map[string]string) *memFormRepo {
	return &memFormRepo{
		forms:     make(map[string]FormRecord),
		responses: make(map[string]ResponseRecord),
		nomWebByT: nomWebByT,
	}
}

func (m *memFormRepo) countRespLocked(tenantID, formID string) (total, pending int) {
	for _, r := range m.responses {
		if r.TenantID == tenantID && r.FormID == formID {
			total++
			if r.Estat == ResponseStatusPendent {
				pending++
			}
		}
	}
	return
}

func (m *memFormRepo) hydrateLocked(rec FormRecord) FormRecord {
	total, pending := m.countRespLocked(rec.TenantID, rec.ID)
	rec.QuestionsCount = len(rec.Questions)
	rec.ResponsesCount = total
	rec.PendingResponsesCount = pending
	rec.StructureLocked = total > 0
	return rec
}

func (m *memFormRepo) ListForms(_ context.Context, tenantID string, f ListFormsFilter) ([]FormSummary, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	search := strings.ToLower(strings.TrimSpace(f.Search))
	out := make([]FormSummary, 0)
	for _, rec := range m.forms {
		if rec.TenantID != tenantID {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(rec.Titol), search) {
			continue
		}
		if f.Actiu != nil && rec.Actiu != *f.Actiu {
			continue
		}
		out = append(out, m.hydrateLocked(rec).FormSummary)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	total := len(out)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []FormSummary{}, total, nil
	}
	end := min(start+f.PageSize, total)
	return out[start:end], total, nil
}

func (m *memFormRepo) GetFormByID(_ context.Context, tenantID, formID string) (FormRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[formID]
	if !ok || rec.TenantID != tenantID {
		return FormRecord{}, ErrNotFound
	}
	return m.hydrateLocked(rec), nil
}

func (m *memFormRepo) GetActiveFormBySlug(_ context.Context, tenantID, slug string) (FormRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rec := range m.forms {
		if rec.TenantID == tenantID && strings.EqualFold(rec.Slug, slug) && rec.Actiu {
			return m.hydrateLocked(rec), nil
		}
	}
	return FormRecord{}, ErrNotFound
}

func (m *memFormRepo) CreateForm(_ context.Context, p CreateFormParams) (FormRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rec := range m.forms {
		if rec.TenantID == p.TenantID && strings.EqualFold(rec.Slug, p.Slug) {
			return FormRecord{}, ErrSlugTaken
		}
	}
	now := time.Now().UTC()
	id := uuid.NewString()
	qs := make([]FormQuestion, len(p.Questions))
	for i, q := range p.Questions {
		q.ID = uuid.NewString()
		qs[i] = q
	}
	rec := FormRecord{
		FormDetail: FormDetail{
			FormSummary: FormSummary{
				ID: id, TenantID: p.TenantID, NomWeb: m.nomWebByT[p.TenantID], Slug: p.Slug,
				Titol: p.Titol, Descripcio: p.Descripcio, Actiu: p.Actiu,
				NotificarEntrenadors: p.NotificarEntrenadors, CreatedAt: now, UpdatedAt: now,
			},
			Questions: qs,
		},
	}
	m.forms[id] = rec
	return m.hydrateLocked(rec), nil
}

func (m *memFormRepo) UpdateForm(_ context.Context, p UpdateFormParams) (FormRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[p.FormID]
	if !ok || rec.TenantID != p.TenantID {
		return FormRecord{}, ErrNotFound
	}
	for id, other := range m.forms {
		if id != p.FormID && other.TenantID == p.TenantID && strings.EqualFold(other.Slug, p.Slug) {
			return FormRecord{}, ErrSlugTaken
		}
	}
	if p.UpdateQuestions {
		total, _ := m.countRespLocked(p.TenantID, p.FormID)
		if total > 0 {
			return FormRecord{}, ErrFormHasResponses
		}
		qs := make([]FormQuestion, len(p.Questions))
		for i, q := range p.Questions {
			if q.ID == "" {
				q.ID = uuid.NewString()
			}
			qs[i] = q
		}
		rec.Questions = qs
	}
	rec.Slug = p.Slug
	rec.Titol = p.Titol
	rec.Descripcio = p.Descripcio
	rec.Actiu = p.Actiu
	rec.NotificarEntrenadors = p.NotificarEntrenadors
	rec.UpdatedAt = time.Now().UTC()
	m.forms[p.FormID] = rec
	return m.hydrateLocked(rec), nil
}

func (m *memFormRepo) UpdateFormStatus(_ context.Context, tenantID, formID string, actiu bool) (FormSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[formID]
	if !ok || rec.TenantID != tenantID {
		return FormSummary{}, ErrNotFound
	}
	rec.Actiu = actiu
	rec.UpdatedAt = time.Now().UTC()
	m.forms[formID] = rec
	return m.hydrateLocked(rec).FormSummary, nil
}

func (m *memFormRepo) DeleteForm(_ context.Context, tenantID, formID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[formID]
	if !ok || rec.TenantID != tenantID {
		return ErrNotFound
	}
	if total, _ := m.countRespLocked(tenantID, formID); total > 0 {
		return ErrFormHasResponses
	}
	delete(m.forms, formID)
	return nil
}

func (m *memFormRepo) UpdateFormCover(_ context.Context, tenantID, formID, coverURL, coverKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[formID]
	if !ok || rec.TenantID != tenantID {
		return ErrNotFound
	}
	rec.ImatgePortadaURL = &coverURL
	rec.ImatgePortadaKey = &coverKey
	m.forms[formID] = rec
	return nil
}

func (m *memFormRepo) ClearFormCover(_ context.Context, tenantID, formID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.forms[formID]
	if !ok || rec.TenantID != tenantID {
		return ErrNotFound
	}
	rec.ImatgePortadaURL = nil
	rec.ImatgePortadaKey = nil
	m.forms[formID] = rec
	return nil
}

func (m *memFormRepo) CloneForm(_ context.Context, tenantID, formID string) (FormRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	orig, ok := m.forms[formID]
	if !ok || orig.TenantID != tenantID {
		return FormRecord{}, ErrNotFound
	}
	baseSlug := orig.Slug + "-copia"
	slug := baseSlug
	for i := 2; i < 50; i++ {
		clash := false
		for _, f := range m.forms {
			if f.TenantID == tenantID && strings.EqualFold(f.Slug, slug) {
				clash = true
				break
			}
		}
		if !clash {
			break
		}
		slug = baseSlug + "-" + string(rune('0'+i))
	}
	newID := uuid.NewString()
	now := time.Now().UTC()
	qs := make([]FormQuestion, len(orig.Questions))
	for i, q := range orig.Questions {
		q.ID = uuid.NewString()
		qs[i] = q
	}
	cloned := FormRecord{
		FormDetail: FormDetail{
			FormSummary: FormSummary{
				ID: newID, TenantID: tenantID, NomWeb: orig.NomWeb, Slug: slug,
				Titol: orig.Titol + " (còpia)", Descripcio: orig.Descripcio,
				ImatgePortadaURL: orig.ImatgePortadaURL, Actiu: false,
				NotificarEntrenadors: orig.NotificarEntrenadors, CreatedAt: now, UpdatedAt: now,
			},
			Questions: qs,
		},
		ImatgePortadaKey: orig.ImatgePortadaKey,
	}
	m.forms[newID] = cloned
	return m.hydrateLocked(cloned), nil
}

func (m *memFormRepo) matchRespLocked(r ResponseRecord, tenantID, formID string, f ListResponsesFilter) bool {
	if r.TenantID != tenantID || r.FormID != formID {
		return false
	}
	if f.Estat != nil && *f.Estat != "" && r.Estat != *f.Estat {
		return false
	}
	if f.AssignedCoachID != nil && *f.AssignedCoachID != "" {
		if *f.AssignedCoachID == AssignedCoachUnassigned {
			if r.AssignedCoachID != nil {
				return false
			}
		} else if r.AssignedCoachID == nil || *r.AssignedCoachID != *f.AssignedCoachID {
			return false
		}
	}
	search := strings.ToLower(strings.TrimSpace(f.Search))
	if search != "" {
		hay := strings.ToLower(r.Nom + " " + r.Cognoms + " " + r.Email)
		if !strings.Contains(hay, search) {
			return false
		}
	}
	return true
}

func (m *memFormRepo) ListResponses(_ context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ResponseRecord, 0)
	for _, r := range m.responses {
		if m.matchRespLocked(r, tenantID, formID, f) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	total := len(out)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []ResponseRecord{}, total, nil
	}
	end := min(start+f.PageSize, total)
	return out[start:end], total, nil
}

func (m *memFormRepo) ListResponsesForExport(_ context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ResponseRecord, 0)
	for _, r := range m.responses {
		if m.matchRespLocked(r, tenantID, formID, f) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memFormRepo) GetResponseByID(_ context.Context, tenantID, formID, responseID string) (ResponseRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.responses[responseID]
	if !ok || r.TenantID != tenantID || r.FormID != formID {
		return ResponseRecord{}, ErrNotFound
	}
	return r, nil
}

func (m *memFormRepo) CreateResponse(_ context.Context, p CreateResponseParams) (ResponseRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.responses {
		if r.TenantID == p.TenantID && r.FormID == p.FormID && strings.EqualFold(r.Email, p.Email) {
			return ResponseRecord{}, ErrAlreadySubmitted
		}
	}
	now := time.Now().UTC()
	id := uuid.NewString()
	rec := ResponseRecord{
		ID: id, FormID: p.FormID, TenantID: p.TenantID,
		Nom: p.Nom, Cognoms: p.Cognoms, Email: p.Email,
		Estat: ResponseStatusPendent, AthleteID: p.AthleteID,
		Answers: p.Answers, CreatedAt: now, UpdatedAt: now,
	}
	m.responses[id] = rec
	return rec, nil
}

func (m *memFormRepo) UpdateResponse(_ context.Context, p UpdateResponseParams) (ResponseRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.responses[p.ResponseID]
	if !ok || r.TenantID != p.TenantID || r.FormID != p.FormID {
		return ResponseRecord{}, ErrNotFound
	}
	if p.Estat != nil {
		r.Estat = *p.Estat
	}
	if p.HasAssigned {
		r.AssignedCoachID = p.AssignedCoachID
	}
	if p.NotesInternes != nil {
		r.NotesInternes = *p.NotesInternes
	}
	r.UpdatedAt = time.Now().UTC()
	m.responses[p.ResponseID] = r
	return r, nil
}

func (m *memFormRepo) LinkResponseAthlete(_ context.Context, tenantID, formID, responseID, athleteID string) (ResponseRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.responses[responseID]
	if !ok || r.TenantID != tenantID || r.FormID != formID {
		return ResponseRecord{}, ErrNotFound
	}
	if r.AthleteID != nil && *r.AthleteID != "" {
		return ResponseRecord{}, ErrResponseAlreadyLinked
	}
	aid := athleteID
	r.AthleteID = &aid
	r.Estat = ResponseStatusAcceptat
	r.UpdatedAt = time.Now().UTC()
	m.responses[responseID] = r
	return r, nil
}

type testEnv struct {
	svc      *Service
	repo     *memFormRepo
	tenants  *fakeTenantLookup
	athletes *fakeAthleteIntegrator
	mailer   *fakeFormMailer
	t1, t2   string
	coach1   authctx.AuthUser
	coach2   authctx.AuthUser
	admin1   authctx.AuthUser
	coachT2  authctx.AuthUser
	ath1User authctx.AuthUser
	ath1ID   string
}

func newTestEnv() *testEnv {
	t1 := uuid.NewString()
	t2 := uuid.NewString()
	c1ID := uuid.NewString()
	c2ID := uuid.NewString()
	a1ID := uuid.NewString()
	cT2ID := uuid.NewString()
	athUserID := uuid.NewString()
	athID := uuid.NewString()
	logo := "/api/uploads/tenants/" + t1 + "/branding/logo.png"

	repo := newMemFormRepo(map[string]string{t1: "club-trail", t2: "other-club"})
	tenants := &fakeTenantLookup{
		byNomWeb: map[string]tenant.PublicTenantInfo{
			"club-trail": {
				TenantID: t1,
				Branding: tenant.PublicBranding{
					NomWeb: "club-trail", NomComercial: "Club Trail", LogoURL: &logo,
					ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "ca",
				},
			},
			"other-club": {
				TenantID: t2,
				Branding: tenant.PublicBranding{
					NomWeb: "other-club", NomComercial: "Other Club",
					ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "es",
				},
			},
		},
		coaches: map[string][]tenant.Coach{
			t1: {
				{ID: a1ID, Nom: "Anna", Cognoms: "Admin", Email: "anna@t1.cat", Idioma: "ca", IsTenantAdmin: true, Actiu: true},
				{ID: c1ID, Nom: "Marc", Cognoms: "Coach", Email: "marc@t1.cat", Idioma: "es", IsTenantAdmin: false, Actiu: true},
				{ID: c2ID, Nom: "Laura", Cognoms: "Inactiva", Email: "laura@t1.cat", Idioma: "en", IsTenantAdmin: false, Actiu: false},
			},
			t2: {
				{ID: cT2ID, Nom: "Joan", Cognoms: "T2", Email: "joan@t2.cat", Idioma: "ca", IsTenantAdmin: true, Actiu: true},
			},
		},
	}
	athletes := &fakeAthleteIntegrator{
		byUser: map[string]athlete.Ref{
			t1 + "|" + athUserID: {ID: athID, UserID: athUserID, TenantID: t1, Nom: "Marta", CoachID: c1ID, Actiu: true},
		},
		coachByAthID: map[string]string{athID: c1ID},
		emails:       map[string]bool{"marta@t1.cat": true},
	}
	mail := &fakeFormMailer{}
	svc := NewService(repo, tenants, athletes, &fakeCoverUploader{}, mail, "https://hercules.test")

	return &testEnv{
		svc: svc, repo: repo, tenants: tenants, athletes: athletes, mailer: mail,
		t1: t1, t2: t2,
		admin1:   authctx.AuthUser{ID: a1ID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1},
		coach1:   authctx.AuthUser{ID: c1ID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1},
		coach2:   authctx.AuthUser{ID: c2ID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1},
		coachT2:  authctx.AuthUser{ID: cT2ID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2},
		ath1User: authctx.AuthUser{ID: athUserID, Role: authctx.RoleAthlete, IsTenantAdmin: false, TenantID: &t1},
		ath1ID:   athID,
	}
}

func boolPtr(b bool) *bool { return &b }

func TestCreateCloneDeleteAndSlugConflict(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()

	// RBAC: athlete forbidden
	if _, err := env.svc.ListForms(ctx, env.ath1User, ListFormsFilter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for athlete, got %v", err)
	}

	// Auto-slug from title with accents
	created, err := env.svc.CreateForm(ctx, env.coach1, CreateFormRequest{
		Titol: "Inscripció Temporada 2026!",
		Questions: []FormQuestionInput{
			{Pregunta: "Objectiu?", Tipus: QuestionTypeText, Obligatori: true},
			{Pregunta: "Nivell", Tipus: QuestionTypeSelect, Opcions: []string{"Iniciació", "Avançat"}, Obligatori: true},
		},
	})
	if err != nil {
		t.Fatalf("create form: %v", err)
	}
	if created.Slug != "inscripcio-temporada-2026" {
		t.Fatalf("unexpected auto slug: %q", created.Slug)
	}

	// Duplicate slug inside same tenant -> ErrSlugTaken
	if _, err := env.svc.CreateForm(ctx, env.admin1, CreateFormRequest{
		Titol:     "Altre",
		Slug:      "inscripcio-temporada-2026",
		Questions: []FormQuestionInput{{Pregunta: "Q?", Tipus: QuestionTypeText, Obligatori: false}},
	}); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("expected ErrSlugTaken, got %v", err)
	}

	// Same slug allowed in another tenant
	other, err := env.svc.CreateForm(ctx, env.coachT2, CreateFormRequest{
		Titol:     "Altre tenant",
		Slug:      "inscripcio-temporada-2026",
		Questions: []FormQuestionInput{{Pregunta: "Q?", Tipus: QuestionTypeText, Obligatori: false}},
	})
	if err != nil {
		t.Fatalf("expected same slug allowed cross-tenant, got %v", err)
	}

	// Cross-tenant isolation -> ErrNotFound
	if _, err := env.svc.GetForm(ctx, env.coach1, other.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant, got %v", err)
	}

	// Clone creates inactive copy with 0 responses and unique slug
	cloned, err := env.svc.CloneForm(ctx, env.coach1, created.ID)
	if err != nil {
		t.Fatalf("clone form: %v", err)
	}
	if cloned.Actiu || cloned.Slug == created.Slug || len(cloned.Questions) != 2 {
		t.Fatalf("unexpected clone: %+v", cloned)
	}

	// Delete requires confirm=true
	if err := env.svc.DeleteForm(ctx, env.coach1, cloned.ID, false); err == nil {
		t.Fatalf("expected validation error without confirm=true")
	}
	if err := env.svc.DeleteForm(ctx, env.coach1, cloned.ID, true); err != nil {
		t.Fatalf("delete cloned form with 0 responses: %v", err)
	}

	// Select without options -> ValidationError
	if _, err := env.svc.CreateForm(ctx, env.coach1, CreateFormRequest{
		Titol:     "Bad select",
		Questions: []FormQuestionInput{{Pregunta: "Pick", Tipus: QuestionTypeSelect, Obligatori: true}},
	}); err == nil {
		t.Fatalf("expected validation error for select without options")
	}
}

func TestPublicSubmissionAllTypesAntiSpamAndStructuralLock(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	env.svc.SetRateLimiter(NewIPRateLimiter(2, time.Hour))

	form, err := env.svc.CreateForm(ctx, env.coach1, CreateFormRequest{
		Titol:                "Inscripció Completa",
		Actiu:                boolPtr(true),
		NotificarEntrenadors: boolPtr(true),
		Questions: []FormQuestionInput{
			{Pregunta: "Nom dorsal", Tipus: QuestionTypeText, Obligatori: true},
			{Pregunta: "Notes", Tipus: QuestionTypeTextarea, Obligatori: false},
			{Pregunta: "Hores", Tipus: QuestionTypeNumber, Obligatori: true},
			{Pregunta: "Nivell", Tipus: QuestionTypeSelect, Opcions: []string{"Baix", "Alt"}, Obligatori: true},
			{Pregunta: "Dies", Tipus: QuestionTypeMultiselect, Opcions: []string{"Dl", "Dm", "Ds"}, Obligatori: true},
			{Pregunta: "Federat", Tipus: QuestionTypeBoolean, Obligatori: true},
		},
	})
	if err != nil {
		t.Fatalf("create form: %v", err)
	}
	qs := form.Questions

	// Honeypot -> silent 201 without saving or notifying
	hp, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "1.1.1.1", nil, SubmitPublicFormRequest{
		Nom: "Bot", Email: "bot@spam.test", Website: "https://spam.example",
	})
	if err != nil || !hp.Submitted || hp.ResponseID != nil {
		t.Fatalf("expected silent honeypot discard, got %+v err=%v", hp, err)
	}
	if len(env.mailer.sent) != 0 {
		t.Fatalf("honeypot must not send emails")
	}

	// Authenticated same-tenant athlete -> linked athlete_id + notifications to active coaches only
	res1, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "2.2.2.2", &env.ath1User, SubmitPublicFormRequest{
		Nom:     "Marta",
		Cognoms: "Vila",
		Email:   "Marta@T1.cat",
		Answers: []FormAnswerInput{
			{QuestionID: qs[0].ID, Value: "MARTA"},
			{QuestionID: qs[1].ID, Value: "Sense lesions"},
			{QuestionID: qs[2].ID, Value: float64(8.5)},
			{QuestionID: qs[3].ID, Value: "Alt"},
			{QuestionID: qs[4].ID, Value: []any{"Dl", "Ds"}},
			{QuestionID: qs[5].ID, Value: true},
		},
	})
	if err != nil || res1.ResponseID == nil {
		t.Fatalf("submit response 1 failed: %v", err)
	}
	// Active coaches notified (Anna ca, Marc es); inactive Laura skipped
	if len(env.mailer.sent) != 2 {
		t.Fatalf("expected 2 coach notifications, got %d", len(env.mailer.sent))
	}
	langs := []string{env.mailer.sent[0].lang, env.mailer.sent[1].lang}
	sort.Strings(langs)
	if !slices.Equal(langs, []string{"ca", "es"}) {
		t.Fatalf("expected ca & es coach notifications, got %v", langs)
	}

	detail, err := env.svc.GetResponse(ctx, env.coach1, form.ID, *res1.ResponseID)
	if err != nil {
		t.Fatalf("get response: %v", err)
	}
	if detail.AthleteID == nil || *detail.AthleteID != env.ath1ID || !detail.CanViewAthlete {
		t.Fatalf("expected linked athlete visible to assigned coach, got %+v", detail)
	}

	// Duplicate email -> ErrAlreadySubmitted (409 FORM_ALREADY_SUBMITTED)
	if _, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "2.2.2.2", nil, SubmitPublicFormRequest{
		Nom: "Marta", Email: "marta@t1.cat",
		Answers: []FormAnswerInput{
			{QuestionID: qs[0].ID, Value: "X"},
			{QuestionID: qs[2].ID, Value: float64(5)},
			{QuestionID: qs[3].ID, Value: "Baix"},
			{QuestionID: qs[4].ID, Value: []any{"Dm"}},
			{QuestionID: qs[5].ID, Value: false},
		},
	}); !errors.Is(err, ErrAlreadySubmitted) {
		t.Fatalf("expected ErrAlreadySubmitted, got %v", err)
	}

	// Cross-tenant authenticated user ignored silently (no athlete link)
	otherAthUser := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleAthlete, TenantID: &env.t2}
	res2, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "3.3.3.3", &otherAthUser, SubmitPublicFormRequest{
		Nom: "Pol", Email: "pol@extern.cat",
		Answers: []FormAnswerInput{
			{QuestionID: qs[0].ID, Value: "POL"},
			{QuestionID: qs[2].ID, Value: float64(6)},
			{QuestionID: qs[3].ID, Value: "Baix"},
			{QuestionID: qs[4].ID, Value: []any{"Dl"}},
			{QuestionID: qs[5].ID, Value: false},
		},
	})
	if err != nil {
		t.Fatalf("submit response 2 failed: %v", err)
	}
	detail2, _ := env.svc.GetResponse(ctx, env.coach1, form.ID, *res2.ResponseID)
	if detail2.AthleteID != nil {
		t.Fatalf("cross-tenant session must NOT link athlete_id")
	}

	// Rate limit exceeded on 3rd attempt from 2.2.2.2
	if _, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "2.2.2.2", nil, SubmitPublicFormRequest{
		Nom: "Spam", Email: "spam3@test.cat",
	}); !errors.Is(err, ErrRateLimitExceeded) {
		t.Fatalf("expected ErrRateLimitExceeded, got %v", err)
	}

	// Q4-B: Structural edit blocked once form has responses
	modQs := []FormQuestionInput{{Pregunta: "Nova pregunta", Tipus: QuestionTypeText, Obligatori: true}}
	if _, err := env.svc.UpdateForm(ctx, env.coach1, form.ID, UpdateFormRequest{
		Titol:                "Nou títol",
		Slug:                 form.Slug,
		Actiu:                boolPtr(true),
		NotificarEntrenadors: boolPtr(true),
		Questions:            modQs,
	}); !errors.Is(err, ErrFormHasResponses) {
		t.Fatalf("expected ErrFormHasResponses on structural edit, got %v", err)
	}

	// Q4-B: Metadata-only update allowed
	updated, err := env.svc.UpdateForm(ctx, env.coach1, form.ID, UpdateFormRequest{
		Titol:                "Inscripció Actualitzada",
		Slug:                 form.Slug,
		Descripcio:           "Nova descripció",
		Actiu:                boolPtr(true),
		NotificarEntrenadors: boolPtr(false),
	})
	if err != nil || updated.Titol != "Inscripció Actualitzada" || !updated.StructureLocked {
		t.Fatalf("expected metadata update to succeed with structure_locked=true, got %+v err=%v", updated, err)
	}

	// Q4-B: Delete blocked when responses exist
	if err := env.svc.DeleteForm(ctx, env.coach1, form.ID, true); !errors.Is(err, ErrFormHasResponses) {
		t.Fatalf("expected ErrFormHasResponses on delete, got %v", err)
	}
}

func TestCSVOGAndCreateAthleteFromResponse(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()

	form, err := env.svc.CreateForm(ctx, env.coach1, CreateFormRequest{
		Titol:      `Form <script>alert(1)</script>`,
		Slug:       "og-csv-test",
		Descripcio: `Desc "quoted"`,
		Questions: []FormQuestionInput{
			{Pregunta: "Comentari", Tipus: QuestionTypeText, Obligatori: false},
		},
	})
	if err != nil {
		t.Fatalf("create form: %v", err)
	}

	// OG fallback to tenant logo + XSS escaping
	ogHTML, err := env.svc.GetPublicFormShareHTML(ctx, "club-trail", form.Slug)
	if err != nil {
		t.Fatalf("share html: %v", err)
	}
	if strings.Contains(ogHTML, "<script>") || !strings.Contains(ogHTML, "og:image") || !strings.Contains(ogHTML, "branding/logo.png") {
		t.Fatalf("unexpected OG HTML: %s", ogHTML)
	}

	// Submit response with CSV formula injection payload
	sub, err := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "9.9.9.9", nil, SubmitPublicFormRequest{
		Nom:     "=CMD|' /C calc'!A0",
		Cognoms: "Casals",
		Email:   "pol.casals@example.com",
		Answers: []FormAnswerInput{{QuestionID: form.Questions[0].ID, Value: "+SUM(1,2)"}},
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}

	// CSV export has BOM + neutralized formulas
	_, csvData, err := env.svc.ExportResponsesCSV(ctx, env.coach1, form.ID, ListResponsesFilter{})
	if err != nil {
		t.Fatalf("export csv: %v", err)
	}
	if !bytes.HasPrefix(csvData, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM prefix")
	}
	csvStr := string(csvData)
	if !strings.Contains(csvStr, "'=CMD|") || !strings.Contains(csvStr, "'+SUM(1,2)") {
		t.Fatalf("expected CSV formula injection neutralization, got:\n%s", csvStr)
	}

	// Create athlete from response forces coach_id=actor.ID for standard coach (Q3-A)
	otherCoachID := env.admin1.ID
	resAth, err := env.svc.CreateAthleteFromResponse(ctx, env.coach1, form.ID, *sub.ResponseID, CreateAthleteFromResponseRequest{
		Nom:               "Pol",
		Cognoms:           "Casals",
		Email:             "pol.casals@example.com",
		TemporaryPassword: "TempPassword123",
		CoachID:           &otherCoachID,
	})
	if err != nil {
		t.Fatalf("create athlete from response: %v", err)
	}
	if env.athletes.lastCreate.CoachID == nil || *env.athletes.lastCreate.CoachID != env.coach1.ID {
		t.Fatalf("expected standard coach forced to assign self, got %v", env.athletes.lastCreate.CoachID)
	}
	if resAth.Response.Estat != ResponseStatusAcceptat || resAth.Response.AthleteID == nil {
		t.Fatalf("expected response linked and set to acceptat, got %+v", resAth.Response)
	}

	// Calling again -> ErrResponseAlreadyLinked
	if _, err := env.svc.CreateAthleteFromResponse(ctx, env.coach1, form.ID, *sub.ResponseID, CreateAthleteFromResponseRequest{
		Nom: "Pol", Email: "pol2@example.com", TemporaryPassword: "TempPassword123",
	}); !errors.Is(err, ErrResponseAlreadyLinked) {
		t.Fatalf("expected ErrResponseAlreadyLinked, got %v", err)
	}

	// Email already taken on another unlinked response -> ErrEmailTaken
	sub2, _ := env.svc.SubmitPublicForm(ctx, "club-trail", form.Slug, "8.8.8.8", nil, SubmitPublicFormRequest{
		Nom: "Marta", Email: "marta@t1.cat",
	})
	if _, err := env.svc.CreateAthleteFromResponse(ctx, env.coach1, form.ID, *sub2.ResponseID, CreateAthleteFromResponseRequest{
		Nom: "Marta", Email: "marta@t1.cat", TemporaryPassword: "TempPassword123",
	}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}
