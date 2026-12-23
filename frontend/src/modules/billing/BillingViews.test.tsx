import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { articlesApi } from '../articles/api'
import { billingApi } from './api'
import { AthleteMyInvoicesView } from './views/AthleteMyInvoicesView'
import { BillingClientsView } from './views/BillingClientsView'
import { BillingMonthlyGridView } from './views/BillingMonthlyGridView'
import { BillingSettingsView } from './views/BillingSettingsView'
import { InvoiceFormDetailView } from './views/InvoiceFormDetailView'
import { InvoicesListView } from './views/InvoicesListView'

vi.mock('./api', () => ({
  billingApi: {
    getConfig: vi.fn(),
    listTaxes: vi.fn(),
    listSeries: vi.fn(),
    listCertificates: vi.fn(),
    listClients: vi.fn(),
    updateClientStatus: vi.fn(),
    getMonthlyGrid: vi.fn(),
    generateMonthly: vi.fn(),
    listInvoices: vi.fn(),
    getInvoice: vi.fn(),
    listMyInvoices: vi.fn(),
    getMyInvoice: vi.fn(),
  },
}))

vi.mock('../articles/api', () => ({
  articlesApi: {
    list: vi.fn(),
  },
}))

describe('Billing views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders BillingSettingsView tabs including digital certificate metadata without secrets', async () => {
    const user = userEvent.setup()
    vi.mocked(billingApi.getConfig).mockResolvedValue({
      rao_social: 'Club Trail Montseny',
      nom_comercial_fiscal: 'Club Trail',
      nif_cif: 'G65432109',
      adreca: 'C/ Major 1',
      cp: '08470',
      poblacio: 'Sant Celoni',
      provincia: 'Barcelona',
      pais: 'ES',
      email_administracio: 'admin@club.cat',
      telefon: '600000000',
      iban_principal: null,
      peu_legal: '',
      iva_defecte: 21,
      dia_limit_pagament: 5,
      is_complete: true,
      missing_fields: [],
      updated_at: '2026-12-01T10:00:00Z',
    })
    vi.mocked(billingApi.listTaxes).mockResolvedValue({
      items: [
        {
          id: 't1',
          tenant_id: 'ten1',
          nom: 'IVA General',
          percentatge: 21,
          causa_exempcio: '',
          per_defecte: true,
          actiu: true,
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
      ],
    })
    vi.mocked(billingApi.listSeries).mockResolvedValue({
      items: [
        {
          id: 's1',
          tenant_id: 'ten1',
          codi: 'F2026',
          descripcio: 'Ordinària',
          tipus: 'ordinaria',
          any_fiscal: 2026,
          prefix: 'F2026-',
          ultim_numero: 0,
          activa: true,
          has_issued_invoices: false,
          next_number_preview: 'F2026-00001',
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
      ],
    })
    vi.mocked(billingApi.listCertificates).mockResolvedValue({
      active: {
        id: 'c1',
        tenant_id: 'ten1',
        subject: 'CN=CLUB TRAIL MONTSENY',
        nif: 'G65432109',
        issuer: 'FNMT',
        serial_number: 'AA:BB',
        sha256_fingerprint: 'abcdef',
        valid_from: '2025-01-01T00:00:00Z',
        valid_until: '2027-01-10T00:00:00Z',
        expiry_status: 'proper_a_caducar',
        days_until_expiry: 18,
        actiu: true,
        created_at: '2026-01-01T00:00:00Z',
        deactivated_at: null,
      },
      history: [],
    })

    render(
      <MemoryRouter>
        <BillingSettingsView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Configuració completa')).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: 'Certificat digital' }))
    expect(await screen.findByText('CN=CLUB TRAIL MONTSENY')).toBeInTheDocument()
    expect(screen.getByText(/Proper a caducar \(18 dies\)/)).toBeInTheDocument()
  })

  it('renders BillingClientsView with athlete/external types and confirms soft-delete', async () => {
    const user = userEvent.setup()
    vi.mocked(billingApi.listClients).mockResolvedValue({
      items: [
        {
          id: 'cl-ath',
          tenant_id: 'ten1',
          athlete_id: 'ath1',
          nom_fiscal: 'Laia Serra',
          tipus_id_fiscal: 'NIF',
          nif_cif: '12345678Z',
          adreca: 'C/ Major 1',
          cp: '08470',
          poblacio: 'Sant Celoni',
          provincia: 'Barcelona',
          pais: 'ES',
          email: 'laia@club.cat',
          telefon: '600111222',
          forma_pagament: 'sepa',
          iban: null,
          actiu: true,
          fiscal_complete: true,
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
        {
          id: 'cl-ext',
          tenant_id: 'ten1',
          athlete_id: null,
          nom_fiscal: 'Ajuntament Sant Celoni',
          tipus_id_fiscal: 'CIF',
          nif_cif: 'P0820200D',
          adreca: 'Pl. Vila 1',
          cp: '08470',
          poblacio: 'Sant Celoni',
          provincia: 'Barcelona',
          pais: 'ES',
          email: 'aj@sc.cat',
          telefon: '938000000',
          forma_pagament: 'transferencia',
          iban: null,
          actiu: true,
          fiscal_complete: true,
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
      ],
      total: 2,
      page: 1,
      page_size: 20,
    })
    vi.mocked(billingApi.updateClientStatus).mockResolvedValue({
      id: 'cl-ext',
      tenant_id: 'ten1',
      athlete_id: null,
      nom_fiscal: 'Ajuntament Sant Celoni',
      tipus_id_fiscal: 'CIF',
      nif_cif: 'P0820200D',
      adreca: 'Pl. Vila 1',
      cp: '08470',
      poblacio: 'Sant Celoni',
      provincia: 'Barcelona',
      pais: 'ES',
      email: 'aj@sc.cat',
      telefon: '938000000',
      forma_pagament: 'transferencia',
      iban: null,
      actiu: false,
      fiscal_complete: true,
      created_at: '2026-12-01T10:00:00Z',
      updated_at: '2026-12-01T10:00:00Z',
    })

    render(
      <MemoryRouter>
        <BillingClientsView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Laia Serra')).toBeInTheDocument()
    expect(screen.getByText('Ajuntament Sant Celoni')).toBeInTheDocument()
    expect(screen.getByText('Atleta')).toBeInTheDocument()
    expect(screen.getByText('Extern')).toBeInTheDocument()

    const deactivateButtons = screen.getAllByRole('button', { name: 'Desactivar' })
    await user.click(deactivateButtons[1])
    expect(await screen.findByText(/snapshot congelat/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Confirmar desactivació' }))
    await waitFor(() => {
      expect(billingApi.updateClientStatus).toHaveBeenCalledWith('cl-ext', false, true)
    })
  })

  it('renders BillingMonthlyGridView with periodicity, last issued invoice, and batch execution', async () => {
    const user = userEvent.setup()
    vi.mocked(billingApi.getMonthlyGrid).mockResolvedValue({
      periode: '2026-12',
      config_complete: true,
      missing_config_fields: [],
      items: [
        {
          athlete_id: 'ath1',
          client_id: 'cl1',
          athlete_nom: 'Jordi',
          athlete_cognoms: 'Mas',
          article_id: 'art1',
          article_codi: 'Q-TRI',
          article_nom: 'Quota Trimestral',
          periodicitat_mesos: 3,
          base_imposable: 100,
          iva_percentatge: 21,
          iva_import: 21,
          total: 121,
          forma_pagament: 'sepa',
          last_issued_date: '2026-09-01',
          last_issued_number: 'F2026-00010',
          fiscal_complete: true,
          missing_fiscal_fields: [],
        },
      ],
    })
    vi.mocked(billingApi.listSeries).mockResolvedValue({
      items: [
        {
          id: 's1',
          tenant_id: 'ten1',
          codi: 'F2026',
          descripcio: 'Ordinària',
          tipus: 'ordinaria',
          any_fiscal: 2026,
          prefix: 'F2026-',
          ultim_numero: 10,
          activa: true,
          has_issued_invoices: true,
          next_number_preview: 'F2026-00011',
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
      ],
    })
    vi.mocked(billingApi.generateMonthly).mockResolvedValue({
      created: [
        {
          athlete_id: 'ath1',
          athlete_nom: 'Jordi Mas',
          invoice_id: 'inv1',
          numero_factura: 'F2026-00011',
          estat: 'emesa',
        },
      ],
      errors: [],
    })

    render(
      <MemoryRouter>
        <BillingMonthlyGridView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Jordi Mas')).toBeInTheDocument()
    expect(screen.getByText('Trimestral (3 mesos)')).toBeInTheDocument()
    expect(screen.getByText('2026-09-01')).toBeInTheDocument()
    expect(screen.getByText('F2026-00010')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Emetre seleccionades (1)' }))
    await waitFor(() => {
      expect(billingApi.generateMonthly).toHaveBeenCalledWith(
        expect.objectContaining({ mode: 'emesa', serie_id: 's1', athlete_ids: ['ath1'] }),
      )
    })
    expect(await screen.findByText('1 factures processades correctament.')).toBeInTheDocument()
  })

  it('renders InvoiceFormDetailView for issued invoice with immutable notice, QR block, and R1 modal', async () => {
    const user = userEvent.setup()
    vi.mocked(billingApi.listClients).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 50,
    })
    vi.mocked(billingApi.listSeries).mockResolvedValue({
      items: [
        {
          id: 'sr1',
          tenant_id: 'ten1',
          codi: 'R2026',
          descripcio: 'Rectificatives',
          tipus: 'rectificativa',
          any_fiscal: 2026,
          prefix: 'R2026-',
          ultim_numero: 0,
          activa: true,
          has_issued_invoices: false,
          next_number_preview: 'R2026-00001',
          created_at: '2026-12-01T10:00:00Z',
          updated_at: '2026-12-01T10:00:00Z',
        },
      ],
    })
    vi.mocked(articlesApi.list).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 50,
    })
    vi.mocked(billingApi.getInvoice).mockResolvedValue({
      id: 'inv1',
      tenant_id: 'ten1',
      client_id: 'cl1',
      client_nom_fiscal: 'Laia Serra',
      client_nif_cif: '12345678Z',
      serie_id: 's1',
      serie_codi: 'F2026',
      numero_factura: 'F2026-00001',
      tipus_factura: 'F1',
      estat: 'emesa',
      data_emissio: '2026-12-01',
      data_venciment: '2026-12-05',
      emesa_at: '2026-12-01T10:00:00Z',
      periode: '2026-12',
      forma_pagament: 'sepa',
      notes: '',
      base_imposable: 55,
      total_iva: 11.55,
      total: 66.55,
      causa_exempcio: '',
      estat_cobrament: 'pagada',
      data_cobrament: '2026-12-02',
      notes_cobrament: '',
      emissor_snapshot: {
        rao_social: 'Club Trail Montseny',
        nif_cif: 'G65432109',
        adreca: 'C/ Major 1',
        cp: '08470',
        poblacio: 'Sant Celoni',
        provincia: 'Barcelona',
        pais: 'ES',
        email_administracio: 'admin@club.cat',
        telefon: '600000000',
        iban_principal: null,
        peu_legal: 'Registre 123',
        logo_url: null,
      },
      client_snapshot: {
        nom_fiscal: 'Laia Serra',
        tipus_id_fiscal: 'NIF',
        nif_cif: '12345678Z',
        adreca: 'C/ Vila 2',
        cp: '08470',
        poblacio: 'Sant Celoni',
        provincia: 'Barcelona',
        pais: 'ES',
        email: 'laia@club.cat',
        telefon: '600111222',
      },
      verifactu: {
        estat: 'no_aplicable',
        hash: null,
        prev_hash: null,
        qr_data: null,
        sent_at: null,
        response_ref: null,
      },
      factura_origen_id: null,
      factura_origen_numero: null,
      motiu_rectificacio: null,
      rectificatives: [],
      remaining_rectifiable_amount: 66.55,
      lines: [
        {
          id: 'l1',
          ordre: 1,
          article_id: null,
          descripcio: 'Quota Desembre',
          quantitat: 1,
          preu_unitari: 55,
          iva_percentatge: 21,
          causa_exempcio: '',
          base_linia: 55,
          iva_linia: 11.55,
          total_linia: 66.55,
        },
      ],
      iva_breakdown: [{ iva_percentatge: 21, causa_exempcio: '', base: 55, quota_iva: 11.55 }],
      created_at: '2026-12-01T10:00:00Z',
      updated_at: '2026-12-01T10:00:00Z',
    })

    render(
      <MemoryRouter initialEntries={['/billing/invoices/inv1']}>
        <Routes>
          <Route path="/billing/invoices/:invoiceId" element={<InvoiceFormDetailView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/Factura emesa i immutable/)).toBeInTheDocument()
    expect(screen.getByTestId('verifactu-qr-block')).toBeInTheDocument()
    expect(screen.getByText('Quota Desembre')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Crear rectificativa (R1)' }))
    expect(await screen.findByText(/es registren en negatiu/)).toBeInTheDocument()
  })

  it('renders InvoicesListView and AthleteMyInvoicesView', async () => {
    const sampleSummary = {
      id: 'i1',
      tenant_id: 'ten1',
      client_id: 'cl1',
      client_nom_fiscal: 'Laia Serra',
      client_nif_cif: '12345678Z',
      serie_id: 's1',
      serie_codi: 'F2026',
      numero_factura: 'F2026-00001',
      tipus_factura: 'F1' as const,
      estat: 'emesa' as const,
      data_emissio: '2026-12-01',
      periode: '2026-12',
      base_imposable: 55,
      total_iva: 11.55,
      total: 66.55,
      estat_cobrament: 'pagada' as const,
      factura_origen_id: null,
      factura_origen_numero: null,
      created_at: '2026-12-01T10:00:00Z',
    }
    vi.mocked(billingApi.listInvoices).mockResolvedValue({
      items: [sampleSummary],
      total: 1,
      page: 1,
      page_size: 20,
    })
    vi.mocked(billingApi.listMyInvoices).mockResolvedValue({
      items: [sampleSummary],
      total: 1,
      page: 1,
      page_size: 20,
    })

    const { unmount } = render(
      <MemoryRouter>
        <InvoicesListView />
      </MemoryRouter>,
    )
    expect(await screen.findByText('F2026-00001')).toBeInTheDocument()
    unmount()

    render(
      <MemoryRouter>
        <AthleteMyInvoicesView />
      </MemoryRouter>,
    )
    expect(await screen.findByText('Les meves factures')).toBeInTheDocument()
    expect(await screen.findByText('F2026-00001')).toBeInTheDocument()
  })
})
