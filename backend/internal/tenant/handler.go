package tenant

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
	"hercules/backend/internal/shared/storage"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetPublicBranding(c *gin.Context) {
	branding, err := h.service.GetPublicBranding(c.Request.Context(), c.Param("nom_web"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, branding)
}

func (h *Handler) ListPlatformTenants(c *gin.Context) {
	f, err := parseListFilter(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.service.ListTenants(c.Request.Context(), f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetPlatformTenant(c *gin.Context) {
	res, err := h.service.GetTenant(c.Request.Context(), c.Param("tenant_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreatePlatformTenant(c *gin.Context) {
	var req CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.CreateTenant(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdatePlatformTenantBasic(c *gin.Context) {
	var req UpdateTenantBasicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateTenantBasic(c.Request.Context(), c.Param("tenant_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdatePlatformTenantStatus(c *gin.Context) {
	var req UpdateTenantStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateTenantStatus(c.Request.Context(), c.Param("tenant_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetMyBranding(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	res, err := h.service.GetMyBranding(c.Request.Context(), *user.TenantID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateMyBranding(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	var req UpdateTenantBrandingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateMyBranding(c.Request.Context(), *user.TenantID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UploadMyLogo(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, storage.MaxLogoSizeBytes+1024*64)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		if err.Error() == "http: request body too large" {
			response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "File exceeds maximum size of 2 MB")
			return
		}
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Logo file is required")
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Unable to read uploaded file")
		return
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, storage.MaxLogoSizeBytes+1))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Unable to read uploaded file")
		return
	}

	res, err := h.service.UploadMyLogo(c.Request.Context(), *user.TenantID, data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ListCoaches(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	f, err := parseListFilter(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	res, err := h.service.ListCoaches(c.Request.Context(), *user.TenantID, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateCoach(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	var req CreateCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.CreateCoach(c.Request.Context(), *user.TenantID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateCoach(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	var req UpdateCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateCoach(c.Request.Context(), *user.TenantID, c.Param("coach_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateCoachStatus(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok || user.TenantID == nil {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Tenant membership required")
		return
	}
	var req UpdateCoachStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateCoachStatus(c.Request.Context(), *user.TenantID, c.Param("coach_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func parseListFilter(c *gin.Context) (ListFilter, error) {
	f := ListFilter{
		Search:   c.Query("search"),
		Page:     1,
		PageSize: 10,
	}
	if raw := c.Query("actiu"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return ListFilter{}, errors.New("invalid actiu query parameter")
		}
		f.Actiu = &b
	}
	if raw := c.Query("page"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 {
			return ListFilter{}, errors.New("invalid page query parameter")
		}
		f.Page = p
	}
	if raw := c.Query("page_size"); raw != "" {
		ps, err := strconv.Atoi(raw)
		if err != nil || (ps != 10 && ps != 20 && ps != 50) {
			return ListFilter{}, errors.New("page_size must be 10, 20, or 50")
		}
		f.PageSize = ps
	}
	return f, nil
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, storage.ErrInvalidImageType):
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, storage.ErrFileTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", err.Error())
	case errors.Is(err, storage.ErrStorageLimitExceeded):
		response.Error(c, http.StatusConflict, "STORAGE_LIMIT_REACHED", "Storage limit reached for this club")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrNomWebTaken):
		response.Error(c, http.StatusConflict, "NOM_WEB_TAKEN", "This web name is already in use")
	case errors.Is(err, ErrEmailTaken):
		response.Error(c, http.StatusConflict, "EMAIL_TAKEN", "This email address is already in use")
	case errors.Is(err, ErrLastTenantAdmin):
		response.Error(c, http.StatusConflict, "LAST_TENANT_ADMIN", "Cannot deactivate or demote the last active club administrator")
	case errors.Is(err, ErrCoachLimitReached):
		response.Error(c, http.StatusConflict, "COACH_LIMIT_REACHED", "Maximum number of active coaches reached for this club")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}
