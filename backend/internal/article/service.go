package article

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

var (
	ErrForbidden          = errors.New("forbidden")
	ErrQuotaNotActive     = errors.New("quota article is not active")
	ErrQuotaWrongCategory = errors.New("article is not a recurring quota")
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func requireAdmin(actor authctx.AuthUser) (string, error) {
	if actor.Role != authctx.RoleCoach || !actor.IsTenantAdmin || actor.TenantID == nil {
		return "", ErrForbidden
	}
	return *actor.TenantID, nil
}

func (s *Service) ListArticles(ctx context.Context, actor authctx.AuthUser, f ListFilter) (ArticleListResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return ArticleListResponse{}, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	switch f.PageSize {
	case 10, 20, 50:
	default:
		f.PageSize = 20
	}
	if f.Categoria != nil {
		trimmed := strings.TrimSpace(*f.Categoria)
		if trimmed == "" {
			f.Categoria = nil
		} else if !isValidCategory(trimmed) {
			return ArticleListResponse{}, &ValidationError{
				Message: "Invalid category filter",
				Fields:  map[string]string{"categoria": "Must be quota_recurrent, puntual, or esdeveniment"},
			}
		} else {
			f.Categoria = &trimmed
		}
	}

	items, total, err := s.repo.ListArticles(ctx, tenantID, f)
	if err != nil {
		return ArticleListResponse{}, err
	}
	return ArticleListResponse{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *Service) GetArticle(ctx context.Context, actor authctx.AuthUser, articleID string) (Article, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return Article{}, err
	}
	if _, err := uuid.Parse(articleID); err != nil {
		return Article{}, ErrNotFound
	}
	return s.repo.GetArticleByID(ctx, tenantID, articleID)
}

func (s *Service) CreateArticle(ctx context.Context, actor authctx.AuthUser, req ArticleInput) (Article, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return Article{}, err
	}
	p, err := validateAndNormalize(req)
	if err != nil {
		return Article{}, err
	}
	return s.repo.CreateArticle(ctx, tenantID, p)
}

func (s *Service) UpdateArticle(ctx context.Context, actor authctx.AuthUser, articleID string, req ArticleInput) (Article, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return Article{}, err
	}
	if _, err := uuid.Parse(articleID); err != nil {
		return Article{}, ErrNotFound
	}
	p, err := validateAndNormalize(req)
	if err != nil {
		return Article{}, err
	}
	return s.repo.UpdateArticle(ctx, tenantID, articleID, p)
}

func (s *Service) UpdateArticleStatus(ctx context.Context, actor authctx.AuthUser, articleID string, req ArticleStatusRequest) (Article, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return Article{}, err
	}
	if _, err := uuid.Parse(articleID); err != nil {
		return Article{}, ErrNotFound
	}
	fields := make(map[string]string)
	if req.Actiu == nil {
		fields["actiu"] = "Required"
	} else if !*req.Actiu && !req.Confirm {
		fields["confirm"] = "Must be true to deactivate an article"
	}
	if len(fields) > 0 {
		return Article{}, &ValidationError{Message: "Invalid status payload", Fields: fields}
	}
	return s.repo.UpdateArticleStatus(ctx, tenantID, articleID, *req.Actiu)
}

// GetRef permet a altres mòduls (p. ex. billing) llegir un article sense tocar article.Repository.
func (s *Service) GetRef(ctx context.Context, tenantID, articleID string) (Ref, error) {
	if _, err := uuid.Parse(articleID); err != nil {
		return Ref{}, ErrNotFound
	}
	a, err := s.repo.GetArticleByID(ctx, tenantID, articleID)
	if err != nil {
		return Ref{}, err
	}
	return Ref{
		ID:                a.ID,
		TenantID:          a.TenantID,
		Codi:              a.Codi,
		Nom:               a.Nom,
		Categoria:         a.Categoria,
		PeriodicitatMesos: a.PeriodicitatMesos,
		PreuBase:          a.PreuBase,
		IVAPercentatge:    a.IVAPercentatge,
		PreuPVP:           a.PreuPVP,
		Actiu:             a.Actiu,
	}, nil
}

// ValidateQuotaArticle comprova que articleID pertany al tenant, està actiu i és `quota_recurrent`.
func (s *Service) ValidateQuotaArticle(ctx context.Context, tenantID, articleID string) error {
	ref, err := s.GetRef(ctx, tenantID, articleID)
	if err != nil {
		return err
	}
	if !ref.Actiu {
		return ErrQuotaNotActive
	}
	if ref.Categoria != CategoryQuotaRecurrent {
		return ErrQuotaWrongCategory
	}
	return nil
}

func validateAndNormalize(req ArticleInput) (SaveParams, error) {
	fields := make(map[string]string)

	var codi *string
	if req.Codi != nil {
		trimmed := strings.TrimSpace(*req.Codi)
		if len([]rune(trimmed)) > 50 {
			fields["codi"] = "Maximum 50 characters"
		} else if trimmed != "" {
			codi = &trimmed
		}
	}

	nom := strings.TrimSpace(req.Nom)
	if nom == "" || len([]rune(nom)) > 150 {
		fields["nom"] = "Must be between 1 and 150 characters"
	}

	descripcio := strings.TrimSpace(req.Descripcio)
	if len([]rune(descripcio)) > 1000 {
		fields["descripcio"] = "Maximum 1000 characters"
	}

	categoria := strings.TrimSpace(req.Categoria)
	if !isValidCategory(categoria) {
		fields["categoria"] = "Must be quota_recurrent, puntual, or esdeveniment"
	}

	var periodicitat *int
	if categoria == CategoryQuotaRecurrent {
		if req.PeriodicitatMesos == nil {
			fields["periodicitat_mesos"] = "Required for quota_recurrent"
		} else if !isValidPeriodicity(*req.PeriodicitatMesos) {
			fields["periodicitat_mesos"] = "Must be 1, 3, 6, or 12"
		} else {
			v := *req.PeriodicitatMesos
			periodicitat = &v
		}
	} else if isValidCategory(categoria) && req.PeriodicitatMesos != nil {
		fields["periodicitat_mesos"] = "Must be null for non-recurring categories"
	}

	var iva float64
	if req.IVAPercentatge == nil {
		fields["iva_percentatge"] = "Required"
	} else if *req.IVAPercentatge < 0 || *req.IVAPercentatge > 100 || math.IsNaN(*req.IVAPercentatge) || math.IsInf(*req.IVAPercentatge, 0) {
		fields["iva_percentatge"] = "Must be between 0 and 100"
	} else {
		iva = round2(*req.IVAPercentatge)
	}

	// Q1: entrada bidireccional preu_base <-> preu_pvp.
	// preu_base i iva_percentatge són la font de veritat; si només s'envia preu_pvp, derivem preu_base.
	var base, pvp float64
	hasBase := req.PreuBase != nil
	hasPVP := req.PreuPVP != nil
	if !hasBase && !hasPVP {
		fields["preu_base"] = "Either preu_base or preu_pvp is required"
	} else if hasBase {
		if *req.PreuBase < 0 || *req.PreuBase > 9999999.99 || math.IsNaN(*req.PreuBase) || math.IsInf(*req.PreuBase, 0) {
			fields["preu_base"] = "Must be between 0 and 9999999.99"
		} else {
			base = round2(*req.PreuBase)
			pvp = round2(base * (1 + iva/100))
		}
	} else {
		if *req.PreuPVP < 0 || *req.PreuPVP > 9999999.99 || math.IsNaN(*req.PreuPVP) || math.IsInf(*req.PreuPVP, 0) {
			fields["preu_pvp"] = "Must be between 0 and 9999999.99"
		} else {
			pvpInput := round2(*req.PreuPVP)
			base = round2(pvpInput / (1 + iva/100))
			pvp = round2(base * (1 + iva/100))
		}
	}

	if len(fields) > 0 {
		return SaveParams{}, &ValidationError{
			Message: "Invalid article payload",
			Fields:  fields,
		}
	}

	return SaveParams{
		Codi:              codi,
		Nom:               nom,
		Descripcio:        descripcio,
		Categoria:         categoria,
		PeriodicitatMesos: periodicitat,
		PreuBase:          base,
		IVAPercentatge:    iva,
		PreuPVP:           pvp,
	}, nil
}

func isValidCategory(c string) bool {
	return c == CategoryQuotaRecurrent || c == CategoryPuntual || c == CategoryEsdeveniment
}

func isValidPeriodicity(m int) bool {
	return m == 1 || m == 3 || m == 6 || m == 12
}
