package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
)

const RefreshCookieName = "hercules_refresh_token"

type Handler struct {
	service      *Service
	secureCookie bool
}

func NewHandler(service *Service, secureCookie bool) *Handler {
	return &Handler{
		service:      service,
		secureCookie: secureCookie,
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, rawRefresh, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	h.setRefreshCookie(c, rawRefresh)
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) Refresh(c *gin.Context) {
	rawRefresh, _ := c.Cookie(RefreshCookieName)
	res, newRefresh, err := h.service.Refresh(c.Request.Context(), rawRefresh)
	if err != nil {
		h.clearRefreshCookie(c)
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired session")
		return
	}
	h.setRefreshCookie(c, newRefresh)
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) Logout(c *gin.Context) {
	rawRefresh, _ := c.Cookie(RefreshCookieName)
	_ = h.service.Logout(c.Request.Context(), rawRefresh)
	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetMe(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	res, err := h.service.GetMe(c.Request.Context(), user.ID)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.UpdateProfile(c.Request.Context(), user.ID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	if err := h.service.ChangePassword(c.Request.Context(), user.ID, req); err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, MessageResponse{Message: "Password updated successfully"})
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	if err := h.service.ForgotPassword(c.Request.Context(), req); err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, MessageResponse{Message: GenericForgotMsg})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req); err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, MessageResponse{Message: "Password reset successfully"})
}

func (h *Handler) AssistedPasswordReset(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req AssistedPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	if err := h.service.AssistedPasswordReset(c.Request.Context(), actor, req.UserID); err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, MessageResponse{Message: "Password reset link sent"})
}

func (h *Handler) RequestEmailChange(c *gin.Context) {
	user, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req RequestEmailChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.RequestEmailChange(c.Request.Context(), user.ID, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusAccepted, res)
}

func (h *Handler) VerifyEmailChange(c *gin.Context) {
	var req VerifyEmailChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.service.VerifyEmailChange(c.Request.Context(), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) setRefreshCookie(c *gin.Context, rawToken string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(RefreshCookieName, rawToken, int(RefreshTokenDuration.Seconds()), "/api/auth", "", h.secureCookie, true)
}

func (h *Handler) clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(RefreshCookieName, "", -1, "/api/auth", "", h.secureCookie, true)
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, ErrInvalidCredentials):
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", InvalidCredentialsError)
	case errors.Is(err, ErrInvalidToken):
		response.Error(c, http.StatusBadRequest, "INVALID_TOKEN", "Token is invalid or expired")
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrEmailTaken):
		response.Error(c, http.StatusConflict, "EMAIL_TAKEN", "This email address is already in use")
	case errors.Is(err, ErrUserInactive):
		response.Error(c, http.StatusConflict, "USER_INACTIVE", "User is inactive")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}
