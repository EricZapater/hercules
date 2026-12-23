package club

import (
	"errors"
	"time"
)

const (
	EventTypeSortida      = "sortida"
	EventTypeCursa        = "cursa"
	EventTypeEsdeveniment = "esdeveniment"

	EventStatusEsborrany  = "esborrany"
	EventStatusOberta     = "oberta"
	EventStatusTancada    = "tancada"
	EventStatusRealitzada = "realitzada"

	SportRunning    = "running"
	SportTrail      = "trail"
	SportCiclisme   = "ciclisme"
	SportBTT        = "btt"
	SportGravel     = "gravel"
	SportNatacio    = "natacio"
	SportTriatlo    = "triatlo"
	SportSenderisme = "senderisme"
	SportAltres     = "altres"

	LevelIniciacio = "iniciacio"
	LevelIntermedi = "intermedi"
	LevelAvancat   = "avancat"
	LevelObert     = "obert"

	ScopePropers = "propers"
	ScopePassats = "passats"
	ScopeTots    = "tots"

	ParticipantRoleCoach   = "coach"
	ParticipantRoleAthlete = "athlete"
)

var (
	ErrNotFound                 = errors.New("club resource not found")
	ErrForbidden                = errors.New("forbidden")
	ErrEventRequiresModality    = errors.New("event requires at least one modality")
	ErrLimitBelowRegistrations  = errors.New("limit_places cannot be below current registrations count")
	ErrEventHasRegistrations    = errors.New("event has active registrations")
	ErrModalityHasRegistrations = errors.New("modality has active registrations")
	ErrEventNotOpen             = errors.New("event is not open for registrations")
	ErrEventFull                = errors.New("event has reached maximum capacity")
	ErrAlreadyRegistered        = errors.New("user is already registered for this event")
	ErrInvalidGPX               = errors.New("invalid GPX file")
	ErrFileTooLarge             = errors.New("file exceeds maximum allowed size")
	ErrInvalidImageType         = errors.New("invalid image type")
)

// ValidationError representa un error de validació amb detall per camp.
type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "validation error"
}

// Actor identifica l'usuari autenticat que executa l'operació.
type Actor struct {
	UserID        string
	TenantID      string
	Role          string
	IsTenantAdmin bool
}

// ClubModalitySummary resumeix una modalitat al llistat d'esdeveniments.
type ClubModalitySummary struct {
	ID               string   `json:"id"`
	Nom              string   `json:"nom"`
	ColorHex         string   `json:"color_hex"`
	DistanciaKm      *float64 `json:"distancia_km"`
	DesnivellPositiu *int     `json:"desnivell_positiu"`
	Nivell           string   `json:"nivell"`
	HasGPX           bool     `json:"has_gpx"`
	Ordre            int      `json:"ordre"`
}

// ClubEventModality representa el detall complet d'una modalitat/distància.
type ClubEventModality struct {
	ID                 string    `json:"id"`
	EventID            string    `json:"event_id"`
	Nom                string    `json:"nom"`
	ColorHex           string    `json:"color_hex"`
	DistanciaKm        *float64  `json:"distancia_km"`
	DesnivellPositiu   *int      `json:"desnivell_positiu"`
	Nivell             string    `json:"nivell"`
	EnllacExtern       *string   `json:"enllac_extern"`
	GPXFilename        *string   `json:"gpx_filename"`
	GPXSizeBytes       *int64    `json:"gpx_size_bytes"`
	GPXURL             *string   `json:"gpx_url"`
	HasGPX             bool      `json:"has_gpx"`
	HasElevation       bool      `json:"has_elevation"`
	Ordre              int       `json:"ordre"`
	RegistrationsCount int       `json:"registrations_count"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ClubModalityListResponse resposta de reordenació de modalitats.
type ClubModalityListResponse struct {
	Items []ClubEventModality `json:"items"`
}

// MyClubRegistration resumeix la inscripció pròpia de l'usuari autenticat.
type MyClubRegistration struct {
	ID               string    `json:"id"`
	ModalityID       string    `json:"modality_id"`
	ModalityNom      string    `json:"modality_nom"`
	ModalityColorHex string    `json:"modality_color_hex"`
	CreatedAt        time.Time `json:"created_at"`
}

// ClubEventSummary representa una fila/targeta al llistat d'esdeveniments.
type ClubEventSummary struct {
	ID                 string                `json:"id"`
	Tipus              string                `json:"tipus"`
	Titol              string                `json:"titol"`
	Esport             string                `json:"esport"`
	DataHora           time.Time             `json:"data_hora"`
	PuntTrobada        *string               `json:"punt_trobada"`
	LimitPlaces        *int                  `json:"limit_places"`
	PortadaURL         *string               `json:"portada_url"`
	Estat              string                `json:"estat"`
	HasGPX             bool                  `json:"has_gpx"`
	Modalities         []ClubModalitySummary `json:"modalities"`
	RegistrationsCount int                   `json:"registrations_count"`
	SpotsRemaining     *int                  `json:"spots_remaining"`
	MyRegistration     *MyClubRegistration   `json:"my_registration"`
	CreatedAt          time.Time             `json:"created_at"`
	UpdatedAt          time.Time             `json:"updated_at"`
}

// ClubEventListResponse resposta paginada del llistat d'esdeveniments.
type ClubEventListResponse struct {
	Items    []ClubEventSummary `json:"items"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// ClubEventDetail representa la fitxa completa d'un esdeveniment.
type ClubEventDetail struct {
	ID                 string              `json:"id"`
	Tipus              string              `json:"tipus"`
	Titol              string              `json:"titol"`
	Descripcio         string              `json:"descripcio"`
	Esport             string              `json:"esport"`
	DataHora           time.Time           `json:"data_hora"`
	PuntTrobada        *string             `json:"punt_trobada"`
	GoogleMapsURL      *string             `json:"google_maps_url"`
	LimitPlaces        *int                `json:"limit_places"`
	PortadaURL         *string             `json:"portada_url"`
	Estat              string              `json:"estat"`
	Modalities         []ClubEventModality `json:"modalities"`
	RegistrationsCount int                 `json:"registrations_count"`
	SpotsRemaining     *int                `json:"spots_remaining"`
	MyRegistration     *MyClubRegistration `json:"my_registration"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

// ListEventsFilter paràmetres de cerca, filtratge i paginació.
type ListEventsFilter struct {
	Search   string
	Tipus    string
	Estat    string
	Esport   string
	Scope    string
	Page     int
	PageSize int
}

// CreateClubModalityRequest cos per crear una modalitat.
type CreateClubModalityRequest struct {
	Nom              string   `json:"nom"`
	ColorHex         string   `json:"color_hex"`
	DistanciaKm      *float64 `json:"distancia_km"`
	DesnivellPositiu *int     `json:"desnivell_positiu"`
	Nivell           string   `json:"nivell"`
	EnllacExtern     *string  `json:"enllac_extern"`
	Ordre            *int     `json:"ordre"`
}

// UpdateClubModalityRequest cos per actualitzar una modalitat.
type UpdateClubModalityRequest struct {
	Nom              string   `json:"nom"`
	ColorHex         string   `json:"color_hex"`
	DistanciaKm      *float64 `json:"distancia_km"`
	DesnivellPositiu *int     `json:"desnivell_positiu"`
	Nivell           string   `json:"nivell"`
	EnllacExtern     *string  `json:"enllac_extern"`
	Ordre            *int     `json:"ordre"`
}

// ReorderClubModalitiesRequest cos per reordenar modalitats.
type ReorderClubModalitiesRequest struct {
	ModalityIDs []string `json:"modality_ids"`
}

// CreateClubEventRequest cos per crear un esdeveniment.
type CreateClubEventRequest struct {
	Tipus         string                      `json:"tipus"`
	Titol         string                      `json:"titol"`
	Descripcio    string                      `json:"descripcio"`
	Esport        string                      `json:"esport"`
	DataHora      time.Time                   `json:"data_hora"`
	PuntTrobada   *string                     `json:"punt_trobada"`
	GoogleMapsURL *string                     `json:"google_maps_url"`
	LimitPlaces   *int                        `json:"limit_places"`
	Estat         string                      `json:"estat"`
	Modalities    []CreateClubModalityRequest `json:"modalities"`
}

// UpdateClubEventRequest cos per actualitzar un esdeveniment.
type UpdateClubEventRequest struct {
	Tipus         string    `json:"tipus"`
	Titol         string    `json:"titol"`
	Descripcio    string    `json:"descripcio"`
	Esport        string    `json:"esport"`
	DataHora      time.Time `json:"data_hora"`
	PuntTrobada   *string   `json:"punt_trobada"`
	GoogleMapsURL *string   `json:"google_maps_url"`
	LimitPlaces   *int      `json:"limit_places"`
	Estat         string    `json:"estat"`
}

// UpdateClubEventStatusRequest cos per canviar l'estat d'un esdeveniment.
type UpdateClubEventStatusRequest struct {
	Estat string `json:"estat"`
}

// UploadClubEventCoverResponse resposta de pujada de portada.
type UploadClubEventCoverResponse struct {
	PortadaURL string `json:"portada_url"`
}

// UploadModalityGPXResponse resposta de pujada/processament de GPX.
type UploadModalityGPXResponse struct {
	Modality                ClubEventModality `json:"modality"`
	AutoFilledDistance      bool              `json:"auto_filled_distance"`
	AutoFilledElevationGain bool              `json:"auto_filled_elevation_gain"`
}

// GpxTrackPoint punt simplificat del track GPX.
type GpxTrackPoint struct {
	Lat    float64  `json:"lat"`
	Lon    float64  `json:"lon"`
	Ele    *float64 `json:"ele"`
	DistKm float64  `json:"dist_km"`
}

// GpxBounds bounding box per a Leaflet fitBounds.
type GpxBounds struct {
	MinLat float64 `json:"min_lat"`
	MinLon float64 `json:"min_lon"`
	MaxLat float64 `json:"max_lat"`
	MaxLon float64 `json:"max_lon"`
}

// GpxTrackSummary resum estadístic extret del GPX.
type GpxTrackSummary struct {
	DistanceKm     float64  `json:"distance_km"`
	ElevationGainM *int     `json:"elevation_gain_m"`
	MinElevationM  *float64 `json:"min_elevation_m"`
	MaxElevationM  *float64 `json:"max_elevation_m"`
	HasElevation   bool     `json:"has_elevation"`
	PointsCount    int      `json:"points_count"`
}

// StoredGPXTrack estructura interna desada a gpx_track_json (JSONB).
type StoredGPXTrack struct {
	Summary GpxTrackSummary `json:"summary"`
	Bounds  GpxBounds       `json:"bounds"`
	Points  []GpxTrackPoint `json:"points"`
}

// ClubModalityGpxTrackResponse resposta de GET .../gpx/track.
type ClubModalityGpxTrackResponse struct {
	ModalityID string          `json:"modality_id"`
	Nom        string          `json:"nom"`
	ColorHex   string          `json:"color_hex"`
	Summary    GpxTrackSummary `json:"summary"`
	Bounds     GpxBounds       `json:"bounds"`
	Points     []GpxTrackPoint `json:"points"`
}

// ClubModalityRegistrationCount recompte d'inscripcions per modalitat.
type ClubModalityRegistrationCount struct {
	ModalityID       string `json:"modality_id"`
	ModalityNom      string `json:"modality_nom"`
	ModalityColorHex string `json:"modality_color_hex"`
	Count            int    `json:"count"`
}

// ClubParticipant fila pública interna d'un participant (MAI exposa email — Q4-A).
type ClubParticipant struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	Nom              string    `json:"nom"`
	Cognoms          string    `json:"cognoms"`
	Role             string    `json:"role"`
	ModalityID       string    `json:"modality_id"`
	ModalityNom      string    `json:"modality_nom"`
	ModalityColorHex string    `json:"modality_color_hex"`
	CreatedAt        time.Time `json:"created_at"`
}

// ClubRegistrationListResponse resposta de GET .../registrations.
type ClubRegistrationListResponse struct {
	Total          int                             `json:"total"`
	LimitPlaces    *int                            `json:"limit_places"`
	SpotsRemaining *int                            `json:"spots_remaining"`
	ByModality     []ClubModalityRegistrationCount `json:"by_modality"`
	Items          []ClubParticipant               `json:"items"`
}

// RegisterClubEventRequest cos per inscriure's o canviar de modalitat (Q4-A: només modality_id).
type RegisterClubEventRequest struct {
	ModalityID string `json:"modality_id"`
}

// UpdateClubRegistrationRequest cos per a canvi de modalitat per part de coach.
type UpdateClubRegistrationRequest struct {
	ModalityID string `json:"modality_id"`
}

// ModalityGPXRecord dades internes d'emmagatzematge del GPX d'una modalitat.
type ModalityGPXRecord struct {
	EventStatus string
	ModalityID  string
	Nom         string
	ColorHex    string
	GPXKey      *string
	GPXFilename *string
	Track       *StoredGPXTrack
}
