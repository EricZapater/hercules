package article

import "time"

const (
	CategoryQuotaRecurrent = "quota_recurrent"
	CategoryPuntual        = "puntual"
	CategoryEsdeveniment   = "esdeveniment"
)

type Article struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	Codi                *string   `json:"codi"`
	Nom                 string    `json:"nom"`
	Descripcio          string    `json:"descripcio"`
	Categoria           string    `json:"categoria"`
	PeriodicitatMesos   *int      `json:"periodicitat_mesos"`
	PreuBase            float64   `json:"preu_base"`
	IVAPercentatge      float64   `json:"iva_percentatge"`
	PreuPVP             float64   `json:"preu_pvp"`
	Actiu               bool      `json:"actiu"`
	ActiveAthletesCount int       `json:"active_athletes_count"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ArticleListResponse struct {
	Items    []Article `json:"items"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

type ArticleInput struct {
	Codi              *string  `json:"codi"`
	Nom               string   `json:"nom"`
	Descripcio        string   `json:"descripcio"`
	Categoria         string   `json:"categoria"`
	PeriodicitatMesos *int     `json:"periodicitat_mesos"`
	PreuBase          *float64 `json:"preu_base"`
	PreuPVP           *float64 `json:"preu_pvp"`
	IVAPercentatge    *float64 `json:"iva_percentatge"`
}

type ArticleStatusRequest struct {
	Actiu   *bool `json:"actiu"`
	Confirm bool  `json:"confirm"`
}

type ListFilter struct {
	Search    string
	Categoria *string
	Actiu     *bool
	Page      int
	PageSize  int
}

type SaveParams struct {
	Codi              *string
	Nom               string
	Descripcio        string
	Categoria         string
	PeriodicitatMesos *int
	PreuBase          float64
	IVAPercentatge    float64
	PreuPVP           float64
}

// Ref és una vista mínima d'un article per a altres mòduls (p. ex. billing).
type Ref struct {
	ID                string
	TenantID          string
	Codi              *string
	Nom               string
	Categoria         string
	PeriodicitatMesos *int
	PreuBase          float64
	IVAPercentatge    float64
	PreuPVP           float64
	Actiu             bool
}
