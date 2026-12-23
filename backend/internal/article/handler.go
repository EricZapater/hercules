package article

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListArticles(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	f := ListFilter{
		Search:   c.Query("search"),
		Page:     1,
		PageSize: 20,
	}
	if cat := c.Query("categoria"); cat != "" {
		f.Categoria = &cat
	}
	if raw := c.Query("actiu"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid actiu filter")
			return
		}
		f.Actiu = &parsed
	}
	if raw := c.Query("page"); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil {
			f.Page = p
		}
	}
	if raw := c.Query("page_size"); raw != "" {
		if ps, err := strconv.Atoi(raw); err == nil {
			f.PageSize = ps
		}
	}

	res, err := h.service.ListArticles(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetArticle(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	res, err := h.service.GetArticle(c.Request.Context(), actor, c.Param("article_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateArticle(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ArticleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.CreateArticle(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateArticle(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ArticleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateArticle(c.Request.Context(), actor, c.Param("article_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateArticleStatus(c *gin.Context) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ArticleStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateArticleStatus(c.Request.Context(), actor, c.Param("article_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Article not found")
	case errors.Is(err, ErrCodeTaken):
		response.Error(c, http.StatusConflict, "ARTICLE_CODE_TAKEN", "An article with this code already exists")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
