package athlete

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/mailer"
	"hercules/backend/internal/tenant"
)

var (
	ErrForbidden = errors.New("forbidden")

	phoneRe = regexp.MustCompile(`^[0-9+\s().-]{6,40}$`)
	ibanRe  = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}$`)
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// TenantLookup evita acoblar athlete a tenant.Repository (sempre via tenant.Service).
type TenantLookup interface {
	GetBrandingAndStatus(ctx context.Context, tenantID string) (tenant.BrandingWithStatus, error)
	GetCoach(ctx context.Context, tenantID, coachID string) (tenant.Coach, error)
}

// QuotaValidator valida article_quota_id via article.Service (mai article.Repository).
type QuotaValidator interface {
	ValidateQuotaArticle(ctx context.Context, tenantID, articleID string) error
}

type Service struct {
	repo           Repository
	tenants        TenantLookup
	quotaValidator QuotaValidator
	mailer         mailer.Sender
	frontendURL    string
	now            func() time.Time
}

func (s *Service) SetQuotaValidator(v QuotaValidator) {
	s.quotaValidator = v
}

func NewService(repo Repository, tenants TenantLookup, mailSender mailer.Sender, frontendURL string) *Service {
	return &Service{
		repo:        repo,
		tenants:     tenants,
		mailer:      mailSender,
		frontendURL: strings.TrimRight(frontendURL, "/"),
		now:         time.Now,
	}
}

// IsCoachAssignedToAthleteUser implementa auth.AthleteOwnershipChecker (US-ATH-08).
func (s *Service) IsCoachAssignedToAthleteUser(ctx context.Context, tenantID, coachUserID, athleteUserID string) (bool, error) {
	rec, err := s.repo.GetAthleteByUserID(ctx, tenantID, athleteUserID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return rec.CoachID == coachUserID, nil
}

func (s *Service) ListAthletes(ctx context.Context, actor authctx.AuthUser, f ListFilter) (AthleteListResponse, error) {
	if actor.Role != authctx.RoleCoach || actor.TenantID == nil {
		return AthleteListResponse{}, ErrForbidden
	}
	f = normalizePagination(f)
	if !actor.IsTenantAdmin {
		coachID := actor.ID
		f.CoachID = &coachID
	} else if f.CoachID != nil {
		trimmed := strings.TrimSpace(*f.CoachID)
		if trimmed == "" {
			f.CoachID = nil
		} else {
			if _, err := uuid.Parse(trimmed); err != nil {
				return AthleteListResponse{}, &ValidationError{
					Message: "Invalid coach_id filter",
					Fields:  map[string]string{"coach_id": "Must be a valid UUID"},
				}
			}
			f.CoachID = &trimmed
		}
	}

	records, total, err := s.repo.ListAthletes(ctx, *actor.TenantID, f)
	if err != nil {
		return AthleteListResponse{}, err
	}

	items := make([]AthleteSummary, 0, len(records))
	for _, rec := range records {
		items = append(items, toSummary(rec, actor.IsTenantAdmin))
	}
	return AthleteListResponse{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Service) CreateAthlete(ctx context.Context, actor authctx.AuthUser, req CreateAthleteRequest) (AthleteDetail, error) {
	if actor.Role != authctx.RoleCoach || actor.TenantID == nil {
		return AthleteDetail{}, ErrForbidden
	}
	tenantID := *actor.TenantID

	fields := make(map[string]string)
	req.Nom = strings.TrimSpace(req.Nom)
	req.Cognoms = strings.TrimSpace(req.Cognoms)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.NotesEntrenador = strings.TrimSpace(req.NotesEntrenador)

	if req.Nom == "" || len(req.Nom) > 100 {
		fields["nom"] = "Must be between 1 and 100 characters"
	}
	if len(req.Cognoms) > 150 {
		fields["cognoms"] = "Must be at most 150 characters"
	}
	if !isValidEmail(req.Email) {
		fields["email"] = "Must be a valid email address"
	}
	if len(req.TemporaryPassword) < 8 || len([]byte(req.TemporaryPassword)) > 72 {
		fields["temporary_password"] = "Must be between 8 and 72 bytes"
	}
	if len(req.NotesEntrenador) > 4000 {
		fields["notes_entrenador"] = "Must be at most 4000 characters"
	}

	dataNaixement, dateErr := normalizeBirthDate(req.DataNaixement, s.now())
	if dateErr != "" {
		fields["data_naixement"] = dateErr
	}

	brandingStatus, brandingErr := s.tenants.GetBrandingAndStatus(ctx, tenantID)
	idioma := strings.TrimSpace(req.Idioma)
	if idioma == "" {
		if brandingErr == nil && isValidLanguage(brandingStatus.Branding.IdiomaDefecte) {
			idioma = brandingStatus.Branding.IdiomaDefecte
		} else {
			idioma = DefaultLanguage
		}
	} else if !isValidLanguage(idioma) {
		fields["idioma"] = "Must be ca, es, or en"
	}

	coachID := actor.ID
	if !actor.IsTenantAdmin {
		if req.CoachID != nil && strings.TrimSpace(*req.CoachID) != "" && strings.TrimSpace(*req.CoachID) != actor.ID {
			return AthleteDetail{}, ErrForbidden
		}
	} else if req.CoachID != nil && strings.TrimSpace(*req.CoachID) != "" {
		coachID = strings.TrimSpace(*req.CoachID)
		if _, err := uuid.Parse(coachID); err != nil {
			fields["coach_id"] = "Must be a valid UUID"
		}
	}

	if len(fields) > 0 {
		return AthleteDetail{}, &ValidationError{Message: "Invalid athlete payload", Fields: fields}
	}

	if actor.IsTenantAdmin && coachID != actor.ID {
		coach, err := s.tenants.GetCoach(ctx, tenantID, coachID)
		if errors.Is(err, tenant.ErrNotFound) {
			return AthleteDetail{}, ErrNotFound
		}
		if err != nil {
			return AthleteDetail{}, err
		}
		if !coach.Actiu {
			return AthleteDetail{}, &ValidationError{
				Message: "Assigned coach must be active",
				Fields:  map[string]string{"coach_id": "Coach is inactive"},
			}
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.TemporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return AthleteDetail{}, fmt.Errorf("hash athlete password: %w", err)
	}

	rec, err := s.repo.CreateAthlete(ctx, CreateAthleteParams{
		TenantID:        tenantID,
		CoachID:         coachID,
		CreatedByUserID: actor.ID,
		Nom:             req.Nom,
		Cognoms:         req.Cognoms,
		Email:           req.Email,
		PasswordHash:    string(hash),
		DataNaixement:   dataNaixement,
		Idioma:          idioma,
		NotesEntrenador: req.NotesEntrenador,
	})
	if err != nil {
		return AthleteDetail{}, err
	}

	sendWelcome := req.SendWelcomeEmail == nil || *req.SendWelcomeEmail
	if sendWelcome && s.mailer != nil {
		loginURL := s.frontendURL + "/login"
		if brandingErr == nil && brandingStatus.Branding.NomWeb != "" {
			loginURL = fmt.Sprintf("%s/t/%s/login", s.frontendURL, brandingStatus.Branding.NomWeb)
		}
		mailer.ForTenantOrDefault(ctx, s.mailer, tenantID).SendWelcome(rec.Email, rec.Nom, rec.Idioma, req.TemporaryPassword, loginURL)
	}

	return toDetail(rec, actor.IsTenantAdmin), nil
}

func (s *Service) GetAthlete(ctx context.Context, actor authctx.AuthUser, athleteID string) (AthleteDetail, error) {
	rec, err := s.loadScopedAthlete(ctx, actor, athleteID)
	if err != nil {
		return AthleteDetail{}, err
	}
	return toDetail(rec, actor.IsTenantAdmin), nil
}

func (s *Service) UpdateAthlete(ctx context.Context, actor authctx.AuthUser, athleteID string, req UpdateAthleteRequest) (AthleteDetail, error) {
	current, err := s.loadScopedAthlete(ctx, actor, athleteID)
	if err != nil {
		return AthleteDetail{}, err
	}

	fields := make(map[string]string)
	params := UpdatePersonalParams{
		Nom:             current.Nom,
		Cognoms:         current.Cognoms,
		DataNaixement:   current.DataNaixement,
		Idioma:          current.Idioma,
		NotesEntrenador: current.NotesEntrenador,
	}

	if req.Nom != nil {
		trimmed := strings.TrimSpace(*req.Nom)
		if trimmed == "" || len(trimmed) > 100 {
			fields["nom"] = "Must be between 1 and 100 characters"
		}
		params.Nom = trimmed
	}
	if req.Cognoms != nil {
		trimmed := strings.TrimSpace(*req.Cognoms)
		if len(trimmed) > 150 {
			fields["cognoms"] = "Must be at most 150 characters"
		}
		params.Cognoms = trimmed
	}
	if req.DataNaixement.Set {
		parsed, dateErr := normalizeBirthDate(req.DataNaixement.Value, s.now())
		if dateErr != "" {
			fields["data_naixement"] = dateErr
		}
		params.DataNaixement = parsed
	}
	if req.Idioma != nil {
		trimmed := strings.TrimSpace(*req.Idioma)
		if !isValidLanguage(trimmed) {
			fields["idioma"] = "Must be ca, es, or en"
		}
		params.Idioma = trimmed
	}
	if req.NotesEntrenador != nil {
		trimmed := strings.TrimSpace(*req.NotesEntrenador)
		if len(trimmed) > 4000 {
			fields["notes_entrenador"] = "Must be at most 4000 characters"
		}
		params.NotesEntrenador = trimmed
	}

	if len(fields) > 0 {
		return AthleteDetail{}, &ValidationError{Message: "Invalid athlete update payload", Fields: fields}
	}

	updated, err := s.repo.UpdateAthletePersonal(ctx, *actor.TenantID, athleteID, params)
	if err != nil {
		return AthleteDetail{}, err
	}
	return toDetail(updated, actor.IsTenantAdmin), nil
}

func (s *Service) ReassignCoach(ctx context.Context, actor authctx.AuthUser, athleteID string, req ReassignAthleteCoachRequest) (AthleteDetail, error) {
	if actor.Role != authctx.RoleCoach || !actor.IsTenantAdmin || actor.TenantID == nil {
		return AthleteDetail{}, ErrForbidden
	}
	tenantID := *actor.TenantID

	fields := make(map[string]string)
	req.NewCoachID = strings.TrimSpace(req.NewCoachID)
	req.Observacions = strings.TrimSpace(req.Observacions)

	if _, err := uuid.Parse(req.NewCoachID); err != nil {
		fields["new_coach_id"] = "Must be a valid UUID"
	}
	if len(req.Observacions) > 500 {
		fields["observacions"] = "Must be at most 500 characters"
	}
	if len(fields) > 0 {
		return AthleteDetail{}, &ValidationError{Message: "Invalid reassign payload", Fields: fields}
	}

	if _, err := s.repo.GetAthleteByID(ctx, tenantID, athleteID); err != nil {
		return AthleteDetail{}, err
	}

	coach, err := s.tenants.GetCoach(ctx, tenantID, req.NewCoachID)
	if errors.Is(err, tenant.ErrNotFound) {
		return AthleteDetail{}, ErrNotFound
	}
	if err != nil {
		return AthleteDetail{}, err
	}
	if !coach.Actiu {
		return AthleteDetail{}, &ValidationError{
			Message: "Target coach must be active",
			Fields:  map[string]string{"new_coach_id": "Coach is inactive"},
		}
	}

	updated, err := s.repo.ReassignCoach(ctx, tenantID, athleteID, req.NewCoachID, actor.ID, req.Observacions)
	if err != nil {
		return AthleteDetail{}, err
	}
	return toDetail(updated, true), nil
}

func (s *Service) UpdateAthleteStatus(ctx context.Context, actor authctx.AuthUser, athleteID string, req UpdateAthleteStatusRequest) (AthleteDetail, error) {
	current, err := s.loadScopedAthlete(ctx, actor, athleteID)
	if err != nil {
		return AthleteDetail{}, err
	}

	fields := make(map[string]string)
	if req.Actiu == nil {
		fields["actiu"] = "Required"
	}
	req.Observacions = strings.TrimSpace(req.Observacions)
	if len(req.Observacions) > 500 {
		fields["observacions"] = "Must be at most 500 characters"
	}

	var motiu *string
	if req.Actiu != nil && !*req.Actiu {
		if !req.Confirm {
			fields["confirm"] = "Must be true when deactivating"
		}
		if req.Motiu == nil || !isValidDeactivationReason(strings.TrimSpace(*req.Motiu)) {
			fields["motiu"] = "Must be baixa_voluntaria, lesio, impagament, or altres"
		} else {
			m := strings.TrimSpace(*req.Motiu)
			motiu = &m
		}
	}

	if len(fields) > 0 {
		return AthleteDetail{}, &ValidationError{Message: "Invalid status update payload", Fields: fields}
	}

	recordHistory := current.Actiu != *req.Actiu
	updated, err := s.repo.UpdateAthleteStatus(ctx, *actor.TenantID, athleteID, *req.Actiu, motiu, req.Observacions, actor.ID, recordHistory)
	if err != nil {
		return AthleteDetail{}, err
	}
	return toDetail(updated, actor.IsTenantAdmin), nil
}

func (s *Service) ListStatusHistory(ctx context.Context, actor authctx.AuthUser, athleteID string) (AthleteStatusHistoryResponse, error) {
	if _, err := s.loadScopedAthlete(ctx, actor, athleteID); err != nil {
		return AthleteStatusHistoryResponse{}, err
	}
	items, err := s.repo.ListStatusHistory(ctx, *actor.TenantID, athleteID)
	if err != nil {
		return AthleteStatusHistoryResponse{}, err
	}
	return AthleteStatusHistoryResponse{Items: items}, nil
}

func (s *Service) GetAthleteBilling(ctx context.Context, actor authctx.AuthUser, athleteID string) (AthleteBilling, error) {
	if actor.Role != authctx.RoleCoach || !actor.IsTenantAdmin || actor.TenantID == nil {
		return AthleteBilling{}, ErrForbidden
	}
	rec, err := s.repo.GetAthleteByID(ctx, *actor.TenantID, athleteID)
	if err != nil {
		return AthleteBilling{}, err
	}
	return toBilling(rec), nil
}

func (s *Service) UpdateAthleteBilling(ctx context.Context, actor authctx.AuthUser, athleteID string, req UpdateAthleteBillingRequest) (AthleteBilling, error) {
	if actor.Role != authctx.RoleCoach || !actor.IsTenantAdmin || actor.TenantID == nil {
		return AthleteBilling{}, ErrForbidden
	}
	current, err := s.repo.GetAthleteByID(ctx, *actor.TenantID, athleteID)
	if err != nil {
		return AthleteBilling{}, err
	}

	fields := make(map[string]string)
	var fiscal AthleteFiscalData
	if req.Fiscal == nil {
		fields["fiscal"] = "Required"
	} else {
		fiscal = validateAndNormalizeFiscal(*req.Fiscal, fields, "fiscal.")
	}

	forma := strings.TrimSpace(req.FormaPagament)
	if !isValidPaymentMethod(forma) {
		fields["forma_pagament"] = "Must be transferencia, sepa, targeta, or efectiu"
	}

	var iban *string
	if req.IBAN != nil {
		cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(*req.IBAN), " ", ""))
		if cleaned != "" {
			if !ibanRe.MatchString(cleaned) {
				fields["iban"] = "Invalid IBAN format"
			} else {
				iban = &cleaned
			}
		}
	}

	var articleQuotaID *string
	if req.ArticleQuotaID != nil {
		cleaned := strings.TrimSpace(*req.ArticleQuotaID)
		if cleaned != "" {
			if _, err := uuid.Parse(cleaned); err != nil {
				fields["article_quota_id"] = "Must be a valid UUID"
			} else {
				articleQuotaID = &cleaned
			}
		}
	}

	if req.PausatFacturacio == nil {
		fields["pausat_facturacio"] = "Required"
	}

	if len(fields) > 0 {
		return AthleteBilling{}, &ValidationError{Message: "Invalid billing payload", Fields: fields}
	}

	if articleQuotaID != nil && s.quotaValidator != nil {
		if err := s.quotaValidator.ValidateQuotaArticle(ctx, *actor.TenantID, *articleQuotaID); err != nil {
			return AthleteBilling{}, &ValidationError{
				Message: "Invalid quota article",
				Fields:  map[string]string{"article_quota_id": "Must be an active recurring quota article in the tenant"},
			}
		}
	}

	pausedAt := current.PausatFacturacioAt
	pausedBy := current.PausatFacturacioBy
	if *req.PausatFacturacio != current.PausatFacturacio {
		now := s.now().UTC()
		pausedAt = &now
		actorID := actor.ID
		pausedBy = &actorID
	}

	updated, err := s.repo.UpdateAthleteBilling(ctx, *actor.TenantID, athleteID, UpdateBillingParams{
		Fiscal:             fiscal,
		FormaPagament:      forma,
		IBAN:               iban,
		ArticleQuotaID:     articleQuotaID,
		PausatFacturacio:   *req.PausatFacturacio,
		PausatFacturacioAt: pausedAt,
		PausatFacturacioBy: pausedBy,
	})
	if err != nil {
		return AthleteBilling{}, err
	}
	return toBilling(updated), nil
}

func (s *Service) GetMyBillingProfile(ctx context.Context, actor authctx.AuthUser) (AthleteSelfBillingProfile, error) {
	if actor.Role != authctx.RoleAthlete || actor.TenantID == nil {
		return AthleteSelfBillingProfile{}, ErrForbidden
	}
	rec, err := s.repo.GetAthleteByUserID(ctx, *actor.TenantID, actor.ID)
	if err != nil {
		return AthleteSelfBillingProfile{}, err
	}
	return toSelfBillingProfile(rec), nil
}

func (s *Service) UpdateMyBillingProfile(ctx context.Context, actor authctx.AuthUser, req UpdateAthleteSelfFiscalRequest) (AthleteSelfBillingProfile, error) {
	if actor.Role != authctx.RoleAthlete || actor.TenantID == nil {
		return AthleteSelfBillingProfile{}, ErrForbidden
	}
	current, err := s.repo.GetAthleteByUserID(ctx, *actor.TenantID, actor.ID)
	if err != nil {
		return AthleteSelfBillingProfile{}, err
	}

	fields := make(map[string]string)
	if req.Fiscal == nil {
		return AthleteSelfBillingProfile{}, &ValidationError{
			Message: "Invalid fiscal payload",
			Fields:  map[string]string{"fiscal": "Required"},
		}
	}
	fiscal := validateAndNormalizeFiscal(*req.Fiscal, fields, "fiscal.")
	if len(fields) > 0 {
		return AthleteSelfBillingProfile{}, &ValidationError{Message: "Invalid fiscal payload", Fields: fields}
	}

	updated, err := s.repo.UpdateAthleteSelfFiscal(ctx, *actor.TenantID, current.ID, fiscal)
	if err != nil {
		return AthleteSelfBillingProfile{}, err
	}
	return toSelfBillingProfile(updated), nil
}

func (s *Service) loadScopedAthlete(ctx context.Context, actor authctx.AuthUser, athleteID string) (AthleteRecord, error) {
	if actor.Role != authctx.RoleCoach || actor.TenantID == nil {
		return AthleteRecord{}, ErrForbidden
	}
	rec, err := s.repo.GetAthleteByID(ctx, *actor.TenantID, athleteID)
	if err != nil {
		return AthleteRecord{}, err
	}
	if !actor.IsTenantAdmin && rec.CoachID != actor.ID {
		return AthleteRecord{}, ErrForbidden
	}
	return rec, nil
}

func toSummary(rec AthleteRecord, isTenantAdmin bool) AthleteSummary {
	var paused *bool
	if isTenantAdmin {
		v := rec.PausatFacturacio
		paused = &v
	}
	return AthleteSummary{
		ID:               rec.ID,
		UserID:           rec.UserID,
		TenantID:         rec.TenantID,
		Nom:              rec.Nom,
		Cognoms:          rec.Cognoms,
		Email:            rec.Email,
		DataNaixement:    rec.DataNaixement,
		Idioma:           rec.Idioma,
		CoachID:          rec.CoachID,
		CoachNom:         rec.CoachNom,
		Actiu:            rec.Actiu,
		PausatFacturacio: paused,
		CreatedAt:        rec.CreatedAt,
	}
}

func toDetail(rec AthleteRecord, isTenantAdmin bool) AthleteDetail {
	var paused *bool
	if isTenantAdmin {
		v := rec.PausatFacturacio
		paused = &v
	}
	return AthleteDetail{
		ID:               rec.ID,
		UserID:           rec.UserID,
		TenantID:         rec.TenantID,
		Nom:              rec.Nom,
		Cognoms:          rec.Cognoms,
		Email:            rec.Email,
		DataNaixement:    rec.DataNaixement,
		Idioma:           rec.Idioma,
		CoachID:          rec.CoachID,
		CoachNom:         rec.CoachNom,
		NotesEntrenador:  rec.NotesEntrenador,
		Actiu:            rec.Actiu,
		PausatFacturacio: paused,
		CreatedAt:        rec.CreatedAt,
		UpdatedAt:        rec.UpdatedAt,
	}
}

func toFiscal(rec AthleteRecord) AthleteFiscalData {
	pais := rec.Pais
	if pais == "" {
		pais = DefaultCountry
	}
	tipus := rec.TipusIDFiscal
	if tipus == "" {
		tipus = FiscalIDTypeNIF
	}
	return AthleteFiscalData{
		NomFiscal:     rec.NomFiscal,
		TipusIDFiscal: tipus,
		NIFCIF:        rec.NIFCIF,
		Adreca:        rec.Adreca,
		CP:            rec.CP,
		Poblacio:      rec.Poblacio,
		Provincia:     rec.Provincia,
		Pais:          pais,
		Telefon:       rec.Telefon,
	}
}

func toBilling(rec AthleteRecord) AthleteBilling {
	return AthleteBilling{
		AthleteID:             rec.ID,
		Fiscal:                toFiscal(rec),
		FormaPagament:         rec.FormaPagament,
		IBAN:                  rec.IBAN,
		ArticleQuotaID:        rec.ArticleQuotaID,
		PausatFacturacio:      rec.PausatFacturacio,
		PausatFacturacioAt:    rec.PausatFacturacioAt,
		PausatFacturacioByNom: rec.PausatFacturacioByNom,
		UpdatedAt:             rec.UpdatedAt,
	}
}

func toSelfBillingProfile(rec AthleteRecord) AthleteSelfBillingProfile {
	return AthleteSelfBillingProfile{
		AthleteID:        rec.ID,
		CoachNom:         rec.CoachNom,
		DataNaixement:    rec.DataNaixement,
		FormaPagament:    rec.FormaPagament,
		PausatFacturacio: rec.PausatFacturacio,
		Fiscal:           toFiscal(rec),
	}
}

func validateAndNormalizeFiscal(f AthleteFiscalData, fields map[string]string, prefix string) AthleteFiscalData {
	f.NomFiscal = strings.TrimSpace(f.NomFiscal)
	f.TipusIDFiscal = strings.TrimSpace(f.TipusIDFiscal)
	f.NIFCIF = strings.TrimSpace(f.NIFCIF)
	f.Adreca = strings.TrimSpace(f.Adreca)
	f.CP = strings.TrimSpace(f.CP)
	f.Poblacio = strings.TrimSpace(f.Poblacio)
	f.Provincia = strings.TrimSpace(f.Provincia)
	f.Pais = strings.ToUpper(strings.TrimSpace(f.Pais))
	f.Telefon = strings.TrimSpace(f.Telefon)

	if f.Pais == "" {
		f.Pais = DefaultCountry
	}
	if len(f.NomFiscal) > 150 {
		fields[prefix+"nom_fiscal"] = "Must be at most 150 characters"
	}
	if !isValidFiscalIDType(f.TipusIDFiscal) {
		fields[prefix+"tipus_id_fiscal"] = "Must be NIF, NIE, CIF, Passaport, or Altre"
	}
	if len(f.NIFCIF) > 40 {
		fields[prefix+"nif_cif"] = "Must be at most 40 characters"
	}
	if len(f.Adreca) > 255 {
		fields[prefix+"adreca"] = "Must be at most 255 characters"
	}
	if len(f.CP) > 20 {
		fields[prefix+"cp"] = "Must be at most 20 characters"
	}
	if len(f.Poblacio) > 100 {
		fields[prefix+"poblacio"] = "Must be at most 100 characters"
	}
	if len(f.Provincia) > 100 {
		fields[prefix+"provincia"] = "Must be at most 100 characters"
	}
	if len(f.Pais) > 10 {
		fields[prefix+"pais"] = "Must be at most 10 characters"
	}
	if f.Telefon != "" && !phoneRe.MatchString(f.Telefon) {
		fields[prefix+"telefon"] = "Invalid phone format"
	}
	return f
}

func normalizeBirthDate(raw *string, now time.Time) (*string, string) {
	if raw == nil {
		return nil, ""
	}
	s := strings.TrimSpace(*raw)
	if s == "" {
		return nil, ""
	}
	parsed, err := time.Parse("2006-01-02", s)
	if err != nil || parsed.Format("2006-01-02") != s {
		return nil, "Must use YYYY-MM-DD format"
	}
	if parsed.Year() > now.Year() || parsed.Year() < 1900 {
		return nil, "Birth date year is out of valid range"
	}
	return &s, ""
}

func normalizePagination(f ListFilter) ListFilter {
	if f.Page < 1 {
		f.Page = 1
	}
	switch f.PageSize {
	case 10, 20, 50:
	default:
		f.PageSize = 10
	}
	return f
}

func isValidLanguage(s string) bool {
	return s == "ca" || s == "es" || s == "en"
}

func isValidDeactivationReason(s string) bool {
	return s == ReasonBaixaVoluntaria || s == ReasonLesio || s == ReasonImpagament || s == ReasonAltres
}

func isValidFiscalIDType(s string) bool {
	return s == FiscalIDTypeNIF || s == FiscalIDTypeNIE || s == FiscalIDTypeCIF || s == FiscalIDTypePassaport || s == FiscalIDTypeAltre
}

func isValidPaymentMethod(s string) bool {
	return s == PaymentTransferencia || s == PaymentSEPA || s == PaymentTargeta || s == PaymentEfectiu
}

func isValidEmail(s string) bool {
	if s == "" || len(s) > 255 {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}
