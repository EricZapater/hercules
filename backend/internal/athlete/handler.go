package athlete

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListAthletes(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	f, err := parseListFilter(c)
	if err != nil {
		handleError(c, err)
		return
	}
	res, err := h.service.ListAthletes(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateAthlete(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req CreateAthleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.CreateAthlete(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) GetAthlete(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	res, err := h.service.GetAthlete(c.Request.Context(), actor, athleteID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateAthlete(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	var req UpdateAthleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateAthlete(c.Request.Context(), actor, athleteID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReassignCoach(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	var req ReassignAthleteCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.ReassignCoach(c.Request.Context(), actor, athleteID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateAthleteStatus(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	var req UpdateAthleteStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateAthleteStatus(c.Request.Context(), actor, athleteID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ListAthleteStatusHistory(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	res, err := h.service.ListStatusHistory(c.Request.Context(), actor, athleteID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetAthleteBilling(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	res, err := h.service.GetAthleteBilling(c.Request.Context(), actor, athleteID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateAthleteBilling(c *gin.Context) {
	actor, athleteID, ok := requireActorAndAthleteID(c)
	if !ok {
		return
	}
	var req UpdateAthleteBillingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateAthleteBilling(c.Request.Context(), actor, athleteID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetMyBillingProfile(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	res, err := h.service.GetMyBillingProfile(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateMyBillingProfile(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req UpdateAthleteSelfFiscalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateMyBillingProfile(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func requireActorAndAthleteID(c *gin.Context) (authctx.AuthUser, string, bool) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return authctx.AuthUser{}, "", false
	}
	athleteID := strings.TrimSpace(c.Param("athlete_id"))
	if _, err := uuid.Parse(athleteID); err != nil {
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid athlete_id", map[string]string{"athlete_id": "Must be a valid UUID"})
		return authctx.AuthUser{}, "", false
	}
	return actor, athleteID, true
}

func parseListFilter(c *gin.Context) (ListFilter, error) {
	f := ListFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		Page:     1,
		PageSize: 10,
	}
	if len(f.Search) > 100 {
		return ListFilter{}, &ValidationError{
			Message: "Search term is too long",
			Fields:  map[string]string{"search": "Must be at most 100 characters"},
		}
	}
	if raw := c.Query("actiu"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return ListFilter{}, &ValidationError{
				Message: "Invalid actiu filter",
				Fields:  map[string]string{"actiu": "Must be true or false"},
			}
		}
		f.Actiu = &b
	}
	if raw := strings.TrimSpace(c.Query("coach_id")); raw != "" {
		if _, err := uuid.Parse(raw); err != nil {
			return ListFilter{}, &ValidationError{
				Message: "Invalid coach_id filter",
				Fields:  map[string]string{"coach_id": "Must be a valid UUID"},
			}
		}
		f.CoachID = &raw
	}
	if raw := c.Query("page"); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil && p >= 1 {
			f.Page = p
		}
	}
	if raw := c.Query("page_size"); raw != "" {
		if ps, err := strconv.Atoi(raw); err == nil {
			f.PageSize = ps
		}
	}
	return f, nil
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrEmailTaken):
		response.Error(c, http.StatusConflict, "EMAIL_TAKEN", "This email address is already in use")
	case errors.Is(err, ErrAthleteLimitReached):
		response.Error(c, http.StatusConflict, "ATHLETE_LIMIT_REACHED", "Maximum number of active athletes reached for this club")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}
