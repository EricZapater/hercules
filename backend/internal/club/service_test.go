package club

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/storage"
)

type memStorage struct {
	mu    sync.Mutex
	files map[string][]byte
}

func newMemStorage() *memStorage {
	return &memStorage{files: make(map[string][]byte)}
}

func (m *memStorage) UploadClubCover(_ context.Context, tenantID string, data []byte) (storage.UploadResult, error) {
	if _, _, err := storage.DetectAndValidateImage(data, storage.MaxClubCoverSizeBytes); err != nil {
		return storage.UploadResult{}, err
	}
	key := "tenants/" + tenantID + "/club/covers/" + uuid.NewString() + ".png"
	m.mu.Lock()
	m.files[key] = append([]byte(nil), data...)
	m.mu.Unlock()
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

func (m *memStorage) UploadClubGpx(_ context.Context, tenantID string, data []byte) (storage.UploadResult, error) {
	if len(data) == 0 {
		return storage.UploadResult{}, storage.ErrInvalidGPXType
	}
	if len(data) > storage.MaxClubGpxSizeBytes {
		return storage.UploadResult{}, storage.ErrFileTooLarge
	}
	key := "tenants/" + tenantID + "/club/gpx/" + uuid.NewString() + ".gpx"
	m.mu.Lock()
	m.files[key] = append([]byte(nil), data...)
	m.mu.Unlock()
	return storage.UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

func (m *memStorage) ReadObject(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.files[key]
	if !ok {
		return nil, storage.ErrObjectNotFound
	}
	return append([]byte(nil), b...), nil
}

func (m *memStorage) DeleteObject(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.files, key)
	m.mu.Unlock()
	return nil
}

type fakeEvent struct {
	detail   ClubEventDetail
	tenantID string
	coverKey *string
}

type fakeModality struct {
	mod      ClubEventModality
	tenantID string
	gpxKey   *string
	track    *StoredGPXTrack
}

type fakeReg struct {
	p        ClubParticipant
	tenantID string
	eventID  string
}

type fakeRepo struct {
	mu     sync.Mutex
	events map[string]*fakeEvent
	mods   map[string]*fakeModality
	regs   map[string]*fakeReg
	users  map[string]struct{ nom, cognoms, role string }
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		events: make(map[string]*fakeEvent),
		mods:   make(map[string]*fakeModality),
		regs:   make(map[string]*fakeReg),
		users:  make(map[string]struct{ nom, cognoms, role string }),
	}
}

func (f *fakeRepo) ListEvents(_ context.Context, tenantID, userID string, includeDrafts bool, filter ListEventsFilter) (ClubEventListResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	items := make([]ClubEventSummary, 0)
	for _, ev := range f.events {
		if ev.tenantID != tenantID {
			continue
		}
		if !includeDrafts && ev.detail.Estat == EventStatusEsborrany {
			continue
		}
		if filter.Estat != "" && ev.detail.Estat != filter.Estat {
			continue
		}
		regCount := f.eventRegCountLocked(tenantID, ev.detail.ID)
		var myReg *MyClubRegistration
		for _, r := range f.regs {
			if r.tenantID == tenantID && r.eventID == ev.detail.ID && r.p.UserID == userID {
				myReg = &MyClubRegistration{
					ID:               r.p.ID,
					ModalityID:       r.p.ModalityID,
					ModalityNom:      r.p.ModalityNom,
					ModalityColorHex: r.p.ModalityColorHex,
					CreatedAt:        r.p.CreatedAt,
				}
			}
		}
		items = append(items, ClubEventSummary{
			ID:                 ev.detail.ID,
			Tipus:              ev.detail.Tipus,
			Titol:              ev.detail.Titol,
			Esport:             ev.detail.Esport,
			DataHora:           ev.detail.DataHora,
			PuntTrobada:        ev.detail.PuntTrobada,
			LimitPlaces:        ev.detail.LimitPlaces,
			PortadaURL:         ev.detail.PortadaURL,
			Estat:              ev.detail.Estat,
			Modalities:         []ClubModalitySummary{},
			RegistrationsCount: regCount,
			SpotsRemaining:     computeSpotsRemaining(ev.detail.LimitPlaces, regCount),
			MyRegistration:     myReg,
		})
	}
	return ClubEventListResponse{Items: items, Total: len(items), Page: filter.Page, PageSize: filter.PageSize}, nil
}

func (f *fakeRepo) eventRegCountLocked(tenantID, eventID string) int {
	n := 0
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID {
			n++
		}
	}
	return n
}

func (f *fakeRepo) modRegCountLocked(tenantID, modID string) int {
	n := 0
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.p.ModalityID == modID {
			n++
		}
	}
	return n
}

func (f *fakeRepo) eventModsLocked(tenantID, eventID string) []ClubEventModality {
	out := make([]ClubEventModality, 0)
	for _, m := range f.mods {
		if m.tenantID == tenantID && m.mod.EventID == eventID {
			cp := m.mod
			cp.RegistrationsCount = f.modRegCountLocked(tenantID, m.mod.ID)
			out = append(out, cp)
		}
	}
	return out
}

func (f *fakeRepo) GetEvent(_ context.Context, tenantID, eventID, userID string, includeDraft bool) (ClubEventDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubEventDetail{}, ErrNotFound
	}
	if !includeDraft && ev.detail.Estat == EventStatusEsborrany {
		return ClubEventDetail{}, ErrNotFound
	}
	d := ev.detail
	d.Modalities = f.eventModsLocked(tenantID, eventID)
	d.RegistrationsCount = f.eventRegCountLocked(tenantID, eventID)
	d.SpotsRemaining = computeSpotsRemaining(d.LimitPlaces, d.RegistrationsCount)
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID && r.p.UserID == userID {
			d.MyRegistration = &MyClubRegistration{
				ID:               r.p.ID,
				ModalityID:       r.p.ModalityID,
				ModalityNom:      r.p.ModalityNom,
				ModalityColorHex: r.p.ModalityColorHex,
				CreatedAt:        r.p.CreatedAt,
			}
		}
	}
	return d, nil
}

func (f *fakeRepo) CreateEvent(_ context.Context, tenantID, userID string, req CreateClubEventRequest) (ClubEventDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := uuid.NewString()
	now := time.Now().UTC()
	ev := &fakeEvent{
		tenantID: tenantID,
		detail: ClubEventDetail{
			ID:            id,
			Tipus:         req.Tipus,
			Titol:         req.Titol,
			Descripcio:    req.Descripcio,
			Esport:        req.Esport,
			DataHora:      req.DataHora,
			PuntTrobada:   req.PuntTrobada,
			GoogleMapsURL: req.GoogleMapsURL,
			LimitPlaces:   req.LimitPlaces,
			Estat:         req.Estat,
			Modalities:    []ClubEventModality{},
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}
	f.events[id] = ev
	for i, m := range req.Modalities {
		mid := uuid.NewString()
		ordre := i
		if m.Ordre != nil {
			ordre = *m.Ordre
		}
		f.mods[mid] = &fakeModality{
			tenantID: tenantID,
			mod: ClubEventModality{
				ID:               mid,
				EventID:          id,
				Nom:              m.Nom,
				ColorHex:         m.ColorHex,
				DistanciaKm:      m.DistanciaKm,
				DesnivellPositiu: m.DesnivellPositiu,
				Nivell:           m.Nivell,
				EnllacExtern:     m.EnllacExtern,
				Ordre:            ordre,
				CreatedAt:        now,
				UpdatedAt:        now,
			},
		}
	}
	_ = userID
	d := ev.detail
	d.Modalities = f.eventModsLocked(tenantID, id)
	return d, nil
}

func (f *fakeRepo) UpdateEvent(_ context.Context, tenantID, eventID, _ string, req UpdateClubEventRequest) (ClubEventDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubEventDetail{}, ErrNotFound
	}
	if req.Estat == EventStatusOberta && len(f.eventModsLocked(tenantID, eventID)) == 0 {
		return ClubEventDetail{}, ErrEventRequiresModality
	}
	if req.LimitPlaces != nil && *req.LimitPlaces < f.eventRegCountLocked(tenantID, eventID) {
		return ClubEventDetail{}, ErrLimitBelowRegistrations
	}
	ev.detail.Tipus = req.Tipus
	ev.detail.Titol = req.Titol
	ev.detail.Descripcio = req.Descripcio
	ev.detail.Esport = req.Esport
	ev.detail.DataHora = req.DataHora
	ev.detail.PuntTrobada = req.PuntTrobada
	ev.detail.GoogleMapsURL = req.GoogleMapsURL
	ev.detail.LimitPlaces = req.LimitPlaces
	ev.detail.Estat = req.Estat
	d := ev.detail
	d.Modalities = f.eventModsLocked(tenantID, eventID)
	d.RegistrationsCount = f.eventRegCountLocked(tenantID, eventID)
	d.SpotsRemaining = computeSpotsRemaining(d.LimitPlaces, d.RegistrationsCount)
	return d, nil
}

func (f *fakeRepo) UpdateEventStatus(_ context.Context, tenantID, eventID, _ string, estat string) (ClubEventDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubEventDetail{}, ErrNotFound
	}
	if estat == EventStatusOberta && len(f.eventModsLocked(tenantID, eventID)) == 0 {
		return ClubEventDetail{}, ErrEventRequiresModality
	}
	ev.detail.Estat = estat
	d := ev.detail
	d.Modalities = f.eventModsLocked(tenantID, eventID)
	return d, nil
}

func (f *fakeRepo) DeleteEvent(_ context.Context, tenantID, eventID string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return nil, ErrNotFound
	}
	if f.eventRegCountLocked(tenantID, eventID) > 0 {
		return nil, ErrEventHasRegistrations
	}
	keys := make([]string, 0)
	if ev.coverKey != nil {
		keys = append(keys, *ev.coverKey)
	}
	for mid, m := range f.mods {
		if m.tenantID == tenantID && m.mod.EventID == eventID {
			if m.gpxKey != nil {
				keys = append(keys, *m.gpxKey)
			}
			delete(f.mods, mid)
		}
	}
	delete(f.events, eventID)
	return keys, nil
}

func (f *fakeRepo) UpdateEventCover(_ context.Context, tenantID, eventID, url, key string) (*string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return nil, ErrNotFound
	}
	prev := ev.coverKey
	k := key
	ev.coverKey = &k
	ev.detail.PortadaURL = &url
	return prev, nil
}

func (f *fakeRepo) ClearEventCover(_ context.Context, tenantID, eventID string) (*string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return nil, ErrNotFound
	}
	prev := ev.coverKey
	ev.coverKey = nil
	ev.detail.PortadaURL = nil
	return prev, nil
}

func (f *fakeRepo) CreateModality(_ context.Context, tenantID, eventID string, req CreateClubModalityRequest) (ClubEventModality, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubEventModality{}, ErrNotFound
	}
	mid := uuid.NewString()
	now := time.Now().UTC()
	m := ClubEventModality{
		ID:               mid,
		EventID:          eventID,
		Nom:              req.Nom,
		ColorHex:         req.ColorHex,
		DistanciaKm:      req.DistanciaKm,
		DesnivellPositiu: req.DesnivellPositiu,
		Nivell:           req.Nivell,
		EnllacExtern:     req.EnllacExtern,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	f.mods[mid] = &fakeModality{tenantID: tenantID, mod: m}
	return m, nil
}

func (f *fakeRepo) UpdateModality(_ context.Context, tenantID, eventID, modalityID string, req UpdateClubModalityRequest) (ClubEventModality, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return ClubEventModality{}, ErrNotFound
	}
	m.mod.Nom = req.Nom
	m.mod.ColorHex = req.ColorHex
	m.mod.DistanciaKm = req.DistanciaKm
	m.mod.DesnivellPositiu = req.DesnivellPositiu
	m.mod.Nivell = req.Nivell
	m.mod.EnllacExtern = req.EnllacExtern
	return m.mod, nil
}

func (f *fakeRepo) ReorderModalities(_ context.Context, tenantID, eventID string, modalityIDs []string) ([]ClubEventModality, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return nil, ErrNotFound
	}
	for i, mid := range modalityIDs {
		m, ok := f.mods[mid]
		if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
			return nil, ErrNotFound
		}
		m.mod.Ordre = i
	}
	return f.eventModsLocked(tenantID, eventID), nil
}

func (f *fakeRepo) DeleteModality(_ context.Context, tenantID, eventID, modalityID string) (*string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return nil, ErrNotFound
	}
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return nil, ErrNotFound
	}
	if f.modRegCountLocked(tenantID, modalityID) > 0 {
		return nil, ErrModalityHasRegistrations
	}
	if ev.detail.Estat == EventStatusOberta && len(f.eventModsLocked(tenantID, eventID)) <= 1 {
		return nil, ErrEventRequiresModality
	}
	prev := m.gpxKey
	delete(f.mods, modalityID)
	return prev, nil
}

func (f *fakeRepo) UpdateModalityGPX(_ context.Context, tenantID, eventID, modalityID, gpxURL, gpxKey, filename string, sizeBytes int64, track StoredGPXTrack) (*string, UploadModalityGPXResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return nil, UploadModalityGPXResponse{}, ErrNotFound
	}
	prev := m.gpxKey
	k := gpxKey
	fn := filename
	sz := sizeBytes
	u := gpxURL
	m.gpxKey = &k
	tr := track
	m.track = &tr
	m.mod.GPXURL = &u
	m.mod.GPXFilename = &fn
	m.mod.GPXSizeBytes = &sz
	m.mod.HasGPX = true
	m.mod.HasElevation = track.Summary.HasElevation

	autoDist := false
	if m.mod.DistanciaKm == nil {
		d := track.Summary.DistanceKm
		m.mod.DistanciaKm = &d
		autoDist = true
	}
	autoElev := false
	if m.mod.DesnivellPositiu == nil && track.Summary.ElevationGainM != nil {
		g := *track.Summary.ElevationGainM
		m.mod.DesnivellPositiu = &g
		autoElev = true
	}
	return prev, UploadModalityGPXResponse{
		Modality:                m.mod,
		AutoFilledDistance:      autoDist,
		AutoFilledElevationGain: autoElev,
	}, nil
}

func (f *fakeRepo) ClearModalityGPX(_ context.Context, tenantID, eventID, modalityID string) (*string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return nil, ErrNotFound
	}
	prev := m.gpxKey
	m.gpxKey = nil
	m.track = nil
	m.mod.HasGPX = false
	m.mod.HasElevation = false
	m.mod.GPXURL = nil
	m.mod.GPXFilename = nil
	m.mod.GPXSizeBytes = nil
	return prev, nil
}

func (f *fakeRepo) GetModalityGPXRecord(_ context.Context, tenantID, eventID, modalityID string) (ModalityGPXRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ModalityGPXRecord{}, ErrNotFound
	}
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return ModalityGPXRecord{}, ErrNotFound
	}
	return ModalityGPXRecord{
		EventStatus: ev.detail.Estat,
		ModalityID:  m.mod.ID,
		Nom:         m.mod.Nom,
		ColorHex:    m.mod.ColorHex,
		GPXKey:      m.gpxKey,
		GPXFilename: m.mod.GPXFilename,
		Track:       m.track,
	}, nil
}

func (f *fakeRepo) ListRegistrations(_ context.Context, tenantID, eventID string, includeDraft bool, modalityID string) (ClubRegistrationListResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubRegistrationListResponse{}, ErrNotFound
	}
	if !includeDraft && ev.detail.Estat == EventStatusEsborrany {
		return ClubRegistrationListResponse{}, ErrNotFound
	}
	total := 0
	items := make([]ClubParticipant, 0)
	byMod := make([]ClubModalityRegistrationCount, 0)
	for _, m := range f.mods {
		if m.tenantID == tenantID && m.mod.EventID == eventID {
			cnt := f.modRegCountLocked(tenantID, m.mod.ID)
			total += cnt
			byMod = append(byMod, ClubModalityRegistrationCount{
				ModalityID:       m.mod.ID,
				ModalityNom:      m.mod.Nom,
				ModalityColorHex: m.mod.ColorHex,
				Count:            cnt,
			})
		}
	}
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID {
			if modalityID != "" && r.p.ModalityID != modalityID {
				continue
			}
			items = append(items, r.p)
		}
	}
	return ClubRegistrationListResponse{
		Total:          total,
		LimitPlaces:    ev.detail.LimitPlaces,
		SpotsRemaining: computeSpotsRemaining(ev.detail.LimitPlaces, total),
		ByModality:     byMod,
		Items:          items,
	}, nil
}

func (f *fakeRepo) RegisterUser(_ context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubParticipant{}, ErrNotFound
	}
	if ev.detail.Estat != EventStatusOberta {
		return ClubParticipant{}, ErrEventNotOpen
	}
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return ClubParticipant{}, ErrNotFound
	}
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID && r.p.UserID == userID {
			return ClubParticipant{}, ErrAlreadyRegistered
		}
	}
	if ev.detail.LimitPlaces != nil && f.eventRegCountLocked(tenantID, eventID) >= *ev.detail.LimitPlaces {
		return ClubParticipant{}, ErrEventFull
	}
	u := f.users[userID]
	id := uuid.NewString()
	p := ClubParticipant{
		ID:               id,
		UserID:           userID,
		Nom:              u.nom,
		Cognoms:          u.cognoms,
		Role:             u.role,
		ModalityID:       modalityID,
		ModalityNom:      m.mod.Nom,
		ModalityColorHex: m.mod.ColorHex,
		CreatedAt:        time.Now().UTC(),
	}
	f.regs[id] = &fakeReg{p: p, tenantID: tenantID, eventID: eventID}
	return p, nil
}

func (f *fakeRepo) UpdateMyRegistration(_ context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ClubParticipant{}, ErrNotFound
	}
	if ev.detail.Estat != EventStatusOberta {
		return ClubParticipant{}, ErrEventNotOpen
	}
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return ClubParticipant{}, ErrNotFound
	}
	for _, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID && r.p.UserID == userID {
			r.p.ModalityID = modalityID
			r.p.ModalityNom = m.mod.Nom
			r.p.ModalityColorHex = m.mod.ColorHex
			return r.p, nil
		}
	}
	return ClubParticipant{}, ErrNotFound
}

func (f *fakeRepo) CancelMyRegistration(_ context.Context, tenantID, eventID, userID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	ev, ok := f.events[eventID]
	if !ok || ev.tenantID != tenantID {
		return ErrNotFound
	}
	if ev.detail.Estat != EventStatusOberta {
		return ErrEventNotOpen
	}
	for id, r := range f.regs {
		if r.tenantID == tenantID && r.eventID == eventID && r.p.UserID == userID {
			delete(f.regs, id)
			return nil
		}
	}
	return ErrNotFound
}

func (f *fakeRepo) CoachUpdateRegistration(_ context.Context, tenantID, eventID, registrationID, modalityID string) (ClubParticipant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.mods[modalityID]
	if !ok || m.tenantID != tenantID || m.mod.EventID != eventID {
		return ClubParticipant{}, ErrNotFound
	}
	r, ok := f.regs[registrationID]
	if !ok || r.tenantID != tenantID || r.eventID != eventID {
		return ClubParticipant{}, ErrNotFound
	}
	r.p.ModalityID = modalityID
	r.p.ModalityNom = m.mod.Nom
	r.p.ModalityColorHex = m.mod.ColorHex
	return r.p, nil
}

func (f *fakeRepo) CoachRemoveRegistration(_ context.Context, tenantID, eventID, registrationID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.regs[registrationID]
	if !ok || r.tenantID != tenantID || r.eventID != eventID {
		return ErrNotFound
	}
	delete(f.regs, registrationID)
	return nil
}

func makePNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestClubServiceFullLifecycleRBACAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newMemStorage()
	svc := NewService(repo, store)

	t1 := uuid.NewString()
	t2 := uuid.NewString()
	coachID := uuid.NewString()
	ath1ID := uuid.NewString()
	ath2ID := uuid.NewString()
	otherCoachID := uuid.NewString()

	repo.users[coachID] = struct{ nom, cognoms, role string }{"Marta", "Puig", "coach"}
	repo.users[ath1ID] = struct{ nom, cognoms, role string }{"Arnau", "Serra", "athlete"}
	repo.users[ath2ID] = struct{ nom, cognoms, role string }{"Laia", "Vila", "athlete"}

	coach := Actor{UserID: coachID, TenantID: t1, Role: authctx.RoleCoach}
	ath1 := Actor{UserID: ath1ID, TenantID: t1, Role: authctx.RoleAthlete}
	ath2 := Actor{UserID: ath2ID, TenantID: t1, Role: authctx.RoleAthlete}
	otherCoach := Actor{UserID: otherCoachID, TenantID: t2, Role: authctx.RoleCoach}
	platAdmin := Actor{UserID: uuid.NewString(), TenantID: "", Role: authctx.RolePlatformAdmin}

	// platform_admin bloquejat
	if _, err := svc.ListEvents(ctx, platAdmin, ListEventsFilter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for platform_admin, got %v", err)
	}

	// Intent obrir sense modalitats -> ErrEventRequiresModality
	limit1 := 1
	if _, err := svc.CreateEvent(ctx, coach, CreateClubEventRequest{
		Tipus:    EventTypeSortida,
		Titol:    "Sense modalitats",
		Esport:   SportTrail,
		DataHora: time.Now().Add(48 * time.Hour),
		Estat:    EventStatusOberta,
	}); !errors.Is(err, ErrEventRequiresModality) {
		t.Fatalf("expected ErrEventRequiresModality, got %v", err)
	}

	// Validació URL segura
	badURL := "javascript:alert(1)"
	if _, err := svc.CreateEvent(ctx, coach, CreateClubEventRequest{
		Tipus:         EventTypeSortida,
		Titol:         "Bad URL",
		Esport:        SportTrail,
		DataHora:      time.Now().Add(48 * time.Hour),
		GoogleMapsURL: &badURL,
	}); err == nil {
		t.Fatal("expected validation error for javascript: URL")
	}

	// Crea esdeveniment en esborrany amb 2 modalitats
	ev, err := svc.CreateEvent(ctx, coach, CreateClubEventRequest{
		Tipus:       EventTypeSortida,
		Titol:       "Serra de Busa",
		Esport:      SportTrail,
		DataHora:    time.Now().Add(48 * time.Hour),
		LimitPlaces: &limit1,
		Estat:       EventStatusEsborrany,
		Modalities: []CreateClubModalityRequest{
			{Nom: "Curta 14K", ColorHex: "#0d9488", Nivell: LevelIntermedi},
			{Nom: "Llarga 24K", ColorHex: "#1d4ed8", Nivell: LevelAvancat},
		},
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	// Athlete NO veu esborrany (404) i coach cross-tenant NO veu (404)
	if _, err := svc.GetEvent(ctx, ath1, ev.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected 404 for athlete on draft, got %v", err)
	}
	if _, err := svc.GetEvent(ctx, otherCoach, ev.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected 404 for cross-tenant coach, got %v", err)
	}
	// Athlete NO pot crear ni modificar
	if _, err := svc.UpdateEventStatus(ctx, ath1, ev.ID, EventStatusOberta); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected 403 for athlete status update, got %v", err)
	}

	// Upload portada i GPX (auto-omplert Q3-A)
	if _, err := svc.UploadEventCover(ctx, coach, ev.ID, makePNG(t)); err != nil {
		t.Fatalf("upload cover: %v", err)
	}
	mod1ID := ev.Modalities[0].ID
	mod2ID := ev.Modalities[1].ID
	gpxBytes := []byte(`<?xml version="1.0"?><gpx version="1.1"><trk><trkseg><trkpt lat="42.10" lon="1.60"><ele>1000</ele></trkpt><trkpt lat="42.11" lon="1.61"><ele>1250</ele></trkpt></trkseg></trk></gpx>`)
	gpxResp, err := svc.UploadModalityGPX(ctx, coach, ev.ID, mod1ID, "busa.gpx", gpxBytes)
	if err != nil {
		t.Fatalf("upload gpx: %v", err)
	}
	if !gpxResp.AutoFilledDistance || !gpxResp.AutoFilledElevationGain {
		t.Fatalf("expected auto-filled distance and elevation gain, got %+v", gpxResp)
	}

	// Inscripció fora d'oberta -> ErrEventNotOpen
	if _, err := svc.RegisterCurrentUser(ctx, ath1, ev.ID, mod1ID); !errors.Is(err, ErrEventNotOpen) {
		t.Fatalf("expected ErrEventNotOpen on draft, got %v", err)
	}

	// Passar a oberta
	ev, err = svc.UpdateEventStatus(ctx, coach, ev.ID, EventStatusOberta)
	if err != nil {
		t.Fatalf("open event: %v", err)
	}

	// Concurrència atòmica sobre limit_places = 1
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, a := range []Actor{ath1, ath2} {
		wg.Add(1)
		go func(act Actor) {
			defer wg.Done()
			_, err := svc.RegisterCurrentUser(ctx, act, ev.ID, mod1ID)
			results <- err
		}(a)
	}
	wg.Wait()
	close(results)

	okCount, fullCount := 0, 0
	for rErr := range results {
		switch {
		case rErr == nil:
			okCount++
		case errors.Is(rErr, ErrEventFull):
			fullCount++
		default:
			t.Fatalf("unexpected concurrent registration error: %v", rErr)
		}
	}
	if okCount != 1 || fullCount != 1 {
		t.Fatalf("expected 1 success and 1 EVENT_FULL, got ok=%d full=%d", okCount, fullCount)
	}

	// Bloqueig d'esborrat d'esdeveniment i modalitat amb inscripcions
	if err := svc.DeleteEvent(ctx, coach, ev.ID, true); !errors.Is(err, ErrEventHasRegistrations) {
		t.Fatalf("expected ErrEventHasRegistrations, got %v", err)
	}
	if err := svc.DeleteModality(ctx, coach, ev.ID, mod1ID); !errors.Is(err, ErrModalityHasRegistrations) {
		t.Fatalf("expected ErrModalityHasRegistrations, got %v", err)
	}

	// Esborrar modalitat buida OK, després intentar esborrar l'última d'un event obert -> ErrEventRequiresModality
	if err := svc.DeleteModality(ctx, coach, ev.ID, mod2ID); err != nil {
		t.Fatalf("delete empty modality: %v", err)
	}

	// Retirar inscripció via coach i comprovar esborrat d'última modalitat
	regs, err := svc.ListRegistrations(ctx, ath1, ev.ID, "")
	if err != nil || regs.Total != 1 {
		t.Fatalf("expected 1 registration, got total=%d err=%v", regs.Total, err)
	}
	if err := svc.CoachRemoveRegistration(ctx, coach, ev.ID, regs.Items[0].ID); err != nil {
		t.Fatalf("coach remove registration: %v", err)
	}
	if err := svc.DeleteModality(ctx, coach, ev.ID, mod1ID); !errors.Is(err, ErrEventRequiresModality) {
		t.Fatalf("expected ErrEventRequiresModality for last modality of open event, got %v", err)
	}

	// Confirm=false rebutjat
	if err := svc.DeleteEvent(ctx, coach, ev.ID, false); err == nil {
		t.Fatal("expected validation error when confirm=false")
	}
	// Esborrat definitiu amb 0 inscripcions OK
	if err := svc.DeleteEvent(ctx, coach, ev.ID, true); err != nil {
		t.Fatalf("delete event: %v", err)
	}
}
