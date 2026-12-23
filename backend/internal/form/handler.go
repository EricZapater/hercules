package form

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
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

// --- Públic ---

func (h *Handler) GetPublicForm(c *gin.Context) {
	res, err := h.svc.GetPublicForm(c.Request.Context(), c.Param("nom_web"), c.Param("slug"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetPublicFormShareHTML(c *gin.Context) {
	htmlDoc, err := h.svc.GetPublicFormShareHTML(c.Request.Context(), c.Param("nom_web"), c.Param("slug"))
	if err != nil {
		handleError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlDoc))
}

func (h *Handler) SubmitPublicFormResponse(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512<<10)
	var req SubmitPublicFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request payload exceeds maximum allowed size")
			return
		}
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	var optionalActor *authctx.AuthUser
	if u, ok := authctx.UserFromContext(c); ok {
		optionalActor = &u
	}
	res, err := h.svc.SubmitPublicForm(
		c.Request.Context(),
		c.Param("nom_web"),
		c.Param("slug"),
		c.ClientIP(),
		optionalActor,
		req,
	)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

// --- Coach: formularis ---

func (h *Handler) ListAssignableCoaches(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.ListAssignableCoaches(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ListForms(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	f := ListFormsFilter{
		Search:   c.Query("search"),
		Page:     parseIntDefault(c.Query("page"), 1),
		PageSize: parseIntDefault(c.Query("page_size"), 20),
	}
	if raw := strings.TrimSpace(c.Query("actiu")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid actiu filter", map[string]string{"actiu": "Must be true or false"})
			return
		}
		f.Actiu = &b
	}
	res, err := h.svc.ListForms(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateForm(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateForm(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) GetForm(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	res, err := h.svc.GetForm(c.Request.Context(), actor, formID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateForm(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	var req UpdateFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateForm(c.Request.Context(), actor, formID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateFormStatus(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	var req UpdateFormStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateFormStatus(c.Request.Context(), actor, formID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteForm(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	confirm, _ := strconv.ParseBool(c.Query("confirm"))
	if err := h.svc.DeleteForm(c.Request.Context(), actor, formID, confirm); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UploadFormCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, storage.MaxFormCoverSizeBytes+1024*1024)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Cover image exceeds maximum size of 5 MB")
			return
		}
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "File field 'file' is required")
		return
	}
	if fileHeader.Size > storage.MaxFormCoverSizeBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Cover image exceeds maximum size of 5 MB")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Unable to read uploaded file")
		return
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, storage.MaxFormCoverSizeBytes+1))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Unable to read uploaded file")
		return
	}
	res, err := h.svc.UploadFormCover(c.Request.Context(), actor, formID, data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteFormCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	if err := h.svc.DeleteFormCover(c.Request.Context(), actor, formID); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CloneForm(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	res, err := h.svc.CloneForm(c.Request.Context(), actor, formID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

// --- Coach: respostes ---

func (h *Handler) ListResponses(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	f := parseResponseFilter(c)
	res, err := h.svc.ListResponses(c.Request.Context(), actor, formID, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ExportResponsesCSV(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	f := parseResponseFilter(c)
	filename, data, err := h.svc.ExportResponsesCSV(c.Request.Context(), actor, formID, f)
	if err != nil {
		handleError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}

func (h *Handler) GetResponse(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	responseID, ok := parseUUIDParam(c, "response_id")
	if !ok {
		return
	}
	res, err := h.svc.GetResponse(c.Request.Context(), actor, formID, responseID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateResponse(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	responseID, ok := parseUUIDParam(c, "response_id")
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if err := c.ShouldBindJSON(&raw); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}

	var req UpdateFormResponseRequest
	if b, ok := raw["estat"]; ok {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid estat", map[string]string{"estat": "Must be a string"})
			return
		}
		req.Estat = &s
	}
	if b, ok := raw["assigned_coach_id"]; ok {
		req.HasAssigned = true
		if string(b) != "null" {
			var s string
			if err := json.Unmarshal(b, &s); err != nil {
				response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid assigned_coach_id", map[string]string{"assigned_coach_id": "Must be a UUID or null"})
				return
			}
			req.AssignedCoachID = &s
		}
	}
	if b, ok := raw["notes_internes"]; ok {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid notes_internes", map[string]string{"notes_internes": "Must be a string"})
			return
		}
		req.NotesInternes = &s
	}

	res, err := h.svc.UpdateResponse(c.Request.Context(), actor, formID, responseID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateAthleteFromResponse(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	formID, ok := parseUUIDParam(c, "form_id")
	if !ok {
		return
	}
	responseID, ok := parseUUIDParam(c, "response_id")
	if !ok {
		return
	}
	var req CreateAthleteFromResponseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateAthleteFromResponse(c.Request.Context(), actor, formID, responseID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

// --- Helpers ---

func requireActor(c *gin.Context) (authctx.AuthUser, bool) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return authctx.AuthUser{}, false
	}
	return actor, true
}

func parseUUIDParam(c *gin.Context, name string) (string, bool) {
	raw := c.Param(name)
	if _, err := uuid.Parse(raw); err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
		return "", false
	}
	return raw, true
}

func parseResponseFilter(c *gin.Context) ListResponsesFilter {
	f := ListResponsesFilter{
		Search:   c.Query("search"),
		Page:     parseIntDefault(c.Query("page"), 1),
		PageSize: parseIntDefault(c.Query("page_size"), 20),
	}
	if estat := strings.TrimSpace(c.Query("estat")); estat != "" {
		f.Estat = &estat
	}
	if coach := strings.TrimSpace(c.Query("assigned_coach_id")); coach != "" {
		f.AssignedCoachID = &coach
	}
	return f
}

func parseIntDefault(raw string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return def
	}
	return n
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, storage.ErrInvalidImageType):
		response.Error(c, http.StatusBadRequest, "INVALID_IMAGE_TYPE", "Only JPEG, PNG, and WEBP images are allowed")
	case errors.Is(err, storage.ErrFileTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Cover image exceeds maximum size of 5 MB")
	case errors.Is(err, storage.ErrStorageLimitExceeded):
		response.Error(c, http.StatusConflict, "STORAGE_LIMIT_REACHED", "Storage limit reached for this club")
	case errors.Is(err, athlete.ErrAthleteLimitReached):
		response.Error(c, http.StatusConflict, "ATHLETE_LIMIT_REACHED", "Maximum number of active athletes reached for this club")
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrSlugTaken):
		response.Error(c, http.StatusConflict, "FORM_SLUG_TAKEN", "A form with this slug already exists in this club")
	case errors.Is(err, ErrFormHasResponses):
		response.Error(c, http.StatusConflict, "FORM_HAS_RESPONSES", "This form already has responses and its structure cannot be modified or deleted")
	case errors.Is(err, ErrAlreadySubmitted):
		response.Error(c, http.StatusConflict, "FORM_ALREADY_SUBMITTED", "A response with this email has already been submitted for this form")
	case errors.Is(err, ErrResponseAlreadyLinked):
		response.Error(c, http.StatusConflict, "RESPONSE_ALREADY_LINKED", "This response is already linked to an athlete")
	case errors.Is(err, ErrEmailTaken):
		response.Error(c, http.StatusConflict, "EMAIL_TAKEN", "This email address is already registered")
	case errors.Is(err, ErrRateLimitExceeded):
		response.Error(c, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many submissions from this IP address; please try again later")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}
