package availability

import (
	"encoding/json"
	"strings"
	"time"
)

// NullableStringPatch distingeix camp omès vs explicit null/buit en PATCH JSON.
type NullableStringPatch struct {
	Set   bool
	Value *string
}

func (p *NullableStringPatch) UnmarshalJSON(data []byte) error {
	p.Set = true
	if string(data) == "null" {
		p.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		p.Value = nil
		return nil
	}
	p.Value = &trimmed
	return nil
}

const (
	WeekOpen   = "oberta"
	WeekClosed = "tancada"

	AthleteDraft     = "esborrany"
	AthleteCompleted = "completada"
	AthleteEmpty     = "sense_omplir"

	ReminderMinInterval = 24 * time.Hour
)

type Activity struct {
	ID     string  `json:"id"`
	Nom    string  `json:"nom"`
	Icona  *string `json:"icona"`
	Color  string  `json:"color"`
	Ordre  int     `json:"ordre"`
	Activa bool    `json:"activa"`
}

type ActivityInput struct {
	Nom   string  `json:"nom"`
	Icona *string `json:"icona"`
	Color string  `json:"color"`
}

type ActivityUpdate struct {
	Nom   *string             `json:"nom"`
	Icona NullableStringPatch `json:"icona"`
	Color *string             `json:"color"`
}

type CronConfig struct {
	Activat    bool   `json:"activat"`
	DiaSetmana int    `json:"dia_setmana"`
	Hora       string `json:"hora"`
	Timezone   string `json:"timezone"`
}

type CronConfigInput struct {
	Activat    bool   `json:"activat"`
	DiaSetmana int    `json:"dia_setmana"`
	Hora       string `json:"hora"`
}

type Week struct {
	ID                string    `json:"id"`
	WeekStart         string    `json:"week_start"`
	Estat             string    `json:"estat"`
	AtletesTotal      int       `json:"atletes_total"`
	AtletesCompletats int       `json:"atletes_completats"`
	CreatedAt         time.Time `json:"created_at"`
}

type WeekListResponse struct {
	Items    []Week `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

type Entry struct {
	Dia         int     `json:"dia"`
	Ordre       int     `json:"ordre"`
	ActivitatID string  `json:"activitat_id"`
	Durada      float64 `json:"durada_hores"`
	Notes       *string `json:"notes"`
}

type EntryView struct {
	Entry
	ActivitatNom    string  `json:"activitat_nom"`
	ActivitatColor  string  `json:"activitat_color"`
	ActivitatIcona  *string `json:"activitat_icona"`
	ActivitatActiva bool    `json:"activitat_activa"`
}

type AthleteWeek struct {
	Week          Week        `json:"week"`
	AthleteID     string      `json:"athlete_id"`
	EstatAtleta   string      `json:"estat_atleta"`
	Entries       []EntryView `json:"entries"`
	NotesGenerals *string     `json:"notes_generals"`
	Gestionada    bool        `json:"gestionada"`
	Absent        bool        `json:"absent"`
}

type AthleteWeekInput struct {
	Entries       []Entry `json:"entries"`
	NotesGenerals *string `json:"notes_generals"`
}

type MyWeekSummary struct {
	Week        Week   `json:"week"`
	EstatAtleta string `json:"estat_atleta"`
}

type WeekTemplate struct {
	ID           string    `json:"id"`
	Nom          string    `json:"nom"`
	EntriesCount int       `json:"entries_count"`
	TotalHores   float64   `json:"total_hores"`
	CreatedAt    time.Time `json:"created_at"`
}

type MatrixRow struct {
	AthleteID      string     `json:"athlete_id"`
	Nom            string     `json:"nom"`
	Cognoms        string     `json:"cognoms"`
	CoachID        string     `json:"coach_id"`
	CoachNom       string     `json:"coach_nom"`
	Actiu          bool       `json:"actiu"`
	EstatAtleta    string     `json:"estat_atleta"`
	TotalHores     float64    `json:"total_hores"`
	Gestionada     bool       `json:"gestionada"`
	GestionadaAt   *time.Time `json:"gestionada_at"`
	Absent         bool       `json:"absent"`
	LastReminderAt *time.Time `json:"last_reminder_at"`
}

type MatrixFilter struct {
	Actiu       *bool
	EstatAtleta string
	Absent      *bool
	CoachID     *string
	Page        int
	PageSize    int
}

type MatrixResponse struct {
	Week     Week        `json:"week"`
	Items    []MatrixRow `json:"items"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// AthleteWeekRecord és l'estat desat d'un atleta en una setmana.
type AthleteWeekRecord struct {
	EstatAtleta   string
	NotesGenerals *string
	Gestionada    bool
	Absent        bool
	Exists        bool
}
