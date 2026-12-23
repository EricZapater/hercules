package article

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("article not found")
	ErrCodeTaken = errors.New("article code already taken")
)

type Repository interface {
	ListArticles(ctx context.Context, tenantID string, f ListFilter) ([]Article, int, error)
	GetArticleByID(ctx context.Context, tenantID, articleID string) (Article, error)
	CreateArticle(ctx context.Context, tenantID string, p SaveParams) (Article, error)
	UpdateArticle(ctx context.Context, tenantID, articleID string, p SaveParams) (Article, error)
	UpdateArticleStatus(ctx context.Context, tenantID, articleID string, actiu bool) (Article, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const articleSelectSQL = `
	SELECT
		a.id,
		a.tenant_id,
		a.codi,
		a.nom,
		a.descripcio,
		a.categoria,
		a.periodicitat_mesos,
		a.preu_base::float8,
		a.iva_percentatge::float8,
		a.preu_pvp::float8,
		a.actiu,
		(
			SELECT COUNT(*)::int
			FROM athletes ath
			WHERE ath.tenant_id = a.tenant_id
			  AND ath.article_quota_id = a.id
			  AND ath.actiu = TRUE
		) AS active_athletes_count,
		a.created_at,
		a.updated_at
	FROM articles a
`

func scanArticle(row pgx.Row) (Article, error) {
	var a Article
	err := row.Scan(
		&a.ID,
		&a.TenantID,
		&a.Codi,
		&a.Nom,
		&a.Descripcio,
		&a.Categoria,
		&a.PeriodicitatMesos,
		&a.PreuBase,
		&a.IVAPercentatge,
		&a.PreuPVP,
		&a.Actiu,
		&a.ActiveAthletesCount,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	return a, err
}

func (r *PostgresRepository) ListArticles(ctx context.Context, tenantID string, f ListFilter) ([]Article, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM articles a
		WHERE a.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(a.nom) LIKE $2 OR LOWER(COALESCE(a.codi, '')) LIKE $2)
		  AND ($3::text IS NULL OR a.categoria = $3)
		  AND ($4::boolean IS NULL OR a.actiu = $4)
	`, tenantID, pattern, f.Categoria, f.Actiu).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, articleSelectSQL+`
		WHERE a.tenant_id = $1
		  AND ($2 = '%%' OR LOWER(a.nom) LIKE $2 OR LOWER(COALESCE(a.codi, '')) LIKE $2)
		  AND ($3::text IS NULL OR a.categoria = $3)
		  AND ($4::boolean IS NULL OR a.actiu = $4)
		ORDER BY a.actiu DESC, a.nom ASC, a.id ASC
		LIMIT $5 OFFSET $6
	`, tenantID, pattern, f.Categoria, f.Actiu, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Article, 0)
	for rows.Next() {
		item, err := scanArticle(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) GetArticleByID(ctx context.Context, tenantID, articleID string) (Article, error) {
	item, err := scanArticle(r.pool.QueryRow(ctx, articleSelectSQL+`
		WHERE a.tenant_id = $1 AND a.id = $2
	`, tenantID, articleID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) CreateArticle(ctx context.Context, tenantID string, p SaveParams) (Article, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO articles (tenant_id, codi, nom, descripcio, categoria, periodicitat_mesos, preu_base, iva_percentatge, preu_pvp, actiu)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
		RETURNING id
	`, tenantID, p.Codi, p.Nom, p.Descripcio, p.Categoria, p.PeriodicitatMesos, p.PreuBase, p.IVAPercentatge, p.PreuPVP).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return Article{}, ErrCodeTaken
		}
		return Article{}, err
	}
	return r.GetArticleByID(ctx, tenantID, id)
}

func (r *PostgresRepository) UpdateArticle(ctx context.Context, tenantID, articleID string, p SaveParams) (Article, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE articles
		SET codi = $3,
		    nom = $4,
		    descripcio = $5,
		    categoria = $6,
		    periodicitat_mesos = $7,
		    preu_base = $8,
		    iva_percentatge = $9,
		    preu_pvp = $10,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, articleID, p.Codi, p.Nom, p.Descripcio, p.Categoria, p.PeriodicitatMesos, p.PreuBase, p.IVAPercentatge, p.PreuPVP)
	if err != nil {
		if isUniqueViolation(err) {
			return Article{}, ErrCodeTaken
		}
		return Article{}, err
	}
	if tag.RowsAffected() == 0 {
		return Article{}, ErrNotFound
	}
	return r.GetArticleByID(ctx, tenantID, articleID)
}

func (r *PostgresRepository) UpdateArticleStatus(ctx context.Context, tenantID, articleID string, actiu bool) (Article, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE articles
		SET actiu = $3,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, articleID, actiu)
	if err != nil {
		return Article{}, err
	}
	if tag.RowsAffected() == 0 {
		return Article{}, ErrNotFound
	}
	return r.GetArticleByID(ctx, tenantID, articleID)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
