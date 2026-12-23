package athlete

import (
	"context"

	"hercules/backend/internal/shared/authctx"
)

// Ref és una vista mínima d'un atleta per a altres mòduls (p. ex. availability, academy).
// No conté dades econòmiques ni `notes_entrenador`.
type Ref struct {
	ID       string
	UserID   string
	TenantID string
	Nom      string
	Cognoms  string
	Email    string
	Idioma   string
	CoachID  string
	CoachNom string
	Actiu    bool
}

func toRef(rec AthleteRecord) Ref {
	return Ref{
		ID: rec.ID, UserID: rec.UserID, TenantID: rec.TenantID, Nom: rec.Nom, Cognoms: rec.Cognoms,
		Email: rec.Email, Idioma: rec.Idioma, CoachID: rec.CoachID, CoachNom: rec.CoachNom, Actiu: rec.Actiu,
	}
}

// ListActiveRefs retorna els atletes actius del tenant (opcionalment filtrats per entrenador assignat)
// per a altres mòduls com `academy` sense exposar `athlete.Repository`.
func (s *Service) ListActiveRefs(ctx context.Context, tenantID string, coachID *string) ([]Ref, error) {
	recs, err := s.repo.ListActiveAthletes(ctx, tenantID, coachID)
	if err != nil {
		return nil, err
	}
	out := make([]Ref, 0, len(recs))
	for _, rec := range recs {
		out = append(out, toRef(rec))
	}
	return out, nil
}

// GetScopedRef retorna l'atleta aplicant l'scoping de `actor` (coach estàndard: només els seus;
// admin: tot el tenant). Errors: ErrNotFound (cross-tenant/inexistent), ErrForbidden.
func (s *Service) GetScopedRef(ctx context.Context, actor authctx.AuthUser, athleteID string) (Ref, error) {
	rec, err := s.loadScopedAthlete(ctx, actor, athleteID)
	if err != nil {
		return Ref{}, err
	}
	return toRef(rec), nil
}

// GetRefByUserID resol l'atleta associat a un usuari `athlete` del tenant.
func (s *Service) GetRefByUserID(ctx context.Context, tenantID, userID string) (Ref, error) {
	rec, err := s.repo.GetAthleteByUserID(ctx, tenantID, userID)
	if err != nil {
		return Ref{}, err
	}
	return toRef(rec), nil
}

// GetCoachIDsByAthleteIDs retorna el mapa athlete_id -> coach_id dins del tenant per evitar N+1 en altres mòduls (p. ex. form).
func (s *Service) GetCoachIDsByAthleteIDs(ctx context.Context, tenantID string, athleteIDs []string) (map[string]string, error) {
	return s.repo.GetCoachIDsByAthleteIDs(ctx, tenantID, athleteIDs)
}
