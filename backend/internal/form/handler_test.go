package form

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
)

func newTestRouter(env *testEnv, actor *authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(env.svc)

	api := r.Group("/api")
	api.GET("/public/tenants/:nom_web/forms/:slug", h.GetPublicForm)
	api.POST("/public/tenants/:nom_web/forms/:slug/responses", func(c *gin.Context) {
		if actor != nil {
			authctx.SetUser(c, *actor)
		}
		h.SubmitPublicFormResponse(c)
	})
	api.GET("/public/tenants/:nom_web/forms/:slug/share", h.GetPublicFormShareHTML)

	forms := api.Group("/forms")
	forms.Use(func(c *gin.Context) {
		if actor == nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		authctx.SetUser(c, *actor)
		c.Next()
	}, authctx.RequireCoach())
	{
		forms.GET("/coaches", h.ListAssignableCoaches)
		forms.GET("", h.ListForms)
		forms.POST("", h.CreateForm)
		forms.GET("/:form_id", h.GetForm)
		forms.PUT("/:form_id", h.UpdateForm)
		forms.DELETE("/:form_id", h.DeleteForm)
		forms.PATCH("/:form_id/status", h.UpdateFormStatus)
		forms.POST("/:form_id/cover", h.UploadFormCover)
		forms.DELETE("/:form_id/cover", h.DeleteFormCover)
		forms.POST("/:form_id/clone", h.CloneForm)
		forms.GET("/:form_id/responses", h.ListResponses)
		forms.GET("/:form_id/responses/export", h.ExportResponsesCSV)
		forms.GET("/:form_id/responses/:response_id", h.GetResponse)
		forms.PATCH("/:form_id/responses/:response_id", h.UpdateResponse)
		forms.POST("/:form_id/responses/:response_id/create-athlete", h.CreateAthleteFromResponse)
	}
	return r
}

func makePNGBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestHandlersEndToEndRBACAndCSV(t *testing.T) {
	env := newTestEnv()

	// Athlete blocked from private /api/forms
	athRouter := newTestRouter(env, &env.ath1User)
	w := httptest.NewRecorder()
	athRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/forms", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for athlete on /api/forms, got %d", w.Code)
	}

	coachRouter := newTestRouter(env, &env.coach1)

	// Create form
	body := `{"titol":"Prova HTTP","questions":[{"pregunta":"Nom equip","tipus":"text","obligatori":true}]}`
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/forms", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	coachRouter.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 create form, got %d body=%s", w.Code, w.Body.String())
	}
	var created FormDetail
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Assignable coaches available for standard coach
	w = httptest.NewRecorder()
	coachRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/forms/coaches", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Anna") {
		t.Fatalf("expected 200 coaches list, got %d body=%s", w.Code, w.Body.String())
	}

	// Upload valid PNG cover
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	fw, _ := mw.CreateFormFile("file", "cover.png")
	_, _ = fw.Write(makePNGBytes(t))
	_ = mw.Close()

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/forms/"+created.ID+"/cover", &mpBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	coachRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "imatge_portada_url") {
		t.Fatalf("expected 200 upload cover, got %d body=%s", w.Code, w.Body.String())
	}

	// Public GET + Share HTML
	pubRouter := newTestRouter(env, nil)
	w = httptest.NewRecorder()
	pubRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/public/tenants/club-trail/forms/"+created.Slug, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 public form, got %d body=%s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	pubRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/public/tenants/club-trail/forms/"+created.Slug+"/share", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected 200 text/html share page, got %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	// Public submit
	subBody := `{"nom":"Oriol","cognoms":"Pujol","email":"oriol@example.com","answers":[{"question_id":"` + created.Questions[0].ID + `","value":"Montseny"}]}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/public/tenants/club-trail/forms/"+created.Slug+"/responses", strings.NewReader(subBody))
	req.Header.Set("Content-Type", "application/json")
	pubRouter.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 submit, got %d body=%s", w.Code, w.Body.String())
	}

	// Duplicate email -> 409 FORM_ALREADY_SUBMITTED
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/public/tenants/club-trail/forms/"+created.Slug+"/responses", strings.NewReader(subBody))
	req.Header.Set("Content-Type", "application/json")
	pubRouter.ServeHTTP(w, req)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "FORM_ALREADY_SUBMITTED") {
		t.Fatalf("expected 409 FORM_ALREADY_SUBMITTED, got %d body=%s", w.Code, w.Body.String())
	}

	// Export CSV
	w = httptest.NewRecorder()
	coachRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/forms/"+created.ID+"/responses/export", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "text/csv") || !strings.Contains(w.Body.String(), "oriol@example.com") {
		t.Fatalf("expected 200 CSV export, got %d %q body=%s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}

	// Delete form with responses -> 409 FORM_HAS_RESPONSES
	w = httptest.NewRecorder()
	coachRouter.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/forms/"+created.ID+"?confirm=true", nil))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "FORM_HAS_RESPONSES") {
		t.Fatalf("expected 409 FORM_HAS_RESPONSES, got %d body=%s", w.Code, w.Body.String())
	}

	// Cross-tenant coach gets 404
	t2Router := newTestRouter(env, &env.coachT2)
	w = httptest.NewRecorder()
	t2Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/forms/"+created.ID, nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 cross-tenant, got %d", w.Code)
	}
}
