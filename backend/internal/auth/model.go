package auth

import (
	"time"

	"hercules/backend/internal/tenant"
)

type UserRecord struct {
	ID                 string
	TenantID           *string
	Nom                string
	Cognoms            string
	Email              string
	PasswordHash       string
	Role               string
	IsTenantAdmin      bool
	Idioma             string
	MustChangePassword bool
	Actiu              bool
	CreatedAt          time.Time
}

type AuthUser struct {
	ID                 string                 `json:"id"`
	Nom                string                 `json:"nom"`
	Cognoms            string                 `json:"cognoms"`
	Email              string                 `json:"email"`
	PendingEmail       *string                `json:"pending_email"`
	Role               string                 `json:"role"`
	IsTenantAdmin      bool                   `json:"is_tenant_admin"`
	Idioma             string                 `json:"idioma"`
	MustChangePassword bool                   `json:"must_change_password"`
	Tenant             *tenant.PublicBranding `json:"tenant"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthSessionResponse struct {
	AccessToken string   `json:"access_token"`
	ExpiresIn   int      `json:"expires_in"`
	User        AuthUser `json:"user"`
}

type UpdateProfileRequest struct {
	Nom     string `json:"nom"`
	Cognoms string `json:"cognoms"`
	Idioma  string `json:"idioma"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type AssistedPasswordResetRequest struct {
	UserID string `json:"user_id"`
}

type RequestEmailChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	NewEmail        string `json:"new_email"`
}

type RequestEmailChangeResponse struct {
	PendingEmail     string `json:"pending_email"`
	ExpiresInMinutes int    `json:"expires_in_minutes"`
	Message          string `json:"message"`
}

type VerifyEmailChangeRequest struct {
	Token string `json:"token"`
}

type VerifyEmailChangeResponse struct {
	Email   string `json:"email"`
	Message string `json:"message"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type RefreshTokenRecord struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type PasswordResetTokenRecord struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

type EmailChangeTokenRecord struct {
	ID        string
	UserID    string
	NewEmail  string
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
}
