package availability

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
)

type sentMail struct {
	kind      string
	to        string
	name      string
	lang      string
	weekStart string
	url       string
}

type fakeAvailabilityNotifier struct {
	mu   sync.Mutex
	sent []sentMail
}

func (n *fakeAvailabilityNotifier) SendAvailabilityManaged(to, name, lang, weekStart, calendarURL string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.sent = append(n.sent, sentMail{kind: "managed", to: to, name: name, lang: lang, weekStart: weekStart, url: calendarURL})
}

func (n *fakeAvailabilityNotifier) SendAvailabilityReminder(to, name, lang, weekStart, calendarURL string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.sent = append(n.sent, sentMail{kind: "reminder", to: to, name: name, lang: lang, weekStart: weekStart, url: calendarURL})
}

type fakeAthleteLookup struct {
	mu       sync.Mutex
	athletes map[string]athlete.Ref // id -> Ref
}

func newFakeAthleteLookup() *fakeAthleteLookup {
	return &fakeAthleteLookup{athletes: map[string]athlete.Ref{}}
}

func (f *fakeAthleteLookup) add(ref athlete.Ref) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.athletes[ref.ID] = ref
}

func (f *fakeAthleteLookup) GetScopedRef(_ context.Context, actor authctx.AuthUser, athleteID string) (athlete.Ref, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if actor.TenantID == nil {
		return athlete.Ref{}, athlete.ErrForbidden
	}
	ref, ok := f.athletes[athleteID]
	if !ok || ref.TenantID != *actor.TenantID {
		return athlete.Ref{}, athlete.ErrNotFound
	}
	if actor.Role == authctx.RoleCoach && !actor.IsTenantAdmin && ref.CoachID != actor.ID {
		return athlete.Ref{}, athlete.ErrForbidden
	}
	return ref, nil
}

func (f *fakeAthleteLookup) GetRefByUserID(_ context.Context, tenantID, userID string) (athlete.Ref, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ref := range f.athletes {
		if ref.TenantID == tenantID && ref.UserID == userID {
			return ref, nil
		}
	}
	return athlete.Ref{}, athlete.ErrNotFound
}

type memAW struct {
	estat          string
	notes          *string
	gestionada     bool
	gestionadaBy   string
	gestionadaAt   *time.Time
	absent         bool
	lastReminderAt *time.Time
	entries        []Entry
}

type memTemplate struct {
	id        string
	tenantID  string
	athleteID string
	nom       string
	entries   []Entry
	createdAt time.Time
}

type memAvailabilityRepo struct {
	mu           sync.Mutex
	activeTenant map[string]bool
	coachNames   map[string]string
	athletes     *fakeAthleteLookup
	activities   map[string]map[string]Activity // tenantID -> id -> Activity
	crons        map[string]CronConfig
	weeks        map[string]Week // id -> Week (with internal tenant map)
	weekTenant   map[string]string
	aws          map[string]*memAW // weekID+":"+athleteID -> memAW
	templates    map[string]memTemplate
	now          func() time.Time
}

func newMemAvailabilityRepo(athletes *fakeAthleteLookup, activeTenants map[string]bool, coachNames map[string]string, nowFn func() time.Time) *memAvailabilityRepo {
	return &memAvailabilityRepo{
		activeTenant: activeTenants,
		coachNames:   coachNames,
		athletes:     athletes,
		activities:   map[string]map[string]Activity{},
		crons:        map[string]CronConfig{},
		weeks:        map[string]Week{},
		weekTenant:   map[string]string{},
		aws:          map[string]*memAW{},
		templates:    map[string]memTemplate{},
		now:          nowFn,
	}
}

func awKey(weekID, athleteID string) string { return weekID + ":" + athleteID }

func (r *memAvailabilityRepo) effectiveStatusLocked(aw *memAW) string {
	if aw == nil {
		return AthleteEmpty
	}
	if aw.estat == AthleteCompleted {
		return AthleteCompleted
	}
	if len(aw.entries) > 0 || (aw.notes != nil && *aw.notes != "") {
		return AthleteDraft
	}
	return AthleteEmpty
}

func (r *memAvailabilityRepo) ListActivities(_ context.Context, tenantID string, activa *bool) ([]Activity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Activity{}
	for _, a := range r.activities[tenantID] {
		if activa != nil && a.Activa != *activa {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ordre != out[j].Ordre {
			return out[i].Ordre < out[j].Ordre
		}
		return out[i].Nom < out[j].Nom
	})
	return out, nil
}

func (r *memAvailabilityRepo) GetActivity(_ context.Context, tenantID, id string) (Activity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.activities[tenantID][id]
	if !ok {
		return Activity{}, ErrNotFound
	}
	return a, nil
}

func (r *memAvailabilityRepo) CreateActivity(_ context.Context, tenantID string, in ActivityInput) (Activity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.activities[tenantID] == nil {
		r.activities[tenantID] = map[string]Activity{}
	}
	maxOrd := -1
	for _, existing := range r.activities[tenantID] {
		if existing.Activa && strings.EqualFold(existing.Nom, in.Nom) {
			return Activity{}, ErrNameTaken
		}
		if existing.Ordre > maxOrd {
			maxOrd = existing.Ordre
		}
	}
	a := Activity{
		ID:     uuid.NewString(),
		Nom:    in.Nom,
		Icona:  in.Icona,
		Color:  in.Color,
		Ordre:  maxOrd + 1,
		Activa: true,
	}
	r.activities[tenantID][a.ID] = a
	return a, nil
}

func (r *memAvailabilityRepo) UpdateActivity(_ context.Context, tenantID, id string, u ActivityUpdate) (Activity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.activities[tenantID][id]
	if !ok {
		return Activity{}, ErrNotFound
	}
	if u.Nom != nil {
		if a.Activa {
			for otherID, existing := range r.activities[tenantID] {
				if otherID != id && existing.Activa && strings.EqualFold(existing.Nom, *u.Nom) {
					return Activity{}, ErrNameTaken
				}
			}
		}
		a.Nom = *u.Nom
	}
	if u.Icona.Set {
		a.Icona = u.Icona.Value
	}
	if u.Color != nil {
		a.Color = *u.Color
	}
	r.activities[tenantID][id] = a
	return a, nil
}

func (r *memAvailabilityRepo) SetActivityActive(_ context.Context, tenantID, id string, activa bool) (Activity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.activities[tenantID][id]
	if !ok {
		return Activity{}, ErrNotFound
	}
	if activa {
		for otherID, existing := range r.activities[tenantID] {
			if otherID != id && existing.Activa && strings.EqualFold(existing.Nom, a.Nom) {
				return Activity{}, ErrNameTaken
			}
		}
	}
	a.Activa = activa
	r.activities[tenantID][id] = a
	return a, nil
}

func (r *memAvailabilityRepo) ReorderActivities(_ context.Context, tenantID string, ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, id := range ids {
		a, ok := r.activities[tenantID][id]
		if !ok {
			return ErrNotFound
		}
		a.Ordre = i
		r.activities[tenantID][id] = a
	}
	return nil
}

func (r *memAvailabilityRepo) GetCronConfig(_ context.Context, tenantID string) (CronConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.crons[tenantID]; ok {
		return c, nil
	}
	return CronConfig{Activat: false, DiaSetmana: 4, Hora: "18:00", Timezone: "Europe/Madrid"}, nil
}

func (r *memAvailabilityRepo) UpsertCronConfig(_ context.Context, tenantID string, in CronConfigInput) (CronConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := CronConfig{Activat: in.Activat, DiaSetmana: in.DiaSetmana, Hora: in.Hora, Timezone: "Europe/Madrid"}
	r.crons[tenantID] = c
	return c, nil
}

func (r *memAvailabilityRepo) OpenDueWeeks(_ context.Context, nextMonday string, dow int, hhmm string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	opened := 0
	for tenantID, c := range r.crons {
		if !c.Activat || !r.activeTenant[tenantID] {
			continue
		}
		if c.DiaSetmana > dow || (c.DiaSetmana == dow && c.Hora > hhmm) {
			continue
		}
		exists := false
		for wID, w := range r.weeks {
			if r.weekTenant[wID] == tenantID && w.WeekStart == nextMonday {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		w := Week{ID: uuid.NewString(), WeekStart: nextMonday, Estat: WeekOpen, CreatedAt: r.now()}
		r.weeks[w.ID] = w
		r.weekTenant[w.ID] = tenantID
		opened++
	}
	return opened, nil
}

func (r *memAvailabilityRepo) weekCountsLocked(tenantID, weekID string, coachScope *string) (total, completed int) {
	r.athletes.mu.Lock()
	defer r.athletes.mu.Unlock()
	for _, ref := range r.athletes.athletes {
		if ref.TenantID != tenantID || !ref.Actiu {
			continue
		}
		if coachScope != nil && ref.CoachID != *coachScope {
			continue
		}
		total++
		if aw := r.aws[awKey(weekID, ref.ID)]; aw != nil && aw.estat == AthleteCompleted {
			completed++
		}
	}
	return total, completed
}

func (r *memAvailabilityRepo) ListWeeks(_ context.Context, tenantID, estat string, coachScope *string, page, pageSize int) ([]Week, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	matched := []Week{}
	for wID, w := range r.weeks {
		if r.weekTenant[wID] != tenantID {
			continue
		}
		if estat != "" && w.Estat != estat {
			continue
		}
		w.AtletesTotal, w.AtletesCompletats = r.weekCountsLocked(tenantID, wID, coachScope)
		matched = append(matched, w)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].WeekStart > matched[j].WeekStart })
	total := len(matched)
	start := (page - 1) * pageSize
	if start >= total {
		return []Week{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (r *memAvailabilityRepo) GetWeek(_ context.Context, tenantID, weekID string) (Week, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, ok := r.weeks[weekID]
	if !ok || r.weekTenant[weekID] != tenantID {
		return Week{}, ErrNotFound
	}
	return w, nil
}

func (r *memAvailabilityRepo) WeekCounts(_ context.Context, tenantID, weekID string, coachScope *string) (int, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, c := r.weekCountsLocked(tenantID, weekID, coachScope)
	return t, c, nil
}

func (r *memAvailabilityRepo) CreateWeek(_ context.Context, tenantID, weekStart string) (Week, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for wID, w := range r.weeks {
		if r.weekTenant[wID] == tenantID && w.WeekStart == weekStart {
			return Week{}, ErrWeekExists
		}
	}
	w := Week{ID: uuid.NewString(), WeekStart: weekStart, Estat: WeekOpen, CreatedAt: r.now()}
	r.weeks[w.ID] = w
	r.weekTenant[w.ID] = tenantID
	return w, nil
}

func (r *memAvailabilityRepo) SetWeekStatus(_ context.Context, tenantID, weekID, estat string) (Week, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, ok := r.weeks[weekID]
	if !ok || r.weekTenant[weekID] != tenantID {
		return Week{}, ErrNotFound
	}
	w.Estat = estat
	r.weeks[weekID] = w
	return w, nil
}

func (r *memAvailabilityRepo) ensureAWLocked(weekID, athleteID string) *memAW {
	k := awKey(weekID, athleteID)
	aw, ok := r.aws[k]
	if !ok {
		aw = &memAW{estat: AthleteDraft}
		r.aws[k] = aw
	}
	return aw
}

func (r *memAvailabilityRepo) GetAthleteWeek(_ context.Context, tenantID, weekID, athleteID string) (AthleteWeekRecord, []EntryView, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw, ok := r.aws[awKey(weekID, athleteID)]
	if !ok {
		return AthleteWeekRecord{EstatAtleta: AthleteDraft}, []EntryView{}, nil
	}
	views := make([]EntryView, 0, len(aw.entries))
	for _, e := range aw.entries {
		a := r.activities[tenantID][e.ActivitatID]
		views = append(views, EntryView{
			Entry:           e,
			ActivitatNom:    a.Nom,
			ActivitatColor:  a.Color,
			ActivitatIcona:  a.Icona,
			ActivitatActiva: a.Activa,
		})
	}
	return AthleteWeekRecord{
		EstatAtleta:   aw.estat,
		NotesGenerals: aw.notes,
		Gestionada:    aw.gestionada,
		Absent:        aw.absent,
		Exists:        true,
	}, views, nil
}

func (r *memAvailabilityRepo) SaveAthleteWeek(_ context.Context, _, weekID, athleteID string, entries []Entry, notes *string, estat string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw := r.ensureAWLocked(weekID, athleteID)
	aw.entries = append([]Entry(nil), entries...)
	aw.notes = notes
	aw.estat = estat
	return nil
}

func (r *memAvailabilityRepo) SetAthleteEstat(_ context.Context, _, weekID, athleteID, estat string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw := r.ensureAWLocked(weekID, athleteID)
	aw.estat = estat
	return nil
}

func (r *memAvailabilityRepo) SetManaged(_ context.Context, _, weekID, athleteID, byUserID string, managed bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw := r.ensureAWLocked(weekID, athleteID)
	aw.gestionada = managed
	if managed {
		now := r.now()
		aw.gestionadaBy = byUserID
		aw.gestionadaAt = &now
	} else {
		aw.gestionadaBy = ""
		aw.gestionadaAt = nil
	}
	return nil
}

func (r *memAvailabilityRepo) SetAbsent(_ context.Context, _, weekID, athleteID string, absent bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw := r.ensureAWLocked(weekID, athleteID)
	aw.absent = absent
	return nil
}

func (r *memAvailabilityRepo) TouchReminder(_ context.Context, _, weekID, athleteID string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	aw := r.ensureAWLocked(weekID, athleteID)
	if aw.lastReminderAt != nil && now.Before(aw.lastReminderAt.Add(ReminderMinInterval)) {
		return ErrRateLimited
	}
	t := now
	aw.lastReminderAt = &t
	return nil
}

func (r *memAvailabilityRepo) ListMyWeeks(_ context.Context, tenantID, athleteID string) ([]MyWeekSummary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []MyWeekSummary{}
	for wID, w := range r.weeks {
		if r.weekTenant[wID] != tenantID {
			continue
		}
		out = append(out, MyWeekSummary{
			Week:        w,
			EstatAtleta: r.effectiveStatusLocked(r.aws[awKey(wID, athleteID)]),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Week.WeekStart > out[j].Week.WeekStart })
	return out, nil
}

func (r *memAvailabilityRepo) matrixRowLocked(ref athlete.Ref, weekID string) MatrixRow {
	aw := r.aws[awKey(weekID, ref.ID)]
	row := MatrixRow{
		AthleteID:   ref.ID,
		Nom:         ref.Nom,
		Cognoms:     ref.Cognoms,
		CoachID:     ref.CoachID,
		CoachNom:    r.coachNames[ref.CoachID],
		Actiu:       ref.Actiu,
		EstatAtleta: r.effectiveStatusLocked(aw),
	}
	if aw != nil {
		for _, e := range aw.entries {
			row.TotalHores += e.Durada
		}
		row.Gestionada = aw.gestionada
		row.GestionadaAt = aw.gestionadaAt
		row.Absent = aw.absent
		row.LastReminderAt = aw.lastReminderAt
	}
	return row
}

func (r *memAvailabilityRepo) GetMatrixRow(_ context.Context, tenantID, weekID, athleteID string) (MatrixRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.athletes.mu.Lock()
	ref, ok := r.athletes.athletes[athleteID]
	r.athletes.mu.Unlock()
	if !ok || ref.TenantID != tenantID {
		return MatrixRow{}, ErrNotFound
	}
	return r.matrixRowLocked(ref, weekID), nil
}

func (r *memAvailabilityRepo) ListMatrix(_ context.Context, tenantID, weekID string, coachScope *string, f MatrixFilter) ([]MatrixRow, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.athletes.mu.Lock()
	refs := make([]athlete.Ref, 0, len(r.athletes.athletes))
	for _, ref := range r.athletes.athletes {
		if ref.TenantID == tenantID {
			refs = append(refs, ref)
		}
	}
	r.athletes.mu.Unlock()
	matched := []MatrixRow{}
	for _, ref := range refs {
		if coachScope != nil && ref.CoachID != *coachScope {
			continue
		}
		if f.Actiu != nil && ref.Actiu != *f.Actiu {
			continue
		}
		row := r.matrixRowLocked(ref, weekID)
		if f.EstatAtleta != "" && row.EstatAtleta != f.EstatAtleta {
			continue
		}
		if f.Absent != nil && row.Absent != *f.Absent {
			continue
		}
		matched = append(matched, row)
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Nom != matched[j].Nom {
			return matched[i].Nom < matched[j].Nom
		}
		return matched[i].Cognoms < matched[j].Cognoms
	})
	total := len(matched)
	start := (f.Page - 1) * f.PageSize
	if start >= total {
		return []MatrixRow{}, total, nil
	}
	end := start + f.PageSize
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (r *memAvailabilityRepo) ListTemplates(_ context.Context, tenantID, athleteID string) ([]WeekTemplate, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []WeekTemplate{}
	for _, tpl := range r.templates {
		if tpl.tenantID != tenantID || tpl.athleteID != athleteID {
			continue
		}
		var hours float64
		for _, e := range tpl.entries {
			hours += e.Durada
		}
		out = append(out, WeekTemplate{ID: tpl.id, Nom: tpl.nom, EntriesCount: len(tpl.entries), TotalHores: hours, CreatedAt: tpl.createdAt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nom < out[j].Nom })
	return out, nil
}

func (r *memAvailabilityRepo) CreateTemplate(_ context.Context, tenantID, athleteID, nom string, entries []Entry) (WeekTemplate, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, tpl := range r.templates {
		if tpl.athleteID == athleteID && tpl.nom == nom {
			return WeekTemplate{}, ErrTemplateNameTake
		}
	}
	id := uuid.NewString()
	now := r.now()
	r.templates[id] = memTemplate{id: id, tenantID: tenantID, athleteID: athleteID, nom: nom, entries: append([]Entry(nil), entries...), createdAt: now}
	var hours float64
	for _, e := range entries {
		hours += e.Durada
	}
	return WeekTemplate{ID: id, Nom: nom, EntriesCount: len(entries), TotalHores: hours, CreatedAt: now}, nil
}

func (r *memAvailabilityRepo) GetTemplateEntries(_ context.Context, tenantID, athleteID, templateID string) ([]Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tpl, ok := r.templates[templateID]
	if !ok || tpl.tenantID != tenantID || tpl.athleteID != athleteID {
		return nil, ErrNotFound
	}
	return append([]Entry(nil), tpl.entries...), nil
}

func (r *memAvailabilityRepo) DeleteTemplate(_ context.Context, tenantID, athleteID, templateID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tpl, ok := r.templates[templateID]
	if !ok || tpl.tenantID != tenantID || tpl.athleteID != athleteID {
		return ErrNotFound
	}
	delete(r.templates, templateID)
	return nil
}

type testEnv struct {
	svc      *Service
	repo     *memAvailabilityRepo
	notifier *fakeAvailabilityNotifier
	clock    *time.Time

	t1, t2              string
	admin1, coachB1     authctx.AuthUser
	admin2              authctx.AuthUser
	platformAdmin       authctx.AuthUser
	ath1, ath2, athInac athlete.Ref
	ath1Actor           authctx.AuthUser
	ath2Actor           authctx.AuthUser
}

func setupTestEnv() *testEnv {
	loc, _ := time.LoadLocation("Europe/Madrid")
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, loc) // Wednesday
	nowPtr := &now

	t1 := uuid.NewString()
	t2 := uuid.NewString()
	admin1ID := uuid.NewString()
	coachB1ID := uuid.NewString()
	admin2ID := uuid.NewString()

	lookup := newFakeAthleteLookup()
	ath1 := athlete.Ref{ID: uuid.NewString(), UserID: uuid.NewString(), TenantID: t1, Nom: "Laia", Cognoms: "Pujol", Email: "laia@club.cat", Idioma: "ca", CoachID: admin1ID, Actiu: true}
	ath2 := athlete.Ref{ID: uuid.NewString(), UserID: uuid.NewString(), TenantID: t1, Nom: "Oriol", Cognoms: "Riera", Email: "oriol@club.cat", Idioma: "es", CoachID: coachB1ID, Actiu: true}
	athInac := athlete.Ref{ID: uuid.NewString(), UserID: uuid.NewString(), TenantID: t1, Nom: "Nuria", Cognoms: "Camps", Email: "nuria@club.cat", Idioma: "ca", CoachID: admin1ID, Actiu: false}
	lookup.add(ath1)
	lookup.add(ath2)
	lookup.add(athInac)

	repo := newMemAvailabilityRepo(
		lookup,
		map[string]bool{t1: true, t2: false},
		map[string]string{admin1ID: "Marta Soler", coachB1ID: "Pau Ribas"},
		func() time.Time { return *nowPtr },
	)
	notifier := &fakeAvailabilityNotifier{}
	svc := NewService(repo, lookup, notifier, "http://localhost:5173")
	svc.now = func() time.Time { return *nowPtr }

	return &testEnv{
		svc:           svc,
		repo:          repo,
		notifier:      notifier,
		clock:         nowPtr,
		t1:            t1,
		t2:            t2,
		admin1:        authctx.AuthUser{ID: admin1ID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1},
		coachB1:       authctx.AuthUser{ID: coachB1ID, Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1},
		admin2:        authctx.AuthUser{ID: admin2ID, Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2},
		platformAdmin: authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RolePlatformAdmin},
		ath1:          ath1,
		ath2:          ath2,
		athInac:       athInac,
		ath1Actor:     authctx.AuthUser{ID: ath1.UserID, Role: authctx.RoleAthlete, TenantID: &t1},
		ath2Actor:     authctx.AuthUser{ID: ath2.UserID, Role: authctx.RoleAthlete, TenantID: &t1},
	}
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

func TestActivitiesCRUDReorderAndRBAC(t *testing.T) {
	e := setupTestEnv()
	ctx := t.Context()

	// Platform admin forbidden everywhere
	if _, err := e.svc.ListActivities(ctx, e.platformAdmin, nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for platform_admin, got %v", err)
	}
	// Standard coach & athlete cannot create
	if _, err := e.svc.CreateActivity(ctx, e.coachB1, ActivityInput{Nom: "Run", Color: "#0d9488"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for standard coach create, got %v", err)
	}
	if _, err := e.svc.CreateActivity(ctx, e.ath1Actor, ActivityInput{Nom: "Run", Color: "#0d9488"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for athlete create, got %v", err)
	}

	a1, err := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "Córrer", Color: "#0d9488", Icona: strPtr("🏃")})
	if err != nil {
		t.Fatalf("create a1 failed: %v", err)
	}
	a2, err := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "Bici", Color: "#2563eb"})
	if err != nil {
		t.Fatalf("create a2 failed: %v", err)
	}
	// Duplicate active name (case-insensitive)
	if _, err := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "córrer", Color: "#111111"}); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("expected ErrNameTaken, got %v", err)
	}

	// Clear icona using NullableStringPatch
	updated, err := e.svc.UpdateActivity(ctx, e.admin1, a1.ID, ActivityUpdate{Icona: NullableStringPatch{Set: true, Value: nil}})
	if err != nil || updated.Icona != nil {
		t.Fatalf("expected icona cleared, got %+v err=%v", updated, err)
	}
	// Empty update rejected
	if _, err := e.svc.UpdateActivity(ctx, e.admin1, a1.ID, ActivityUpdate{}); err == nil {
		t.Fatalf("expected validation error for empty update")
	}

	// Deactivate requires confirm=true
	if _, err := e.svc.DeactivateActivity(ctx, e.admin1, a1.ID, false); err == nil {
		t.Fatalf("expected error without confirm=true")
	}
	if _, err := e.svc.DeactivateActivity(ctx, e.admin1, a1.ID, true); err != nil {
		t.Fatalf("deactivate failed: %v", err)
	}

	// Athlete only sees active activities even if asking activa=false
	athList, err := e.svc.ListActivities(ctx, e.ath1Actor, boolPtr(false))
	if err != nil || len(athList) != 1 || athList[0].ID != a2.ID {
		t.Fatalf("athlete should see only active a2, got %+v err=%v", athList, err)
	}

	// Same name allowed when previous is inactive, then reactivating previous fails with ErrNameTaken
	a3, err := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "Córrer", Color: "#000000"})
	if err != nil {
		t.Fatalf("expected reuse of inactive name to succeed, got %v", err)
	}
	if _, err := e.svc.ReactivateActivity(ctx, e.admin1, a1.ID); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("expected ErrNameTaken reactivating conflicting name, got %v", err)
	}

	// Reorder checks
	if err := e.svc.ReorderActivities(ctx, e.admin1, []string{a3.ID, a2.ID}); err == nil {
		t.Fatalf("expected error when missing activity id")
	}
	if err := e.svc.ReorderActivities(ctx, e.admin1, []string{a3.ID, a3.ID, a2.ID}); err == nil {
		t.Fatalf("expected error on duplicate id")
	}
	if err := e.svc.ReorderActivities(ctx, e.admin1, []string{uuid.NewString(), a2.ID, a3.ID}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on unknown id, got %v", err)
	}
	if err := e.svc.ReorderActivities(ctx, e.admin1, []string{a3.ID, a2.ID, a1.ID}); err != nil {
		t.Fatalf("reorder failed: %v", err)
	}
	all, _ := e.svc.ListActivities(ctx, e.admin1, nil)
	if all[0].ID != a3.ID || all[1].ID != a2.ID || all[2].ID != a1.ID {
		t.Fatalf("unexpected order: %+v", all)
	}
}

func TestWeeksAndCronIdempotency(t *testing.T) {
	e := setupTestEnv()
	ctx := t.Context()

	// Non-Monday rejected
	if _, err := e.svc.OpenWeek(ctx, e.admin1, "2026-12-29"); err == nil {
		t.Fatalf("expected non-Monday validation error")
	} else if ve, ok := err.(*ValidationError); !ok || ve.Code != "WEEK_START_NOT_MONDAY" {
		t.Fatalf("expected WEEK_START_NOT_MONDAY, got %v", err)
	}
	// Past week rejected
	if _, err := e.svc.OpenWeek(ctx, e.admin1, "2026-12-14"); err == nil {
		t.Fatalf("expected past week validation error")
	} else if ve, ok := err.(*ValidationError); !ok || ve.Code != "WEEK_IN_PAST" {
		t.Fatalf("expected WEEK_IN_PAST, got %v", err)
	}
	// Far future week allowed and includes immediate counts
	w, err := e.svc.OpenWeek(ctx, e.admin1, "2027-06-07")
	if err != nil {
		t.Fatalf("open future week failed: %v", err)
	}
	if w.AtletesTotal != 2 || w.AtletesCompletats != 0 {
		t.Fatalf("expected immediate counts 0/2, got %d/%d", w.AtletesCompletats, w.AtletesTotal)
	}
	if _, err := e.svc.OpenWeek(ctx, e.admin1, "2027-06-07"); !errors.Is(err, ErrWeekExists) {
		t.Fatalf("expected ErrWeekExists, got %v", err)
	}

	// Standard coach sees only their own active athlete count
	list, err := e.svc.ListWeeks(ctx, e.coachB1, "", 1, 10)
	if err != nil || len(list.Items) != 1 || list.Items[0].AtletesTotal != 1 {
		t.Fatalf("expected coachB1 to see AtletesTotal=1, got %+v err=%v", list, err)
	}

	// Cron default disabled + update validation
	cfg, err := e.svc.GetCronConfig(ctx, e.coachB1)
	if err != nil || cfg.Activat || cfg.Timezone != "Europe/Madrid" {
		t.Fatalf("unexpected default cron: %+v err=%v", cfg, err)
	}
	if _, err := e.svc.UpdateCronConfig(ctx, e.coachB1, CronConfigInput{Activat: true, DiaSetmana: 2, Hora: "09:00"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for standard coach updating cron")
	}
	if _, err := e.svc.UpdateCronConfig(ctx, e.admin1, CronConfigInput{Activat: true, DiaSetmana: 7, Hora: "09:00"}); err == nil {
		t.Fatalf("expected error for invalid dia_setmana")
	}
	if _, err := e.svc.UpdateCronConfig(ctx, e.admin1, CronConfigInput{Activat: true, DiaSetmana: 2, Hora: "25:00"}); err == nil {
		t.Fatalf("expected error for invalid hora")
	}
	if _, err := e.svc.UpdateCronConfig(ctx, e.admin1, CronConfigInput{Activat: true, DiaSetmana: 2, Hora: "09:00"}); err != nil {
		t.Fatalf("update cron t1 failed: %v", err)
	}
	// Inactive tenant t2 cron should NOT open a week
	if _, err := e.svc.UpdateCronConfig(ctx, e.admin2, CronConfigInput{Activat: true, DiaSetmana: 0, Hora: "00:00"}); err != nil {
		t.Fatalf("update cron t2 failed: %v", err)
	}
	opened, err := e.svc.RunCronOnce(ctx)
	if err != nil || opened != 1 {
		t.Fatalf("expected 1 week opened, got %d err=%v", opened, err)
	}
	// Running again is idempotent
	opened2, err := e.svc.RunCronOnce(ctx)
	if err != nil || opened2 != 0 {
		t.Fatalf("expected 0 weeks opened on second run, got %d err=%v", opened2, err)
	}

	// Close & reopen manually
	closed, err := e.svc.UpdateWeekStatus(ctx, e.admin1, w.ID, WeekClosed)
	if err != nil || closed.Estat != WeekClosed {
		t.Fatalf("expected closed week, got %+v err=%v", closed, err)
	}
	reopened, err := e.svc.UpdateWeekStatus(ctx, e.admin1, w.ID, WeekOpen)
	if err != nil || reopened.Estat != WeekOpen {
		t.Fatalf("expected reopened week, got %+v err=%v", reopened, err)
	}
}

func TestAthleteCalendarCopyAndTemplates(t *testing.T) {
	e := setupTestEnv()
	ctx := t.Context()

	aRun, _ := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "Córrer", Color: "#0d9488"})
	aSwim, _ := e.svc.CreateActivity(ctx, e.admin1, ActivityInput{Nom: "Natació", Color: "#0891b2"})
	w1, _ := e.svc.OpenWeek(ctx, e.admin1, "2027-01-04")
	w2, _ := e.svc.OpenWeek(ctx, e.admin1, "2027-01-11")

	// Missing entries slice rejected
	if _, err := e.svc.SaveMyWeek(ctx, e.ath1Actor, w1.ID, AthleteWeekInput{}); err == nil {
		t.Fatalf("expected error for nil entries")
	}
	// Invalid duration (not multiple of 0.5)
	if _, err := e.svc.SaveMyWeek(ctx, e.ath1Actor, w1.ID, AthleteWeekInput{
		Entries: []Entry{{Dia: 0, ActivitatID: aRun.ID, Durada: 0.75}},
	}); err == nil {
		t.Fatalf("expected INVALID_DURATION")
	} else if ve, ok := err.(*ValidationError); !ok || ve.Code != "INVALID_DURATION" {
		t.Fatalf("expected INVALID_DURATION, got %v", err)
	}
	// Exceeds 24h in a day
	if _, err := e.svc.SaveMyWeek(ctx, e.ath1Actor, w1.ID, AthleteWeekInput{
		Entries: []Entry{
			{Dia: 0, ActivitatID: aRun.ID, Durada: 14},
			{Dia: 0, ActivitatID: aSwim.ID, Durada: 10.5},
		},
	}); err == nil {
		t.Fatalf("expected DAY_HOURS_EXCEEDED")
	} else if ve, ok := err.(*ValidationError); !ok || ve.Code != "DAY_HOURS_EXCEEDED" {
		t.Fatalf("expected DAY_HOURS_EXCEEDED, got %v", err)
	}

	// Save valid week and complete it
	saved, err := e.svc.SaveMyWeek(ctx, e.ath1Actor, w1.ID, AthleteWeekInput{
		Entries: []Entry{
			{Dia: 0, Ordre: 0, ActivitatID: aRun.ID, Durada: 1.5, Notes: strPtr("Rodatge")},
			{Dia: 0, Ordre: 1, ActivitatID: aSwim.ID, Durada: 1.0},
		},
		NotesGenerals: strPtr("Bona setmana"),
	})
	if err != nil || len(saved.Entries) != 2 || saved.EstatAtleta != AthleteDraft {
		t.Fatalf("save failed: %+v err=%v", saved, err)
	}
	comp, err := e.svc.SetMyWeekStatus(ctx, e.ath1Actor, w1.ID, AthleteCompleted)
	if err != nil || comp.EstatAtleta != AthleteCompleted {
		t.Fatalf("complete failed: %+v err=%v", comp, err)
	}

	// Editing a completed open week reverts it to esborrany (Q1)
	copied, err := e.svc.CopyMyDay(ctx, e.ath1Actor, w1.ID, 0, []int{2, 4})
	if err != nil || copied.EstatAtleta != AthleteDraft || len(copied.Entries) != 6 {
		t.Fatalf("copy failed or did not revert to esborrany: %+v err=%v", copied, err)
	}

	// Templates: create, duplicate check, privacy, apply omitting inactive activity, delete
	tpl, err := e.svc.CreateMyTemplate(ctx, e.ath1Actor, "Càrrega", w1.ID)
	if err != nil || tpl.EntriesCount != 6 {
		t.Fatalf("create template failed: %+v err=%v", tpl, err)
	}
	if _, err := e.svc.CreateMyTemplate(ctx, e.ath1Actor, "Càrrega", w1.ID); !errors.Is(err, ErrTemplateNameTake) {
		t.Fatalf("expected ErrTemplateNameTake, got %v", err)
	}
	// Another athlete cannot apply or delete ath1's template
	if _, _, err := e.svc.ApplyMyTemplate(ctx, e.ath2Actor, w2.ID, tpl.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound applying other athlete template, got %v", err)
	}
	if err := e.svc.DeleteMyTemplate(ctx, e.ath2Actor, tpl.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting other athlete template, got %v", err)
	}

	// Deactivate swimming -> 3 entries omitted when applying template
	_, _ = e.svc.DeactivateActivity(ctx, e.admin1, aSwim.ID, true)
	applied, omitted, err := e.svc.ApplyMyTemplate(ctx, e.ath1Actor, w2.ID, tpl.ID)
	if err != nil || omitted != 3 || len(applied.Entries) != 3 {
		t.Fatalf("expected 3 kept and 3 omitted, got kept=%d omitted=%d err=%v", len(applied.Entries), omitted, err)
	}
	// Closed week rejects mutations
	_, _ = e.svc.UpdateWeekStatus(ctx, e.admin1, w2.ID, WeekClosed)
	if _, err := e.svc.SaveMyWeek(ctx, e.ath1Actor, w2.ID, AthleteWeekInput{Entries: []Entry{}}); !errors.Is(err, ErrWeekClosed) {
		t.Fatalf("expected ErrWeekClosed on save, got %v", err)
	}
	if _, _, err := e.svc.ApplyMyTemplate(ctx, e.ath1Actor, w2.ID, tpl.ID); !errors.Is(err, ErrWeekClosed) {
		t.Fatalf("expected ErrWeekClosed on apply template, got %v", err)
	}

	if err := e.svc.DeleteMyTemplate(ctx, e.ath1Actor, tpl.ID); err != nil {
		t.Fatalf("delete template failed: %v", err)
	}
}

func TestMatrixManagedAbsentReminderAndIsolation(t *testing.T) {
	e := setupTestEnv()
	ctx := t.Context()

	w, _ := e.svc.OpenWeek(ctx, e.admin1, "2027-01-04")

	// Default filter actiu=true excludes inactive athlete (Q7)
	m, err := e.svc.GetMatrix(ctx, e.admin1, w.ID, MatrixFilter{Actiu: boolPtr(true), Page: 1, PageSize: 10})
	if err != nil || m.Total != 2 {
		t.Fatalf("expected 2 active athletes in matrix, got %d err=%v", m.Total, err)
	}
	// Standard coach only sees assigned athletes
	mCoach, err := e.svc.GetMatrix(ctx, e.coachB1, w.ID, MatrixFilter{Actiu: boolPtr(true), CoachID: &e.admin1.ID, Page: 1, PageSize: 10})
	if err != nil || mCoach.Total != 1 || mCoach.Items[0].AthleteID != e.ath2.ID {
		t.Fatalf("coachB1 should only see ath2 even with coach_id param, got %+v err=%v", mCoach, err)
	}
	// Cross-coach access -> 403; cross-tenant -> 404
	if _, err := e.svc.GetAthleteWeekDetail(ctx, e.coachB1, w.ID, e.ath1.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for coachB1 on ath1, got %v", err)
	}
	if _, err := e.svc.GetAthleteWeekDetail(ctx, e.admin2, w.ID, e.ath1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound cross-tenant, got %v", err)
	}

	// Reminder succeeds for active, non-absent, incomplete athlete in open week and keeps sense_omplir
	at, err := e.svc.SendReminder(ctx, e.admin1, w.ID, e.ath1.ID)
	if err != nil || at.IsZero() {
		t.Fatalf("expected reminder accepted, got err=%v", err)
	}
	rowAfterRem, _ := e.repo.GetMatrixRow(ctx, e.t1, w.ID, e.ath1.ID)
	if rowAfterRem.EstatAtleta != AthleteEmpty {
		t.Fatalf("expected sense_omplir preserved after reminder, got %s", rowAfterRem.EstatAtleta)
	}
	// Second reminder within 24h -> ErrRateLimited
	if _, err := e.svc.SendReminder(ctx, e.admin1, w.ID, e.ath1.ID); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	// After 24h -> allowed
	*e.clock = e.clock.Add(24 * time.Hour)
	if _, err := e.svc.SendReminder(ctx, e.admin1, w.ID, e.ath1.ID); err != nil {
		t.Fatalf("expected reminder allowed after 24h, got %v", err)
	}

	// Absent athlete cannot receive reminders
	rowAbs, err := e.svc.SetAbsent(ctx, e.admin1, w.ID, e.ath1.ID, true)
	if err != nil || !rowAbs.Absent {
		t.Fatalf("set absent failed: %+v err=%v", rowAbs, err)
	}
	*e.clock = e.clock.Add(24 * time.Hour)
	if _, err := e.svc.SendReminder(ctx, e.admin1, w.ID, e.ath1.ID); !errors.Is(err, ErrReminderNotApplicable) {
		t.Fatalf("expected ErrReminderNotApplicable for absent athlete, got %v", err)
	}

	// Inactive athlete cannot receive reminders
	if _, err := e.svc.SendReminder(ctx, e.admin1, w.ID, e.athInac.ID); !errors.Is(err, ErrReminderNotApplicable) {
		t.Fatalf("expected ErrReminderNotApplicable for inactive athlete, got %v", err)
	}

	// Completed athlete cannot receive reminders
	_, _ = e.svc.SetMyWeekStatus(ctx, e.ath2Actor, w.ID, AthleteCompleted)
	if _, err := e.svc.SendReminder(ctx, e.coachB1, w.ID, e.ath2.ID); !errors.Is(err, ErrReminderNotApplicable) {
		t.Fatalf("expected ErrReminderNotApplicable for completed athlete, got %v", err)
	}

	// Managed sends email only when managed=true && sendEmail=true
	before := len(e.notifier.sent)
	if _, err := e.svc.SetManaged(ctx, e.admin1, w.ID, e.ath1.ID, true, true); err != nil {
		t.Fatalf("set managed failed: %v", err)
	}
	if _, err := e.svc.SetManaged(ctx, e.admin1, w.ID, e.ath1.ID, false, true); err != nil {
		t.Fatalf("unset managed failed: %v", err)
	}
	if len(e.notifier.sent) != before+1 || e.notifier.sent[before].kind != "managed" || e.notifier.sent[before].lang != "ca" {
		t.Fatalf("expected exactly 1 managed email in ca, got %+v", e.notifier.sent[before:])
	}
}
