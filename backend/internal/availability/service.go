package availability

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/mailer"
)

var (
	ErrForbidden             = errors.New("forbidden")
	ErrWeekClosed            = errors.New("week closed")
	ErrReminderNotApplicable = errors.New("reminder not applicable")

	colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	horaRe  = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

// ValidationError és un error 400 amb codi específic.
type ValidationError struct {
	Code    string
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string { return e.Message }

func validation(code, msg string, fields map[string]string) *ValidationError {
	return &ValidationError{Code: code, Message: msg, Fields: fields}
}

// AthleteLookup evita acoblar availability a athlete.Repository (sempre via athlete.Service).
type AthleteLookup interface {
	GetScopedRef(ctx context.Context, actor authctx.AuthUser, athleteID string) (athlete.Ref, error)
	GetRefByUserID(ctx context.Context, tenantID, userID string) (athlete.Ref, error)
}

type Service struct {
	repo        Repository
	athletes    AthleteLookup
	notifier    mailer.AvailabilityNotifier
	frontendURL string
	now         func() time.Time
	loc         *time.Location
}

func NewService(repo Repository, athletes AthleteLookup, notifier mailer.AvailabilityNotifier, frontendURL string) *Service {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		loc = time.UTC
	}
	return &Service{repo: repo, athletes: athletes, notifier: notifier, frontendURL: strings.TrimRight(frontendURL, "/"), now: time.Now, loc: loc}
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

func requireAdmin(actor authctx.AuthUser) (string, error) {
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

func (s *Service) coachScope(actor authctx.AuthUser) *string {
	if actor.IsTenantAdmin {
		return nil
	}
	id := actor.ID
	return &id
}

func mapAthleteErr(err error) error {
	switch {
	case errors.Is(err, athlete.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, athlete.ErrForbidden):
		return ErrForbidden
	}
	return err
}

// ---------- Activitats ----------

func (s *Service) ListActivities(ctx context.Context, actor authctx.AuthUser, activa *bool) ([]Activity, error) {
	if actor.Role != authctx.RoleCoach && actor.Role != authctx.RoleAthlete {
		return nil, ErrForbidden
	}
	t, err := tenantOf(actor)
	if err != nil {
		return nil, err
	}
	if actor.Role == authctx.RoleAthlete {
		v := true
		activa = &v
	}
	return s.repo.ListActivities(ctx, t, activa)
}

func validateActivityFields(nom *string, color *string, icona *string) map[string]string {
	f := map[string]string{}
	if nom != nil {
		n := strings.TrimSpace(*nom)
		if n == "" || len([]rune(n)) > 60 {
			f["nom"] = "required, max 60 characters"
		}
	}
	if color != nil && !colorRe.MatchString(*color) {
		f["color"] = "must be a hex color (#RRGGBB)"
	}
	if icona != nil && len([]rune(*icona)) > 16 {
		f["icona"] = "max 16 characters"
	}
	return f
}

func (s *Service) CreateActivity(ctx context.Context, actor authctx.AuthUser, in ActivityInput) (Activity, error) {
	t, err := requireAdmin(actor)
	if err != nil {
		return Activity{}, err
	}
	nom := strings.TrimSpace(in.Nom)
	in.Nom = nom
	if in.Nom == "" {
		return Activity{}, validation("VALIDATION_ERROR", "Invalid activity", map[string]string{"nom": "required"})
	}
	if f := validateActivityFields(&in.Nom, &in.Color, in.Icona); len(f) > 0 {
		return Activity{}, validation("VALIDATION_ERROR", "Invalid activity", f)
	}
	return s.repo.CreateActivity(ctx, t, in)
}

func (s *Service) UpdateActivity(ctx context.Context, actor authctx.AuthUser, id string, u ActivityUpdate) (Activity, error) {
	t, err := requireAdmin(actor)
	if err != nil {
		return Activity{}, err
	}
	if u.Nom == nil && !u.Icona.Set && u.Color == nil {
		return Activity{}, validation("VALIDATION_ERROR", "No fields to update", nil)
	}
	if u.Nom != nil {
		n := strings.TrimSpace(*u.Nom)
		u.Nom = &n
	}
	var iconaPtr *string
	if u.Icona.Set {
		iconaPtr = u.Icona.Value
	}
	if f := validateActivityFields(u.Nom, u.Color, iconaPtr); len(f) > 0 {
		return Activity{}, validation("VALIDATION_ERROR", "Invalid activity", f)
	}
	return s.repo.UpdateActivity(ctx, t, id, u)
}

func (s *Service) DeactivateActivity(ctx context.Context, actor authctx.AuthUser, id string, confirm bool) (Activity, error) {
	t, err := requireAdmin(actor)
	if err != nil {
		return Activity{}, err
	}
	if !confirm {
		return Activity{}, validation("VALIDATION_ERROR", "confirm must be true", map[string]string{"confirm": "must be true"})
	}
	return s.repo.SetActivityActive(ctx, t, id, false)
}

func (s *Service) ReactivateActivity(ctx context.Context, actor authctx.AuthUser, id string) (Activity, error) {
	t, err := requireAdmin(actor)
	if err != nil {
		return Activity{}, err
	}
	return s.repo.SetActivityActive(ctx, t, id, true)
}

func (s *Service) ReorderActivities(ctx context.Context, actor authctx.AuthUser, ids []string) error {
	t, err := requireAdmin(actor)
	if err != nil {
		return err
	}
	all, err := s.repo.ListActivities(ctx, t, nil)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, a := range all {
		known[a.ID] = true
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !known[id] {
			return ErrNotFound
		}
		if seen[id] {
			return validation("VALIDATION_ERROR", "Duplicated activity id", map[string]string{"activity_ids": "duplicated"})
		}
		seen[id] = true
	}
	if len(ids) != len(all) {
		return validation("VALIDATION_ERROR", "All activities must be provided", map[string]string{"activity_ids": "must include every activity"})
	}
	return s.repo.ReorderActivities(ctx, t, ids)
}

// ---------- Cron ----------

func (s *Service) GetCronConfig(ctx context.Context, actor authctx.AuthUser) (CronConfig, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return CronConfig{}, err
	}
	return s.repo.GetCronConfig(ctx, t)
}

func (s *Service) UpdateCronConfig(ctx context.Context, actor authctx.AuthUser, in CronConfigInput) (CronConfig, error) {
	t, err := requireAdmin(actor)
	if err != nil {
		return CronConfig{}, err
	}
	f := map[string]string{}
	if in.DiaSetmana < 0 || in.DiaSetmana > 6 {
		f["dia_setmana"] = "must be between 0 and 6"
	}
	if !horaRe.MatchString(in.Hora) {
		f["hora"] = "must be HH:MM"
	}
	if len(f) > 0 {
		return CronConfig{}, validation("VALIDATION_ERROR", "Invalid cron configuration", f)
	}
	return s.repo.UpsertCronConfig(ctx, t, in)
}

// RunCronOnce obre la setmana següent per als tenants amb cron vençut. Idempotent.
func (s *Service) RunCronOnce(ctx context.Context) (int, error) {
	n := s.now().In(s.loc)
	return s.repo.OpenDueWeeks(ctx, mondayOf(n).AddDate(0, 0, 7).Format("2006-01-02"), isoDow(n), n.Format("15:04"))
}

// StartCron executa RunCronOnce cada minut fins que ctx es cancel·li.
func (s *Service) StartCron(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			if n, err := s.RunCronOnce(ctx); err != nil {
				slog.Error("availability_cron_failed", slog.Any("error", err))
			} else if n > 0 {
				slog.Info("availability_cron_weeks_opened", slog.Int("weeks_opened", n))
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func isoDow(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

func mondayOf(t time.Time) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return d.AddDate(0, 0, -isoDow(d))
}

// ---------- Setmanes ----------

func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size != 10 && size != 20 && size != 50 {
		size = 10
	}
	return page, size
}

func (s *Service) ListWeeks(ctx context.Context, actor authctx.AuthUser, estat string, page, size int) (WeekListResponse, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return WeekListResponse{}, err
	}
	if estat != "" && estat != WeekOpen && estat != WeekClosed {
		return WeekListResponse{}, validation("VALIDATION_ERROR", "Invalid estat", map[string]string{"estat": "oberta|tancada"})
	}
	page, size = normalizePage(page, size)
	items, total, err := s.repo.ListWeeks(ctx, t, estat, s.coachScope(actor), page, size)
	if err != nil {
		return WeekListResponse{}, err
	}
	return WeekListResponse{Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *Service) OpenWeek(ctx context.Context, actor authctx.AuthUser, weekStart string) (Week, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return Week{}, err
	}
	d, err := time.ParseInLocation("2006-01-02", weekStart, s.loc)
	if err != nil {
		return Week{}, validation("VALIDATION_ERROR", "Invalid week_start", map[string]string{"week_start": "must be YYYY-MM-DD"})
	}
	if isoDow(d) != 0 {
		return Week{}, validation("WEEK_START_NOT_MONDAY", "week_start must be a Monday", map[string]string{"week_start": "must be a Monday"})
	}
	if d.Before(mondayOf(s.now().In(s.loc))) {
		return Week{}, validation("WEEK_IN_PAST", "Cannot open a week in the past", map[string]string{"week_start": "must not be in the past"})
	}
	w, err := s.repo.CreateWeek(ctx, t, d.Format("2006-01-02"))
	if err != nil {
		return Week{}, err
	}
	s.fillCounts(ctx, t, &w, s.coachScope(actor))
	return w, nil
}

func (s *Service) UpdateWeekStatus(ctx context.Context, actor authctx.AuthUser, weekID, estat string) (Week, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return Week{}, err
	}
	if estat != WeekOpen && estat != WeekClosed {
		return Week{}, validation("VALIDATION_ERROR", "Invalid estat", map[string]string{"estat": "oberta|tancada"})
	}
	w, err := s.repo.SetWeekStatus(ctx, t, weekID, estat)
	if err != nil {
		return Week{}, err
	}
	s.fillCounts(ctx, t, &w, s.coachScope(actor))
	return w, nil
}

func (s *Service) fillCounts(ctx context.Context, tenantID string, w *Week, scope *string) {
	if total, done, err := s.repo.WeekCounts(ctx, tenantID, w.ID, scope); err == nil {
		w.AtletesTotal, w.AtletesCompletats = total, done
	}
}

// ---------- Calendari de l'atleta ----------

func (s *Service) myAthlete(ctx context.Context, actor authctx.AuthUser) (string, athlete.Ref, error) {
	t, err := requireAthlete(actor)
	if err != nil {
		return "", athlete.Ref{}, err
	}
	ref, err := s.athletes.GetRefByUserID(ctx, t, actor.ID)
	if err != nil {
		return "", athlete.Ref{}, mapAthleteErr(err)
	}
	return t, ref, nil
}

func (s *Service) ListMyWeeks(ctx context.Context, actor authctx.AuthUser) ([]MyWeekSummary, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return nil, err
	}
	return s.repo.ListMyWeeks(ctx, t, ref.ID)
}

func (s *Service) loadAthleteWeek(ctx context.Context, tenantID, weekID string, ref athlete.Ref) (AthleteWeek, error) {
	w, err := s.repo.GetWeek(ctx, tenantID, weekID)
	if err != nil {
		return AthleteWeek{}, err
	}
	rec, entries, err := s.repo.GetAthleteWeek(ctx, tenantID, weekID, ref.ID)
	if err != nil {
		return AthleteWeek{}, err
	}
	return AthleteWeek{Week: w, AthleteID: ref.ID, EstatAtleta: rec.EstatAtleta, Entries: entries, NotesGenerals: rec.NotesGenerals, Gestionada: rec.Gestionada, Absent: rec.Absent}, nil
}

func (s *Service) GetMyWeek(ctx context.Context, actor authctx.AuthUser, weekID string) (AthleteWeek, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return AthleteWeek{}, err
	}
	return s.loadAthleteWeek(ctx, t, weekID, ref)
}

// ValidateEntries aplica les regles de durada i d'activitats.
func ValidateEntries(entries []Entry, activities map[string]Activity) error {
	perDay := map[int]float64{}
	f := map[string]string{}
	for i, e := range entries {
		key := fmt.Sprintf("entries[%d]", i)
		if e.Dia < 0 || e.Dia > 6 {
			f[key+".dia"] = "must be between 0 and 6"
			continue
		}
		if e.Durada < 0.5 || e.Durada > 24 || math.Mod(e.Durada*2, 1) != 0 {
			return validation("INVALID_DURATION", "durada_hores must be a multiple of 0.5 between 0.5 and 24", map[string]string{key + ".durada_hores": "multiple of 0.5, 0.5-24"})
		}
		a, ok := activities[e.ActivitatID]
		if !ok || !a.Activa {
			return validation("INACTIVE_ACTIVITY", "Activity is inactive or does not exist", map[string]string{key + ".activitat_id": "inactive or unknown"})
		}
		if e.Notes != nil && len([]rune(*e.Notes)) > 500 {
			f[key+".notes"] = "max 500 characters"
		}
		perDay[e.Dia] += e.Durada
	}
	if len(f) > 0 {
		return validation("VALIDATION_ERROR", "Invalid entries", f)
	}
	for d, h := range perDay {
		if h > 24 {
			return validation("DAY_HOURS_EXCEEDED", "A day cannot exceed 24 hours", map[string]string{fmt.Sprintf("dia %d", d): "total > 24h"})
		}
	}
	return nil
}

func (s *Service) activityMap(ctx context.Context, tenantID string) (map[string]Activity, error) {
	list, err := s.repo.ListActivities(ctx, tenantID, nil)
	if err != nil {
		return nil, err
	}
	m := make(map[string]Activity, len(list))
	for _, a := range list {
		m[a.ID] = a
	}
	return m, nil
}

func normalizeEntries(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Dia != out[j].Dia {
			return out[i].Dia < out[j].Dia
		}
		return out[i].Ordre < out[j].Ordre
	})
	counters := map[int]int{}
	for i := range out {
		out[i].Ordre = counters[out[i].Dia]
		counters[out[i].Dia]++
	}
	return out
}

func entriesOf(views []EntryView) []Entry {
	out := make([]Entry, len(views))
	for i, v := range views {
		out[i] = v.Entry
	}
	return out
}

// editableWeek retorna la setmana si és oberta (sinó ErrWeekClosed).
func (s *Service) editableWeek(ctx context.Context, tenantID, weekID string) (Week, error) {
	w, err := s.repo.GetWeek(ctx, tenantID, weekID)
	if err != nil {
		return Week{}, err
	}
	if w.Estat != WeekOpen {
		return Week{}, ErrWeekClosed
	}
	return w, nil
}

func (s *Service) SaveMyWeek(ctx context.Context, actor authctx.AuthUser, weekID string, in AthleteWeekInput) (AthleteWeek, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return AthleteWeek{}, err
	}
	if _, err := s.editableWeek(ctx, t, weekID); err != nil {
		return AthleteWeek{}, err
	}
	if in.Entries == nil {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "entries is required", map[string]string{"entries": "required"})
	}
	if len(in.Entries) > 100 {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "Too many entries", map[string]string{"entries": "max 100 items"})
	}
	if in.NotesGenerals != nil && len([]rune(*in.NotesGenerals)) > 1000 {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "notes_generals too long", map[string]string{"notes_generals": "max 1000 characters"})
	}
	acts, err := s.activityMap(ctx, t)
	if err != nil {
		return AthleteWeek{}, err
	}
	if err := ValidateEntries(in.Entries, acts); err != nil {
		return AthleteWeek{}, err
	}
	// Editar una setmana completada la retorna a esborrany.
	if err := s.repo.SaveAthleteWeek(ctx, t, weekID, ref.ID, normalizeEntries(in.Entries), in.NotesGenerals, AthleteDraft); err != nil {
		return AthleteWeek{}, err
	}
	return s.loadAthleteWeek(ctx, t, weekID, ref)
}

func (s *Service) CopyMyDay(ctx context.Context, actor authctx.AuthUser, weekID string, from int, to []int) (AthleteWeek, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return AthleteWeek{}, err
	}
	if _, err := s.editableWeek(ctx, t, weekID); err != nil {
		return AthleteWeek{}, err
	}
	if from < 0 || from > 6 || len(to) == 0 {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "Invalid days", map[string]string{"from_day": "0-6", "to_days": "at least one day"})
	}
	dest := map[int]bool{}
	for _, d := range to {
		if d < 0 || d > 6 || d == from {
			return AthleteWeek{}, validation("VALIDATION_ERROR", "Invalid destination day", map[string]string{"to_days": "0-6 and different from from_day"})
		}
		dest[d] = true
	}
	rec, views, err := s.repo.GetAthleteWeek(ctx, t, weekID, ref.ID)
	if err != nil {
		return AthleteWeek{}, err
	}
	var next, source []Entry
	for _, e := range entriesOf(views) {
		if dest[e.Dia] {
			continue
		}
		next = append(next, e)
		if e.Dia == from {
			source = append(source, e)
		}
	}
	for d := range dest {
		for _, e := range source {
			c := e
			c.Dia = d
			next = append(next, c)
		}
	}
	if len(next) > 100 {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "Too many entries", map[string]string{"entries": "maximum 100 entries"})
	}
	acts, err := s.activityMap(ctx, t)
	if err != nil {
		return AthleteWeek{}, err
	}
	if err := ValidateEntries(next, acts); err != nil {
		return AthleteWeek{}, err
	}
	if err := s.repo.SaveAthleteWeek(ctx, t, weekID, ref.ID, normalizeEntries(next), rec.NotesGenerals, AthleteDraft); err != nil {
		return AthleteWeek{}, err
	}
	return s.loadAthleteWeek(ctx, t, weekID, ref)
}

func (s *Service) SetMyWeekStatus(ctx context.Context, actor authctx.AuthUser, weekID, estat string) (AthleteWeek, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return AthleteWeek{}, err
	}
	if estat != AthleteDraft && estat != AthleteCompleted {
		return AthleteWeek{}, validation("VALIDATION_ERROR", "Invalid estat_atleta", map[string]string{"estat_atleta": "esborrany|completada"})
	}
	if _, err := s.editableWeek(ctx, t, weekID); err != nil {
		return AthleteWeek{}, err
	}
	if err := s.repo.SetAthleteEstat(ctx, t, weekID, ref.ID, estat); err != nil {
		return AthleteWeek{}, err
	}
	return s.loadAthleteWeek(ctx, t, weekID, ref)
}

// ---------- Plantilles ----------

func (s *Service) ListMyTemplates(ctx context.Context, actor authctx.AuthUser) ([]WeekTemplate, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return nil, err
	}
	return s.repo.ListTemplates(ctx, t, ref.ID)
}

func (s *Service) CreateMyTemplate(ctx context.Context, actor authctx.AuthUser, nom, weekID string) (WeekTemplate, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return WeekTemplate{}, err
	}
	nom = strings.TrimSpace(nom)
	if nom == "" || len([]rune(nom)) > 80 {
		return WeekTemplate{}, validation("VALIDATION_ERROR", "Invalid template name", map[string]string{"nom": "required, max 80 characters"})
	}
	if _, err := s.repo.GetWeek(ctx, t, weekID); err != nil {
		return WeekTemplate{}, err
	}
	_, views, err := s.repo.GetAthleteWeek(ctx, t, weekID, ref.ID)
	if err != nil {
		return WeekTemplate{}, err
	}
	return s.repo.CreateTemplate(ctx, t, ref.ID, nom, entriesOf(views))
}

func (s *Service) DeleteMyTemplate(ctx context.Context, actor authctx.AuthUser, templateID string) error {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return err
	}
	return s.repo.DeleteTemplate(ctx, t, ref.ID, templateID)
}

func (s *Service) ApplyMyTemplate(ctx context.Context, actor authctx.AuthUser, weekID, templateID string) (AthleteWeek, int, error) {
	t, ref, err := s.myAthlete(ctx, actor)
	if err != nil {
		return AthleteWeek{}, 0, err
	}
	if _, err := s.editableWeek(ctx, t, weekID); err != nil {
		return AthleteWeek{}, 0, err
	}
	tpl, err := s.repo.GetTemplateEntries(ctx, t, ref.ID, templateID)
	if err != nil {
		return AthleteWeek{}, 0, err
	}
	if len(tpl) > 100 {
		return AthleteWeek{}, 0, validation("VALIDATION_ERROR", "Too many entries", map[string]string{"entries": "maximum 100 entries"})
	}
	acts, err := s.activityMap(ctx, t)
	if err != nil {
		return AthleteWeek{}, 0, err
	}
	kept := make([]Entry, 0, len(tpl))
	for _, e := range tpl {
		if a, ok := acts[e.ActivitatID]; ok && a.Activa {
			kept = append(kept, e)
		}
	}
	rec, _, err := s.repo.GetAthleteWeek(ctx, t, weekID, ref.ID)
	if err != nil {
		return AthleteWeek{}, 0, err
	}
	if err := s.repo.SaveAthleteWeek(ctx, t, weekID, ref.ID, normalizeEntries(kept), rec.NotesGenerals, AthleteDraft); err != nil {
		return AthleteWeek{}, 0, err
	}
	aw, err := s.loadAthleteWeek(ctx, t, weekID, ref)
	return aw, len(tpl) - len(kept), err
}

// ---------- Matriu d'entrenador ----------

func (s *Service) GetMatrix(ctx context.Context, actor authctx.AuthUser, weekID string, f MatrixFilter) (MatrixResponse, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return MatrixResponse{}, err
	}
	if f.EstatAtleta != "" && f.EstatAtleta != AthleteEmpty && f.EstatAtleta != AthleteDraft && f.EstatAtleta != AthleteCompleted {
		return MatrixResponse{}, validation("VALIDATION_ERROR", "Invalid estat_atleta", map[string]string{"estat_atleta": "sense_omplir|esborrany|completada"})
	}
	w, err := s.repo.GetWeek(ctx, t, weekID)
	if err != nil {
		return MatrixResponse{}, err
	}
	scope := s.coachScope(actor)
	if scope == nil {
		scope = f.CoachID
	}
	f.Page, f.PageSize = normalizePage(f.Page, f.PageSize)
	items, total, err := s.repo.ListMatrix(ctx, t, weekID, scope, f)
	if err != nil {
		return MatrixResponse{}, err
	}
	s.fillCounts(ctx, t, &w, s.coachScope(actor))
	return MatrixResponse{Week: w, Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) coachAthlete(ctx context.Context, actor authctx.AuthUser, weekID, athleteID string) (string, athlete.Ref, Week, error) {
	t, err := requireCoach(actor)
	if err != nil {
		return "", athlete.Ref{}, Week{}, err
	}
	w, err := s.repo.GetWeek(ctx, t, weekID)
	if err != nil {
		return "", athlete.Ref{}, Week{}, err
	}
	ref, err := s.athletes.GetScopedRef(ctx, actor, athleteID)
	if err != nil {
		return "", athlete.Ref{}, Week{}, mapAthleteErr(err)
	}
	return t, ref, w, nil
}

func (s *Service) GetAthleteWeekDetail(ctx context.Context, actor authctx.AuthUser, weekID, athleteID string) (AthleteWeek, error) {
	t, ref, _, err := s.coachAthlete(ctx, actor, weekID, athleteID)
	if err != nil {
		return AthleteWeek{}, err
	}
	aw, err := s.loadAthleteWeek(ctx, t, weekID, ref)
	if err == nil {
		s.fillCounts(ctx, t, &aw.Week, s.coachScope(actor))
	}
	return aw, err
}

func (s *Service) weekURL() string { return s.frontendURL + "/availability" }

func (s *Service) SetManaged(ctx context.Context, actor authctx.AuthUser, weekID, athleteID string, managed, sendEmail bool) (MatrixRow, error) {
	t, ref, w, err := s.coachAthlete(ctx, actor, weekID, athleteID)
	if err != nil {
		return MatrixRow{}, err
	}
	if err := s.repo.SetManaged(ctx, t, weekID, ref.ID, actor.ID, managed); err != nil {
		return MatrixRow{}, err
	}
	if managed && sendEmail && ref.Actiu && s.notifier != nil {
		mailer.ForTenantOrDefault(ctx, s.notifier, t).SendAvailabilityManaged(ref.Email, ref.Nom, ref.Idioma, w.WeekStart, s.weekURL())
	}
	return s.repo.GetMatrixRow(ctx, t, weekID, ref.ID)
}

func (s *Service) SetAbsent(ctx context.Context, actor authctx.AuthUser, weekID, athleteID string, absent bool) (MatrixRow, error) {
	t, ref, _, err := s.coachAthlete(ctx, actor, weekID, athleteID)
	if err != nil {
		return MatrixRow{}, err
	}
	if err := s.repo.SetAbsent(ctx, t, weekID, ref.ID, absent); err != nil {
		return MatrixRow{}, err
	}
	return s.repo.GetMatrixRow(ctx, t, weekID, ref.ID)
}

func (s *Service) SendReminder(ctx context.Context, actor authctx.AuthUser, weekID, athleteID string) (time.Time, error) {
	t, ref, w, err := s.coachAthlete(ctx, actor, weekID, athleteID)
	if err != nil {
		return time.Time{}, err
	}
	rec, _, err := s.repo.GetAthleteWeek(ctx, t, weekID, ref.ID)
	if err != nil {
		return time.Time{}, err
	}
	if !ref.Actiu || rec.Absent || rec.EstatAtleta == AthleteCompleted || w.Estat != WeekOpen {
		return time.Time{}, ErrReminderNotApplicable
	}
	now := s.now()
	if err := s.repo.TouchReminder(ctx, t, weekID, ref.ID, now); err != nil {
		return time.Time{}, err
	}
	if s.notifier != nil {
		mailer.ForTenantOrDefault(ctx, s.notifier, t).SendAvailabilityReminder(ref.Email, ref.Nom, ref.Idioma, w.WeekStart, s.weekURL())
	}
	return now, nil
}
