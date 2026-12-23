package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrTaxNameTaken       = errors.New("tax name already taken")
	ErrDefaultTaxRequired = errors.New("cannot deactivate or unset the default tax")
	ErrSeriesCodeTaken    = errors.New("series code already taken for this fiscal year")
	ErrSeriesInUse        = errors.New("series already has issued invoices")
	ErrInvoiceImmutable   = errors.New("issued invoice is immutable")
	ErrInvoiceNotIssued   = errors.New("invoice is not issued")
	ErrDuplicatePeriod    = errors.New("invoice already exists for this client and period")
)

type Repository interface {
	// Config
	GetConfig(ctx context.Context, tenantID string) (TenantBillingConfig, error)
	UpsertConfig(ctx context.Context, tenantID string, cfg TenantBillingConfig) (TenantBillingConfig, error)

	// Taxes
	EnsureDefaultTaxes(ctx context.Context, tenantID string) error
	ListTaxes(ctx context.Context, tenantID string, actiu *bool) ([]BillingTax, error)
	GetTaxByID(ctx context.Context, tenantID, taxID string) (BillingTax, error)
	CreateTax(ctx context.Context, tenantID string, in BillingTaxInput) (BillingTax, error)
	UpdateTax(ctx context.Context, tenantID, taxID string, in BillingTaxInput) (BillingTax, error)
	UpdateTaxStatus(ctx context.Context, tenantID, taxID string, actiu bool) (BillingTax, error)

	// Series
	ListSeries(ctx context.Context, tenantID string, f BillingSeriesFilter) ([]BillingSeries, error)
	GetSeriesByID(ctx context.Context, tenantID, seriesID string) (BillingSeries, error)
	CreateSeries(ctx context.Context, tenantID string, in BillingSeriesInput) (BillingSeries, error)
	UpdateSeries(ctx context.Context, tenantID, seriesID string, in BillingSeriesInput) (BillingSeries, error)
	UpdateSeriesStatus(ctx context.Context, tenantID, seriesID string, activa bool) (BillingSeries, error)

	// Clients
	ListClients(ctx context.Context, tenantID string, f BillingClientFilter) ([]BillingClient, int, error)
	GetClientByID(ctx context.Context, tenantID, clientID string) (BillingClient, error)
	GetClientByAthleteID(ctx context.Context, tenantID, athleteID string) (BillingClient, error)
	CreateClient(ctx context.Context, tenantID string, in BillingClientInput) (BillingClient, error)
	UpdateClient(ctx context.Context, tenantID, clientID string, in BillingClientInput) (BillingClient, error)
	UpdateClientStatus(ctx context.Context, tenantID, clientID string, actiu bool) (BillingClient, error)

	// Monthly grid
	ListMonthlyGridCandidates(ctx context.Context, tenantID, periode string) ([]MonthlyBillingGridItem, error)

	// Invoices
	ListInvoices(ctx context.Context, tenantID string, f InvoiceFilter) ([]InvoiceSummary, int, error)
	ListAthleteInvoices(ctx context.Context, tenantID, athleteID string, f InvoiceFilter) ([]InvoiceSummary, int, error)
	GetInvoiceByID(ctx context.Context, tenantID, invoiceID string) (InvoiceDetail, error)
	GetAthleteInvoiceByID(ctx context.Context, tenantID, athleteID, invoiceID string) (InvoiceDetail, error)
	CreateInvoice(ctx context.Context, tenantID string, p SaveInvoiceParams) (InvoiceDetail, error)
	UpdateDraftInvoice(ctx context.Context, tenantID, invoiceID string, p SaveInvoiceParams) (InvoiceDetail, error)
	DeleteDraftInvoice(ctx context.Context, tenantID, invoiceID string) error
	IssueInvoice(ctx context.Context, tenantID, invoiceID string, emissor EmissorSnapshot, client ClientSnapshot) (InvoiceDetail, error)
	UpdateInvoicePayment(ctx context.Context, tenantID, invoiceID string, req UpdateInvoicePaymentRequest) (InvoiceDetail, error)
	SumRectifiedTotal(ctx context.Context, tenantID, originInvoiceID string) (float64, error)

	// Certificates (metadata only on read!)
	ListCertificates(ctx context.Context, tenantID string) ([]TenantCertificateMetadata, error)
	InsertAndReplaceCertificate(ctx context.Context, p StoreCertificateParams) (TenantCertificateMetadata, error)
	DeactivateCertificate(ctx context.Context, tenantID, certID string) (TenantCertificateMetadata, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// --- Config ---

func (r *PostgresRepository) GetConfig(ctx context.Context, tenantID string) (TenantBillingConfig, error) {
	var cfg TenantBillingConfig
	err := r.pool.QueryRow(ctx, `
		SELECT rao_social, nom_comercial_fiscal, nif_cif, adreca, cp, poblacio,
		       provincia, pais, email_administracio, telefon, iban_principal,
		       peu_legal, iva_defecte::float8, dia_limit_pagament, updated_at
		FROM tenant_billing_config
		WHERE tenant_id = $1
	`, tenantID).Scan(
		&cfg.RaoSocial, &cfg.NomComercialFiscal, &cfg.NIFCIF, &cfg.Adreca, &cfg.CP, &cfg.Poblacio,
		&cfg.Provincia, &cfg.Pais, &cfg.EmailAdministracio, &cfg.Telefon, &cfg.IBANPrincipal,
		&cfg.PeuLegal, &cfg.IVADefecte, &cfg.DiaLimitPagament, &cfg.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantBillingConfig{
			Pais:             DefaultCountry,
			IVADefecte:       21,
			DiaLimitPagament: 5,
		}, nil
	}
	return cfg, err
}

func (r *PostgresRepository) UpsertConfig(ctx context.Context, tenantID string, cfg TenantBillingConfig) (TenantBillingConfig, error) {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO tenant_billing_config (
			tenant_id, rao_social, nom_comercial_fiscal, nif_cif, adreca, cp, poblacio,
			provincia, pais, email_administracio, telefon, iban_principal,
			peu_legal, iva_defecte, dia_limit_pagament, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, now())
		ON CONFLICT (tenant_id) DO UPDATE SET
			rao_social = EXCLUDED.rao_social,
			nom_comercial_fiscal = EXCLUDED.nom_comercial_fiscal,
			nif_cif = EXCLUDED.nif_cif,
			adreca = EXCLUDED.adreca,
			cp = EXCLUDED.cp,
			poblacio = EXCLUDED.poblacio,
			provincia = EXCLUDED.provincia,
			pais = EXCLUDED.pais,
			email_administracio = EXCLUDED.email_administracio,
			telefon = EXCLUDED.telefon,
			iban_principal = EXCLUDED.iban_principal,
			peu_legal = EXCLUDED.peu_legal,
			iva_defecte = EXCLUDED.iva_defecte,
			dia_limit_pagament = EXCLUDED.dia_limit_pagament,
			updated_at = now()
	`, tenantID, cfg.RaoSocial, cfg.NomComercialFiscal, cfg.NIFCIF, cfg.Adreca, cfg.CP, cfg.Poblacio,
		cfg.Provincia, cfg.Pais, cfg.EmailAdministracio, cfg.Telefon, cfg.IBANPrincipal,
		cfg.PeuLegal, cfg.IVADefecte, cfg.DiaLimitPagament)
	if err != nil {
		return TenantBillingConfig{}, err
	}
	return r.GetConfig(ctx, tenantID)
}

// --- Taxes (Q2 seed automàtic editable) ---

func (r *PostgresRepository) EnsureDefaultTaxes(ctx context.Context, tenantID string) error {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM billing_taxes WHERE tenant_id = $1`, tenantID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	defaults := []struct {
		nom   string
		pct   float64
		causa string
		def   bool
	}{
		{"IVA General", 21, "", true},
		{"IVA Reduït", 10, "", false},
		{"IVA Superreduït", 4, "", false},
		{"Exempt", 0, "Art. 20 LIVA", false},
	}
	for _, d := range defaults {
		if _, err := tx.Exec(ctx, `
			INSERT INTO billing_taxes (tenant_id, nom, percentatge, causa_exempcio, per_defecte, actiu)
			VALUES ($1, $2, $3, $4, $5, TRUE)
			ON CONFLICT DO NOTHING
		`, tenantID, d.nom, d.pct, d.causa, d.def); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) ListTaxes(ctx context.Context, tenantID string, actiu *bool) ([]BillingTax, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, tenant_id, nom, percentatge::float8, causa_exempcio, per_defecte, actiu, created_at, updated_at
		FROM billing_taxes
		WHERE tenant_id = $1 AND ($2::boolean IS NULL OR actiu = $2)
		ORDER BY per_defecte DESC, percentatge DESC, nom ASC
	`, tenantID, actiu)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BillingTax, 0)
	for rows.Next() {
		var t BillingTax
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Nom, &t.Percentatge, &t.CausaExempcio, &t.PerDefecte, &t.Actiu, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetTaxByID(ctx context.Context, tenantID, taxID string) (BillingTax, error) {
	var t BillingTax
	err := r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, nom, percentatge::float8, causa_exempcio, per_defecte, actiu, created_at, updated_at
		FROM billing_taxes
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, taxID).Scan(&t.ID, &t.TenantID, &t.Nom, &t.Percentatge, &t.CausaExempcio, &t.PerDefecte, &t.Actiu, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingTax{}, ErrNotFound
	}
	return t, err
}

func (r *PostgresRepository) CreateTax(ctx context.Context, tenantID string, in BillingTaxInput) (BillingTax, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return BillingTax{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if in.PerDefecte {
		if _, err := tx.Exec(ctx, `UPDATE billing_taxes SET per_defecte = FALSE, updated_at = now() WHERE tenant_id = $1 AND per_defecte = TRUE`, tenantID); err != nil {
			return BillingTax{}, err
		}
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO billing_taxes (tenant_id, nom, percentatge, causa_exempcio, per_defecte, actiu)
		VALUES ($1, $2, $3, $4, $5, TRUE)
		RETURNING id
	`, tenantID, in.Nom, *in.Percentatge, in.CausaExempcio, in.PerDefecte).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return BillingTax{}, ErrTaxNameTaken
		}
		return BillingTax{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BillingTax{}, err
	}
	return r.GetTaxByID(ctx, tenantID, id)
}

func (r *PostgresRepository) UpdateTax(ctx context.Context, tenantID, taxID string, in BillingTaxInput) (BillingTax, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return BillingTax{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentDefault bool
	err = tx.QueryRow(ctx, `SELECT per_defecte FROM billing_taxes WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, taxID).Scan(&currentDefault)
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingTax{}, ErrNotFound
	}
	if err != nil {
		return BillingTax{}, err
	}
	if currentDefault && !in.PerDefecte {
		return BillingTax{}, ErrDefaultTaxRequired
	}
	if in.PerDefecte && !currentDefault {
		if _, err := tx.Exec(ctx, `UPDATE billing_taxes SET per_defecte = FALSE, updated_at = now() WHERE tenant_id = $1 AND per_defecte = TRUE`, tenantID); err != nil {
			return BillingTax{}, err
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE billing_taxes
		SET nom = $3, percentatge = $4, causa_exempcio = $5, per_defecte = $6, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, taxID, in.Nom, *in.Percentatge, in.CausaExempcio, in.PerDefecte)
	if err != nil {
		if isUniqueViolation(err) {
			return BillingTax{}, ErrTaxNameTaken
		}
		return BillingTax{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BillingTax{}, err
	}
	return r.GetTaxByID(ctx, tenantID, taxID)
}

func (r *PostgresRepository) UpdateTaxStatus(ctx context.Context, tenantID, taxID string, actiu bool) (BillingTax, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return BillingTax{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var perDefecte bool
	err = tx.QueryRow(ctx, `
		SELECT per_defecte FROM billing_taxes WHERE tenant_id = $1 AND id = $2 FOR UPDATE
	`, tenantID, taxID).Scan(&perDefecte)
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingTax{}, ErrNotFound
	}
	if err != nil {
		return BillingTax{}, err
	}
	if !actiu && perDefecte {
		return BillingTax{}, ErrDefaultTaxRequired
	}
	_, err = tx.Exec(ctx, `
		UPDATE billing_taxes SET actiu = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, taxID, actiu)
	if err != nil {
		if isUniqueViolation(err) {
			return BillingTax{}, ErrTaxNameTaken
		}
		return BillingTax{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BillingTax{}, err
	}
	return r.GetTaxByID(ctx, tenantID, taxID)
}

// --- Series ---

const seriesSelectSQL = `
	SELECT s.id, s.tenant_id, s.codi, s.descripcio, s.tipus, s.any_fiscal, s.prefix,
	       s.ultim_numero, s.activa,
	       EXISTS (SELECT 1 FROM invoices i WHERE i.tenant_id = s.tenant_id AND i.serie_id = s.id AND i.estat = 'emesa') AS has_issued_invoices,
	       s.created_at, s.updated_at
	FROM billing_series s
`

func scanSeries(row pgx.Row) (BillingSeries, error) {
	var s BillingSeries
	err := row.Scan(
		&s.ID, &s.TenantID, &s.Codi, &s.Descripcio, &s.Tipus, &s.AnyFiscal, &s.Prefix,
		&s.UltimNumero, &s.Activa, &s.HasIssuedInvoices, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == nil {
		s.NextNumberPreview = formatInvoiceNumber(s.Prefix, s.UltimNumero+1)
	}
	return s, err
}

func (r *PostgresRepository) ListSeries(ctx context.Context, tenantID string, f BillingSeriesFilter) ([]BillingSeries, error) {
	rows, err := r.pool.Query(ctx, seriesSelectSQL+`
		WHERE s.tenant_id = $1
		  AND ($2::text IS NULL OR s.tipus = $2)
		  AND ($3::int IS NULL OR s.any_fiscal = $3)
		  AND ($4::boolean IS NULL OR s.activa = $4)
		ORDER BY s.any_fiscal DESC, s.tipus ASC, s.codi ASC
	`, tenantID, f.Tipus, f.AnyFiscal, f.Activa)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BillingSeries, 0)
	for rows.Next() {
		s, err := scanSeries(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetSeriesByID(ctx context.Context, tenantID, seriesID string) (BillingSeries, error) {
	s, err := scanSeries(r.pool.QueryRow(ctx, seriesSelectSQL+`WHERE s.tenant_id = $1 AND s.id = $2`, tenantID, seriesID))
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingSeries{}, ErrNotFound
	}
	return s, err
}

func (r *PostgresRepository) CreateSeries(ctx context.Context, tenantID string, in BillingSeriesInput) (BillingSeries, error) {
	ultim := 0
	if in.UltimNumero != nil {
		ultim = *in.UltimNumero
	}
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO billing_series (tenant_id, codi, descripcio, tipus, any_fiscal, prefix, ultim_numero, activa)
		VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
		RETURNING id
	`, tenantID, in.Codi, in.Descripcio, in.Tipus, in.AnyFiscal, in.Prefix, ultim).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return BillingSeries{}, ErrSeriesCodeTaken
		}
		return BillingSeries{}, err
	}
	return r.GetSeriesByID(ctx, tenantID, id)
}

func (r *PostgresRepository) UpdateSeries(ctx context.Context, tenantID, seriesID string, in BillingSeriesInput) (BillingSeries, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return BillingSeries{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var curTipus, curPrefix string
	var curAny, curUltim int
	err = tx.QueryRow(ctx, `
		SELECT tipus, any_fiscal, prefix, ultim_numero
		FROM billing_series
		WHERE tenant_id = $1 AND id = $2
		FOR UPDATE
	`, tenantID, seriesID).Scan(&curTipus, &curAny, &curPrefix, &curUltim)
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingSeries{}, ErrNotFound
	}
	if err != nil {
		return BillingSeries{}, err
	}

	var hasIssued bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM invoices WHERE tenant_id = $1 AND serie_id = $2 AND estat = 'emesa')
	`, tenantID, seriesID).Scan(&hasIssued); err != nil {
		return BillingSeries{}, err
	}

	ultim := curUltim
	if in.UltimNumero != nil {
		ultim = *in.UltimNumero
	}
	if hasIssued {
		if in.Tipus != curTipus || in.AnyFiscal != curAny || in.Prefix != curPrefix || ultim != curUltim {
			return BillingSeries{}, ErrSeriesInUse
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE billing_series
		SET codi = $3, descripcio = $4, tipus = $5, any_fiscal = $6, prefix = $7, ultim_numero = $8, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, seriesID, in.Codi, in.Descripcio, in.Tipus, in.AnyFiscal, in.Prefix, ultim)
	if err != nil {
		if isUniqueViolation(err) {
			return BillingSeries{}, ErrSeriesCodeTaken
		}
		return BillingSeries{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BillingSeries{}, err
	}
	return r.GetSeriesByID(ctx, tenantID, seriesID)
}

func (r *PostgresRepository) UpdateSeriesStatus(ctx context.Context, tenantID, seriesID string, activa bool) (BillingSeries, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE billing_series SET activa = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenantID, seriesID, activa)
	if err != nil {
		return BillingSeries{}, err
	}
	if tag.RowsAffected() == 0 {
		return BillingSeries{}, ErrNotFound
	}
	return r.GetSeriesByID(ctx, tenantID, seriesID)
}

// --- Clients (taula única Q4 Opció A) ---

const clientSelectSQL = `
	SELECT id, tenant_id, athlete_id, nom_fiscal, tipus_id_fiscal, nif_cif, adreca, cp,
	       poblacio, provincia, pais, email, telefon, forma_pagament, iban, actiu, created_at, updated_at
	FROM billing_clients
`

func scanClient(row pgx.Row) (BillingClient, error) {
	var c BillingClient
	err := row.Scan(
		&c.ID, &c.TenantID, &c.AthleteID, &c.NomFiscal, &c.TipusIDFiscal, &c.NIFCIF, &c.Adreca, &c.CP,
		&c.Poblacio, &c.Provincia, &c.Pais, &c.Email, &c.Telefon, &c.FormaPagament, &c.IBAN, &c.Actiu, &c.CreatedAt, &c.UpdatedAt,
	)
	if err == nil {
		c.FiscalComplete = len(missingClientFiscalFields(c.NomFiscal, c.NIFCIF)) == 0
	}
	return c, err
}

func (r *PostgresRepository) ListClients(ctx context.Context, tenantID string, f BillingClientFilter) ([]BillingClient, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"
	var tipus string
	if f.Tipus != nil {
		tipus = *f.Tipus
	}
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM billing_clients
		WHERE tenant_id = $1
		  AND ($2 = '%%' OR LOWER(nom_fiscal) LIKE $2 OR LOWER(nif_cif) LIKE $2 OR LOWER(email) LIKE $2)
		  AND ($3 = '' OR ($3 = 'atleta' AND athlete_id IS NOT NULL) OR ($3 = 'extern' AND athlete_id IS NULL))
		  AND ($4::boolean IS NULL OR actiu = $4)
	`, tenantID, pattern, tipus, f.Actiu).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, clientSelectSQL+`
		WHERE tenant_id = $1
		  AND ($2 = '%%' OR LOWER(nom_fiscal) LIKE $2 OR LOWER(nif_cif) LIKE $2 OR LOWER(email) LIKE $2)
		  AND ($3 = '' OR ($3 = 'atleta' AND athlete_id IS NOT NULL) OR ($3 = 'extern' AND athlete_id IS NULL))
		  AND ($4::boolean IS NULL OR actiu = $4)
		ORDER BY actiu DESC, nom_fiscal ASC, id ASC
		LIMIT $5 OFFSET $6
	`, tenantID, pattern, tipus, f.Actiu, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]BillingClient, 0)
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

func (r *PostgresRepository) GetClientByID(ctx context.Context, tenantID, clientID string) (BillingClient, error) {
	c, err := scanClient(r.pool.QueryRow(ctx, clientSelectSQL+`WHERE tenant_id = $1 AND id = $2`, tenantID, clientID))
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingClient{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) GetClientByAthleteID(ctx context.Context, tenantID, athleteID string) (BillingClient, error) {
	c, err := scanClient(r.pool.QueryRow(ctx, clientSelectSQL+`WHERE tenant_id = $1 AND athlete_id = $2`, tenantID, athleteID))
	if errors.Is(err, pgx.ErrNoRows) {
		return BillingClient{}, ErrNotFound
	}
	return c, err
}

func (r *PostgresRepository) CreateClient(ctx context.Context, tenantID string, in BillingClientInput) (BillingClient, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO billing_clients (
			tenant_id, athlete_id, nom_fiscal, tipus_id_fiscal, nif_cif,
			adreca, cp, poblacio, provincia, pais, email, telefon, forma_pagament, iban, actiu
		)
		VALUES ($1, NULL, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, TRUE)
		RETURNING id
	`, tenantID, in.NomFiscal, in.TipusIDFiscal, in.NIFCIF,
		in.Adreca, in.CP, in.Poblacio, in.Provincia, in.Pais, in.Email, in.Telefon, in.FormaPagament, in.IBAN).Scan(&id)
	if err != nil {
		return BillingClient{}, err
	}
	return r.GetClientByID(ctx, tenantID, id)
}

func (r *PostgresRepository) UpdateClient(ctx context.Context, tenantID, clientID string, in BillingClientInput) (BillingClient, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE billing_clients
		SET nom_fiscal = $3, tipus_id_fiscal = $4, nif_cif = $5,
		    adreca = $6, cp = $7, poblacio = $8, provincia = $9, pais = $10,
		    email = $11, telefon = $12, forma_pagament = $13, iban = $14, updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, clientID, in.NomFiscal, in.TipusIDFiscal, in.NIFCIF,
		in.Adreca, in.CP, in.Poblacio, in.Provincia, in.Pais, in.Email, in.Telefon, in.FormaPagament, in.IBAN)
	if err != nil {
		return BillingClient{}, err
	}
	if tag.RowsAffected() == 0 {
		return BillingClient{}, ErrNotFound
	}
	return r.GetClientByID(ctx, tenantID, clientID)
}

func (r *PostgresRepository) UpdateClientStatus(ctx context.Context, tenantID, clientID string, actiu bool) (BillingClient, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE billing_clients SET actiu = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenantID, clientID, actiu)
	if err != nil {
		return BillingClient{}, err
	}
	if tag.RowsAffected() == 0 {
		return BillingClient{}, ErrNotFound
	}
	return r.GetClientByID(ctx, tenantID, clientID)
}

// --- Monthly grid ---

func (r *PostgresRepository) ListMonthlyGridCandidates(ctx context.Context, tenantID, periode string) ([]MonthlyBillingGridItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			a.id,
			bc.id,
			u.nom,
			u.cognoms,
			art.id,
			art.codi,
			art.nom,
			art.periodicitat_mesos,
			art.preu_base::float8,
			art.iva_percentatge::float8,
			art.preu_pvp::float8,
			bc.forma_pagament,
			bc.nom_fiscal,
			bc.nif_cif,
			last_inv.data_emissio,
			last_inv.numero_factura
		FROM athletes a
		JOIN users u ON u.id = a.user_id
		JOIN billing_clients bc ON bc.tenant_id = a.tenant_id AND bc.athlete_id = a.id
		JOIN articles art ON art.tenant_id = a.tenant_id AND art.id = a.article_quota_id
		LEFT JOIN LATERAL (
			SELECT TO_CHAR(i.data_emissio, 'YYYY-MM-DD') AS data_emissio, i.numero_factura
			FROM invoices i
			WHERE i.tenant_id = a.tenant_id
			  AND i.client_id = bc.id
			  AND i.tipus_factura = 'F1'
			  AND i.estat = 'emesa'
			ORDER BY i.data_emissio DESC, i.emesa_at DESC
			LIMIT 1
		) last_inv ON TRUE
		WHERE a.tenant_id = $1
		  AND a.actiu = TRUE
		  AND a.pausat_facturacio = FALSE
		  AND a.article_quota_id IS NOT NULL
		  AND art.actiu = TRUE
		  AND art.categoria = 'quota_recurrent'
		  AND NOT EXISTS (
			SELECT 1 FROM invoices i2
			WHERE i2.tenant_id = a.tenant_id
			  AND i2.client_id = bc.id
			  AND i2.tipus_factura = 'F1'
			  AND i2.periode = $2
		  )
		ORDER BY u.nom ASC, u.cognoms ASC
	`, tenantID, periode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]MonthlyBillingGridItem, 0)
	for rows.Next() {
		var item MonthlyBillingGridItem
		var nomFiscal, nifCIF string
		if err := rows.Scan(
			&item.AthleteID, &item.ClientID, &item.AthleteNom, &item.AthleteCognoms,
			&item.ArticleID, &item.ArticleCodi, &item.ArticleNom, &item.PeriodicitatMesos,
			&item.BaseImposable, &item.IVAPercentatge, &item.Total, &item.FormaPagament,
			&nomFiscal, &nifCIF, &item.LastIssuedDate, &item.LastIssuedNumber,
		); err != nil {
			return nil, err
		}
		item.IVAImport = round2(item.Total - item.BaseImposable)
		missing := missingClientFiscalFields(nomFiscal, nifCIF)
		item.MissingFiscalFields = missing
		item.FiscalComplete = len(missing) == 0
		out = append(out, item)
	}
	return out, rows.Err()
}

// --- Invoices ---

func (r *PostgresRepository) ListInvoices(ctx context.Context, tenantID string, f InvoiceFilter) ([]InvoiceSummary, int, error) {
	return r.listInvoicesScoped(ctx, tenantID, nil, f)
}

func (r *PostgresRepository) ListAthleteInvoices(ctx context.Context, tenantID, athleteID string, f InvoiceFilter) ([]InvoiceSummary, int, error) {
	issued := InvoiceStatusIssued
	f.Estat = &issued
	return r.listInvoicesScoped(ctx, tenantID, &athleteID, f)
}

func (r *PostgresRepository) listInvoicesScoped(ctx context.Context, tenantID string, athleteID *string, f InvoiceFilter) ([]InvoiceSummary, int, error) {
	pattern := "%" + strings.ToLower(strings.TrimSpace(f.Search)) + "%"
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM invoices i
		JOIN billing_clients bc ON bc.id = i.client_id AND bc.tenant_id = i.tenant_id
		WHERE i.tenant_id = $1
		  AND ($2::uuid IS NULL OR bc.athlete_id = $2)
		  AND ($3 = '%%' OR LOWER(COALESCE(i.numero_factura, '')) LIKE $3 OR LOWER(bc.nom_fiscal) LIKE $3 OR LOWER(bc.nif_cif) LIKE $3)
		  AND ($4::text IS NULL OR i.estat = $4)
		  AND ($5::text IS NULL OR i.tipus_factura = $5)
		  AND ($6::text IS NULL OR i.estat_cobrament = $6)
		  AND ($7::uuid IS NULL OR i.serie_id = $7)
		  AND ($8::uuid IS NULL OR i.client_id = $8)
		  AND ($9::date IS NULL OR i.data_emissio >= $9::date)
		  AND ($10::date IS NULL OR i.data_emissio <= $10::date)
		  AND ($11::int IS NULL OR (i.data_emissio >= make_date($11, 1, 1) AND i.data_emissio < make_date($11 + 1, 1, 1)))
	`, tenantID, athleteID, pattern, f.Estat, f.TipusFactura, f.EstatCobrament, f.SerieID, f.ClientID, f.From, f.To, f.Year).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	offset := (f.Page - 1) * f.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT
			i.id, i.tenant_id, i.client_id,
			COALESCE(i.client_snapshot->>'nom_fiscal', bc.nom_fiscal),
			COALESCE(i.client_snapshot->>'nif_cif', bc.nif_cif),
			i.serie_id, s.codi, i.numero_factura, i.tipus_factura, i.estat,
			TO_CHAR(i.data_emissio, 'YYYY-MM-DD'), i.periode,
			i.base_imposable::float8, i.total_iva::float8, i.total::float8,
			i.estat_cobrament, i.factura_origen_id, orig.numero_factura, i.created_at
		FROM invoices i
		JOIN billing_clients bc ON bc.id = i.client_id AND bc.tenant_id = i.tenant_id
		JOIN billing_series s ON s.id = i.serie_id AND s.tenant_id = i.tenant_id
		LEFT JOIN invoices orig ON orig.id = i.factura_origen_id AND orig.tenant_id = i.tenant_id
		WHERE i.tenant_id = $1
		  AND ($2::uuid IS NULL OR bc.athlete_id = $2)
		  AND ($3 = '%%' OR LOWER(COALESCE(i.numero_factura, '')) LIKE $3 OR LOWER(bc.nom_fiscal) LIKE $3 OR LOWER(bc.nif_cif) LIKE $3)
		  AND ($4::text IS NULL OR i.estat = $4)
		  AND ($5::text IS NULL OR i.tipus_factura = $5)
		  AND ($6::text IS NULL OR i.estat_cobrament = $6)
		  AND ($7::uuid IS NULL OR i.serie_id = $7)
		  AND ($8::uuid IS NULL OR i.client_id = $8)
		  AND ($9::date IS NULL OR i.data_emissio >= $9::date)
		  AND ($10::date IS NULL OR i.data_emissio <= $10::date)
		  AND ($11::int IS NULL OR (i.data_emissio >= make_date($11, 1, 1) AND i.data_emissio < make_date($11 + 1, 1, 1)))
		ORDER BY i.data_emissio DESC, i.created_at DESC, i.id DESC
		LIMIT $12 OFFSET $13
	`, tenantID, athleteID, pattern, f.Estat, f.TipusFactura, f.EstatCobrament, f.SerieID, f.ClientID, f.From, f.To, f.Year, f.PageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]InvoiceSummary, 0)
	for rows.Next() {
		var s InvoiceSummary
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.ClientID, &s.ClientNomFiscal, &s.ClientNIFCIF,
			&s.SerieID, &s.SerieCodi, &s.NumeroFactura, &s.TipusFactura, &s.Estat,
			&s.DataEmissio, &s.Periode, &s.BaseImposable, &s.TotalIVA, &s.Total,
			&s.EstatCobrament, &s.FacturaOrigenID, &s.FacturaOrigenNumero, &s.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

func (r *PostgresRepository) GetInvoiceByID(ctx context.Context, tenantID, invoiceID string) (InvoiceDetail, error) {
	return r.getInvoiceDetailScoped(ctx, tenantID, nil, invoiceID)
}

func (r *PostgresRepository) GetAthleteInvoiceByID(ctx context.Context, tenantID, athleteID, invoiceID string) (InvoiceDetail, error) {
	return r.getInvoiceDetailScoped(ctx, tenantID, &athleteID, invoiceID)
}

func (r *PostgresRepository) getInvoiceDetailScoped(ctx context.Context, tenantID string, athleteID *string, invoiceID string) (InvoiceDetail, error) {
	var d InvoiceDetail
	var emissorRaw, clientRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT
			i.id, i.tenant_id, i.client_id,
			COALESCE(i.client_snapshot->>'nom_fiscal', bc.nom_fiscal),
			COALESCE(i.client_snapshot->>'nif_cif', bc.nif_cif),
			i.serie_id, s.codi, i.numero_factura, i.tipus_factura, i.estat,
			TO_CHAR(i.data_emissio, 'YYYY-MM-DD'),
			CASE WHEN i.data_venciment IS NULL THEN NULL ELSE TO_CHAR(i.data_venciment, 'YYYY-MM-DD') END,
			i.emesa_at, i.periode, i.forma_pagament, i.notes,
			i.base_imposable::float8, i.total_iva::float8, i.total::float8,
			i.causa_exempcio, i.estat_cobrament,
			CASE WHEN i.data_cobrament IS NULL THEN NULL ELSE TO_CHAR(i.data_cobrament, 'YYYY-MM-DD') END,
			i.notes_cobrament, i.emissor_snapshot, i.client_snapshot,
			i.verifactu_estat, i.verifactu_hash, i.verifactu_prev_hash, i.verifactu_qr_data,
			i.verifactu_sent_at, i.verifactu_response_ref,
			i.factura_origen_id, orig.numero_factura, i.motiu_rectificacio,
			i.created_at, i.updated_at
		FROM invoices i
		JOIN billing_clients bc ON bc.id = i.client_id AND bc.tenant_id = i.tenant_id
		JOIN billing_series s ON s.id = i.serie_id AND s.tenant_id = i.tenant_id
		LEFT JOIN invoices orig ON orig.id = i.factura_origen_id AND orig.tenant_id = i.tenant_id
		WHERE i.tenant_id = $1 AND i.id = $2
		  AND ($3::uuid IS NULL OR (bc.athlete_id = $3 AND i.estat = 'emesa'))
	`, tenantID, invoiceID, athleteID).Scan(
		&d.ID, &d.TenantID, &d.ClientID, &d.ClientNomFiscal, &d.ClientNIFCIF,
		&d.SerieID, &d.SerieCodi, &d.NumeroFactura, &d.TipusFactura, &d.Estat,
		&d.DataEmissio, &d.DataVenciment, &d.EmesaAt, &d.Periode, &d.FormaPagament, &d.Notes,
		&d.BaseImposable, &d.TotalIVA, &d.Total, &d.CausaExempcio,
		&d.EstatCobrament, &d.DataCobrament, &d.NotesCobrament, &emissorRaw, &clientRaw,
		&d.Verifactu.Estat, &d.Verifactu.Hash, &d.Verifactu.PrevHash, &d.Verifactu.QRData,
		&d.Verifactu.SentAt, &d.Verifactu.ResponseRef,
		&d.FacturaOrigenID, &d.FacturaOrigenNumero, &d.MotiuRectificacio,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return InvoiceDetail{}, ErrNotFound
	}
	if err != nil {
		return InvoiceDetail{}, err
	}
	if len(emissorRaw) > 0 && string(emissorRaw) != "null" {
		var es EmissorSnapshot
		if err := json.Unmarshal(emissorRaw, &es); err == nil {
			d.EmissorSnapshot = &es
		}
	}
	if len(clientRaw) > 0 && string(clientRaw) != "null" {
		var cs ClientSnapshot
		if err := json.Unmarshal(clientRaw, &cs); err == nil {
			d.ClientSnapshot = &cs
		}
	}

	lineRows, err := r.pool.Query(ctx, `
		SELECT id, ordre, article_id, descripcio, quantitat::float8, preu_unitari::float8,
		       iva_percentatge::float8, causa_exempcio, base_linia::float8, iva_linia::float8, total_linia::float8
		FROM invoice_lines
		WHERE tenant_id = $1 AND invoice_id = $2
		ORDER BY ordre ASC
	`, tenantID, invoiceID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	defer lineRows.Close()
	d.Lines = make([]InvoiceLine, 0)
	for lineRows.Next() {
		var l InvoiceLine
		if err := lineRows.Scan(&l.ID, &l.Ordre, &l.ArticleID, &l.Descripcio, &l.Quantitat, &l.PreuUnitari, &l.IVAPercentatge, &l.CausaExempcio, &l.BaseLinia, &l.IVALinia, &l.TotalLinia); err != nil {
			return InvoiceDetail{}, err
		}
		d.Lines = append(d.Lines, l)
	}
	if err := lineRows.Err(); err != nil {
		return InvoiceDetail{}, err
	}
	d.IVABreakdown = buildIVABreakdown(d.Lines)

	rectRows, err := r.pool.Query(ctx, `
		SELECT id, numero_factura, estat, TO_CHAR(data_emissio, 'YYYY-MM-DD'), total::float8
		FROM invoices
		WHERE tenant_id = $1 AND factura_origen_id = $2
		ORDER BY created_at DESC
	`, tenantID, invoiceID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	defer rectRows.Close()
	d.Rectificatives = make([]RectificativeRef, 0)
	var rectSum float64
	for rectRows.Next() {
		var rr RectificativeRef
		if err := rectRows.Scan(&rr.ID, &rr.NumeroFactura, &rr.Estat, &rr.DataEmissio, &rr.Total); err != nil {
			return InvoiceDetail{}, err
		}
		d.Rectificatives = append(d.Rectificatives, rr)
		rectSum += rr.Total
	}
	if err := rectRows.Err(); err != nil {
		return InvoiceDetail{}, err
	}
	if d.TipusFactura == InvoiceTypeF1 && d.Estat == InvoiceStatusIssued {
		rem := round2(d.Total + rectSum) // rectSum és negatiu (Q7)
		if rem < 0 {
			rem = 0
		}
		d.RemainingRectifiableAmount = &rem
	}
	return d, nil
}

func (r *PostgresRepository) CreateInvoice(ctx context.Context, tenantID string, p SaveInvoiceParams) (InvoiceDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return InvoiceDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var invoiceID string
	err = tx.QueryRow(ctx, `
		INSERT INTO invoices (
			tenant_id, client_id, serie_id, tipus_factura, estat, data_emissio, data_venciment,
			periode, forma_pagament, notes, base_imposable, total_iva, total, causa_exempcio,
			estat_cobrament, factura_origen_id, motiu_rectificacio, verifactu_estat
		)
		VALUES ($1, $2, $3, $4, 'esborrany', $5::date, $6::date, $7, $8, $9, $10, $11, $12, $13, 'pendent', $14, $15, 'no_aplicable')
		RETURNING id
	`, tenantID, p.ClientID, p.SerieID, p.TipusFactura, p.DataEmissio, p.DataVenciment,
		p.Periode, p.FormaPagament, p.Notes, p.BaseImposable, p.TotalIVA, p.Total, p.CausaExempcio,
		p.FacturaOrigenID, p.MotiuRectificacio).Scan(&invoiceID)
	if err != nil {
		if isUniqueViolation(err) {
			return InvoiceDetail{}, ErrDuplicatePeriod
		}
		return InvoiceDetail{}, err
	}
	if err := replaceInvoiceLines(ctx, tx, tenantID, invoiceID, p.Lines); err != nil {
		return InvoiceDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return InvoiceDetail{}, err
	}
	return r.GetInvoiceByID(ctx, tenantID, invoiceID)
}

func (r *PostgresRepository) UpdateDraftInvoice(ctx context.Context, tenantID, invoiceID string, p SaveInvoiceParams) (InvoiceDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return InvoiceDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var estat string
	err = tx.QueryRow(ctx, `SELECT estat FROM invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, invoiceID).Scan(&estat)
	if errors.Is(err, pgx.ErrNoRows) {
		return InvoiceDetail{}, ErrNotFound
	}
	if err != nil {
		return InvoiceDetail{}, err
	}
	if estat != InvoiceStatusDraft {
		return InvoiceDetail{}, ErrInvoiceImmutable
	}

	_, err = tx.Exec(ctx, `
		UPDATE invoices
		SET client_id = $3, serie_id = $4, data_emissio = $5::date, data_venciment = $6::date,
		    periode = $7, forma_pagament = $8, notes = $9,
		    base_imposable = $10, total_iva = $11, total = $12, causa_exempcio = $13,
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, invoiceID, p.ClientID, p.SerieID, p.DataEmissio, p.DataVenciment,
		p.Periode, p.FormaPagament, p.Notes, p.BaseImposable, p.TotalIVA, p.Total, p.CausaExempcio)
	if err != nil {
		if isUniqueViolation(err) {
			return InvoiceDetail{}, ErrDuplicatePeriod
		}
		return InvoiceDetail{}, err
	}
	if err := replaceInvoiceLines(ctx, tx, tenantID, invoiceID, p.Lines); err != nil {
		return InvoiceDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return InvoiceDetail{}, err
	}
	return r.GetInvoiceByID(ctx, tenantID, invoiceID)
}

func replaceInvoiceLines(ctx context.Context, tx pgx.Tx, tenantID, invoiceID string, lines []InvoiceLine) error {
	if _, err := tx.Exec(ctx, `DELETE FROM invoice_lines WHERE tenant_id = $1 AND invoice_id = $2`, tenantID, invoiceID); err != nil {
		return err
	}
	for i, l := range lines {
		if _, err := tx.Exec(ctx, `
			INSERT INTO invoice_lines (
				tenant_id, invoice_id, ordre, article_id, descripcio, quantitat,
				preu_unitari, iva_percentatge, causa_exempcio, base_linia, iva_linia, total_linia
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, tenantID, invoiceID, i+1, l.ArticleID, l.Descripcio, l.Quantitat,
			l.PreuUnitari, l.IVAPercentatge, l.CausaExempcio, l.BaseLinia, l.IVALinia, l.TotalLinia); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) DeleteDraftInvoice(ctx context.Context, tenantID, invoiceID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var estat string
	err = tx.QueryRow(ctx, `SELECT estat FROM invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, invoiceID).Scan(&estat)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if estat != InvoiceStatusDraft {
		return ErrInvoiceImmutable
	}
	if _, err := tx.Exec(ctx, `DELETE FROM invoices WHERE tenant_id = $1 AND id = $2`, tenantID, invoiceID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) IssueInvoice(ctx context.Context, tenantID, invoiceID string, emissor EmissorSnapshot, client ClientSnapshot) (InvoiceDetail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return InvoiceDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var serieID, estat string
	err = tx.QueryRow(ctx, `
		SELECT serie_id, estat FROM invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE
	`, tenantID, invoiceID).Scan(&serieID, &estat)
	if errors.Is(err, pgx.ErrNoRows) {
		return InvoiceDetail{}, ErrNotFound
	}
	if err != nil {
		return InvoiceDetail{}, err
	}
	if estat != InvoiceStatusDraft {
		return InvoiceDetail{}, ErrInvoiceImmutable
	}

	// Bloqueig seqüencial atòmic sobre la sèrie (Q3: 5 dígits)
	var prefix string
	var ultim int
	var activa bool
	err = tx.QueryRow(ctx, `
		SELECT prefix, ultim_numero, activa FROM billing_series WHERE tenant_id = $1 AND id = $2 FOR UPDATE
	`, tenantID, serieID).Scan(&prefix, &ultim, &activa)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if !activa {
		return InvoiceDetail{}, &ValidationError{Message: "Series is inactive", Fields: map[string]string{"serie_id": "Series must be active"}}
	}
	nextNum := ultim + 1
	numero := formatInvoiceNumber(prefix, nextNum)

	if _, err := tx.Exec(ctx, `
		UPDATE billing_series SET ultim_numero = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2
	`, tenantID, serieID, nextNum); err != nil {
		return InvoiceDetail{}, err
	}

	emissorJSON, err := json.Marshal(emissor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	clientJSON, err := json.Marshal(client)
	if err != nil {
		return InvoiceDetail{}, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE invoices
		SET estat = 'emesa',
		    numero_factura = $3,
		    emesa_at = now(),
		    estat_cobrament = 'pendent',
		    emissor_snapshot = $4::jsonb,
		    client_snapshot = $5::jsonb,
		    verifactu_estat = 'no_aplicable',
		    updated_at = now()
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, invoiceID, numero, emissorJSON, clientJSON); err != nil {
		return InvoiceDetail{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return InvoiceDetail{}, err
	}
	return r.GetInvoiceByID(ctx, tenantID, invoiceID)
}

func (r *PostgresRepository) UpdateInvoicePayment(ctx context.Context, tenantID, invoiceID string, req UpdateInvoicePaymentRequest) (InvoiceDetail, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE invoices
		SET estat_cobrament = $3, data_cobrament = $4::date, notes_cobrament = $5, updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND estat = 'emesa'
	`, tenantID, invoiceID, req.EstatCobrament, req.DataCobrament, req.NotesCobrament)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if tag.RowsAffected() == 0 {
		var estat string
		err := r.pool.QueryRow(ctx, `SELECT estat FROM invoices WHERE tenant_id = $1 AND id = $2`, tenantID, invoiceID).Scan(&estat)
		if errors.Is(err, pgx.ErrNoRows) {
			return InvoiceDetail{}, ErrNotFound
		}
		if err != nil {
			return InvoiceDetail{}, err
		}
		return InvoiceDetail{}, ErrInvoiceNotIssued
	}
	return r.GetInvoiceByID(ctx, tenantID, invoiceID)
}

func (r *PostgresRepository) SumRectifiedTotal(ctx context.Context, tenantID, originInvoiceID string) (float64, error) {
	var sum float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total), 0)::float8
		FROM invoices
		WHERE tenant_id = $1 AND factura_origen_id = $2
	`, tenantID, originInvoiceID).Scan(&sum)
	return sum, err
}

// --- Certificates (Q9: BYTEA xifrat; zero exposició en SELECT) ---

const certMetadataSelectSQL = `
	SELECT id, tenant_id, subject, nif, issuer, serial_number, sha256_fingerprint,
	       valid_from, valid_until, actiu, created_at, deactivated_at
	FROM tenant_certificates
`

func scanCertMetadata(row pgx.Row) (TenantCertificateMetadata, error) {
	var m TenantCertificateMetadata
	err := row.Scan(
		&m.ID, &m.TenantID, &m.Subject, &m.NIF, &m.Issuer, &m.SerialNumber, &m.SHA256Fingerprint,
		&m.ValidFrom, &m.ValidUntil, &m.Actiu, &m.CreatedAt, &m.DeactivatedAt,
	)
	return m, err
}

func (r *PostgresRepository) ListCertificates(ctx context.Context, tenantID string) ([]TenantCertificateMetadata, error) {
	rows, err := r.pool.Query(ctx, certMetadataSelectSQL+`
		WHERE tenant_id = $1
		ORDER BY actiu DESC, created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TenantCertificateMetadata, 0)
	for rows.Next() {
		m, err := scanCertMetadata(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) InsertAndReplaceCertificate(ctx context.Context, p StoreCertificateParams) (TenantCertificateMetadata, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		UPDATE tenant_certificates
		SET actiu = FALSE, deactivated_at = now()
		WHERE tenant_id = $1 AND actiu = TRUE
	`, p.TenantID); err != nil {
		return TenantCertificateMetadata{}, err
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO tenant_certificates (
			tenant_id, subject, nif, issuer, serial_number, sha256_fingerprint,
			valid_from, valid_until, p12_ciphertext, p12_nonce, password_ciphertext, password_nonce, actiu
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, TRUE)
		RETURNING id
	`, p.TenantID, p.Subject, p.NIF, p.Issuer, p.SerialNumber, p.SHA256Fingerprint,
		p.ValidFrom, p.ValidUntil, p.P12Ciphertext, p.P12Nonce, p.PasswordCiphertext, p.PasswordNonce).Scan(&id)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}

	m, err := scanCertMetadata(tx.QueryRow(ctx, certMetadataSelectSQL+`WHERE tenant_id = $1 AND id = $2`, p.TenantID, id))
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantCertificateMetadata{}, err
	}
	return m, nil
}

func (r *PostgresRepository) DeactivateCertificate(ctx context.Context, tenantID, certID string) (TenantCertificateMetadata, error) {
	m, err := scanCertMetadata(r.pool.QueryRow(ctx, `
		UPDATE tenant_certificates
		SET actiu = FALSE, deactivated_at = COALESCE(deactivated_at, now())
		WHERE tenant_id = $1 AND id = $2
		RETURNING id, tenant_id, subject, nif, issuer, serial_number, sha256_fingerprint,
		          valid_from, valid_until, actiu, created_at, deactivated_at
	`, tenantID, certID))
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantCertificateMetadata{}, ErrNotFound
	}
	return m, err
}

func formatInvoiceNumber(prefix string, num int) string {
	return fmt.Sprintf("%s%05d", prefix, num)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
