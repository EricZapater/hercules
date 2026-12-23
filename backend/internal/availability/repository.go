package availability

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrNameTaken        = errors.New("activity name taken")
	ErrWeekExists       = errors.New("week exists")
	ErrTemplateNameTake = errors.New("template name taken")
	ErrRateLimited      = errors.New("reminder rate limited")
)

type Repository interface {
	ListActivities(ctx context.Context, tenantID string, activa *bool) ([]Activity, error)
	GetActivity(ctx context.Context, tenantID, id string) (Activity, error)
	CreateActivity(ctx context.Context, tenantID string, in ActivityInput) (Activity, error)
	UpdateActivity(ctx context.Context, tenantID, id string, u ActivityUpdate) (Activity, error)
	SetActivityActive(ctx context.Context, tenantID, id string, activa bool) (Activity, error)
	ReorderActivities(ctx context.Context, tenantID string, ids []string) error

	GetCronConfig(ctx context.Context, tenantID string) (CronConfig, error)
	UpsertCronConfig(ctx context.Context, tenantID string, in CronConfigInput) (CronConfig, error)
	OpenDueWeeks(ctx context.Context, nextMonday string, dow int, hhmm string) (int, error)

	ListWeeks(ctx context.Context, tenantID string, estat string, coachScope *string, page, pageSize int) ([]Week, int, error)
	GetWeek(ctx context.Context, tenantID, weekID string) (Week, error)
	WeekCounts(ctx context.Context, tenantID, weekID string, coachScope *string) (total, completed int, err error)
	CreateWeek(ctx context.Context, tenantID, weekStart string) (Week, error)
	SetWeekStatus(ctx context.Context, tenantID, weekID, estat string) (Week, error)

	GetAthleteWeek(ctx context.Context, tenantID, weekID, athleteID string) (AthleteWeekRecord, []EntryView, error)
	SaveAthleteWeek(ctx context.Context, tenantID, weekID, athleteID string, entries []Entry, notes *string, estat string) error
	SetAthleteEstat(ctx context.Context, tenantID, weekID, athleteID, estat string) error
	SetManaged(ctx context.Context, tenantID, weekID, athleteID, byUserID string, managed bool) error
	SetAbsent(ctx context.Context, tenantID, weekID, athleteID string, absent bool) error
	TouchReminder(ctx context.Context, tenantID, weekID, athleteID string, now time.Time) error
	ListMyWeeks(ctx context.Context, tenantID, athleteID string) ([]MyWeekSummary, error)
	GetMatrixRow(ctx context.Context, tenantID, weekID, athleteID string) (MatrixRow, error)
	ListMatrix(ctx context.Context, tenantID, weekID string, coachScope *string, f MatrixFilter) ([]MatrixRow, int, error)

	ListTemplates(ctx context.Context, tenantID, athleteID string) ([]WeekTemplate, error)
	CreateTemplate(ctx context.Context, tenantID, athleteID, nom string, entries []Entry) (WeekTemplate, error)
	GetTemplateEntries(ctx context.Context, tenantID, athleteID, templateID string) ([]Entry, error)
	DeleteTemplate(ctx context.Context, tenantID, athleteID, templateID string) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func mapNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---------- Activitats ----------

const activityCols = `id, nom, icona, color, ordre, activa`

func scanActivity(row pgx.Row) (Activity, error) {
	var a Activity
	err := row.Scan(&a.ID, &a.Nom, &a.Icona, &a.Color, &a.Ordre, &a.Activa)
	return a, err
}

func (r *PostgresRepository) ListActivities(ctx context.Context, tenantID string, activa *bool) ([]Activity, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+activityCols+` FROM availability_activities
		WHERE tenant_id = $1 AND ($2::boolean IS NULL OR activa = $2) ORDER BY ordre, nom`, tenantID, activa)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetActivity(ctx context.Context, tenantID, id string) (Activity, error) {
	a, err := scanActivity(r.pool.QueryRow(ctx, `SELECT `+activityCols+` FROM availability_activities WHERE tenant_id=$1 AND id=$2`, tenantID, id))
	return a, mapNoRows(err)
}

func (r *PostgresRepository) CreateActivity(ctx context.Context, tenantID string, in ActivityInput) (Activity, error) {
	a, err := scanActivity(r.pool.QueryRow(ctx, `INSERT INTO availability_activities (tenant_id, nom, icona, color, ordre)
		VALUES ($1,$2,$3,$4,(SELECT COALESCE(MAX(ordre)+1,0) FROM availability_activities WHERE tenant_id=$1))
		RETURNING `+activityCols, tenantID, in.Nom, in.Icona, in.Color))
	if isUnique(err) {
		return Activity{}, ErrNameTaken
	}
	return a, err
}

func (r *PostgresRepository) UpdateActivity(ctx context.Context, tenantID, id string, u ActivityUpdate) (Activity, error) {
	a, err := scanActivity(r.pool.QueryRow(ctx, `UPDATE availability_activities SET
		nom = COALESCE($3, nom),
		icona = CASE WHEN NOT $4::boolean THEN icona ELSE $5 END,
		color = COALESCE($6, color), updated_at = now()
		WHERE tenant_id=$1 AND id=$2 RETURNING `+activityCols, tenantID, id, u.Nom, u.Icona.Set, u.Icona.Value, u.Color))
	if isUnique(err) {
		return Activity{}, ErrNameTaken
	}
	return a, mapNoRows(err)
}

func (r *PostgresRepository) SetActivityActive(ctx context.Context, tenantID, id string, activa bool) (Activity, error) {
	a, err := scanActivity(r.pool.QueryRow(ctx, `UPDATE availability_activities SET activa=$3, updated_at=now()
		WHERE tenant_id=$1 AND id=$2 RETURNING `+activityCols, tenantID, id, activa))
	if isUnique(err) {
		return Activity{}, ErrNameTaken
	}
	return a, mapNoRows(err)
}

func (r *PostgresRepository) ReorderActivities(ctx context.Context, tenantID string, ids []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	for i, id := range ids {
		if _, err := tx.Exec(ctx, `UPDATE availability_activities SET ordre=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2`, tenantID, id, i); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---------- Cron ----------

func (r *PostgresRepository) GetCronConfig(ctx context.Context, tenantID string) (CronConfig, error) {
	c := CronConfig{Activat: false, DiaSetmana: 4, Hora: "18:00", Timezone: "Europe/Madrid"}
	err := r.pool.QueryRow(ctx, `SELECT activat, dia_setmana, hora FROM availability_cron_config WHERE tenant_id=$1`, tenantID).
		Scan(&c.Activat, &c.DiaSetmana, &c.Hora)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	return c, err
}

func (r *PostgresRepository) UpsertCronConfig(ctx context.Context, tenantID string, in CronConfigInput) (CronConfig, error) {
	_, err := r.pool.Exec(ctx, `INSERT INTO availability_cron_config (tenant_id, activat, dia_setmana, hora)
		VALUES ($1,$2,$3,$4) ON CONFLICT (tenant_id) DO UPDATE SET activat=$2, dia_setmana=$3, hora=$4, updated_at=now()`,
		tenantID, in.Activat, in.DiaSetmana, in.Hora)
	if err != nil {
		return CronConfig{}, err
	}
	return r.GetCronConfig(ctx, tenantID)
}

func (r *PostgresRepository) OpenDueWeeks(ctx context.Context, nextMonday string, dow int, hhmm string) (int, error) {
	tag, err := r.pool.Exec(ctx, `INSERT INTO availability_weeks (tenant_id, week_start, estat)
		SELECT c.tenant_id, $1::date, 'oberta' FROM availability_cron_config c
		JOIN tenants t ON t.id = c.tenant_id AND t.actiu
		WHERE c.activat AND (c.dia_setmana < $2 OR (c.dia_setmana = $2 AND c.hora <= $3))
		ON CONFLICT (tenant_id, week_start) DO NOTHING`, nextMonday, dow, hhmm)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// ---------- Setmanes ----------

const weekCols = `w.id, TO_CHAR(w.week_start,'YYYY-MM-DD'), w.estat, w.created_at`

func scanWeek(row pgx.Row) (Week, error) {
	var w Week
	err := row.Scan(&w.ID, &w.WeekStart, &w.Estat, &w.CreatedAt)
	return w, err
}

func (r *PostgresRepository) ListWeeks(ctx context.Context, tenantID, estat string, coachScope *string, page, pageSize int) ([]Week, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM availability_weeks w WHERE w.tenant_id=$1 AND ($2='' OR w.estat=$2)`, tenantID, estat).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `SELECT `+weekCols+`,
		(SELECT COUNT(*) FROM athletes a WHERE a.tenant_id=w.tenant_id AND a.actiu AND ($3::uuid IS NULL OR a.coach_id=$3)),
		(SELECT COUNT(*) FROM availability_athlete_weeks aw JOIN athletes a ON a.id=aw.athlete_id
			WHERE aw.week_id=w.id AND aw.estat_atleta='completada' AND a.actiu AND ($3::uuid IS NULL OR a.coach_id=$3))
		FROM availability_weeks w WHERE w.tenant_id=$1 AND ($2='' OR w.estat=$2)
		ORDER BY w.week_start DESC LIMIT $4 OFFSET $5`, tenantID, estat, coachScope, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Week{}
	for rows.Next() {
		var w Week
		if err := rows.Scan(&w.ID, &w.WeekStart, &w.Estat, &w.CreatedAt, &w.AtletesTotal, &w.AtletesCompletats); err != nil {
			return nil, 0, err
		}
		out = append(out, w)
	}
	return out, total, rows.Err()
}

func (r *PostgresRepository) GetWeek(ctx context.Context, tenantID, weekID string) (Week, error) {
	w, err := scanWeek(r.pool.QueryRow(ctx, `SELECT `+weekCols+` FROM availability_weeks w WHERE w.tenant_id=$1 AND w.id=$2`, tenantID, weekID))
	return w, mapNoRows(err)
}

func (r *PostgresRepository) WeekCounts(ctx context.Context, tenantID, weekID string, coachScope *string) (int, int, error) {
	var total, completed int
	err := r.pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM athletes a WHERE a.tenant_id=$1 AND a.actiu AND ($3::uuid IS NULL OR a.coach_id=$3)),
		(SELECT COUNT(*) FROM availability_athlete_weeks aw JOIN athletes a ON a.id=aw.athlete_id
			WHERE aw.tenant_id=$1 AND aw.week_id=$2 AND aw.estat_atleta='completada' AND a.actiu AND ($3::uuid IS NULL OR a.coach_id=$3))`,
		tenantID, weekID, coachScope).Scan(&total, &completed)
	return total, completed, err
}

func (r *PostgresRepository) CreateWeek(ctx context.Context, tenantID, weekStart string) (Week, error) {
	w, err := scanWeek(r.pool.QueryRow(ctx, `WITH w AS (INSERT INTO availability_weeks (tenant_id, week_start) VALUES ($1,$2::date)
		RETURNING id, week_start, estat, created_at) SELECT w.id, TO_CHAR(w.week_start,'YYYY-MM-DD'), w.estat, w.created_at FROM w`, tenantID, weekStart))
	if isUnique(err) {
		return Week{}, ErrWeekExists
	}
	return w, err
}

func (r *PostgresRepository) SetWeekStatus(ctx context.Context, tenantID, weekID, estat string) (Week, error) {
	w, err := scanWeek(r.pool.QueryRow(ctx, `WITH w AS (UPDATE availability_weeks SET estat=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2
		RETURNING id, week_start, estat, created_at) SELECT w.id, TO_CHAR(w.week_start,'YYYY-MM-DD'), w.estat, w.created_at FROM w`, tenantID, weekID, estat))
	return w, mapNoRows(err)
}

// ---------- Setmana d'atleta ----------

func (r *PostgresRepository) GetAthleteWeek(ctx context.Context, tenantID, weekID, athleteID string) (AthleteWeekRecord, []EntryView, error) {
	rec := AthleteWeekRecord{EstatAtleta: AthleteDraft}
	var awID string
	err := r.pool.QueryRow(ctx, `SELECT id, estat_atleta, notes_generals, gestionada, absent FROM availability_athlete_weeks
		WHERE tenant_id=$1 AND week_id=$2 AND athlete_id=$3`, tenantID, weekID, athleteID).
		Scan(&awID, &rec.EstatAtleta, &rec.NotesGenerals, &rec.Gestionada, &rec.Absent)
	if errors.Is(err, pgx.ErrNoRows) {
		return rec, []EntryView{}, nil
	}
	if err != nil {
		return rec, nil, err
	}
	rec.Exists = true
	rows, err := r.pool.Query(ctx, `SELECT e.dia, e.ordre, e.activity_id, e.durada_hores::float8, e.notes, ac.nom, ac.color, ac.icona, ac.activa
		FROM availability_entries e JOIN availability_activities ac ON ac.id=e.activity_id
		WHERE e.athlete_week_id=$1 ORDER BY e.dia, e.ordre`, awID)
	if err != nil {
		return rec, nil, err
	}
	defer rows.Close()
	out := []EntryView{}
	for rows.Next() {
		var v EntryView
		if err := rows.Scan(&v.Dia, &v.Ordre, &v.ActivitatID, &v.Durada, &v.Notes, &v.ActivitatNom, &v.ActivitatColor, &v.ActivitatIcona, &v.ActivitatActiva); err != nil {
			return rec, nil, err
		}
		out = append(out, v)
	}
	return rec, out, rows.Err()
}

func (r *PostgresRepository) ensureAthleteWeek(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, tenantID, weekID, athleteID string) (string, error) {
	var id string
	err := q.QueryRow(ctx, `INSERT INTO availability_athlete_weeks (tenant_id, week_id, athlete_id) VALUES ($1,$2,$3)
		ON CONFLICT (week_id, athlete_id) DO UPDATE SET updated_at = now() RETURNING id`, tenantID, weekID, athleteID).Scan(&id)
	return id, err
}

func (r *PostgresRepository) SaveAthleteWeek(ctx context.Context, tenantID, weekID, athleteID string, entries []Entry, notes *string, estat string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	awID, err := r.ensureAthleteWeek(ctx, tx, tenantID, weekID, athleteID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE availability_athlete_weeks SET notes_generals=$2, estat_atleta=$3, updated_at=now() WHERE id=$1`, awID, notes, estat); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM availability_entries WHERE athlete_week_id=$1`, awID); err != nil {
		return err
	}
	for _, e := range entries {
		if _, err := tx.Exec(ctx, `INSERT INTO availability_entries (tenant_id, athlete_week_id, dia, ordre, activity_id, durada_hores, notes)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, tenantID, awID, e.Dia, e.Ordre, e.ActivitatID, e.Durada, e.Notes); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) SetAthleteEstat(ctx context.Context, tenantID, weekID, athleteID, estat string) error {
	awID, err := r.ensureAthleteWeek(ctx, r.pool, tenantID, weekID, athleteID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `UPDATE availability_athlete_weeks SET estat_atleta=$2, updated_at=now() WHERE id=$1`, awID, estat)
	return err
}

func (r *PostgresRepository) SetManaged(ctx context.Context, tenantID, weekID, athleteID, byUserID string, managed bool) error {
	awID, err := r.ensureAthleteWeek(ctx, r.pool, tenantID, weekID, athleteID)
	if err != nil {
		return err
	}
	if managed {
		_, err = r.pool.Exec(ctx, `UPDATE availability_athlete_weeks SET gestionada=TRUE, gestionada_by=$2, gestionada_at=now(), updated_at=now() WHERE id=$1`, awID, byUserID)
	} else {
		_, err = r.pool.Exec(ctx, `UPDATE availability_athlete_weeks SET gestionada=FALSE, gestionada_by=NULL, gestionada_at=NULL, updated_at=now() WHERE id=$1`, awID)
	}
	return err
}

func (r *PostgresRepository) SetAbsent(ctx context.Context, tenantID, weekID, athleteID string, absent bool) error {
	awID, err := r.ensureAthleteWeek(ctx, r.pool, tenantID, weekID, athleteID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `UPDATE availability_athlete_weeks SET absent=$2, updated_at=now() WHERE id=$1`, awID, absent)
	return err
}

func (r *PostgresRepository) TouchReminder(ctx context.Context, tenantID, weekID, athleteID string, now time.Time) error {
	if _, err := r.ensureAthleteWeek(ctx, r.pool, tenantID, weekID, athleteID); err != nil {
		return err
	}
	cutoff := now.Add(-ReminderMinInterval)
	tag, err := r.pool.Exec(ctx, `UPDATE availability_athlete_weeks SET last_reminder_at=$4, updated_at=now()
		WHERE tenant_id=$1 AND week_id=$2 AND athlete_id=$3 AND (last_reminder_at IS NULL OR last_reminder_at <= $5)`,
		tenantID, weekID, athleteID, now, cutoff)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRateLimited
	}
	return nil
}

const effectiveAthleteStatusSQL = `CASE
	WHEN aw.id IS NULL THEN 'sense_omplir'
	WHEN aw.estat_atleta = 'completada' THEN 'completada'
	WHEN EXISTS (SELECT 1 FROM availability_entries e WHERE e.athlete_week_id = aw.id)
		OR COALESCE(aw.notes_generals, '') <> '' THEN 'esborrany'
	ELSE 'sense_omplir'
END`

func (r *PostgresRepository) ListMyWeeks(ctx context.Context, tenantID, athleteID string) ([]MyWeekSummary, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+weekCols+`, `+effectiveAthleteStatusSQL+`
		FROM availability_weeks w LEFT JOIN availability_athlete_weeks aw ON aw.week_id=w.id AND aw.athlete_id=$2
		WHERE w.tenant_id=$1 ORDER BY w.week_start DESC LIMIT 60`, tenantID, athleteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MyWeekSummary{}
	for rows.Next() {
		var m MyWeekSummary
		if err := rows.Scan(&m.Week.ID, &m.Week.WeekStart, &m.Week.Estat, &m.Week.CreatedAt, &m.EstatAtleta); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

const matrixSelect = `SELECT a.id, u.nom, u.cognoms, a.coach_id, TRIM(cu.nom || CASE WHEN cu.cognoms <> '' THEN ' ' || cu.cognoms ELSE '' END), a.actiu,
	` + effectiveAthleteStatusSQL + `,
	COALESCE((SELECT SUM(e.durada_hores) FROM availability_entries e WHERE e.athlete_week_id=aw.id),0)::float8,
	COALESCE(aw.gestionada,FALSE), aw.gestionada_at, COALESCE(aw.absent,FALSE), aw.last_reminder_at
	FROM athletes a JOIN users u ON u.id=a.user_id JOIN users cu ON cu.id=a.coach_id
	LEFT JOIN availability_athlete_weeks aw ON aw.athlete_id=a.id AND aw.week_id=$2
	WHERE a.tenant_id=$1`

func scanMatrix(row pgx.Row) (MatrixRow, error) {
	var m MatrixRow
	err := row.Scan(&m.AthleteID, &m.Nom, &m.Cognoms, &m.CoachID, &m.CoachNom, &m.Actiu, &m.EstatAtleta, &m.TotalHores, &m.Gestionada, &m.GestionadaAt, &m.Absent, &m.LastReminderAt)
	return m, err
}

func (r *PostgresRepository) GetMatrixRow(ctx context.Context, tenantID, weekID, athleteID string) (MatrixRow, error) {
	m, err := scanMatrix(r.pool.QueryRow(ctx, matrixSelect+` AND a.id=$3`, tenantID, weekID, athleteID))
	return m, mapNoRows(err)
}

func (r *PostgresRepository) ListMatrix(ctx context.Context, tenantID, weekID string, coachScope *string, f MatrixFilter) ([]MatrixRow, int, error) {
	where := ` AND ($3::uuid IS NULL OR a.coach_id=$3) AND ($4::boolean IS NULL OR a.actiu=$4)
		AND ($5='' OR (` + effectiveAthleteStatusSQL + `)=$5) AND ($6::boolean IS NULL OR COALESCE(aw.absent,FALSE)=$6)`
	args := []any{tenantID, weekID, coachScope, f.Actiu, f.EstatAtleta, f.Absent}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM athletes a
		LEFT JOIN availability_athlete_weeks aw ON aw.athlete_id=a.id AND aw.week_id=$2
		WHERE a.tenant_id=$1`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, matrixSelect+where+` ORDER BY u.nom, u.cognoms LIMIT $7 OFFSET $8`,
		append(args, f.PageSize, (f.Page-1)*f.PageSize)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []MatrixRow{}
	for rows.Next() {
		m, err := scanMatrix(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// ---------- Plantilles ----------

func (r *PostgresRepository) ListTemplates(ctx context.Context, tenantID, athleteID string) ([]WeekTemplate, error) {
	rows, err := r.pool.Query(ctx, `SELECT t.id, t.nom, t.created_at, COUNT(e.id), COALESCE(SUM(e.durada_hores),0)::float8
		FROM availability_templates t LEFT JOIN availability_template_entries e ON e.template_id=t.id
		WHERE t.tenant_id=$1 AND t.athlete_id=$2 GROUP BY t.id ORDER BY t.nom`, tenantID, athleteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WeekTemplate{}
	for rows.Next() {
		var t WeekTemplate
		if err := rows.Scan(&t.ID, &t.Nom, &t.CreatedAt, &t.EntriesCount, &t.TotalHores); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateTemplate(ctx context.Context, tenantID, athleteID, nom string, entries []Entry) (WeekTemplate, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return WeekTemplate{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	t := WeekTemplate{Nom: nom, EntriesCount: len(entries)}
	if err := tx.QueryRow(ctx, `INSERT INTO availability_templates (tenant_id, athlete_id, nom) VALUES ($1,$2,$3) RETURNING id, created_at`,
		tenantID, athleteID, nom).Scan(&t.ID, &t.CreatedAt); err != nil {
		if isUnique(err) {
			return WeekTemplate{}, ErrTemplateNameTake
		}
		return WeekTemplate{}, err
	}
	for _, e := range entries {
		t.TotalHores += e.Durada
		if _, err := tx.Exec(ctx, `INSERT INTO availability_template_entries (tenant_id, template_id, dia, ordre, activity_id, durada_hores, notes) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			tenantID, t.ID, e.Dia, e.Ordre, e.ActivitatID, e.Durada, e.Notes); err != nil {
			return WeekTemplate{}, err
		}
	}
	return t, tx.Commit(ctx)
}

func (r *PostgresRepository) GetTemplateEntries(ctx context.Context, tenantID, athleteID, templateID string) ([]Entry, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM availability_templates WHERE id=$1 AND tenant_id=$2 AND athlete_id=$3)`, templateID, tenantID, athleteID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := r.pool.Query(ctx, `SELECT dia, ordre, activity_id, durada_hores::float8, notes FROM availability_template_entries WHERE tenant_id=$1 AND template_id=$2 ORDER BY dia, ordre`, tenantID, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.Dia, &e.Ordre, &e.ActivitatID, &e.Durada, &e.Notes); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) DeleteTemplate(ctx context.Context, tenantID, athleteID, templateID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM availability_templates WHERE id=$1 AND tenant_id=$2 AND athlete_id=$3`, templateID, tenantID, athleteID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
