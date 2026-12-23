package club

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

func setupTestRouter(svc *Service, actor authctx.AuthUser) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(svc)

	r.Use(func(c *gin.Context) {
		c.Set("hercules_auth_user", actor)
		c.Next()
	})

	g := r.Group("/api/club")
	g.GET("/events", h.ListEvents)
	g.POST("/events", h.CreateEvent)
	g.GET("/events/:event_id", h.GetEvent)
	g.DELETE("/events/:event_id", h.DeleteEvent)
	g.DELETE("/events/:event_id/modalities/:modality_id", h.DeleteModality)
	g.GET("/events/:event_id/registrations", h.ListRegistrations)
	g.POST("/events/:event_id/registrations/me", h.RegisterCurrentUser)
	return r
}

func TestClubHandlerErrorCodesAndPrivacy(t *testing.T) {
	repo := newFakeRepo()
	store := newMemStorage()
	svc := NewService(repo, store)

	tid := uuid.NewString()
	coachID := uuid.NewString()
	repo.users[coachID] = struct{ nom, cognoms, role string }{"Marta", "Puig", "coach"}
	actor := authctx.AuthUser{ID: coachID, Role: authctx.RoleCoach, TenantID: &tid}
	r := setupTestRouter(svc, actor)

	// POST oberta sense modalitats -> 400 EVENT_REQUIRES_MODALITY
	body, _ := json.Marshal(CreateClubEventRequest{
		Tipus:    EventTypeSortida,
		Titol:    "Sortida",
		Esport:   SportTrail,
		DataHora: time.Now().Add(24 * time.Hour),
		Estat:    EventStatusOberta,
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/club/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "EVENT_REQUIRES_MODALITY") {
		t.Fatalf("expected 400 EVENT_REQUIRES_MODALITY, got %d %s", w.Code, w.Body.String())
	}

	// Crea event obert amb 1 modalitat
	body, _ = json.Marshal(CreateClubEventRequest{
		Tipus:    EventTypeSortida,
		Titol:    "Serra de Busa",
		Esport:   SportTrail,
		DataHora: time.Now().Add(24 * time.Hour),
		Estat:    EventStatusOberta,
		Modalities: []CreateClubModalityRequest{
			{Nom: "Curta 14K", ColorHex: "#0d9488", Nivell: LevelIntermedi},
		},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/club/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d %s", w.Code, w.Body.String())
	}
	var created ClubEventDetail
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	// DELETE última modalitat d'event obert -> 409 EVENT_REQUIRES_MODALITY
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodDelete, "/api/club/events/"+created.ID+"/modalities/"+created.Modalities[0].ID, nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "EVENT_REQUIRES_MODALITY") {
		t.Fatalf("expected 409 EVENT_REQUIRES_MODALITY, got %d %s", w.Code, w.Body.String())
	}

	// Inscriure's i verificar que GET registrations NO exposa email
	regBody, _ := json.Marshal(RegisterClubEventRequest{ModalityID: created.Modalities[0].ID})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/club/events/"+created.ID+"/registrations/me", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 register, got %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/club/events/"+created.ID+"/registrations", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 list regs, got %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(strings.ToLower(w.Body.String()), `"email"`) {
		t.Fatalf("registrations response MUST NOT expose email: %s", w.Body.String())
	}
}
