package tenant

import "time"

type PublicBranding struct {
	NomWeb         string  `json:"nom_web"`
	NomComercial   string  `json:"nom_comercial"`
	LogoURL        *string `json:"logo_url"`
	ColorPrimari   string  `json:"color_primari"`
	ColorSecundari string  `json:"color_secundari"`
	IdiomaDefecte  string  `json:"idioma_defecte"`
}

// PublicTenantInfo resol el tenant_id intern juntament amb el branding públic per a mòduls públics (p. ex. form).
type PublicTenantInfo struct {
	TenantID string
	Branding PublicBranding
}

type TenantSummary struct {
	ID                  string    `json:"id"`
	NomComercial        string    `json:"nom_comercial"`
	NomWeb              string    `json:"nom_web"`
	LogoURL             *string   `json:"logo_url"`
	ColorPrimari        string    `json:"color_primari"`
	ColorSecundari      string    `json:"color_secundari"`
	IdiomaDefecte       string    `json:"idioma_defecte"`
	Actiu               bool      `json:"actiu"`
	CoachesCount        int       `json:"coaches_count"`
	ActiveAthletesCount int       `json:"active_athletes_count"`
	UsersCount          int       `json:"users_count"`
	MaxActiveAthletes   *int      `json:"max_active_athletes"`
	MaxCoaches          *int      `json:"max_coaches"`
	MaxStorageMB        *int      `json:"max_storage_mb"`
	StorageUsedBytes    int64     `json:"storage_used_bytes"`
	SMTPHost            string    `json:"smtp_host"`
	SMTPPort            int       `json:"smtp_port"`
	SMTPUser            string    `json:"smtp_user"`
	SMTPFrom            string    `json:"smtp_from"`
	SMTPPassConfigured  bool      `json:"smtp_pass_configured"`
	CreatedAt           time.Time `json:"created_at"`
}

type TenantSMTPData struct {
	Host          string
	Port          int
	User          string
	PassEncrypted []byte
	PassNonce     []byte
	From          string
}

type TenantListResponse struct {
	Items    []TenantSummary `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type InitialTenantAdminInput struct {
	Nom               string `json:"nom"`
	Cognoms           string `json:"cognoms"`
	Email             string `json:"email"`
	TemporaryPassword string `json:"temporary_password"`
}

type CreateTenantRequest struct {
	NomComercial      string                  `json:"nom_comercial"`
	NomWeb            string                  `json:"nom_web"`
	IdiomaDefecte     string                  `json:"idioma_defecte"`
	ColorPrimari      string                  `json:"color_primari"`
	ColorSecundari    string                  `json:"color_secundari"`
	InitialAdmin      InitialTenantAdminInput `json:"initial_admin"`
	MaxActiveAthletes *int                    `json:"max_active_athletes"`
	MaxCoaches        *int                    `json:"max_coaches"`
	MaxStorageMB      *int                    `json:"max_storage_mb"`
	SMTPHost          string                  `json:"smtp_host"`
	SMTPPort          *int                    `json:"smtp_port"`
	SMTPUser          string                  `json:"smtp_user"`
	SMTPPass          string                  `json:"smtp_pass"`
	SMTPFrom          string                  `json:"smtp_from"`
	SMTPPassEncrypted []byte                  `json:"-"`
	SMTPPassNonce     []byte                  `json:"-"`
}

type Coach struct {
	ID            string    `json:"id"`
	Nom           string    `json:"nom"`
	Cognoms       string    `json:"cognoms"`
	Email         string    `json:"email"`
	Idioma        string    `json:"idioma"`
	IsTenantAdmin bool      `json:"is_tenant_admin"`
	Actiu         bool      `json:"actiu"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateTenantResponse struct {
	Tenant       TenantSummary `json:"tenant"`
	InitialAdmin Coach         `json:"initial_admin"`
}

type UpdateTenantBasicRequest struct {
	NomComercial           *string `json:"nom_comercial"`
	NomWeb                 *string `json:"nom_web"`
	IdiomaDefecte          *string `json:"idioma_defecte"`
	MaxActiveAthletes      *int    `json:"max_active_athletes"`
	MaxCoaches             *int    `json:"max_coaches"`
	MaxStorageMB           *int    `json:"max_storage_mb"`
	ClearMaxActiveAthletes bool    `json:"clear_max_active_athletes"`
	ClearMaxCoaches        bool    `json:"clear_max_coaches"`
	ClearMaxStorageMB      bool    `json:"clear_max_storage_mb"`
	SMTPHost               *string `json:"smtp_host"`
	SMTPPort               *int    `json:"smtp_port"`
	SMTPUser               *string `json:"smtp_user"`
	SMTPPass               *string `json:"smtp_pass"`
	ClearSMTPPass          bool    `json:"clear_smtp_pass"`
	SMTPFrom               *string `json:"smtp_from"`
	SMTPPassEncrypted      []byte  `json:"-"`
	SMTPPassNonce          []byte  `json:"-"`
}

type UpdateTenantStatusRequest struct {
	Actiu   *bool `json:"actiu"`
	Confirm bool  `json:"confirm"`
}

type UpdateTenantBrandingRequest struct {
	NomComercial   string `json:"nom_comercial"`
	ColorPrimari   string `json:"color_primari"`
	ColorSecundari string `json:"color_secundari"`
	IdiomaDefecte  string `json:"idioma_defecte"`
	RemoveLogo     bool   `json:"remove_logo"`
}

type UploadLogoResponse struct {
	LogoURL string `json:"logo_url"`
}

type CoachListResponse struct {
	Items                   []Coach `json:"items"`
	Total                   int     `json:"total"`
	Page                    int     `json:"page"`
	PageSize                int     `json:"page_size"`
	ActiveTenantAdminsCount int     `json:"active_tenant_admins_count"`
}

type CreateCoachRequest struct {
	Nom               string `json:"nom"`
	Cognoms           string `json:"cognoms"`
	Email             string `json:"email"`
	Idioma            string `json:"idioma"`
	IsTenantAdmin     bool   `json:"is_tenant_admin"`
	TemporaryPassword string `json:"temporary_password"`
}

type UpdateCoachRequest struct {
	Nom           *string `json:"nom"`
	Cognoms       *string `json:"cognoms"`
	Idioma        *string `json:"idioma"`
	IsTenantAdmin *bool   `json:"is_tenant_admin"`
}

type UpdateCoachStatusRequest struct {
	Actiu   *bool `json:"actiu"`
	Confirm bool  `json:"confirm"`
}

type ListFilter struct {
	Search   string
	Actiu    *bool
	Page     int
	PageSize int
}

type BrandingWithStatus struct {
	Branding PublicBranding
	Actiu    bool
}
