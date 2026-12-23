package form

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ListForms(ctx context.Context, tenantID string, f ListFormsFilter) ([]FormSummary, int, error)
	GetFormByID(ctx context.Context, tenantID, formID string) (FormRecord, error)
	GetActiveFormBySlug(ctx context.Context, tenantID, slug string) (FormRecord, error)
	CreateForm(ctx context.Context, p CreateFormParams) (FormRecord, error)
	UpdateForm(ctx context.Context, p UpdateFormParams) (FormRecord, error)
	UpdateFormStatus(ctx context.Context, tenantID, formID string, actiu bool) (FormSummary, error)
	DeleteForm(ctx context.Context, tenantID, formID string) error
	UpdateFormCover(ctx context.Context, tenantID, formID, coverURL, coverKey string) error
	ClearFormCover(ctx context.Context, tenantID, formID string) error
	CloneForm(ctx context.Context, tenantID, formID string) (FormRecord, error)

	ListResponses(ctx context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, int, error)
	ListResponsesForExport(ctx context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, error)
	GetResponseByID(ctx context.Context, tenantID, formID, responseID string) (ResponseRecord, error)
	CreateResponse(ctx context.Context, p CreateResponseParams) (ResponseRecord, error)
	UpdateResponse(ctx context.Context, p UpdateResponseParams) (ResponseRecord, error)
	LinkResponseAthlete(ctx context.Context, tenantID, formID, responseID, athleteID string) (ResponseRecord, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListForms(ctx context.Context, tenantID string, f ListFormsFilter) ([]FormSummary, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM forms f
		WHERE f.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(f.titol) LIKE $2)
		  AND ($3::boolean IS NULL OR f.actiu = $3)
	`, tenantID, pattern, f.Actiu).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT
			f.id, f.tenant_id, t.nom_web, f.slug, f.titol, f.descripcio,
			f.imatge_portada_url, f.actiu, f.notificar_entrenadors,
			(SELECT COUNT(*)::int FROM form_questions q WHERE q.tenant_id = f.tenant_id AND q.form_id = f.id),
			(SELECT COUNT(*)::int FROM form_responses r WHERE r.tenant_id = f.tenant_id AND r.form_id = f.id),
			(SELECT COUNT(*)::int FROM form_responses r WHERE r.tenant_id = f.tenant_id AND r.form_id = f.id AND r.estat = 'pendent'),
			f.created_at, f.updated_at
		FROM forms f
		JOIN tenants t ON t.id = f.tenant_id
		WHERE f.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(f.titol) LIKE $2)
		  AND ($3::boolean IS NULL OR f.actiu = $3)
		ORDER BY f.updated_at DESC, f.created_at DESC
		LIMIT $4 OFFSET $5
	`, tenantID, pattern, f.Actiu, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]FormSummary, 0)
	for rows.Next() {
		var s FormSummary
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.NomWeb, &s.Slug, &s.Titol, &s.Descripcio,
			&s.ImatgePortadaURL, &s.Actiu, &s.NotificarEntrenadors,
			&s.QuestionsCount, &s.ResponsesCount, &s.PendingResponsesCount,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		s.StructureLocked = s.ResponsesCount > 0
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) GetFormByID(ctx context.Context, tenantID, formID string) (FormRecord, error) {
	var rec FormRecord
	err := r.pool.QueryRow(ctx, `
		SELECT
			f.id, f.tenant_id, t.nom_web, f.slug, f.titol, f.descripcio,
			f.imatge_portada_url, f.imatge_portada_key, f.actiu, f.notificar_entrenadors,
			(SELECT COUNT(*)::int FROM form_questions q WHERE q.tenant_id = f.tenant_id AND q.form_id = f.id),
			(SELECT COUNT(*)::int FROM form_responses r WHERE r.tenant_id = f.tenant_id AND r.form_id = f.id),
			(SELECT COUNT(*)::int FROM form_responses r WHERE r.tenant_id = f.tenant_id AND r.form_id = f.id AND r.estat = 'pendent'),
			f.created_at, f.updated_at
		FROM forms f
		JOIN tenants t ON t.id = f.tenant_id
		WHERE f.tenant_id = $1 AND f.id = $2
	`, tenantID, formID).Scan(
		&rec.ID, &rec.TenantID, &rec.NomWeb, &rec.Slug, &rec.Titol, &rec.Descripcio,
		&rec.ImatgePortadaURL, &rec.ImatgePortadaKey, &rec.Actiu, &rec.NotificarEntrenadors,
		&rec.QuestionsCount, &rec.ResponsesCount, &rec.PendingResponsesCount,
		&rec.CreatedAt, &rec.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return FormRecord{}, ErrNotFound
	}
	if err != nil {
		return FormRecord{}, err
	}
	rec.StructureLocked = rec.ResponsesCount > 0

	qs, err := r.listQuestions(ctx, tenantID, formID)
	if err != nil {
		return FormRecord{}, err
	}
	rec.Questions = qs
	rec.QuestionsCount = len(qs)
	return rec, nil
}

func (r *PostgresRepository) GetActiveFormBySlug(ctx context.Context, tenantID, slug string) (FormRecord, error) {
	var formID string
	err := r.pool.QueryRow(ctx, `
		SELECT id FROM forms
		WHERE tenant_id = $1 AND LOWER(slug) = LOWER($2) AND actiu = TRUE
	`, tenantID, slug).Scan(&formID)
	if errors.Is(err, pgx.ErrNoRows) {
		return FormRecord{}, ErrNotFound
	}
	if err != nil {
		return FormRecord{}, err
	}
	return r.GetFormByID(ctx, tenantID, formID)
}

func (r *PostgresRepository) listQuestions(ctx context.Context, tenantID, formID string) ([]FormQuestion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, ordre, pregunta, tipus, opcions, obligatori
		FROM form_questions
		WHERE tenant_id = $1 AND form_id = $2
		ORDER BY ordre ASC, created_at ASC
	`, tenantID, formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	qs := make([]FormQuestion, 0)
	for rows.Next() {
		var q FormQuestion
		var optsRaw []byte
		if err := rows.Scan(&q.ID, &q.Ordre, &q.Pregunta, &q.Tipus, &optsRaw, &q.Obligatori); err != nil {
			return nil, err
		}
		if len(optsRaw) > 0 && string(optsRaw) != "null" {
			if err := json.Unmarshal(optsRaw, &q.Opcions); err != nil {
				return nil, err
			}
		}
		qs = append(qs, q)
	}
	return qs, rows.Err()
}

func (r *PostgresRepository) CreateForm(ctx context.Context, p CreateFormParams) (FormRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return FormRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var formID string
	err = tx.QueryRow(ctx, `
		INSERT INTO forms (tenant_id, slug, titol, descripcio, actiu, notificar_entrenadors)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, p.TenantID, p.Slug, p.Titol, p.Descripcio, p.Actiu, p.NotificarEntrenadors).Scan(&formID)
	if err != nil {
		if isUniqueViolation(err) {
			return FormRecord{}, ErrSlugTaken
		}
		return FormRecord{}, err
	}

	if err := insertQuestionsTx(ctx, tx, p.TenantID, formID, p.Questions); err != nil {
		return FormRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return FormRecord{}, err
	}
	return r.GetFormByID(ctx, p.TenantID, formID)
}

func (r *PostgresRepository) UpdateForm(ctx context.Context, p UpdateFormParams) (FormRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return FormRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE forms
		SET slug = $3,
		    titol = $4,
		    descripcio = $5,
		    actiu = $6,
		    notificar_entrenadors = $7,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, p.TenantID, p.FormID, p.Slug, p.Titol, p.Descripcio, p.Actiu, p.NotificarEntrenadors)
	if err != nil {
		if isUniqueViolation(err) {
			return FormRecord{}, ErrSlugTaken
		}
		return FormRecord{}, err
	}
	if tag.RowsAffected() == 0 {
		return FormRecord{}, ErrNotFound
	}

	if p.UpdateQuestions {
		// Bloquejar la fila del formulari per evitar TOCTOU amb CreateResponse concurrent.
		var lockedID string
		if err := tx.QueryRow(ctx, `
			SELECT id FROM forms WHERE tenant_id = $1 AND id = $2 FOR UPDATE
		`, p.TenantID, p.FormID).Scan(&lockedID); err != nil {
			return FormRecord{}, err
		}

		// Salvaguarda atòmica Q4-B dins la transacció.
		var respCount int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM form_responses WHERE tenant_id = $1 AND form_id = $2
		`, p.TenantID, p.FormID).Scan(&respCount); err != nil {
			return FormRecord{}, err
		}
		if respCount > 0 {
			return FormRecord{}, ErrFormHasResponses
		}

		if _, err := tx.Exec(ctx, `
			DELETE FROM form_questions WHERE tenant_id = $1 AND form_id = $2
		`, p.TenantID, p.FormID); err != nil {
			return FormRecord{}, err
		}
		if err := insertQuestionsTx(ctx, tx, p.TenantID, p.FormID, p.Questions); err != nil {
			return FormRecord{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return FormRecord{}, err
	}
	return r.GetFormByID(ctx, p.TenantID, p.FormID)
}

func insertQuestionsTx(ctx context.Context, tx pgx.Tx, tenantID, formID string, qs []FormQuestion) error {
	for _, q := range qs {
		var optsJSON any
		if len(q.Opcions) > 0 {
			b, err := json.Marshal(q.Opcions)
			if err != nil {
				return err
			}
			optsJSON = b
		}
		if q.ID != "" {
			if _, err := tx.Exec(ctx, `
				INSERT INTO form_questions (id, tenant_id, form_id, ordre, pregunta, tipus, opcions, obligatori)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			`, q.ID, tenantID, formID, q.Ordre, q.Pregunta, q.Tipus, optsJSON, q.Obligatori); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `
				INSERT INTO form_questions (tenant_id, form_id, ordre, pregunta, tipus, opcions, obligatori)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, tenantID, formID, q.Ordre, q.Pregunta, q.Tipus, optsJSON, q.Obligatori); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *PostgresRepository) UpdateFormStatus(ctx context.Context, tenantID, formID string, actiu bool) (FormSummary, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE forms SET actiu = $3, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, formID, actiu)
	if err != nil {
		return FormSummary{}, err
	}
	if tag.RowsAffected() == 0 {
		return FormSummary{}, ErrNotFound
	}
	rec, err := r.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormSummary{}, err
	}
	return rec.FormSummary, nil
}

func (r *PostgresRepository) DeleteForm(ctx context.Context, tenantID, formID string) error {
	var respCount int
	err := r.pool.QueryRow(ctx, `
		SELECT (SELECT COUNT(*)::int FROM form_responses r WHERE r.tenant_id = f.tenant_id AND r.form_id = f.id)
		FROM forms f
		WHERE f.tenant_id = $1 AND f.id = $2
	`, tenantID, formID).Scan(&respCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if respCount > 0 {
		return ErrFormHasResponses
	}

	tag, err := r.pool.Exec(ctx, `
		DELETE FROM forms WHERE tenant_id = $1 AND id = $2
	`, tenantID, formID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return ErrFormHasResponses
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateFormCover(ctx context.Context, tenantID, formID, coverURL, coverKey string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE forms
		SET imatge_portada_url = $3, imatge_portada_key = $4, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, formID, coverURL, coverKey)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ClearFormCover(ctx context.Context, tenantID, formID string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE forms
		SET imatge_portada_url = NULL, imatge_portada_key = NULL, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, formID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CloneForm(ctx context.Context, tenantID, formID string) (FormRecord, error) {
	orig, err := r.GetFormByID(ctx, tenantID, formID)
	if err != nil {
		return FormRecord{}, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return FormRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Genera slug únic dins el tenant.
	baseSlug := truncateSlug(orig.Slug + "-copia")
	candidateSlug := baseSlug
	for i := 2; i < 200; i++ {
		var exists bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM forms WHERE tenant_id = $1 AND LOWER(slug) = LOWER($2))
		`, tenantID, candidateSlug).Scan(&exists); err != nil {
			return FormRecord{}, err
		}
		if !exists {
			break
		}
		suffix := fmt.Sprintf("-%d", i)
		candidateSlug = truncateSlug(baseSlug, len(suffix)) + suffix
	}

	newTitle := orig.Titol + " (còpia)"
	if len([]rune(newTitle)) > 150 {
		runes := []rune(orig.Titol)
		newTitle = string(runes[:142]) + " (còpia)"
	}

	var newID string
	err = tx.QueryRow(ctx, `
		INSERT INTO forms (
			tenant_id, slug, titol, descripcio,
			imatge_portada_url, imatge_portada_key,
			actiu, notificar_entrenadors
		)
		VALUES ($1, $2, $3, $4, $5, $6, FALSE, $7)
		RETURNING id
	`, tenantID, candidateSlug, newTitle, orig.Descripcio, orig.ImatgePortadaURL, orig.ImatgePortadaKey, orig.NotificarEntrenadors).Scan(&newID)
	if err != nil {
		return FormRecord{}, err
	}

	clonedQuestions := make([]FormQuestion, len(orig.Questions))
	for i, q := range orig.Questions {
		clonedQuestions[i] = FormQuestion{
			Ordre:      q.Ordre,
			Pregunta:   q.Pregunta,
			Tipus:      q.Tipus,
			Opcions:    q.Opcions,
			Obligatori: q.Obligatori,
		}
	}
	if err := insertQuestionsTx(ctx, tx, tenantID, newID, clonedQuestions); err != nil {
		return FormRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return FormRecord{}, err
	}
	return r.GetFormByID(ctx, tenantID, newID)
}

func (r *PostgresRepository) ListResponses(ctx context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"
	filterUnassigned := false
	var assignedUUID *string
	if f.AssignedCoachID != nil && *f.AssignedCoachID != "" {
		if *f.AssignedCoachID == AssignedCoachUnassigned {
			filterUnassigned = true
		} else {
			assignedUUID = f.AssignedCoachID
		}
	}

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM form_responses
		WHERE tenant_id = $1 AND form_id = $2
		  AND ($3 = '%%' OR LOWER(nom) LIKE $3 OR LOWER(cognoms) LIKE $3 OR LOWER(email) LIKE $3 OR LOWER(nom || ' ' || cognoms) LIKE $3)
		  AND ($4::text IS NULL OR estat = $4)
		  AND (
		      ($5::boolean = FALSE AND $6::uuid IS NULL)
		      OR ($5::boolean = TRUE AND assigned_coach_id IS NULL)
		      OR ($6::uuid IS NOT NULL AND assigned_coach_id = $6::uuid)
		  )
	`, tenantID, formID, pattern, f.Estat, filterUnassigned, assignedUUID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT id, form_id, tenant_id, nom, cognoms, email, estat,
		       assigned_coach_id, athlete_id, notes_internes, answers, created_at, updated_at
		FROM form_responses
		WHERE tenant_id = $1 AND form_id = $2
		  AND ($3 = '%%' OR LOWER(nom) LIKE $3 OR LOWER(cognoms) LIKE $3 OR LOWER(email) LIKE $3 OR LOWER(nom || ' ' || cognoms) LIKE $3)
		  AND ($4::text IS NULL OR estat = $4)
		  AND (
		      ($5::boolean = FALSE AND $6::uuid IS NULL)
		      OR ($5::boolean = TRUE AND assigned_coach_id IS NULL)
		      OR ($6::uuid IS NOT NULL AND assigned_coach_id = $6::uuid)
		  )
		ORDER BY created_at DESC
		LIMIT $7 OFFSET $8
	`, tenantID, formID, pattern, f.Estat, filterUnassigned, assignedUUID, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := scanResponseRows(rows)
	return items, total, err
}

func (r *PostgresRepository) ListResponsesForExport(ctx context.Context, tenantID, formID string, f ListResponsesFilter) ([]ResponseRecord, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"
	filterUnassigned := false
	var assignedUUID *string
	if f.AssignedCoachID != nil && *f.AssignedCoachID != "" {
		if *f.AssignedCoachID == AssignedCoachUnassigned {
			filterUnassigned = true
		} else {
			assignedUUID = f.AssignedCoachID
		}
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, form_id, tenant_id, nom, cognoms, email, estat,
		       assigned_coach_id, athlete_id, notes_internes, answers, created_at, updated_at
		FROM form_responses
		WHERE tenant_id = $1 AND form_id = $2
		  AND ($3 = '%%' OR LOWER(nom) LIKE $3 OR LOWER(cognoms) LIKE $3 OR LOWER(email) LIKE $3 OR LOWER(nom || ' ' || cognoms) LIKE $3)
		  AND ($4::text IS NULL OR estat = $4)
		  AND (
		      ($5::boolean = FALSE AND $6::uuid IS NULL)
		      OR ($5::boolean = TRUE AND assigned_coach_id IS NULL)
		      OR ($6::uuid IS NOT NULL AND assigned_coach_id = $6::uuid)
		  )
		ORDER BY created_at DESC
	`, tenantID, formID, pattern, f.Estat, filterUnassigned, assignedUUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanResponseRows(rows)
}

func scanResponseRows(rows pgx.Rows) ([]ResponseRecord, error) {
	items := make([]ResponseRecord, 0)
	for rows.Next() {
		var rec ResponseRecord
		var answersRaw []byte
		if err := rows.Scan(
			&rec.ID, &rec.FormID, &rec.TenantID, &rec.Nom, &rec.Cognoms, &rec.Email, &rec.Estat,
			&rec.AssignedCoachID, &rec.AthleteID, &rec.NotesInternes, &answersRaw, &rec.CreatedAt, &rec.UpdatedAt,
		); err != nil {
			return nil, err
		}
		rec.Answers = make(map[string]any)
		if len(answersRaw) > 0 {
			if err := json.Unmarshal(answersRaw, &rec.Answers); err != nil {
				return nil, err
			}
		}
		items = append(items, rec)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetResponseByID(ctx context.Context, tenantID, formID, responseID string) (ResponseRecord, error) {
	var rec ResponseRecord
	var answersRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, form_id, tenant_id, nom, cognoms, email, estat,
		       assigned_coach_id, athlete_id, notes_internes, answers, created_at, updated_at
		FROM form_responses
		WHERE tenant_id = $1 AND form_id = $2 AND id = $3
	`, tenantID, formID, responseID).Scan(
		&rec.ID, &rec.FormID, &rec.TenantID, &rec.Nom, &rec.Cognoms, &rec.Email, &rec.Estat,
		&rec.AssignedCoachID, &rec.AthleteID, &rec.NotesInternes, &answersRaw, &rec.CreatedAt, &rec.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ResponseRecord{}, ErrNotFound
	}
	if err != nil {
		return ResponseRecord{}, err
	}
	rec.Answers = make(map[string]any)
	if len(answersRaw) > 0 {
		if err := json.Unmarshal(answersRaw, &rec.Answers); err != nil {
			return ResponseRecord{}, err
		}
	}
	return rec, nil
}

func (r *PostgresRepository) CreateResponse(ctx context.Context, p CreateResponseParams) (ResponseRecord, error) {
	answersRaw, err := json.Marshal(p.Answers)
	if err != nil {
		return ResponseRecord{}, err
	}

	var id string
	err = r.pool.QueryRow(ctx, `
		INSERT INTO form_responses (tenant_id, form_id, nom, cognoms, email, athlete_id, answers)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, p.TenantID, p.FormID, p.Nom, p.Cognoms, p.Email, p.AthleteID, answersRaw).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return ResponseRecord{}, ErrAlreadySubmitted
		}
		return ResponseRecord{}, err
	}
	return r.GetResponseByID(ctx, p.TenantID, p.FormID, id)
}

func (r *PostgresRepository) UpdateResponse(ctx context.Context, p UpdateResponseParams) (ResponseRecord, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE form_responses
		SET estat = COALESCE($4, estat),
		    assigned_coach_id = CASE WHEN $5::boolean THEN $6::uuid ELSE assigned_coach_id END,
		    notes_internes = COALESCE($7, notes_internes),
		    updated_at = now()
		WHERE tenant_id = $1 AND form_id = $2 AND id = $3
	`, p.TenantID, p.FormID, p.ResponseID, p.Estat, p.HasAssigned, p.AssignedCoachID, p.NotesInternes)
	if err != nil {
		return ResponseRecord{}, err
	}
	if tag.RowsAffected() == 0 {
		return ResponseRecord{}, ErrNotFound
	}
	return r.GetResponseByID(ctx, p.TenantID, p.FormID, p.ResponseID)
}

func (r *PostgresRepository) LinkResponseAthlete(ctx context.Context, tenantID, formID, responseID, athleteID string) (ResponseRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ResponseRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentAthlete *string
	err = tx.QueryRow(ctx, `
		SELECT athlete_id FROM form_responses
		WHERE tenant_id = $1 AND form_id = $2 AND id = $3
		FOR UPDATE
	`, tenantID, formID, responseID).Scan(&currentAthlete)
	if errors.Is(err, pgx.ErrNoRows) {
		return ResponseRecord{}, ErrNotFound
	}
	if err != nil {
		return ResponseRecord{}, err
	}
	if currentAthlete != nil && *currentAthlete != "" {
		return ResponseRecord{}, ErrResponseAlreadyLinked
	}

	if _, err := tx.Exec(ctx, `
		UPDATE form_responses
		SET athlete_id = $4, estat = 'acceptat', updated_at = now()
		WHERE tenant_id = $1 AND form_id = $2 AND id = $3
	`, tenantID, formID, responseID, athleteID); err != nil {
		return ResponseRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ResponseRecord{}, err
	}
	return r.GetResponseByID(ctx, tenantID, formID, responseID)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
