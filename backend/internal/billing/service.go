package billing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/article"
	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/tenant"
)

var (
	ErrForbidden                 = errors.New("forbidden")
	ErrConfigIncomplete          = errors.New("tenant billing config is incomplete")
	ErrClientFiscalIncomplete    = errors.New("client fiscal data is incomplete")
	ErrInvalidRectification      = errors.New("cannot rectify this invoice")
	ErrRectificationExceedsTotal = errors.New("rectification exceeds remaining amount")

	periodRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	ibanRe   = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}$`)
)

type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type TenantBrandingProvider interface {
	GetBrandingAndStatus(ctx context.Context, tenantID string) (tenant.BrandingWithStatus, error)
}

type AthleteRefProvider interface {
	GetRefByUserID(ctx context.Context, tenantID, userID string) (athlete.Ref, error)
}

type ArticleRefProvider interface {
	GetRef(ctx context.Context, tenantID, articleID string) (article.Ref, error)
}

type Service struct {
	repo       Repository
	tenants    TenantBrandingProvider
	athletes   AthleteRefProvider
	articles   ArticleRefProvider
	certKeyRaw string
	now        func() time.Time
}

func NewService(
	repo Repository,
	tenants TenantBrandingProvider,
	athletes AthleteRefProvider,
	articles ArticleRefProvider,
	certKeyRaw string,
) *Service {
	return &Service{
		repo:       repo,
		tenants:    tenants,
		athletes:   athletes,
		articles:   articles,
		certKeyRaw: certKeyRaw,
		now:        time.Now,
	}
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

func missingConfigFields(cfg TenantBillingConfig) []string {
	var missing []string
	if strings.TrimSpace(cfg.RaoSocial) == "" {
		missing = append(missing, "rao_social")
	}
	if strings.TrimSpace(cfg.NIFCIF) == "" {
		missing = append(missing, "nif_cif")
	}
	if strings.TrimSpace(cfg.Adreca) == "" {
		missing = append(missing, "adreca")
	}
	if strings.TrimSpace(cfg.CP) == "" {
		missing = append(missing, "cp")
	}
	if strings.TrimSpace(cfg.Poblacio) == "" {
		missing = append(missing, "poblacio")
	}
	if strings.TrimSpace(cfg.Pais) == "" {
		missing = append(missing, "pais")
	}
	if missing == nil {
		missing = []string{}
	}
	return missing
}

func missingClientFiscalFields(nomFiscal, nifCIF string) []string {
	var missing []string
	if strings.TrimSpace(nomFiscal) == "" {
		missing = append(missing, "nom_fiscal")
	}
	if strings.TrimSpace(nifCIF) == "" {
		missing = append(missing, "nif_cif")
	}
	if missing == nil {
		missing = []string{}
	}
	return missing
}

func enrichConfig(cfg TenantBillingConfig) TenantBillingConfig {
	missing := missingConfigFields(cfg)
	cfg.MissingFields = missing
	cfg.IsComplete = len(missing) == 0
	return cfg
}

// --- Config ---

func (s *Service) GetConfig(ctx context.Context, actor authctx.AuthUser) (TenantBillingConfig, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return TenantBillingConfig{}, err
	}
	cfg, err := s.repo.GetConfig(ctx, tenantID)
	if err != nil {
		return TenantBillingConfig{}, err
	}
	return enrichConfig(cfg), nil
}

func (s *Service) UpdateConfig(ctx context.Context, actor authctx.AuthUser, req UpdateBillingConfigRequest) (TenantBillingConfig, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return TenantBillingConfig{}, err
	}
	fields := make(map[string]string)

	email := strings.TrimSpace(req.EmailAdministracio)
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			fields["email_administracio"] = "Invalid email format"
		}
	}
	var iban *string
	if req.IBANPrincipal != nil {
		cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(*req.IBANPrincipal), " ", ""))
		if cleaned != "" {
			if !ibanRe.MatchString(cleaned) {
				fields["iban_principal"] = "Invalid IBAN format"
			} else {
				iban = &cleaned
			}
		}
	}
	iva := 21.0
	if req.IVADefecte != nil {
		if *req.IVADefecte < 0 || *req.IVADefecte > 100 {
			fields["iva_defecte"] = "Must be between 0 and 100"
		} else {
			iva = round2(*req.IVADefecte)
		}
	}
	dia := 5
	if req.DiaLimitPagament != nil {
		if *req.DiaLimitPagament < 1 || *req.DiaLimitPagament > 31 {
			fields["dia_limit_pagament"] = "Must be between 1 and 31"
		} else {
			dia = *req.DiaLimitPagament
		}
	}
	pais := strings.ToUpper(strings.TrimSpace(req.Pais))
	if pais == "" {
		pais = DefaultCountry
	}
	if len(fields) > 0 {
		return TenantBillingConfig{}, &ValidationError{Message: "Invalid billing config", Fields: fields}
	}

	cfg, err := s.repo.UpsertConfig(ctx, tenantID, TenantBillingConfig{
		RaoSocial:          strings.TrimSpace(req.RaoSocial),
		NomComercialFiscal: strings.TrimSpace(req.NomComercialFiscal),
		NIFCIF:             strings.ToUpper(strings.TrimSpace(req.NIFCIF)),
		Adreca:             strings.TrimSpace(req.Adreca),
		CP:                 strings.TrimSpace(req.CP),
		Poblacio:           strings.TrimSpace(req.Poblacio),
		Provincia:          strings.TrimSpace(req.Provincia),
		Pais:               pais,
		EmailAdministracio: email,
		Telefon:            strings.TrimSpace(req.Telefon),
		IBANPrincipal:      iban,
		PeuLegal:           strings.TrimSpace(req.PeuLegal),
		IVADefecte:         iva,
		DiaLimitPagament:   dia,
	})
	if err != nil {
		return TenantBillingConfig{}, err
	}
	return enrichConfig(cfg), nil
}

// --- Taxes ---

func (s *Service) ListTaxes(ctx context.Context, actor authctx.AuthUser, actiu *bool) ([]BillingTax, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return nil, err
	}
	if err := s.repo.EnsureDefaultTaxes(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repo.ListTaxes(ctx, tenantID, actiu)
}

func (s *Service) CreateTax(ctx context.Context, actor authctx.AuthUser, in BillingTaxInput) (BillingTax, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingTax{}, err
	}
	if err := validateTaxInput(&in); err != nil {
		return BillingTax{}, err
	}
	return s.repo.CreateTax(ctx, tenantID, in)
}

func (s *Service) UpdateTax(ctx context.Context, actor authctx.AuthUser, taxID string, in BillingTaxInput) (BillingTax, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingTax{}, err
	}
	if _, err := uuid.Parse(taxID); err != nil {
		return BillingTax{}, ErrNotFound
	}
	if err := validateTaxInput(&in); err != nil {
		return BillingTax{}, err
	}
	return s.repo.UpdateTax(ctx, tenantID, taxID, in)
}

func (s *Service) UpdateTaxStatus(ctx context.Context, actor authctx.AuthUser, taxID string, req StatusToggleRequest) (BillingTax, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingTax{}, err
	}
	if _, err := uuid.Parse(taxID); err != nil {
		return BillingTax{}, ErrNotFound
	}
	if req.Actiu == nil || (!*req.Actiu && !req.Confirm) {
		return BillingTax{}, &ValidationError{Message: "Invalid status payload", Fields: map[string]string{"confirm": "Must be true to deactivate"}}
	}
	return s.repo.UpdateTaxStatus(ctx, tenantID, taxID, *req.Actiu)
}

func validateTaxInput(in *BillingTaxInput) error {
	fields := make(map[string]string)
	in.Nom = strings.TrimSpace(in.Nom)
	in.CausaExempcio = strings.TrimSpace(in.CausaExempcio)
	if in.Nom == "" || len(in.Nom) > 100 {
		fields["nom"] = "Must be between 1 and 100 characters"
	}
	if in.Percentatge == nil || *in.Percentatge < 0 || *in.Percentatge > 100 {
		fields["percentatge"] = "Must be between 0 and 100"
	} else {
		v := round2(*in.Percentatge)
		in.Percentatge = &v
	}
	if len(fields) > 0 {
		return &ValidationError{Message: "Invalid tax payload", Fields: fields}
	}
	return nil
}

// --- Series ---

func (s *Service) ListSeries(ctx context.Context, actor authctx.AuthUser, f BillingSeriesFilter) ([]BillingSeries, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return nil, err
	}
	return s.repo.ListSeries(ctx, tenantID, f)
}

func (s *Service) CreateSeries(ctx context.Context, actor authctx.AuthUser, in BillingSeriesInput) (BillingSeries, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingSeries{}, err
	}
	if err := validateSeriesInput(&in); err != nil {
		return BillingSeries{}, err
	}
	return s.repo.CreateSeries(ctx, tenantID, in)
}

func (s *Service) UpdateSeries(ctx context.Context, actor authctx.AuthUser, seriesID string, in BillingSeriesInput) (BillingSeries, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingSeries{}, err
	}
	if _, err := uuid.Parse(seriesID); err != nil {
		return BillingSeries{}, ErrNotFound
	}
	if err := validateSeriesInput(&in); err != nil {
		return BillingSeries{}, err
	}
	return s.repo.UpdateSeries(ctx, tenantID, seriesID, in)
}

func (s *Service) UpdateSeriesStatus(ctx context.Context, actor authctx.AuthUser, seriesID string, req SeriesStatusToggleRequest) (BillingSeries, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingSeries{}, err
	}
	if _, err := uuid.Parse(seriesID); err != nil {
		return BillingSeries{}, ErrNotFound
	}
	if req.Activa == nil || (!*req.Activa && !req.Confirm) {
		return BillingSeries{}, &ValidationError{Message: "Invalid status payload", Fields: map[string]string{"confirm": "Must be true to deactivate"}}
	}
	return s.repo.UpdateSeriesStatus(ctx, tenantID, seriesID, *req.Activa)
}

func validateSeriesInput(in *BillingSeriesInput) error {
	fields := make(map[string]string)
	in.Codi = strings.TrimSpace(in.Codi)
	in.Descripcio = strings.TrimSpace(in.Descripcio)
	in.Prefix = strings.TrimSpace(in.Prefix)
	if in.Codi == "" || len(in.Codi) > 30 {
		fields["codi"] = "Must be between 1 and 30 characters"
	}
	if in.Tipus != SeriesTypeOrdinaria && in.Tipus != SeriesTypeRectificativa {
		fields["tipus"] = "Must be ordinaria or rectificativa"
	}
	if in.AnyFiscal < 2000 || in.AnyFiscal > 2100 {
		fields["any_fiscal"] = "Must be between 2000 and 2100"
	}
	if in.Prefix == "" || len(in.Prefix) > 30 {
		fields["prefix"] = "Must be between 1 and 30 characters"
	}
	if in.UltimNumero != nil && *in.UltimNumero < 0 {
		fields["ultim_numero"] = "Must be >= 0"
	}
	if len(fields) > 0 {
		return &ValidationError{Message: "Invalid series payload", Fields: fields}
	}
	return nil
}

// --- Clients ---

func (s *Service) ListClients(ctx context.Context, actor authctx.AuthUser, f BillingClientFilter) (BillingClientListResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingClientListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	items, total, err := s.repo.ListClients(ctx, tenantID, f)
	if err != nil {
		return BillingClientListResponse{}, err
	}
	return BillingClientListResponse{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) GetClient(ctx context.Context, actor authctx.AuthUser, clientID string) (BillingClient, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingClient{}, err
	}
	if _, err := uuid.Parse(clientID); err != nil {
		return BillingClient{}, ErrNotFound
	}
	return s.repo.GetClientByID(ctx, tenantID, clientID)
}

func (s *Service) CreateClient(ctx context.Context, actor authctx.AuthUser, in BillingClientInput) (BillingClient, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingClient{}, err
	}
	if err := validateClientInput(&in); err != nil {
		return BillingClient{}, err
	}
	return s.repo.CreateClient(ctx, tenantID, in)
}

func (s *Service) UpdateClient(ctx context.Context, actor authctx.AuthUser, clientID string, in BillingClientInput) (BillingClient, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingClient{}, err
	}
	if _, err := uuid.Parse(clientID); err != nil {
		return BillingClient{}, ErrNotFound
	}
	if err := validateClientInput(&in); err != nil {
		return BillingClient{}, err
	}
	return s.repo.UpdateClient(ctx, tenantID, clientID, in)
}

func (s *Service) UpdateClientStatus(ctx context.Context, actor authctx.AuthUser, clientID string, req StatusToggleRequest) (BillingClient, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return BillingClient{}, err
	}
	if _, err := uuid.Parse(clientID); err != nil {
		return BillingClient{}, ErrNotFound
	}
	if req.Actiu == nil || (!*req.Actiu && !req.Confirm) {
		return BillingClient{}, &ValidationError{Message: "Invalid status payload", Fields: map[string]string{"confirm": "Must be true to deactivate"}}
	}
	return s.repo.UpdateClientStatus(ctx, tenantID, clientID, *req.Actiu)
}

func validateClientInput(in *BillingClientInput) error {
	fields := make(map[string]string)
	in.NomFiscal = strings.TrimSpace(in.NomFiscal)
	in.NIFCIF = strings.ToUpper(strings.TrimSpace(in.NIFCIF))
	in.Adreca = strings.TrimSpace(in.Adreca)
	in.CP = strings.TrimSpace(in.CP)
	in.Poblacio = strings.TrimSpace(in.Poblacio)
	in.Provincia = strings.TrimSpace(in.Provincia)
	in.Pais = strings.ToUpper(strings.TrimSpace(in.Pais))
	if in.Pais == "" {
		in.Pais = DefaultCountry
	}
	in.Email = strings.TrimSpace(in.Email)
	in.Telefon = strings.TrimSpace(in.Telefon)

	if in.NomFiscal == "" {
		fields["nom_fiscal"] = "Required"
	}
	if !isValidFiscalIDType(in.TipusIDFiscal) {
		fields["tipus_id_fiscal"] = "Invalid fiscal ID type"
	}
	if !isValidPaymentMethod(in.FormaPagament) {
		fields["forma_pagament"] = "Invalid payment method"
	}
	if in.Email != "" {
		if _, err := mail.ParseAddress(in.Email); err != nil {
			fields["email"] = "Invalid email format"
		}
	}
	if in.IBAN != nil {
		cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(*in.IBAN), " ", ""))
		if cleaned == "" {
			in.IBAN = nil
		} else if !ibanRe.MatchString(cleaned) {
			fields["iban"] = "Invalid IBAN format"
		} else {
			in.IBAN = &cleaned
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Message: "Invalid client payload", Fields: fields}
	}
	return nil
}

// --- Monthly billing grid ---

func (s *Service) GetMonthlyGrid(ctx context.Context, actor authctx.AuthUser, periode string) (MonthlyBillingGridResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return MonthlyBillingGridResponse{}, err
	}
	if !periodRe.MatchString(periode) {
		return MonthlyBillingGridResponse{}, &ValidationError{Message: "Invalid periode", Fields: map[string]string{"periode": "Must be YYYY-MM"}}
	}
	cfg, err := s.repo.GetConfig(ctx, tenantID)
	if err != nil {
		return MonthlyBillingGridResponse{}, err
	}
	missing := missingConfigFields(cfg)
	items, err := s.repo.ListMonthlyGridCandidates(ctx, tenantID, periode)
	if err != nil {
		return MonthlyBillingGridResponse{}, err
	}
	return MonthlyBillingGridResponse{
		Periode:             periode,
		ConfigComplete:      len(missing) == 0,
		MissingConfigFields: missing,
		Items:               items,
	}, nil
}

func (s *Service) GenerateMonthlyInvoices(ctx context.Context, actor authctx.AuthUser, req MonthlyBillingGenerateRequest) (MonthlyBillingGenerateResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return MonthlyBillingGenerateResponse{}, err
	}
	if !periodRe.MatchString(req.Periode) {
		return MonthlyBillingGenerateResponse{}, &ValidationError{Message: "Invalid periode", Fields: map[string]string{"periode": "Must be YYYY-MM"}}
	}
	if req.Mode != InvoiceStatusDraft && req.Mode != InvoiceStatusIssued {
		return MonthlyBillingGenerateResponse{}, &ValidationError{Message: "Invalid mode", Fields: map[string]string{"mode": "Must be esborrany or emesa"}}
	}
	if len(req.AthleteIDs) == 0 {
		return MonthlyBillingGenerateResponse{}, &ValidationError{Message: "Select at least one athlete", Fields: map[string]string{"athlete_ids": "Required"}}
	}
	if _, err := time.Parse("2006-01-02", req.DataEmissio); err != nil {
		return MonthlyBillingGenerateResponse{}, &ValidationError{Message: "Invalid data_emissio", Fields: map[string]string{"data_emissio": "Must be YYYY-MM-DD"}}
	}
	series, err := s.repo.GetSeriesByID(ctx, tenantID, req.SerieID)
	if err != nil {
		return MonthlyBillingGenerateResponse{}, err
	}
	if series.Tipus != SeriesTypeOrdinaria || !series.Activa {
		return MonthlyBillingGenerateResponse{}, &ValidationError{Message: "Series must be active and ordinaria", Fields: map[string]string{"serie_id": "Invalid series"}}
	}
	var emissor EmissorSnapshot
	if req.Mode == InvoiceStatusIssued {
		emissor, err = s.buildEmissorSnapshot(ctx, tenantID)
		if err != nil {
			return MonthlyBillingGenerateResponse{}, err
		}
	}

	candidates, err := s.repo.ListMonthlyGridCandidates(ctx, tenantID, req.Periode)
	if err != nil {
		return MonthlyBillingGenerateResponse{}, err
	}
	candMap := make(map[string]MonthlyBillingGridItem, len(candidates))
	for _, c := range candidates {
		candMap[c.AthleteID] = c
	}

	if len(req.AthleteIDs) > 500 {
		return MonthlyBillingGenerateResponse{}, &ValidationError{
			Message: "Maximum 500 athletes per batch",
			Fields:  map[string]string{"athlete_ids": "Maximum 500 items"},
		}
	}

	resp := MonthlyBillingGenerateResponse{
		Created: make([]MonthlyBillingResultItem, 0),
		Errors:  make([]MonthlyBillingErrorItem, 0),
	}
	seenAthletes := make(map[string]struct{}, len(req.AthleteIDs))
	for _, athID := range req.AthleteIDs {
		if _, dup := seenAthletes[athID]; dup {
			continue
		}
		seenAthletes[athID] = struct{}{}
		cand, ok := candMap[athID]
		if !ok {
			resp.Errors = append(resp.Errors, MonthlyBillingErrorItem{
				AthleteID: athID, AthleteNom: athID, Code: "NOT_ELIGIBLE", Message: "Athlete not eligible for this period",
			})
			continue
		}
		fullName := strings.TrimSpace(cand.AthleteNom + " " + cand.AthleteCognoms)
		client, err := s.repo.GetClientByID(ctx, tenantID, cand.ClientID)
		if err != nil {
			resp.Errors = append(resp.Errors, MonthlyBillingErrorItem{AthleteID: athID, AthleteNom: fullName, Code: "CLIENT_NOT_FOUND", Message: "Billing client not found"})
			continue
		}
		if req.Mode == InvoiceStatusIssued && len(missingClientFiscalFields(client.NomFiscal, client.NIFCIF)) > 0 {
			resp.Errors = append(resp.Errors, MonthlyBillingErrorItem{
				AthleteID: athID, AthleteNom: fullName, Code: "CLIENT_FISCAL_DATA_INCOMPLETE", Message: "Client fiscal data incomplete",
			})
			continue
		}
		artID := cand.ArticleID
		lines, base, iva, total, causa := computeLines([]InvoiceLineInput{{
			ArticleID:      &artID,
			Descripcio:     cand.ArticleNom + " — " + req.Periode,
			Quantitat:      1,
			PreuUnitari:    cand.BaseImposable,
			IVAPercentatge: cand.IVAPercentatge,
		}}, false)
		periode := req.Periode
		inv, err := s.repo.CreateInvoice(ctx, tenantID, SaveInvoiceParams{
			ClientID:      client.ID,
			SerieID:       series.ID,
			TipusFactura:  InvoiceTypeF1,
			DataEmissio:   req.DataEmissio,
			Periode:       &periode,
			FormaPagament: cand.FormaPagament,
			BaseImposable: base,
			TotalIVA:      iva,
			Total:         total,
			CausaExempcio: causa,
			Lines:         lines,
		})
		if err != nil {
			code := "CREATE_FAILED"
			msg := "Could not create invoice"
			if errors.Is(err, ErrDuplicatePeriod) {
				code = "DUPLICATE_PERIOD"
				msg = "Invoice already exists for this period"
			}
			resp.Errors = append(resp.Errors, MonthlyBillingErrorItem{AthleteID: athID, AthleteNom: fullName, Code: code, Message: msg})
			continue
		}
		if req.Mode == InvoiceStatusIssued {
			inv, err = s.repo.IssueInvoice(ctx, tenantID, inv.ID, emissor, toClientSnapshot(client))
			if err != nil {
				// Compensació: eliminar l'esborrany orfe si l'emissió ha fallat.
				_ = s.repo.DeleteDraftInvoice(ctx, tenantID, inv.ID)
				resp.Errors = append(resp.Errors, MonthlyBillingErrorItem{AthleteID: athID, AthleteNom: fullName, Code: "ISSUE_FAILED", Message: "Could not issue invoice"})
				continue
			}
		}
		resp.Created = append(resp.Created, MonthlyBillingResultItem{
			AthleteID:     athID,
			AthleteNom:    fullName,
			InvoiceID:     inv.ID,
			NumeroFactura: inv.NumeroFactura,
			Estat:         inv.Estat,
		})
	}
	return resp, nil
}

// --- Invoices ---

func (s *Service) ListInvoices(ctx context.Context, actor authctx.AuthUser, f InvoiceFilter) (InvoiceListResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	items, total, err := s.repo.ListInvoices(ctx, tenantID, f)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	return InvoiceListResponse{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) GetInvoice(ctx context.Context, actor authctx.AuthUser, invoiceID string) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	return s.repo.GetInvoiceByID(ctx, tenantID, invoiceID)
}

func (s *Service) CreateInvoice(ctx context.Context, actor authctx.AuthUser, req InvoiceCreateRequest) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	params, client, err := s.validateInvoiceRequest(ctx, tenantID, req.ClientID, req.SerieID, req.DataEmissio, req.DataVenciment, req.FormaPagament, req.Periode, req.Notes, req.Lines)
	if err != nil {
		return InvoiceDetail{}, err
	}
	var emissor EmissorSnapshot
	if req.EmitImmediately {
		emissor, err = s.buildEmissorSnapshot(ctx, tenantID)
		if err != nil {
			return InvoiceDetail{}, err
		}
		if len(missingClientFiscalFields(client.NomFiscal, client.NIFCIF)) > 0 {
			return InvoiceDetail{}, ErrClientFiscalIncomplete
		}
	}
	inv, err := s.repo.CreateInvoice(ctx, tenantID, params)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if req.EmitImmediately {
		return s.repo.IssueInvoice(ctx, tenantID, inv.ID, emissor, toClientSnapshot(client))
	}
	return inv, nil
}

func (s *Service) UpdateInvoice(ctx context.Context, actor authctx.AuthUser, invoiceID string, req InvoiceUpdateRequest) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	params, _, err := s.validateInvoiceRequest(ctx, tenantID, req.ClientID, req.SerieID, req.DataEmissio, req.DataVenciment, req.FormaPagament, req.Periode, req.Notes, req.Lines)
	if err != nil {
		return InvoiceDetail{}, err
	}
	return s.repo.UpdateDraftInvoice(ctx, tenantID, invoiceID, params)
}

func (s *Service) DeleteDraftInvoice(ctx context.Context, actor authctx.AuthUser, invoiceID string, confirm bool) error {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return err
	}
	if !confirm {
		return &ValidationError{Message: "Confirmation required", Fields: map[string]string{"confirm": "Must be true"}}
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return ErrNotFound
	}
	return s.repo.DeleteDraftInvoice(ctx, tenantID, invoiceID)
}

func (s *Service) IssueInvoice(ctx context.Context, actor authctx.AuthUser, invoiceID string) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	inv, err := s.repo.GetInvoiceByID(ctx, tenantID, invoiceID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if inv.Estat != InvoiceStatusDraft {
		return InvoiceDetail{}, ErrInvoiceImmutable
	}
	emissor, err := s.buildEmissorSnapshot(ctx, tenantID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	client, err := s.repo.GetClientByID(ctx, tenantID, inv.ClientID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if len(missingClientFiscalFields(client.NomFiscal, client.NIFCIF)) > 0 {
		return InvoiceDetail{}, ErrClientFiscalIncomplete
	}
	return s.repo.IssueInvoice(ctx, tenantID, invoiceID, emissor, toClientSnapshot(client))
}

func (s *Service) UpdateInvoicePayment(ctx context.Context, actor authctx.AuthUser, invoiceID string, req UpdateInvoicePaymentRequest) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	if req.EstatCobrament != PaymentStatusPending && req.EstatCobrament != PaymentStatusPaid && req.EstatCobrament != PaymentStatusUnpaid {
		return InvoiceDetail{}, &ValidationError{Message: "Invalid estat_cobrament", Fields: map[string]string{"estat_cobrament": "Must be pendent, pagada, or impagada"}}
	}
	if req.DataCobrament != nil && strings.TrimSpace(*req.DataCobrament) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(*req.DataCobrament)); err != nil {
			return InvoiceDetail{}, &ValidationError{Message: "Invalid data_cobrament", Fields: map[string]string{"data_cobrament": "Must be YYYY-MM-DD"}}
		}
		d := strings.TrimSpace(*req.DataCobrament)
		req.DataCobrament = &d
	} else {
		req.DataCobrament = nil
	}
	req.NotesCobrament = strings.TrimSpace(req.NotesCobrament)
	return s.repo.UpdateInvoicePayment(ctx, tenantID, invoiceID, req)
}

func (s *Service) RectifyInvoice(ctx context.Context, actor authctx.AuthUser, originID string, req CreateRectificativeRequest) (InvoiceDetail, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if _, err := uuid.Parse(originID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	origin, err := s.repo.GetInvoiceByID(ctx, tenantID, originID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if origin.Estat != InvoiceStatusIssued || origin.TipusFactura != InvoiceTypeF1 {
		return InvoiceDetail{}, ErrInvalidRectification
	}
	motiu := strings.TrimSpace(req.MotiuRectificacio)
	if len(motiu) < 3 {
		return InvoiceDetail{}, &ValidationError{Message: "Invalid motiu_rectificacio", Fields: map[string]string{"motiu_rectificacio": "Minimum 3 characters"}}
	}
	if _, err := time.Parse("2006-01-02", req.DataEmissio); err != nil {
		return InvoiceDetail{}, &ValidationError{Message: "Invalid data_emissio", Fields: map[string]string{"data_emissio": "Must be YYYY-MM-DD"}}
	}
	if len(req.Lines) == 0 {
		return InvoiceDetail{}, &ValidationError{Message: "At least one line required", Fields: map[string]string{"lines": "Required"}}
	}
	lineFields := make(map[string]string)
	for i, l := range req.Lines {
		if strings.TrimSpace(l.Descripcio) == "" {
			lineFields[fmt.Sprintf("lines[%d].descripcio", i)] = "Required"
		}
		if l.Quantitat <= 0 {
			lineFields[fmt.Sprintf("lines[%d].quantitat", i)] = "Must be > 0"
		}
		if l.IVAPercentatge < 0 || l.IVAPercentatge > 100 {
			lineFields[fmt.Sprintf("lines[%d].iva_percentatge", i)] = "Must be between 0 and 100"
		}
		if l.ArticleID != nil && strings.TrimSpace(*l.ArticleID) != "" {
			artID := strings.TrimSpace(*l.ArticleID)
			if _, err := uuid.Parse(artID); err != nil {
				lineFields[fmt.Sprintf("lines[%d].article_id", i)] = "Invalid UUID"
			} else if s.articles != nil {
				if _, err := s.articles.GetRef(ctx, tenantID, artID); err != nil {
					lineFields[fmt.Sprintf("lines[%d].article_id", i)] = "Article not found"
				}
			}
		}
	}
	if len(lineFields) > 0 {
		return InvoiceDetail{}, &ValidationError{Message: "Invalid rectification lines", Fields: lineFields}
	}
	if _, err := uuid.Parse(req.SerieID); err != nil {
		return InvoiceDetail{}, &ValidationError{Message: "Invalid serie_id", Fields: map[string]string{"serie_id": "Invalid UUID"}}
	}
	series, err := s.repo.GetSeriesByID(ctx, tenantID, req.SerieID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if series.Tipus != SeriesTypeRectificativa || !series.Activa {
		return InvoiceDetail{}, &ValidationError{Message: "Series must be active and rectificativa", Fields: map[string]string{"serie_id": "Invalid series"}}
	}

	// Q7: imports de rectificatives R1 sempre en negatiu
	lines, base, iva, total, causa := computeLines(req.Lines, true)
	existingSum, err := s.repo.SumRectifiedTotal(ctx, tenantID, origin.ID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	if math.Abs(existingSum+total) > origin.Total+0.01 {
		return InvoiceDetail{}, ErrRectificationExceedsTotal
	}

	var emissor EmissorSnapshot
	var client BillingClient
	if req.EmitImmediately {
		emissor, err = s.buildEmissorSnapshot(ctx, tenantID)
		if err != nil {
			return InvoiceDetail{}, err
		}
		client, err = s.repo.GetClientByID(ctx, tenantID, origin.ClientID)
		if err != nil {
			return InvoiceDetail{}, err
		}
		if len(missingClientFiscalFields(client.NomFiscal, client.NIFCIF)) > 0 {
			return InvoiceDetail{}, ErrClientFiscalIncomplete
		}
	}

	inv, err := s.repo.CreateInvoice(ctx, tenantID, SaveInvoiceParams{
		ClientID:          origin.ClientID,
		SerieID:           series.ID,
		TipusFactura:      InvoiceTypeR1,
		DataEmissio:       req.DataEmissio,
		FormaPagament:     origin.FormaPagament,
		Notes:             motiu,
		BaseImposable:     base,
		TotalIVA:          iva,
		Total:             total,
		CausaExempcio:     causa,
		FacturaOrigenID:   &origin.ID,
		MotiuRectificacio: &motiu,
		Lines:             lines,
	})
	if err != nil {
		return InvoiceDetail{}, err
	}
	if req.EmitImmediately {
		return s.repo.IssueInvoice(ctx, tenantID, inv.ID, emissor, toClientSnapshot(client))
	}
	return inv, nil
}

// --- Athlete self portal (US-BIL-10) ---

func (s *Service) ListMyInvoices(ctx context.Context, actor authctx.AuthUser, f InvoiceFilter) (InvoiceListResponse, error) {
	if actor.Role != authctx.RoleAthlete || actor.TenantID == nil {
		return InvoiceListResponse{}, ErrForbidden
	}
	athRef, err := s.athletes.GetRefByUserID(ctx, *actor.TenantID, actor.ID)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	f.Page, f.PageSize = normalizePagination(f.Page, f.PageSize)
	items, total, err := s.repo.ListAthleteInvoices(ctx, *actor.TenantID, athRef.ID, f)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	return InvoiceListResponse{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *Service) GetMyInvoice(ctx context.Context, actor authctx.AuthUser, invoiceID string) (InvoiceDetail, error) {
	if actor.Role != authctx.RoleAthlete || actor.TenantID == nil {
		return InvoiceDetail{}, ErrForbidden
	}
	if _, err := uuid.Parse(invoiceID); err != nil {
		return InvoiceDetail{}, ErrNotFound
	}
	athRef, err := s.athletes.GetRefByUserID(ctx, *actor.TenantID, actor.ID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	return s.repo.GetAthleteInvoiceByID(ctx, *actor.TenantID, athRef.ID, invoiceID)
}

// --- Certificates (US-BIL-11 — nivell crític, Q9) ---

func (s *Service) ListCertificates(ctx context.Context, actor authctx.AuthUser) (CertificateListResponse, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return CertificateListResponse{}, err
	}
	all, err := s.repo.ListCertificates(ctx, tenantID)
	if err != nil {
		return CertificateListResponse{}, err
	}
	now := s.now().UTC()
	resp := CertificateListResponse{History: make([]TenantCertificateMetadata, 0)}
	for _, m := range all {
		m.ExpiryStatus, m.DaysUntilExpiry = computeExpiry(m.ValidUntil, now)
		if m.Actiu && resp.Active == nil {
			copyItem := m
			resp.Active = &copyItem
		} else {
			resp.History = append(resp.History, m)
		}
	}
	return resp, nil
}

func (s *Service) UploadCertificate(ctx context.Context, actor authctx.AuthUser, p12Bytes []byte, password string) (TenantCertificateMetadata, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	key, err := ParseMasterKey(s.certKeyRaw)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	now := s.now().UTC()
	meta, err := ParseAndValidatePKCS12(p12Bytes, password, now)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	p12CT, p12Nonce, err := EncryptAESGCM(key, p12Bytes)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	pwdCT, pwdNonce, err := EncryptAESGCM(key, []byte(password))
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	stored, err := s.repo.InsertAndReplaceCertificate(ctx, StoreCertificateParams{
		TenantID:           tenantID,
		Subject:            meta.Subject,
		NIF:                meta.NIF,
		Issuer:             meta.Issuer,
		SerialNumber:       meta.SerialNumber,
		SHA256Fingerprint:  meta.SHA256Fingerprint,
		ValidFrom:          meta.ValidFrom,
		ValidUntil:         meta.ValidUntil,
		P12Ciphertext:      p12CT,
		P12Nonce:           p12Nonce,
		PasswordCiphertext: pwdCT,
		PasswordNonce:      pwdNonce,
	})
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	stored.ExpiryStatus, stored.DaysUntilExpiry = computeExpiry(stored.ValidUntil, now)
	return stored, nil
}

func (s *Service) DeactivateCertificate(ctx context.Context, actor authctx.AuthUser, certID string, confirm bool) (TenantCertificateMetadata, error) {
	tenantID, err := requireAdmin(actor)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	if !confirm {
		return TenantCertificateMetadata{}, &ValidationError{Message: "Confirmation required", Fields: map[string]string{"confirm": "Must be true"}}
	}
	if _, err := uuid.Parse(certID); err != nil {
		return TenantCertificateMetadata{}, ErrNotFound
	}
	stored, err := s.repo.DeactivateCertificate(ctx, tenantID, certID)
	if err != nil {
		return TenantCertificateMetadata{}, err
	}
	stored.ExpiryStatus, stored.DaysUntilExpiry = computeExpiry(stored.ValidUntil, s.now().UTC())
	return stored, nil
}

// --- Helpers ---

func (s *Service) validateInvoiceRequest(
	ctx context.Context,
	tenantID, clientID, serieID, dataEmissio string,
	dataVenciment *string,
	formaPagament string,
	periode *string,
	notes string,
	inLines []InvoiceLineInput,
) (SaveInvoiceParams, BillingClient, error) {
	fields := make(map[string]string)
	if _, err := time.Parse("2006-01-02", dataEmissio); err != nil {
		fields["data_emissio"] = "Must be YYYY-MM-DD"
	}
	if dataVenciment != nil && strings.TrimSpace(*dataVenciment) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(*dataVenciment)); err != nil {
			fields["data_venciment"] = "Must be YYYY-MM-DD"
		} else {
			v := strings.TrimSpace(*dataVenciment)
			dataVenciment = &v
		}
	} else {
		dataVenciment = nil
	}
	if periode != nil && strings.TrimSpace(*periode) != "" {
		p := strings.TrimSpace(*periode)
		if !periodRe.MatchString(p) {
			fields["periode"] = "Must be YYYY-MM"
		} else {
			periode = &p
		}
	} else {
		periode = nil
	}
	if !isValidPaymentMethod(formaPagament) {
		fields["forma_pagament"] = "Invalid payment method"
	}
	if len(inLines) == 0 {
		fields["lines"] = "At least one line is required"
	}
	for _, l := range inLines {
		if strings.TrimSpace(l.Descripcio) == "" {
			fields["lines.descripcio"] = "Required"
		}
		if l.Quantitat <= 0 {
			fields["lines.quantitat"] = "Must be > 0"
		}
		if l.PreuUnitari < 0 {
			fields["lines.preu_unitari"] = "Must be >= 0"
		}
		if l.IVAPercentatge < 0 || l.IVAPercentatge > 100 {
			fields["lines.iva_percentatge"] = "Must be between 0 and 100"
		}
	}
	if len(fields) > 0 {
		return SaveInvoiceParams{}, BillingClient{}, &ValidationError{Message: "Invalid invoice payload", Fields: fields}
	}
	client, err := s.repo.GetClientByID(ctx, tenantID, clientID)
	if err != nil {
		return SaveInvoiceParams{}, BillingClient{}, err
	}
	series, err := s.repo.GetSeriesByID(ctx, tenantID, serieID)
	if err != nil {
		return SaveInvoiceParams{}, BillingClient{}, err
	}
	if series.Tipus != SeriesTypeOrdinaria {
		return SaveInvoiceParams{}, BillingClient{}, &ValidationError{Message: "Series must be ordinaria", Fields: map[string]string{"serie_id": "Must be ordinaria"}}
	}
	for _, l := range inLines {
		if l.ArticleID != nil && strings.TrimSpace(*l.ArticleID) != "" && s.articles != nil {
			if _, err := s.articles.GetRef(ctx, tenantID, strings.TrimSpace(*l.ArticleID)); err != nil {
				return SaveInvoiceParams{}, BillingClient{}, err
			}
		}
	}
	lines, base, iva, total, causa := computeLines(inLines, false)
	return SaveInvoiceParams{
		ClientID:      client.ID,
		SerieID:       series.ID,
		TipusFactura:  InvoiceTypeF1,
		DataEmissio:   dataEmissio,
		DataVenciment: dataVenciment,
		Periode:       periode,
		FormaPagament: formaPagament,
		Notes:         strings.TrimSpace(notes),
		BaseImposable: base,
		TotalIVA:      iva,
		Total:         total,
		CausaExempcio: causa,
		Lines:         lines,
	}, client, nil
}

func (s *Service) buildEmissorSnapshot(ctx context.Context, tenantID string) (EmissorSnapshot, error) {
	cfg, err := s.repo.GetConfig(ctx, tenantID)
	if err != nil {
		return EmissorSnapshot{}, err
	}
	if len(missingConfigFields(cfg)) > 0 {
		return EmissorSnapshot{}, ErrConfigIncomplete
	}
	var logoURL *string
	if s.tenants != nil {
		if b, err := s.tenants.GetBrandingAndStatus(ctx, tenantID); err == nil {
			logoURL = b.Branding.LogoURL
		}
	}
	return EmissorSnapshot{
		RaoSocial:          cfg.RaoSocial,
		NomComercialFiscal: cfg.NomComercialFiscal,
		NIFCIF:             cfg.NIFCIF,
		Adreca:             cfg.Adreca,
		CP:                 cfg.CP,
		Poblacio:           cfg.Poblacio,
		Provincia:          cfg.Provincia,
		Pais:               cfg.Pais,
		EmailAdministracio: cfg.EmailAdministracio,
		Telefon:            cfg.Telefon,
		IBANPrincipal:      cfg.IBANPrincipal,
		PeuLegal:           cfg.PeuLegal,
		LogoURL:            logoURL,
	}, nil
}

func toClientSnapshot(c BillingClient) ClientSnapshot {
	return ClientSnapshot{
		NomFiscal:     c.NomFiscal,
		TipusIDFiscal: c.TipusIDFiscal,
		NIFCIF:        c.NIFCIF,
		Adreca:        c.Adreca,
		CP:            c.CP,
		Poblacio:      c.Poblacio,
		Provincia:     c.Provincia,
		Pais:          c.Pais,
		Email:         c.Email,
		Telefon:       c.Telefon,
	}
}

func computeLines(in []InvoiceLineInput, negate bool) ([]InvoiceLine, float64, float64, float64, string) {
	lines := make([]InvoiceLine, 0, len(in))
	var baseTotalCents, ivaTotalCents int64
	causes := make([]string, 0)
	seen := make(map[string]bool)
	for i, l := range in {
		unit := round2(l.PreuUnitari)
		if negate {
			unit = -math.Abs(unit)
		}
		qty := round2(l.Quantitat)
		pct := round2(l.IVAPercentatge)
		baseCents := int64(math.Round(qty * unit * 100))
		ivaCents := int64(math.Round(float64(baseCents) * pct / 100))
		totCents := baseCents + ivaCents
		base := float64(baseCents) / 100
		iva := float64(ivaCents) / 100
		tot := float64(totCents) / 100
		var artID *string
		if l.ArticleID != nil && strings.TrimSpace(*l.ArticleID) != "" {
			v := strings.TrimSpace(*l.ArticleID)
			artID = &v
		}
		causa := strings.TrimSpace(l.CausaExempcio)
		if causa != "" && !seen[causa] {
			seen[causa] = true
			causes = append(causes, causa)
		}
		lines = append(lines, InvoiceLine{
			Ordre:          i + 1,
			ArticleID:      artID,
			Descripcio:     strings.TrimSpace(l.Descripcio),
			Quantitat:      qty,
			PreuUnitari:    unit,
			IVAPercentatge: pct,
			CausaExempcio:  causa,
			BaseLinia:      base,
			IVALinia:       iva,
			TotalLinia:     tot,
		})
		baseTotalCents += baseCents
		ivaTotalCents += ivaCents
	}
	baseTotal := float64(baseTotalCents) / 100
	ivaTotal := float64(ivaTotalCents) / 100
	total := float64(baseTotalCents+ivaTotalCents) / 100
	return lines, baseTotal, ivaTotal, total, strings.Join(causes, "; ")
}

func buildIVABreakdown(lines []InvoiceLine) []InvoiceIVABreakdown {
	type key struct {
		pct   float64
		causa string
	}
	m := make(map[key]*InvoiceIVABreakdown)
	for _, l := range lines {
		k := key{pct: l.IVAPercentatge, causa: l.CausaExempcio}
		b, ok := m[k]
		if !ok {
			b = &InvoiceIVABreakdown{IVAPercentatge: l.IVAPercentatge, CausaExempcio: l.CausaExempcio}
			m[k] = b
		}
		b.Base = round2(b.Base + l.BaseLinia)
		b.QuotaIVA = round2(b.QuotaIVA + l.IVALinia)
	}
	out := make([]InvoiceIVABreakdown, 0, len(m))
	for _, v := range m {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IVAPercentatge != out[j].IVAPercentatge {
			return out[i].IVAPercentatge > out[j].IVAPercentatge
		}
		return out[i].CausaExempcio < out[j].CausaExempcio
	})
	return out
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	switch pageSize {
	case 10, 20, 50:
	default:
		pageSize = 20
	}
	return page, pageSize
}

func isValidFiscalIDType(t string) bool {
	return t == "NIF" || t == "NIE" || t == "CIF" || t == "Passaport" || t == "Altre"
}

func isValidPaymentMethod(m string) bool {
	return m == "transferencia" || m == "sepa" || m == "targeta" || m == "efectiu"
}
