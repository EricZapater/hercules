package academy

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/storage"
	"hercules/backend/internal/tenant"
)

type fakeTenantLookup struct {
	coaches map[string][]tenant.Coach
}

func (f *fakeTenantLookup) ListActiveCoaches(_ context.Context, tenantID string) ([]tenant.Coach, error) {
	return f.coaches[tenantID], nil
}

type fakeAthleteLookup struct {
	refs []athlete.Ref
}

func (f *fakeAthleteLookup) GetRefByUserID(_ context.Context, tenantID, userID string) (athlete.Ref, error) {
	for _, r := range f.refs {
		if r.TenantID == tenantID && r.UserID == userID {
			return r, nil
		}
	}
	return athlete.Ref{}, athlete.ErrNotFound
}

func (f *fakeAthleteLookup) ListActiveRefs(_ context.Context, tenantID string, coachID *string) ([]athlete.Ref, error) {
	out := make([]athlete.Ref, 0)
	for _, r := range f.refs {
		if r.TenantID != tenantID || !r.Actiu {
			continue
		}
		if coachID != nil && *coachID != "" && r.CoachID != *coachID {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

type fakeStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
	deleted []string
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{objects: make(map[string][]byte)}
}

func (s *fakeStorage) UploadAcademyCover(_ context.Context, tenantID string, data []byte) (storage.UploadResult, error) {
	mime, ext, err := storage.DetectAndValidateImage(data, storage.MaxAcademyImageSizeBytes)
	if err != nil || mime == "" {
		return storage.UploadResult{}, err
	}
	key := "tenants/" + tenantID + "/academy/covers/" + uuid.NewString() + ext
	s.mu.Lock()
	s.objects[key] = data
	s.mu.Unlock()
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

func (s *fakeStorage) UploadAcademyImage(_ context.Context, tenantID string, data []byte) (storage.UploadResult, error) {
	_, ext, err := storage.DetectAndValidateImage(data, storage.MaxAcademyImageSizeBytes)
	if err != nil {
		return storage.UploadResult{}, err
	}
	key := "tenants/" + tenantID + "/academy/images/" + uuid.NewString() + ext
	s.mu.Lock()
	s.objects[key] = data
	s.mu.Unlock()
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

func (s *fakeStorage) UploadAcademyDocument(_ context.Context, tenantID, filename string, data []byte) (storage.UploadResult, string, error) {
	mime, ext, err := storage.DetectAndValidateDocument(filename, data, storage.MaxAcademyDocumentSizeBytes)
	if err != nil {
		return storage.UploadResult{}, "", err
	}
	key := "tenants/" + tenantID + "/academy/documents/" + uuid.NewString() + ext
	s.mu.Lock()
	s.objects[key] = data
	s.mu.Unlock()
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, mime, nil
}

func (s *fakeStorage) PresignAcademyVideoUpload(_ context.Context, tenantID, lessonID, token, mimeType string, size int64) (storage.VideoPresignResult, error) {
	if mimeType != "video/mp4" && mimeType != "video/webm" && mimeType != "video/quicktime" {
		return storage.VideoPresignResult{}, storage.ErrInvalidVideoType
	}
	if size <= 0 || size > storage.MaxAcademyVideoSizeBytes {
		return storage.VideoPresignResult{}, storage.ErrFileTooLarge
	}
	key := "tenants/" + tenantID + "/academy/videos/" + uuid.NewString() + ".mp4"
	return storage.VideoPresignResult{
		Key:       key,
		UploadURL: "/api/academy/lessons/" + lessonID + "/videos/local-upload/" + token,
		Method:    "PUT",
		Headers:   map[string]string{"Content-Type": mimeType},
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		Mode:      "local",
	}, nil
}

func (s *fakeStorage) SaveLocalVideoStream(_ context.Context, key string, r io.Reader, _ int64) (int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	s.objects[key] = data
	s.mu.Unlock()
	return int64(len(data)), nil
}

func (s *fakeStorage) VerifyUploadedObject(_ context.Context, key string) (string, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return "", 0, storage.ErrObjectNotFound
	}
	return "/api/uploads/" + key, int64(len(data)), nil
}

func (s *fakeStorage) DeleteObject(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	s.deleted = append(s.deleted, key)
	return nil
}

type memRepo struct {
	mu         sync.Mutex
	categories map[string]catRow
	lessons    map[string]LessonRecord
	checklist  map[string][]LessonChecklistItem
	videos     map[string][]LessonVideoRecord
	images     map[string][]LessonImageRecord
	docs       map[string][]LessonDocumentRecord
	tokens     map[string]VideoUploadTokenRecord
	progress   map[string]AthleteLessonProgressRow // lessonID|athleteID
	checkProg  map[string]bool                     // itemID|athleteID
}

type catRow struct {
	AcademyCategory
	tenantID string
}

func newMemRepo() *memRepo {
	return &memRepo{
		categories: make(map[string]catRow),
		lessons:    make(map[string]LessonRecord),
		checklist:  make(map[string][]LessonChecklistItem),
		videos:     make(map[string][]LessonVideoRecord),
		images:     make(map[string][]LessonImageRecord),
		docs:       make(map[string][]LessonDocumentRecord),
		tokens:     make(map[string]VideoUploadTokenRecord),
		progress:   make(map[string]AthleteLessonProgressRow),
		checkProg:  make(map[string]bool),
	}
}

func (r *memRepo) ListCategories(_ context.Context, tenantID string, onlyPublished bool) ([]AcademyCategory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]AcademyCategory, 0)
	for _, c := range r.categories {
		if c.tenantID != tenantID {
			continue
		}
		cnt := 0
		for _, l := range r.lessons {
			if l.TenantID == tenantID && l.CategoriaID == c.ID && (!onlyPublished || l.Publicada) {
				cnt++
			}
		}
		item := c.AcademyCategory
		item.LessonsCount = cnt
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ordre != out[j].Ordre {
			return out[i].Ordre < out[j].Ordre
		}
		return strings.ToLower(out[i].Nom) < strings.ToLower(out[j].Nom)
	})
	return out, nil
}

func (r *memRepo) GetCategoryByID(_ context.Context, tenantID, categoryID string) (AcademyCategory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.categories[categoryID]
	if !ok || c.tenantID != tenantID {
		return AcademyCategory{}, ErrNotFound
	}
	cnt := 0
	for _, l := range r.lessons {
		if l.TenantID == tenantID && l.CategoriaID == c.ID {
			cnt++
		}
	}
	res := c.AcademyCategory
	res.LessonsCount = cnt
	return res, nil
}

func (r *memRepo) CreateCategory(_ context.Context, tenantID, nom string, ordre *int) (AcademyCategory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	norm := strings.ToLower(strings.TrimSpace(nom))
	maxOrd := -1
	for _, c := range r.categories {
		if c.tenantID != tenantID {
			continue
		}
		if strings.ToLower(strings.TrimSpace(c.Nom)) == norm {
			return AcademyCategory{}, ErrCategoryNameTaken
		}
		if c.Ordre > maxOrd {
			maxOrd = c.Ordre
		}
	}
	ord := maxOrd + 1
	if ordre != nil {
		ord = *ordre
	}
	now := time.Now().UTC()
	id := uuid.NewString()
	row := catRow{
		tenantID:        tenantID,
		AcademyCategory: AcademyCategory{ID: id, Nom: nom, Ordre: ord, CreatedAt: now, UpdatedAt: now},
	}
	r.categories[id] = row
	return row.AcademyCategory, nil
}

func (r *memRepo) UpdateCategory(_ context.Context, tenantID, categoryID, nom string, ordre *int) (AcademyCategory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.categories[categoryID]
	if !ok || cur.tenantID != tenantID {
		return AcademyCategory{}, ErrNotFound
	}
	norm := strings.ToLower(strings.TrimSpace(nom))
	for id, c := range r.categories {
		if c.tenantID == tenantID && id != categoryID && strings.ToLower(strings.TrimSpace(c.Nom)) == norm {
			return AcademyCategory{}, ErrCategoryNameTaken
		}
	}
	cur.Nom = nom
	if ordre != nil {
		cur.Ordre = *ordre
	}
	cur.UpdatedAt = time.Now().UTC()
	r.categories[categoryID] = cur
	return cur.AcademyCategory, nil
}

func (r *memRepo) ReorderCategories(_ context.Context, tenantID string, ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, id := range ids {
		c, ok := r.categories[id]
		if !ok || c.tenantID != tenantID {
			return ErrNotFound
		}
		c.Ordre = i
		r.categories[id] = c
	}
	return nil
}

func (r *memRepo) DeleteCategory(_ context.Context, tenantID, categoryID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.categories[categoryID]
	if !ok || c.tenantID != tenantID {
		return ErrNotFound
	}
	for _, l := range r.lessons {
		if l.TenantID == tenantID && l.CategoriaID == categoryID {
			return ErrCategoryHasLessons
		}
	}
	delete(r.categories, categoryID)
	return nil
}

func (r *memRepo) ListTags(_ context.Context, tenantID string, onlyPublished bool) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := make(map[string]bool)
	for _, l := range r.lessons {
		if l.TenantID != tenantID || (onlyPublished && !l.Publicada) {
			continue
		}
		for _, t := range l.Tags {
			seen[t] = true
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out, nil
}

func (r *memRepo) hydrateCounts(l LessonRecord) LessonRecord {
	l.VideosCount = len(r.videos[l.ID])
	l.ImagesCount = len(r.images[l.ID])
	l.DocumentsCount = len(r.docs[l.ID])
	l.ChecklistCount = len(r.checklist[l.ID])
	if c, ok := r.categories[l.CategoriaID]; ok {
		l.CategoriaNom = c.Nom
	}
	return l
}

func (r *memRepo) ListLessons(_ context.Context, tenantID string, f ListLessonsFilter) ([]LessonRecord, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]LessonRecord, 0)
	for _, l := range r.lessons {
		if l.TenantID != tenantID {
			continue
		}
		if f.CategoriaID != nil && l.CategoriaID != *f.CategoriaID {
			continue
		}
		if f.Publicada != nil && l.Publicada != *f.Publicada {
			continue
		}
		if f.Tag != "" {
			found := false
			for _, t := range l.Tags {
				if t == strings.ToLower(f.Tag) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if f.Search != "" {
			q := strings.ToLower(f.Search)
			if !strings.Contains(strings.ToLower(l.Titol+" "+l.Descripcio), q) {
				continue
			}
		}
		out = append(out, r.hydrateCounts(l))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Ordre < out[j].Ordre })
	total := len(out)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []LessonRecord{}, total, nil
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return out[start:end], total, nil
}

func (r *memRepo) GetLessonByID(_ context.Context, tenantID, lessonID string) (LessonRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, ok := r.lessons[lessonID]
	if !ok || l.TenantID != tenantID {
		return LessonRecord{}, ErrNotFound
	}
	return r.hydrateCounts(l), nil
}

func (r *memRepo) CreateLesson(_ context.Context, tenantID string, req CreateLessonRequest, tags []string) (LessonRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cat, ok := r.categories[req.CategoriaID]
	if !ok || cat.tenantID != tenantID {
		return LessonRecord{}, ErrNotFound
	}
	id := uuid.NewString()
	ord := len(r.lessons)
	if req.Ordre != nil {
		ord = *req.Ordre
	}
	pub := false
	if req.Publicada != nil {
		pub = *req.Publicada
	}
	now := time.Now().UTC()
	rec := LessonRecord{
		ID: id, TenantID: tenantID, CategoriaID: req.CategoriaID, CategoriaNom: cat.Nom,
		Titol: req.Titol, Descripcio: req.Descripcio, Tags: tags, Ordre: ord, Publicada: pub,
		CreatedAt: now, UpdatedAt: now,
	}
	r.lessons[id] = rec
	items := make([]LessonChecklistItem, 0, len(req.ChecklistItems))
	for i, ch := range req.ChecklistItems {
		items = append(items, LessonChecklistItem{ID: uuid.NewString(), Text: ch.Text, Ordre: i})
	}
	r.checklist[id] = items
	return r.hydrateCounts(rec), nil
}

func (r *memRepo) UpdateLesson(_ context.Context, tenantID, lessonID string, req UpdateLessonRequest, tags []string) (LessonRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.lessons[lessonID]
	if !ok || rec.TenantID != tenantID {
		return LessonRecord{}, ErrNotFound
	}
	rec.CategoriaID = req.CategoriaID
	rec.Titol = req.Titol
	rec.Descripcio = req.Descripcio
	rec.Tags = tags
	if req.Ordre != nil {
		rec.Ordre = *req.Ordre
	}
	if req.Publicada != nil {
		rec.Publicada = *req.Publicada
	}
	rec.UpdatedAt = time.Now().UTC()
	r.lessons[lessonID] = rec
	if req.ChecklistItems != nil {
		next := make([]LessonChecklistItem, 0, len(*req.ChecklistItems))
		existing := make(map[string]bool)
		for _, it := range r.checklist[lessonID] {
			existing[it.ID] = true
		}
		for i, in := range *req.ChecklistItems {
			id := uuid.NewString()
			if in.ID != nil && existing[*in.ID] {
				id = *in.ID
			}
			next = append(next, LessonChecklistItem{ID: id, Text: in.Text, Ordre: i})
		}
		r.checklist[lessonID] = next
	}
	return r.hydrateCounts(rec), nil
}

func (r *memRepo) UpdateLessonPublish(_ context.Context, tenantID, lessonID string, publicada bool) (LessonRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.lessons[lessonID]
	if !ok || rec.TenantID != tenantID {
		return LessonRecord{}, ErrNotFound
	}
	rec.Publicada = publicada
	rec.UpdatedAt = time.Now().UTC()
	r.lessons[lessonID] = rec
	return r.hydrateCounts(rec), nil
}

func (r *memRepo) ReorderLessons(_ context.Context, tenantID string, lessonIDs []string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, id := range lessonIDs {
		rec, ok := r.lessons[id]
		if !ok || rec.TenantID != tenantID {
			return 0, ErrNotFound
		}
		rec.Ordre = i
		r.lessons[id] = rec
	}
	return len(lessonIDs), nil
}

func (r *memRepo) DeleteLesson(_ context.Context, tenantID, lessonID string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.lessons[lessonID]
	if !ok || rec.TenantID != tenantID {
		return nil, ErrNotFound
	}
	keys := make([]string, 0)
	if rec.PortadaKey != nil {
		keys = append(keys, *rec.PortadaKey)
	}
	for _, img := range r.images[lessonID] {
		keys = append(keys, img.R2Key)
	}
	for _, doc := range r.docs[lessonID] {
		keys = append(keys, doc.R2Key)
	}
	for _, v := range r.videos[lessonID] {
		if v.R2Key != nil {
			keys = append(keys, *v.R2Key)
		}
	}
	delete(r.lessons, lessonID)
	delete(r.images, lessonID)
	delete(r.docs, lessonID)
	delete(r.videos, lessonID)
	delete(r.checklist, lessonID)
	return keys, nil
}

func (r *memRepo) ListChecklistItems(_ context.Context, _, lessonID string) ([]LessonChecklistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]LessonChecklistItem, len(r.checklist[lessonID]))
	copy(out, r.checklist[lessonID])
	return out, nil
}

func (r *memRepo) SetLessonCover(_ context.Context, tenantID, lessonID, url, key string) (*string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.lessons[lessonID]
	if !ok || rec.TenantID != tenantID {
		return nil, ErrNotFound
	}
	old := rec.PortadaKey
	rec.PortadaURL = &url
	rec.PortadaKey = &key
	r.lessons[lessonID] = rec
	return old, nil
}

func (r *memRepo) ClearLessonCover(_ context.Context, tenantID, lessonID string) (*string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.lessons[lessonID]
	if !ok || rec.TenantID != tenantID {
		return nil, ErrNotFound
	}
	old := rec.PortadaKey
	rec.PortadaURL = nil
	rec.PortadaKey = nil
	r.lessons[lessonID] = rec
	return old, nil
}

func (r *memRepo) ListImages(_ context.Context, _, lessonID string) ([]LessonImageRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]LessonImageRecord{}, r.images[lessonID]...), nil
}

func (r *memRepo) CreateImage(_ context.Context, _, lessonID, url, key string, peu *string) (LessonImageRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := LessonImageRecord{LessonID: lessonID, R2Key: key, LessonImage: LessonImage{ID: uuid.NewString(), URL: url, Peu: peu, Ordre: len(r.images[lessonID]), CreatedAt: time.Now().UTC()}}
	r.images[lessonID] = append(r.images[lessonID], rec)
	return rec, nil
}

func (r *memRepo) UpdateImage(_ context.Context, _, lessonID, imageID string, peu *string) (LessonImageRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.images[lessonID] {
		if r.images[lessonID][i].ID == imageID {
			r.images[lessonID][i].Peu = peu
			return r.images[lessonID][i], nil
		}
	}
	return LessonImageRecord{}, ErrNotFound
}

func (r *memRepo) ReorderImages(_ context.Context, _, lessonID string, ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	byID := map[string]LessonImageRecord{}
	for _, it := range r.images[lessonID] {
		byID[it.ID] = it
	}
	next := make([]LessonImageRecord, 0, len(ids))
	for i, id := range ids {
		it, ok := byID[id]
		if !ok {
			return ErrNotFound
		}
		it.Ordre = i
		next = append(next, it)
	}
	r.images[lessonID] = next
	return nil
}

func (r *memRepo) DeleteImage(_ context.Context, _, lessonID, imageID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, it := range r.images[lessonID] {
		if it.ID == imageID {
			r.images[lessonID] = append(r.images[lessonID][:i], r.images[lessonID][i+1:]...)
			return it.R2Key, nil
		}
	}
	return "", ErrNotFound
}

func (r *memRepo) ListDocuments(_ context.Context, _, lessonID string) ([]LessonDocumentRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]LessonDocumentRecord{}, r.docs[lessonID]...), nil
}

func (r *memRepo) CreateDocument(_ context.Context, _, lessonID, nom, url, key, mime string, size int64) (LessonDocumentRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := LessonDocumentRecord{LessonID: lessonID, R2Key: key, LessonDocument: LessonDocument{ID: uuid.NewString(), NomFitxer: nom, URL: url, MimeType: mime, MidaBytes: size, Ordre: len(r.docs[lessonID]), CreatedAt: time.Now().UTC()}}
	r.docs[lessonID] = append(r.docs[lessonID], rec)
	return rec, nil
}

func (r *memRepo) ReorderDocuments(_ context.Context, _, lessonID string, ids []string) error {
	return nil
}

func (r *memRepo) DeleteDocument(_ context.Context, _, lessonID, docID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, it := range r.docs[lessonID] {
		if it.ID == docID {
			r.docs[lessonID] = append(r.docs[lessonID][:i], r.docs[lessonID][i+1:]...)
			return it.R2Key, nil
		}
	}
	return "", ErrNotFound
}

func (r *memRepo) ListVideos(_ context.Context, _, lessonID string) ([]LessonVideoRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]LessonVideoRecord{}, r.videos[lessonID]...), nil
}

func (r *memRepo) GetVideoByID(_ context.Context, tenantID, lessonID, videoID string) (LessonVideoRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if l, ok := r.lessons[lessonID]; !ok || l.TenantID != tenantID {
		return LessonVideoRecord{}, ErrNotFound
	}
	for _, v := range r.videos[lessonID] {
		if v.ID == videoID {
			return v, nil
		}
	}
	return LessonVideoRecord{}, ErrNotFound
}

func (r *memRepo) CreateVideo(_ context.Context, _, lessonID string, v LessonVideoRecord) (LessonVideoRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v.ID = uuid.NewString()
	v.LessonID = lessonID
	v.Ordre = len(r.videos[lessonID])
	v.CreatedAt = time.Now().UTC()
	r.videos[lessonID] = append(r.videos[lessonID], v)
	return v, nil
}

func (r *memRepo) UpdateVideo(_ context.Context, _, lessonID, videoID, titol string, ext, emb, play *string) (LessonVideoRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.videos[lessonID] {
		if r.videos[lessonID][i].ID == videoID {
			r.videos[lessonID][i].Titol = titol
			if ext != nil {
				r.videos[lessonID][i].ExternalURL = ext
				r.videos[lessonID][i].EmbedURL = emb
				r.videos[lessonID][i].PlaybackURL = *play
			}
			return r.videos[lessonID][i], nil
		}
	}
	return LessonVideoRecord{}, ErrNotFound
}

func (r *memRepo) ReorderVideos(_ context.Context, _, lessonID string, ids []string) error {
	return nil
}

func (r *memRepo) DeleteVideo(_ context.Context, _, lessonID, videoID string) (*string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, v := range r.videos[lessonID] {
		if v.ID == videoID {
			r.videos[lessonID] = append(r.videos[lessonID][:i], r.videos[lessonID][i+1:]...)
			return v.R2Key, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memRepo) CreateVideoUploadToken(_ context.Context, rec VideoUploadTokenRecord) (VideoUploadTokenRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec.CreatedAt = time.Now().UTC()
	r.tokens[rec.ID] = rec
	return rec, nil
}

func (r *memRepo) GetVideoUploadToken(_ context.Context, tenantID, lessonID, tokenID string) (VideoUploadTokenRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tok, ok := r.tokens[tokenID]
	if !ok || tok.TenantID != tenantID || tok.LessonID != lessonID {
		return VideoUploadTokenRecord{}, ErrNotFound
	}
	return tok, nil
}

func (r *memRepo) ConsumeVideoUploadTokenAndCreateVideo(_ context.Context, tenantID, lessonID, tokenID, titol, playbackURL string, sizeBytes int64) (LessonVideoRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tok, ok := r.tokens[tokenID]
	if !ok || tok.TenantID != tenantID || tok.LessonID != lessonID {
		return LessonVideoRecord{}, ErrNotFound
	}
	if tok.ConsumedAt != nil || time.Now().UTC().After(tok.ExpiresAt) {
		return LessonVideoRecord{}, ErrUploadTokenInvalid
	}
	now := time.Now().UTC()
	tok.ConsumedAt = &now
	r.tokens[tokenID] = tok
	finalTitle := tok.Titol
	if strings.TrimSpace(titol) != "" {
		finalTitle = strings.TrimSpace(titol)
	}
	v := LessonVideoRecord{
		LessonID: lessonID,
		R2Key:    &tok.R2Key,
		LessonVideo: LessonVideo{
			ID: uuid.NewString(), Titol: finalTitle, Source: VideoSourceR2, PlaybackURL: playbackURL,
			MimeType: &tok.MimeType, MidaBytes: &sizeBytes, Ordre: len(r.videos[lessonID]), CreatedAt: now,
		},
	}
	r.videos[lessonID] = append(r.videos[lessonID], v)
	return v, nil
}

func (r *memRepo) GetProgressCountersByLessons(_ context.Context, _ string, lessonIDs, athleteIDs []string) (map[string]LessonProgressCounters, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]LessonProgressCounters, len(lessonIDs))
	for _, lid := range lessonIDs {
		c := LessonProgressCounters{ActiveAthletesCount: len(athleteIDs)}
		for _, aid := range athleteIDs {
			pr := r.progress[lid+"|"+aid]
			if pr.Completed {
				c.ViewedCount++
				c.CompletedCount++
			} else if pr.FirstViewedAt != nil {
				c.ViewedCount++
			} else {
				c.PendingCount++
			}
		}
		out[lid] = c
	}
	return out, nil
}

func (r *memRepo) ListLessonProgressRows(_ context.Context, _, lessonID string, athleteIDs []string) (map[string]AthleteLessonProgressRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]AthleteLessonProgressRow, len(athleteIDs))
	for _, aid := range athleteIDs {
		pr := r.progress[lessonID+"|"+aid]
		cnt := 0
		for _, ch := range r.checklist[lessonID] {
			if r.checkProg[ch.ID+"|"+aid] {
				cnt++
			}
		}
		pr.ChecklistCompletedCount = cnt
		out[aid] = pr
	}
	return out, nil
}

func (r *memRepo) ListAthleteCatalogRecords(_ context.Context, tenantID, athleteID string, f AthleteCatalogFilter) ([]LessonRecord, map[string]AthleteLessonProgressRow, AthleteCatalogSummary, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var sum AthleteCatalogSummary
	out := make([]LessonRecord, 0)
	pm := make(map[string]AthleteLessonProgressRow)
	for _, l := range r.lessons {
		if l.TenantID != tenantID || !l.Publicada {
			continue
		}
		sum.TotalPublished++
		pr := r.progress[l.ID+"|"+athleteID]
		if pr.Completed {
			sum.ViewedCount++
			sum.CompletedCount++
		} else if pr.FirstViewedAt != nil {
			sum.ViewedCount++
		}
		cnt := 0
		for _, ch := range r.checklist[l.ID] {
			if r.checkProg[ch.ID+"|"+athleteID] {
				cnt++
			}
		}
		pr.ChecklistCompletedCount = cnt
		st := deriveAthleteStatus(pr)
		if f.Estat != "" && st != f.Estat {
			continue
		}
		out = append(out, r.hydrateCounts(l))
		pm[l.ID] = pr
	}
	return out, pm, sum, len(out), nil
}

func (r *memRepo) MarkLessonViewed(_ context.Context, _, lessonID, athleteID string, now time.Time) (AthleteLessonProgressRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := lessonID + "|" + athleteID
	pr := r.progress[key]
	pr.LessonID = lessonID
	pr.AthleteID = athleteID
	if pr.FirstViewedAt == nil {
		t := now
		pr.FirstViewedAt = &t
	}
	t := now
	pr.LastViewedAt = &t
	r.progress[key] = pr
	return pr, nil
}

func (r *memRepo) SetLessonCompletion(_ context.Context, _, lessonID, athleteID string, completed bool, now time.Time) (AthleteLessonProgressRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := lessonID + "|" + athleteID
	pr := r.progress[key]
	pr.LessonID = lessonID
	pr.AthleteID = athleteID
	if pr.FirstViewedAt == nil {
		t := now
		pr.FirstViewedAt = &t
	}
	t := now
	pr.LastViewedAt = &t
	pr.Completed = completed
	if completed {
		ct := now
		pr.CompletedAt = &ct
	} else {
		pr.CompletedAt = nil
	}
	r.progress[key] = pr
	cnt := 0
	for _, ch := range r.checklist[lessonID] {
		if r.checkProg[ch.ID+"|"+athleteID] {
			cnt++
		}
	}
	pr.ChecklistCompletedCount = cnt
	return pr, nil
}

func (r *memRepo) ListAthleteChecklistCompletedIDs(_ context.Context, _, lessonID, athleteID string) (map[string]bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]bool)
	for _, ch := range r.checklist[lessonID] {
		if r.checkProg[ch.ID+"|"+athleteID] {
			out[ch.ID] = true
		}
	}
	return out, nil
}

func (r *memRepo) SetChecklistItemState(_ context.Context, _, lessonID, itemID, athleteID string, completed bool, _ time.Time) (int, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	found := false
	for _, ch := range r.checklist[lessonID] {
		if ch.ID == itemID {
			found = true
			break
		}
	}
	if !found {
		return 0, 0, ErrNotFound
	}
	r.checkProg[itemID+"|"+athleteID] = completed
	cnt := 0
	for _, ch := range r.checklist[lessonID] {
		if r.checkProg[ch.ID+"|"+athleteID] {
			cnt++
		}
	}
	return cnt, len(r.checklist[lessonID]), nil
}

func newTestEnv() (*Service, *memRepo, *fakeStorage, authctx.AuthUser, authctx.AuthUser, authctx.AuthUser, authctx.AuthUser, authctx.AuthUser) {
	t1 := uuid.NewString()
	t2 := uuid.NewString()
	adminID := uuid.NewString()
	coach1ID := uuid.NewString()
	coach2ID := uuid.NewString()
	ath1User := uuid.NewString()
	ath2User := uuid.NewString()

	repo := newMemRepo()
	st := newFakeStorage()
	tl := &fakeTenantLookup{coaches: map[string][]tenant.Coach{
		t1: {
			{ID: adminID, Nom: "Laia", Cognoms: "Admin", Email: "laia@t1.cat"},
			{ID: coach1ID, Nom: "Marc", Cognoms: "Coach", Email: "marc@t1.cat"},
			{ID: coach2ID, Nom: "Joan", Cognoms: "Coach", Email: "joan@t1.cat"},
		},
	}}
	al := &fakeAthleteLookup{refs: []athlete.Ref{
		{ID: uuid.NewString(), UserID: ath1User, TenantID: t1, Nom: "Anna", Cognoms: "Ribas", Email: "anna@t1.cat", CoachID: coach1ID, CoachNom: "Marc Coach", Actiu: true},
		{ID: uuid.NewString(), UserID: ath2User, TenantID: t1, Nom: "Oriol", Cognoms: "Casals", Email: "oriol@t1.cat", CoachID: coach2ID, CoachNom: "Joan Coach", Actiu: true},
	}}
	svc := NewService(repo, tl, al, st)
	admin := authctx.AuthUser{ID: adminID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coach1 := authctx.AuthUser{ID: coach1ID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}
	coachOtherTenant := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2}
	athlete1 := authctx.AuthUser{ID: ath1User, Role: authctx.RoleAthlete, TenantID: &t1}
	platformAdmin := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RolePlatformAdmin}
	return svc, repo, st, admin, coach1, coachOtherTenant, athlete1, platformAdmin
}

func TestAcademyCategoriesAndQ2C(t *testing.T) {
	svc, _, _, admin, coach1, otherTenant, athlete1, platformAdmin := newTestEnv()
	ctx := context.Background()

	// platform_admin bloquejat
	if _, err := svc.ListCategories(ctx, platformAdmin); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected 403 for platform_admin, got %v", err)
	}
	// athlete no pot crear categories
	if _, err := svc.CreateCategory(ctx, athlete1, CreateAcademyCategoryRequest{Nom: "Nutrició"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected 403 for athlete creating category, got %v", err)
	}

	cat, err := svc.CreateCategory(ctx, coach1, CreateAcademyCategoryRequest{Nom: "Tècnica"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	// Nom duplicat -> ErrCategoryNameTaken
	if _, err := svc.CreateCategory(ctx, admin, CreateAcademyCategoryRequest{Nom: "tècnica"}); !errors.Is(err, ErrCategoryNameTaken) {
		t.Fatalf("expected ErrCategoryNameTaken, got %v", err)
	}
	// Cross-tenant -> ErrNotFound
	if _, err := svc.UpdateCategory(ctx, otherTenant, cat.ID, UpdateAcademyCategoryRequest{Nom: "Altra"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant, got %v", err)
	}
	// Q2-C: categoria obligatòria en crear lliçó
	if _, err := svc.CreateLesson(ctx, coach1, CreateLessonRequest{Titol: "Sense cat"}); err == nil {
		t.Fatalf("expected validation error without categoria_id")
	}
	lesson, err := svc.CreateLesson(ctx, coach1, CreateLessonRequest{
		Titol:       "Respiració",
		CategoriaID: cat.ID,
		Tags:        []string{"#Trail", "trail", "Tècnica"},
	})
	if err != nil {
		t.Fatalf("create lesson: %v", err)
	}
	if len(lesson.Tags) != 2 || lesson.Tags[0] != "trail" {
		t.Fatalf("unexpected normalized tags: %+v", lesson.Tags)
	}
	// Q2-C: esborrar categoria amb lliçons -> ErrCategoryHasLessons
	if err := svc.DeleteCategory(ctx, coach1, cat.ID); !errors.Is(err, ErrCategoryHasLessons) {
		t.Fatalf("expected ErrCategoryHasLessons, got %v", err)
	}
	// Q4-A: esborrar lliçó sense confirm -> ValidationError
	if err := svc.DeleteLesson(ctx, coach1, lesson.ID, false); err == nil {
		t.Fatalf("expected error without confirm=true")
	}
	if err := svc.DeleteLesson(ctx, coach1, lesson.ID, true); err != nil {
		t.Fatalf("delete lesson with confirm: %v", err)
	}
	if err := svc.DeleteCategory(ctx, coach1, cat.ID); err != nil {
		t.Fatalf("delete empty category: %v", err)
	}
}

func TestAcademyExternalVideoAndPresignFlowQ3A(t *testing.T) {
	svc, _, st, _, coach1, _, _, _ := newTestEnv()
	ctx := context.Background()

	cat, _ := svc.CreateCategory(ctx, coach1, CreateAcademyCategoryRequest{Nom: "Vídeos"})
	lesson, _ := svc.CreateLesson(ctx, coach1, CreateLessonRequest{Titol: "Sessió", CategoriaID: cat.ID})

	// YouTube & Vimeo vàlids
	yt, err := svc.AddExternalLessonVideo(ctx, coach1, lesson.ID, AddExternalVideoRequest{Titol: "YT", URL: "https://youtu.be/dQw4w9WgXcQ"})
	if err != nil || yt.Source != VideoSourceYouTube || !strings.Contains(*yt.EmbedURL, "youtube-nocookie.com/embed/dQw4w9WgXcQ") {
		t.Fatalf("unexpected youtube result: %+v err=%v", yt, err)
	}
	vm, err := svc.AddExternalLessonVideo(ctx, coach1, lesson.ID, AddExternalVideoRequest{Titol: "VM", URL: "https://vimeo.com/123456789"})
	if err != nil || vm.Source != VideoSourceVimeo || *vm.EmbedURL != "https://player.vimeo.com/video/123456789" {
		t.Fatalf("unexpected vimeo result: %+v err=%v", vm, err)
	}
	// Domini no suportat
	if _, err := svc.AddExternalLessonVideo(ctx, coach1, lesson.ID, AddExternalVideoRequest{Titol: "Bad", URL: "https://evil.example/video.mp4"}); err == nil {
		t.Fatalf("expected error for unsupported video provider")
	}

	// Flux presign -> local-upload -> confirm -> reutilització rebutjada
	presign, err := svc.PresignLessonVideoUpload(ctx, coach1, lesson.ID, PresignLessonVideoRequest{
		Titol: "Local MP4", Filename: "clip.mp4", MimeType: "video/mp4", SizeBytes: 10,
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if err := svc.UploadLocalLessonVideo(ctx, coach1, lesson.ID, presign.UploadToken, bytes.NewReader([]byte("0123456789"))); err != nil {
		t.Fatalf("local upload: %v", err)
	}
	vid, err := svc.ConfirmLessonVideoUpload(ctx, coach1, lesson.ID, ConfirmLessonVideoRequest{UploadToken: presign.UploadToken})
	if err != nil || vid.Source != VideoSourceR2 {
		t.Fatalf("confirm upload: %+v err=%v", vid, err)
	}
	if _, err := svc.ConfirmLessonVideoUpload(ctx, coach1, lesson.ID, ConfirmLessonVideoRequest{UploadToken: presign.UploadToken}); !errors.Is(err, ErrUploadTokenInvalid) {
		t.Fatalf("expected ErrUploadTokenInvalid on reuse, got %v", err)
	}
	// Esborrar lliçó neteja el fitxer de vídeo
	if err := svc.DeleteLesson(ctx, coach1, lesson.ID, true); err != nil {
		t.Fatalf("delete lesson: %v", err)
	}
	if len(st.deleted) != 1 || st.deleted[0] != presign.Key {
		t.Fatalf("expected R2 key deleted, got %+v", st.deleted)
	}
}

func TestAcademyAthleteFlowQ4AAndCoachScopeQ1A(t *testing.T) {
	svc, _, _, admin, coach1, _, athlete1, _ := newTestEnv()
	ctx := context.Background()

	cat, _ := svc.CreateCategory(ctx, admin, CreateAcademyCategoryRequest{Nom: "Nutrició"})
	pub := false
	lesson, err := svc.CreateLesson(ctx, admin, CreateLessonRequest{
		Titol:          "Hidratació",
		Descripcio:     "# Guia\nBeure aigua regularment",
		CategoriaID:    cat.ID,
		Publicada:      &pub,
		ChecklistItems: []ChecklistItemInput{{Text: "Pesar-se abans"}, {Text: "Calcular sals"}},
	})
	if err != nil {
		t.Fatalf("create lesson: %v", err)
	}

	// Esborrany -> 404 per a l'atleta
	if _, err := svc.GetAthleteLessonDetail(ctx, athlete1, lesson.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected 404 for draft lesson, got %v", err)
	}
	// Publicar
	if _, err := svc.UpdateLessonPublishStatus(ctx, admin, lesson.ID, true); err != nil {
		t.Fatalf("publish: %v", err)
	}
	// Obrir detall marca vista automàticament
	detail, err := svc.GetAthleteLessonDetail(ctx, athlete1, lesson.ID)
	if err != nil || detail.Progress.Estat != StatusViewed || detail.Progress.FirstViewedAt == nil {
		t.Fatalf("expected auto viewed state, got %+v err=%v", detail.Progress, err)
	}
	// Completar TOTS els ítems del checklist NO marca la lliçó com a completada (Q4-A)
	for _, item := range detail.ChecklistItems {
		done := true
		if _, err := svc.SetAthleteChecklistItemState(ctx, athlete1, lesson.ID, item.ID, SetBooleanStateRequest{Completed: &done}); err != nil {
			t.Fatalf("toggle checklist: %v", err)
		}
	}
	detail2, _ := svc.GetAthleteLessonDetail(ctx, athlete1, lesson.ID)
	if detail2.Progress.Completed || detail2.Progress.ChecklistCompletedCount != 2 {
		t.Fatalf("checklist must not auto-complete lesson (Q4-A): %+v", detail2.Progress)
	}
	// Marcatge manual i reversible de completada
	tr, fl := true, false
	p1, err := svc.SetAthleteLessonCompletion(ctx, athlete1, lesson.ID, SetBooleanStateRequest{Completed: &tr})
	if err != nil || !p1.Completed || p1.Estat != StatusCompleted {
		t.Fatalf("expected completed, got %+v err=%v", p1, err)
	}
	// Q1-A: coach1 només veu 1 atleta assignat; admin veu els 2 del club
	rCoach, err := svc.GetLessonProgressSummary(ctx, coach1, lesson.ID, ProgressReportFilter{})
	if err != nil || rCoach.Scope != ScopeAssignedOnly || rCoach.KPIs.ActiveAthletesCount != 1 || rCoach.KPIs.CompletedCount != 1 {
		t.Fatalf("unexpected coach1 scope: %+v err=%v", rCoach, err)
	}
	otherCoach := uuid.NewString()
	if _, err := svc.GetLessonProgressSummary(ctx, coach1, lesson.ID, ProgressReportFilter{CoachID: &otherCoach}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected 403 when standard coach filters another coach_id, got %v", err)
	}
	rAdmin, err := svc.GetLessonProgressSummary(ctx, admin, lesson.ID, ProgressReportFilter{})
	if err != nil || rAdmin.Scope != ScopeAllTenant || rAdmin.KPIs.ActiveAthletesCount != 2 || rAdmin.KPIs.CompletedCount != 1 || rAdmin.KPIs.PendingCount != 1 {
		t.Fatalf("unexpected admin scope: %+v err=%v", rAdmin, err)
	}
	// Reversió manual de completada
	p2, err := svc.SetAthleteLessonCompletion(ctx, athlete1, lesson.ID, SetBooleanStateRequest{Completed: &fl})
	if err != nil || p2.Completed || p2.Estat != StatusViewed {
		t.Fatalf("expected reverted to vista, got %+v err=%v", p2, err)
	}
}
