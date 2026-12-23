package club

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
	"hercules/backend/internal/shared/storage"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func requireActor(c *gin.Context) (Actor, bool) {
	user, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return Actor{}, false
	}
	if user.TenantID == nil || *user.TenantID == "" {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return Actor{}, false
	}
	return Actor{
		UserID:        user.ID,
		TenantID:      *user.TenantID,
		Role:          user.Role,
		IsTenantAdmin: user.IsTenantAdmin,
	}, true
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
	case errors.Is(err, ErrEventRequiresModality):
		// POST/PUT/PATCH event retorna 400; DELETE modality retorna 409 (gestionat al handler especific)
		response.Error(c, http.StatusBadRequest, "EVENT_REQUIRES_MODALITY", "Event requires at least one modality to be open")
	case errors.Is(err, ErrLimitBelowRegistrations):
		response.Error(c, http.StatusBadRequest, "LIMIT_BELOW_REGISTRATIONS", "limit_places cannot be lower than current registrations")
	case errors.Is(err, ErrEventHasRegistrations):
		response.Error(c, http.StatusConflict, "EVENT_HAS_REGISTRATIONS", "Cannot delete event with active registrations")
	case errors.Is(err, ErrModalityHasRegistrations):
		response.Error(c, http.StatusConflict, "MODALITY_HAS_REGISTRATIONS", "Cannot delete modality with active registrations")
	case errors.Is(err, ErrEventNotOpen):
		response.Error(c, http.StatusConflict, "EVENT_NOT_OPEN", "Event is not open for registrations")
	case errors.Is(err, ErrEventFull):
		response.Error(c, http.StatusConflict, "EVENT_FULL", "Event has reached its maximum capacity")
	case errors.Is(err, ErrAlreadyRegistered):
		response.Error(c, http.StatusConflict, "ALREADY_REGISTERED", "User is already registered for this event")
	case errors.Is(err, ErrInvalidGPX):
		response.Error(c, http.StatusBadRequest, "INVALID_GPX", err.Error())
	case errors.Is(err, ErrInvalidImageType):
		response.Error(c, http.StatusBadRequest, "INVALID_IMAGE_TYPE", "Only JPEG, PNG, and WebP images are allowed")
	case errors.Is(err, ErrFileTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Uploaded file exceeds maximum allowed size")
	case errors.Is(err, storage.ErrStorageLimitExceeded):
		response.Error(c, http.StatusConflict, "STORAGE_LIMIT_REACHED", "Storage limit reached for this club")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

func (h *Handler) ListEvents(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	filter := ListEventsFilter{
		Search: c.Query("search"),
		Tipus:  strings.TrimSpace(c.Query("tipus")),
		Estat:  strings.TrimSpace(c.Query("estat")),
		Esport: strings.TrimSpace(c.Query("esport")),
		Scope:  strings.TrimSpace(c.Query("scope")),
	}
	if p := strings.TrimSpace(c.Query("page")); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid page parameter")
			return
		}
		filter.Page = v
	}
	if ps := strings.TrimSpace(c.Query("page_size")); ps != "" {
		v, err := strconv.Atoi(ps)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid page_size parameter")
			return
		}
		filter.PageSize = v
	}

	res, err := h.svc.ListEvents(c.Request.Context(), actor, filter)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateEvent(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateClubEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateEvent(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) GetEvent(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.GetEvent(c.Request.Context(), actor, c.Param("event_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateEvent(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateClubEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateEvent(c.Request.Context(), actor, c.Param("event_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateEventStatus(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateClubEventStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateEventStatus(c.Request.Context(), actor, c.Param("event_id"), req.Estat)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteEvent(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	confirm := strings.EqualFold(strings.TrimSpace(c.Query("confirm")), "true")
	if err := h.svc.DeleteEvent(c.Request.Context(), actor, c.Param("event_id"), confirm); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func readMultipartFile(c *gin.Context, maxBytes int64) (string, []byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+(1<<20))
	fileHeader, err := c.FormFile("file")
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "too large") {
			response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Uploaded file exceeds maximum allowed size")
			return "", nil, false
		}
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing file field")
		return "", nil, false
	}
	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Could not read uploaded file")
		return "", nil, false
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Could not read uploaded file")
		return "", nil, false
	}
	if int64(len(data)) > maxBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Uploaded file exceeds maximum allowed size")
		return "", nil, false
	}
	return fileHeader.Filename, data, true
}

func (h *Handler) UploadEventCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	_, data, ok := readMultipartFile(c, storage.MaxClubCoverSizeBytes)
	if !ok {
		return
	}
	res, err := h.svc.UploadEventCover(c.Request.Context(), actor, c.Param("event_id"), data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteEventCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteEventCover(c.Request.Context(), actor, c.Param("event_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CreateModality(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateClubModalityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateModality(c.Request.Context(), actor, c.Param("event_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateModality(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateClubModalityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateModality(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReorderModalities(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderClubModalitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderModalities(c.Request.Context(), actor, c.Param("event_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteModality(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteModality(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id")); err != nil {
		if errors.Is(err, ErrEventRequiresModality) {
			response.Error(c, http.StatusConflict, "EVENT_REQUIRES_MODALITY", "Cannot delete the last modality of an open event")
			return
		}
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UploadModalityGPX(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	filename, data, ok := readMultipartFile(c, storage.MaxClubGpxSizeBytes)
	if !ok {
		return
	}
	res, err := h.svc.UploadModalityGPX(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id"), filename, data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteModalityGPX(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteModalityGPX(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetModalityGPXTrack(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.GetModalityGPXTrack(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DownloadModalityGPX(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	filename, data, err := h.svc.DownloadModalityGPX(c.Request.Context(), actor, c.Param("event_id"), c.Param("modality_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/gpx+xml", data)
}

func (h *Handler) ListRegistrations(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.ListRegistrations(c.Request.Context(), actor, c.Param("event_id"), strings.TrimSpace(c.Query("modality_id")))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) RegisterCurrentUser(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req RegisterClubEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.RegisterCurrentUser(c.Request.Context(), actor, c.Param("event_id"), req.ModalityID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateCurrentUserRegistration(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req RegisterClubEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateCurrentUserRegistration(c.Request.Context(), actor, c.Param("event_id"), req.ModalityID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CancelCurrentUserRegistration(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.CancelCurrentUserRegistration(c.Request.Context(), actor, c.Param("event_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CoachUpdateRegistration(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateClubRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CoachUpdateRegistration(c.Request.Context(), actor, c.Param("event_id"), c.Param("registration_id"), req.ModalityID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CoachRemoveRegistration(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.CoachRemoveRegistration(c.Request.Context(), actor, c.Param("event_id"), c.Param("registration_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
