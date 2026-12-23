package club

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/storage"
)

var (
	hexColorRegex = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

	validEventTypes = map[string]bool{
		EventTypeSortida:      true,
		EventTypeCursa:        true,
		EventTypeEsdeveniment: true,
	}
	validEventStatuses = map[string]bool{
		EventStatusEsborrany:  true,
		EventStatusOberta:     true,
		EventStatusTancada:    true,
		EventStatusRealitzada: true,
	}
	validSports = map[string]bool{
		SportRunning:    true,
		SportTrail:      true,
		SportCiclisme:   true,
		SportBTT:        true,
		SportGravel:     true,
		SportNatacio:    true,
		SportTriatlo:    true,
		SportSenderisme: true,
		SportAltres:     true,
	}
	validLevels = map[string]bool{
		LevelIniciacio: true,
		LevelIntermedi: true,
		LevelAvancat:   true,
		LevelObert:     true,
	}
	validScopes = map[string]bool{
		ScopePropers: true,
		ScopePassats: true,
		ScopeTots:    true,
	}
)

type Repository interface {
	ListEvents(ctx context.Context, tenantID, userID string, includeDrafts bool, filter ListEventsFilter) (ClubEventListResponse, error)
	GetEvent(ctx context.Context, tenantID, eventID, userID string, includeDraft bool) (ClubEventDetail, error)
	CreateEvent(ctx context.Context, tenantID, userID string, req CreateClubEventRequest) (ClubEventDetail, error)
	UpdateEvent(ctx context.Context, tenantID, eventID, userID string, req UpdateClubEventRequest) (ClubEventDetail, error)
	UpdateEventStatus(ctx context.Context, tenantID, eventID, userID, estat string) (ClubEventDetail, error)
	DeleteEvent(ctx context.Context, tenantID, eventID string) ([]string, error)
	UpdateEventCover(ctx context.Context, tenantID, eventID, url, key string) (*string, error)
	ClearEventCover(ctx context.Context, tenantID, eventID string) (*string, error)

	CreateModality(ctx context.Context, tenantID, eventID string, req CreateClubModalityRequest) (ClubEventModality, error)
	UpdateModality(ctx context.Context, tenantID, eventID, modalityID string, req UpdateClubModalityRequest) (ClubEventModality, error)
	ReorderModalities(ctx context.Context, tenantID, eventID string, modalityIDs []string) ([]ClubEventModality, error)
	DeleteModality(ctx context.Context, tenantID, eventID, modalityID string) (*string, error)
	UpdateModalityGPX(ctx context.Context, tenantID, eventID, modalityID, gpxURL, gpxKey, filename string, sizeBytes int64, track StoredGPXTrack) (*string, UploadModalityGPXResponse, error)
	ClearModalityGPX(ctx context.Context, tenantID, eventID, modalityID string) (*string, error)
	GetModalityGPXRecord(ctx context.Context, tenantID, eventID, modalityID string) (ModalityGPXRecord, error)

	ListRegistrations(ctx context.Context, tenantID, eventID string, includeDraft bool, modalityID string) (ClubRegistrationListResponse, error)
	RegisterUser(ctx context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error)
	UpdateMyRegistration(ctx context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error)
	CancelMyRegistration(ctx context.Context, tenantID, eventID, userID string) error
	CoachUpdateRegistration(ctx context.Context, tenantID, eventID, registrationID, modalityID string) (ClubParticipant, error)
	CoachRemoveRegistration(ctx context.Context, tenantID, eventID, registrationID string) error
}

type FileStorage interface {
	UploadClubCover(ctx context.Context, tenantID string, data []byte) (storage.UploadResult, error)
	UploadClubGpx(ctx context.Context, tenantID string, data []byte) (storage.UploadResult, error)
	ReadObject(ctx context.Context, key string) ([]byte, error)
	DeleteObject(ctx context.Context, key string) error
}

type Service struct {
	repo    Repository
	storage FileStorage
}

func NewService(repo Repository, storageSvc FileStorage) *Service {
	return &Service{
		repo:    repo,
		storage: storageSvc,
	}
}

func requireTenantMember(actor Actor) error {
	if actor.TenantID == "" {
		return ErrForbidden
	}
	if actor.Role != authctx.RoleCoach && actor.Role != authctx.RoleAthlete {
		return ErrForbidden
	}
	return nil
}

func requireCoach(actor Actor) error {
	if actor.TenantID == "" || actor.Role != authctx.RoleCoach {
		return ErrForbidden
	}
	return nil
}

func isValidUUID(id string) bool {
	_, err := uuid.Parse(strings.TrimSpace(id))
	return err == nil
}

func validateSafeHTTPURL(raw *string, field string, fields map[string]string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	if len(trimmed) > 1000 {
		fields[field] = "URL exceeds 1000 characters"
		return nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		fields[field] = "URL must start with http:// or https://"
		return nil
	}
	return &trimmed
}

func normalizeOptionalText(raw *string, maxLen int, field string, fields map[string]string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	if len([]rune(trimmed)) > maxLen {
		fields[field] = "text exceeds maximum length"
		return nil
	}
	return &trimmed
}

func validateModalityFields(nom, colorHex, nivell string, dist *float64, elev *int, enllac *string, ordre *int, prefix string, fields map[string]string) (string, string, *string) {
	trimmedNom := strings.TrimSpace(nom)
	if len([]rune(trimmedNom)) < 2 || len([]rune(trimmedNom)) > 120 {
		fields[prefix+"nom"] = "must be between 2 and 120 characters"
	}
	trimmedColor := strings.TrimSpace(colorHex)
	if !hexColorRegex.MatchString(trimmedColor) {
		fields[prefix+"color_hex"] = "must be a valid hex color (#RRGGBB)"
	}
	if !validLevels[nivell] {
		fields[prefix+"nivell"] = "invalid level"
	}
	if dist != nil && *dist < 0 {
		fields[prefix+"distancia_km"] = "must be >= 0"
	}
	if elev != nil && *elev < 0 {
		fields[prefix+"desnivell_positiu"] = "must be >= 0"
	}
	if ordre != nil && *ordre < 0 {
		fields[prefix+"ordre"] = "must be >= 0"
	}
	cleanURL := validateSafeHTTPURL(enllac, prefix+"enllac_extern", fields)
	return trimmedNom, trimmedColor, cleanURL
}

func (s *Service) ListEvents(ctx context.Context, actor Actor, filter ListEventsFilter) (ClubEventListResponse, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubEventListResponse{}, err
	}

	fields := make(map[string]string)
	filter.Search = strings.TrimSpace(filter.Search)
	if len([]rune(filter.Search)) > 100 {
		fields["search"] = "max 100 characters"
	}
	if filter.Tipus != "" && !validEventTypes[filter.Tipus] {
		fields["tipus"] = "invalid event type"
	}
	if filter.Estat != "" && !validEventStatuses[filter.Estat] {
		fields["estat"] = "invalid event status"
	}
	if filter.Esport != "" && !validSports[filter.Esport] {
		fields["esport"] = "invalid sport"
	}
	if filter.Scope == "" {
		filter.Scope = ScopePropers
	}
	if !validScopes[filter.Scope] {
		fields["scope"] = "invalid scope"
	}
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Page < 1 {
		fields["page"] = "must be >= 1"
	}
	if filter.PageSize == 0 {
		filter.PageSize = 20
	}
	if filter.PageSize != 10 && filter.PageSize != 20 && filter.PageSize != 50 {
		fields["page_size"] = "must be 10, 20, or 50"
	}
	if len(fields) > 0 {
		return ClubEventListResponse{}, &ValidationError{Message: "Invalid filter parameters", Fields: fields}
	}

	includeDrafts := actor.Role == authctx.RoleCoach
	if !includeDrafts && filter.Estat == EventStatusEsborrany {
		return ClubEventListResponse{
			Items:    []ClubEventSummary{},
			Total:    0,
			Page:     filter.Page,
			PageSize: filter.PageSize,
		}, nil
	}
	return s.repo.ListEvents(ctx, actor.TenantID, actor.UserID, includeDrafts, filter)
}

func (s *Service) GetEvent(ctx context.Context, actor Actor, eventID string) (ClubEventDetail, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubEventDetail{}, err
	}
	if !isValidUUID(eventID) {
		return ClubEventDetail{}, ErrNotFound
	}
	includeDraft := actor.Role == authctx.RoleCoach
	return s.repo.GetEvent(ctx, actor.TenantID, eventID, actor.UserID, includeDraft)
}

func (s *Service) CreateEvent(ctx context.Context, actor Actor, req CreateClubEventRequest) (ClubEventDetail, error) {
	if err := requireCoach(actor); err != nil {
		return ClubEventDetail{}, err
	}
	fields := make(map[string]string)
	if !validEventTypes[req.Tipus] {
		fields["tipus"] = "invalid event type"
	}
	req.Titol = strings.TrimSpace(req.Titol)
	if len([]rune(req.Titol)) < 2 || len([]rune(req.Titol)) > 200 {
		fields["titol"] = "must be between 2 and 200 characters"
	}
	if len([]rune(req.Descripcio)) > 10000 {
		fields["descripcio"] = "max 10000 characters"
	}
	if !validSports[req.Esport] {
		fields["esport"] = "invalid sport"
	}
	if req.DataHora.IsZero() {
		fields["data_hora"] = "required"
	}
	req.PuntTrobada = normalizeOptionalText(req.PuntTrobada, 250, "punt_trobada", fields)
	req.GoogleMapsURL = validateSafeHTTPURL(req.GoogleMapsURL, "google_maps_url", fields)
	if req.LimitPlaces != nil && *req.LimitPlaces < 1 {
		fields["limit_places"] = "must be >= 1"
	}
	if req.Estat == "" {
		req.Estat = EventStatusEsborrany
	}
	if !validEventStatuses[req.Estat] {
		fields["estat"] = "invalid event status"
	}
	if len(req.Modalities) > 20 {
		fields["modalities"] = "max 20 modalities"
	}
	for i := range req.Modalities {
		m := &req.Modalities[i]
		m.Nom, m.ColorHex, m.EnllacExtern = validateModalityFields(
			m.Nom, m.ColorHex, m.Nivell, m.DistanciaKm, m.DesnivellPositiu, m.EnllacExtern, m.Ordre,
			"modalities.", fields,
		)
	}
	if len(fields) > 0 {
		return ClubEventDetail{}, &ValidationError{Message: "Invalid event payload", Fields: fields}
	}
	if req.Estat == EventStatusOberta && len(req.Modalities) == 0 {
		return ClubEventDetail{}, ErrEventRequiresModality
	}

	return s.repo.CreateEvent(ctx, actor.TenantID, actor.UserID, req)
}

func (s *Service) UpdateEvent(ctx context.Context, actor Actor, eventID string, req UpdateClubEventRequest) (ClubEventDetail, error) {
	if err := requireCoach(actor); err != nil {
		return ClubEventDetail{}, err
	}
	if !isValidUUID(eventID) {
		return ClubEventDetail{}, ErrNotFound
	}
	fields := make(map[string]string)
	if !validEventTypes[req.Tipus] {
		fields["tipus"] = "invalid event type"
	}
	req.Titol = strings.TrimSpace(req.Titol)
	if len([]rune(req.Titol)) < 2 || len([]rune(req.Titol)) > 200 {
		fields["titol"] = "must be between 2 and 200 characters"
	}
	if len([]rune(req.Descripcio)) > 10000 {
		fields["descripcio"] = "max 10000 characters"
	}
	if !validSports[req.Esport] {
		fields["esport"] = "invalid sport"
	}
	if req.DataHora.IsZero() {
		fields["data_hora"] = "required"
	}
	req.PuntTrobada = normalizeOptionalText(req.PuntTrobada, 250, "punt_trobada", fields)
	req.GoogleMapsURL = validateSafeHTTPURL(req.GoogleMapsURL, "google_maps_url", fields)
	if req.LimitPlaces != nil && *req.LimitPlaces < 1 {
		fields["limit_places"] = "must be >= 1"
	}
	if !validEventStatuses[req.Estat] {
		fields["estat"] = "invalid event status"
	}
	if len(fields) > 0 {
		return ClubEventDetail{}, &ValidationError{Message: "Invalid event payload", Fields: fields}
	}
	return s.repo.UpdateEvent(ctx, actor.TenantID, eventID, actor.UserID, req)
}

func (s *Service) UpdateEventStatus(ctx context.Context, actor Actor, eventID, estat string) (ClubEventDetail, error) {
	if err := requireCoach(actor); err != nil {
		return ClubEventDetail{}, err
	}
	if !isValidUUID(eventID) {
		return ClubEventDetail{}, ErrNotFound
	}
	if !validEventStatuses[estat] {
		return ClubEventDetail{}, &ValidationError{Message: "Invalid status", Fields: map[string]string{"estat": "invalid event status"}}
	}
	return s.repo.UpdateEventStatus(ctx, actor.TenantID, eventID, actor.UserID, estat)
}

func (s *Service) DeleteEvent(ctx context.Context, actor Actor, eventID string, confirm bool) error {
	if err := requireCoach(actor); err != nil {
		return err
	}
	if !confirm {
		return &ValidationError{Message: "Confirmation required (confirm=true)", Fields: map[string]string{"confirm": "must be true"}}
	}
	if !isValidUUID(eventID) {
		return ErrNotFound
	}
	keys, err := s.repo.DeleteEvent(ctx, actor.TenantID, eventID)
	if err != nil {
		return err
	}
	for _, k := range keys {
		_ = s.storage.DeleteObject(ctx, k)
	}
	return nil
}

func (s *Service) UploadEventCover(ctx context.Context, actor Actor, eventID string, data []byte) (UploadClubEventCoverResponse, error) {
	if err := requireCoach(actor); err != nil {
		return UploadClubEventCoverResponse{}, err
	}
	if !isValidUUID(eventID) {
		return UploadClubEventCoverResponse{}, ErrNotFound
	}
	if _, err := s.repo.GetEvent(ctx, actor.TenantID, eventID, actor.UserID, true); err != nil {
		return UploadClubEventCoverResponse{}, err
	}

	res, err := s.storage.UploadClubCover(ctx, actor.TenantID, data)
	if err != nil {
		if errors.Is(err, storage.ErrFileTooLarge) {
			return UploadClubEventCoverResponse{}, ErrFileTooLarge
		}
		if errors.Is(err, storage.ErrInvalidImageType) {
			return UploadClubEventCoverResponse{}, ErrInvalidImageType
		}
		return UploadClubEventCoverResponse{}, err
	}

	prevKey, err := s.repo.UpdateEventCover(ctx, actor.TenantID, eventID, res.URL, res.Key)
	if err != nil {
		_ = s.storage.DeleteObject(ctx, res.Key)
		return UploadClubEventCoverResponse{}, err
	}
	if prevKey != nil && *prevKey != "" && *prevKey != res.Key {
		_ = s.storage.DeleteObject(ctx, *prevKey)
	}
	return UploadClubEventCoverResponse{PortadaURL: res.URL}, nil
}

func (s *Service) DeleteEventCover(ctx context.Context, actor Actor, eventID string) error {
	if err := requireCoach(actor); err != nil {
		return err
	}
	if !isValidUUID(eventID) {
		return ErrNotFound
	}
	prevKey, err := s.repo.ClearEventCover(ctx, actor.TenantID, eventID)
	if err != nil {
		return err
	}
	if prevKey != nil && *prevKey != "" {
		_ = s.storage.DeleteObject(ctx, *prevKey)
	}
	return nil
}

func (s *Service) CreateModality(ctx context.Context, actor Actor, eventID string, req CreateClubModalityRequest) (ClubEventModality, error) {
	if err := requireCoach(actor); err != nil {
		return ClubEventModality{}, err
	}
	if !isValidUUID(eventID) {
		return ClubEventModality{}, ErrNotFound
	}
	fields := make(map[string]string)
	req.Nom, req.ColorHex, req.EnllacExtern = validateModalityFields(
		req.Nom, req.ColorHex, req.Nivell, req.DistanciaKm, req.DesnivellPositiu, req.EnllacExtern, req.Ordre,
		"", fields,
	)
	if len(fields) > 0 {
		return ClubEventModality{}, &ValidationError{Message: "Invalid modality payload", Fields: fields}
	}
	return s.repo.CreateModality(ctx, actor.TenantID, eventID, req)
}

func (s *Service) UpdateModality(ctx context.Context, actor Actor, eventID, modalityID string, req UpdateClubModalityRequest) (ClubEventModality, error) {
	if err := requireCoach(actor); err != nil {
		return ClubEventModality{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ClubEventModality{}, ErrNotFound
	}
	fields := make(map[string]string)
	req.Nom, req.ColorHex, req.EnllacExtern = validateModalityFields(
		req.Nom, req.ColorHex, req.Nivell, req.DistanciaKm, req.DesnivellPositiu, req.EnllacExtern, req.Ordre,
		"", fields,
	)
	if len(fields) > 0 {
		return ClubEventModality{}, &ValidationError{Message: "Invalid modality payload", Fields: fields}
	}
	return s.repo.UpdateModality(ctx, actor.TenantID, eventID, modalityID, req)
}

func (s *Service) ReorderModalities(ctx context.Context, actor Actor, eventID string, req ReorderClubModalitiesRequest) (ClubModalityListResponse, error) {
	if err := requireCoach(actor); err != nil {
		return ClubModalityListResponse{}, err
	}
	if !isValidUUID(eventID) {
		return ClubModalityListResponse{}, ErrNotFound
	}
	if len(req.ModalityIDs) == 0 {
		return ClubModalityListResponse{}, &ValidationError{Message: "modality_ids required", Fields: map[string]string{"modality_ids": "at least 1 item required"}}
	}
	seen := make(map[string]bool, len(req.ModalityIDs))
	for _, id := range req.ModalityIDs {
		if !isValidUUID(id) || seen[id] {
			return ClubModalityListResponse{}, &ValidationError{Message: "invalid or duplicate modality_ids", Fields: map[string]string{"modality_ids": "must contain unique valid UUIDs"}}
		}
		seen[id] = true
	}
	items, err := s.repo.ReorderModalities(ctx, actor.TenantID, eventID, req.ModalityIDs)
	if err != nil {
		return ClubModalityListResponse{}, err
	}
	return ClubModalityListResponse{Items: items}, nil
}

func (s *Service) DeleteModality(ctx context.Context, actor Actor, eventID, modalityID string) error {
	if err := requireCoach(actor); err != nil {
		return err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ErrNotFound
	}
	gpxKey, err := s.repo.DeleteModality(ctx, actor.TenantID, eventID, modalityID)
	if err != nil {
		return err
	}
	if gpxKey != nil && *gpxKey != "" {
		_ = s.storage.DeleteObject(ctx, *gpxKey)
	}
	return nil
}

func (s *Service) UploadModalityGPX(ctx context.Context, actor Actor, eventID, modalityID, filename string, data []byte) (UploadModalityGPXResponse, error) {
	if err := requireCoach(actor); err != nil {
		return UploadModalityGPXResponse{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return UploadModalityGPXResponse{}, ErrNotFound
	}
	if _, err := s.repo.GetModalityGPXRecord(ctx, actor.TenantID, eventID, modalityID); err != nil {
		return UploadModalityGPXResponse{}, err
	}

	parsed, err := ParseAndValidateGPX(data, storage.MaxClubGpxSizeBytes)
	if err != nil {
		return UploadModalityGPXResponse{}, err
	}

	safeName := SanitizeGPXFilename(filename)
	uploaded, err := s.storage.UploadClubGpx(ctx, actor.TenantID, data)
	if err != nil {
		if errors.Is(err, storage.ErrFileTooLarge) {
			return UploadModalityGPXResponse{}, ErrFileTooLarge
		}
		if errors.Is(err, storage.ErrInvalidGPXType) {
			return UploadModalityGPXResponse{}, ErrInvalidGPX
		}
		return UploadModalityGPXResponse{}, err
	}

	prevKey, resp, err := s.repo.UpdateModalityGPX(
		ctx, actor.TenantID, eventID, modalityID,
		uploaded.URL, uploaded.Key, safeName, int64(len(data)), parsed.Track,
	)
	if err != nil {
		_ = s.storage.DeleteObject(ctx, uploaded.Key)
		return UploadModalityGPXResponse{}, err
	}
	if prevKey != nil && *prevKey != "" && *prevKey != uploaded.Key {
		_ = s.storage.DeleteObject(ctx, *prevKey)
	}
	return resp, nil
}

func (s *Service) DeleteModalityGPX(ctx context.Context, actor Actor, eventID, modalityID string) error {
	if err := requireCoach(actor); err != nil {
		return err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ErrNotFound
	}
	prevKey, err := s.repo.ClearModalityGPX(ctx, actor.TenantID, eventID, modalityID)
	if err != nil {
		return err
	}
	if prevKey != nil && *prevKey != "" {
		_ = s.storage.DeleteObject(ctx, *prevKey)
	}
	return nil
}

func (s *Service) GetModalityGPXTrack(ctx context.Context, actor Actor, eventID, modalityID string) (ClubModalityGpxTrackResponse, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubModalityGpxTrackResponse{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ClubModalityGpxTrackResponse{}, ErrNotFound
	}
	rec, err := s.repo.GetModalityGPXRecord(ctx, actor.TenantID, eventID, modalityID)
	if err != nil {
		return ClubModalityGpxTrackResponse{}, err
	}
	if actor.Role != authctx.RoleCoach && rec.EventStatus == EventStatusEsborrany {
		return ClubModalityGpxTrackResponse{}, ErrNotFound
	}
	if rec.Track == nil {
		return ClubModalityGpxTrackResponse{}, ErrNotFound
	}
	return ClubModalityGpxTrackResponse{
		ModalityID: rec.ModalityID,
		Nom:        rec.Nom,
		ColorHex:   rec.ColorHex,
		Summary:    rec.Track.Summary,
		Bounds:     rec.Track.Bounds,
		Points:     rec.Track.Points,
	}, nil
}

func (s *Service) DownloadModalityGPX(ctx context.Context, actor Actor, eventID, modalityID string) (string, []byte, error) {
	if err := requireTenantMember(actor); err != nil {
		return "", nil, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return "", nil, ErrNotFound
	}
	rec, err := s.repo.GetModalityGPXRecord(ctx, actor.TenantID, eventID, modalityID)
	if err != nil {
		return "", nil, err
	}
	if actor.Role != authctx.RoleCoach && rec.EventStatus == EventStatusEsborrany {
		return "", nil, ErrNotFound
	}
	if rec.GPXKey == nil || *rec.GPXKey == "" {
		return "", nil, ErrNotFound
	}
	data, err := s.storage.ReadObject(ctx, *rec.GPXKey)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotFound) {
			return "", nil, ErrNotFound
		}
		return "", nil, err
	}
	filename := "track.gpx"
	if rec.GPXFilename != nil && *rec.GPXFilename != "" {
		filename = SanitizeGPXFilename(*rec.GPXFilename)
	}
	return filename, data, nil
}

func (s *Service) ListRegistrations(ctx context.Context, actor Actor, eventID, modalityID string) (ClubRegistrationListResponse, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubRegistrationListResponse{}, err
	}
	if !isValidUUID(eventID) {
		return ClubRegistrationListResponse{}, ErrNotFound
	}
	if modalityID != "" && !isValidUUID(modalityID) {
		return ClubRegistrationListResponse{}, &ValidationError{Message: "Invalid modality_id", Fields: map[string]string{"modality_id": "invalid UUID"}}
	}
	includeDraft := actor.Role == authctx.RoleCoach
	return s.repo.ListRegistrations(ctx, actor.TenantID, eventID, includeDraft, modalityID)
}

func (s *Service) RegisterCurrentUser(ctx context.Context, actor Actor, eventID, modalityID string) (ClubParticipant, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubParticipant{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ClubParticipant{}, ErrNotFound
	}
	return s.repo.RegisterUser(ctx, actor.TenantID, eventID, actor.UserID, modalityID)
}

func (s *Service) UpdateCurrentUserRegistration(ctx context.Context, actor Actor, eventID, modalityID string) (ClubParticipant, error) {
	if err := requireTenantMember(actor); err != nil {
		return ClubParticipant{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(modalityID) {
		return ClubParticipant{}, ErrNotFound
	}
	return s.repo.UpdateMyRegistration(ctx, actor.TenantID, eventID, actor.UserID, modalityID)
}

func (s *Service) CancelCurrentUserRegistration(ctx context.Context, actor Actor, eventID string) error {
	if err := requireTenantMember(actor); err != nil {
		return err
	}
	if !isValidUUID(eventID) {
		return ErrNotFound
	}
	return s.repo.CancelMyRegistration(ctx, actor.TenantID, eventID, actor.UserID)
}

func (s *Service) CoachUpdateRegistration(ctx context.Context, actor Actor, eventID, registrationID, modalityID string) (ClubParticipant, error) {
	if err := requireCoach(actor); err != nil {
		return ClubParticipant{}, err
	}
	if !isValidUUID(eventID) || !isValidUUID(registrationID) || !isValidUUID(modalityID) {
		return ClubParticipant{}, ErrNotFound
	}
	return s.repo.CoachUpdateRegistration(ctx, actor.TenantID, eventID, registrationID, modalityID)
}

func (s *Service) CoachRemoveRegistration(ctx context.Context, actor Actor, eventID, registrationID string) error {
	if err := requireCoach(actor); err != nil {
		return err
	}
	if !isValidUUID(eventID) || !isValidUUID(registrationID) {
		return ErrNotFound
	}
	return s.repo.CoachRemoveRegistration(ctx, actor.TenantID, eventID, registrationID)
}
