package form

import (
	"errors"
	"time"

	"hercules/backend/internal/tenant"
)

const (
	QuestionTypeText        = "text"
	QuestionTypeTextarea    = "textarea"
	QuestionTypeNumber      = "number"
	QuestionTypeSelect      = "select"
	QuestionTypeMultiselect = "multiselect"
	QuestionTypeBoolean     = "boolean"

	ResponseStatusPendent   = "pendent"
	ResponseStatusContactat = "contactat"
	ResponseStatusAcceptat  = "acceptat"
	ResponseStatusDescartat = "descartat"

	AssignedCoachUnassigned = "unassigned"
)

var (
	ErrNotFound              = errors.New("not found")
	ErrForbidden             = errors.New("forbidden")
	ErrSlugTaken             = errors.New("form slug already taken")
	ErrFormHasResponses      = errors.New("form already has responses")
	ErrAlreadySubmitted      = errors.New("email already submitted for this form")
	ErrResponseAlreadyLinked = errors.New("response already linked to an athlete")
	ErrEmailTaken            = errors.New("email already taken")
	ErrRateLimitExceeded     = errors.New("rate limit exceeded")
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type FormQuestion struct {
	ID         string   `json:"id"`
	Ordre      int      `json:"ordre"`
	Pregunta   string   `json:"pregunta"`
	Tipus      string   `json:"tipus"`
	Opcions    []string `json:"opcions"`
	Obligatori bool     `json:"obligatori"`
}

type FormQuestionInput struct {
	ID         *string  `json:"id,omitempty"`
	Ordre      *int     `json:"ordre,omitempty"`
	Pregunta   string   `json:"pregunta"`
	Tipus      string   `json:"tipus"`
	Opcions    []string `json:"opcions,omitempty"`
	Obligatori bool     `json:"obligatori"`
}

type FormSummary struct {
	ID                    string    `json:"id"`
	TenantID              string    `json:"tenant_id"`
	NomWeb                string    `json:"nom_web"`
	Slug                  string    `json:"slug"`
	Titol                 string    `json:"titol"`
	Descripcio            string    `json:"descripcio"`
	ImatgePortadaURL      *string   `json:"imatge_portada_url"`
	Actiu                 bool      `json:"actiu"`
	NotificarEntrenadors  bool      `json:"notificar_entrenadors"`
	QuestionsCount        int       `json:"questions_count"`
	ResponsesCount        int       `json:"responses_count"`
	PendingResponsesCount int       `json:"pending_responses_count"`
	StructureLocked       bool      `json:"structure_locked"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type FormDetail struct {
	FormSummary
	Questions []FormQuestion `json:"questions"`
}

type FormRecord struct {
	FormDetail
	ImatgePortadaKey *string
}

type FormListResponse struct {
	Items    []FormSummary `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type ListFormsFilter struct {
	Search   string
	Actiu    *bool
	Page     int
	PageSize int
}

type CreateFormRequest struct {
	Titol                string              `json:"titol"`
	Slug                 string              `json:"slug"`
	Descripcio           string              `json:"descripcio"`
	Actiu                *bool               `json:"actiu"`
	NotificarEntrenadors *bool               `json:"notificar_entrenadors"`
	Questions            []FormQuestionInput `json:"questions"`
}

type UpdateFormRequest struct {
	Titol                string              `json:"titol"`
	Slug                 string              `json:"slug"`
	Descripcio           string              `json:"descripcio"`
	Actiu                *bool               `json:"actiu"`
	NotificarEntrenadors *bool               `json:"notificar_entrenadors"`
	Questions            []FormQuestionInput `json:"questions"`
}

type UpdateFormStatusRequest struct {
	Actiu *bool `json:"actiu"`
}

type UploadFormCoverResponse struct {
	ImatgePortadaURL string `json:"imatge_portada_url"`
}

type PublicFormDetail struct {
	ID               string         `json:"id"`
	Slug             string         `json:"slug"`
	Titol            string         `json:"titol"`
	Descripcio       string         `json:"descripcio"`
	ImatgePortadaURL *string        `json:"imatge_portada_url"`
	Questions        []FormQuestion `json:"questions"`
}

type PublicFormResponse struct {
	Tenant tenant.PublicBranding `json:"tenant"`
	Form   PublicFormDetail      `json:"form"`
}

type FormAnswerInput struct {
	QuestionID string `json:"question_id"`
	Value      any    `json:"value"`
}

type SubmitPublicFormRequest struct {
	Nom     string            `json:"nom"`
	Cognoms string            `json:"cognoms"`
	Email   string            `json:"email"`
	Answers []FormAnswerInput `json:"answers"`
	Website string            `json:"website"`
}

type SubmitPublicFormResponse struct {
	Submitted  bool    `json:"submitted"`
	ResponseID *string `json:"response_id"`
}

type FormCoachOption struct {
	ID      string `json:"id"`
	Nom     string `json:"nom"`
	Cognoms string `json:"cognoms"`
}

type FormCoachListResponse struct {
	Items []FormCoachOption `json:"items"`
}

type FormResponseSummary struct {
	ID                string    `json:"id"`
	FormID            string    `json:"form_id"`
	TenantID          string    `json:"tenant_id"`
	Nom               string    `json:"nom"`
	Cognoms           string    `json:"cognoms"`
	Email             string    `json:"email"`
	Estat             string    `json:"estat"`
	AssignedCoachID   *string   `json:"assigned_coach_id"`
	AssignedCoachName *string   `json:"assigned_coach_name"`
	AthleteID         *string   `json:"athlete_id"`
	CanViewAthlete    bool      `json:"can_view_athlete"`
	NotesInternes     string    `json:"notes_internes"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type FormResponseAnswer struct {
	QuestionID string `json:"question_id"`
	Ordre      int    `json:"ordre"`
	Pregunta   string `json:"pregunta"`
	Tipus      string `json:"tipus"`
	Value      any    `json:"value"`
}

type FormResponseDetail struct {
	FormResponseSummary
	Answers []FormResponseAnswer `json:"answers"`
}

type ResponseRecord struct {
	ID              string
	FormID          string
	TenantID        string
	Nom             string
	Cognoms         string
	Email           string
	Estat           string
	AssignedCoachID *string
	AthleteID       *string
	NotesInternes   string
	Answers         map[string]any
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type FormResponseListResponse struct {
	Items    []FormResponseSummary `json:"items"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

type ListResponsesFilter struct {
	Search          string
	Estat           *string
	AssignedCoachID *string // nil = tots, "unassigned" = IS NULL, UUID = coach específic
	Page            int
	PageSize        int
}

type UpdateFormResponseRequest struct {
	Estat           *string `json:"estat,omitempty"`
	AssignedCoachID *string `json:"assigned_coach_id,omitempty"`
	HasAssigned     bool    `json:"-"`
	NotesInternes   *string `json:"notes_internes,omitempty"`
}

type CreateAthleteFromResponseRequest struct {
	Nom               string  `json:"nom"`
	Cognoms           string  `json:"cognoms"`
	Email             string  `json:"email"`
	TemporaryPassword string  `json:"temporary_password"`
	CoachID           *string `json:"coach_id"`
	Idioma            string  `json:"idioma"`
	DataNaixement     *string `json:"data_naixement"`
	NotesEntrenador   string  `json:"notes_entrenador"`
	SendWelcomeEmail  *bool   `json:"send_welcome_email"`
}

type CreateAthleteFromResponseResult struct {
	AthleteID string             `json:"athlete_id"`
	Response  FormResponseDetail `json:"response"`
}

type CreateFormParams struct {
	TenantID             string
	Slug                 string
	Titol                string
	Descripcio           string
	Actiu                bool
	NotificarEntrenadors bool
	Questions            []FormQuestion
}

type UpdateFormParams struct {
	TenantID             string
	FormID               string
	Slug                 string
	Titol                string
	Descripcio           string
	Actiu                bool
	NotificarEntrenadors bool
	UpdateQuestions      bool
	Questions            []FormQuestion
}

type CreateResponseParams struct {
	TenantID  string
	FormID    string
	Nom       string
	Cognoms   string
	Email     string
	AthleteID *string
	Answers   map[string]any
}

type UpdateResponseParams struct {
	TenantID        string
	FormID          string
	ResponseID      string
	Estat           *string
	HasAssigned     bool
	AssignedCoachID *string
	NotesInternes   *string
}
