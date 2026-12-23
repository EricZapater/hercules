package article

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/shared/authctx"
)

type memArticleRepo struct {
	items map[string]Article
}

func newMemArticleRepo() *memArticleRepo {
	return &memArticleRepo{items: make(map[string]Article)}
}

func (m *memArticleRepo) ListArticles(_ context.Context, tenantID string, f ListFilter) ([]Article, int, error) {
	out := make([]Article, 0)
	for _, a := range m.items {
		if a.TenantID != tenantID {
			continue
		}
		if f.Categoria != nil && a.Categoria != *f.Categoria {
			continue
		}
		if f.Actiu != nil && a.Actiu != *f.Actiu {
			continue
		}
		out = append(out, a)
	}
	return out, len(out), nil
}

func (m *memArticleRepo) GetArticleByID(_ context.Context, tenantID, articleID string) (Article, error) {
	a, ok := m.items[articleID]
	if !ok || a.TenantID != tenantID {
		return Article{}, ErrNotFound
	}
	return a, nil
}

func (m *memArticleRepo) CreateArticle(_ context.Context, tenantID string, p SaveParams) (Article, error) {
	if p.Codi != nil {
		for _, a := range m.items {
			if a.TenantID == tenantID && a.Codi != nil && *a.Codi == *p.Codi {
				return Article{}, ErrCodeTaken
			}
		}
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	a := Article{
		ID:                id,
		TenantID:          tenantID,
		Codi:              p.Codi,
		Nom:               p.Nom,
		Descripcio:        p.Descripcio,
		Categoria:         p.Categoria,
		PeriodicitatMesos: p.PeriodicitatMesos,
		PreuBase:          p.PreuBase,
		IVAPercentatge:    p.IVAPercentatge,
		PreuPVP:           p.PreuPVP,
		Actiu:             true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	m.items[id] = a
	return a, nil
}

func (m *memArticleRepo) UpdateArticle(_ context.Context, tenantID, articleID string, p SaveParams) (Article, error) {
	a, ok := m.items[articleID]
	if !ok || a.TenantID != tenantID {
		return Article{}, ErrNotFound
	}
	if p.Codi != nil {
		for id, other := range m.items {
			if id != articleID && other.TenantID == tenantID && other.Codi != nil && *other.Codi == *p.Codi {
				return Article{}, ErrCodeTaken
			}
		}
	}
	a.Codi = p.Codi
	a.Nom = p.Nom
	a.Descripcio = p.Descripcio
	a.Categoria = p.Categoria
	a.PeriodicitatMesos = p.PeriodicitatMesos
	a.PreuBase = p.PreuBase
	a.IVAPercentatge = p.IVAPercentatge
	a.PreuPVP = p.PreuPVP
	a.UpdatedAt = time.Now().UTC()
	m.items[articleID] = a
	return a, nil
}

func (m *memArticleRepo) UpdateArticleStatus(_ context.Context, tenantID, articleID string, actiu bool) (Article, error) {
	a, ok := m.items[articleID]
	if !ok || a.TenantID != tenantID {
		return Article{}, ErrNotFound
	}
	a.Actiu = actiu
	a.UpdatedAt = time.Now().UTC()
	m.items[articleID] = a
	return a, nil
}

func ptrStr(s string) *string     { return &s }
func ptrInt(i int) *int           { return &i }
func ptrFloat(f float64) *float64 { return &f }
func ptrBool(b bool) *bool        { return &b }

func TestArticleServiceCRUDAndBidirectionalPrices(t *testing.T) {
	repo := newMemArticleRepo()
	svc := NewService(repo)
	t1 := uuid.NewString()
	t2 := uuid.NewString()
	admin1 := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	admin2 := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2}
	coach := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}
	athlete := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleAthlete, TenantID: &t1}

	// RBAC: coach estàndard i athlete rebutjats
	if _, err := svc.ListArticles(context.Background(), coach, ListFilter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for coach, got %v", err)
	}
	if _, err := svc.ListArticles(context.Background(), athlete, ListFilter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for athlete, got %v", err)
	}

	// Creació des de preu_base
	created, err := svc.CreateArticle(context.Background(), admin1, ArticleInput{
		Codi:              ptrStr("Q-MES"),
		Nom:               "Quota Mensual",
		Categoria:         CategoryQuotaRecurrent,
		PeriodicitatMesos: ptrInt(1),
		PreuBase:          ptrFloat(55),
		IVAPercentatge:    ptrFloat(21),
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.PreuPVP != 66.55 {
		t.Fatalf("expected PVP 66.55, got %v", created.PreuPVP)
	}

	// Codi duplicat dins el mateix tenant -> ErrCodeTaken
	if _, err := svc.CreateArticle(context.Background(), admin1, ArticleInput{
		Codi:           ptrStr("Q-MES"),
		Nom:            "Duplicat",
		Categoria:      CategoryPuntual,
		PreuBase:       ptrFloat(10),
		IVAPercentatge: ptrFloat(21),
	}); !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("expected ErrCodeTaken, got %v", err)
	}

	// Mateix codi en un altre tenant permès i entrada només per PVP (Q1)
	other, err := svc.CreateArticle(context.Background(), admin2, ArticleInput{
		Codi:           ptrStr("Q-MES"),
		Nom:            "Quota PVP",
		Categoria:      CategoryPuntual,
		PreuPVP:        ptrFloat(121),
		IVAPercentatge: ptrFloat(21),
	})
	if err != nil {
		t.Fatalf("create tenant 2 failed: %v", err)
	}
	if other.PreuBase != 100 || other.PreuPVP != 121 {
		t.Fatalf("expected base=100 pvp=121, got base=%v pvp=%v", other.PreuBase, other.PreuPVP)
	}

	// Periodicitat obligatòria en quota_recurrent i prohibida en puntual
	if _, err := svc.CreateArticle(context.Background(), admin1, ArticleInput{
		Nom:            "Sense periodicitat",
		Categoria:      CategoryQuotaRecurrent,
		PreuBase:       ptrFloat(10),
		IVAPercentatge: ptrFloat(21),
	}); err == nil {
		t.Fatalf("expected validation error for missing periodicity")
	}
	if _, err := svc.CreateArticle(context.Background(), admin1, ArticleInput{
		Nom:               "Amb periodicitat errònia",
		Categoria:         CategoryPuntual,
		PeriodicitatMesos: ptrInt(1),
		PreuBase:          ptrFloat(10),
		IVAPercentatge:    ptrFloat(21),
	}); err == nil {
		t.Fatalf("expected validation error for periodicity on puntual")
	}

	// Aïllament cross-tenant -> ErrNotFound
	if _, err := svc.GetArticle(context.Background(), admin1, other.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-tenant ErrNotFound, got %v", err)
	}

	// Validació de quota per a athlete
	if err := svc.ValidateQuotaArticle(context.Background(), t1, created.ID); err != nil {
		t.Fatalf("expected valid quota article, got %v", err)
	}
	if err := svc.ValidateQuotaArticle(context.Background(), t2, other.ID); !errors.Is(err, ErrQuotaWrongCategory) {
		t.Fatalf("expected ErrQuotaWrongCategory, got %v", err)
	}

	// Desactivació sense confirm -> error
	if _, err := svc.UpdateArticleStatus(context.Background(), admin1, created.ID, ArticleStatusRequest{
		Actiu:   ptrBool(false),
		Confirm: false,
	}); err == nil {
		t.Fatalf("expected error without confirm=true")
	}

	// Desactivació amb confirm=true -> ValidateQuotaArticle falla amb ErrQuotaNotActive
	deactivated, err := svc.UpdateArticleStatus(context.Background(), admin1, created.ID, ArticleStatusRequest{
		Actiu:   ptrBool(false),
		Confirm: true,
	})
	if err != nil || deactivated.Actiu {
		t.Fatalf("expected deactivated article, got %+v err=%v", deactivated, err)
	}
	if err := svc.ValidateQuotaArticle(context.Background(), t1, created.ID); !errors.Is(err, ErrQuotaNotActive) {
		t.Fatalf("expected ErrQuotaNotActive, got %v", err)
	}
}
