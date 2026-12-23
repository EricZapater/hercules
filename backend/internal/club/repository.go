package club

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

func computeSpotsRemaining(limit *int, count int) *int {
	if limit == nil {
		return nil
	}
	rem := *limit - count
	if rem < 0 {
		rem = 0
	}
	return &rem
}

func (r *PostgresRepository) ListEvents(
	ctx context.Context,
	tenantID, userID string,
	includeDrafts bool,
	filter ListEventsFilter,
) (ClubEventListResponse, error) {
	where := []string{"e.tenant_id = $1"}
	args := []any{tenantID}
	argIdx := 2

	if !includeDrafts {
		where = append(where, "e.estat <> 'esborrany'")
	}

	if s := strings.TrimSpace(filter.Search); s != "" {
		where = append(where, fmt.Sprintf("(e.titol ILIKE $%d OR COALESCE(e.punt_trobada, '') ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+s+"%")
		argIdx++
	}
	if filter.Tipus != "" {
		where = append(where, fmt.Sprintf("e.tipus = $%d", argIdx))
		args = append(args, filter.Tipus)
		argIdx++
	}
	if filter.Estat != "" {
		where = append(where, fmt.Sprintf("e.estat = $%d", argIdx))
		args = append(args, filter.Estat)
		argIdx++
	}
	if filter.Esport != "" {
		where = append(where, fmt.Sprintf("e.esport = $%d", argIdx))
		args = append(args, filter.Esport)
		argIdx++
	}

	orderBy := "e.data_hora DESC, e.created_at DESC"
	switch filter.Scope {
	case ScopePropers:
		where = append(where, "e.data_hora >= now()")
		orderBy = "e.data_hora ASC, e.created_at ASC"
	case ScopePassats:
		where = append(where, "e.data_hora < now()")
		orderBy = "e.data_hora DESC, e.created_at DESC"
	case ScopeTots:
		orderBy = "e.data_hora DESC, e.created_at DESC"
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM club_events e WHERE %s`, whereSQL)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ClubEventListResponse{}, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	listArgs := append(append([]any{}, args...), userID, filter.PageSize, offset)
	userIdx := argIdx
	limitIdx := argIdx + 1
	offsetIdx := argIdx + 2

	query := fmt.Sprintf(`
		SELECT
			e.id, e.tipus, e.titol, e.esport, e.data_hora, e.punt_trobada,
			e.limit_places, e.portada_url, e.estat, e.created_at, e.updated_at,
			(SELECT COUNT(*) FROM club_event_registrations r WHERE r.tenant_id = e.tenant_id AND r.event_id = e.id) AS reg_count,
			(SELECT EXISTS(SELECT 1 FROM club_event_modalities m WHERE m.tenant_id = e.tenant_id AND m.event_id = e.id AND m.gpx_r2_key IS NOT NULL)) AS has_gpx,
			mr.id, mr.modality_id, mm.nom, mm.color_hex, mr.created_at
		FROM club_events e
		LEFT JOIN club_event_registrations mr
			ON mr.tenant_id = e.tenant_id AND mr.event_id = e.id AND mr.user_id = $%d
		LEFT JOIN club_event_modalities mm
			ON mm.tenant_id = e.tenant_id AND mm.id = mr.modality_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, userIdx, whereSQL, orderBy, limitIdx, offsetIdx)

	rows, err := r.pool.Query(ctx, query, listArgs...)
	if err != nil {
		return ClubEventListResponse{}, err
	}
	defer rows.Close()

	items := make([]ClubEventSummary, 0)
	eventIDs := make([]string, 0)
	for rows.Next() {
		var (
			ev           ClubEventSummary
			myRegID      *string
			myModID      *string
			myModNom     *string
			myModColor   *string
			myRegCreated *time.Time
		)
		if err := rows.Scan(
			&ev.ID, &ev.Tipus, &ev.Titol, &ev.Esport, &ev.DataHora, &ev.PuntTrobada,
			&ev.LimitPlaces, &ev.PortadaURL, &ev.Estat, &ev.CreatedAt, &ev.UpdatedAt,
			&ev.RegistrationsCount, &ev.HasGPX,
			&myRegID, &myModID, &myModNom, &myModColor, &myRegCreated,
		); err != nil {
			return ClubEventListResponse{}, err
		}
		ev.SpotsRemaining = computeSpotsRemaining(ev.LimitPlaces, ev.RegistrationsCount)
		ev.Modalities = make([]ClubModalitySummary, 0)
		if myRegID != nil && myModID != nil && myModNom != nil && myModColor != nil && myRegCreated != nil {
			ev.MyRegistration = &MyClubRegistration{
				ID:               *myRegID,
				ModalityID:       *myModID,
				ModalityNom:      *myModNom,
				ModalityColorHex: *myModColor,
				CreatedAt:        *myRegCreated,
			}
		}
		items = append(items, ev)
		eventIDs = append(eventIDs, ev.ID)
	}
	if err := rows.Err(); err != nil {
		return ClubEventListResponse{}, err
	}

	if len(eventIDs) > 0 {
		modRows, err := r.pool.Query(ctx, `
			SELECT
				m.event_id, m.id, m.nom, m.color_hex, m.distancia_km::float8, m.desnivell_positiu,
				m.nivell, (m.gpx_r2_key IS NOT NULL) AS has_gpx, m.ordre
			FROM club_event_modalities m
			WHERE m.tenant_id = $1 AND m.event_id = ANY($2::uuid[])
			ORDER BY m.ordre ASC, m.created_at ASC
		`, tenantID, eventIDs)
		if err != nil {
			return ClubEventListResponse{}, err
		}
		defer modRows.Close()

		byEvent := make(map[string][]ClubModalitySummary, len(eventIDs))
		for modRows.Next() {
			var evID string
			var ms ClubModalitySummary
			if err := modRows.Scan(
				&evID, &ms.ID, &ms.Nom, &ms.ColorHex, &ms.DistanciaKm, &ms.DesnivellPositiu,
				&ms.Nivell, &ms.HasGPX, &ms.Ordre,
			); err != nil {
				return ClubEventListResponse{}, err
			}
			byEvent[evID] = append(byEvent[evID], ms)
		}
		if err := modRows.Err(); err != nil {
			return ClubEventListResponse{}, err
		}
		for i := range items {
			if mods, ok := byEvent[items[i].ID]; ok {
				items[i].Modalities = mods
			}
		}
	}

	return ClubEventListResponse{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (r *PostgresRepository) GetEvent(
	ctx context.Context,
	tenantID, eventID, userID string,
	includeDraft bool,
) (ClubEventDetail, error) {
	query := `
		SELECT
			e.id, e.tipus, e.titol, e.descripcio, e.esport, e.data_hora, e.punt_trobada,
			e.google_maps_url, e.limit_places, e.portada_url, e.estat, e.created_at, e.updated_at,
			(SELECT COUNT(*) FROM club_event_registrations r WHERE r.tenant_id = e.tenant_id AND r.event_id = e.id) AS reg_count,
			mr.id, mr.modality_id, mm.nom, mm.color_hex, mr.created_at
		FROM club_events e
		LEFT JOIN club_event_registrations mr
			ON mr.tenant_id = e.tenant_id AND mr.event_id = e.id AND mr.user_id = $3
		LEFT JOIN club_event_modalities mm
			ON mm.tenant_id = e.tenant_id AND mm.id = mr.modality_id
		WHERE e.tenant_id = $1 AND e.id = $2
	`
	if !includeDraft {
		query += " AND e.estat <> 'esborrany'"
	}

	var (
		ev           ClubEventDetail
		myRegID      *string
		myModID      *string
		myModNom     *string
		myModColor   *string
		myRegCreated *time.Time
	)
	err := r.pool.QueryRow(ctx, query, tenantID, eventID, userID).Scan(
		&ev.ID, &ev.Tipus, &ev.Titol, &ev.Descripcio, &ev.Esport, &ev.DataHora, &ev.PuntTrobada,
		&ev.GoogleMapsURL, &ev.LimitPlaces, &ev.PortadaURL, &ev.Estat, &ev.CreatedAt, &ev.UpdatedAt,
		&ev.RegistrationsCount,
		&myRegID, &myModID, &myModNom, &myModColor, &myRegCreated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubEventDetail{}, ErrNotFound
		}
		return ClubEventDetail{}, err
	}
	ev.SpotsRemaining = computeSpotsRemaining(ev.LimitPlaces, ev.RegistrationsCount)
	if myRegID != nil && myModID != nil && myModNom != nil && myModColor != nil && myRegCreated != nil {
		ev.MyRegistration = &MyClubRegistration{
			ID:               *myRegID,
			ModalityID:       *myModID,
			ModalityNom:      *myModNom,
			ModalityColorHex: *myModColor,
			CreatedAt:        *myRegCreated,
		}
	}

	mods, err := r.listModalities(ctx, r.pool, tenantID, eventID)
	if err != nil {
		return ClubEventDetail{}, err
	}
	ev.Modalities = mods
	return ev, nil
}

type queryable interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *PostgresRepository) listModalities(ctx context.Context, q queryable, tenantID, eventID string) ([]ClubEventModality, error) {
	rows, err := q.Query(ctx, `
		SELECT
			m.id, m.event_id, m.nom, m.color_hex, m.distancia_km::float8, m.desnivell_positiu,
			m.nivell, m.enllac_extern, m.gpx_filename, m.gpx_size_bytes, m.gpx_url,
			(m.gpx_r2_key IS NOT NULL) AS has_gpx, m.has_elevation, m.ordre,
			(SELECT COUNT(*) FROM club_event_registrations r WHERE r.tenant_id = m.tenant_id AND r.modality_id = m.id) AS reg_count,
			m.created_at, m.updated_at
		FROM club_event_modalities m
		WHERE m.tenant_id = $1 AND m.event_id = $2
		ORDER BY m.ordre ASC, m.created_at ASC
	`, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	mods := make([]ClubEventModality, 0)
	for rows.Next() {
		var m ClubEventModality
		if err := rows.Scan(
			&m.ID, &m.EventID, &m.Nom, &m.ColorHex, &m.DistanciaKm, &m.DesnivellPositiu,
			&m.Nivell, &m.EnllacExtern, &m.GPXFilename, &m.GPXSizeBytes, &m.GPXURL,
			&m.HasGPX, &m.HasElevation, &m.Ordre, &m.RegistrationsCount,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		mods = append(mods, m)
	}
	return mods, rows.Err()
}

func (r *PostgresRepository) CreateEvent(ctx context.Context, tenantID, userID string, req CreateClubEventRequest) (ClubEventDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubEventDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventID string
	err = tx.QueryRow(ctx, `
		INSERT INTO club_events (
			tenant_id, tipus, titol, descripcio, esport, data_hora,
			punt_trobada, google_maps_url, limit_places, estat
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, tenantID, req.Tipus, req.Titol, req.Descripcio, req.Esport, req.DataHora,
		req.PuntTrobada, req.GoogleMapsURL, req.LimitPlaces, req.Estat,
	).Scan(&eventID)
	if err != nil {
		return ClubEventDetail{}, err
	}

	for i, m := range req.Modalities {
		ordre := i
		if m.Ordre != nil {
			ordre = *m.Ordre
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO club_event_modalities (
				tenant_id, event_id, nom, color_hex, distancia_km, desnivell_positiu,
				nivell, enllac_extern, ordre
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, tenantID, eventID, m.Nom, m.ColorHex, m.DistanciaKm, m.DesnivellPositiu, m.Nivell, m.EnllacExtern, ordre)
		if err != nil {
			return ClubEventDetail{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return ClubEventDetail{}, err
	}

	return r.GetEvent(ctx, tenantID, eventID, userID, true)
}

func (r *PostgresRepository) UpdateEvent(ctx context.Context, tenantID, eventID, userID string, req UpdateClubEventRequest) (ClubEventDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubEventDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingID string
	if err := tx.QueryRow(ctx, `SELECT id FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&existingID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubEventDetail{}, ErrNotFound
		}
		return ClubEventDetail{}, err
	}

	if req.Estat == EventStatusOberta {
		var modCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&modCount); err != nil {
			return ClubEventDetail{}, err
		}
		if modCount == 0 {
			return ClubEventDetail{}, ErrEventRequiresModality
		}
	}

	if req.LimitPlaces != nil {
		var regCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_registrations WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&regCount); err != nil {
			return ClubEventDetail{}, err
		}
		if *req.LimitPlaces < regCount {
			return ClubEventDetail{}, ErrLimitBelowRegistrations
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE club_events
		SET tipus = $3, titol = $4, descripcio = $5, esport = $6, data_hora = $7,
			punt_trobada = $8, google_maps_url = $9, limit_places = $10, estat = $11, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, eventID, req.Tipus, req.Titol, req.Descripcio, req.Esport, req.DataHora,
		req.PuntTrobada, req.GoogleMapsURL, req.LimitPlaces, req.Estat,
	)
	if err != nil {
		return ClubEventDetail{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ClubEventDetail{}, err
	}

	return r.GetEvent(ctx, tenantID, eventID, userID, true)
}

func (r *PostgresRepository) UpdateEventStatus(ctx context.Context, tenantID, eventID, userID, estat string) (ClubEventDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubEventDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingID string
	if err := tx.QueryRow(ctx, `SELECT id FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&existingID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubEventDetail{}, ErrNotFound
		}
		return ClubEventDetail{}, err
	}

	if estat == EventStatusOberta {
		var modCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&modCount); err != nil {
			return ClubEventDetail{}, err
		}
		if modCount == 0 {
			return ClubEventDetail{}, ErrEventRequiresModality
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE club_events SET estat = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, eventID, estat); err != nil {
		return ClubEventDetail{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ClubEventDetail{}, err
	}

	return r.GetEvent(ctx, tenantID, eventID, userID, true)
}

func (r *PostgresRepository) DeleteEvent(ctx context.Context, tenantID, eventID string) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var coverKey *string
	if err := tx.QueryRow(ctx, `SELECT portada_key FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&coverKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var regCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_registrations WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&regCount); err != nil {
		return nil, err
	}
	if regCount > 0 {
		return nil, ErrEventHasRegistrations
	}

	keys := make([]string, 0)
	if coverKey != nil && *coverKey != "" {
		keys = append(keys, *coverKey)
	}

	rows, err := tx.Query(ctx, `SELECT gpx_r2_key FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2 AND gpx_r2_key IS NOT NULL`, tenantID, eventID)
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

	if _, err := tx.Exec(ctx, `DELETE FROM club_events WHERE tenant_id = $1 AND id = $2`, tenantID, eventID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *PostgresRepository) UpdateEventCover(ctx context.Context, tenantID, eventID, url, key string) (*string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prevKey *string
	if err := tx.QueryRow(ctx, `SELECT portada_key FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&prevKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE club_events SET portada_url = $3, portada_key = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, eventID, url, key); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return prevKey, nil
}

func (r *PostgresRepository) ClearEventCover(ctx context.Context, tenantID, eventID string) (*string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prevKey *string
	if err := tx.QueryRow(ctx, `SELECT portada_key FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&prevKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE club_events SET portada_url = NULL, portada_key = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, eventID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return prevKey, nil
}

func (r *PostgresRepository) CreateModality(ctx context.Context, tenantID, eventID string, req CreateClubModalityRequest) (ClubEventModality, error) {
	var exists string
	if err := r.pool.QueryRow(ctx, `SELECT id FROM club_events WHERE tenant_id = $1 AND id = $2`, tenantID, eventID).Scan(&exists); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubEventModality{}, ErrNotFound
		}
		return ClubEventModality{}, err
	}

	ordre := 0
	if req.Ordre != nil {
		ordre = *req.Ordre
	} else {
		_ = r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(ordre) + 1, 0) FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&ordre)
	}

	var m ClubEventModality
	err := r.pool.QueryRow(ctx, `
		INSERT INTO club_event_modalities (
			tenant_id, event_id, nom, color_hex, distancia_km, desnivell_positiu,
			nivell, enllac_extern, ordre
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, event_id, nom, color_hex, distancia_km::float8, desnivell_positiu,
			nivell, enllac_extern, gpx_filename, gpx_size_bytes, gpx_url,
			(gpx_r2_key IS NOT NULL), has_elevation, ordre, 0, created_at, updated_at
	`, tenantID, eventID, req.Nom, req.ColorHex, req.DistanciaKm, req.DesnivellPositiu, req.Nivell, req.EnllacExtern, ordre).Scan(
		&m.ID, &m.EventID, &m.Nom, &m.ColorHex, &m.DistanciaKm, &m.DesnivellPositiu,
		&m.Nivell, &m.EnllacExtern, &m.GPXFilename, &m.GPXSizeBytes, &m.GPXURL,
		&m.HasGPX, &m.HasElevation, &m.Ordre, &m.RegistrationsCount, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return ClubEventModality{}, err
	}
	return m, nil
}

func (r *PostgresRepository) UpdateModality(ctx context.Context, tenantID, eventID, modalityID string, req UpdateClubModalityRequest) (ClubEventModality, error) {
	var m ClubEventModality
	query := `
		UPDATE club_event_modalities
		SET nom = $4, color_hex = $5, distancia_km = $6, desnivell_positiu = $7,
			nivell = $8, enllac_extern = $9, ordre = COALESCE($10, ordre), updated_at = now()
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
		RETURNING id, event_id, nom, color_hex, distancia_km::float8, desnivell_positiu,
			nivell, enllac_extern, gpx_filename, gpx_size_bytes, gpx_url,
			(gpx_r2_key IS NOT NULL), has_elevation, ordre,
			(SELECT COUNT(*) FROM club_event_registrations r WHERE r.tenant_id = $1 AND r.modality_id = $3),
			created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, query, tenantID, eventID, modalityID,
		req.Nom, req.ColorHex, req.DistanciaKm, req.DesnivellPositiu, req.Nivell, req.EnllacExtern, req.Ordre,
	).Scan(
		&m.ID, &m.EventID, &m.Nom, &m.ColorHex, &m.DistanciaKm, &m.DesnivellPositiu,
		&m.Nivell, &m.EnllacExtern, &m.GPXFilename, &m.GPXSizeBytes, &m.GPXURL,
		&m.HasGPX, &m.HasElevation, &m.Ordre, &m.RegistrationsCount, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubEventModality{}, ErrNotFound
		}
		return ClubEventModality{}, err
	}
	return m, nil
}

func (r *PostgresRepository) ReorderModalities(ctx context.Context, tenantID, eventID string, modalityIDs []string) ([]ClubEventModality, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingID string
	if err := tx.QueryRow(ctx, `SELECT id FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&existingID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	for idx, mid := range modalityIDs {
		tag, err := tx.Exec(ctx, `
			UPDATE club_event_modalities SET ordre = $4, updated_at = now()
			WHERE tenant_id = $1 AND event_id = $2 AND id = $3
		`, tenantID, eventID, mid, idx)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, ErrNotFound
		}
	}

	mods, err := r.listModalities(ctx, tx, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return mods, nil
}

func (r *PostgresRepository) DeleteModality(ctx context.Context, tenantID, eventID, modalityID string) (*string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventStatus string
	if err := tx.QueryRow(ctx, `SELECT estat FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&eventStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var gpxKey *string
	if err := tx.QueryRow(ctx, `SELECT gpx_r2_key FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2 AND id = $3 FOR UPDATE`, tenantID, eventID, modalityID).Scan(&gpxKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var regCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_registrations WHERE tenant_id = $1 AND modality_id = $2`, tenantID, modalityID).Scan(&regCount); err != nil {
		return nil, err
	}
	if regCount > 0 {
		return nil, ErrModalityHasRegistrations
	}

	if eventStatus == EventStatusOberta {
		var modCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2`, tenantID, eventID).Scan(&modCount); err != nil {
			return nil, err
		}
		if modCount <= 1 {
			return nil, ErrEventRequiresModality
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM club_event_modalities WHERE tenant_id = $1 AND event_id = $2 AND id = $3`, tenantID, eventID, modalityID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return gpxKey, nil
}

func (r *PostgresRepository) UpdateModalityGPX(
	ctx context.Context,
	tenantID, eventID, modalityID string,
	gpxURL, gpxKey, filename string,
	sizeBytes int64,
	track StoredGPXTrack,
) (*string, UploadModalityGPXResponse, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, UploadModalityGPXResponse{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		prevKey *string
		curDist *float64
		curElev *int
	)
	err = tx.QueryRow(ctx, `
		SELECT gpx_r2_key, distancia_km::float8, desnivell_positiu
		FROM club_event_modalities
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
		FOR UPDATE
	`, tenantID, eventID, modalityID).Scan(&prevKey, &curDist, &curElev)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, UploadModalityGPXResponse{}, ErrNotFound
		}
		return nil, UploadModalityGPXResponse{}, err
	}

	autoDist := false
	newDist := curDist
	if curDist == nil {
		d := track.Summary.DistanceKm
		newDist = &d
		autoDist = true
	}

	autoElev := false
	newElev := curElev
	if curElev == nil && track.Summary.ElevationGainM != nil {
		g := *track.Summary.ElevationGainM
		newElev = &g
		autoElev = true
	}

	trackJSON, err := json.Marshal(track)
	if err != nil {
		return nil, UploadModalityGPXResponse{}, err
	}

	var m ClubEventModality
	err = tx.QueryRow(ctx, `
		UPDATE club_event_modalities
		SET gpx_url = $4, gpx_r2_key = $5, gpx_filename = $6, gpx_size_bytes = $7,
			gpx_track_json = $8, has_elevation = $9,
			distancia_km = $10, desnivell_positiu = $11, updated_at = now()
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
		RETURNING id, event_id, nom, color_hex, distancia_km::float8, desnivell_positiu,
			nivell, enllac_extern, gpx_filename, gpx_size_bytes, gpx_url,
			(gpx_r2_key IS NOT NULL), has_elevation, ordre,
			(SELECT COUNT(*) FROM club_event_registrations r WHERE r.tenant_id = $1 AND r.modality_id = $3),
			created_at, updated_at
	`, tenantID, eventID, modalityID, gpxURL, gpxKey, filename, sizeBytes, trackJSON, track.Summary.HasElevation, newDist, newElev).Scan(
		&m.ID, &m.EventID, &m.Nom, &m.ColorHex, &m.DistanciaKm, &m.DesnivellPositiu,
		&m.Nivell, &m.EnllacExtern, &m.GPXFilename, &m.GPXSizeBytes, &m.GPXURL,
		&m.HasGPX, &m.HasElevation, &m.Ordre, &m.RegistrationsCount, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, UploadModalityGPXResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, UploadModalityGPXResponse{}, err
	}

	return prevKey, UploadModalityGPXResponse{
		Modality:                m,
		AutoFilledDistance:      autoDist,
		AutoFilledElevationGain: autoElev,
	}, nil
}

func (r *PostgresRepository) ClearModalityGPX(ctx context.Context, tenantID, eventID, modalityID string) (*string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prevKey *string
	if err := tx.QueryRow(ctx, `
		SELECT gpx_r2_key FROM club_event_modalities
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3 FOR UPDATE
	`, tenantID, eventID, modalityID).Scan(&prevKey); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE club_event_modalities
		SET gpx_url = NULL, gpx_r2_key = NULL, gpx_filename = NULL, gpx_size_bytes = NULL,
			gpx_track_json = NULL, has_elevation = FALSE, updated_at = now()
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
	`, tenantID, eventID, modalityID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return prevKey, nil
}

func (r *PostgresRepository) GetModalityGPXRecord(ctx context.Context, tenantID, eventID, modalityID string) (ModalityGPXRecord, error) {
	var (
		rec       ModalityGPXRecord
		trackJSON []byte
	)
	err := r.pool.QueryRow(ctx, `
		SELECT e.estat, m.id, m.nom, m.color_hex, m.gpx_r2_key, m.gpx_filename, m.gpx_track_json
		FROM club_event_modalities m
		INNER JOIN club_events e ON e.tenant_id = m.tenant_id AND e.id = m.event_id
		WHERE m.tenant_id = $1 AND m.event_id = $2 AND m.id = $3
	`, tenantID, eventID, modalityID).Scan(
		&rec.EventStatus, &rec.ModalityID, &rec.Nom, &rec.ColorHex, &rec.GPXKey, &rec.GPXFilename, &trackJSON,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModalityGPXRecord{}, ErrNotFound
		}
		return ModalityGPXRecord{}, err
	}
	if len(trackJSON) > 0 {
		var tr StoredGPXTrack
		if err := json.Unmarshal(trackJSON, &tr); err != nil {
			return ModalityGPXRecord{}, err
		}
		rec.Track = &tr
	}
	return rec, nil
}

func (r *PostgresRepository) ListRegistrations(
	ctx context.Context,
	tenantID, eventID string,
	includeDraft bool,
	modalityID string,
) (ClubRegistrationListResponse, error) {
	var (
		eventStatus string
		limitPlaces *int
	)
	eventQuery := `SELECT estat, limit_places FROM club_events WHERE tenant_id = $1 AND id = $2`
	if !includeDraft {
		eventQuery += ` AND estat <> 'esborrany'`
	}
	if err := r.pool.QueryRow(ctx, eventQuery, tenantID, eventID).Scan(&eventStatus, &limitPlaces); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubRegistrationListResponse{}, ErrNotFound
		}
		return ClubRegistrationListResponse{}, err
	}
	_ = eventStatus

	// Recomptes globals per modalitat
	countRows, err := r.pool.Query(ctx, `
		SELECT m.id, m.nom, m.color_hex, COUNT(r.id)::int AS cnt
		FROM club_event_modalities m
		LEFT JOIN club_event_registrations r
			ON r.tenant_id = m.tenant_id AND r.modality_id = m.id
		WHERE m.tenant_id = $1 AND m.event_id = $2
		GROUP BY m.id, m.nom, m.color_hex, m.ordre, m.created_at
		ORDER BY m.ordre ASC, m.created_at ASC
	`, tenantID, eventID)
	if err != nil {
		return ClubRegistrationListResponse{}, err
	}
	defer countRows.Close()

	byModality := make([]ClubModalityRegistrationCount, 0)
	total := 0
	for countRows.Next() {
		var mc ClubModalityRegistrationCount
		if err := countRows.Scan(&mc.ModalityID, &mc.ModalityNom, &mc.ModalityColorHex, &mc.Count); err != nil {
			return ClubRegistrationListResponse{}, err
		}
		total += mc.Count
		byModality = append(byModality, mc)
	}
	if err := countRows.Err(); err != nil {
		return ClubRegistrationListResponse{}, err
	}

	// Q4-A: MAI seleccionem u.email; només nom, cognoms i rol.
	args := []any{tenantID, eventID}
	itemsSQL := `
		SELECT r.id, r.user_id, u.nom, u.cognoms, u.role, r.modality_id, m.nom, m.color_hex, r.created_at
		FROM club_event_registrations r
		INNER JOIN users u ON u.id = r.user_id
		INNER JOIN club_event_modalities m ON m.tenant_id = r.tenant_id AND m.id = r.modality_id
		WHERE r.tenant_id = $1 AND r.event_id = $2
	`
	if modalityID != "" {
		itemsSQL += ` AND r.modality_id = $3`
		args = append(args, modalityID)
	}
	itemsSQL += ` ORDER BY r.created_at ASC`

	itemRows, err := r.pool.Query(ctx, itemsSQL, args...)
	if err != nil {
		return ClubRegistrationListResponse{}, err
	}
	defer itemRows.Close()

	items := make([]ClubParticipant, 0)
	for itemRows.Next() {
		var p ClubParticipant
		if err := itemRows.Scan(
			&p.ID, &p.UserID, &p.Nom, &p.Cognoms, &p.Role,
			&p.ModalityID, &p.ModalityNom, &p.ModalityColorHex, &p.CreatedAt,
		); err != nil {
			return ClubRegistrationListResponse{}, err
		}
		items = append(items, p)
	}
	if err := itemRows.Err(); err != nil {
		return ClubRegistrationListResponse{}, err
	}

	return ClubRegistrationListResponse{
		Total:          total,
		LimitPlaces:    limitPlaces,
		SpotsRemaining: computeSpotsRemaining(limitPlaces, total),
		ByModality:     byModality,
		Items:          items,
	}, nil
}

func (r *PostgresRepository) RegisterUser(ctx context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubParticipant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		eventStatus string
		limitPlaces *int
	)
	if err := tx.QueryRow(ctx, `
		SELECT estat, limit_places FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE
	`, tenantID, eventID).Scan(&eventStatus, &limitPlaces); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}
	if eventStatus != EventStatusOberta {
		return ClubParticipant{}, ErrEventNotOpen
	}

	var modNom, modColor string
	if err := tx.QueryRow(ctx, `
		SELECT nom, color_hex FROM club_event_modalities
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
	`, tenantID, eventID, modalityID).Scan(&modNom, &modColor); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}

	var existingID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM club_event_registrations
		WHERE tenant_id = $1 AND event_id = $2 AND user_id = $3
	`, tenantID, eventID, userID).Scan(&existingID)
	if err == nil {
		return ClubParticipant{}, ErrAlreadyRegistered
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ClubParticipant{}, err
	}

	if limitPlaces != nil {
		var regCount int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM club_event_registrations WHERE tenant_id = $1 AND event_id = $2
		`, tenantID, eventID).Scan(&regCount); err != nil {
			return ClubParticipant{}, err
		}
		if regCount >= *limitPlaces {
			return ClubParticipant{}, ErrEventFull
		}
	}

	var p ClubParticipant
	err = tx.QueryRow(ctx, `
		INSERT INTO club_event_registrations (tenant_id, event_id, modality_id, user_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`, tenantID, eventID, modalityID, userID).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ClubParticipant{}, ErrAlreadyRegistered
		}
		return ClubParticipant{}, err
	}

	if err := tx.QueryRow(ctx, `SELECT nom, cognoms, role FROM users WHERE id = $1`, userID).Scan(&p.Nom, &p.Cognoms, &p.Role); err != nil {
		return ClubParticipant{}, err
	}
	p.UserID = userID
	p.ModalityID = modalityID
	p.ModalityNom = modNom
	p.ModalityColorHex = modColor

	if err := tx.Commit(ctx); err != nil {
		return ClubParticipant{}, err
	}
	return p, nil
}

func (r *PostgresRepository) UpdateMyRegistration(ctx context.Context, tenantID, eventID, userID, modalityID string) (ClubParticipant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubParticipant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventStatus string
	if err := tx.QueryRow(ctx, `SELECT estat FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&eventStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}
	if eventStatus != EventStatusOberta {
		return ClubParticipant{}, ErrEventNotOpen
	}

	var modNom, modColor string
	if err := tx.QueryRow(ctx, `
		SELECT nom, color_hex FROM club_event_modalities
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
	`, tenantID, eventID, modalityID).Scan(&modNom, &modColor); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}

	var p ClubParticipant
	err = tx.QueryRow(ctx, `
		UPDATE club_event_registrations
		SET modality_id = $4, updated_at = now()
		WHERE tenant_id = $1 AND event_id = $2 AND user_id = $3
		RETURNING id, user_id, created_at
	`, tenantID, eventID, userID, modalityID).Scan(&p.ID, &p.UserID, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}

	if err := tx.QueryRow(ctx, `SELECT nom, cognoms, role FROM users WHERE id = $1`, p.UserID).Scan(&p.Nom, &p.Cognoms, &p.Role); err != nil {
		return ClubParticipant{}, err
	}
	p.ModalityID = modalityID
	p.ModalityNom = modNom
	p.ModalityColorHex = modColor

	if err := tx.Commit(ctx); err != nil {
		return ClubParticipant{}, err
	}
	return p, nil
}

func (r *PostgresRepository) CancelMyRegistration(ctx context.Context, tenantID, eventID, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventStatus string
	if err := tx.QueryRow(ctx, `SELECT estat FROM club_events WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, eventID).Scan(&eventStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if eventStatus != EventStatusOberta {
		return ErrEventNotOpen
	}

	tag, err := tx.Exec(ctx, `
		DELETE FROM club_event_registrations
		WHERE tenant_id = $1 AND event_id = $2 AND user_id = $3
	`, tenantID, eventID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) CoachUpdateRegistration(ctx context.Context, tenantID, eventID, registrationID, modalityID string) (ClubParticipant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ClubParticipant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var modNom, modColor string
	if err := tx.QueryRow(ctx, `
		SELECT nom, color_hex FROM club_event_modalities
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
	`, tenantID, eventID, modalityID).Scan(&modNom, &modColor); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}

	var p ClubParticipant
	err = tx.QueryRow(ctx, `
		UPDATE club_event_registrations
		SET modality_id = $4, updated_at = now()
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
		RETURNING id, user_id, created_at
	`, tenantID, eventID, registrationID, modalityID).Scan(&p.ID, &p.UserID, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClubParticipant{}, ErrNotFound
		}
		return ClubParticipant{}, err
	}

	if err := tx.QueryRow(ctx, `SELECT nom, cognoms, role FROM users WHERE id = $1`, p.UserID).Scan(&p.Nom, &p.Cognoms, &p.Role); err != nil {
		return ClubParticipant{}, err
	}
	p.ModalityID = modalityID
	p.ModalityNom = modNom
	p.ModalityColorHex = modColor

	if err := tx.Commit(ctx); err != nil {
		return ClubParticipant{}, err
	}
	return p, nil
}

func (r *PostgresRepository) CoachRemoveRegistration(ctx context.Context, tenantID, eventID, registrationID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM club_event_registrations
		WHERE tenant_id = $1 AND event_id = $2 AND id = $3
	`, tenantID, eventID, registrationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
