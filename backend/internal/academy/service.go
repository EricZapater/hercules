package academy

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/storage"
	"hercules/backend/internal/tenant"
)

// TenantLookup accedeix a entrenadors actius via tenant.Service (mai tenant.Repository).
type TenantLookup interface {
	ListActiveCoaches(ctx context.Context, tenantID string) ([]tenant.Coach, error)
}

// AthleteLookup accedeix a dades d'atleta via athlete.Service (mai athlete.Repository).
type AthleteLookup interface {
	GetRefByUserID(ctx context.Context, tenantID, userID string) (athlete.Ref, error)
	ListActiveRefs(ctx context.Context, tenantID string, coachID *string) ([]athlete.Ref, error)
}

// MediaStorage encapsula la pujada/verificació/esborrat de fitxers a R2 o local en dev.
type MediaStorage interface {
	UploadAcademyCover(ctx context.Context, tenantID string, data []byte) (storage.UploadResult, error)
	UploadAcademyImage(ctx context.Context, tenantID string, data []byte) (storage.UploadResult, error)
	UploadAcademyDocument(ctx context.Context, tenantID, filename string, data []byte) (storage.UploadResult, string, error)
	PresignAcademyVideoUpload(ctx context.Context, tenantID, lessonID, uploadToken, mimeType string, sizeBytes int64) (storage.VideoPresignResult, error)
	SaveLocalVideoStream(ctx context.Context, key string, r io.Reader, maxBytes int64) (int64, error)
	VerifyUploadedObject(ctx context.Context, key string) (string, int64, error)
	DeleteObject(ctx context.Context, key string) error
}

type Service struct {
	repo     Repository
	tenants  TenantLookup
	athletes AthleteLookup
	storage  MediaStorage
	now      func() time.Time
}

func NewService(repo Repository, tenants TenantLookup, athletes AthleteLookup, media MediaStorage) *Service {
	return &Service{
		repo:     repo,
		tenants:  tenants,
		athletes: athletes,
		storage:  media,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func tenantOf(actor authctx.AuthUser) (string, error) {
	if actor.TenantID == nil || *actor.TenantID == "" {
		return "", ErrForbidden
	}
	return *actor.TenantID, nil
}

func requireCoach(actor authctx.AuthUser) (string, error) {
	if actor.Role != authctx.RoleCoach {
		return "", ErrForbidden
	}
	return tenantOf(actor)
}

func requireTenantAdmin(actor authctx.AuthUser) (string, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return "", err
	}
	if !actor.IsTenantAdmin {
		return "", ErrForbidden
	}
	return t, nil
}

func requireAthlete(actor authctx.AuthUser) (string, error) {
	if actor.Role != authctx.RoleAthlete {
		return "", ErrForbidden
	}
	return tenantOf(actor)
}

func requireTenantUser(actor authctx.AuthUser) (string, error) {
	if actor.Role != authctx.RoleCoach && actor.Role != authctx.RoleAthlete {
		return "", ErrForbidden
	}
	return tenantOf(actor)
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	switch pageSize {
	case 10, 20, 50:
	default:
		pageSize = 20
	}
	return page, pageSize
}

func validateUUIDList(field, rawMsg string, ids []string) error {
	if len(ids) == 0 {
		return validationErr(rawMsg, map[string]string{field: "Must contain at least one ID"})
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if _, err := uuid.Parse(id); err != nil {
			return validationErr("Invalid UUID in list", map[string]string{field: "Contains invalid UUID"})
		}
		if seen[id] {
			return validationErr("Duplicate ID in reorder list", map[string]string{field: "Contains duplicate IDs"})
		}
		seen[id] = true
	}
	return nil
}

func (s *Service) deleteObjectBestEffort(ctx context.Context, key string) {
	if s.storage != nil && strings.TrimSpace(key) != "" {
		_ = s.storage.DeleteObject(ctx, key)
	}
}

func (s *Service) activeScopeForCoach(ctx context.Context, actor authctx.AuthUser, tenantID string, filterCoachID *string) (scope string, refs []athlete.Ref, athleteIDs []string, err error) {
	var coachFilter *string
	if actor.IsTenantAdmin {
		scope = ScopeAllTenant
		coachFilter = filterCoachID
	} else {
		scope = ScopeAssignedOnly
		if filterCoachID != nil && *filterCoachID != "" && *filterCoachID != actor.ID {
			return "", nil, nil, ErrForbidden
		}
		id := actor.ID
		coachFilter = &id
	}
	refs, err = s.athletes.ListActiveRefs(ctx, tenantID, coachFilter)
	if err != nil {
		return "", nil, nil, err
	}
	athleteIDs = make([]string, 0, len(refs))
	for _, r := range refs {
		athleteIDs = append(athleteIDs, r.ID)
	}
	return scope, refs, athleteIDs, nil
}

// ---------- Categories ----------

func (s *Service) ListCategories(ctx context.Context, actor authctx.AuthUser) (AcademyCategoryListResponse, error) {
	tenantID, err := requireTenantUser(actor)
	if err != nil {
		return AcademyCategoryListResponse{}, err
	}
	onlyPublished := actor.Role == authctx.RoleAthlete
	items, err := s.repo.ListCategories(ctx, tenantID, onlyPublished)
	if err != nil {
		return AcademyCategoryListResponse{}, err
	}
	return AcademyCategoryListResponse{Items: items}, nil
}

func (s *Service) CreateCategory(ctx context.Context, actor authctx.AuthUser, req CreateAcademyCategoryRequest) (AcademyCategory, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return AcademyCategory{}, err
	}
	nom := strings.TrimSpace(req.Nom)
	if len([]rune(nom)) < 2 || len([]rune(nom)) > 100 {
		return AcademyCategory{}, validationErr("Invalid category name", map[string]string{"nom": "Must be between 2 and 100 characters"})
	}
	if req.Ordre != nil && *req.Ordre < 0 {
		return AcademyCategory{}, validationErr("Invalid order", map[string]string{"ordre": "Must be >= 0"})
	}
	return s.repo.CreateCategory(ctx, tenantID, nom, req.Ordre)
}

func (s *Service) UpdateCategory(ctx context.Context, actor authctx.AuthUser, categoryID string, req UpdateAcademyCategoryRequest) (AcademyCategory, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return AcademyCategory{}, err
	}
	if _, err := uuid.Parse(categoryID); err != nil {
		return AcademyCategory{}, ErrNotFound
	}
	nom := strings.TrimSpace(req.Nom)
	if len([]rune(nom)) < 2 || len([]rune(nom)) > 100 {
		return AcademyCategory{}, validationErr("Invalid category name", map[string]string{"nom": "Must be between 2 and 100 characters"})
	}
	if req.Ordre != nil && *req.Ordre < 0 {
		return AcademyCategory{}, validationErr("Invalid order", map[string]string{"ordre": "Must be >= 0"})
	}
	return s.repo.UpdateCategory(ctx, tenantID, categoryID, nom, req.Ordre)
}

func (s *Service) ReorderCategories(ctx context.Context, actor authctx.AuthUser, req ReorderCategoriesRequest) (AcademyCategoryListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return AcademyCategoryListResponse{}, err
	}
	if err := validateUUIDList("category_ids", "Invalid category order list", req.CategoryIDs); err != nil {
		return AcademyCategoryListResponse{}, err
	}
	if err := s.repo.ReorderCategories(ctx, tenantID, req.CategoryIDs); err != nil {
		return AcademyCategoryListResponse{}, err
	}
	items, err := s.repo.ListCategories(ctx, tenantID, false)
	if err != nil {
		return AcademyCategoryListResponse{}, err
	}
	return AcademyCategoryListResponse{Items: items}, nil
}

func (s *Service) DeleteCategory(ctx context.Context, actor authctx.AuthUser, categoryID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(categoryID); err != nil {
		return ErrNotFound
	}
	return s.repo.DeleteCategory(ctx, tenantID, categoryID)
}

// ---------- Coaches & Tags ----------

func (s *Service) ListFilterCoaches(ctx context.Context, actor authctx.AuthUser) (AcademyCoachListResponse, error) {
	tenantID, err := requireTenantAdmin(actor)
	if err != nil {
		return AcademyCoachListResponse{}, err
	}
	coaches, err := s.tenants.ListActiveCoaches(ctx, tenantID)
	if err != nil {
		return AcademyCoachListResponse{}, err
	}
	items := make([]AcademyCoachItem, 0, len(coaches))
	for _, c := range coaches {
		items = append(items, AcademyCoachItem{ID: c.ID, Nom: c.Nom, Cognoms: c.Cognoms, Email: c.Email})
	}
	return AcademyCoachListResponse{Items: items}, nil
}

func (s *Service) ListTags(ctx context.Context, actor authctx.AuthUser) (AcademyTagListResponse, error) {
	tenantID, err := requireTenantUser(actor)
	if err != nil {
		return AcademyTagListResponse{}, err
	}
	items, err := s.repo.ListTags(ctx, tenantID, actor.Role == authctx.RoleAthlete)
	if err != nil {
		return AcademyTagListResponse{}, err
	}
	return AcademyTagListResponse{Items: items}, nil
}

// ---------- Lessons (Coach) ----------

func validateChecklistInputs(items []ChecklistItemInput) ([]ChecklistItemInput, error) {
	if len(items) > 100 {
		return nil, validationErr("Too many checklist items", map[string]string{"checklist_items": "Maximum 100 items allowed"})
	}
	out := make([]ChecklistItemInput, 0, len(items))
	for _, it := range items {
		txt := strings.TrimSpace(it.Text)
		if txt == "" || len([]rune(txt)) > 300 {
			return nil, validationErr("Invalid checklist item", map[string]string{"checklist_items": "Each item text must be between 1 and 300 characters"})
		}
		var idCopy *string
		if it.ID != nil && strings.TrimSpace(*it.ID) != "" {
			if _, err := uuid.Parse(strings.TrimSpace(*it.ID)); err != nil {
				return nil, validationErr("Invalid checklist item ID", map[string]string{"checklist_items": "Invalid UUID"})
			}
			v := strings.TrimSpace(*it.ID)
			idCopy = &v
		}
		out = append(out, ChecklistItemInput{ID: idCopy, Text: txt})
	}
	return out, nil
}

func toManageSummary(rec LessonRecord, progress LessonProgressCounters) ManageLessonSummary {
	return ManageLessonSummary{
		ID:             rec.ID,
		Titol:          rec.Titol,
		CategoriaID:    rec.CategoriaID,
		CategoriaNom:   rec.CategoriaNom,
		PortadaURL:     rec.PortadaURL,
		Tags:           rec.Tags,
		Ordre:          rec.Ordre,
		Publicada:      rec.Publicada,
		VideosCount:    rec.VideosCount,
		ImagesCount:    rec.ImagesCount,
		DocumentsCount: rec.DocumentsCount,
		ChecklistCount: rec.ChecklistCount,
		Progress:       progress,
		CreatedAt:      rec.CreatedAt,
		UpdatedAt:      rec.UpdatedAt,
	}
}

func (s *Service) buildManageDetail(ctx context.Context, actor authctx.AuthUser, tenantID string, rec LessonRecord) (ManageLessonDetail, error) {
	videos, err := s.repo.ListVideos(ctx, tenantID, rec.ID)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	images, err := s.repo.ListImages(ctx, tenantID, rec.ID)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	docs, err := s.repo.ListDocuments(ctx, tenantID, rec.ID)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	checklist, err := s.repo.ListChecklistItems(ctx, tenantID, rec.ID)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	_, _, athleteIDs, err := s.activeScopeForCoach(ctx, actor, tenantID, nil)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	countersMap, err := s.repo.GetProgressCountersByLessons(ctx, tenantID, []string{rec.ID}, athleteIDs)
	if err != nil {
		return ManageLessonDetail{}, err
	}

	vOut := make([]LessonVideo, 0, len(videos))
	for _, v := range videos {
		vOut = append(vOut, v.LessonVideo)
	}
	iOut := make([]LessonImage, 0, len(images))
	for _, i := range images {
		iOut = append(iOut, i.LessonImage)
	}
	dOut := make([]LessonDocument, 0, len(docs))
	for _, d := range docs {
		dOut = append(dOut, d.LessonDocument)
	}

	return ManageLessonDetail{
		ID:             rec.ID,
		Titol:          rec.Titol,
		Descripcio:     rec.Descripcio,
		CategoriaID:    rec.CategoriaID,
		CategoriaNom:   rec.CategoriaNom,
		PortadaURL:     rec.PortadaURL,
		Tags:           rec.Tags,
		Ordre:          rec.Ordre,
		Publicada:      rec.Publicada,
		Videos:         vOut,
		Images:         iOut,
		Documents:      dOut,
		ChecklistItems: checklist,
		Progress:       countersMap[rec.ID],
		CreatedAt:      rec.CreatedAt,
		UpdatedAt:      rec.UpdatedAt,
	}, nil
}

func (s *Service) ListManageLessons(ctx context.Context, actor authctx.AuthUser, f ListLessonsFilter) (ManageLessonListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ManageLessonListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	if f.Sort != "updated_at" {
		f.Sort = "ordre"
	}
	if f.CategoriaID != nil && *f.CategoriaID != "" {
		if _, err := uuid.Parse(*f.CategoriaID); err != nil {
			return ManageLessonListResponse{}, validationErr("Invalid categoria_id", map[string]string{"categoria_id": "Must be a valid UUID"})
		}
	}

	scope, _, athleteIDs, err := s.activeScopeForCoach(ctx, actor, tenantID, nil)
	if err != nil {
		return ManageLessonListResponse{}, err
	}

	recs, total, err := s.repo.ListLessons(ctx, tenantID, f)
	if err != nil {
		return ManageLessonListResponse{}, err
	}
	lessonIDs := make([]string, 0, len(recs))
	for _, rec := range recs {
		lessonIDs = append(lessonIDs, rec.ID)
	}
	countersMap, err := s.repo.GetProgressCountersByLessons(ctx, tenantID, lessonIDs, athleteIDs)
	if err != nil {
		return ManageLessonListResponse{}, err
	}

	items := make([]ManageLessonSummary, 0, len(recs))
	for _, rec := range recs {
		items = append(items, toManageSummary(rec, countersMap[rec.ID]))
	}
	return ManageLessonListResponse{
		Scope:    scope,
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Service) GetManageLesson(ctx context.Context, actor authctx.AuthUser, lessonID string) (ManageLessonDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ManageLessonDetail{}, ErrNotFound
	}
	rec, err := s.repo.GetLessonByID(ctx, tenantID, lessonID)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	return s.buildManageDetail(ctx, actor, tenantID, rec)
}

func (s *Service) CreateLesson(ctx context.Context, actor authctx.AuthUser, req CreateLessonRequest) (ManageLessonDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	req.Titol = strings.TrimSpace(req.Titol)
	if len([]rune(req.Titol)) < 2 || len([]rune(req.Titol)) > 200 {
		return ManageLessonDetail{}, validationErr("Invalid lesson title", map[string]string{"titol": "Must be between 2 and 200 characters"})
	}
	if len([]rune(req.Descripcio)) > 100000 {
		return ManageLessonDetail{}, validationErr("Description too long", map[string]string{"descripcio": "Maximum 100000 characters"})
	}
	if strings.TrimSpace(req.CategoriaID) == "" {
		return ManageLessonDetail{}, validationErr("Category is required", map[string]string{"categoria_id": "Category is required"})
	}
	if _, err := uuid.Parse(req.CategoriaID); err != nil {
		return ManageLessonDetail{}, validationErr("Invalid categoria_id", map[string]string{"categoria_id": "Must be a valid UUID"})
	}
	if req.Ordre != nil && *req.Ordre < 0 {
		return ManageLessonDetail{}, validationErr("Invalid order", map[string]string{"ordre": "Must be >= 0"})
	}
	if _, err := s.repo.GetCategoryByID(ctx, tenantID, req.CategoriaID); err != nil {
		return ManageLessonDetail{}, err
	}
	tags, err := NormalizeTags(req.Tags)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	checklist, err := validateChecklistInputs(req.ChecklistItems)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	req.ChecklistItems = checklist

	rec, err := s.repo.CreateLesson(ctx, tenantID, req, tags)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	return s.buildManageDetail(ctx, actor, tenantID, rec)
}

func (s *Service) UpdateLesson(ctx context.Context, actor authctx.AuthUser, lessonID string, req UpdateLessonRequest) (ManageLessonDetail, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ManageLessonDetail{}, ErrNotFound
	}
	req.Titol = strings.TrimSpace(req.Titol)
	if len([]rune(req.Titol)) < 2 || len([]rune(req.Titol)) > 200 {
		return ManageLessonDetail{}, validationErr("Invalid lesson title", map[string]string{"titol": "Must be between 2 and 200 characters"})
	}
	if len([]rune(req.Descripcio)) > 100000 {
		return ManageLessonDetail{}, validationErr("Description too long", map[string]string{"descripcio": "Maximum 100000 characters"})
	}
	if strings.TrimSpace(req.CategoriaID) == "" {
		return ManageLessonDetail{}, validationErr("Category is required", map[string]string{"categoria_id": "Category is required"})
	}
	if _, err := uuid.Parse(req.CategoriaID); err != nil {
		return ManageLessonDetail{}, validationErr("Invalid categoria_id", map[string]string{"categoria_id": "Must be a valid UUID"})
	}
	if req.Ordre != nil && *req.Ordre < 0 {
		return ManageLessonDetail{}, validationErr("Invalid order", map[string]string{"ordre": "Must be >= 0"})
	}
	if _, err := s.repo.GetCategoryByID(ctx, tenantID, req.CategoriaID); err != nil {
		return ManageLessonDetail{}, err
	}
	tags, err := NormalizeTags(req.Tags)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	if req.ChecklistItems != nil {
		cl, err := validateChecklistInputs(*req.ChecklistItems)
		if err != nil {
			return ManageLessonDetail{}, err
		}
		req.ChecklistItems = &cl
	}

	rec, err := s.repo.UpdateLesson(ctx, tenantID, lessonID, req, tags)
	if err != nil {
		return ManageLessonDetail{}, err
	}
	return s.buildManageDetail(ctx, actor, tenantID, rec)
}

func (s *Service) UpdateLessonPublishStatus(ctx context.Context, actor authctx.AuthUser, lessonID string, publicada bool) (ManageLessonSummary, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ManageLessonSummary{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ManageLessonSummary{}, ErrNotFound
	}
	rec, err := s.repo.UpdateLessonPublish(ctx, tenantID, lessonID, publicada)
	if err != nil {
		return ManageLessonSummary{}, err
	}
	_, _, athleteIDs, err := s.activeScopeForCoach(ctx, actor, tenantID, nil)
	if err != nil {
		return ManageLessonSummary{}, err
	}
	counters, err := s.repo.GetProgressCountersByLessons(ctx, tenantID, []string{rec.ID}, athleteIDs)
	if err != nil {
		return ManageLessonSummary{}, err
	}
	return toManageSummary(rec, counters[rec.ID]), nil
}

func (s *Service) ReorderLessons(ctx context.Context, actor authctx.AuthUser, req ReorderLessonsRequest) (ReorderUpdatedResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return ReorderUpdatedResponse{}, err
	}
	if err := validateUUIDList("lesson_ids", "Invalid lesson order list", req.LessonIDs); err != nil {
		return ReorderUpdatedResponse{}, err
	}
	n, err := s.repo.ReorderLessons(ctx, tenantID, req.LessonIDs)
	if err != nil {
		return ReorderUpdatedResponse{}, err
	}
	return ReorderUpdatedResponse{Updated: n}, nil
}

func (s *Service) DeleteLesson(ctx context.Context, actor authctx.AuthUser, lessonID string, confirm bool) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if !confirm {
		return validationErr("Explicit confirmation required", map[string]string{"confirm": "Must be true"})
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	keys, err := s.repo.DeleteLesson(ctx, tenantID, lessonID)
	if err != nil {
		return err
	}
	for _, k := range keys {
		s.deleteObjectBestEffort(ctx, k)
	}
	return nil
}

// ---------- Media (Coach) ----------

func (s *Service) UploadLessonCover(ctx context.Context, actor authctx.AuthUser, lessonID string, data []byte) (UploadLessonCoverResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return UploadLessonCoverResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return UploadLessonCoverResponse{}, ErrNotFound
	}
	if _, err := s.repo.GetLessonByID(ctx, tenantID, lessonID); err != nil {
		return UploadLessonCoverResponse{}, err
	}
	res, err := s.storage.UploadAcademyCover(ctx, tenantID, data)
	if err != nil {
		return UploadLessonCoverResponse{}, err
	}
	oldKey, err := s.repo.SetLessonCover(ctx, tenantID, lessonID, res.URL, res.Key)
	if err != nil {
		s.deleteObjectBestEffort(ctx, res.Key)
		return UploadLessonCoverResponse{}, err
	}
	if oldKey != nil {
		s.deleteObjectBestEffort(ctx, *oldKey)
	}
	return UploadLessonCoverResponse{PortadaURL: res.URL}, nil
}

func (s *Service) DeleteLessonCover(ctx context.Context, actor authctx.AuthUser, lessonID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	oldKey, err := s.repo.ClearLessonCover(ctx, tenantID, lessonID)
	if err != nil {
		return err
	}
	if oldKey != nil {
		s.deleteObjectBestEffort(ctx, *oldKey)
	}
	return nil
}

func (s *Service) UploadLessonImage(ctx context.Context, actor authctx.AuthUser, lessonID string, data []byte, peu *string) (LessonImage, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonImage{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonImage{}, ErrNotFound
	}
	if _, err := s.repo.GetLessonByID(ctx, tenantID, lessonID); err != nil {
		return LessonImage{}, err
	}
	var cleanPeu *string
	if peu != nil {
		t := strings.TrimSpace(*peu)
		if len([]rune(t)) > 250 {
			return LessonImage{}, validationErr("Caption too long", map[string]string{"peu": "Maximum 250 characters"})
		}
		if t != "" {
			cleanPeu = &t
		}
	}
	res, err := s.storage.UploadAcademyImage(ctx, tenantID, data)
	if err != nil {
		return LessonImage{}, err
	}
	rec, err := s.repo.CreateImage(ctx, tenantID, lessonID, res.URL, res.Key, cleanPeu)
	if err != nil {
		s.deleteObjectBestEffort(ctx, res.Key)
		return LessonImage{}, err
	}
	return rec.LessonImage, nil
}

func (s *Service) UpdateLessonImage(ctx context.Context, actor authctx.AuthUser, lessonID, imageID string, peu *string) (LessonImage, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonImage{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonImage{}, ErrNotFound
	}
	if _, err := uuid.Parse(imageID); err != nil {
		return LessonImage{}, ErrNotFound
	}
	var cleanPeu *string
	if peu != nil {
		t := strings.TrimSpace(*peu)
		if len([]rune(t)) > 250 {
			return LessonImage{}, validationErr("Caption too long", map[string]string{"peu": "Maximum 250 characters"})
		}
		if t != "" {
			cleanPeu = &t
		}
	}
	rec, err := s.repo.UpdateImage(ctx, tenantID, lessonID, imageID, cleanPeu)
	if err != nil {
		return LessonImage{}, err
	}
	return rec.LessonImage, nil
}

func (s *Service) ReorderLessonImages(ctx context.Context, actor authctx.AuthUser, lessonID string, req ReorderLessonImagesRequest) (LessonImageListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonImageListResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonImageListResponse{}, ErrNotFound
	}
	if err := validateUUIDList("image_ids", "Invalid image order list", req.ImageIDs); err != nil {
		return LessonImageListResponse{}, err
	}
	if err := s.repo.ReorderImages(ctx, tenantID, lessonID, req.ImageIDs); err != nil {
		return LessonImageListResponse{}, err
	}
	recs, err := s.repo.ListImages(ctx, tenantID, lessonID)
	if err != nil {
		return LessonImageListResponse{}, err
	}
	items := make([]LessonImage, 0, len(recs))
	for _, r := range recs {
		items = append(items, r.LessonImage)
	}
	return LessonImageListResponse{Items: items}, nil
}

func (s *Service) DeleteLessonImage(ctx context.Context, actor authctx.AuthUser, lessonID, imageID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	if _, err := uuid.Parse(imageID); err != nil {
		return ErrNotFound
	}
	key, err := s.repo.DeleteImage(ctx, tenantID, lessonID, imageID)
	if err != nil {
		return err
	}
	s.deleteObjectBestEffort(ctx, key)
	return nil
}

func (s *Service) UploadLessonDocument(ctx context.Context, actor authctx.AuthUser, lessonID, filename string, data []byte) (LessonDocument, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonDocument{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonDocument{}, ErrNotFound
	}
	if _, err := s.repo.GetLessonByID(ctx, tenantID, lessonID); err != nil {
		return LessonDocument{}, err
	}
	safeName := filepath.Base(strings.TrimSpace(filename))
	if safeName == "" || safeName == "." {
		return LessonDocument{}, validationErr("Invalid document filename", map[string]string{"file": "Filename is required"})
	}
	res, mimeType, err := s.storage.UploadAcademyDocument(ctx, tenantID, safeName, data)
	if err != nil {
		return LessonDocument{}, err
	}
	rec, err := s.repo.CreateDocument(ctx, tenantID, lessonID, safeName, res.URL, res.Key, mimeType, int64(len(data)))
	if err != nil {
		s.deleteObjectBestEffort(ctx, res.Key)
		return LessonDocument{}, err
	}
	return rec.LessonDocument, nil
}

func (s *Service) ReorderLessonDocuments(ctx context.Context, actor authctx.AuthUser, lessonID string, req ReorderLessonDocumentsRequest) (LessonDocumentListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonDocumentListResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonDocumentListResponse{}, ErrNotFound
	}
	if err := validateUUIDList("document_ids", "Invalid document order list", req.DocumentIDs); err != nil {
		return LessonDocumentListResponse{}, err
	}
	if err := s.repo.ReorderDocuments(ctx, tenantID, lessonID, req.DocumentIDs); err != nil {
		return LessonDocumentListResponse{}, err
	}
	recs, err := s.repo.ListDocuments(ctx, tenantID, lessonID)
	if err != nil {
		return LessonDocumentListResponse{}, err
	}
	items := make([]LessonDocument, 0, len(recs))
	for _, r := range recs {
		items = append(items, r.LessonDocument)
	}
	return LessonDocumentListResponse{Items: items}, nil
}

func (s *Service) DeleteLessonDocument(ctx context.Context, actor authctx.AuthUser, lessonID, documentID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	if _, err := uuid.Parse(documentID); err != nil {
		return ErrNotFound
	}
	key, err := s.repo.DeleteDocument(ctx, tenantID, lessonID, documentID)
	if err != nil {
		return err
	}
	s.deleteObjectBestEffort(ctx, key)
	return nil
}

func (s *Service) AddExternalLessonVideo(ctx context.Context, actor authctx.AuthUser, lessonID string, req AddExternalVideoRequest) (LessonVideo, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonVideo{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonVideo{}, ErrNotFound
	}
	titol := strings.TrimSpace(req.Titol)
	if titol == "" || len([]rune(titol)) > 200 {
		return LessonVideo{}, validationErr("Invalid video title", map[string]string{"titol": "Must be between 1 and 200 characters"})
	}
	if _, err := s.repo.GetLessonByID(ctx, tenantID, lessonID); err != nil {
		return LessonVideo{}, err
	}
	source, externalURL, embedURL, err := ParseExternalVideoURL(req.URL)
	if err != nil {
		return LessonVideo{}, err
	}
	rec, err := s.repo.CreateVideo(ctx, tenantID, lessonID, LessonVideoRecord{
		LessonID: lessonID,
		LessonVideo: LessonVideo{
			Titol:       titol,
			Source:      source,
			ExternalURL: &externalURL,
			EmbedURL:    &embedURL,
			PlaybackURL: embedURL,
		},
	})
	if err != nil {
		return LessonVideo{}, err
	}
	return rec.LessonVideo, nil
}

func (s *Service) PresignLessonVideoUpload(ctx context.Context, actor authctx.AuthUser, lessonID string, req PresignLessonVideoRequest) (PresignLessonVideoResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return PresignLessonVideoResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return PresignLessonVideoResponse{}, ErrNotFound
	}
	titol := strings.TrimSpace(req.Titol)
	if titol == "" || len([]rune(titol)) > 200 {
		return PresignLessonVideoResponse{}, validationErr("Invalid video title", map[string]string{"titol": "Must be between 1 and 200 characters"})
	}
	if strings.TrimSpace(req.Filename) == "" {
		return PresignLessonVideoResponse{}, validationErr("Filename is required", map[string]string{"filename": "Required"})
	}
	if _, err := s.repo.GetLessonByID(ctx, tenantID, lessonID); err != nil {
		return PresignLessonVideoResponse{}, err
	}

	tokenID := uuid.NewString()
	presign, err := s.storage.PresignAcademyVideoUpload(ctx, tenantID, lessonID, tokenID, req.MimeType, req.SizeBytes)
	if err != nil {
		return PresignLessonVideoResponse{}, err
	}
	_, err = s.repo.CreateVideoUploadToken(ctx, VideoUploadTokenRecord{
		ID:                tokenID,
		TenantID:          tenantID,
		LessonID:          lessonID,
		Titol:             titol,
		R2Key:             presign.Key,
		MimeType:          strings.TrimSpace(strings.ToLower(req.MimeType)),
		ExpectedSizeBytes: req.SizeBytes,
		Mode:              presign.Mode,
		ExpiresAt:         presign.ExpiresAt,
	})
	if err != nil {
		return PresignLessonVideoResponse{}, err
	}
	return PresignLessonVideoResponse{
		UploadToken: tokenID,
		UploadURL:   presign.UploadURL,
		Method:      presign.Method,
		Headers:     presign.Headers,
		ExpiresAt:   presign.ExpiresAt,
		Key:         presign.Key,
		Mode:        presign.Mode,
	}, nil
}

func (s *Service) UploadLocalLessonVideo(ctx context.Context, actor authctx.AuthUser, lessonID, uploadToken string, body io.Reader) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	if _, err := uuid.Parse(uploadToken); err != nil {
		return ErrNotFound
	}
	tok, err := s.repo.GetVideoUploadToken(ctx, tenantID, lessonID, uploadToken)
	if err != nil {
		return err
	}
	if tok.Mode != "local" || tok.ConsumedAt != nil || s.now().After(tok.ExpiresAt) {
		return ErrUploadTokenInvalid
	}
	_, err = s.storage.SaveLocalVideoStream(ctx, tok.R2Key, body, storage.MaxAcademyVideoSizeBytes)
	return err
}

func (s *Service) ConfirmLessonVideoUpload(ctx context.Context, actor authctx.AuthUser, lessonID string, req ConfirmLessonVideoRequest) (LessonVideo, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonVideo{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonVideo{}, ErrNotFound
	}
	if _, err := uuid.Parse(req.UploadToken); err != nil {
		return LessonVideo{}, ErrNotFound
	}
	tok, err := s.repo.GetVideoUploadToken(ctx, tenantID, lessonID, req.UploadToken)
	if err != nil {
		return LessonVideo{}, err
	}
	if tok.ConsumedAt != nil || s.now().After(tok.ExpiresAt) {
		return LessonVideo{}, ErrUploadTokenInvalid
	}
	playbackURL, sizeBytes, err := s.storage.VerifyUploadedObject(ctx, tok.R2Key)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotFound) {
			return LessonVideo{}, validationErr("Uploaded video file not found", map[string]string{"upload_token": "File has not been uploaded yet"})
		}
		return LessonVideo{}, err
	}
	if sizeBytes > storage.MaxAcademyVideoSizeBytes {
		_ = s.storage.DeleteObject(ctx, tok.R2Key)
		return LessonVideo{}, storage.ErrFileTooLarge
	}
	titol := ""
	if req.Titol != nil {
		t := strings.TrimSpace(*req.Titol)
		if t == "" || len([]rune(t)) > 200 {
			return LessonVideo{}, validationErr("Invalid video title", map[string]string{"titol": "Must be between 1 and 200 characters"})
		}
		titol = t
	}
	rec, err := s.repo.ConsumeVideoUploadTokenAndCreateVideo(ctx, tenantID, lessonID, req.UploadToken, titol, playbackURL, sizeBytes)
	if err != nil {
		return LessonVideo{}, err
	}
	return rec.LessonVideo, nil
}

func (s *Service) UpdateLessonVideo(ctx context.Context, actor authctx.AuthUser, lessonID, videoID string, req UpdateLessonVideoRequest) (LessonVideo, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonVideo{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonVideo{}, ErrNotFound
	}
	if _, err := uuid.Parse(videoID); err != nil {
		return LessonVideo{}, ErrNotFound
	}
	titol := strings.TrimSpace(req.Titol)
	if titol == "" || len([]rune(titol)) > 200 {
		return LessonVideo{}, validationErr("Invalid video title", map[string]string{"titol": "Must be between 1 and 200 characters"})
	}
	cur, err := s.repo.GetVideoByID(ctx, tenantID, lessonID, videoID)
	if err != nil {
		return LessonVideo{}, err
	}
	var extURL, embedURL, playURL *string
	if req.URL != nil && strings.TrimSpace(*req.URL) != "" {
		if cur.Source == VideoSourceR2 {
			return LessonVideo{}, validationErr("Cannot set external URL on uploaded R2 video", map[string]string{"url": "Only allowed for YouTube or Vimeo videos"})
		}
		_, normExt, normEmbed, err := ParseExternalVideoURL(*req.URL)
		if err != nil {
			return LessonVideo{}, err
		}
		extURL = &normExt
		embedURL = &normEmbed
		playURL = &normEmbed
	}
	updated, err := s.repo.UpdateVideo(ctx, tenantID, lessonID, videoID, titol, extURL, embedURL, playURL)
	if err != nil {
		return LessonVideo{}, err
	}
	return updated.LessonVideo, nil
}

func (s *Service) ReorderLessonVideos(ctx context.Context, actor authctx.AuthUser, lessonID string, req ReorderLessonVideosRequest) (LessonVideoListResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonVideoListResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonVideoListResponse{}, ErrNotFound
	}
	if err := validateUUIDList("video_ids", "Invalid video order list", req.VideoIDs); err != nil {
		return LessonVideoListResponse{}, err
	}
	if err := s.repo.ReorderVideos(ctx, tenantID, lessonID, req.VideoIDs); err != nil {
		return LessonVideoListResponse{}, err
	}
	recs, err := s.repo.ListVideos(ctx, tenantID, lessonID)
	if err != nil {
		return LessonVideoListResponse{}, err
	}
	items := make([]LessonVideo, 0, len(recs))
	for _, r := range recs {
		items = append(items, r.LessonVideo)
	}
	return LessonVideoListResponse{Items: items}, nil
}

func (s *Service) DeleteLessonVideo(ctx context.Context, actor authctx.AuthUser, lessonID, videoID string) error {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return ErrNotFound
	}
	if _, err := uuid.Parse(videoID); err != nil {
		return ErrNotFound
	}
	key, err := s.repo.DeleteVideo(ctx, tenantID, lessonID, videoID)
	if err != nil {
		return err
	}
	if key != nil {
		s.deleteObjectBestEffort(ctx, *key)
	}
	return nil
}

// ---------- Coach Progress Report (Q1-A) ----------

func (s *Service) GetLessonProgressSummary(ctx context.Context, actor authctx.AuthUser, lessonID string, f ProgressReportFilter) (LessonProgressReportResponse, error) {
	tenantID, err := requireCoach(actor)
	if err != nil {
		return LessonProgressReportResponse{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return LessonProgressReportResponse{}, ErrNotFound
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	if f.Estat != "" && f.Estat != StatusNoVista && f.Estat != StatusViewed && f.Estat != StatusCompleted {
		return LessonProgressReportResponse{}, validationErr("Invalid estat filter", map[string]string{"estat": "Must be no_vista, vista or completada"})
	}
	if f.CoachID != nil && *f.CoachID != "" {
		if _, err := uuid.Parse(*f.CoachID); err != nil {
			return LessonProgressReportResponse{}, validationErr("Invalid coach_id", map[string]string{"coach_id": "Must be a valid UUID"})
		}
	}

	lesson, err := s.repo.GetLessonByID(ctx, tenantID, lessonID)
	if err != nil {
		return LessonProgressReportResponse{}, err
	}
	scope, refs, athleteIDs, err := s.activeScopeForCoach(ctx, actor, tenantID, f.CoachID)
	if err != nil {
		return LessonProgressReportResponse{}, err
	}
	progressMap, err := s.repo.ListLessonProgressRows(ctx, tenantID, lessonID, athleteIDs)
	if err != nil {
		return LessonProgressReportResponse{}, err
	}

	kpis := LessonProgressCounters{ActiveAthletesCount: len(refs)}
	search := strings.ToLower(strings.TrimSpace(f.Search))
	filtered := make([]LessonProgressReportItem, 0, len(refs))

	for _, ref := range refs {
		pr := progressMap[ref.ID]
		estat := StatusNoVista
		if pr.Completed {
			estat = StatusCompleted
			kpis.ViewedCount++
			kpis.CompletedCount++
		} else if pr.FirstViewedAt != nil {
			estat = StatusViewed
			kpis.ViewedCount++
		} else {
			kpis.PendingCount++
		}

		if f.Estat != "" && estat != f.Estat {
			continue
		}
		if search != "" {
			hay := strings.ToLower(ref.Nom + " " + ref.Cognoms + " " + ref.Email)
			if !strings.Contains(hay, search) {
				continue
			}
		}
		filtered = append(filtered, LessonProgressReportItem{
			AthleteID:               ref.ID,
			Nom:                     ref.Nom,
			Cognoms:                 ref.Cognoms,
			Email:                   ref.Email,
			CoachID:                 ref.CoachID,
			CoachNom:                ref.CoachNom,
			Estat:                   estat,
			FirstViewedAt:           pr.FirstViewedAt,
			LastViewedAt:            pr.LastViewedAt,
			CompletedAt:             pr.CompletedAt,
			ChecklistCompletedCount: pr.ChecklistCompletedCount,
			ChecklistTotalCount:     lesson.ChecklistCount,
		})
	}

	total := len(filtered)
	start := (f.Page - 1) * f.PageSize
	pageItems := []LessonProgressReportItem{}
	if start < total {
		end := start + f.PageSize
		if end > total {
			end = total
		}
		pageItems = filtered[start:end]
	}

	return LessonProgressReportResponse{
		Lesson: LessonProgressReportLesson{
			ID:             lesson.ID,
			Titol:          lesson.Titol,
			CategoriaNom:   lesson.CategoriaNom,
			Publicada:      lesson.Publicada,
			ChecklistTotal: lesson.ChecklistCount,
		},
		Scope:    scope,
		KPIs:     kpis,
		Items:    pageItems,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

// ---------- Athlete Catalog & Progress (Q4-A) ----------

func deriveAthleteStatus(pr AthleteLessonProgressRow) string {
	if pr.Completed {
		return StatusCompleted
	}
	if pr.FirstViewedAt != nil {
		return StatusViewed
	}
	return StatusPending
}

func (s *Service) resolveAthleteRef(ctx context.Context, actor authctx.AuthUser) (string, athlete.Ref, error) {
	tenantID, err := requireAthlete(actor)
	if err != nil {
		return "", athlete.Ref{}, err
	}
	ref, err := s.athletes.GetRefByUserID(ctx, tenantID, actor.ID)
	if err != nil {
		if errors.Is(err, athlete.ErrNotFound) {
			return "", athlete.Ref{}, ErrForbidden
		}
		return "", athlete.Ref{}, err
	}
	return tenantID, ref, nil
}

func (s *Service) ListAthleteCatalog(ctx context.Context, actor authctx.AuthUser, f AthleteCatalogFilter) (AthleteCatalogResponse, error) {
	tenantID, ref, err := s.resolveAthleteRef(ctx, actor)
	if err != nil {
		return AthleteCatalogResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	if f.Estat != "" && f.Estat != StatusPending && f.Estat != StatusViewed && f.Estat != StatusCompleted {
		return AthleteCatalogResponse{}, validationErr("Invalid estat filter", map[string]string{"estat": "Must be pendent, vista or completada"})
	}
	if f.CategoriaID != nil && *f.CategoriaID != "" {
		if _, err := uuid.Parse(*f.CategoriaID); err != nil {
			return AthleteCatalogResponse{}, validationErr("Invalid categoria_id", map[string]string{"categoria_id": "Must be a valid UUID"})
		}
	}

	recs, progressMap, summary, total, err := s.repo.ListAthleteCatalogRecords(ctx, tenantID, ref.ID, f)
	if err != nil {
		return AthleteCatalogResponse{}, err
	}
	items := make([]AthleteCatalogItem, 0, len(recs))
	for _, rec := range recs {
		pr := progressMap[rec.ID]
		items = append(items, AthleteCatalogItem{
			ID:                      rec.ID,
			Titol:                   rec.Titol,
			Excerpt:                 ExtractExcerpt(rec.Descripcio, 160),
			CategoriaID:             rec.CategoriaID,
			CategoriaNom:            rec.CategoriaNom,
			PortadaURL:              rec.PortadaURL,
			Tags:                    rec.Tags,
			VideosCount:             rec.VideosCount,
			DocumentsCount:          rec.DocumentsCount,
			ChecklistTotalCount:     rec.ChecklistCount,
			ChecklistCompletedCount: pr.ChecklistCompletedCount,
			Estat:                   deriveAthleteStatus(pr),
			Ordre:                   rec.Ordre,
		})
	}
	return AthleteCatalogResponse{
		Summary:  summary,
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Service) GetAthleteLessonDetail(ctx context.Context, actor authctx.AuthUser, lessonID string) (AthleteLessonDetail, error) {
	tenantID, ref, err := s.resolveAthleteRef(ctx, actor)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return AthleteLessonDetail{}, ErrNotFound
	}
	rec, err := s.repo.GetLessonByID(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	if !rec.Publicada {
		return AthleteLessonDetail{}, ErrNotFound
	}

	pr, err := s.repo.MarkLessonViewed(ctx, tenantID, lessonID, ref.ID, s.now())
	if err != nil {
		return AthleteLessonDetail{}, err
	}

	videos, err := s.repo.ListVideos(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	images, err := s.repo.ListImages(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	docs, err := s.repo.ListDocuments(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	checklist, err := s.repo.ListChecklistItems(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}
	doneIDs, err := s.repo.ListAthleteChecklistCompletedIDs(ctx, tenantID, lessonID, ref.ID)
	if err != nil {
		return AthleteLessonDetail{}, err
	}

	vOut := make([]LessonVideo, 0, len(videos))
	for _, v := range videos {
		vOut = append(vOut, v.LessonVideo)
	}
	iOut := make([]LessonImage, 0, len(images))
	for _, i := range images {
		iOut = append(iOut, i.LessonImage)
	}
	dOut := make([]LessonDocument, 0, len(docs))
	for _, d := range docs {
		dOut = append(dOut, d.LessonDocument)
	}
	cOut := make([]AthleteChecklistItem, 0, len(checklist))
	completedCount := 0
	for _, ch := range checklist {
		done := doneIDs[ch.ID]
		if done {
			completedCount++
		}
		cOut = append(cOut, AthleteChecklistItem{ID: ch.ID, Text: ch.Text, Ordre: ch.Ordre, Completed: done})
	}

	return AthleteLessonDetail{
		ID:             rec.ID,
		Titol:          rec.Titol,
		Descripcio:     rec.Descripcio,
		CategoriaID:    rec.CategoriaID,
		CategoriaNom:   rec.CategoriaNom,
		PortadaURL:     rec.PortadaURL,
		Tags:           rec.Tags,
		Videos:         vOut,
		Images:         iOut,
		Documents:      dOut,
		ChecklistItems: cOut,
		Progress: AthleteLessonProgressState{
			Estat:                   deriveAthleteStatus(pr),
			FirstViewedAt:           pr.FirstViewedAt,
			LastViewedAt:            pr.LastViewedAt,
			Completed:               pr.Completed,
			CompletedAt:             pr.CompletedAt,
			ChecklistCompletedCount: completedCount,
			ChecklistTotalCount:     len(cOut),
		},
	}, nil
}

func (s *Service) SetAthleteLessonCompletion(ctx context.Context, actor authctx.AuthUser, lessonID string, req SetBooleanStateRequest) (AthleteLessonProgressState, error) {
	tenantID, ref, err := s.resolveAthleteRef(ctx, actor)
	if err != nil {
		return AthleteLessonProgressState{}, err
	}
	if req.Completed == nil {
		return AthleteLessonProgressState{}, validationErr("completed is required", map[string]string{"completed": "Required boolean"})
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return AthleteLessonProgressState{}, ErrNotFound
	}
	rec, err := s.repo.GetLessonByID(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteLessonProgressState{}, err
	}
	if !rec.Publicada {
		return AthleteLessonProgressState{}, ErrNotFound
	}
	pr, err := s.repo.SetLessonCompletion(ctx, tenantID, lessonID, ref.ID, *req.Completed, s.now())
	if err != nil {
		return AthleteLessonProgressState{}, err
	}
	return AthleteLessonProgressState{
		Estat:                   deriveAthleteStatus(pr),
		FirstViewedAt:           pr.FirstViewedAt,
		LastViewedAt:            pr.LastViewedAt,
		Completed:               pr.Completed,
		CompletedAt:             pr.CompletedAt,
		ChecklistCompletedCount: pr.ChecklistCompletedCount,
		ChecklistTotalCount:     rec.ChecklistCount,
	}, nil
}

func (s *Service) SetAthleteChecklistItemState(ctx context.Context, actor authctx.AuthUser, lessonID, itemID string, req SetBooleanStateRequest) (AthleteChecklistToggleResponse, error) {
	tenantID, ref, err := s.resolveAthleteRef(ctx, actor)
	if err != nil {
		return AthleteChecklistToggleResponse{}, err
	}
	if req.Completed == nil {
		return AthleteChecklistToggleResponse{}, validationErr("completed is required", map[string]string{"completed": "Required boolean"})
	}
	if _, err := uuid.Parse(lessonID); err != nil {
		return AthleteChecklistToggleResponse{}, ErrNotFound
	}
	if _, err := uuid.Parse(itemID); err != nil {
		return AthleteChecklistToggleResponse{}, ErrNotFound
	}
	rec, err := s.repo.GetLessonByID(ctx, tenantID, lessonID)
	if err != nil {
		return AthleteChecklistToggleResponse{}, err
	}
	if !rec.Publicada {
		return AthleteChecklistToggleResponse{}, ErrNotFound
	}
	completedCount, totalCount, err := s.repo.SetChecklistItemState(ctx, tenantID, lessonID, itemID, ref.ID, *req.Completed, s.now())
	if err != nil {
		return AthleteChecklistToggleResponse{}, err
	}
	return AthleteChecklistToggleResponse{
		ItemID:                  itemID,
		Completed:               *req.Completed,
		ChecklistCompletedCount: completedCount,
		ChecklistTotalCount:     totalCount,
	}, nil
}
