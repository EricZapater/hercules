package tenant

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
)

func TestTenantHandlerEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMemRepo()
	svc := NewService(repo, &fakeUploader{}, &fakeMail{}, "http://localhost:5173")
	h := NewHandler(svc)

	res, err := svc.CreateTenant(t.Context(), CreateTenantRequest{
		NomComercial: "Club Trail",
		NomWeb:       "club-trail",
		InitialAdmin: InitialTenantAdminInput{Nom: "Marta", Email: "marta@club.cat", TemporaryPassword: "password123"},
	})
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	r := gin.New()
	r.GET("/api/public/tenants/:nom_web/branding", h.GetPublicBranding)

	tid := res.Tenant.ID
	r.PATCH("/api/tenant/coaches/:coach_id", func(c *gin.Context) {
		authctx.SetUser(c, authctx.AuthUser{ID: res.InitialAdmin.ID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &tid})
		c.Next()
	}, h.UpdateCoach)

	// 200 public branding
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/public/tenants/club-trail/branding", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// 404 unknown nom_web
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/public/tenants/no-existeix/branding", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}

	// 409 LAST_TENANT_ADMIN
	body, _ := json.Marshal(map[string]any{"is_tenant_admin": false})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/tenant/coaches/"+res.InitialAdmin.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d (%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("LAST_TENANT_ADMIN")) {
		t.Fatalf("expected LAST_TENANT_ADMIN code, got %s", w.Body.String())
	}
}
