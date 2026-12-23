package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/tenant"
)

func TestAuthHandlerLoginCookieAndAntiEnumeration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMemAuthRepo()
	tid := "tenant-1"
	tenants := &fakeTenantLookup{
		items: map[string]tenant.BrandingWithStatus{
			tid: {Actiu: true, Branding: tenant.PublicBranding{NomWeb: "club-1", NomComercial: "Club 1", ColorPrimari: "#1e3a5f", ColorSecundari: "#0d9488", IdiomaDefecte: "ca"}},
		},
	}
	svc := NewService(repo, tenants, &fakeMailer{}, "jwt-secret-long-enough-for-testing-1234", "http://localhost:5173")
	h := NewHandler(svc, false)

	hash, _ := bcrypt.GenerateFromPassword([]byte("secret1234"), bcrypt.DefaultCost)
	repo.users["u1"] = UserRecord{ID: "u1", TenantID: &tid, Nom: "Marta", Email: "marta@club1.cat", PasswordHash: string(hash), Role: authctx.RoleCoach, IsTenantAdmin: true, Idioma: "ca", Actiu: true}

	r := gin.New()
	r.POST("/api/auth/login", h.Login)
	r.POST("/api/auth/forgot-password", h.ForgotPassword)
	r.POST("/api/auth/logout", h.Logout)

	// Login OK sets HttpOnly refresh cookie
	loginBody, _ := json.Marshal(LoginRequest{Email: "marta@club1.cat", Password: "secret1234"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != RefreshCookieName || !cookies[0].HttpOnly {
		t.Fatalf("expected HttpOnly refresh cookie, got %+v", cookies)
	}

	// Wrong password returns generic 401
	badBody, _ := json.Marshal(LoginRequest{Email: "marta@club1.cat", Password: "wrong"})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	// Forgot password returns identical 200 for existing and unknown email
	b1, _ := json.Marshal(ForgotPasswordRequest{Email: "marta@club1.cat"})
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodPost, "/api/auth/forgot-password", bytes.NewReader(b1)))

	b2, _ := json.Marshal(ForgotPasswordRequest{Email: "unknown@club1.cat"})
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodPost, "/api/auth/forgot-password", bytes.NewReader(b2)))

	if w1.Code != http.StatusOK || w2.Code != http.StatusOK || w1.Body.String() != w2.Body.String() {
		t.Fatalf("anti-enumeration violated: %d %s vs %d %s", w1.Code, w1.Body.String(), w2.Code, w2.Body.String())
	}
}
