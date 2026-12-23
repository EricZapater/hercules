package availability

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
)

func buildTestRouter(h *Handler, actor authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	api.Use(func(c *gin.Context) {
		authctx.SetUser(c, actor)
		c.Next()
	})
	av := api.Group("/availability")
	{
		av.GET("/activities", h.ListActivities)
		avAdmin := av.Group("")
		avAdmin.Use(authctx.RequireTenantAdmin())
		{
			avAdmin.POST("/activities", h.CreateActivity)
			avAdmin.PUT("/activities/order", h.ReorderActivities)
			avAdmin.PATCH("/activities/:activity_id", h.UpdateActivity)
			avAdmin.POST("/activities/:activity_id/deactivate", h.DeactivateActivity)
			avAdmin.POST("/activities/:activity_id/reactivate", h.ReactivateActivity)
			avAdmin.PUT("/cron-config", h.UpdateCronConfig)
		}
		avCoach := av.Group("")
		avCoach.Use(authctx.RequireCoach())
		{
			avCoach.GET("/cron-config", h.GetCronConfig)
			avCoach.GET("/weeks", h.ListWeeks)
			avCoach.POST("/weeks", h.OpenWeek)
			avCoach.PATCH("/weeks/:week_id", h.UpdateWeekStatus)
			avCoach.GET("/weeks/:week_id/matrix", h.GetWeekMatrix)
			avCoach.GET("/weeks/:week_id/athletes/:athlete_id", h.GetAthleteWeekDetail)
			avCoach.PUT("/weeks/:week_id/athletes/:athlete_id/managed", h.SetAthleteWeekManaged)
			avCoach.PUT("/weeks/:week_id/athletes/:athlete_id/absent", h.SetAthleteWeekAbsent)
			avCoach.POST("/weeks/:week_id/athletes/:athlete_id/reminder", h.SendAthleteReminder)
		}
		avAthlete := av.Group("/me")
		avAthlete.Use(authctx.RequireAthlete())
		{
			avAthlete.GET("/weeks", h.ListMyWeeks)
			avAthlete.GET("/weeks/:week_id", h.GetMyWeek)
			avAthlete.PUT("/weeks/:week_id", h.SaveMyWeek)
			avAthlete.POST("/weeks/:week_id/copy-day", h.CopyMyDay)
			avAthlete.PUT("/weeks/:week_id/status", h.SetMyWeekStatus)
			avAthlete.POST("/weeks/:week_id/apply-template", h.ApplyMyTemplate)
			avAthlete.GET("/templates", h.ListMyTemplates)
			avAthlete.POST("/templates", h.CreateMyTemplate)
			avAthlete.DELETE("/templates/:template_id", h.DeleteMyTemplate)
		}
	}
	return r
}

func doJSON(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAvailabilityHandlerEndpointsAndErrors(t *testing.T) {
	e := setupTestEnv()
	h := NewHandler(e.svc)

	// Invalid UUID returns 404
	w := doJSON(buildTestRouter(h, e.admin1), http.MethodPatch, "/api/availability/activities/not-a-uuid", map[string]any{"nom": "X"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for invalid uuid, got %d", w.Code)
	}

	// Create two activities
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPost, "/api/availability/activities", map[string]any{"nom": "Córrer", "color": "#0d9488", "icona": "🏃"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 create activity, got %d (%s)", w.Code, w.Body.String())
	}
	var a1 Activity
	_ = json.Unmarshal(w.Body.Bytes(), &a1)

	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPost, "/api/availability/activities", map[string]any{"nom": "Bici", "color": "#2563eb"})
	var a2 Activity
	_ = json.Unmarshal(w.Body.Bytes(), &a2)

	// PATCH {"icona": null} clears icona
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPatch, "/api/availability/activities/"+a1.ID, map[string]any{"icona": nil})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 clearing icona, got %d (%s)", w.Code, w.Body.String())
	}
	var a1Updated Activity
	_ = json.Unmarshal(w.Body.Bytes(), &a1Updated)
	if a1Updated.Icona != nil {
		t.Fatalf("expected icona=nil, got %v", *a1Updated.Icona)
	}

	// Reorder -> 204
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPut, "/api/availability/activities/order", map[string]any{"activity_ids": []string{a2.ID, a1.ID}})
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 reorder, got %d (%s)", w.Code, w.Body.String())
	}

	// Open week -> 201
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPost, "/api/availability/weeks", map[string]any{"week_start": "2027-01-04"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 open week, got %d (%s)", w.Code, w.Body.String())
	}
	var week Week
	_ = json.Unmarshal(w.Body.Bytes(), &week)

	// Standard coach forbidden on admin route; athlete forbidden on coach route
	w = doJSON(buildTestRouter(h, e.coachB1), http.MethodPost, "/api/availability/activities", map[string]any{"nom": "Swim", "color": "#000000"})
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for coachB1 creating activity, got %d", w.Code)
	}
	w = doJSON(buildTestRouter(h, e.ath1Actor), http.MethodGet, "/api/availability/weeks", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for athlete listing coach weeks, got %d", w.Code)
	}

	// Athlete saves week, saves template, deactivates a2, applies template -> omitted_entries=1
	w = doJSON(buildTestRouter(h, e.ath1Actor), http.MethodPut, "/api/availability/me/weeks/"+week.ID, map[string]any{
		"entries": []map[string]any{
			{"dia": 0, "ordre": 0, "activitat_id": a1.ID, "durada_hores": 1},
			{"dia": 1, "ordre": 0, "activitat_id": a2.ID, "durada_hores": 1.5},
		},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 save week, got %d (%s)", w.Code, w.Body.String())
	}
	w = doJSON(buildTestRouter(h, e.ath1Actor), http.MethodPost, "/api/availability/me/templates", map[string]any{"nom": "Base", "week_id": week.ID})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 create template, got %d (%s)", w.Code, w.Body.String())
	}
	var tpl WeekTemplate
	_ = json.Unmarshal(w.Body.Bytes(), &tpl)

	_, _ = e.svc.DeactivateActivity(t.Context(), e.admin1, a2.ID, true)
	w = doJSON(buildTestRouter(h, e.ath1Actor), http.MethodPost, "/api/availability/me/weeks/"+week.ID+"/apply-template", map[string]any{"template_id": tpl.ID})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 apply template, got %d (%s)", w.Code, w.Body.String())
	}
	var applyRes struct {
		OmittedEntries int `json:"omitted_entries"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &applyRes)
	if applyRes.OmittedEntries != 1 {
		t.Fatalf("expected omitted_entries=1, got %d", applyRes.OmittedEntries)
	}

	// Reminder -> 202 then 429
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPost, "/api/availability/weeks/"+week.ID+"/athletes/"+e.ath1.ID+"/reminder", nil)
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 first reminder, got %d (%s)", w.Code, w.Body.String())
	}
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPost, "/api/availability/weeks/"+week.ID+"/athletes/"+e.ath1.ID+"/reminder", nil)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 second reminder, got %d (%s)", w.Code, w.Body.String())
	}

	// Close week -> athlete PUT returns 409 WEEK_CLOSED
	w = doJSON(buildTestRouter(h, e.admin1), http.MethodPatch, "/api/availability/weeks/"+week.ID, map[string]any{"estat": "tancada"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 close week, got %d", w.Code)
	}
	w = doJSON(buildTestRouter(h, e.ath1Actor), http.MethodPut, "/api/availability/me/weeks/"+week.ID, map[string]any{"entries": []any{}})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 WEEK_CLOSED, got %d (%s)", w.Code, w.Body.String())
	}
}
