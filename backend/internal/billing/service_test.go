package billing

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"hercules/backend/internal/athlete"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/tenant"
)

type memBillingRepo struct {
	configs map[string]TenantBillingConfig
	taxes   map[string]BillingTax
	series  map[string]BillingSeries
	clients map[string]BillingClient
	invs    map[string]InvoiceDetail
	certs   map[string]StoreCertificateParams
	certM   map[string]TenantCertificateMetadata
	grid    map[string][]MonthlyBillingGridItem
}

func newMemBillingRepo() *memBillingRepo {
	return &memBillingRepo{
		configs: make(map[string]TenantBillingConfig),
		taxes:   make(map[string]BillingTax),
		series:  make(map[string]BillingSeries),
		clients: make(map[string]BillingClient),
		invs:    make(map[string]InvoiceDetail),
		certs:   make(map[string]StoreCertificateParams),
		certM:   make(map[string]TenantCertificateMetadata),
		grid:    make(map[string][]MonthlyBillingGridItem),
	}
}

func (m *memBillingRepo) GetConfig(_ context.Context, tenantID string) (TenantBillingConfig, error) {
	if c, ok := m.configs[tenantID]; ok {
		return c, nil
	}
	return TenantBillingConfig{Pais: "ES", IVADefecte: 21, DiaLimitPagament: 5}, nil
}

func (m *memBillingRepo) UpsertConfig(_ context.Context, tenantID string, cfg TenantBillingConfig) (TenantBillingConfig, error) {
	now := time.Now().UTC()
	cfg.UpdatedAt = &now
	m.configs[tenantID] = cfg
	return cfg, nil
}

func (m *memBillingRepo) EnsureDefaultTaxes(_ context.Context, tenantID string) error {
	for _, t := range m.taxes {
		if t.TenantID == tenantID {
			return nil
		}
	}
	pcts := []struct {
		nom string
		pct float64
		def bool
	}{{"IVA General", 21, true}, {"IVA Reduït", 10, false}, {"IVA Superreduït", 4, false}, {"Exempt", 0, false}}
	for _, p := range pcts {
		id := uuid.NewString()
		m.taxes[id] = BillingTax{ID: id, TenantID: tenantID, Nom: p.nom, Percentatge: p.pct, PerDefecte: p.def, Actiu: true}
	}
	return nil
}

func (m *memBillingRepo) ListTaxes(_ context.Context, tenantID string, actiu *bool) ([]BillingTax, error) {
	out := make([]BillingTax, 0)
	for _, t := range m.taxes {
		if t.TenantID != tenantID || (actiu != nil && t.Actiu != *actiu) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

func (m *memBillingRepo) GetTaxByID(_ context.Context, tenantID, taxID string) (BillingTax, error) {
	t, ok := m.taxes[taxID]
	if !ok || t.TenantID != tenantID {
		return BillingTax{}, ErrNotFound
	}
	return t, nil
}

func (m *memBillingRepo) CreateTax(_ context.Context, tenantID string, in BillingTaxInput) (BillingTax, error) {
	if in.PerDefecte {
		for id, t := range m.taxes {
			if t.TenantID == tenantID && t.PerDefecte {
				t.PerDefecte = false
				m.taxes[id] = t
			}
		}
	}
	id := uuid.NewString()
	t := BillingTax{ID: id, TenantID: tenantID, Nom: in.Nom, Percentatge: *in.Percentatge, CausaExempcio: in.CausaExempcio, PerDefecte: in.PerDefecte, Actiu: true}
	m.taxes[id] = t
	return t, nil
}

func (m *memBillingRepo) UpdateTax(_ context.Context, tenantID, taxID string, in BillingTaxInput) (BillingTax, error) {
	t, ok := m.taxes[taxID]
	if !ok || t.TenantID != tenantID {
		return BillingTax{}, ErrNotFound
	}
	if t.PerDefecte && !in.PerDefecte {
		return BillingTax{}, ErrDefaultTaxRequired
	}
	if in.PerDefecte {
		for id, other := range m.taxes {
			if other.TenantID == tenantID && other.PerDefecte {
				other.PerDefecte = false
				m.taxes[id] = other
			}
		}
	}
	t.Nom = in.Nom
	t.Percentatge = *in.Percentatge
	t.CausaExempcio = in.CausaExempcio
	t.PerDefecte = in.PerDefecte
	m.taxes[taxID] = t
	return t, nil
}

func (m *memBillingRepo) UpdateTaxStatus(_ context.Context, tenantID, taxID string, actiu bool) (BillingTax, error) {
	t, ok := m.taxes[taxID]
	if !ok || t.TenantID != tenantID {
		return BillingTax{}, ErrNotFound
	}
	if !actiu && t.PerDefecte {
		return BillingTax{}, ErrDefaultTaxRequired
	}
	t.Actiu = actiu
	m.taxes[taxID] = t
	return t, nil
}

func (m *memBillingRepo) ListSeries(_ context.Context, tenantID string, _ BillingSeriesFilter) ([]BillingSeries, error) {
	out := make([]BillingSeries, 0)
	for _, s := range m.series {
		if s.TenantID == tenantID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memBillingRepo) GetSeriesByID(_ context.Context, tenantID, seriesID string) (BillingSeries, error) {
	s, ok := m.series[seriesID]
	if !ok || s.TenantID != tenantID {
		return BillingSeries{}, ErrNotFound
	}
	return s, nil
}

func (m *memBillingRepo) CreateSeries(_ context.Context, tenantID string, in BillingSeriesInput) (BillingSeries, error) {
	for _, s := range m.series {
		if s.TenantID == tenantID && s.AnyFiscal == in.AnyFiscal && s.Codi == in.Codi {
			return BillingSeries{}, ErrSeriesCodeTaken
		}
	}
	id := uuid.NewString()
	ultim := 0
	if in.UltimNumero != nil {
		ultim = *in.UltimNumero
	}
	s := BillingSeries{ID: id, TenantID: tenantID, Codi: in.Codi, Descripcio: in.Descripcio, Tipus: in.Tipus, AnyFiscal: in.AnyFiscal, Prefix: in.Prefix, UltimNumero: ultim, Activa: true, NextNumberPreview: formatInvoiceNumber(in.Prefix, ultim+1)}
	m.series[id] = s
	return s, nil
}

func (m *memBillingRepo) UpdateSeries(_ context.Context, tenantID, seriesID string, in BillingSeriesInput) (BillingSeries, error) {
	s, ok := m.series[seriesID]
	if !ok || s.TenantID != tenantID {
		return BillingSeries{}, ErrNotFound
	}
	ultim := s.UltimNumero
	if in.UltimNumero != nil {
		ultim = *in.UltimNumero
	}
	if s.HasIssuedInvoices && (in.Tipus != s.Tipus || in.AnyFiscal != s.AnyFiscal || in.Prefix != s.Prefix || ultim != s.UltimNumero) {
		return BillingSeries{}, ErrSeriesInUse
	}
	s.Codi = in.Codi
	s.Descripcio = in.Descripcio
	s.Tipus = in.Tipus
	s.AnyFiscal = in.AnyFiscal
	s.Prefix = in.Prefix
	s.UltimNumero = ultim
	s.NextNumberPreview = formatInvoiceNumber(s.Prefix, ultim+1)
	m.series[seriesID] = s
	return s, nil
}

func (m *memBillingRepo) UpdateSeriesStatus(_ context.Context, tenantID, seriesID string, activa bool) (BillingSeries, error) {
	s, ok := m.series[seriesID]
	if !ok || s.TenantID != tenantID {
		return BillingSeries{}, ErrNotFound
	}
	s.Activa = activa
	m.series[seriesID] = s
	return s, nil
}

func (m *memBillingRepo) ListClients(_ context.Context, tenantID string, _ BillingClientFilter) ([]BillingClient, int, error) {
	out := make([]BillingClient, 0)
	for _, c := range m.clients {
		if c.TenantID == tenantID {
			out = append(out, c)
		}
	}
	return out, len(out), nil
}

func (m *memBillingRepo) GetClientByID(_ context.Context, tenantID, clientID string) (BillingClient, error) {
	c, ok := m.clients[clientID]
	if !ok || c.TenantID != tenantID {
		return BillingClient{}, ErrNotFound
	}
	return c, nil
}

func (m *memBillingRepo) GetClientByAthleteID(_ context.Context, tenantID, athleteID string) (BillingClient, error) {
	for _, c := range m.clients {
		if c.TenantID == tenantID && c.AthleteID != nil && *c.AthleteID == athleteID {
			return c, nil
		}
	}
	return BillingClient{}, ErrNotFound
}

func (m *memBillingRepo) CreateClient(_ context.Context, tenantID string, in BillingClientInput) (BillingClient, error) {
	id := uuid.NewString()
	c := BillingClient{ID: id, TenantID: tenantID, NomFiscal: in.NomFiscal, TipusIDFiscal: in.TipusIDFiscal, NIFCIF: in.NIFCIF, Pais: in.Pais, FormaPagament: in.FormaPagament, Actiu: true, FiscalComplete: len(missingClientFiscalFields(in.NomFiscal, in.NIFCIF)) == 0}
	m.clients[id] = c
	return c, nil
}

func (m *memBillingRepo) UpdateClient(_ context.Context, tenantID, clientID string, in BillingClientInput) (BillingClient, error) {
	c, ok := m.clients[clientID]
	if !ok || c.TenantID != tenantID {
		return BillingClient{}, ErrNotFound
	}
	c.NomFiscal = in.NomFiscal
	c.TipusIDFiscal = in.TipusIDFiscal
	c.NIFCIF = in.NIFCIF
	c.FiscalComplete = len(missingClientFiscalFields(in.NomFiscal, in.NIFCIF)) == 0
	m.clients[clientID] = c
	return c, nil
}

func (m *memBillingRepo) UpdateClientStatus(_ context.Context, tenantID, clientID string, actiu bool) (BillingClient, error) {
	c, ok := m.clients[clientID]
	if !ok || c.TenantID != tenantID {
		return BillingClient{}, ErrNotFound
	}
	c.Actiu = actiu
	m.clients[clientID] = c
	return c, nil
}

func (m *memBillingRepo) ListMonthlyGridCandidates(_ context.Context, tenantID, _ string) ([]MonthlyBillingGridItem, error) {
	return m.grid[tenantID], nil
}

func (m *memBillingRepo) ListInvoices(_ context.Context, tenantID string, _ InvoiceFilter) ([]InvoiceSummary, int, error) {
	out := make([]InvoiceSummary, 0)
	for _, inv := range m.invs {
		if inv.TenantID != tenantID {
			continue
		}
		out = append(out, InvoiceSummary{ID: inv.ID, TenantID: inv.TenantID, ClientID: inv.ClientID, NumeroFactura: inv.NumeroFactura, TipusFactura: inv.TipusFactura, Estat: inv.Estat, Total: inv.Total, EstatCobrament: inv.EstatCobrament})
	}
	return out, len(out), nil
}

func (m *memBillingRepo) ListAthleteInvoices(_ context.Context, tenantID, athleteID string, _ InvoiceFilter) ([]InvoiceSummary, int, error) {
	out := make([]InvoiceSummary, 0)
	for _, inv := range m.invs {
		if inv.TenantID != tenantID || inv.Estat != InvoiceStatusIssued {
			continue
		}
		c := m.clients[inv.ClientID]
		if c.AthleteID != nil && *c.AthleteID == athleteID {
			out = append(out, InvoiceSummary{ID: inv.ID, TenantID: inv.TenantID, ClientID: inv.ClientID, NumeroFactura: inv.NumeroFactura, TipusFactura: inv.TipusFactura, Estat: inv.Estat, Total: inv.Total, EstatCobrament: inv.EstatCobrament})
		}
	}
	return out, len(out), nil
}

func (m *memBillingRepo) GetInvoiceByID(_ context.Context, tenantID, invoiceID string) (InvoiceDetail, error) {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return InvoiceDetail{}, ErrNotFound
	}
	return inv, nil
}

func (m *memBillingRepo) GetAthleteInvoiceByID(_ context.Context, tenantID, athleteID, invoiceID string) (InvoiceDetail, error) {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID || inv.Estat != InvoiceStatusIssued {
		return InvoiceDetail{}, ErrNotFound
	}
	c := m.clients[inv.ClientID]
	if c.AthleteID == nil || *c.AthleteID != athleteID {
		return InvoiceDetail{}, ErrNotFound
	}
	return inv, nil
}

func (m *memBillingRepo) CreateInvoice(_ context.Context, tenantID string, p SaveInvoiceParams) (InvoiceDetail, error) {
	id := uuid.NewString()
	s := m.series[p.SerieID]
	c := m.clients[p.ClientID]
	inv := InvoiceDetail{
		ID: id, TenantID: tenantID, ClientID: p.ClientID, ClientNomFiscal: c.NomFiscal, ClientNIFCIF: c.NIFCIF,
		SerieID: p.SerieID, SerieCodi: s.Codi, TipusFactura: p.TipusFactura, Estat: InvoiceStatusDraft,
		DataEmissio: p.DataEmissio, DataVenciment: p.DataVenciment, Periode: p.Periode, FormaPagament: p.FormaPagament,
		Notes: p.Notes, BaseImposable: p.BaseImposable, TotalIVA: p.TotalIVA, Total: p.Total, CausaExempcio: p.CausaExempcio,
		EstatCobrament: PaymentStatusPending, Verifactu: VerifactuInfo{Estat: VerifactuNotApplicable},
		FacturaOrigenID: p.FacturaOrigenID, MotiuRectificacio: p.MotiuRectificacio,
		Rectificatives: []RectificativeRef{}, Lines: p.Lines, IVABreakdown: buildIVABreakdown(p.Lines),
	}
	m.invs[id] = inv
	return inv, nil
}

func (m *memBillingRepo) UpdateDraftInvoice(_ context.Context, tenantID, invoiceID string, p SaveInvoiceParams) (InvoiceDetail, error) {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return InvoiceDetail{}, ErrNotFound
	}
	if inv.Estat != InvoiceStatusDraft {
		return InvoiceDetail{}, ErrInvoiceImmutable
	}
	inv.BaseImposable = p.BaseImposable
	inv.TotalIVA = p.TotalIVA
	inv.Total = p.Total
	inv.Lines = p.Lines
	inv.IVABreakdown = buildIVABreakdown(p.Lines)
	m.invs[invoiceID] = inv
	return inv, nil
}

func (m *memBillingRepo) DeleteDraftInvoice(_ context.Context, tenantID, invoiceID string) error {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return ErrNotFound
	}
	if inv.Estat != InvoiceStatusDraft {
		return ErrInvoiceImmutable
	}
	delete(m.invs, invoiceID)
	return nil
}

func (m *memBillingRepo) IssueInvoice(_ context.Context, tenantID, invoiceID string, emissor EmissorSnapshot, client ClientSnapshot) (InvoiceDetail, error) {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return InvoiceDetail{}, ErrNotFound
	}
	if inv.Estat != InvoiceStatusDraft {
		return InvoiceDetail{}, ErrInvoiceImmutable
	}
	s := m.series[inv.SerieID]
	s.UltimNumero++
	s.HasIssuedInvoices = true
	s.NextNumberPreview = formatInvoiceNumber(s.Prefix, s.UltimNumero+1)
	m.series[s.ID] = s
	num := formatInvoiceNumber(s.Prefix, s.UltimNumero)
	now := time.Now().UTC()
	inv.Estat = InvoiceStatusIssued
	inv.NumeroFactura = &num
	inv.EmesaAt = &now
	inv.EmissorSnapshot = &emissor
	inv.ClientSnapshot = &client
	inv.Verifactu = VerifactuInfo{Estat: VerifactuNotApplicable}
	m.invs[invoiceID] = inv
	return inv, nil
}

func (m *memBillingRepo) UpdateInvoicePayment(_ context.Context, tenantID, invoiceID string, req UpdateInvoicePaymentRequest) (InvoiceDetail, error) {
	inv, ok := m.invs[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return InvoiceDetail{}, ErrNotFound
	}
	if inv.Estat != InvoiceStatusIssued {
		return InvoiceDetail{}, ErrInvoiceNotIssued
	}
	inv.EstatCobrament = req.EstatCobrament
	inv.DataCobrament = req.DataCobrament
	inv.NotesCobrament = req.NotesCobrament
	m.invs[invoiceID] = inv
	return inv, nil
}

func (m *memBillingRepo) SumRectifiedTotal(_ context.Context, tenantID, originInvoiceID string) (float64, error) {
	var sum float64
	for _, inv := range m.invs {
		if inv.TenantID == tenantID && inv.FacturaOrigenID != nil && *inv.FacturaOrigenID == originInvoiceID {
			sum += inv.Total
		}
	}
	return sum, nil
}

func (m *memBillingRepo) ListCertificates(_ context.Context, tenantID string) ([]TenantCertificateMetadata, error) {
	out := make([]TenantCertificateMetadata, 0)
	for _, c := range m.certM {
		if c.TenantID == tenantID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *memBillingRepo) InsertAndReplaceCertificate(_ context.Context, p StoreCertificateParams) (TenantCertificateMetadata, error) {
	now := time.Now().UTC()
	for id, c := range m.certM {
		if c.TenantID == p.TenantID && c.Actiu {
			c.Actiu = false
			c.DeactivatedAt = &now
			m.certM[id] = c
		}
	}
	id := uuid.NewString()
	m.certs[id] = p
	meta := TenantCertificateMetadata{
		ID: id, TenantID: p.TenantID, Subject: p.Subject, NIF: p.NIF, Issuer: p.Issuer,
		SerialNumber: p.SerialNumber, SHA256Fingerprint: p.SHA256Fingerprint,
		ValidFrom: p.ValidFrom, ValidUntil: p.ValidUntil, Actiu: true, CreatedAt: now,
	}
	m.certM[id] = meta
	return meta, nil
}

func (m *memBillingRepo) DeactivateCertificate(_ context.Context, tenantID, certID string) (TenantCertificateMetadata, error) {
	c, ok := m.certM[certID]
	if !ok || c.TenantID != tenantID {
		return TenantCertificateMetadata{}, ErrNotFound
	}
	now := time.Now().UTC()
	c.Actiu = false
	c.DeactivatedAt = &now
	m.certM[certID] = c
	return c, nil
}

type stubBranding struct{}

func (stubBranding) GetBrandingAndStatus(_ context.Context, _ string) (tenant.BrandingWithStatus, error) {
	return tenant.BrandingWithStatus{}, nil
}

type stubAthleteRef struct{ ref athlete.Ref }

func (s stubAthleteRef) GetRefByUserID(_ context.Context, _, _ string) (athlete.Ref, error) {
	return s.ref, nil
}

func TestBillingInvoicesImmutabilityRectificativeAndRBAC(t *testing.T) {
	repo := newMemBillingRepo()
	t1 := uuid.NewString()
	t2 := uuid.NewString()
	athID := uuid.NewString()
	athUserID := uuid.NewString()
	keyHex := hex.EncodeToString(make([]byte, 32))
	svc := NewService(repo, stubBranding{}, stubAthleteRef{ref: athlete.Ref{ID: athID, UserID: athUserID, TenantID: t1}}, nil, keyHex)

	admin := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t1}
	coach := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: false, TenantID: &t1}
	athUser := authctx.AuthUser{ID: athUserID, Role: authctx.RoleAthlete, TenantID: &t1}
	admin2 := authctx.AuthUser{ID: uuid.NewString(), Role: authctx.RoleCoach, IsTenantAdmin: true, TenantID: &t2}
	ctx := context.Background()

	// RBAC: coach estàndard i athlete rebutjats en rutes admin
	if _, err := svc.GetConfig(ctx, coach); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for coach, got %v", err)
	}
	if _, err := svc.ListCertificates(ctx, athUser); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden for athlete on certs, got %v", err)
	}

	// Seed automàtic impostos (Q2) + salvaguarda per_defecte
	taxes, err := svc.ListTaxes(ctx, admin, nil)
	if err != nil || len(taxes) != 4 {
		t.Fatalf("expected 4 seeded taxes, got %d err=%v", len(taxes), err)
	}
	f := false
	for _, tx := range taxes {
		if tx.PerDefecte {
			if _, err := svc.UpdateTaxStatus(ctx, admin, tx.ID, StatusToggleRequest{Actiu: &f, Confirm: true}); !errors.Is(err, ErrDefaultTaxRequired) {
				t.Fatalf("expected ErrDefaultTaxRequired, got %v", err)
			}
		}
	}

	// Config fiscal incompleta bloqueja emissió
	serOrd, err := svc.CreateSeries(ctx, admin, BillingSeriesInput{Codi: "F2026", Tipus: SeriesTypeOrdinaria, AnyFiscal: 2026, Prefix: "F2026-"})
	if err != nil {
		t.Fatalf("create series: %v", err)
	}
	if serOrd.NextNumberPreview != "F2026-00001" {
		t.Fatalf("expected 5-digit preview F2026-00001, got %s", serOrd.NextNumberPreview)
	}
	serRect, _ := svc.CreateSeries(ctx, admin, BillingSeriesInput{Codi: "R2026", Tipus: SeriesTypeRectificativa, AnyFiscal: 2026, Prefix: "R2026-"})

	client, err := svc.CreateClient(ctx, admin, BillingClientInput{NomFiscal: "Laia Serra", TipusIDFiscal: "NIF", NIFCIF: "12345678Z", Pais: "ES", FormaPagament: "sepa"})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	// Vincula client a atleta per provar portal
	clientCopy := repo.clients[client.ID]
	clientCopy.AthleteID = &athID
	repo.clients[client.ID] = clientCopy

	draft, err := svc.CreateInvoice(ctx, admin, InvoiceCreateRequest{
		ClientID: client.ID, SerieID: serOrd.ID, DataEmissio: "2026-12-01", FormaPagament: "sepa",
		Lines: []InvoiceLineInput{{Descripcio: "Quota Desembre", Quantitat: 1, PreuUnitari: 55, IVAPercentatge: 21}},
	})
	if err != nil || draft.Total != 66.55 {
		t.Fatalf("unexpected draft: %+v err=%v", draft, err)
	}
	if _, err := svc.IssueInvoice(ctx, admin, draft.ID); !errors.Is(err, ErrConfigIncomplete) {
		t.Fatalf("expected ErrConfigIncomplete, got %v", err)
	}
	// Atleta NO pot veure esborranys
	if _, err := svc.GetMyInvoice(ctx, athUser, draft.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for athlete reading draft, got %v", err)
	}

	// Completem config i emetem
	_, _ = svc.UpdateConfig(ctx, admin, UpdateBillingConfigRequest{
		RaoSocial: "Club Trail", NIFCIF: "G65432109", Adreca: "C/ Major 1", CP: "08470", Poblacio: "Sant Celoni", Pais: "ES",
	})
	issued, err := svc.IssueInvoice(ctx, admin, draft.ID)
	if err != nil || issued.Estat != InvoiceStatusIssued || *issued.NumeroFactura != "F2026-00001" {
		t.Fatalf("issue failed: %+v err=%v", issued, err)
	}

	// Immutabilitat fiscal (409 INVOICE_IMMUTABLE)
	if err := svc.DeleteDraftInvoice(ctx, admin, issued.ID, true); !errors.Is(err, ErrInvoiceImmutable) {
		t.Fatalf("expected ErrInvoiceImmutable on delete, got %v", err)
	}
	if _, err := svc.UpdateInvoice(ctx, admin, issued.ID, InvoiceUpdateRequest{
		ClientID: client.ID, SerieID: serOrd.ID, DataEmissio: "2026-12-01", FormaPagament: "sepa",
		Lines: []InvoiceLineInput{{Descripcio: "Tamper", Quantitat: 1, PreuUnitari: 1, IVAPercentatge: 21}},
	}); !errors.Is(err, ErrInvoiceImmutable) {
		t.Fatalf("expected ErrInvoiceImmutable on update, got %v", err)
	}

	// Sèrie en ús bloqueja canvi de prefix
	if _, err := svc.UpdateSeries(ctx, admin, serOrd.ID, BillingSeriesInput{Codi: "F2026", Tipus: SeriesTypeOrdinaria, AnyFiscal: 2026, Prefix: "OTHER-"}); !errors.Is(err, ErrSeriesInUse) {
		t.Fatalf("expected ErrSeriesInUse, got %v", err)
	}

	// Cross-tenant 404
	if _, err := svc.GetInvoice(ctx, admin2, issued.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-tenant ErrNotFound, got %v", err)
	}

	// Atleta SÍ veu la factura emesa
	mine, err := svc.GetMyInvoice(ctx, athUser, issued.ID)
	if err != nil || mine.ID != issued.ID {
		t.Fatalf("expected athlete to read issued invoice, got %v", err)
	}

	// Rectificativa R1 en negatiu (Q7) i no excedeix total
	if _, err := svc.RectifyInvoice(ctx, admin, issued.ID, CreateRectificativeRequest{
		SerieID: serRect.ID, DataEmissio: "2026-12-02", MotiuRectificacio: "Massa import",
		Lines: []InvoiceLineInput{{Descripcio: "Abonament excessiu", Quantitat: 1, PreuUnitari: 100, IVAPercentatge: 21}},
	}); !errors.Is(err, ErrRectificationExceedsTotal) {
		t.Fatalf("expected ErrRectificationExceedsTotal, got %v", err)
	}
	r1, err := svc.RectifyInvoice(ctx, admin, issued.ID, CreateRectificativeRequest{
		SerieID: serRect.ID, DataEmissio: "2026-12-02", MotiuRectificacio: "Abonament total", EmitImmediately: true,
		Lines: []InvoiceLineInput{{Descripcio: "Abonament quota", Quantitat: 1, PreuUnitari: 55, IVAPercentatge: 21}},
	})
	if err != nil || r1.Total != -66.55 || *r1.NumeroFactura != "R2026-00001" {
		t.Fatalf("unexpected R1: %+v err=%v", r1, err)
	}

	// Certificat: pujada, substitució atòmica i zero exposició de secrets en JSON
	now := time.Now().UTC()
	p12 := buildTestPKCS12(t, "ultraSecretPass!", now.Add(-time.Hour), now.Add(90*24*time.Hour), "CLUB TRAIL", "G65432109")
	c1, err := svc.UploadCertificate(ctx, admin, p12, "ultraSecretPass!")
	if err != nil || !c1.Actiu || c1.ExpiryStatus != ExpiryValid {
		t.Fatalf("upload cert 1 failed: %+v err=%v", c1, err)
	}
	c2, err := svc.UploadCertificate(ctx, admin, p12, "ultraSecretPass!")
	if err != nil || !c2.Actiu {
		t.Fatalf("upload cert 2 failed: %+v err=%v", c2, err)
	}
	list, err := svc.ListCertificates(ctx, admin)
	if err != nil || list.Active == nil || list.Active.ID != c2.ID || len(list.History) != 1 || list.History[0].Actiu {
		t.Fatalf("unexpected cert list: %+v err=%v", list, err)
	}
	raw, _ := json.Marshal(list)
	if strings.Contains(string(raw), "ultraSecretPass!") || strings.Contains(string(raw), "ciphertext") || strings.Contains(string(raw), "nonce") {
		t.Fatalf("certificate secret leaked in JSON: %s", string(raw))
	}
}
