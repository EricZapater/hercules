package academy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
)

func setupTestRouter(svc *Service, actor authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewHandler(svc)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		authctx.SetUser(c, actor)
		c.Next()
	})
	api := r.Group("/api/academy")
	api.GET("/categories", h.ListCategories)
	api.POST("/categories", h.CreateCategory)
	api.DELETE("/categories/:category_id", h.DeleteCategory)
	api.GET("/coaches", h.ListFilterCoaches)
	api.GET("/lessons", h.ListManageLessons)
	api.POST("/lessons", h.CreateLesson)
	api.DELETE("/lessons/:lesson_id", h.DeleteLesson)
	api.GET("/lessons/:lesson_id/progress", h.GetLessonProgressSummary)
	api.GET("/catalog", h.ListAthleteCatalog)
	api.GET("/catalog/:lesson_id", h.GetAthleteLessonDetail)
	return r
}

func TestAcademyHandlerRBACAndStatuses(t *testing.T) {
	svc, _, _, admin, coach1, _, athlete1, platformAdmin := newTestEnv()

	// platform_admin -> 403
	rPA := setupTestRouter(svc, platformAdmin)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/academy/categories", nil)
	rPA.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for platform_admin, got %d", w.Code)
	}

	// athlete -> 403 en gestió; 200 en catàleg
	rAth := setupTestRouter(svc, athlete1)
	w = httptest.NewRecorder()
	rAth.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/academy/categories", bytes.NewBufferString(`{"nom":"Test"}`)))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for athlete creating category, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	rAth.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/academy/catalog", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for athlete catalog, got %d", w.Code)
	}

	// coach estàndard -> 403 en /coaches (només admin)
	rC := setupTestRouter(svc, coach1)
	w = httptest.NewRecorder()
	rC.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/academy/coaches", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin coach listing coaches, got %d", w.Code)
	}

	// admin -> 200 en /coaches, 201 crear categoria, 201 crear lliçó, 409 CATEGORY_HAS_LESSONS, 400 DELETE sense confirm
	rAdm := setupTestRouter(svc, admin)
	w = httptest.NewRecorder()
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/academy/coaches", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin /coaches, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/academy/categories", bytes.NewBufferString(`{"nom":"Força"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating category, got %d: %s", w.Code, w.Body.String())
	}
	var cat AcademyCategory
	_ = json.Unmarshal(w.Body.Bytes(), &cat)

	w = httptest.NewRecorder()
	body := `{"titol":"Core bàsic","categoria_id":"` + cat.ID + `"}`
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/academy/lessons", bytes.NewBufferString(body)))
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating lesson, got %d: %s", w.Code, w.Body.String())
	}
	var lesson ManageLessonDetail
	_ = json.Unmarshal(w.Body.Bytes(), &lesson)

	w = httptest.NewRecorder()
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/academy/categories/"+cat.ID, nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 CATEGORY_HAS_LESSONS, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/academy/lessons/"+lesson.ID, nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting lesson without confirm=true, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	rAdm.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/academy/lessons/"+lesson.ID+"?confirm=true", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting lesson with confirm=true, got %d", w.Code)
	}
}
