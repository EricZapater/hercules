package athlete

import (
	"bytes"
	"encoding/json"
	"time"
)

const (
	ReasonBaixaVoluntaria = "baixa_voluntaria"
	ReasonLesio           = "lesio"
	ReasonImpagament      = "impagament"
	ReasonAltres          = "altres"

	ActionActivated       = "activated"
	ActionDeactivated     = "deactivated"
	ActionCoachReassigned = "coach_reassigned"

	FiscalIDTypeNIF       = "NIF"
	FiscalIDTypeNIE       = "NIE"
	FiscalIDTypeCIF       = "CIF"
	FiscalIDTypePassaport = "Passaport"
	FiscalIDTypeAltre     = "Altre"

	PaymentTransferencia = "transferencia"
	PaymentSEPA          = "sepa"
	PaymentTargeta       = "targeta"
	PaymentEfectiu       = "efectiu"

	DefaultCountry  = "ES"
	DefaultLanguage = "ca"
)

// AthleteRecord representa una fila completa d'atleta amb joins interns dins el tenant.
type AthleteRecord struct {
	ID                    string
	UserID                string
	TenantID              string
	Nom                   string
	Cognoms               string
	Email                 string
	DataNaixement         *string
	Idioma                string
	CoachID               string
	CoachNom              string
	NotesEntrenador       string
	NomFiscal             string
	TipusIDFiscal         string
	NIFCIF                string
	Adreca                string
	CP                    string
	Poblacio              string
	Provincia             string
	Pais                  string
	Telefon               string
	FormaPagament         string
	IBAN                  *string
	ArticleQuotaID        *string
	PausatFacturacio      bool
	PausatFacturacioAt    *time.Time
	PausatFacturacioBy    *string
	PausatFacturacioByNom *string
	Actiu                 bool
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// NullableDatePatch distingeix en PATCH entre camp omès, null/"" i "YYYY-MM-DD".
type NullableDatePatch struct {
	Set   bool
	Value *string
}

func (p *NullableDatePatch) UnmarshalJSON(data []byte) error {
	p.Set = true
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		p.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return err
	}
	p.Value = &s
	return nil
}

type ListFilter struct {
	Search   string
	Actiu    *bool
	CoachID  *string
	Page     int
	PageSize int
}

type AthleteSummary struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	TenantID         string    `json:"tenant_id"`
	Nom              string    `json:"nom"`
	Cognoms          string    `json:"cognoms"`
	Email            string    `json:"email"`
	DataNaixement    *string   `json:"data_naixement"`
	Idioma           string    `json:"idioma"`
	CoachID          string    `json:"coach_id"`
	CoachNom         string    `json:"coach_nom"`
	Actiu            bool      `json:"actiu"`
	PausatFacturacio *bool     `json:"pausat_facturacio"`
	CreatedAt        time.Time `json:"created_at"`
}

type AthleteListResponse struct {
	Items    []AthleteSummary `json:"items"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

type AthleteDetail struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	TenantID         string    `json:"tenant_id"`
	Nom              string    `json:"nom"`
	Cognoms          string    `json:"cognoms"`
	Email            string    `json:"email"`
	DataNaixement    *string   `json:"data_naixement"`
	Idioma           string    `json:"idioma"`
	CoachID          string    `json:"coach_id"`
	CoachNom         string    `json:"coach_nom"`
	NotesEntrenador  string    `json:"notes_entrenador"`
	Actiu            bool      `json:"actiu"`
	PausatFacturacio *bool     `json:"pausat_facturacio"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CreateAthleteRequest struct {
	Nom               string  `json:"nom"`
	Cognoms           string  `json:"cognoms"`
	Email             string  `json:"email"`
	DataNaixement     *string `json:"data_naixement"`
	Idioma            string  `json:"idioma"`
	CoachID           *string `json:"coach_id"`
	TemporaryPassword string  `json:"temporary_password"`
	NotesEntrenador   string  `json:"notes_entrenador"`
	SendWelcomeEmail  *bool   `json:"send_welcome_email"`
}

type UpdateAthleteRequest struct {
	Nom             *string           `json:"nom"`
	Cognoms         *string           `json:"cognoms"`
	DataNaixement   NullableDatePatch `json:"data_naixement"`
	Idioma          *string           `json:"idioma"`
	NotesEntrenador *string           `json:"notes_entrenador"`
}

type ReassignAthleteCoachRequest struct {
	NewCoachID   string `json:"new_coach_id"`
	Observacions string `json:"observacions"`
}

type UpdateAthleteStatusRequest struct {
	Actiu        *bool   `json:"actiu"`
	Confirm      bool    `json:"confirm"`
	Motiu        *string `json:"motiu"`
	Observacions string  `json:"observacions"`
}

type AthleteStatusHistoryItem struct {
	ID              string    `json:"id"`
	AthleteID       string    `json:"athlete_id"`
	Accio           string    `json:"accio"`
	Motiu           *string   `json:"motiu"`
	Observacions    string    `json:"observacions"`
	ChangedByUserID string    `json:"changed_by_user_id"`
	ChangedByNom    string    `json:"changed_by_nom"`
	CreatedAt       time.Time `json:"created_at"`
}

type AthleteStatusHistoryResponse struct {
	Items []AthleteStatusHistoryItem `json:"items"`
}

type AthleteFiscalData struct {
	NomFiscal     string `json:"nom_fiscal"`
	TipusIDFiscal string `json:"tipus_id_fiscal"`
	NIFCIF        string `json:"nif_cif"`
	Adreca        string `json:"adreca"`
	CP            string `json:"cp"`
	Poblacio      string `json:"poblacio"`
	Provincia     string `json:"provincia"`
	Pais          string `json:"pais"`
	Telefon       string `json:"telefon"`
}

type AthleteBilling struct {
	AthleteID             string            `json:"athlete_id"`
	Fiscal                AthleteFiscalData `json:"fiscal"`
	FormaPagament         string            `json:"forma_pagament"`
	IBAN                  *string           `json:"iban"`
	ArticleQuotaID        *string           `json:"article_quota_id"`
	PausatFacturacio      bool              `json:"pausat_facturacio"`
	PausatFacturacioAt    *time.Time        `json:"pausat_facturacio_at"`
	PausatFacturacioByNom *string           `json:"pausat_facturacio_by_nom"`
	UpdatedAt             time.Time         `json:"updated_at"`
}

type UpdateAthleteBillingRequest struct {
	Fiscal           *AthleteFiscalData `json:"fiscal"`
	FormaPagament    string             `json:"forma_pagament"`
	IBAN             *string            `json:"iban"`
	ArticleQuotaID   *string            `json:"article_quota_id"`
	PausatFacturacio *bool              `json:"pausat_facturacio"`
}

// AthleteSelfBillingProfile mai inclou notes_entrenador, iban ni camps interns del club.
type AthleteSelfBillingProfile struct {
	AthleteID        string            `json:"athlete_id"`
	CoachNom         string            `json:"coach_nom"`
	DataNaixement    *string           `json:"data_naixement"`
	FormaPagament    string            `json:"forma_pagament"`
	PausatFacturacio bool              `json:"pausat_facturacio"`
	Fiscal           AthleteFiscalData `json:"fiscal"`
}

type UpdateAthleteSelfFiscalRequest struct {
	Fiscal *AthleteFiscalData `json:"fiscal"`
}

type CreateAthleteParams struct {
	TenantID        string
	CoachID         string
	CreatedByUserID string
	Nom             string
	Cognoms         string
	Email           string
	PasswordHash    string
	DataNaixement   *string
	Idioma          string
	NotesEntrenador string
}

type UpdatePersonalParams struct {
	Nom             string
	Cognoms         string
	DataNaixement   *string
	Idioma          string
	NotesEntrenador string
}

type UpdateBillingParams struct {
	Fiscal             AthleteFiscalData
	FormaPagament      string
	IBAN               *string
	ArticleQuotaID     *string
	PausatFacturacio   bool
	PausatFacturacioAt *time.Time
	PausatFacturacioBy *string
}
