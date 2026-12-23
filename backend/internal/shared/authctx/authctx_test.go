package authctx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestSignAndParseAccessToken(t *testing.T) {
	secret := "super-secret-test-key-32-chars-long"
	tid := "tenant-123"
	now := time.Now().UTC().Truncate(time.Second)

	token, err := SignAccessToken(secret, "user-1", RoleCoach, true, &tid, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := ParseAccessToken(secret, token)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if claims.Subject != "user-1" || claims.Role != RoleCoach || !claims.IsTenantAdmin {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.TenantID == nil || *claims.TenantID != tid {
		t.Fatalf("expected tenant_id %s, got %v", tid, claims.TenantID)
	}
	if claims.ExpiresAt.Sub(claims.IssuedAt.Time) != AccessTokenDuration {
		t.Fatalf("expected ttl %v, got %v", AccessTokenDuration, claims.ExpiresAt.Sub(claims.IssuedAt.Time))
	}

	if _, err := ParseAccessToken("wrong-secret", token); err == nil {
		t.Fatal("expected error with wrong secret")
	}

	expired, err := SignAccessToken(secret, "user-1", RoleCoach, false, &tid, now.Add(-2*AccessTokenDuration))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ParseAccessToken(secret, expired); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestMiddlewaresRBACAndDeactivation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "super-secret-test-key-32-chars-long"
	tid := "tenant-1"
	token, _ := SignAccessToken(secret, "u1", RoleCoach, true, &tid, time.Now())

	tests := []struct {
		name       string
		checker    StatusChecker
		middleware gin.HandlerFunc
		wantStatus int
	}{
		{
			name: "inactive user rejected with 401",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: false, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequireTenantAdmin(),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "inactive tenant rejected with 401",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: false, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequireTenantAdmin(),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "must_change_password blocked with 403",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid, MustChangePassword: true}, nil
			},
			middleware: BlockIfMustChangePassword(),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "standard coach blocked from tenant admin route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: false, TenantID: &tid}, nil
			},
			middleware: RequireTenantAdmin(),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "coach with is_tenant_admin allowed on tenant admin route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequireTenantAdmin(),
			wantStatus: http.StatusOK,
		},
		{
			name: "coach with is_tenant_admin also allowed on coach route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequireCoach(),
			wantStatus: http.StatusOK,
		},
		{
			name: "coach blocked from platform admin route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequirePlatformAdmin(),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "athlete allowed on athlete route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleAthlete, IsTenantAdmin: false, TenantID: &tid}, nil
			},
			middleware: RequireAthlete(),
			wantStatus: http.StatusOK,
		},
		{
			name: "coach blocked from athlete route",
			checker: func(context.Context, string) (UserStatus, error) {
				return UserStatus{Active: true, TenantActive: true, Role: RoleCoach, IsTenantAdmin: true, TenantID: &tid}, nil
			},
			middleware: RequireAthlete(),
			wantStatus: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/test", RequireAuth(secret, tc.checker), tc.middleware, func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d (body: %s)", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

func TestOptionalAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "super-secret-test-key-32-chars-minimum"
	tid := "tenant-1"
	validToken, err := SignAccessToken(secret, "user-1", RoleAthlete, false, &tid, time.Now())
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	makeRouter := func(checker StatusChecker) *gin.Engine {
		r := gin.New()
		r.GET("/pub", OptionalAuth(secret, checker), func(c *gin.Context) {
			u, ok := UserFromContext(c)
			if !ok {
				c.String(http.StatusOK, "anon")
				return
			}
			c.String(http.StatusOK, u.ID)
		})
		return r
	}

	// No header -> anon
	r := makeRouter(nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/pub", nil))
	if w.Code != http.StatusOK || w.Body.String() != "anon" {
		t.Fatalf("expected 200 anon, got %d %q", w.Code, w.Body.String())
	}

	// Invalid token -> anon (never 401)
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/pub", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "anon" {
		t.Fatalf("expected 200 anon on invalid token, got %d %q", w.Code, w.Body.String())
	}

	// Valid token + active user -> user ID
	rActive := makeRouter(func(context.Context, string) (UserStatus, error) {
		return UserStatus{Active: true, TenantActive: true, Role: RoleAthlete, TenantID: &tid}, nil
	})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/pub", nil)
	req.Header.Set("Authorization", "Bearer "+validToken)
	rActive.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "user-1" {
		t.Fatalf("expected 200 user-1, got %d %q", w.Code, w.Body.String())
	}

	// Valid token + inactive user -> anon
	rInactive := makeRouter(func(context.Context, string) (UserStatus, error) {
		return UserStatus{Active: false, TenantActive: true, Role: RoleAthlete, TenantID: &tid}, nil
	})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/pub", nil)
	req.Header.Set("Authorization", "Bearer "+validToken)
	rInactive.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "anon" {
		t.Fatalf("expected 200 anon on inactive user, got %d %q", w.Code, w.Body.String())
	}
}
