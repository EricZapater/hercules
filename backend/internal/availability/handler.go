package availability

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func handleError(c *gin.Context, err error) {
	var val *ValidationError
	switch {
	case errors.As(err, &val):
		response.ErrorWithFields(c, http.StatusBadRequest, val.Code, val.Message, val.Fields)
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrNameTaken):
		response.Error(c, http.StatusConflict, "ACTIVITY_NAME_TAKEN", "An active activity with this name already exists")
	case errors.Is(err, ErrWeekExists):
		response.Error(c, http.StatusConflict, "WEEK_EXISTS", "This week already exists")
	case errors.Is(err, ErrWeekClosed):
		response.Error(c, http.StatusConflict, "WEEK_CLOSED", "This week is closed")
	case errors.Is(err, ErrTemplateNameTake):
		response.Error(c, http.StatusConflict, "TEMPLATE_NAME_TAKEN", "A template with this name already exists")
	case errors.Is(err, ErrReminderNotApplicable):
		response.Error(c, http.StatusConflict, "REMINDER_NOT_APPLICABLE", "A reminder cannot be sent for this athlete/week")
	case errors.Is(err, ErrRateLimited):
		response.Error(c, http.StatusTooManyRequests, "REMINDER_RATE_LIMITED", "A reminder was already sent in the last 24 hours")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}

func actorOf(c *gin.Context) (authctx.AuthUser, bool) {
	u, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}
	return u, ok
}

// uuidParam valida un paràmetre de ruta UUID; si no ho és retorna 404.
func uuidParam(c *gin.Context, name string) (string, bool) {
	v := c.Param(name)
	if _, err := uuid.Parse(v); err != nil {
		handleError(c, ErrNotFound)
		return "", false
	}
	return v, true
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return false
	}
	return true
}

func boolQuery(c *gin.Context, name string) *bool {
	if v := c.Query(name); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return &b
		}
	}
	return nil
}

func intQuery(c *gin.Context, name string) int {
	n, _ := strconv.Atoi(c.Query(name))
	return n
}

// ---------- Activitats ----------

func (h *Handler) ListActivities(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	items, err := h.service.ListActivities(c.Request.Context(), actor, boolQuery(c, "activa"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateActivity(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	var in ActivityInput
	if !bindJSON(c, &in) {
		return
	}
	a, err := h.service.CreateActivity(c.Request.Context(), actor, in)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, a)
}

func (h *Handler) ReorderActivities(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	var in struct {
		ActivityIDs []string `json:"activity_ids"`
	}
	if !bindJSON(c, &in) {
		return
	}
	for _, id := range in.ActivityIDs {
		if _, err := uuid.Parse(id); err != nil {
			handleError(c, ErrNotFound)
			return
		}
	}
	if err := h.service.ReorderActivities(c.Request.Context(), actor, in.ActivityIDs); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UpdateActivity(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "activity_id")
	if !ok {
		return
	}
	var in ActivityUpdate
	if !bindJSON(c, &in) {
		return
	}
	a, err := h.service.UpdateActivity(c.Request.Context(), actor, id, in)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, a)
}

func (h *Handler) DeactivateActivity(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "activity_id")
	if !ok {
		return
	}
	var in struct {
		Confirm bool `json:"confirm"`
	}
	if !bindJSON(c, &in) {
		return
	}
	a, err := h.service.DeactivateActivity(c.Request.Context(), actor, id, in.Confirm)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, a)
}

func (h *Handler) ReactivateActivity(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "activity_id")
	if !ok {
		return
	}
	a, err := h.service.ReactivateActivity(c.Request.Context(), actor, id)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, a)
}

// ---------- Cron ----------

func (h *Handler) GetCronConfig(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	cfg, err := h.service.GetCronConfig(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, cfg)
}

func (h *Handler) UpdateCronConfig(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	var in CronConfigInput
	if !bindJSON(c, &in) {
		return
	}
	cfg, err := h.service.UpdateCronConfig(c.Request.Context(), actor, in)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, cfg)
}

// ---------- Setmanes ----------

func (h *Handler) ListWeeks(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	res, err := h.service.ListWeeks(c.Request.Context(), actor, c.Query("estat"), intQuery(c, "page"), intQuery(c, "page_size"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) OpenWeek(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	var in struct {
		WeekStart string `json:"week_start"`
	}
	if !bindJSON(c, &in) {
		return
	}
	w, err := h.service.OpenWeek(c.Request.Context(), actor, in.WeekStart)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, w)
}

func (h *Handler) UpdateWeekStatus(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	var in struct {
		Estat string `json:"estat"`
	}
	if !bindJSON(c, &in) {
		return
	}
	w, err := h.service.UpdateWeekStatus(c.Request.Context(), actor, id, in.Estat)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, w)
}

// ---------- Atleta ----------

func (h *Handler) ListMyWeeks(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	items, err := h.service.ListMyWeeks(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *Handler) GetMyWeek(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	aw, err := h.service.GetMyWeek(c.Request.Context(), actor, id)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, aw)
}

func (h *Handler) SaveMyWeek(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	var in AthleteWeekInput
	if !bindJSON(c, &in) {
		return
	}
	aw, err := h.service.SaveMyWeek(c.Request.Context(), actor, id, in)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, aw)
}

func (h *Handler) CopyMyDay(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	var in struct {
		FromDay int   `json:"from_day"`
		ToDays  []int `json:"to_days"`
	}
	if !bindJSON(c, &in) {
		return
	}
	aw, err := h.service.CopyMyDay(c.Request.Context(), actor, id, in.FromDay, in.ToDays)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, aw)
}

func (h *Handler) SetMyWeekStatus(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	var in struct {
		EstatAtleta string `json:"estat_atleta"`
	}
	if !bindJSON(c, &in) {
		return
	}
	aw, err := h.service.SetMyWeekStatus(c.Request.Context(), actor, id, in.EstatAtleta)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, aw)
}

func (h *Handler) ApplyMyTemplate(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	var in struct {
		TemplateID string `json:"template_id"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if _, err := uuid.Parse(in.TemplateID); err != nil {
		handleError(c, ErrNotFound)
		return
	}
	aw, omitted, err := h.service.ApplyMyTemplate(c.Request.Context(), actor, id, in.TemplateID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"week": aw, "omitted_entries": omitted})
}

func (h *Handler) ListMyTemplates(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	items, err := h.service.ListMyTemplates(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateMyTemplate(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	var in struct {
		Nom    string `json:"nom"`
		WeekID string `json:"week_id"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if _, err := uuid.Parse(in.WeekID); err != nil {
		handleError(c, ErrNotFound)
		return
	}
	t, err := h.service.CreateMyTemplate(c.Request.Context(), actor, in.Nom, in.WeekID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, t)
}

func (h *Handler) DeleteMyTemplate(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "template_id")
	if !ok {
		return
	}
	if err := h.service.DeleteMyTemplate(c.Request.Context(), actor, id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- Entrenador ----------

func (h *Handler) GetWeekMatrix(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	id, ok := uuidParam(c, "week_id")
	if !ok {
		return
	}
	f := MatrixFilter{Absent: boolQuery(c, "absent"), EstatAtleta: c.Query("estat_atleta"), Page: intQuery(c, "page"), PageSize: intQuery(c, "page_size")}
	if f.Actiu = boolQuery(c, "actiu"); f.Actiu == nil {
		t := true
		f.Actiu = &t
	}
	if cid := c.Query("coach_id"); cid != "" {
		if _, err := uuid.Parse(cid); err != nil {
			handleError(c, validation("VALIDATION_ERROR", "Invalid coach_id", map[string]string{"coach_id": "must be a UUID"}))
			return
		}
		f.CoachID = &cid
	}
	res, err := h.service.GetMatrix(c.Request.Context(), actor, id, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func weekAthleteParams(c *gin.Context) (week, ath string, ok bool) {
	if week, ok = uuidParam(c, "week_id"); !ok {
		return
	}
	ath, ok = uuidParam(c, "athlete_id")
	return
}

func (h *Handler) GetAthleteWeekDetail(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	week, ath, ok := weekAthleteParams(c)
	if !ok {
		return
	}
	aw, err := h.service.GetAthleteWeekDetail(c.Request.Context(), actor, week, ath)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, aw)
}

func (h *Handler) SetAthleteWeekManaged(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	week, ath, ok := weekAthleteParams(c)
	if !ok {
		return
	}
	var in struct {
		Gestionada *bool `json:"gestionada"`
		SendEmail  bool  `json:"send_email"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if in.Gestionada == nil {
		handleError(c, validation("VALIDATION_ERROR", "gestionada is required", map[string]string{"gestionada": "required"}))
		return
	}
	row, err := h.service.SetManaged(c.Request.Context(), actor, week, ath, *in.Gestionada, in.SendEmail)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, row)
}

func (h *Handler) SetAthleteWeekAbsent(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	week, ath, ok := weekAthleteParams(c)
	if !ok {
		return
	}
	var in struct {
		Absent *bool `json:"absent"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if in.Absent == nil {
		handleError(c, validation("VALIDATION_ERROR", "absent is required", map[string]string{"absent": "required"}))
		return
	}
	row, err := h.service.SetAbsent(c.Request.Context(), actor, week, ath, *in.Absent)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, row)
}

func (h *Handler) SendAthleteReminder(c *gin.Context) {
	actor, ok := actorOf(c)
	if !ok {
		return
	}
	week, ath, ok := weekAthleteParams(c)
	if !ok {
		return
	}
	at, err := h.service.SendReminder(c.Request.Context(), actor, week, ath)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusAccepted, gin.H{"last_reminder_at": at})
}
