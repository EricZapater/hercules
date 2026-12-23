package billing

import "time"

const (
	SeriesTypeOrdinaria     = "ordinaria"
	SeriesTypeRectificativa = "rectificativa"

	InvoiceStatusDraft  = "esborrany"
	InvoiceStatusIssued = "emesa"

	InvoiceTypeF1 = "F1"
	InvoiceTypeR1 = "R1"

	PaymentStatusPending = "pendent"
	PaymentStatusPaid    = "pagada"
	PaymentStatusUnpaid  = "impagada"

	VerifactuNotApplicable = "no_aplicable"

	ExpiryValid        = "vigent"
	ExpiryExpiringSoon = "proper_a_caducar"
	ExpiryExpired      = "caducat"

	DefaultCountry = "ES"
	MaxCertSize    = 5 * 1024 * 1024 // 5 MB
)

type TenantBillingConfig struct {
	RaoSocial          string     `json:"rao_social"`
	NomComercialFiscal string     `json:"nom_comercial_fiscal"`
	NIFCIF             string     `json:"nif_cif"`
	Adreca             string     `json:"adreca"`
	CP                 string     `json:"cp"`
	Poblacio           string     `json:"poblacio"`
	Provincia          string     `json:"provincia"`
	Pais               string     `json:"pais"`
	EmailAdministracio string     `json:"email_administracio"`
	Telefon            string     `json:"telefon"`
	IBANPrincipal      *string    `json:"iban_principal"`
	PeuLegal           string     `json:"peu_legal"`
	IVADefecte         float64    `json:"iva_defecte"`
	DiaLimitPagament   int        `json:"dia_limit_pagament"`
	IsComplete         bool       `json:"is_complete"`
	MissingFields      []string   `json:"missing_fields"`
	UpdatedAt          *time.Time `json:"updated_at"`
}

type UpdateBillingConfigRequest struct {
	RaoSocial          string   `json:"rao_social"`
	NomComercialFiscal string   `json:"nom_comercial_fiscal"`
	NIFCIF             string   `json:"nif_cif"`
	Adreca             string   `json:"adreca"`
	CP                 string   `json:"cp"`
	Poblacio           string   `json:"poblacio"`
	Provincia          string   `json:"provincia"`
	Pais               string   `json:"pais"`
	EmailAdministracio string   `json:"email_administracio"`
	Telefon            string   `json:"telefon"`
	IBANPrincipal      *string  `json:"iban_principal"`
	PeuLegal           string   `json:"peu_legal"`
	IVADefecte         *float64 `json:"iva_defecte"`
	DiaLimitPagament   *int     `json:"dia_limit_pagament"`
}

type BillingTax struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	Nom           string    `json:"nom"`
	Percentatge   float64   `json:"percentatge"`
	CausaExempcio string    `json:"causa_exempcio"`
	PerDefecte    bool      `json:"per_defecte"`
	Actiu         bool      `json:"actiu"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type BillingTaxInput struct {
	Nom           string   `json:"nom"`
	Percentatge   *float64 `json:"percentatge"`
	CausaExempcio string   `json:"causa_exempcio"`
	PerDefecte    bool     `json:"per_defecte"`
}

type StatusToggleRequest struct {
	Actiu   *bool `json:"actiu"`
	Confirm bool  `json:"confirm"`
}

type SeriesStatusToggleRequest struct {
	Activa  *bool `json:"activa"`
	Confirm bool  `json:"confirm"`
}

type BillingSeries struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	Codi              string    `json:"codi"`
	Descripcio        string    `json:"descripcio"`
	Tipus             string    `json:"tipus"`
	AnyFiscal         int       `json:"any_fiscal"`
	Prefix            string    `json:"prefix"`
	UltimNumero       int       `json:"ultim_numero"`
	Activa            bool      `json:"activa"`
	HasIssuedInvoices bool      `json:"has_issued_invoices"`
	NextNumberPreview string    `json:"next_number_preview"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type BillingSeriesInput struct {
	Codi        string `json:"codi"`
	Descripcio  string `json:"descripcio"`
	Tipus       string `json:"tipus"`
	AnyFiscal   int    `json:"any_fiscal"`
	Prefix      string `json:"prefix"`
	UltimNumero *int   `json:"ultim_numero"`
}

type BillingSeriesFilter struct {
	Tipus     *string
	AnyFiscal *int
	Activa    *bool
}

type BillingClient struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	AthleteID      *string   `json:"athlete_id"`
	NomFiscal      string    `json:"nom_fiscal"`
	TipusIDFiscal  string    `json:"tipus_id_fiscal"`
	NIFCIF         string    `json:"nif_cif"`
	Adreca         string    `json:"adreca"`
	CP             string    `json:"cp"`
	Poblacio       string    `json:"poblacio"`
	Provincia      string    `json:"provincia"`
	Pais           string    `json:"pais"`
	Email          string    `json:"email"`
	Telefon        string    `json:"telefon"`
	FormaPagament  string    `json:"forma_pagament"`
	IBAN           *string   `json:"iban"`
	Actiu          bool      `json:"actiu"`
	FiscalComplete bool      `json:"fiscal_complete"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type BillingClientInput struct {
	NomFiscal     string  `json:"nom_fiscal"`
	TipusIDFiscal string  `json:"tipus_id_fiscal"`
	NIFCIF        string  `json:"nif_cif"`
	Adreca        string  `json:"adreca"`
	CP            string  `json:"cp"`
	Poblacio      string  `json:"poblacio"`
	Provincia     string  `json:"provincia"`
	Pais          string  `json:"pais"`
	Email         string  `json:"email"`
	Telefon       string  `json:"telefon"`
	FormaPagament string  `json:"forma_pagament"`
	IBAN          *string `json:"iban"`
}

type BillingClientFilter struct {
	Search   string
	Tipus    *string
	Actiu    *bool
	Page     int
	PageSize int
}

type BillingClientListResponse struct {
	Items    []BillingClient `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type MonthlyBillingGridItem struct {
	AthleteID           string   `json:"athlete_id"`
	ClientID            string   `json:"client_id"`
	AthleteNom          string   `json:"athlete_nom"`
	AthleteCognoms      string   `json:"athlete_cognoms"`
	ArticleID           string   `json:"article_id"`
	ArticleCodi         *string  `json:"article_codi"`
	ArticleNom          string   `json:"article_nom"`
	PeriodicitatMesos   int      `json:"periodicitat_mesos"`
	BaseImposable       float64  `json:"base_imposable"`
	IVAPercentatge      float64  `json:"iva_percentatge"`
	IVAImport           float64  `json:"iva_import"`
	Total               float64  `json:"total"`
	FormaPagament       string   `json:"forma_pagament"`
	LastIssuedDate      *string  `json:"last_issued_date"`
	LastIssuedNumber    *string  `json:"last_issued_number"`
	FiscalComplete      bool     `json:"fiscal_complete"`
	MissingFiscalFields []string `json:"missing_fiscal_fields"`
}

type MonthlyBillingGridResponse struct {
	Periode             string                   `json:"periode"`
	ConfigComplete      bool                     `json:"config_complete"`
	MissingConfigFields []string                 `json:"missing_config_fields"`
	Items               []MonthlyBillingGridItem `json:"items"`
}

type MonthlyBillingGenerateRequest struct {
	Periode     string   `json:"periode"`
	SerieID     string   `json:"serie_id"`
	DataEmissio string   `json:"data_emissio"`
	Mode        string   `json:"mode"`
	AthleteIDs  []string `json:"athlete_ids"`
}

type MonthlyBillingResultItem struct {
	AthleteID     string  `json:"athlete_id"`
	AthleteNom    string  `json:"athlete_nom"`
	InvoiceID     string  `json:"invoice_id"`
	NumeroFactura *string `json:"numero_factura"`
	Estat         string  `json:"estat"`
}

type MonthlyBillingErrorItem struct {
	AthleteID  string `json:"athlete_id"`
	AthleteNom string `json:"athlete_nom"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

type MonthlyBillingGenerateResponse struct {
	Created []MonthlyBillingResultItem `json:"created"`
	Errors  []MonthlyBillingErrorItem  `json:"errors"`
}

type InvoiceLineInput struct {
	ArticleID      *string `json:"article_id"`
	Descripcio     string  `json:"descripcio"`
	Quantitat      float64 `json:"quantitat"`
	PreuUnitari    float64 `json:"preu_unitari"`
	IVAPercentatge float64 `json:"iva_percentatge"`
	CausaExempcio  string  `json:"causa_exempcio"`
}

type InvoiceLine struct {
	ID             string  `json:"id"`
	Ordre          int     `json:"ordre"`
	ArticleID      *string `json:"article_id"`
	Descripcio     string  `json:"descripcio"`
	Quantitat      float64 `json:"quantitat"`
	PreuUnitari    float64 `json:"preu_unitari"`
	IVAPercentatge float64 `json:"iva_percentatge"`
	CausaExempcio  string  `json:"causa_exempcio"`
	BaseLinia      float64 `json:"base_linia"`
	IVALinia       float64 `json:"iva_linia"`
	TotalLinia     float64 `json:"total_linia"`
}

type InvoiceIVABreakdown struct {
	IVAPercentatge float64 `json:"iva_percentatge"`
	CausaExempcio  string  `json:"causa_exempcio"`
	Base           float64 `json:"base"`
	QuotaIVA       float64 `json:"quota_iva"`
}

type EmissorSnapshot struct {
	RaoSocial          string  `json:"rao_social"`
	NomComercialFiscal string  `json:"nom_comercial_fiscal"`
	NIFCIF             string  `json:"nif_cif"`
	Adreca             string  `json:"adreca"`
	CP                 string  `json:"cp"`
	Poblacio           string  `json:"poblacio"`
	Provincia          string  `json:"provincia"`
	Pais               string  `json:"pais"`
	EmailAdministracio string  `json:"email_administracio"`
	Telefon            string  `json:"telefon"`
	IBANPrincipal      *string `json:"iban_principal"`
	PeuLegal           string  `json:"peu_legal"`
	LogoURL            *string `json:"logo_url"`
}

type ClientSnapshot struct {
	NomFiscal     string `json:"nom_fiscal"`
	TipusIDFiscal string `json:"tipus_id_fiscal"`
	NIFCIF        string `json:"nif_cif"`
	Adreca        string `json:"adreca"`
	CP            string `json:"cp"`
	Poblacio      string `json:"poblacio"`
	Provincia     string `json:"provincia"`
	Pais          string `json:"pais"`
	Email         string `json:"email"`
	Telefon       string `json:"telefon"`
}

type VerifactuInfo struct {
	Estat       string     `json:"estat"`
	Hash        *string    `json:"hash"`
	PrevHash    *string    `json:"prev_hash"`
	QRData      *string    `json:"qr_data"`
	SentAt      *time.Time `json:"sent_at"`
	ResponseRef *string    `json:"response_ref"`
}

type RectificativeRef struct {
	ID            string  `json:"id"`
	NumeroFactura *string `json:"numero_factura"`
	Estat         string  `json:"estat"`
	DataEmissio   string  `json:"data_emissio"`
	Total         float64 `json:"total"`
}

type InvoiceSummary struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	ClientID            string    `json:"client_id"`
	ClientNomFiscal     string    `json:"client_nom_fiscal"`
	ClientNIFCIF        string    `json:"client_nif_cif"`
	SerieID             string    `json:"serie_id"`
	SerieCodi           string    `json:"serie_codi"`
	NumeroFactura       *string   `json:"numero_factura"`
	TipusFactura        string    `json:"tipus_factura"`
	Estat               string    `json:"estat"`
	DataEmissio         string    `json:"data_emissio"`
	Periode             *string   `json:"periode"`
	BaseImposable       float64   `json:"base_imposable"`
	TotalIVA            float64   `json:"total_iva"`
	Total               float64   `json:"total"`
	EstatCobrament      string    `json:"estat_cobrament"`
	FacturaOrigenID     *string   `json:"factura_origen_id"`
	FacturaOrigenNumero *string   `json:"factura_origen_numero"`
	CreatedAt           time.Time `json:"created_at"`
}

type InvoiceListResponse struct {
	Items    []InvoiceSummary `json:"items"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

type InvoiceDetail struct {
	ID                         string                `json:"id"`
	TenantID                   string                `json:"tenant_id"`
	ClientID                   string                `json:"client_id"`
	ClientNomFiscal            string                `json:"client_nom_fiscal"`
	ClientNIFCIF               string                `json:"client_nif_cif"`
	SerieID                    string                `json:"serie_id"`
	SerieCodi                  string                `json:"serie_codi"`
	NumeroFactura              *string               `json:"numero_factura"`
	TipusFactura               string                `json:"tipus_factura"`
	Estat                      string                `json:"estat"`
	DataEmissio                string                `json:"data_emissio"`
	DataVenciment              *string               `json:"data_venciment"`
	EmesaAt                    *time.Time            `json:"emesa_at"`
	Periode                    *string               `json:"periode"`
	FormaPagament              string                `json:"forma_pagament"`
	Notes                      string                `json:"notes"`
	BaseImposable              float64               `json:"base_imposable"`
	TotalIVA                   float64               `json:"total_iva"`
	Total                      float64               `json:"total"`
	CausaExempcio              string                `json:"causa_exempcio"`
	EstatCobrament             string                `json:"estat_cobrament"`
	DataCobrament              *string               `json:"data_cobrament"`
	NotesCobrament             string                `json:"notes_cobrament"`
	EmissorSnapshot            *EmissorSnapshot      `json:"emissor_snapshot"`
	ClientSnapshot             *ClientSnapshot       `json:"client_snapshot"`
	Verifactu                  VerifactuInfo         `json:"verifactu"`
	FacturaOrigenID            *string               `json:"factura_origen_id"`
	FacturaOrigenNumero        *string               `json:"factura_origen_numero"`
	MotiuRectificacio          *string               `json:"motiu_rectificacio"`
	Rectificatives             []RectificativeRef    `json:"rectificatives"`
	RemainingRectifiableAmount *float64              `json:"remaining_rectifiable_amount"`
	Lines                      []InvoiceLine         `json:"lines"`
	IVABreakdown               []InvoiceIVABreakdown `json:"iva_breakdown"`
	CreatedAt                  time.Time             `json:"created_at"`
	UpdatedAt                  time.Time             `json:"updated_at"`
}

type InvoiceFilter struct {
	Search         string
	Estat          *string
	TipusFactura   *string
	EstatCobrament *string
	SerieID        *string
	ClientID       *string
	From           *string
	To             *string
	Year           *int
	Page           int
	PageSize       int
}

type InvoiceCreateRequest struct {
	ClientID        string             `json:"client_id"`
	SerieID         string             `json:"serie_id"`
	DataEmissio     string             `json:"data_emissio"`
	DataVenciment   *string            `json:"data_venciment"`
	FormaPagament   string             `json:"forma_pagament"`
	Periode         *string            `json:"periode"`
	Notes           string             `json:"notes"`
	EmitImmediately bool               `json:"emit_immediately"`
	Lines           []InvoiceLineInput `json:"lines"`
}

type InvoiceUpdateRequest struct {
	ClientID      string             `json:"client_id"`
	SerieID       string             `json:"serie_id"`
	DataEmissio   string             `json:"data_emissio"`
	DataVenciment *string            `json:"data_venciment"`
	FormaPagament string             `json:"forma_pagament"`
	Periode       *string            `json:"periode"`
	Notes         string             `json:"notes"`
	Lines         []InvoiceLineInput `json:"lines"`
}

type UpdateInvoicePaymentRequest struct {
	EstatCobrament string  `json:"estat_cobrament"`
	DataCobrament  *string `json:"data_cobrament"`
	NotesCobrament string  `json:"notes_cobrament"`
}

type CreateRectificativeRequest struct {
	SerieID           string             `json:"serie_id"`
	DataEmissio       string             `json:"data_emissio"`
	MotiuRectificacio string             `json:"motiu_rectificacio"`
	EmitImmediately   bool               `json:"emit_immediately"`
	Lines             []InvoiceLineInput `json:"lines"`
}

type SaveInvoiceParams struct {
	ClientID          string
	SerieID           string
	TipusFactura      string
	DataEmissio       string
	DataVenciment     *string
	Periode           *string
	FormaPagament     string
	Notes             string
	BaseImposable     float64
	TotalIVA          float64
	Total             float64
	CausaExempcio     string
	FacturaOrigenID   *string
	MotiuRectificacio *string
	Lines             []InvoiceLine
}

// TenantCertificateMetadata mai conté binari .p12/.pfx, clau privada ni contrasenya.
type TenantCertificateMetadata struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	Subject           string     `json:"subject"`
	NIF               string     `json:"nif"`
	Issuer            string     `json:"issuer"`
	SerialNumber      string     `json:"serial_number"`
	SHA256Fingerprint string     `json:"sha256_fingerprint"`
	ValidFrom         time.Time  `json:"valid_from"`
	ValidUntil        time.Time  `json:"valid_until"`
	ExpiryStatus      string     `json:"expiry_status"`
	DaysUntilExpiry   int        `json:"days_until_expiry"`
	Actiu             bool       `json:"actiu"`
	CreatedAt         time.Time  `json:"created_at"`
	DeactivatedAt     *time.Time `json:"deactivated_at"`
}

type CertificateListResponse struct {
	Active  *TenantCertificateMetadata  `json:"active"`
	History []TenantCertificateMetadata `json:"history"`
}

type StoreCertificateParams struct {
	TenantID           string
	Subject            string
	NIF                string
	Issuer             string
	SerialNumber       string
	SHA256Fingerprint  string
	ValidFrom          time.Time
	ValidUntil         time.Time
	P12Ciphertext      []byte
	P12Nonce           []byte
	PasswordCiphertext []byte
	PasswordNonce      []byte
}
