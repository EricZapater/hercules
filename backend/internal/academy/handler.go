package academy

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

// --- Categories ---

func (h *Handler) ListCategories(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.ListCategories(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateCategory(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateAcademyCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateCategory(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateAcademyCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateCategory(c.Request.Context(), actor, c.Param("category_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReorderCategories(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderCategoriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderCategories(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), actor, c.Param("category_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Coaches & Tags ---

func (h *Handler) ListFilterCoaches(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.ListFilterCoaches(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ListTags(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.ListTags(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Lessons (Coach) ---

func (h *Handler) ListManageLessons(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	f := ListLessonsFilter{
		Search:   c.Query("search"),
		Tag:      c.Query("tag"),
		Sort:     c.DefaultQuery("sort", "ordre"),
		Page:     parseIntDefault(c.Query("page"), 1),
		PageSize: parseIntDefault(c.Query("page_size"), 20),
	}
	if raw := strings.TrimSpace(c.Query("categoria_id")); raw != "" {
		f.CategoriaID = &raw
	}
	if raw := strings.TrimSpace(c.Query("publicada")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid publicada filter", map[string]string{"publicada": "Must be true or false"})
			return
		}
		f.Publicada = &b
	}
	res, err := h.svc.ListManageLessons(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetManageLesson(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.GetManageLesson(c.Request.Context(), actor, c.Param("lesson_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateLesson(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.CreateLesson(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateLesson(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateLesson(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateLessonPublishStatus(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateLessonPublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateLessonPublishStatus(c.Request.Context(), actor, c.Param("lesson_id"), req.Publicada)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReorderLessons(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderLessonsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderLessons(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteLesson(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	confirm := strings.EqualFold(strings.TrimSpace(c.Query("confirm")), "true")
	if err := h.svc.DeleteLesson(c.Request.Context(), actor, c.Param("lesson_id"), confirm); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Media (Coach) ---

func readUploadedFile(c *gin.Context, maxBytes int64) (string, []byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+(1<<20))
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", storage.ErrFileTooLarge.Error())
			return "", nil, false
		}
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", "File is required", map[string]string{"file": "Missing multipart file"})
		return "", nil, false
	}
	if fileHeader.Size > maxBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", storage.ErrFileTooLarge.Error())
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
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", storage.ErrFileTooLarge.Error())
		return "", nil, false
	}
	return fileHeader.Filename, data, true
}

func (h *Handler) UploadLessonCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	_, data, ok := readUploadedFile(c, storage.MaxAcademyImageSizeBytes)
	if !ok {
		return
	}
	res, err := h.svc.UploadLessonCover(c.Request.Context(), actor, c.Param("lesson_id"), data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteLessonCover(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteLessonCover(c.Request.Context(), actor, c.Param("lesson_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UploadLessonImage(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	_, data, ok := readUploadedFile(c, storage.MaxAcademyImageSizeBytes)
	if !ok {
		return
	}
	var peu *string
	if raw, exists := c.GetPostForm("peu"); exists {
		peu = &raw
	}
	res, err := h.svc.UploadLessonImage(c.Request.Context(), actor, c.Param("lesson_id"), data, peu)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateLessonImage(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateLessonImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateLessonImage(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("image_id"), req.Peu)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReorderLessonImages(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderLessonImagesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderLessonImages(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteLessonImage(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteLessonImage(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("image_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UploadLessonDocument(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	filename, data, ok := readUploadedFile(c, storage.MaxAcademyDocumentSizeBytes)
	if !ok {
		return
	}
	res, err := h.svc.UploadLessonDocument(c.Request.Context(), actor, c.Param("lesson_id"), filename, data)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) ReorderLessonDocuments(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderLessonDocumentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderLessonDocuments(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteLessonDocument(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteLessonDocument(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("document_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) AddExternalLessonVideo(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req AddExternalVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.AddExternalLessonVideo(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) PresignLessonVideoUpload(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req PresignLessonVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.PresignLessonVideoUpload(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UploadLocalLessonVideo(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	defer func() { _ = c.Request.Body.Close() }()
	if err := h.svc.UploadLocalLessonVideo(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("upload_token"), c.Request.Body); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ConfirmLessonVideoUpload(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ConfirmLessonVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ConfirmLessonVideoUpload(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateLessonVideo(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateLessonVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.UpdateLessonVideo(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("video_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) ReorderLessonVideos(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req ReorderLessonVideosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.ReorderLessonVideos(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteLessonVideo(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteLessonVideo(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("video_id")); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Coach Progress ---

func (h *Handler) GetLessonProgressSummary(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	f := ProgressReportFilter{
		Search:   c.Query("search"),
		Estat:    strings.TrimSpace(c.Query("estat")),
		Page:     parseIntDefault(c.Query("page"), 1),
		PageSize: parseIntDefault(c.Query("page_size"), 20),
	}
	if raw := strings.TrimSpace(c.Query("coach_id")); raw != "" {
		f.CoachID = &raw
	}
	res, err := h.svc.GetLessonProgressSummary(c.Request.Context(), actor, c.Param("lesson_id"), f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Athlete Catalog & Progress ---

func (h *Handler) ListAthleteCatalog(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	f := AthleteCatalogFilter{
		Search:   c.Query("search"),
		Tag:      c.Query("tag"),
		Estat:    strings.TrimSpace(c.Query("estat")),
		Page:     parseIntDefault(c.Query("page"), 1),
		PageSize: parseIntDefault(c.Query("page_size"), 20),
	}
	if raw := strings.TrimSpace(c.Query("categoria_id")); raw != "" {
		f.CategoriaID = &raw
	}
	res, err := h.svc.ListAthleteCatalog(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetAthleteLessonDetail(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.svc.GetAthleteLessonDetail(c.Request.Context(), actor, c.Param("lesson_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) SetAthleteLessonCompletion(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req SetBooleanStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.SetAthleteLessonCompletion(c.Request.Context(), actor, c.Param("lesson_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) SetAthleteChecklistItemState(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req SetBooleanStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload")
		return
	}
	res, err := h.svc.SetAthleteChecklistItemState(c.Request.Context(), actor, c.Param("lesson_id"), c.Param("item_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Helpers ---

func requireActor(c *gin.Context) (authctx.AuthUser, bool) {
	u, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return authctx.AuthUser{}, false
	}
	return u, true
}

func parseIntDefault(raw string, def int) int {
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func handleError(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		if len(ve.Fields) > 0 {
			response.ErrorWithFields(c, http.StatusBadRequest, ve.Code, ve.Message, ve.Fields)
			return
		}
		response.Error(c, http.StatusBadRequest, ve.Code, ve.Message)
	case errors.Is(err, storage.ErrFileTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", err.Error())
	case errors.Is(err, storage.ErrStorageLimitExceeded):
		response.Error(c, http.StatusConflict, "STORAGE_LIMIT_REACHED", "Storage limit reached for this club")
	case errors.Is(err, storage.ErrInvalidImageType),
		errors.Is(err, storage.ErrInvalidDocumentType),
		errors.Is(err, storage.ErrInvalidVideoType):
		response.Error(c, http.StatusBadRequest, "INVALID_FILE_TYPE", err.Error())
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrCategoryNameTaken):
		response.Error(c, http.StatusConflict, "CATEGORY_NAME_TAKEN", "Category name already exists")
	case errors.Is(err, ErrCategoryHasLessons):
		response.Error(c, http.StatusConflict, "CATEGORY_HAS_LESSONS", "Category has assigned lessons")
	case errors.Is(err, ErrUploadTokenInvalid):
		response.Error(c, http.StatusConflict, "UPLOAD_TOKEN_INVALID", "Upload token invalid or expired")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Unexpected server error")
	}
}
