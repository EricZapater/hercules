package tenant

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"hercules/backend/internal/shared/mailer"
	"hercules/backend/internal/shared/storage"
)

const (
	DefaultPrimaryColor   = "#1e3a5f"
	DefaultSecondaryColor = "#0d9488"
	DefaultLanguage       = "ca"
)

var (
	nomWebRe   = regexp.MustCompile(`^[a-z0-9-]+$`)
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

	ErrLastTenantAdmin = errors.New("cannot remove or deactivate the last active tenant admin")
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	repo          Repository
	uploader      storage.Uploader
	mailer        mailer.Sender
	frontendURL   string
	encryptionKey string
}

func NewService(repo Repository, uploader storage.Uploader, mailSender mailer.Sender, frontendURL string) *Service {
	return &Service{
		repo:        repo,
		uploader:    uploader,
		mailer:      mailSender,
		frontendURL: strings.TrimRight(frontendURL, "/"),
	}
}

// SetEncryptionKey configura la clau mestra per xifrar/desxifrar contrasenyes SMTP per tenant.
func (s *Service) SetEncryptionKey(raw string) {
	s.encryptionKey = raw
}

// GetTenantSMTPConfig retorna la configuració SMTP pròpia del tenant si n'hi ha una configurada.
func (s *Service) GetTenantSMTPConfig(ctx context.Context, tenantID string) (mailer.SMTPConfig, bool) {
	data, err := s.repo.GetTenantSMTPData(ctx, tenantID)
	if err != nil || strings.TrimSpace(data.Host) == "" {
		return mailer.SMTPConfig{}, false
	}
	pass, err := decryptSMTPPass(s.encryptionKey, data.PassEncrypted, data.PassNonce)
	if err != nil {
		return mailer.SMTPConfig{}, false
	}
	port := data.Port
	if port <= 0 {
		port = 587
	}
	return mailer.SMTPConfig{
		Host: data.Host,
		Port: port,
		User: data.User,
		Pass: pass,
		From: data.From,
	}, true
}

func (s *Service) GetPublicBranding(ctx context.Context, nomWeb string) (PublicBranding, error) {
	nw := strings.TrimSpace(strings.ToLower(nomWeb))
	if !isValidNomWeb(nw) {
		return PublicBranding{}, ErrNotFound
	}
	return s.repo.GetPublicBrandingByNomWeb(ctx, nw)
}

// GetActiveTenantByNomWeb resol el tenant actiu i el seu branding públic per a altres mòduls (p. ex. form.Service).
func (s *Service) GetActiveTenantByNomWeb(ctx context.Context, nomWeb string) (PublicTenantInfo, error) {
	nw := strings.TrimSpace(strings.ToLower(nomWeb))
	if !isValidNomWeb(nw) {
		return PublicTenantInfo{}, ErrNotFound
	}
	return s.repo.GetActiveTenantByNomWeb(ctx, nw)
}

// GetBrandingAndStatus és el punt d'entrada per a altres mòduls (p. ex. auth.Service).
func (s *Service) GetBrandingAndStatus(ctx context.Context, tenantID string) (BrandingWithStatus, error) {
	return s.repo.GetBrandingWithStatusByID(ctx, tenantID)
}

// GetCoach permet a altres mòduls (p. ex. athlete.Service) validar entrenadors del tenant sense tocar tenant.Repository.
func (s *Service) GetCoach(ctx context.Context, tenantID, coachID string) (Coach, error) {
	return s.repo.GetCoachByID(ctx, tenantID, coachID)
}

// ListActiveCoaches permet a altres mòduls (p. ex. form.Service) obtenir els entrenadors actius del tenant.
func (s *Service) ListActiveCoaches(ctx context.Context, tenantID string) ([]Coach, error) {
	return s.repo.ListActiveCoaches(ctx, tenantID)
}

func (s *Service) ListTenants(ctx context.Context, f ListFilter) (TenantListResponse, error) {
	f = normalizePagination(f)
	items, total, err := s.repo.ListTenants(ctx, f)
	if err != nil {
		return TenantListResponse{}, err
	}
	return TenantListResponse{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Service) GetTenant(ctx context.Context, tenantID string) (TenantSummary, error) {
	return s.repo.GetTenantByID(ctx, tenantID)
}

func (s *Service) CreateTenant(ctx context.Context, req CreateTenantRequest) (CreateTenantResponse, error) {
	fields := make(map[string]string)

	req.NomComercial = strings.TrimSpace(req.NomComercial)
	req.NomWeb = strings.TrimSpace(strings.ToLower(req.NomWeb))
	if len(req.NomComercial) < 2 || len(req.NomComercial) > 150 {
		fields["nom_comercial"] = "Must be between 2 and 150 characters"
	}
	if !isValidNomWeb(req.NomWeb) {
		fields["nom_web"] = "Must match ^[a-z0-9-]+$ (2 to 60 characters)"
	}

	if req.IdiomaDefecte == "" {
		req.IdiomaDefecte = DefaultLanguage
	} else if !isValidLanguage(req.IdiomaDefecte) {
		fields["idioma_defecte"] = "Must be ca, es, or en"
	}

	if req.ColorPrimari == "" {
		req.ColorPrimari = DefaultPrimaryColor
	} else if !hexColorRe.MatchString(req.ColorPrimari) {
		fields["color_primari"] = "Must be a valid #RRGGBB hex color"
	}

	if req.ColorSecundari == "" {
		req.ColorSecundari = DefaultSecondaryColor
	} else if !hexColorRe.MatchString(req.ColorSecundari) {
		fields["color_secundari"] = "Must be a valid #RRGGBB hex color"
	}

	req.InitialAdmin.Nom = strings.TrimSpace(req.InitialAdmin.Nom)
	req.InitialAdmin.Cognoms = strings.TrimSpace(req.InitialAdmin.Cognoms)
	req.InitialAdmin.Email = strings.TrimSpace(strings.ToLower(req.InitialAdmin.Email))

	if req.InitialAdmin.Nom == "" {
		fields["initial_admin.nom"] = "Required"
	}
	if !isValidEmail(req.InitialAdmin.Email) {
		fields["initial_admin.email"] = "Must be a valid email address"
	}
	if len(req.InitialAdmin.TemporaryPassword) < 8 || len([]byte(req.InitialAdmin.TemporaryPassword)) > 72 {
		fields["initial_admin.temporary_password"] = "Must be between 8 and 72 bytes"
	}

	if req.MaxActiveAthletes != nil && *req.MaxActiveAthletes < 0 {
		fields["max_active_athletes"] = "Must be >= 0"
	}
	if req.MaxCoaches != nil && *req.MaxCoaches < 1 {
		fields["max_coaches"] = "Must be >= 1"
	}
	if req.MaxStorageMB != nil && *req.MaxStorageMB < 0 {
		fields["max_storage_mb"] = "Must be >= 0"
	}
	req.SMTPHost = strings.TrimSpace(req.SMTPHost)
	req.SMTPUser = strings.TrimSpace(req.SMTPUser)
	req.SMTPFrom = strings.TrimSpace(req.SMTPFrom)
	if len(req.SMTPHost) > 255 {
		fields["smtp_host"] = "Must be at most 255 characters"
	}
	if req.SMTPPort != nil && (*req.SMTPPort < 1 || *req.SMTPPort > 65535) {
		fields["smtp_port"] = "Must be between 1 and 65535"
	}
	if len(req.SMTPUser) > 255 {
		fields["smtp_user"] = "Must be at most 255 characters"
	}
	if req.SMTPFrom != "" && !isValidEmail(req.SMTPFrom) {
		fields["smtp_from"] = "Must be a valid email address"
	}

	if len(fields) > 0 {
		return CreateTenantResponse{}, &ValidationError{Message: "Invalid tenant payload", Fields: fields}
	}

	if req.SMTPPass != "" {
		ct, nonce, err := encryptSMTPPass(s.encryptionKey, req.SMTPPass)
		if err != nil {
			return CreateTenantResponse{}, fmt.Errorf("encrypt tenant smtp pass: %w", err)
		}
		req.SMTPPassEncrypted = ct
		req.SMTPPassNonce = nonce
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.InitialAdmin.TemporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return CreateTenantResponse{}, fmt.Errorf("hash initial admin password: %w", err)
	}

	t, admin, err := s.repo.CreateTenantWithAdmin(ctx, req, string(hash))
	if err != nil {
		return CreateTenantResponse{}, err
	}

	if s.mailer != nil {
		loginURL := fmt.Sprintf("%s/t/%s/login", s.frontendURL, t.NomWeb)
		mailer.ForTenantOrDefault(ctx, s.mailer, t.ID).SendWelcome(admin.Email, admin.Nom, admin.Idioma, req.InitialAdmin.TemporaryPassword, loginURL)
	}

	return CreateTenantResponse{
		Tenant:       t,
		InitialAdmin: admin,
	}, nil
}

func (s *Service) UpdateTenantBasic(ctx context.Context, tenantID string, req UpdateTenantBasicRequest) (TenantSummary, error) {
	fields := make(map[string]string)

	if req.NomComercial != nil {
		trimmed := strings.TrimSpace(*req.NomComercial)
		if len(trimmed) < 2 || len(trimmed) > 150 {
			fields["nom_comercial"] = "Must be between 2 and 150 characters"
		}
		req.NomComercial = &trimmed
	}
	if req.NomWeb != nil {
		trimmed := strings.TrimSpace(strings.ToLower(*req.NomWeb))
		if !isValidNomWeb(trimmed) {
			fields["nom_web"] = "Must match ^[a-z0-9-]+$ (2 to 60 characters)"
		}
		req.NomWeb = &trimmed
	}
	if req.IdiomaDefecte != nil && !isValidLanguage(*req.IdiomaDefecte) {
		fields["idioma_defecte"] = "Must be ca, es, or en"
	}
	if req.MaxActiveAthletes != nil && *req.MaxActiveAthletes < 0 {
		fields["max_active_athletes"] = "Must be >= 0"
	}
	if req.MaxCoaches != nil && *req.MaxCoaches < 1 {
		fields["max_coaches"] = "Must be >= 1"
	}
	if req.MaxStorageMB != nil && *req.MaxStorageMB < 0 {
		fields["max_storage_mb"] = "Must be >= 0"
	}
	if req.SMTPHost != nil {
		trimmed := strings.TrimSpace(*req.SMTPHost)
		if len(trimmed) > 255 {
			fields["smtp_host"] = "Must be at most 255 characters"
		}
		req.SMTPHost = &trimmed
	}
	if req.SMTPPort != nil && (*req.SMTPPort < 1 || *req.SMTPPort > 65535) {
		fields["smtp_port"] = "Must be between 1 and 65535"
	}
	if req.SMTPUser != nil {
		trimmed := strings.TrimSpace(*req.SMTPUser)
		if len(trimmed) > 255 {
			fields["smtp_user"] = "Must be at most 255 characters"
		}
		req.SMTPUser = &trimmed
	}
	if req.SMTPFrom != nil {
		trimmed := strings.TrimSpace(*req.SMTPFrom)
		if trimmed != "" && !isValidEmail(trimmed) {
			fields["smtp_from"] = "Must be a valid email address"
		}
		req.SMTPFrom = &trimmed
	}

	if len(fields) > 0 {
		return TenantSummary{}, &ValidationError{Message: "Invalid tenant update payload", Fields: fields}
	}
	if !req.ClearSMTPPass && req.SMTPPass != nil && *req.SMTPPass != "" {
		ct, nonce, err := encryptSMTPPass(s.encryptionKey, *req.SMTPPass)
		if err != nil {
			return TenantSummary{}, fmt.Errorf("encrypt tenant smtp pass: %w", err)
		}
		req.SMTPPassEncrypted = ct
		req.SMTPPassNonce = nonce
	}
	return s.repo.UpdateTenantBasic(ctx, tenantID, req)
}

func (s *Service) UpdateTenantStatus(ctx context.Context, tenantID string, req UpdateTenantStatusRequest) (TenantSummary, error) {
	if req.Actiu == nil {
		return TenantSummary{}, &ValidationError{
			Message: "Field actiu is required",
			Fields:  map[string]string{"actiu": "Required"},
		}
	}
	if !*req.Actiu && !req.Confirm {
		return TenantSummary{}, &ValidationError{
			Message: "Explicit confirmation is required to deactivate a tenant",
			Fields:  map[string]string{"confirm": "Must be true when deactivating"},
		}
	}
	return s.repo.UpdateTenantStatus(ctx, tenantID, *req.Actiu)
}

func (s *Service) GetMyBranding(ctx context.Context, tenantID string) (PublicBranding, error) {
	res, err := s.repo.GetBrandingWithStatusByID(ctx, tenantID)
	if err != nil {
		return PublicBranding{}, err
	}
	return res.Branding, nil
}

func (s *Service) UpdateMyBranding(ctx context.Context, tenantID string, req UpdateTenantBrandingRequest) (PublicBranding, error) {
	fields := make(map[string]string)
	req.NomComercial = strings.TrimSpace(req.NomComercial)
	if len(req.NomComercial) < 2 || len(req.NomComercial) > 150 {
		fields["nom_comercial"] = "Must be between 2 and 150 characters"
	}
	if !hexColorRe.MatchString(req.ColorPrimari) {
		fields["color_primari"] = "Must be a valid #RRGGBB hex color"
	}
	if !hexColorRe.MatchString(req.ColorSecundari) {
		fields["color_secundari"] = "Must be a valid #RRGGBB hex color"
	}
	if !isValidLanguage(req.IdiomaDefecte) {
		fields["idioma_defecte"] = "Must be ca, es, or en"
	}
	if len(fields) > 0 {
		return PublicBranding{}, &ValidationError{Message: "Invalid branding payload", Fields: fields}
	}
	return s.repo.UpdateTenantBranding(ctx, tenantID, req)
}

func (s *Service) UploadMyLogo(ctx context.Context, tenantID string, data []byte) (UploadLogoResponse, error) {
	if s.uploader == nil {
		return UploadLogoResponse{}, errors.New("storage uploader not configured")
	}
	result, err := s.uploader.UploadTenantLogo(ctx, tenantID, data)
	if err != nil {
		return UploadLogoResponse{}, err
	}
	if err := s.repo.UpdateTenantLogo(ctx, tenantID, result.URL, result.Key); err != nil {
		return UploadLogoResponse{}, err
	}
	return UploadLogoResponse{LogoURL: result.URL}, nil
}

func (s *Service) ListCoaches(ctx context.Context, tenantID string, f ListFilter) (CoachListResponse, error) {
	f = normalizePagination(f)
	items, total, activeAdmins, err := s.repo.ListCoaches(ctx, tenantID, f)
	if err != nil {
		return CoachListResponse{}, err
	}
	return CoachListResponse{
		Items:                   items,
		Total:                   total,
		Page:                    f.Page,
		PageSize:                f.PageSize,
		ActiveTenantAdminsCount: activeAdmins,
	}, nil
}

func (s *Service) CreateCoach(ctx context.Context, tenantID string, req CreateCoachRequest) (Coach, error) {
	fields := make(map[string]string)
	req.Nom = strings.TrimSpace(req.Nom)
	req.Cognoms = strings.TrimSpace(req.Cognoms)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Nom == "" {
		fields["nom"] = "Required"
	}
	if !isValidEmail(req.Email) {
		fields["email"] = "Must be a valid email address"
	}
	if req.Idioma == "" {
		req.Idioma = DefaultLanguage
	} else if !isValidLanguage(req.Idioma) {
		fields["idioma"] = "Must be ca, es, or en"
	}
	if len(req.TemporaryPassword) < 8 || len([]byte(req.TemporaryPassword)) > 72 {
		fields["temporary_password"] = "Must be between 8 and 72 bytes"
	}
	if len(fields) > 0 {
		return Coach{}, &ValidationError{Message: "Invalid coach payload", Fields: fields}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.TemporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return Coach{}, fmt.Errorf("hash coach password: %w", err)
	}

	coach, err := s.repo.CreateCoach(ctx, tenantID, req, string(hash))
	if err != nil {
		return Coach{}, err
	}

	if s.mailer != nil {
		loginURL := s.frontendURL + "/login"
		if bs, err := s.repo.GetBrandingWithStatusByID(ctx, tenantID); err == nil {
			loginURL = fmt.Sprintf("%s/t/%s/login", s.frontendURL, bs.Branding.NomWeb)
		}
		mailer.ForTenantOrDefault(ctx, s.mailer, tenantID).SendWelcome(coach.Email, coach.Nom, coach.Idioma, req.TemporaryPassword, loginURL)
	}

	return coach, nil
}

func (s *Service) UpdateCoach(ctx context.Context, tenantID, coachID string, req UpdateCoachRequest) (Coach, error) {
	fields := make(map[string]string)
	if req.Nom != nil {
		trimmed := strings.TrimSpace(*req.Nom)
		if trimmed == "" {
			fields["nom"] = "Required"
		}
		req.Nom = &trimmed
	}
	if req.Cognoms != nil {
		trimmed := strings.TrimSpace(*req.Cognoms)
		req.Cognoms = &trimmed
	}
	if req.Idioma != nil && !isValidLanguage(*req.Idioma) {
		fields["idioma"] = "Must be ca, es, or en"
	}
	if len(fields) > 0 {
		return Coach{}, &ValidationError{Message: "Invalid coach update payload", Fields: fields}
	}

	current, err := s.repo.GetCoachByID(ctx, tenantID, coachID)
	if err != nil {
		return Coach{}, err
	}

	if req.IsTenantAdmin != nil && !*req.IsTenantAdmin && current.IsTenantAdmin && current.Actiu {
		activeAdmins, err := s.repo.CountActiveTenantAdmins(ctx, tenantID)
		if err != nil {
			return Coach{}, err
		}
		if activeAdmins <= 1 {
			return Coach{}, ErrLastTenantAdmin
		}
	}

	return s.repo.UpdateCoach(ctx, tenantID, coachID, req)
}

func (s *Service) UpdateCoachStatus(ctx context.Context, tenantID, coachID string, req UpdateCoachStatusRequest) (Coach, error) {
	if req.Actiu == nil {
		return Coach{}, &ValidationError{
			Message: "Field actiu is required",
			Fields:  map[string]string{"actiu": "Required"},
		}
	}
	if !*req.Actiu && !req.Confirm {
		return Coach{}, &ValidationError{
			Message: "Explicit confirmation is required to deactivate a coach",
			Fields:  map[string]string{"confirm": "Must be true when deactivating"},
		}
	}

	current, err := s.repo.GetCoachByID(ctx, tenantID, coachID)
	if err != nil {
		return Coach{}, err
	}

	if !*req.Actiu && current.IsTenantAdmin && current.Actiu {
		activeAdmins, err := s.repo.CountActiveTenantAdmins(ctx, tenantID)
		if err != nil {
			return Coach{}, err
		}
		if activeAdmins <= 1 {
			return Coach{}, ErrLastTenantAdmin
		}
	}

	return s.repo.UpdateCoachStatus(ctx, tenantID, coachID, *req.Actiu)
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

func isValidNomWeb(s string) bool {
	return len(s) >= 2 && len(s) <= 60 && nomWebRe.MatchString(s)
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
