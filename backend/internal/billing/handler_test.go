package billing

import (
	"bytes"
	"encoding/hex"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

func setupBillingRouter(svc *Service, actor authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		authctx.SetUser(c, actor)
		c.Next()
	})
	h := NewHandler(svc)
	r.GET("/billing/config", h.GetConfig)
	r.GET("/billing/certificates", h.ListCertificates)
	r.POST("/billing/certificates", h.UploadCertificate)
	r.GET("/billing/my-invoices", h.ListMyInvoices)
	return r
}

func TestBillingHandlerSecurityAndCertificateUpload(t *testing.T) {
	t1 := uuid.NewString()
	admin := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	platformAdmin := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RolePlatformAdmin}
	keyHex := hex.EncodeToString(make([]byte, 32))
	svc := NewService(newMemBillingRepo(), stubBranding{}, stubAthleteRef{}, nil, keyHex)

	// platform_admin -> 403 on certificates and config
	rPlat := setupBillingRouter(svc, platformAdmin)
	w := httptest.NewRecorder()
	rPlat.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/billing/certificates", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for platform_admin on certificates, got %d", w.Code)
	}

	// Upload valid certificate -> 201
	now := time.Now().UTC()
	p12 := buildTestPKCS12(t, "pass123", now.Add(-time.Hour), now.Add(60*24*time.Hour), "CLUB TRAIL", "G65432109")
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "cert.p12")
	_, _ = fw.Write(p12)
	_ = mw.WriteField("password", "pass123")
	_ = mw.Close()

	rAdmin := setupBillingRouter(svc, admin)
	req := httptest.NewRequest(http.MethodPost, "/billing/certificates", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w = httptest.NewRecorder()
	rAdmin.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 on cert upload, got %d: %s", w.Code, w.Body.String())
	}

	// Missing CERT_ENCRYPTION_KEY -> 503
	svcNoKey := NewService(newMemBillingRepo(), stubBranding{}, stubAthleteRef{}, nil, "")
	var buf2 bytes.Buffer
	mw2 := multipart.NewWriter(&buf2)
	fw2, _ := mw2.CreateFormFile("file", "cert.p12")
	_, _ = fw2.Write(p12)
	_ = mw2.WriteField("password", "pass123")
	_ = mw2.Close()
	rNoKey := setupBillingRouter(svcNoKey, admin)
	req2 := httptest.NewRequest(http.MethodPost, "/billing/certificates", &buf2)
	req2.Header.Set("Content-Type", mw2.FormDataContentType())
	w2 := httptest.NewRecorder()
	rNoKey.ServeHTTP(w2, req2)
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without CERT_ENCRYPTION_KEY, got %d", w2.Code)
	}
}
