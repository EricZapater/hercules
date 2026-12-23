package authctx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"hercules/backend/internal/shared/response"
)

const (
	contextKeyUser      = "hercules_auth_user"
	AccessTokenDuration = 15 * time.Minute

	RolePlatformAdmin = "platform_admin"
	RoleCoach         = "coach"
	RoleAthlete       = "athlete"
)

// Claims representa els claims signats dins de l'access token JWT.
type Claims struct {
	Role          string  `json:"role"`
	IsTenantAdmin bool    `json:"is_tenant_admin"`
	TenantID      *string `json:"tenant_id,omitempty"`
	jwt.RegisteredClaims
}

// AuthUser és la identitat verificada injectada al context de Gin.
type AuthUser struct {
	ID                 string
	Role               string
	IsTenantAdmin      bool
	TenantID           *string
	MustChangePassword bool
}

// UserStatus representa l'estat real de l'usuari i del seu tenant a la BD.
type UserStatus struct {
	Active             bool
	TenantActive       bool
	Role               string
	IsTenantAdmin      bool
	TenantID           *string
	MustChangePassword bool
}

// StatusChecker comprova en temps real si l'usuari (i el seu tenant) continuen actius.
type StatusChecker func(ctx context.Context, userID string) (UserStatus, error)

// SignAccessToken genera un JWT HS256 vàlid durant AccessTokenDuration (15 minuts).
func SignAccessToken(secret, userID, role string, isTenantAdmin bool, tenantID *string, now time.Time) (string, error) {
	if secret == "" {
		return "", errors.New("jwt secret is empty")
	}
	claims := Claims{
		Role:          role,
		IsTenantAdmin: isTenantAdmin,
		TenantID:      tenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenDuration)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseAccessToken valida la signatura i l'expiració d'un access token JWT.
func ParseAccessToken(secret, tokenString string) (*Claims, error) {
	if secret == "" {
		return nil, errors.New("jwt secret is empty")
	}
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.Subject == "" {
		return nil, errors.New("missing subject claim")
	}
	return claims, nil
}

// SetUser injecta la identitat autenticada al context (útil també per a tests).
func SetUser(c *gin.Context, user AuthUser) {
	c.Set(contextKeyUser, user)
}

// UserFromContext recupera la identitat autenticada del context.
func UserFromContext(c *gin.Context) (AuthUser, bool) {
	v, ok := c.Get(contextKeyUser)
	if !ok {
		return AuthUser{}, false
	}
	u, ok := v.(AuthUser)
	return u, ok
}

// RequireAuth valida el Bearer JWT i comprova en temps real que l'usuari i el tenant estiguin actius.
func RequireAuth(secret string, checker StatusChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := ParseAccessToken(secret, rawToken)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
			c.Abort()
			return
		}

		user := AuthUser{
			ID:            claims.Subject,
			Role:          claims.Role,
			IsTenantAdmin: claims.IsTenantAdmin,
			TenantID:      claims.TenantID,
		}

		if checker != nil {
			st, err := checker(c.Request.Context(), claims.Subject)
			if err != nil || !st.Active || (st.TenantID != nil && !st.TenantActive) {
				response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Session is no longer active")
				c.Abort()
				return
			}
			user.Role = st.Role
			user.IsTenantAdmin = st.IsTenantAdmin
			user.TenantID = st.TenantID
			user.MustChangePassword = st.MustChangePassword
		}

		SetUser(c, user)
		c.Next()
	}
}

// OptionalAuth resol el Bearer JWT si existeix i és vàlid, sense retornar 401 en rutes públiques.
func OptionalAuth(secret string, checker StatusChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.Next()
			return
		}
		rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := ParseAccessToken(secret, rawToken)
		if err != nil {
			c.Next()
			return
		}
		user := AuthUser{
			ID:            claims.Subject,
			Role:          claims.Role,
			IsTenantAdmin: claims.IsTenantAdmin,
			TenantID:      claims.TenantID,
		}
		if checker != nil {
			st, err := checker(c.Request.Context(), claims.Subject)
			if err != nil || !st.Active || (st.TenantID != nil && !st.TenantActive) {
				c.Next()
				return
			}
			user.Role = st.Role
			user.IsTenantAdmin = st.IsTenantAdmin
			user.TenantID = st.TenantID
			user.MustChangePassword = st.MustChangePassword
		}
		SetUser(c, user)
		c.Next()
	}
}

// BlockIfMustChangePassword bloqueja endpoints de negoci fins que l'usuari canviï la contrasenya temporal.
func BlockIfMustChangePassword() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.MustChangePassword {
			response.Error(c, http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", "Password change required before continuing")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequirePlatformAdmin permet només el rol platform_admin (tenant_id NULL).
func RequirePlatformAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.Role != RolePlatformAdmin || u.TenantID != nil {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "Platform administrator access required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireTenantUser permet qualsevol usuari vinculat a un tenant (coach o athlete).
func RequireTenantUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.TenantID == nil || *u.TenantID == "" {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireTenantAdmin permet només un coach amb permís compatible is_tenant_admin = true.
func RequireTenantAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.Role != RoleCoach || !u.IsTenantAdmin || u.TenantID == nil || *u.TenantID == "" {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "Club administrator access required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireCoach permet qualsevol coach (amb o sense is_tenant_admin).
func RequireCoach() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.Role != RoleCoach || u.TenantID == nil || *u.TenantID == "" {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "Coach access required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAthlete permet només un usuari amb rol athlete vinculat a un tenant.
func RequireAthlete() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		if u.Role != RoleAthlete || u.TenantID == nil || *u.TenantID == "" {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "Athlete access required")
			c.Abort()
			return
		}
		c.Next()
	}
}
