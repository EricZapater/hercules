package academy

import (
	"errors"
	"time"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrForbidden          = errors.New("forbidden")
	ErrCategoryNameTaken  = errors.New("category name already taken")
	ErrCategoryHasLessons = errors.New("category has assigned lessons")
	ErrUploadTokenInvalid = errors.New("upload token invalid or expired")
)

type ValidationError struct {
	Code    string
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string { return e.Message }

func validationErr(msg string, fields map[string]string) *ValidationError {
	return &ValidationError{Code: "VALIDATION_ERROR", Message: msg, Fields: fields}
}

const (
	ScopeAllTenant    = "all_tenant"
	ScopeAssignedOnly = "assigned_only"

	StatusPending   = "pendent"
	StatusNoVista   = "no_vista"
	StatusViewed    = "vista"
	StatusCompleted = "completada"

	VideoSourceYouTube = "youtube"
	VideoSourceVimeo   = "vimeo"
	VideoSourceR2      = "r2"
)

// --- Categories ---

type AcademyCategory struct {
	ID           string    `json:"id"`
	Nom          string    `json:"nom"`
	Ordre        int       `json:"ordre"`
	LessonsCount int       `json:"lessons_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AcademyCategoryListResponse struct {
	Items []AcademyCategory `json:"items"`
}

type CreateAcademyCategoryRequest struct {
	Nom   string `json:"nom"`
	Ordre *int   `json:"ordre"`
}

type UpdateAcademyCategoryRequest struct {
	Nom   string `json:"nom"`
	Ordre *int   `json:"ordre"`
}

type ReorderCategoriesRequest struct {
	CategoryIDs []string `json:"category_ids"`
}

// --- Coaches & Tags ---

type AcademyCoachItem struct {
	ID      string `json:"id"`
	Nom     string `json:"nom"`
	Cognoms string `json:"cognoms"`
	Email   string `json:"email"`
}

type AcademyCoachListResponse struct {
	Items []AcademyCoachItem `json:"items"`
}

type AcademyTagListResponse struct {
	Items []string `json:"items"`
}

// --- Media & Checklist ---

type LessonVideo struct {
	ID          string    `json:"id"`
	Titol       string    `json:"titol"`
	Source      string    `json:"source"`
	ExternalURL *string   `json:"external_url"`
	EmbedURL    *string   `json:"embed_url"`
	PlaybackURL string    `json:"playback_url"`
	MimeType    *string   `json:"mime_type"`
	MidaBytes   *int64    `json:"mida_bytes"`
	Ordre       int       `json:"ordre"`
	CreatedAt   time.Time `json:"created_at"`
}

type LessonVideoRecord struct {
	LessonVideo
	LessonID string
	R2Key    *string
}

type LessonVideoListResponse struct {
	Items []LessonVideo `json:"items"`
}

type LessonImage struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Peu       *string   `json:"peu"`
	Ordre     int       `json:"ordre"`
	CreatedAt time.Time `json:"created_at"`
}

type LessonImageRecord struct {
	LessonImage
	LessonID string
	R2Key    string
}

type LessonImageListResponse struct {
	Items []LessonImage `json:"items"`
}

type LessonDocument struct {
	ID        string    `json:"id"`
	NomFitxer string    `json:"nom_fitxer"`
	URL       string    `json:"url"`
	MimeType  string    `json:"mime_type"`
	MidaBytes int64     `json:"mida_bytes"`
	Ordre     int       `json:"ordre"`
	CreatedAt time.Time `json:"created_at"`
}

type LessonDocumentRecord struct {
	LessonDocument
	LessonID string
	R2Key    string
}

type LessonDocumentListResponse struct {
	Items []LessonDocument `json:"items"`
}

type LessonChecklistItem struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Ordre int    `json:"ordre"`
}

type ChecklistItemInput struct {
	ID   *string `json:"id"`
	Text string  `json:"text"`
}

// --- Progress Counters ---

type LessonProgressCounters struct {
	ActiveAthletesCount int `json:"active_athletes_count"`
	ViewedCount         int `json:"viewed_count"`
	CompletedCount      int `json:"completed_count"`
	PendingCount        int `json:"pending_count"`
}

// --- Lessons (Coach) ---

type LessonRecord struct {
	ID             string
	TenantID       string
	CategoriaID    string
	CategoriaNom   string
	Titol          string
	Descripcio     string
	Tags           []string
	Ordre          int
	Publicada      bool
	PortadaURL     *string
	PortadaKey     *string
	VideosCount    int
	ImagesCount    int
	DocumentsCount int
	ChecklistCount int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ManageLessonSummary struct {
	ID             string                 `json:"id"`
	Titol          string                 `json:"titol"`
	CategoriaID    string                 `json:"categoria_id"`
	CategoriaNom   string                 `json:"categoria_nom"`
	PortadaURL     *string                `json:"portada_url"`
	Tags           []string               `json:"tags"`
	Ordre          int                    `json:"ordre"`
	Publicada      bool                   `json:"publicada"`
	VideosCount    int                    `json:"videos_count"`
	ImagesCount    int                    `json:"images_count"`
	DocumentsCount int                    `json:"documents_count"`
	ChecklistCount int                    `json:"checklist_count"`
	Progress       LessonProgressCounters `json:"progress"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type ManageLessonListResponse struct {
	Scope    string                `json:"scope"`
	Items    []ManageLessonSummary `json:"items"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

type ManageLessonDetail struct {
	ID             string                 `json:"id"`
	Titol          string                 `json:"titol"`
	Descripcio     string                 `json:"descripcio"`
	CategoriaID    string                 `json:"categoria_id"`
	CategoriaNom   string                 `json:"categoria_nom"`
	PortadaURL     *string                `json:"portada_url"`
	Tags           []string               `json:"tags"`
	Ordre          int                    `json:"ordre"`
	Publicada      bool                   `json:"publicada"`
	Videos         []LessonVideo          `json:"videos"`
	Images         []LessonImage          `json:"images"`
	Documents      []LessonDocument       `json:"documents"`
	ChecklistItems []LessonChecklistItem  `json:"checklist_items"`
	Progress       LessonProgressCounters `json:"progress"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type CreateLessonRequest struct {
	Titol          string               `json:"titol"`
	Descripcio     string               `json:"descripcio"`
	CategoriaID    string               `json:"categoria_id"`
	Tags           []string             `json:"tags"`
	Ordre          *int                 `json:"ordre"`
	Publicada      *bool                `json:"publicada"`
	ChecklistItems []ChecklistItemInput `json:"checklist_items"`
}

type UpdateLessonRequest struct {
	Titol          string                `json:"titol"`
	Descripcio     string                `json:"descripcio"`
	CategoriaID    string                `json:"categoria_id"`
	Tags           []string              `json:"tags"`
	Ordre          *int                  `json:"ordre"`
	Publicada      *bool                 `json:"publicada"`
	ChecklistItems *[]ChecklistItemInput `json:"checklist_items"`
}

type UpdateLessonPublishRequest struct {
	Publicada bool `json:"publicada"`
}

type ReorderLessonsRequest struct {
	LessonIDs []string `json:"lesson_ids"`
}

type ReorderUpdatedResponse struct {
	Updated int `json:"updated"`
}

type UploadLessonCoverResponse struct {
	PortadaURL string `json:"portada_url"`
}

type ReorderLessonImagesRequest struct {
	ImageIDs []string `json:"image_ids"`
}

type UpdateLessonImageRequest struct {
	Peu *string `json:"peu"`
}

type ReorderLessonDocumentsRequest struct {
	DocumentIDs []string `json:"document_ids"`
}

type AddExternalVideoRequest struct {
	Titol string `json:"titol"`
	URL   string `json:"url"`
}

type UpdateLessonVideoRequest struct {
	Titol string  `json:"titol"`
	URL   *string `json:"url"`
}

type ReorderLessonVideosRequest struct {
	VideoIDs []string `json:"video_ids"`
}

type PresignLessonVideoRequest struct {
	Titol     string `json:"titol"`
	Filename  string `json:"filename"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
}

type PresignLessonVideoResponse struct {
	UploadToken string            `json:"upload_token"`
	UploadURL   string            `json:"upload_url"`
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers"`
	ExpiresAt   time.Time         `json:"expires_at"`
	Key         string            `json:"key"`
	Mode        string            `json:"mode"`
}

type ConfirmLessonVideoRequest struct {
	UploadToken string  `json:"upload_token"`
	Titol       *string `json:"titol"`
}

type VideoUploadTokenRecord struct {
	ID                string
	TenantID          string
	LessonID          string
	Titol             string
	R2Key             string
	MimeType          string
	ExpectedSizeBytes int64
	Mode              string
	ExpiresAt         time.Time
	ConsumedAt        *time.Time
	CreatedAt         time.Time
}

// --- Filters ---

type ListLessonsFilter struct {
	Search      string
	CategoriaID *string
	Tag         string
	Publicada   *bool
	Sort        string // "ordre" | "updated_at"
	Page        int
	PageSize    int
}

type ProgressReportFilter struct {
	Search   string
	Estat    string // "" | "no_vista" | "vista" | "completada"
	CoachID  *string
	Page     int
	PageSize int
}

type AthleteCatalogFilter struct {
	Search      string
	CategoriaID *string
	Tag         string
	Estat       string // "" | "pendent" | "vista" | "completada"
	Page        int
	PageSize    int
}

// --- Coach Progress Report ---

type LessonProgressReportLesson struct {
	ID             string `json:"id"`
	Titol          string `json:"titol"`
	CategoriaNom   string `json:"categoria_nom"`
	Publicada      bool   `json:"publicada"`
	ChecklistTotal int    `json:"checklist_total"`
}

type LessonProgressReportItem struct {
	AthleteID               string     `json:"athlete_id"`
	Nom                     string     `json:"nom"`
	Cognoms                 string     `json:"cognoms"`
	Email                   string     `json:"email"`
	CoachID                 string     `json:"coach_id"`
	CoachNom                string     `json:"coach_nom"`
	Estat                   string     `json:"estat"`
	FirstViewedAt           *time.Time `json:"first_viewed_at"`
	LastViewedAt            *time.Time `json:"last_viewed_at"`
	CompletedAt             *time.Time `json:"completed_at"`
	ChecklistCompletedCount int        `json:"checklist_completed_count"`
	ChecklistTotalCount     int        `json:"checklist_total_count"`
}

type LessonProgressReportResponse struct {
	Lesson   LessonProgressReportLesson `json:"lesson"`
	Scope    string                     `json:"scope"`
	KPIs     LessonProgressCounters     `json:"kpis"`
	Items    []LessonProgressReportItem `json:"items"`
	Total    int                        `json:"total"`
	Page     int                        `json:"page"`
	PageSize int                        `json:"page_size"`
}

type AthleteLessonProgressRow struct {
	LessonID                string
	AthleteID               string
	FirstViewedAt           *time.Time
	LastViewedAt            *time.Time
	Completed               bool
	CompletedAt             *time.Time
	ChecklistCompletedCount int
}

// --- Athlete Catalog & Detail ---

type AthleteCatalogSummary struct {
	TotalPublished int `json:"total_published"`
	ViewedCount    int `json:"viewed_count"`
	CompletedCount int `json:"completed_count"`
}

type AthleteCatalogItem struct {
	ID                      string   `json:"id"`
	Titol                   string   `json:"titol"`
	Excerpt                 string   `json:"excerpt"`
	CategoriaID             string   `json:"categoria_id"`
	CategoriaNom            string   `json:"categoria_nom"`
	PortadaURL              *string  `json:"portada_url"`
	Tags                    []string `json:"tags"`
	VideosCount             int      `json:"videos_count"`
	DocumentsCount          int      `json:"documents_count"`
	ChecklistTotalCount     int      `json:"checklist_total_count"`
	ChecklistCompletedCount int      `json:"checklist_completed_count"`
	Estat                   string   `json:"estat"`
	Ordre                   int      `json:"ordre"`
}

type AthleteCatalogResponse struct {
	Summary  AthleteCatalogSummary `json:"summary"`
	Items    []AthleteCatalogItem  `json:"items"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

type AthleteChecklistItem struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Ordre     int    `json:"ordre"`
	Completed bool   `json:"completed"`
}

type AthleteLessonProgressState struct {
	Estat                   string     `json:"estat"`
	FirstViewedAt           *time.Time `json:"first_viewed_at"`
	LastViewedAt            *time.Time `json:"last_viewed_at"`
	Completed               bool       `json:"completed"`
	CompletedAt             *time.Time `json:"completed_at"`
	ChecklistCompletedCount int        `json:"checklist_completed_count"`
	ChecklistTotalCount     int        `json:"checklist_total_count"`
}

type AthleteLessonDetail struct {
	ID             string                     `json:"id"`
	Titol          string                     `json:"titol"`
	Descripcio     string                     `json:"descripcio"`
	CategoriaID    string                     `json:"categoria_id"`
	CategoriaNom   string                     `json:"categoria_nom"`
	PortadaURL     *string                    `json:"portada_url"`
	Tags           []string                   `json:"tags"`
	Videos         []LessonVideo              `json:"videos"`
	Images         []LessonImage              `json:"images"`
	Documents      []LessonDocument           `json:"documents"`
	ChecklistItems []AthleteChecklistItem     `json:"checklist_items"`
	Progress       AthleteLessonProgressState `json:"progress"`
}

type SetBooleanStateRequest struct {
	Completed *bool `json:"completed"`
}

type AthleteChecklistToggleResponse struct {
	ItemID                  string `json:"item_id"`
	Completed               bool   `json:"completed"`
	ChecklistCompletedCount int    `json:"checklist_completed_count"`
	ChecklistTotalCount     int    `json:"checklist_total_count"`
}
