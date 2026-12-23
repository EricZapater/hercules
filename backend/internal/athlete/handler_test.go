package athlete

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

func TestAthleteHandlerRoutesCoexistenceAndPrivacy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, _, _, t1, _, adminID, coachBID, _, _ := setupAthleteTestEnv()
	h := NewHandler(svc)

	admin := authctx.AuthUser{ID: adminID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coachB := authctx.AuthUser{ID: coachBID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}

	created, err := svc.CreateAthlete(t.Context(), admin, CreateAthleteRequest{
		Nom:               "Laia",
		Cognoms:           "Pujol",
		Email:             "laia@club.cat",
		NotesEntrenador:   "PRIVATE_NOTE_TEST",
		TemporaryPassword: "password123",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	athleteActor := authctx.AuthUser{ID: created.UserID, Role: authctx.RoleAthlete, TenantID: &t1}

	// Gin radix tree coexistence: /athletes/me/billing-profile + /athletes/:athlete_id
	buildRouter := func(actor authctx.AuthUser) *gin.Engine {
		r := gin.New()
		api := r.Group("/api")
		api.Use(func(c *gin.Context) {
			authctx.SetUser(c, actor)
			c.Next()
		})
		self := api.Group("/athletes/me")
		self.Use(authctx.RequireAthlete())
		{
			self.GET("/billing-profile", h.GetMyBillingProfile)
			self.PUT("/billing-profile", h.UpdateMyBillingProfile)
		}
		athletes := api.Group("/athletes")
		athletes.Use(authctx.RequireCoach())
		{
			athletes.GET("", h.ListAthletes)
			athletes.POST("", h.CreateAthlete)
			athletes.GET("/:athlete_id", h.GetAthlete)
			athletes.PATCH("/:athlete_id", h.UpdateAthlete)
			athletes.PATCH("/:athlete_id/status", h.UpdateAthleteStatus)
			athletes.GET("/:athlete_id/status-history", h.ListAthleteStatusHistory)
			adminGroup := athletes.Group("")
			adminGroup.Use(authctx.RequireTenantAdmin())
			{
				adminGroup.POST("/:athlete_id/reassign-coach", h.ReassignCoach)
				adminGroup.GET("/:athlete_id/billing", h.GetAthleteBilling)
				adminGroup.PUT("/:athlete_id/billing", h.UpdateAthleteBilling)
			}
		}
		return r
	}

	// Athlete can access /me/billing-profile without notes_entrenador
	w := httptest.NewRecorder()
	buildRouter(athleteActor).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/athletes/me/billing-profile", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for athlete self profile, got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "PRIVATE_NOTE_TEST") || strings.Contains(w.Body.String(), "notes_entrenador") || strings.Contains(w.Body.String(), "iban") {
		t.Fatalf("notes_entrenador or iban leaked: %s", w.Body.String())
	}

	// Athlete cannot list athletes
	w = httptest.NewRecorder()
	buildRouter(athleteActor).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/athletes", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for athlete listing athletes, got %d", w.Code)
	}

	// Standard coach gets 403 on unassigned athlete
	w = httptest.NewRecorder()
	buildRouter(coachB).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/athletes/"+created.ID, nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unassigned coach, got %d", w.Code)
	}

	// Invalid UUID returns 400
	w = httptest.NewRecorder()
	buildRouter(admin).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/athletes/not-a-uuid", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid uuid, got %d", w.Code)
	}

	// Non-existent valid UUID returns 404
	w = httptest.NewRecorder()
	buildRouter(admin).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/athletes/"+uuid.NewString(), nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown uuid, got %d", w.Code)
	}

	// PATCH clearing birth date with null
	birth := "1994-05-14"
	_, _ = svc.UpdateAthlete(t.Context(), admin, created.ID, UpdateAthleteRequest{
		DataNaixement: NullableDatePatch{Set: true, Value: &birth},
	})
	body, _ := json.Marshal(map[string]any{"data_naixement": nil})
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/athletes/"+created.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	buildRouter(admin).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 clearing birth date, got %d (%s)", w.Code, w.Body.String())
	}
	var det AthleteDetail
	if err := json.Unmarshal(w.Body.Bytes(), &det); err != nil || det.DataNaixement != nil {
		t.Fatalf("expected data_naixement=nil after clearing, got %+v err=%v", det.DataNaixement, err)
	}
}
