package academy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	// Categories
	ListCategories(ctx context.Context, tenantID string, onlyPublished bool) ([]AcademyCategory, error)
	GetCategoryByID(ctx context.Context, tenantID, categoryID string) (AcademyCategory, error)
	CreateCategory(ctx context.Context, tenantID, nom string, ordre *int) (AcademyCategory, error)
	UpdateCategory(ctx context.Context, tenantID, categoryID, nom string, ordre *int) (AcademyCategory, error)
	ReorderCategories(ctx context.Context, tenantID string, categoryIDs []string) error
	DeleteCategory(ctx context.Context, tenantID, categoryID string) error

	// Tags
	ListTags(ctx context.Context, tenantID string, onlyPublished bool) ([]string, error)

	// Lessons
	ListLessons(ctx context.Context, tenantID string, f ListLessonsFilter) ([]LessonRecord, int, error)
	GetLessonByID(ctx context.Context, tenantID, lessonID string) (LessonRecord, error)
	CreateLesson(ctx context.Context, tenantID string, req CreateLessonRequest, tags []string) (LessonRecord, error)
	UpdateLesson(ctx context.Context, tenantID, lessonID string, req UpdateLessonRequest, tags []string) (LessonRecord, error)
	UpdateLessonPublish(ctx context.Context, tenantID, lessonID string, publicada bool) (LessonRecord, error)
	ReorderLessons(ctx context.Context, tenantID string, lessonIDs []string) (int, error)
	DeleteLesson(ctx context.Context, tenantID, lessonID string) ([]string, error)

	// Checklist
	ListChecklistItems(ctx context.Context, tenantID, lessonID string) ([]LessonChecklistItem, error)

	// Cover
	SetLessonCover(ctx context.Context, tenantID, lessonID, url, key string) (*string, error)
	ClearLessonCover(ctx context.Context, tenantID, lessonID string) (*string, error)

	// Gallery images
	ListImages(ctx context.Context, tenantID, lessonID string) ([]LessonImageRecord, error)
	CreateImage(ctx context.Context, tenantID, lessonID, url, key string, peu *string) (LessonImageRecord, error)
	UpdateImage(ctx context.Context, tenantID, lessonID, imageID string, peu *string) (LessonImageRecord, error)
	ReorderImages(ctx context.Context, tenantID, lessonID string, imageIDs []string) error
	DeleteImage(ctx context.Context, tenantID, lessonID, imageID string) (string, error)

	// Documents
	ListDocuments(ctx context.Context, tenantID, lessonID string) ([]LessonDocumentRecord, error)
	CreateDocument(ctx context.Context, tenantID, lessonID, nomFitxer, url, key, mimeType string, sizeBytes int64) (LessonDocumentRecord, error)
	ReorderDocuments(ctx context.Context, tenantID, lessonID string, documentIDs []string) error
	DeleteDocument(ctx context.Context, tenantID, lessonID, documentID string) (string, error)

	// Videos & upload tokens
	ListVideos(ctx context.Context, tenantID, lessonID string) ([]LessonVideoRecord, error)
	GetVideoByID(ctx context.Context, tenantID, lessonID, videoID string) (LessonVideoRecord, error)
	CreateVideo(ctx context.Context, tenantID, lessonID string, v LessonVideoRecord) (LessonVideoRecord, error)
	UpdateVideo(ctx context.Context, tenantID, lessonID, videoID, titol string, externalURL, embedURL, playbackURL *string) (LessonVideoRecord, error)
	ReorderVideos(ctx context.Context, tenantID, lessonID string, videoIDs []string) error
	DeleteVideo(ctx context.Context, tenantID, lessonID, videoID string) (*string, error)

	CreateVideoUploadToken(ctx context.Context, rec VideoUploadTokenRecord) (VideoUploadTokenRecord, error)
	GetVideoUploadToken(ctx context.Context, tenantID, lessonID, tokenID string) (VideoUploadTokenRecord, error)
	ConsumeVideoUploadTokenAndCreateVideo(ctx context.Context, tenantID, lessonID, tokenID, titol, playbackURL string, sizeBytes int64) (LessonVideoRecord, error)

	// Progress (coach & athlete)
	GetProgressCountersByLessons(ctx context.Context, tenantID string, lessonIDs, athleteIDs []string) (map[string]LessonProgressCounters, error)
	ListLessonProgressRows(ctx context.Context, tenantID, lessonID string, athleteIDs []string) (map[string]AthleteLessonProgressRow, error)
	ListAthleteCatalogRecords(ctx context.Context, tenantID, athleteID string, f AthleteCatalogFilter) ([]LessonRecord, map[string]AthleteLessonProgressRow, AthleteCatalogSummary, int, error)
	MarkLessonViewed(ctx context.Context, tenantID, lessonID, athleteID string, now time.Time) (AthleteLessonProgressRow, error)
	SetLessonCompletion(ctx context.Context, tenantID, lessonID, athleteID string, completed bool, now time.Time) (AthleteLessonProgressRow, error)
	ListAthleteChecklistCompletedIDs(ctx context.Context, tenantID, lessonID, athleteID string) (map[string]bool, error)
	SetChecklistItemState(ctx context.Context, tenantID, lessonID, itemID, athleteID string, completed bool, now time.Time) (int, int, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isFKViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// --- Categories ---

func (r *PostgresRepository) ListCategories(ctx context.Context, tenantID string, onlyPublished bool) ([]AcademyCategory, error) {
	countFilter := "l.categoria_id = c.id AND l.tenant_id = c.tenant_id"
	if onlyPublished {
		countFilter += " AND l.publicada = TRUE"
	}
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT c.id, c.nom, c.ordre, COUNT(l.id)::int AS lessons_count, c.created_at, c.updated_at
		FROM academy_categories c
		LEFT JOIN academy_lessons l ON %s
		WHERE c.tenant_id = $1
		GROUP BY c.id
		ORDER BY c.ordre ASC, LOWER(c.nom) ASC
	`, countFilter), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]AcademyCategory, 0)
	for rows.Next() {
		var c AcademyCategory
		if err := rows.Scan(&c.ID, &c.Nom, &c.Ordre, &c.LessonsCount, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetCategoryByID(ctx context.Context, tenantID, categoryID string) (AcademyCategory, error) {
	var c AcademyCategory
	err := r.pool.QueryRow(ctx, `
		SELECT c.id, c.nom, c.ordre, COUNT(l.id)::int AS lessons_count, c.created_at, c.updated_at
		FROM academy_categories c
		LEFT JOIN academy_lessons l ON l.categoria_id = c.id AND l.tenant_id = c.tenant_id
		WHERE c.tenant_id = $1 AND c.id = $2
		GROUP BY c.id
	`, tenantID, categoryID).Scan(&c.ID, &c.Nom, &c.Ordre, &c.LessonsCount, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AcademyCategory{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) CreateCategory(ctx context.Context, tenantID, nom string, ordre *int) (AcademyCategory, error) {
	var ord int
	if ordre != nil {
		ord = *ordre
	} else {
		if err := r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_categories WHERE tenant_id = $1`, tenantID).Scan(&ord); err != nil {
			return AcademyCategory{}, err
		}
	}
	var c AcademyCategory
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_categories (tenant_id, nom, ordre)
		VALUES ($1, $2, $3)
		RETURNING id, nom, ordre, 0, created_at, updated_at
	`, tenantID, nom, ord).Scan(&c.ID, &c.Nom, &c.Ordre, &c.LessonsCount, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return AcademyCategory{}, ErrCategoryNameTaken
		}
		return AcademyCategory{}, err
	}
	return c, nil
}

func (r *PostgresRepository) UpdateCategory(ctx context.Context, tenantID, categoryID, nom string, ordre *int) (AcademyCategory, error) {
	var err error
	var tag pgconn.CommandTag
	if ordre != nil {
		tag, err = r.pool.Exec(ctx, `
			UPDATE academy_categories
			SET nom = $3, ordre = $4, updated_at = now()
			WHERE tenant_id = $1 AND id = $2
		`, tenantID, categoryID, nom, *ordre)
	} else {
		tag, err = r.pool.Exec(ctx, `
			UPDATE academy_categories
			SET nom = $3, updated_at = now()
			WHERE tenant_id = $1 AND id = $2
		`, tenantID, categoryID, nom)
	}
	if err != nil {
		if isUniqueViolation(err) {
			return AcademyCategory{}, ErrCategoryNameTaken
		}
		return AcademyCategory{}, err
	}
	if tag.RowsAffected() == 0 {
		return AcademyCategory{}, ErrNotFound
	}
	return r.GetCategoryByID(ctx, tenantID, categoryID)
}

func (r *PostgresRepository) ReorderCategories(ctx context.Context, tenantID string, categoryIDs []string) error {
	return r.reorderTable(ctx, "academy_categories", tenantID, "", "", categoryIDs)
}

func (r *PostgresRepository) DeleteCategory(ctx context.Context, tenantID, categoryID string) error {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM academy_lessons WHERE tenant_id = $1 AND categoria_id = $2
	`, tenantID, categoryID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrCategoryHasLessons
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM academy_categories WHERE tenant_id = $1 AND id = $2`, tenantID, categoryID)
	if err != nil {
		if isFKViolation(err) {
			return ErrCategoryHasLessons
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Tags ---

func (r *PostgresRepository) ListTags(ctx context.Context, tenantID string, onlyPublished bool) ([]string, error) {
	query := `
		SELECT DISTINCT t.tag
		FROM academy_lessons l
		CROSS JOIN UNNEST(l.tags) AS t(tag)
		WHERE l.tenant_id = $1
	`
	if onlyPublished {
		query += ` AND l.publicada = TRUE`
	}
	query += ` ORDER BY t.tag ASC`

	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		out = append(out, tag)
	}
	return out, rows.Err()
}

// --- Lessons ---

const lessonSelectSQL = `
	SELECT
		l.id,
		l.tenant_id,
		l.categoria_id,
		c.nom,
		l.titol,
		l.descripcio,
		l.tags,
		l.ordre,
		l.publicada,
		l.portada_url,
		l.portada_key,
		(SELECT COUNT(*)::int FROM academy_lesson_videos v WHERE v.lesson_id = l.id AND v.tenant_id = l.tenant_id),
		(SELECT COUNT(*)::int FROM academy_lesson_images i WHERE i.lesson_id = l.id AND i.tenant_id = l.tenant_id),
		(SELECT COUNT(*)::int FROM academy_lesson_documents d WHERE d.lesson_id = l.id AND d.tenant_id = l.tenant_id),
		(SELECT COUNT(*)::int FROM academy_lesson_checklist_items ch WHERE ch.lesson_id = l.id AND ch.tenant_id = l.tenant_id),
		l.created_at,
		l.updated_at
	FROM academy_lessons l
	JOIN academy_categories c ON c.id = l.categoria_id AND c.tenant_id = l.tenant_id
`

func scanLessonRecord(row pgx.Row) (LessonRecord, error) {
	var rec LessonRecord
	err := row.Scan(
		&rec.ID,
		&rec.TenantID,
		&rec.CategoriaID,
		&rec.CategoriaNom,
		&rec.Titol,
		&rec.Descripcio,
		&rec.Tags,
		&rec.Ordre,
		&rec.Publicada,
		&rec.PortadaURL,
		&rec.PortadaKey,
		&rec.VideosCount,
		&rec.ImagesCount,
		&rec.DocumentsCount,
		&rec.ChecklistCount,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	)
	if rec.Tags == nil {
		rec.Tags = []string{}
	}
	return rec, err
}

func (r *PostgresRepository) ListLessons(ctx context.Context, tenantID string, f ListLessonsFilter) ([]LessonRecord, int, error) {
	where := []string{"l.tenant_id = $1"}
	args := []any{tenantID}
	idx := 2

	if s := strings.TrimSpace(f.Search); s != "" {
		where = append(where, fmt.Sprintf("(LOWER(l.titol) LIKE $%d OR LOWER(l.descripcio) LIKE $%d)", idx, idx))
		args = append(args, "%"+strings.ToLower(s)+"%")
		idx++
	}
	if f.CategoriaID != nil && *f.CategoriaID != "" {
		where = append(where, fmt.Sprintf("l.categoria_id = $%d", idx))
		args = append(args, *f.CategoriaID)
		idx++
	}
	if t := strings.TrimSpace(strings.ToLower(f.Tag)); t != "" {
		where = append(where, fmt.Sprintf("$%d = ANY(l.tags)", idx))
		args = append(args, t)
		idx++
	}
	if f.Publicada != nil {
		where = append(where, fmt.Sprintf("l.publicada = $%d", idx))
		args = append(args, *f.Publicada)
		idx++
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM academy_lessons l WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "l.ordre ASC, l.created_at DESC"
	if f.Sort == "updated_at" {
		orderBy = "l.updated_at DESC, l.ordre ASC"
	}

	limitArg := idx
	offsetArg := idx + 1
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)

	rows, err := r.pool.Query(ctx, lessonSelectSQL+` WHERE `+whereSQL+` ORDER BY `+orderBy+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, limitArg, offsetArg), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]LessonRecord, 0)
	for rows.Next() {
		rec, err := scanLessonRecord(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, rec)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) GetLessonByID(ctx context.Context, tenantID, lessonID string) (LessonRecord, error) {
	rec, err := scanLessonRecord(r.pool.QueryRow(ctx, lessonSelectSQL+` WHERE l.tenant_id = $1 AND l.id = $2`, tenantID, lessonID))
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) CreateLesson(ctx context.Context, tenantID string, req CreateLessonRequest, tags []string) (LessonRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return LessonRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ord int
	if req.Ordre != nil {
		ord = *req.Ordre
	} else {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_lessons WHERE tenant_id = $1`, tenantID).Scan(&ord); err != nil {
			return LessonRecord{}, err
		}
	}
	publicada := false
	if req.Publicada != nil {
		publicada = *req.Publicada
	}

	var lessonID string
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lessons (tenant_id, categoria_id, titol, descripcio, tags, ordre, publicada)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, tenantID, req.CategoriaID, req.Titol, req.Descripcio, tags, ord, publicada).Scan(&lessonID)
	if err != nil {
		if isFKViolation(err) {
			return LessonRecord{}, ErrNotFound
		}
		return LessonRecord{}, err
	}

	for i, item := range req.ChecklistItems {
		if _, err := tx.Exec(ctx, `
			INSERT INTO academy_lesson_checklist_items (tenant_id, lesson_id, text, ordre)
			VALUES ($1, $2, $3, $4)
		`, tenantID, lessonID, item.Text, i); err != nil {
			return LessonRecord{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return LessonRecord{}, err
	}
	return r.GetLessonByID(ctx, tenantID, lessonID)
}

func (r *PostgresRepository) UpdateLesson(ctx context.Context, tenantID, lessonID string, req UpdateLessonRequest, tags []string) (LessonRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return LessonRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingOrdre int
	var existingPublicada bool
	err = tx.QueryRow(ctx, `
		SELECT ordre, publicada FROM academy_lessons WHERE tenant_id = $1 AND id = $2
	`, tenantID, lessonID).Scan(&existingOrdre, &existingPublicada)
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonRecord{}, ErrNotFound
	}
	if err != nil {
		return LessonRecord{}, err
	}

	ord := existingOrdre
	if req.Ordre != nil {
		ord = *req.Ordre
	}
	publicada := existingPublicada
	if req.Publicada != nil {
		publicada = *req.Publicada
	}

	if _, err := tx.Exec(ctx, `
		UPDATE academy_lessons
		SET categoria_id = $3, titol = $4, descripcio = $5, tags = $6, ordre = $7, publicada = $8, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, lessonID, req.CategoriaID, req.Titol, req.Descripcio, tags, ord, publicada); err != nil {
		return LessonRecord{}, err
	}

	if req.ChecklistItems != nil {
		items := *req.ChecklistItems
		rows, err := tx.Query(ctx, `
			SELECT id FROM academy_lesson_checklist_items WHERE tenant_id = $1 AND lesson_id = $2
		`, tenantID, lessonID)
		if err != nil {
			return LessonRecord{}, err
		}
		existingIDs := make(map[string]bool)
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return LessonRecord{}, err
			}
			existingIDs[id] = true
		}
		rows.Close()

		keepIDs := make(map[string]bool, len(items))
		for i, item := range items {
			if item.ID != nil && existingIDs[*item.ID] && !keepIDs[*item.ID] {
				keepIDs[*item.ID] = true
				if _, err := tx.Exec(ctx, `
					UPDATE academy_lesson_checklist_items
					SET text = $4, ordre = $5
					WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
				`, tenantID, lessonID, *item.ID, item.Text, i); err != nil {
					return LessonRecord{}, err
				}
			} else {
				var newID string
				if err := tx.QueryRow(ctx, `
					INSERT INTO academy_lesson_checklist_items (tenant_id, lesson_id, text, ordre)
					VALUES ($1, $2, $3, $4)
					RETURNING id
				`, tenantID, lessonID, item.Text, i).Scan(&newID); err != nil {
					return LessonRecord{}, err
				}
				keepIDs[newID] = true
			}
		}

		for id := range existingIDs {
			if !keepIDs[id] {
				if _, err := tx.Exec(ctx, `
					DELETE FROM academy_lesson_checklist_items WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
				`, tenantID, lessonID, id); err != nil {
					return LessonRecord{}, err
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return LessonRecord{}, err
	}
	return r.GetLessonByID(ctx, tenantID, lessonID)
}

func (r *PostgresRepository) UpdateLessonPublish(ctx context.Context, tenantID, lessonID string, publicada bool) (LessonRecord, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE academy_lessons SET publicada = $3, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, lessonID, publicada)
	if err != nil {
		return LessonRecord{}, err
	}
	if tag.RowsAffected() == 0 {
		return LessonRecord{}, ErrNotFound
	}
	return r.GetLessonByID(ctx, tenantID, lessonID)
}

func (r *PostgresRepository) ReorderLessons(ctx context.Context, tenantID string, lessonIDs []string) (int, error) {
	if err := r.reorderTable(ctx, "academy_lessons", tenantID, "", "", lessonIDs); err != nil {
		return 0, err
	}
	return len(lessonIDs), nil
}

func (r *PostgresRepository) DeleteLesson(ctx context.Context, tenantID, lessonID string) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var coverKey *string
	err = tx.QueryRow(ctx, `SELECT portada_key FROM academy_lessons WHERE tenant_id = $1 AND id = $2`, tenantID, lessonID).Scan(&coverKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0)
	if coverKey != nil && *coverKey != "" {
		keys = append(keys, *coverKey)
	}
	for _, q := range []string{
		`SELECT r2_key FROM academy_lesson_images WHERE tenant_id = $1 AND lesson_id = $2`,
		`SELECT r2_key FROM academy_lesson_documents WHERE tenant_id = $1 AND lesson_id = $2`,
		`SELECT r2_key FROM academy_lesson_videos WHERE tenant_id = $1 AND lesson_id = $2 AND r2_key IS NOT NULL`,
	} {
		rows, err := tx.Query(ctx, q, tenantID, lessonID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return nil, err
			}
			if k != "" {
				keys = append(keys, k)
			}
		}
		rows.Close()
	}

	if _, err := tx.Exec(ctx, `DELETE FROM academy_lessons WHERE tenant_id = $1 AND id = $2`, tenantID, lessonID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return keys, nil
}

// --- Checklist ---

func (r *PostgresRepository) ListChecklistItems(ctx context.Context, tenantID, lessonID string) ([]LessonChecklistItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, text, ordre
		FROM academy_lesson_checklist_items
		WHERE tenant_id = $1 AND lesson_id = $2
		ORDER BY ordre ASC, created_at ASC
	`, tenantID, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]LessonChecklistItem, 0)
	for rows.Next() {
		var it LessonChecklistItem
		if err := rows.Scan(&it.ID, &it.Text, &it.Ordre); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// --- Cover ---

func (r *PostgresRepository) SetLessonCover(ctx context.Context, tenantID, lessonID, url, key string) (*string, error) {
	var oldKey *string
	err := r.pool.QueryRow(ctx, `SELECT portada_key FROM academy_lessons WHERE tenant_id = $1 AND id = $2`, tenantID, lessonID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, `
		UPDATE academy_lessons SET portada_url = $3, portada_key = $4, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, lessonID, url, key); err != nil {
		return nil, err
	}
	return oldKey, nil
}

func (r *PostgresRepository) ClearLessonCover(ctx context.Context, tenantID, lessonID string) (*string, error) {
	var oldKey *string
	err := r.pool.QueryRow(ctx, `SELECT portada_key FROM academy_lessons WHERE tenant_id = $1 AND id = $2`, tenantID, lessonID).Scan(&oldKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, `
		UPDATE academy_lessons SET portada_url = NULL, portada_key = NULL, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, lessonID); err != nil {
		return nil, err
	}
	return oldKey, nil
}

// --- Gallery Images ---

func (r *PostgresRepository) ListImages(ctx context.Context, tenantID, lessonID string) ([]LessonImageRecord, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, lesson_id, url, r2_key, peu, ordre, created_at
		FROM academy_lesson_images
		WHERE tenant_id = $1 AND lesson_id = $2
		ORDER BY ordre ASC, created_at ASC
	`, tenantID, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]LessonImageRecord, 0)
	for rows.Next() {
		var it LessonImageRecord
		if err := rows.Scan(&it.ID, &it.LessonID, &it.URL, &it.R2Key, &it.Peu, &it.Ordre, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateImage(ctx context.Context, tenantID, lessonID, url, key string, peu *string) (LessonImageRecord, error) {
	var ord int
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_lesson_images WHERE tenant_id = $1 AND lesson_id = $2
	`, tenantID, lessonID).Scan(&ord); err != nil {
		return LessonImageRecord{}, err
	}
	var it LessonImageRecord
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_lesson_images (tenant_id, lesson_id, url, r2_key, peu, ordre)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, lesson_id, url, r2_key, peu, ordre, created_at
	`, tenantID, lessonID, url, key, peu, ord).Scan(&it.ID, &it.LessonID, &it.URL, &it.R2Key, &it.Peu, &it.Ordre, &it.CreatedAt)
	if err != nil {
		return LessonImageRecord{}, err
	}
	return it, nil
}

func (r *PostgresRepository) UpdateImage(ctx context.Context, tenantID, lessonID, imageID string, peu *string) (LessonImageRecord, error) {
	var it LessonImageRecord
	err := r.pool.QueryRow(ctx, `
		UPDATE academy_lesson_images
		SET peu = $4
		WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
		RETURNING id, lesson_id, url, r2_key, peu, ordre, created_at
	`, tenantID, lessonID, imageID, peu).Scan(&it.ID, &it.LessonID, &it.URL, &it.R2Key, &it.Peu, &it.Ordre, &it.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonImageRecord{}, ErrNotFound
	}
	return it, err
}

func (r *PostgresRepository) ReorderImages(ctx context.Context, tenantID, lessonID string, imageIDs []string) error {
	return r.reorderTable(ctx, "academy_lesson_images", tenantID, "lesson_id", lessonID, imageIDs)
}

func (r *PostgresRepository) DeleteImage(ctx context.Context, tenantID, lessonID, imageID string) (string, error) {
	var key string
	err := r.pool.QueryRow(ctx, `
		DELETE FROM academy_lesson_images WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3 RETURNING r2_key
	`, tenantID, lessonID, imageID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return key, err
}

// --- Documents ---

func (r *PostgresRepository) ListDocuments(ctx context.Context, tenantID, lessonID string) ([]LessonDocumentRecord, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, lesson_id, nom_fitxer, url, r2_key, mime_type, mida_bytes, ordre, created_at
		FROM academy_lesson_documents
		WHERE tenant_id = $1 AND lesson_id = $2
		ORDER BY ordre ASC, created_at ASC
	`, tenantID, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]LessonDocumentRecord, 0)
	for rows.Next() {
		var it LessonDocumentRecord
		if err := rows.Scan(&it.ID, &it.LessonID, &it.NomFitxer, &it.URL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateDocument(ctx context.Context, tenantID, lessonID, nomFitxer, url, key, mimeType string, sizeBytes int64) (LessonDocumentRecord, error) {
	var ord int
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_lesson_documents WHERE tenant_id = $1 AND lesson_id = $2
	`, tenantID, lessonID).Scan(&ord); err != nil {
		return LessonDocumentRecord{}, err
	}
	var it LessonDocumentRecord
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_lesson_documents (tenant_id, lesson_id, nom_fitxer, url, r2_key, mime_type, mida_bytes, ordre)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, lesson_id, nom_fitxer, url, r2_key, mime_type, mida_bytes, ordre, created_at
	`, tenantID, lessonID, nomFitxer, url, key, mimeType, sizeBytes, ord).Scan(
		&it.ID, &it.LessonID, &it.NomFitxer, &it.URL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt,
	)
	if err != nil {
		return LessonDocumentRecord{}, err
	}
	return it, nil
}

func (r *PostgresRepository) ReorderDocuments(ctx context.Context, tenantID, lessonID string, documentIDs []string) error {
	return r.reorderTable(ctx, "academy_lesson_documents", tenantID, "lesson_id", lessonID, documentIDs)
}

func (r *PostgresRepository) DeleteDocument(ctx context.Context, tenantID, lessonID, documentID string) (string, error) {
	var key string
	err := r.pool.QueryRow(ctx, `
		DELETE FROM academy_lesson_documents WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3 RETURNING r2_key
	`, tenantID, lessonID, documentID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return key, err
}

// --- Videos & Upload Tokens ---

func (r *PostgresRepository) ListVideos(ctx context.Context, tenantID, lessonID string) ([]LessonVideoRecord, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
		FROM academy_lesson_videos
		WHERE tenant_id = $1 AND lesson_id = $2
		ORDER BY ordre ASC, created_at ASC
	`, tenantID, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]LessonVideoRecord, 0)
	for rows.Next() {
		var it LessonVideoRecord
		if err := rows.Scan(&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetVideoByID(ctx context.Context, tenantID, lessonID, videoID string) (LessonVideoRecord, error) {
	var it LessonVideoRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
		FROM academy_lesson_videos
		WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
	`, tenantID, lessonID, videoID).Scan(&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonVideoRecord{}, ErrNotFound
	}
	return it, err
}

func (r *PostgresRepository) CreateVideo(ctx context.Context, tenantID, lessonID string, v LessonVideoRecord) (LessonVideoRecord, error) {
	var ord int
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_lesson_videos WHERE tenant_id = $1 AND lesson_id = $2
	`, tenantID, lessonID).Scan(&ord); err != nil {
		return LessonVideoRecord{}, err
	}
	var it LessonVideoRecord
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_lesson_videos (tenant_id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
	`, tenantID, lessonID, v.Titol, v.Source, v.ExternalURL, v.EmbedURL, v.PlaybackURL, v.R2Key, v.MimeType, v.MidaBytes, ord).Scan(
		&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt,
	)
	if err != nil {
		return LessonVideoRecord{}, err
	}
	return it, nil
}

func (r *PostgresRepository) UpdateVideo(ctx context.Context, tenantID, lessonID, videoID, titol string, externalURL, embedURL, playbackURL *string) (LessonVideoRecord, error) {
	var it LessonVideoRecord
	var err error
	if externalURL != nil && embedURL != nil && playbackURL != nil {
		err = r.pool.QueryRow(ctx, `
			UPDATE academy_lesson_videos
			SET titol = $4, external_url = $5, embed_url = $6, playback_url = $7
			WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
			RETURNING id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
		`, tenantID, lessonID, videoID, titol, *externalURL, *embedURL, *playbackURL).Scan(
			&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt,
		)
	} else {
		err = r.pool.QueryRow(ctx, `
			UPDATE academy_lesson_videos
			SET titol = $4
			WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
			RETURNING id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
		`, tenantID, lessonID, videoID, titol).Scan(
			&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt,
		)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonVideoRecord{}, ErrNotFound
	}
	return it, err
}

func (r *PostgresRepository) ReorderVideos(ctx context.Context, tenantID, lessonID string, videoIDs []string) error {
	return r.reorderTable(ctx, "academy_lesson_videos", tenantID, "lesson_id", lessonID, videoIDs)
}

func (r *PostgresRepository) DeleteVideo(ctx context.Context, tenantID, lessonID, videoID string) (*string, error) {
	var key *string
	err := r.pool.QueryRow(ctx, `
		DELETE FROM academy_lesson_videos WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3 RETURNING r2_key
	`, tenantID, lessonID, videoID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return key, err
}

func (r *PostgresRepository) CreateVideoUploadToken(ctx context.Context, rec VideoUploadTokenRecord) (VideoUploadTokenRecord, error) {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_video_upload_tokens (id, tenant_id, lesson_id, titol, r2_key, mime_type, expected_size_bytes, mode, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at
	`, rec.ID, rec.TenantID, rec.LessonID, rec.Titol, rec.R2Key, rec.MimeType, rec.ExpectedSizeBytes, rec.Mode, rec.ExpiresAt).Scan(&rec.CreatedAt)
	return rec, err
}

func (r *PostgresRepository) GetVideoUploadToken(ctx context.Context, tenantID, lessonID, tokenID string) (VideoUploadTokenRecord, error) {
	var rec VideoUploadTokenRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, lesson_id, titol, r2_key, mime_type, expected_size_bytes, mode, expires_at, consumed_at, created_at
		FROM academy_video_upload_tokens
		WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
	`, tenantID, lessonID, tokenID).Scan(
		&rec.ID, &rec.TenantID, &rec.LessonID, &rec.Titol, &rec.R2Key,
		&rec.MimeType, &rec.ExpectedSizeBytes, &rec.Mode, &rec.ExpiresAt, &rec.ConsumedAt, &rec.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return VideoUploadTokenRecord{}, ErrNotFound
	}
	return rec, err
}

func (r *PostgresRepository) ConsumeVideoUploadTokenAndCreateVideo(ctx context.Context, tenantID, lessonID, tokenID, titol, playbackURL string, sizeBytes int64) (LessonVideoRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return LessonVideoRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var tok VideoUploadTokenRecord
	err = tx.QueryRow(ctx, `
		SELECT id, titol, r2_key, mime_type, expires_at, consumed_at
		FROM academy_video_upload_tokens
		WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3
		FOR UPDATE
	`, tenantID, lessonID, tokenID).Scan(&tok.ID, &tok.Titol, &tok.R2Key, &tok.MimeType, &tok.ExpiresAt, &tok.ConsumedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LessonVideoRecord{}, ErrNotFound
	}
	if err != nil {
		return LessonVideoRecord{}, err
	}
	if tok.ConsumedAt != nil || time.Now().UTC().After(tok.ExpiresAt) {
		return LessonVideoRecord{}, ErrUploadTokenInvalid
	}

	if _, err := tx.Exec(ctx, `
		UPDATE academy_video_upload_tokens SET consumed_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, tokenID); err != nil {
		return LessonVideoRecord{}, err
	}

	finalTitle := tok.Titol
	if strings.TrimSpace(titol) != "" {
		finalTitle = strings.TrimSpace(titol)
	}

	var ord int
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(ordre) + 1, 0) FROM academy_lesson_videos WHERE tenant_id = $1 AND lesson_id = $2
	`, tenantID, lessonID).Scan(&ord); err != nil {
		return LessonVideoRecord{}, err
	}

	var it LessonVideoRecord
	err = tx.QueryRow(ctx, `
		INSERT INTO academy_lesson_videos (tenant_id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre)
		VALUES ($1, $2, $3, 'r2', NULL, NULL, $4, $5, $6, $7, $8)
		RETURNING id, lesson_id, titol, source, external_url, embed_url, playback_url, r2_key, mime_type, mida_bytes, ordre, created_at
	`, tenantID, lessonID, finalTitle, playbackURL, tok.R2Key, tok.MimeType, sizeBytes, ord).Scan(
		&it.ID, &it.LessonID, &it.Titol, &it.Source, &it.ExternalURL, &it.EmbedURL, &it.PlaybackURL, &it.R2Key, &it.MimeType, &it.MidaBytes, &it.Ordre, &it.CreatedAt,
	)
	if err != nil {
		return LessonVideoRecord{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return LessonVideoRecord{}, err
	}
	return it, nil
}

// --- Progress ---

func (r *PostgresRepository) GetProgressCountersByLessons(ctx context.Context, tenantID string, lessonIDs, athleteIDs []string) (map[string]LessonProgressCounters, error) {
	total := len(athleteIDs)
	out := make(map[string]LessonProgressCounters, len(lessonIDs))
	for _, id := range lessonIDs {
		out[id] = LessonProgressCounters{
			ActiveAthletesCount: total,
			PendingCount:        total,
		}
	}
	if len(lessonIDs) == 0 || total == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			lesson_id,
			COUNT(*) FILTER (WHERE first_viewed_at IS NOT NULL OR completed = TRUE)::int AS viewed_count,
			COUNT(*) FILTER (WHERE completed = TRUE)::int AS completed_count
		FROM academy_athlete_progress
		WHERE tenant_id = $1 AND lesson_id = ANY($2::uuid[]) AND athlete_id = ANY($3::uuid[])
		GROUP BY lesson_id
	`, tenantID, lessonIDs, athleteIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var lid string
		var viewed, completed int
		if err := rows.Scan(&lid, &viewed, &completed); err != nil {
			return nil, err
		}
		pending := total - viewed
		if pending < 0 {
			pending = 0
		}
		out[lid] = LessonProgressCounters{
			ActiveAthletesCount: total,
			ViewedCount:         viewed,
			CompletedCount:      completed,
			PendingCount:        pending,
		}
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListLessonProgressRows(ctx context.Context, tenantID, lessonID string, athleteIDs []string) (map[string]AthleteLessonProgressRow, error) {
	out := make(map[string]AthleteLessonProgressRow, len(athleteIDs))
	if len(athleteIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.lesson_id,
			p.athlete_id,
			p.first_viewed_at,
			p.last_viewed_at,
			p.completed,
			p.completed_at
		FROM academy_athlete_progress p
		WHERE p.tenant_id = $1 AND p.lesson_id = $2 AND p.athlete_id = ANY($3::uuid[])
	`, tenantID, lessonID, athleteIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var row AthleteLessonProgressRow
		if err := rows.Scan(&row.LessonID, &row.AthleteID, &row.FirstViewedAt, &row.LastViewedAt, &row.Completed, &row.CompletedAt); err != nil {
			return nil, err
		}
		out[row.AthleteID] = row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	cRows, err := r.pool.Query(ctx, `
		SELECT athlete_id, COUNT(*) FILTER (WHERE completed = TRUE)::int
		FROM academy_athlete_checklist_progress
		WHERE tenant_id = $1 AND lesson_id = $2 AND athlete_id = ANY($3::uuid[])
		GROUP BY athlete_id
	`, tenantID, lessonID, athleteIDs)
	if err != nil {
		return nil, err
	}
	defer cRows.Close()
	for cRows.Next() {
		var aid string
		var cnt int
		if err := cRows.Scan(&aid, &cnt); err != nil {
			return nil, err
		}
		cur := out[aid]
		cur.LessonID = lessonID
		cur.AthleteID = aid
		cur.ChecklistCompletedCount = cnt
		out[aid] = cur
	}
	return out, cRows.Err()
}

func (r *PostgresRepository) ListAthleteCatalogRecords(ctx context.Context, tenantID, athleteID string, f AthleteCatalogFilter) ([]LessonRecord, map[string]AthleteLessonProgressRow, AthleteCatalogSummary, int, error) {
	var summary AthleteCatalogSummary
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(l.id)::int AS total_published,
			COUNT(l.id) FILTER (WHERE p.first_viewed_at IS NOT NULL OR COALESCE(p.completed, FALSE) = TRUE)::int AS viewed_count,
			COUNT(l.id) FILTER (WHERE COALESCE(p.completed, FALSE) = TRUE)::int AS completed_count
		FROM academy_lessons l
		LEFT JOIN academy_athlete_progress p
			ON p.lesson_id = l.id AND p.tenant_id = l.tenant_id AND p.athlete_id = $2
		WHERE l.tenant_id = $1 AND l.publicada = TRUE
	`, tenantID, athleteID).Scan(&summary.TotalPublished, &summary.ViewedCount, &summary.CompletedCount)
	if err != nil {
		return nil, nil, AthleteCatalogSummary{}, 0, err
	}

	where := []string{"l.tenant_id = $1", "l.publicada = TRUE"}
	args := []any{tenantID, athleteID}
	idx := 3

	if s := strings.TrimSpace(f.Search); s != "" {
		where = append(where, fmt.Sprintf("(LOWER(l.titol) LIKE $%d OR LOWER(l.descripcio) LIKE $%d)", idx, idx))
		args = append(args, "%"+strings.ToLower(s)+"%")
		idx++
	}
	if f.CategoriaID != nil && *f.CategoriaID != "" {
		where = append(where, fmt.Sprintf("l.categoria_id = $%d", idx))
		args = append(args, *f.CategoriaID)
		idx++
	}
	if t := strings.TrimSpace(strings.ToLower(f.Tag)); t != "" {
		where = append(where, fmt.Sprintf("$%d = ANY(l.tags)", idx))
		args = append(args, t)
		idx++
	}
	switch f.Estat {
	case StatusCompleted:
		where = append(where, "COALESCE(p.completed, FALSE) = TRUE")
	case StatusViewed:
		where = append(where, "COALESCE(p.completed, FALSE) = FALSE AND p.first_viewed_at IS NOT NULL")
	case StatusPending:
		where = append(where, "COALESCE(p.completed, FALSE) = FALSE AND p.first_viewed_at IS NULL")
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM academy_lessons l
		LEFT JOIN academy_athlete_progress p
			ON p.lesson_id = l.id AND p.tenant_id = l.tenant_id AND p.athlete_id = $2
		WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, nil, AthleteCatalogSummary{}, 0, err
	}

	limitArg := idx
	offsetArg := idx + 1
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)

	rows, err := r.pool.Query(ctx, `
		SELECT
			l.id, l.tenant_id, l.categoria_id, c.nom, l.titol, l.descripcio, l.tags, l.ordre, l.publicada,
			l.portada_url, l.portada_key,
			(SELECT COUNT(*)::int FROM academy_lesson_videos v WHERE v.lesson_id = l.id AND v.tenant_id = l.tenant_id),
			(SELECT COUNT(*)::int FROM academy_lesson_images i WHERE i.lesson_id = l.id AND i.tenant_id = l.tenant_id),
			(SELECT COUNT(*)::int FROM academy_lesson_documents d WHERE d.lesson_id = l.id AND d.tenant_id = l.tenant_id),
			(SELECT COUNT(*)::int FROM academy_lesson_checklist_items ch WHERE ch.lesson_id = l.id AND ch.tenant_id = l.tenant_id),
			l.created_at, l.updated_at,
			p.first_viewed_at, p.last_viewed_at, COALESCE(p.completed, FALSE), p.completed_at,
			(SELECT COUNT(*)::int FROM academy_athlete_checklist_progress cp WHERE cp.lesson_id = l.id AND cp.tenant_id = l.tenant_id AND cp.athlete_id = $2 AND cp.completed = TRUE)
		FROM academy_lessons l
		JOIN academy_categories c ON c.id = l.categoria_id AND c.tenant_id = l.tenant_id
		LEFT JOIN academy_athlete_progress p ON p.lesson_id = l.id AND p.tenant_id = l.tenant_id AND p.athlete_id = $2
		WHERE `+whereSQL+fmt.Sprintf(` ORDER BY l.ordre ASC, l.created_at DESC LIMIT $%d OFFSET $%d`, limitArg, offsetArg), args...)
	if err != nil {
		return nil, nil, AthleteCatalogSummary{}, 0, err
	}
	defer rows.Close()

	lessons := make([]LessonRecord, 0)
	progressMap := make(map[string]AthleteLessonProgressRow)
	for rows.Next() {
		var rec LessonRecord
		var pr AthleteLessonProgressRow
		if err := rows.Scan(
			&rec.ID, &rec.TenantID, &rec.CategoriaID, &rec.CategoriaNom, &rec.Titol, &rec.Descripcio,
			&rec.Tags, &rec.Ordre, &rec.Publicada, &rec.PortadaURL, &rec.PortadaKey,
			&rec.VideosCount, &rec.ImagesCount, &rec.DocumentsCount, &rec.ChecklistCount,
			&rec.CreatedAt, &rec.UpdatedAt,
			&pr.FirstViewedAt, &pr.LastViewedAt, &pr.Completed, &pr.CompletedAt, &pr.ChecklistCompletedCount,
		); err != nil {
			return nil, nil, AthleteCatalogSummary{}, 0, err
		}
		if rec.Tags == nil {
			rec.Tags = []string{}
		}
		pr.LessonID = rec.ID
		pr.AthleteID = athleteID
		lessons = append(lessons, rec)
		progressMap[rec.ID] = pr
	}
	return lessons, progressMap, summary, total, rows.Err()
}

func (r *PostgresRepository) MarkLessonViewed(ctx context.Context, tenantID, lessonID, athleteID string, now time.Time) (AthleteLessonProgressRow, error) {
	var pr AthleteLessonProgressRow
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_athlete_progress (tenant_id, lesson_id, athlete_id, first_viewed_at, last_viewed_at, completed, updated_at)
		VALUES ($1, $2, $3, $4, $4, FALSE, $4)
		ON CONFLICT (tenant_id, lesson_id, athlete_id) DO UPDATE
		SET
			first_viewed_at = COALESCE(academy_athlete_progress.first_viewed_at, EXCLUDED.first_viewed_at),
			last_viewed_at = EXCLUDED.last_viewed_at,
			updated_at = EXCLUDED.updated_at
		RETURNING lesson_id, athlete_id, first_viewed_at, last_viewed_at, completed, completed_at
	`, tenantID, lessonID, athleteID, now).Scan(&pr.LessonID, &pr.AthleteID, &pr.FirstViewedAt, &pr.LastViewedAt, &pr.Completed, &pr.CompletedAt)
	return pr, err
}

func (r *PostgresRepository) SetLessonCompletion(ctx context.Context, tenantID, lessonID, athleteID string, completed bool, now time.Time) (AthleteLessonProgressRow, error) {
	var completedAt *time.Time
	if completed {
		t := now
		completedAt = &t
	}
	var pr AthleteLessonProgressRow
	err := r.pool.QueryRow(ctx, `
		INSERT INTO academy_athlete_progress (tenant_id, lesson_id, athlete_id, first_viewed_at, last_viewed_at, completed, completed_at, updated_at)
		VALUES ($1, $2, $3, $4, $4, $5, $6, $4)
		ON CONFLICT (tenant_id, lesson_id, athlete_id) DO UPDATE
		SET
			first_viewed_at = COALESCE(academy_athlete_progress.first_viewed_at, EXCLUDED.first_viewed_at),
			last_viewed_at = EXCLUDED.last_viewed_at,
			completed = EXCLUDED.completed,
			completed_at = EXCLUDED.completed_at,
			updated_at = EXCLUDED.updated_at
		RETURNING lesson_id, athlete_id, first_viewed_at, last_viewed_at, completed, completed_at
	`, tenantID, lessonID, athleteID, now, completed, completedAt).Scan(&pr.LessonID, &pr.AthleteID, &pr.FirstViewedAt, &pr.LastViewedAt, &pr.Completed, &pr.CompletedAt)
	if err != nil {
		return AthleteLessonProgressRow{}, err
	}
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM academy_athlete_checklist_progress
		WHERE tenant_id = $1 AND lesson_id = $2 AND athlete_id = $3 AND completed = TRUE
	`, tenantID, lessonID, athleteID).Scan(&pr.ChecklistCompletedCount); err != nil {
		return AthleteLessonProgressRow{}, err
	}
	return pr, nil
}

func (r *PostgresRepository) ListAthleteChecklistCompletedIDs(ctx context.Context, tenantID, lessonID, athleteID string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT checklist_item_id
		FROM academy_athlete_checklist_progress
		WHERE tenant_id = $1 AND lesson_id = $2 AND athlete_id = $3 AND completed = TRUE
	`, tenantID, lessonID, athleteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (r *PostgresRepository) SetChecklistItemState(ctx context.Context, tenantID, lessonID, itemID, athleteID string, completed bool, now time.Time) (int, int, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM academy_lesson_checklist_items WHERE tenant_id = $1 AND lesson_id = $2 AND id = $3)
	`, tenantID, lessonID, itemID).Scan(&exists); err != nil {
		return 0, 0, err
	}
	if !exists {
		return 0, 0, ErrNotFound
	}

	if _, err := r.pool.Exec(ctx, `
		INSERT INTO academy_athlete_checklist_progress (tenant_id, lesson_id, checklist_item_id, athlete_id, completed, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id, checklist_item_id, athlete_id) DO UPDATE
		SET completed = EXCLUDED.completed, updated_at = EXCLUDED.updated_at
	`, tenantID, lessonID, itemID, athleteID, completed, now); err != nil {
		return 0, 0, err
	}

	var completedCount, totalCount int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM academy_lesson_checklist_items WHERE tenant_id = $1 AND lesson_id = $2`, tenantID, lessonID).Scan(&totalCount); err != nil {
		return 0, 0, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM academy_athlete_checklist_progress WHERE tenant_id = $1 AND lesson_id = $2 AND athlete_id = $3 AND completed = TRUE`, tenantID, lessonID, athleteID).Scan(&completedCount); err != nil {
		return 0, 0, err
	}
	return completedCount, totalCount, nil
}

// --- Helper de reordenació transaccional ---

func (r *PostgresRepository) reorderTable(ctx context.Context, table, tenantID, parentCol, parentID string, ids []string) error {
	// Només taules fixes internes (mai entrada d'usuari).
	switch table {
	case "academy_categories", "academy_lessons", "academy_lesson_images", "academy_lesson_documents", "academy_lesson_videos":
	default:
		return errors.New("unsupported reorder table")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for i, id := range ids {
		var tag pgconn.CommandTag
		if parentCol != "" {
			tag, err = tx.Exec(ctx, fmt.Sprintf(`UPDATE %s SET ordre = $4 WHERE tenant_id = $1 AND %s = $2 AND id = $3`, table, parentCol), tenantID, parentID, id, i)
		} else {
			tag, err = tx.Exec(ctx, fmt.Sprintf(`UPDATE %s SET ordre = $3 WHERE tenant_id = $1 AND id = $2`, table), tenantID, id, i)
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
	}
	return tx.Commit(ctx)
}
