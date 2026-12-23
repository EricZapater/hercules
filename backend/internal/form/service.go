package form

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/mailer"
	"hercules/backend/internal/shared/storage"
	"hercules/backend/internal/tenant"
)

var slugRe = regexp.MustCompile(`^[a-z0-9-]+$`)

// TenantLookup accedeix a dades de tenant sempre via tenant.Service.
type TenantLookup interface {
	GetActiveTenantByNomWeb(ctx context.Context, nomWeb string) (tenant.PublicTenantInfo, error)
	ListActiveCoaches(ctx context.Context, tenantID string) ([]tenant.Coach, error)
	GetCoach(ctx context.Context, tenantID, coachID string) (tenant.Coach, error)
}

// AthleteIntegrator accedeix a dades/altes d'atleta sempre via athlete.Service.
type AthleteIntegrator interface {
	GetRefByUserID(ctx context.Context, tenantID, userID string) (athlete.Ref, error)
	GetCoachIDsByAthleteIDs(ctx context.Context, tenantID string, athleteIDs []string) (map[string]string, error)
	CreateAthlete(ctx context.Context, actor authctx.AuthUser, req athlete.CreateAthleteRequest) (athlete.AthleteDetail, error)
}

// CoverUploader puja portades de formulari a Cloudflare R2 o disc local en dev.
type CoverUploader interface {
	UploadFormCover(ctx context.Context, tenantID string, data []byte) (storage.UploadResult, error)
}

type Service struct {
	repo        Repository
	tenants     TenantLookup
	athletes    AthleteIntegrator
	uploader    CoverUploader
	mailer      mailer.FormNotifier
	rateLimiter *IPRateLimiter
	frontendURL string
}

func NewService(
	repo Repository,
	tenants TenantLookup,
	athletes AthleteIntegrator,
	uploader CoverUploader,
	mailNotifier mailer.FormNotifier,
	frontendURL string,
) *Service {
	return &Service{
		repo:        repo,
		tenants:     tenants,
		athletes:    athletes,
		uploader:    uploader,
		mailer:      mailNotifier,
		rateLimiter: NewIPRateLimiter(DefaultRateLimitMax, DefaultRateLimitWindow),
		frontendURL: strings.TrimRight(frontendURL, "/"),
	}
}

func (s *Service) SetRateLimiter(rl *IPRateLimiter) {
	if rl != nil {
		s.rateLimiter = rl
	}
}

func requireCoach(actor authctx.AuthUser) (string, error) {
	if actor.Role != authctx.RoleCoach || actor.TenantID == nil || *actor.TenantID == "" {
		return "", ErrForbidden
	}
	return *actor.TenantID, nil
}

// --- Públic ---

func (s *Service) GetPublicForm(ctx context.Context, nomWeb, slug string) (PublicFormResponse, error) {
	tenantInfo, err := s.tenants.GetActiveTenantByNomWeb(ctx, nomWeb)
	if err != nil {
		return PublicFormResponse{}, ErrNotFound
	}
	rec, err := s.repo.GetActiveFormBySlug(ctx, tenantInfo.TenantID, strings.TrimSpace(strings.ToLower(slug)))
	if err != nil {
		return PublicFormResponse{}, ErrNotFound
	}
	return PublicFormResponse{
		Tenant: tenantInfo.Branding,
		Form: PublicFormDetail{
			ID:               rec.ID,
			Slug:             rec.Slug,
			Titol:            rec.Titol,
			Descripcio:       rec.Descripcio,
			ImatgePortadaURL: rec.ImatgePortadaURL,
			Questions:        rec.Questions,
		},
	}, nil
}

func (s *Service) GetPublicFormShareHTML(ctx context.Context, nomWeb, slug string) (string, error) {
	pub, err := s.GetPublicForm(ctx, nomWeb, slug)
	if err != nil {
		return "", err
	}
	imgURL := ""
	if pub.Form.ImatgePortadaURL != nil && *pub.Form.ImatgePortadaURL != "" {
		imgURL = s.absoluteURL(*pub.Form.ImatgePortadaURL)
	} else if pub.Tenant.LogoURL != nil && *pub.Tenant.LogoURL != "" {
		imgURL = s.absoluteURL(*pub.Tenant.LogoURL)
	}
	redirectURL := fmt.Sprintf("%s/t/%s/forms/%s", s.frontendURL, pub.Tenant.NomWeb, pub.Form.Slug)
	desc := strings.TrimSpace(pub.Form.Descripcio)
	if desc == "" {
		desc = pub.Tenant.NomComercial
	}
	return RenderShareHTML(SharePageData{
		Title:       pub.Form.Titol,
		Description: desc,
		ImageURL:    imgURL,
		Canonical:   redirectURL,
		RedirectURL: redirectURL,
		SiteName:    pub.Tenant.NomComercial,
	})
}

func (s *Service) SubmitPublicForm(
	ctx context.Context,
	nomWeb, slug, clientIP string,
	optionalActor *authctx.AuthUser,
	req SubmitPublicFormRequest,
) (SubmitPublicFormResponse, error) {
	// Honeypot (Q5-B): si ve omplert, descartem silenciosament sense tocar BD ni notificar.
	if strings.TrimSpace(req.Website) != "" {
		return SubmitPublicFormResponse{Submitted: true, ResponseID: nil}, nil
	}

	normSlug := strings.TrimSpace(strings.ToLower(slug))
	rateKey := strings.TrimSpace(strings.ToLower(nomWeb)) + ":" + normSlug
	if !s.rateLimiter.Allow(rateKey, clientIP) {
		return SubmitPublicFormResponse{}, ErrRateLimitExceeded
	}

	tenantInfo, err := s.tenants.GetActiveTenantByNomWeb(ctx, nomWeb)
	if err != nil {
		return SubmitPublicFormResponse{}, ErrNotFound
	}
	rec, err := s.repo.GetActiveFormBySlug(ctx, tenantInfo.TenantID, normSlug)
	if err != nil {
		return SubmitPublicFormResponse{}, ErrNotFound
	}

	fields := make(map[string]string)
	nom := strings.TrimSpace(req.Nom)
	cognoms := strings.TrimSpace(req.Cognoms)
	email := strings.TrimSpace(strings.ToLower(req.Email))

	if nom == "" || len([]rune(nom)) > 100 {
		fields["nom"] = "Must be between 1 and 100 characters"
	}
	if len([]rune(cognoms)) > 150 {
		fields["cognoms"] = "Must be at most 150 characters"
	}
	if !isValidEmail(email) || len(email) > 254 {
		fields["email"] = "Must be a valid email address"
	}

	answersMap, answerFields := validateAnswers(rec.Questions, req.Answers)
	for k, v := range answerFields {
		fields[k] = v
	}
	if len(fields) > 0 {
		return SubmitPublicFormResponse{}, &ValidationError{
			Message: "Invalid form submission",
			Fields:  fields,
		}
	}

	// Vinculació automàtica només si l'usuari autenticat pertany al mateix tenant i té rol athlete.
	var athleteID *string
	if optionalActor != nil &&
		optionalActor.TenantID != nil &&
		*optionalActor.TenantID == tenantInfo.TenantID &&
		optionalActor.Role == authctx.RoleAthlete &&
		s.athletes != nil {
		if ref, err := s.athletes.GetRefByUserID(ctx, tenantInfo.TenantID, optionalActor.ID); err == nil {
			aid := ref.ID
			athleteID = &aid
		}
	}

	saved, err := s.repo.CreateResponse(ctx, CreateResponseParams{
		TenantID:  tenantInfo.TenantID,
		FormID:    rec.ID,
		Nom:       nom,
		Cognoms:   cognoms,
		Email:     email,
		AthleteID: athleteID,
		Answers:   answersMap,
	})
	if err != nil {
		return SubmitPublicFormResponse{}, err
	}

	if rec.NotificarEntrenadors && s.mailer != nil {
		if coaches, err := s.tenants.ListActiveCoaches(ctx, tenantInfo.TenantID); err == nil {
			fullName := strings.TrimSpace(nom + " " + cognoms)
			respURL := fmt.Sprintf("%s/forms/%s/responses", s.frontendURL, rec.ID)
			for _, c := range coaches {
				mailer.ForTenantOrDefault(ctx, s.mailer, tenantInfo.TenantID).SendFormResponseNotification(c.Email, c.Nom, c.Idioma, rec.Titol, fullName, email, respURL)
			}
		}
	}

	idCopy := saved.ID
	return SubmitPublicFormResponse{Submitted: true, ResponseID: &idCopy}, nil
}

// --- Coach: formularis ---

func (s *Service) ListAssignableCoaches(ctx context.Context, actor authctx.AuthUser) (FormCoachListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormCoachListResponse{}, err
	}
	coaches, err := s.tenants.ListActiveCoaches(ctx, tenantID)
	if err != nil {
		return FormCoachListResponse{}, err
	}
	items := make([]FormCoachOption, 0, len(coaches))
	for _, c := range coaches {
		items = append(items, FormCoachOption{ID: c.ID, Nom: c.Nom, Cognoms: c.Cognoms})
	}
	return FormCoachListResponse{Items: items}, nil
}

func (s *Service) ListForms(ctx context.Context, actor authctx.AuthUser, f ListFormsFilter) (FormListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	items, total, err := s.repo.ListForms(ctx, tenantID, f)
	if err != nil {
		return FormListResponse{}, err
	}
	return FormListResponse{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) GetForm(ctx context.Context, actor authctx.AuthUser, formID string) (FormDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormDetail{}, err
	}
	rec, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormDetail{}, err
	}
	return rec.FormDetail, nil
}

func (s *Service) CreateForm(ctx context.Context, actor authctx.AuthUser, req CreateFormRequest) (FormDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormDetail{}, err
	}

	fields := make(map[string]string)
	titol := strings.TrimSpace(req.Titol)
	if len([]rune(titol)) < 2 || len([]rune(titol)) > 150 {
		fields["titol"] = "Must be between 2 and 150 characters"
	}
	descripcio := strings.TrimSpace(req.Descripcio)
	if len([]rune(descripcio)) > 2000 {
		fields["descripcio"] = "Must be at most 2000 characters"
	}

	slug := strings.TrimSpace(strings.ToLower(req.Slug))
	if slug == "" {
		slug = slugify(titol)
	}
	if !isValidSlug(slug) {
		fields["slug"] = "Must match ^[a-z0-9-]+$ (2 to 100 characters)"
	}

	questions, qFields := normalizeAndValidateQuestions(req.Questions, false)
	for k, v := range qFields {
		fields[k] = v
	}
	if len(fields) > 0 {
		return FormDetail{}, &ValidationError{Message: "Invalid form payload", Fields: fields}
	}

	actiu := true
	if req.Actiu != nil {
		actiu = *req.Actiu
	}
	notificar := true
	if req.NotificarEntrenadors != nil {
		notificar = *req.NotificarEntrenadors
	}

	rec, err := s.repo.CreateForm(ctx, CreateFormParams{
		TenantID:             tenantID,
		Slug:                 slug,
		Titol:                titol,
		Descripcio:           descripcio,
		Actiu:                actiu,
		NotificarEntrenadors: notificar,
		Questions:            questions,
	})
	if err != nil {
		return FormDetail{}, err
	}
	return rec.FormDetail, nil
}

func (s *Service) UpdateForm(ctx context.Context, actor authctx.AuthUser, formID string, req UpdateFormRequest) (FormDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormDetail{}, err
	}
	existing, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormDetail{}, err
	}

	fields := make(map[string]string)
	titol := strings.TrimSpace(req.Titol)
	if len([]rune(titol)) < 2 || len([]rune(titol)) > 150 {
		fields["titol"] = "Must be between 2 and 150 characters"
	}
	slug := strings.TrimSpace(strings.ToLower(req.Slug))
	if !isValidSlug(slug) {
		fields["slug"] = "Must match ^[a-z0-9-]+$ (2 to 100 characters)"
	}
	descripcio := strings.TrimSpace(req.Descripcio)
	if len([]rune(descripcio)) > 2000 {
		fields["descripcio"] = "Must be at most 2000 characters"
	}
	if req.Actiu == nil {
		fields["actiu"] = "Required"
	}
	if req.NotificarEntrenadors == nil {
		fields["notificar_entrenadors"] = "Required"
	}

	updateQuestions := false
	var questions []FormQuestion

	if existing.ResponsesCount > 0 {
		// Bloqueig estructural Q4-B: només permet editar metadades si no hi ha canvis estructurals.
		if req.Questions != nil {
			normalized, qFields := normalizeAndValidateQuestions(req.Questions, true)
			if len(qFields) > 0 {
				return FormDetail{}, ErrFormHasResponses
			}
			if !questionsStructurallyEqual(existing.Questions, normalized) {
				return FormDetail{}, ErrFormHasResponses
			}
		}
	} else {
		if len(req.Questions) == 0 {
			fields["questions"] = "At least one question is required"
		} else {
			normalized, qFields := normalizeAndValidateQuestions(req.Questions, true)
			for k, v := range qFields {
				fields[k] = v
			}
			questions = normalized
			updateQuestions = true
		}
	}

	if len(fields) > 0 {
		return FormDetail{}, &ValidationError{Message: "Invalid form payload", Fields: fields}
	}

	rec, err := s.repo.UpdateForm(ctx, UpdateFormParams{
		TenantID:             tenantID,
		FormID:               formID,
		Slug:                 slug,
		Titol:                titol,
		Descripcio:           descripcio,
		Actiu:                *req.Actiu,
		NotificarEntrenadors: *req.NotificarEntrenadors,
		UpdateQuestions:      updateQuestions,
		Questions:            questions,
	})
	if err != nil {
		return FormDetail{}, err
	}
	return rec.FormDetail, nil
}

func (s *Service) UpdateFormStatus(ctx context.Context, actor authctx.AuthUser, formID string, req UpdateFormStatusRequest) (FormSummary, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormSummary{}, err
	}
	if req.Actiu == nil {
		return FormSummary{}, &ValidationError{
			Message: "Invalid status payload",
			Fields:  map[string]string{"actiu": "Required"},
		}
	}
	return s.repo.UpdateFormStatus(ctx, tenantID, formID, *req.Actiu)
}

func (s *Service) DeleteForm(ctx context.Context, actor authctx.AuthUser, formID string, confirm bool) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if !confirm {
		return &ValidationError{
			Message: "Explicit confirmation is required to delete a form",
			Fields:  map[string]string{"confirm": "Must be true"},
		}
	}
	return s.repo.DeleteForm(ctx, tenantID, formID)
}

func (s *Service) UploadFormCover(ctx context.Context, actor authctx.AuthUser, formID string, data []byte) (UploadFormCoverResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return UploadFormCoverResponse{}, err
	}
	if _, err := s.repo.GetFormByID(ctx, tenantID, formID); err != nil {
		return UploadFormCoverResponse{}, err
	}
	if s.uploader == nil {
		return UploadFormCoverResponse{}, errors.New("storage uploader not configured")
	}
	res, err := s.uploader.UploadFormCover(ctx, tenantID, data)
	if err != nil {
		return UploadFormCoverResponse{}, err
	}
	if err := s.repo.UpdateFormCover(ctx, tenantID, formID, res.URL, res.Key); err != nil {
		return UploadFormCoverResponse{}, err
	}
	return UploadFormCoverResponse{ImatgePortadaURL: res.URL}, nil
}

func (s *Service) DeleteFormCover(ctx context.Context, actor authctx.AuthUser, formID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	return s.repo.ClearFormCover(ctx, tenantID, formID)
}

func (s *Service) CloneForm(ctx context.Context, actor authctx.AuthUser, formID string) (FormDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormDetail{}, err
	}
	rec, err := s.repo.CloneForm(ctx, tenantID, formID)
	if err != nil {
		return FormDetail{}, err
	}
	return rec.FormDetail, nil
}

// --- Coach: respostes ---

func (s *Service) ListResponses(ctx context.Context, actor authctx.AuthUser, formID string, f ListResponsesFilter) (FormResponseListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormResponseListResponse{}, err
	}
	if _, err := s.repo.GetFormByID(ctx, tenantID, formID); err != nil {
		return FormResponseListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	if err := validateResponseFilter(&f); err != nil {
		return FormResponseListResponse{}, err
	}

	records, total, err := s.repo.ListResponses(ctx, tenantID, formID, f)
	if err != nil {
		return FormResponseListResponse{}, err
	}

	coachNames := s.buildCoachNameMap(ctx, tenantID)
	athleteCoaches := s.buildAthleteCoachMap(ctx, tenantID, records)

	items := make([]FormResponseSummary, 0, len(records))
	for _, r := range records {
		items = append(items, toResponseSummary(r, actor, coachNames, athleteCoaches))
	}
	return FormResponseListResponse{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) ExportResponsesCSV(ctx context.Context, actor authctx.AuthUser, formID string, f ListResponsesFilter) (string, []byte, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return "", nil, err
	}
	formRec, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return "", nil, err
	}
	if err := validateResponseFilter(&f); err != nil {
		return "", nil, err
	}
	records, err := s.repo.ListResponsesForExport(ctx, tenantID, formID, f)
	if err != nil {
		return "", nil, err
	}
	coachNames := s.buildCoachNameMap(ctx, tenantID)
	csvBytes, err := BuildResponsesCSV(formRec.Questions, records, coachNames)
	if err != nil {
		return "", nil, err
	}
	filename := fmt.Sprintf("%s-respostes.csv", formRec.Slug)
	return filename, csvBytes, nil
}

func (s *Service) GetResponse(ctx context.Context, actor authctx.AuthUser, formID, responseID string) (FormResponseDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormResponseDetail{}, err
	}
	formRec, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormResponseDetail{}, err
	}
	rec, err := s.repo.GetResponseByID(ctx, tenantID, formID, responseID)
	if err != nil {
		return FormResponseDetail{}, err
	}
	return s.toResponseDetail(ctx, tenantID, actor, formRec.Questions, rec), nil
}

func (s *Service) UpdateResponse(ctx context.Context, actor authctx.AuthUser, formID, responseID string, req UpdateFormResponseRequest) (FormResponseDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return FormResponseDetail{}, err
	}
	formRec, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormResponseDetail{}, err
	}

	fields := make(map[string]string)
	var estat *string
	if req.Estat != nil {
		v := strings.TrimSpace(*req.Estat)
		if !isValidResponseStatus(v) {
			fields["estat"] = "Must be pendent, contactat, acceptat, or descartat"
		} else {
			estat = &v
		}
	}

	var assignedCoachID *string
	if req.HasAssigned && req.AssignedCoachID != nil {
		cid := strings.TrimSpace(*req.AssignedCoachID)
		if cid != "" {
			if _, err := uuid.Parse(cid); err != nil {
				fields["assigned_coach_id"] = "Must be a valid UUID"
			} else {
				coach, err := s.tenants.GetCoach(ctx, tenantID, cid)
				if err != nil || !coach.Actiu {
					fields["assigned_coach_id"] = "Must be an active coach of the tenant"
				} else {
					assignedCoachID = &cid
				}
			}
		}
	}

	var notes *string
	if req.NotesInternes != nil {
		trimmed := strings.TrimSpace(*req.NotesInternes)
		if len([]rune(trimmed)) > 4000 {
			fields["notes_internes"] = "Must be at most 4000 characters"
		} else {
			notes = &trimmed
		}
	}

	if len(fields) > 0 {
		return FormResponseDetail{}, &ValidationError{Message: "Invalid response update payload", Fields: fields}
	}

	updated, err := s.repo.UpdateResponse(ctx, UpdateResponseParams{
		TenantID:        tenantID,
		FormID:          formID,
		ResponseID:      responseID,
		Estat:           estat,
		HasAssigned:     req.HasAssigned,
		AssignedCoachID: assignedCoachID,
		NotesInternes:   notes,
	})
	if err != nil {
		return FormResponseDetail{}, err
	}
	return s.toResponseDetail(ctx, tenantID, actor, formRec.Questions, updated), nil
}

func (s *Service) CreateAthleteFromResponse(
	ctx context.Context,
	actor authctx.AuthUser,
	formID, responseID string,
	req CreateAthleteFromResponseRequest,
) (CreateAthleteFromResponseResult, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return CreateAthleteFromResponseResult{}, err
	}
	formRec, err := s.repo.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return CreateAthleteFromResponseResult{}, err
	}
	respRec, err := s.repo.GetResponseByID(ctx, tenantID, formID, responseID)
	if err != nil {
		return CreateAthleteFromResponseResult{}, err
	}
	if respRec.AthleteID != nil && *respRec.AthleteID != "" {
		return CreateAthleteFromResponseResult{}, ErrResponseAlreadyLinked
	}

	sendWelcome := true
	if req.SendWelcomeEmail != nil {
		sendWelcome = *req.SendWelcomeEmail
	}
	// Regla RBAC Q3-A: coach estàndard s'assigna l'atleta a si mateix.
	coachID := req.CoachID
	if !actor.IsTenantAdmin {
		self := actor.ID
		coachID = &self
	}

	created, err := s.athletes.CreateAthlete(ctx, actor, athlete.CreateAthleteRequest{
		Nom:               req.Nom,
		Cognoms:           req.Cognoms,
		Email:             req.Email,
		TemporaryPassword: req.TemporaryPassword,
		DataNaixement:     req.DataNaixement,
		Idioma:            req.Idioma,
		CoachID:           coachID,
		NotesEntrenador:   req.NotesEntrenador,
		SendWelcomeEmail:  &sendWelcome,
	})
	if err != nil {
		var valErr *athlete.ValidationError
		switch {
		case errors.As(err, &valErr):
			return CreateAthleteFromResponseResult{}, &ValidationError{Message: valErr.Message, Fields: valErr.Fields}
		case errors.Is(err, athlete.ErrEmailTaken):
			return CreateAthleteFromResponseResult{}, ErrEmailTaken
		case errors.Is(err, athlete.ErrForbidden):
			return CreateAthleteFromResponseResult{}, ErrForbidden
		case errors.Is(err, athlete.ErrNotFound):
			return CreateAthleteFromResponseResult{}, ErrNotFound
		default:
			return CreateAthleteFromResponseResult{}, err
		}
	}

	linked, err := s.repo.LinkResponseAthlete(ctx, tenantID, formID, responseID, created.ID)
	if err != nil {
		return CreateAthleteFromResponseResult{}, err
	}

	return CreateAthleteFromResponseResult{
		AthleteID: created.ID,
		Response:  s.toResponseDetail(ctx, tenantID, actor, formRec.Questions, linked),
	}, nil
}

// --- Helpers ---

func (s *Service) absoluteURL(raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if !strings.HasPrefix(raw, "/") {
		return s.frontendURL + "/" + raw
	}
	return s.frontendURL + raw
}

func (s *Service) buildCoachNameMap(ctx context.Context, tenantID string) map[string]string {
	out := make(map[string]string)
	if s.tenants == nil {
		return out
	}
	coaches, err := s.tenants.ListActiveCoaches(ctx, tenantID)
	if err != nil {
		return out
	}
	for _, c := range coaches {
		out[c.ID] = strings.TrimSpace(c.Nom + " " + c.Cognoms)
	}
	return out
}

func (s *Service) buildAthleteCoachMap(ctx context.Context, tenantID string, records []ResponseRecord) map[string]string {
	if s.athletes == nil {
		return nil
	}
	ids := make([]string, 0)
	seen := make(map[string]bool)
	for _, r := range records {
		if r.AthleteID != nil && *r.AthleteID != "" && !seen[*r.AthleteID] {
			seen[*r.AthleteID] = true
			ids = append(ids, *r.AthleteID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	res, err := s.athletes.GetCoachIDsByAthleteIDs(ctx, tenantID, ids)
	if err != nil {
		return nil
	}
	return res
}

func (s *Service) toResponseDetail(ctx context.Context, tenantID string, actor authctx.AuthUser, questions []FormQuestion, rec ResponseRecord) FormResponseDetail {
	coachNames := s.buildCoachNameMap(ctx, tenantID)
	athleteCoaches := s.buildAthleteCoachMap(ctx, tenantID, []ResponseRecord{rec})
	summary := toResponseSummary(rec, actor, coachNames, athleteCoaches)

	answers := make([]FormResponseAnswer, 0, len(questions))
	for _, q := range questions {
		answers = append(answers, FormResponseAnswer{
			QuestionID: q.ID,
			Ordre:      q.Ordre,
			Pregunta:   q.Pregunta,
			Tipus:      q.Tipus,
			Value:      rec.Answers[q.ID],
		})
	}
	return FormResponseDetail{FormResponseSummary: summary, Answers: answers}
}

func toResponseSummary(rec ResponseRecord, actor authctx.AuthUser, coachNames, athleteCoaches map[string]string) FormResponseSummary {
	var coachName *string
	if rec.AssignedCoachID != nil && *rec.AssignedCoachID != "" {
		if n, ok := coachNames[*rec.AssignedCoachID]; ok {
			coachName = &n
		}
	}
	canViewAthlete := false
	if rec.AthleteID != nil && *rec.AthleteID != "" {
		if actor.IsTenantAdmin {
			canViewAthlete = true
		} else if assignedCoach, ok := athleteCoaches[*rec.AthleteID]; ok && assignedCoach == actor.ID {
			canViewAthlete = true
		}
	}
	return FormResponseSummary{
		ID:                rec.ID,
		FormID:            rec.FormID,
		TenantID:          rec.TenantID,
		Nom:               rec.Nom,
		Cognoms:           rec.Cognoms,
		Email:             rec.Email,
		Estat:             rec.Estat,
		AssignedCoachID:   rec.AssignedCoachID,
		AssignedCoachName: coachName,
		AthleteID:         rec.AthleteID,
		CanViewAthlete:    canViewAthlete,
		NotesInternes:     rec.NotesInternes,
		CreatedAt:         rec.CreatedAt,
		UpdatedAt:         rec.UpdatedAt,
	}
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize != 10 && pageSize != 20 && pageSize != 50 {
		pageSize = 20
	}
	return page, pageSize
}

func validateResponseFilter(f *ListResponsesFilter) error {
	fields := make(map[string]string)
	if f.Estat != nil && *f.Estat != "" && !isValidResponseStatus(*f.Estat) {
		fields["estat"] = "Must be pendent, contactat, acceptat, or descartat"
	}
	if f.AssignedCoachID != nil && *f.AssignedCoachID != "" && *f.AssignedCoachID != AssignedCoachUnassigned {
		if _, err := uuid.Parse(*f.AssignedCoachID); err != nil {
			fields["assigned_coach_id"] = "Must be a valid UUID or 'unassigned'"
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Message: "Invalid filter parameters", Fields: fields}
	}
	return nil
}

func isValidSlug(s string) bool {
	return len(s) >= 2 && len(s) <= 100 && slugRe.MatchString(s)
}

func isValidEmail(s string) bool {
	if s == "" {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}

func isValidQuestionType(t string) bool {
	switch t {
	case QuestionTypeText, QuestionTypeTextarea, QuestionTypeNumber, QuestionTypeSelect, QuestionTypeMultiselect, QuestionTypeBoolean:
		return true
	default:
		return false
	}
}

func isValidResponseStatus(s string) bool {
	switch s {
	case ResponseStatusPendent, ResponseStatusContactat, ResponseStatusAcceptat, ResponseStatusDescartat:
		return true
	default:
		return false
	}
}

func normalizeAndValidateQuestions(inputs []FormQuestionInput, keepID bool) ([]FormQuestion, map[string]string) {
	fields := make(map[string]string)
	if len(inputs) == 0 {
		fields["questions"] = "At least one question is required"
		return nil, fields
	}
	if len(inputs) > 100 {
		fields["questions"] = "At most 100 questions are allowed"
		return nil, fields
	}

	out := make([]FormQuestion, 0, len(inputs))
	for i, in := range inputs {
		prefix := fmt.Sprintf("questions[%d]", i)
		text := strings.TrimSpace(in.Pregunta)
		if text == "" || len([]rune(text)) > 500 {
			fields[prefix+".pregunta"] = "Must be between 1 and 500 characters"
		}
		typ := strings.TrimSpace(in.Tipus)
		if !isValidQuestionType(typ) {
			fields[prefix+".tipus"] = "Invalid question type"
		}

		var opts []string
		if typ == QuestionTypeSelect || typ == QuestionTypeMultiselect {
			for _, o := range in.Opcions {
				trimmed := strings.TrimSpace(o)
				if trimmed != "" {
					if len([]rune(trimmed)) > 200 {
						fields[prefix+".opcions"] = "Option must be at most 200 characters"
						break
					}
					opts = append(opts, trimmed)
				}
			}
			if len(opts) == 0 {
				fields[prefix+".opcions"] = "At least one option is required for select/multiselect"
			} else if len(opts) > 100 {
				fields[prefix+".opcions"] = "At most 100 options are allowed"
			}
		} else if len(in.Opcions) > 0 {
			// Netejar opcions buides; si n'hi ha de no buides en un tipus sense opcions, retornar 400.
			hasNonEmpty := false
			for _, o := range in.Opcions {
				if strings.TrimSpace(o) != "" {
					hasNonEmpty = true
					break
				}
			}
			if hasNonEmpty {
				fields[prefix+".opcions"] = "Options are only allowed for select/multiselect"
			}
		}

		id := ""
		if keepID && in.ID != nil {
			trimmed := strings.TrimSpace(*in.ID)
			if trimmed != "" {
				if _, err := uuid.Parse(trimmed); err == nil {
					id = trimmed
				}
			}
		}
		ordre := i
		if in.Ordre != nil && *in.Ordre >= 0 {
			ordre = *in.Ordre
		}

		out = append(out, FormQuestion{
			ID:         id,
			Ordre:      ordre,
			Pregunta:   text,
			Tipus:      typ,
			Opcions:    opts,
			Obligatori: in.Obligatori,
		})
	}
	return out, fields
}

func questionsStructurallyEqual(existing, incoming []FormQuestion) bool {
	if len(existing) != len(incoming) {
		return false
	}
	for i := range existing {
		a, b := existing[i], incoming[i]
		if a.Ordre != b.Ordre || a.Pregunta != b.Pregunta || a.Tipus != b.Tipus || a.Obligatori != b.Obligatori {
			return false
		}
		if !slices.Equal(a.Opcions, b.Opcions) {
			return false
		}
	}
	return true
}

func validateAnswers(questions []FormQuestion, inputs []FormAnswerInput) (map[string]any, map[string]string) {
	qByID := make(map[string]FormQuestion, len(questions))
	for _, q := range questions {
		qByID[q.ID] = q
	}
	fields := make(map[string]string)
	rawByID := make(map[string]any, len(inputs))
	for _, in := range inputs {
		if _, ok := qByID[in.QuestionID]; !ok {
			fields["answers."+in.QuestionID] = "Unknown question_id"
			continue
		}
		rawByID[in.QuestionID] = in.Value
	}

	out := make(map[string]any, len(questions))
	for _, q := range questions {
		val := rawByID[q.ID]
		fieldKey := "answers." + q.ID

		if val == nil {
			if q.Obligatori {
				fields[fieldKey] = "This question is required"
			}
			continue
		}

		switch q.Tipus {
		case QuestionTypeText, QuestionTypeTextarea:
			s, ok := val.(string)
			if !ok {
				fields[fieldKey] = "Must be a string"
				continue
			}
			s = strings.TrimSpace(s)
			if s == "" {
				if q.Obligatori {
					fields[fieldKey] = "This question is required"
				}
				continue
			}
			maxLen := 500
			if q.Tipus == QuestionTypeTextarea {
				maxLen = 5000
			}
			if len([]rune(s)) > maxLen {
				fields[fieldKey] = fmt.Sprintf("Must be at most %d characters", maxLen)
				continue
			}
			out[q.ID] = s

		case QuestionTypeNumber:
			switch n := val.(type) {
			case float64:
				if math.IsNaN(n) || math.IsInf(n, 0) {
					fields[fieldKey] = "Must be a finite number"
					continue
				}
				out[q.ID] = n
			case json.Number:
				f, err := n.Float64()
				if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
					fields[fieldKey] = "Must be a valid number"
					continue
				}
				out[q.ID] = f
			case string:
				if strings.TrimSpace(n) == "" {
					if q.Obligatori {
						fields[fieldKey] = "This question is required"
					}
					continue
				}
				fields[fieldKey] = "Must be a number"
			default:
				fields[fieldKey] = "Must be a number"
			}

		case QuestionTypeBoolean:
			b, ok := val.(bool)
			if !ok {
				fields[fieldKey] = "Must be a boolean"
				continue
			}
			out[q.ID] = b

		case QuestionTypeSelect:
			s, ok := val.(string)
			if !ok {
				fields[fieldKey] = "Must be a string option"
				continue
			}
			s = strings.TrimSpace(s)
			if s == "" {
				if q.Obligatori {
					fields[fieldKey] = "This question is required"
				}
				continue
			}
			if !slices.Contains(q.Opcions, s) {
				fields[fieldKey] = "Invalid option"
				continue
			}
			maxLen := 500
			if q.Tipus == QuestionTypeTextarea {
				maxLen = 5000
			}
			if len([]rune(s)) > maxLen {
				fields[fieldKey] = fmt.Sprintf("Must be at most %d characters", maxLen)
				continue
			}
			out[q.ID] = s

		case QuestionTypeMultiselect:
			var items []string
			switch arr := val.(type) {
			case []string:
				items = arr
			case []any:
				for _, el := range arr {
					s, ok := el.(string)
					if !ok {
						fields[fieldKey] = "Options must be strings"
						items = nil
						break
					}
					items = append(items, strings.TrimSpace(s))
				}
			default:
				fields[fieldKey] = "Must be an array of options"
				continue
			}
			if _, hasErr := fields[fieldKey]; hasErr {
				continue
			}
			filtered := make([]string, 0, len(items))
			invalid := false
			for _, it := range items {
				if it == "" {
					continue
				}
				if !slices.Contains(q.Opcions, it) {
					fields[fieldKey] = "Invalid option"
					invalid = true
					break
				}
				if !slices.Contains(filtered, it) {
					filtered = append(filtered, it)
				}
			}
			if invalid {
				continue
			}
			if len(filtered) == 0 {
				if q.Obligatori {
					fields[fieldKey] = "Select at least one option"
				}
				continue
			}
			out[q.ID] = filtered
		}
	}
	return out, fields
}

var accentMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', '·': '-',
}

func slugify(input string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(input)) {
		if mapped, ok := accentMap[r]; ok {
			r = mapped
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-")
	return truncateSlug(s)
}

func truncateSlug(s string, reserve ...int) string {
	maxLen := 100
	if len(reserve) > 0 && reserve[0] > 0 && reserve[0] < maxLen {
		maxLen -= reserve[0]
	}
	if len(s) > maxLen {
		s = strings.TrimRight(s[:maxLen], "-")
	}
	return s
}
