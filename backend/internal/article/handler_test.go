package article

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

func setupArticleRouter(svc *Service, actor authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		authctx.SetUser(c, actor)
		c.Next()
	})
	h := NewHandler(svc)
	r.GET("/articles", h.ListArticles)
	r.POST("/articles", h.CreateArticle)
	r.GET("/articles/:article_id", h.GetArticle)
	r.PUT("/articles/:article_id", h.UpdateArticle)
	r.PATCH("/articles/:article_id/status", h.UpdateArticleStatus)
	return r
}

func TestArticleHandlerEndpoints(t *testing.T) {
	t1 := uuid.NewString()
	admin := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coach := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}
	svc := NewService(newMemArticleRepo())

	// RBAC 403
	rCoach := setupArticleRouter(svc, coach)
	req := httptest.NewRequest(http.MethodGet, "/articles", nil)
	w := httptest.NewRecorder()
	rCoach.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for standard coach, got %d", w.Code)
	}

	// Create 201
	rAdmin := setupArticleRouter(svc, admin)
	body, _ := json.Marshal(map[string]any{
		"codi":               "Q-MES",
		"nom":                "Quota Mensual",
		"categoria":          "quota_recurrent",
		"periodicitat_mesos": 1,
		"preu_base":          55,
		"iva_percentatge":    21,
	})
	w = httptest.NewRecorder()
	rAdmin.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/articles", bytes.NewReader(body)))
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Duplicate 409 ARTICLE_CODE_TAKEN
	w = httptest.NewRecorder()
	rAdmin.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/articles", bytes.NewReader(body)))
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
}
