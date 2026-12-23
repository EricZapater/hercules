import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import { articlesApi, type Article } from '../../articles/api'
import {
  billingApi,
  type BillingClient,
  type BillingSeries,
  type InvoiceDetail,
  type InvoiceLineInput,
  type PaymentMethod,
  type PaymentStatus,
} from '../api'
import { InvoicePrintView } from '../components/InvoicePrintView'

function todayStr(): string {
  return new Date().toISOString().slice(0, 10)
}

function formatEur(v: number): string {
  return `${v.toFixed(2).replace('.', ',')} €`
}

function emptyLine(): InvoiceLineInput {
  return {
    article_id: null,
    descripcio: '',
    quantitat: 1,
    preu_unitari: 0,
    iva_percentatge: 21,
    causa_exempcio: '',
  }
}

export function InvoiceFormDetailView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { invoiceId } = useParams<{ invoiceId: string }>()
  const isNew = !invoiceId

  const [invoice, setInvoice] = useState<InvoiceDetail | null>(null)
  const [clients, setClients] = useState<BillingClient[]>([])
  const [seriesList, setSeriesList] = useState<BillingSeries[]>([])
  const [rectSeriesList, setRectSeriesList] = useState<BillingSeries[]>([])
  const [articles, setArticles] = useState<Article[]>([])
  const [loading, setLoading] = useState(true)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  // Editable draft form
  const [clientId, setClientId] = useState('')
  const [serieId, setSerieId] = useState('')
  const [dataEmissio, setDataEmissio] = useState(todayStr())
  const [dataVenciment, setDataVenciment] = useState('')
  const [periode, setPeriode] = useState('')
  const [formaPagament, setFormaPagament] = useState<PaymentMethod>('transferencia')
  const [notes, setNotes] = useState('')
  const [lines, setLines] = useState<InvoiceLineInput[]>([emptyLine()])

  // Payment form (issued)
  const [payStatus, setPayStatus] = useState<PaymentStatus>('pendent')
  const [payDate, setPayDate] = useState('')
  const [payNotes, setPayNotes] = useState('')

  // Modals
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [rectOpen, setRectOpen] = useState(false)
  const [rectSerieId, setRectSerieId] = useState('')
  const [rectReason, setRectReason] = useState('')

  const syncFromInvoice = (inv: InvoiceDetail) => {
    setInvoice(inv)
    setClientId(inv.client_id)
    setSerieId(inv.serie_id)
    setDataEmissio(inv.data_emissio)
    setDataVenciment(inv.data_venciment ?? '')
    setPeriode(inv.periode ?? '')
    setFormaPagament(inv.forma_pagament)
    setNotes(inv.notes)
    setLines(
      inv.lines.map((l) => ({
        article_id: l.article_id,
        descripcio: l.descripcio,
        quantitat: l.quantitat,
        preu_unitari: l.preu_unitari,
        iva_percentatge: l.iva_percentatge,
        causa_exempcio: l.causa_exempcio,
      })),
    )
    setPayStatus(inv.estat_cobrament)
    setPayDate(inv.data_cobrament ?? '')
    setPayNotes(inv.notes_cobrament)
  }

  const loadAll = useCallback(async () => {
    setLoading(true)
    try {
      const [cRes, sOrdRes, sRectRes, aRes] = await Promise.all([
        billingApi.listClients({ actiu: true, page_size: 50 }),
        billingApi.listSeries({ tipus: 'ordinaria', activa: true }),
        billingApi.listSeries({ tipus: 'rectificativa', activa: true }),
        articlesApi.list({ actiu: true, page_size: 50 }),
      ])
      setClients(cRes.items)
      setSeriesList(sOrdRes.items)
      setRectSeriesList(sRectRes.items)
      setArticles(aRes.items)
      if (sRectRes.items.length > 0) setRectSerieId(sRectRes.items[0].id)

      if (invoiceId) {
        const inv = await billingApi.getInvoice(invoiceId)
        syncFromInvoice(inv)
      } else {
        if (cRes.items.length > 0) setClientId(cRes.items[0].id)
        if (sOrdRes.items.length > 0) setSerieId(sOrdRes.items[0].id)
      }
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setLoading(false)
    }
  }, [invoiceId, t])

  useEffect(() => {
    void loadAll()
  }, [loadAll])

  const updateLine = (idx: number, patch: Partial<InvoiceLineInput>) => {
    setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, ...patch } : l)))
  }

  const handleSelectArticle = (idx: number, articleId: string) => {
    const art = articles.find((a) => a.id === articleId)
    if (!art) {
      updateLine(idx, { article_id: null })
      return
    }
    updateLine(idx, {
      article_id: art.id,
      descripcio: art.nom,
      preu_unitari: art.preu_base,
      iva_percentatge: art.iva_percentatge,
    })
  }

  const handleSave = async (emitImmediately: boolean) => {
    setFeedback(null)
    const payload = {
      client_id: clientId,
      serie_id: serieId,
      data_emissio: dataEmissio,
      data_venciment: dataVenciment.trim() || null,
      periode: periode.trim() || null,
      forma_pagament: formaPagament,
      notes: notes.trim(),
      lines,
    }
    try {
      if (isNew) {
        const created = await billingApi.createInvoice({
          ...payload,
          emit_immediately: emitImmediately,
        })
        navigate(`/billing/invoices/${created.id}`, { replace: true })
      } else if (invoiceId) {
        let updated = await billingApi.updateInvoice(invoiceId, payload)
        if (emitImmediately) updated = await billingApi.issueInvoice(invoiceId)
        syncFromInvoice(updated)
        setFeedback({
          severity: 'success',
          text: emitImmediately ? t('billing.invoices.issued') : t('billing.invoices.saved'),
        })
      }
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleIssueExisting = async () => {
    if (!invoiceId) return
    try {
      const updated = await billingApi.issueInvoice(invoiceId)
      syncFromInvoice(updated)
      setFeedback({ severity: 'success', text: t('billing.invoices.issued') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleDeleteDraft = async () => {
    if (!invoiceId) return
    try {
      await billingApi.deleteDraftInvoice(invoiceId)
      navigate('/billing/invoices', { replace: true })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleUpdatePayment = async (e: FormEvent) => {
    e.preventDefault()
    if (!invoiceId) return
    try {
      const updated = await billingApi.updatePayment(invoiceId, {
        estat_cobrament: payStatus,
        data_cobrament: payDate.trim() || null,
        notes_cobrament: payNotes.trim(),
      })
      syncFromInvoice(updated)
      setFeedback({ severity: 'success', text: t('billing.invoices.paymentUpdated') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleRectify = async (e: FormEvent) => {
    e.preventDefault()
    if (!invoice || !rectSerieId) return
    try {
      const r1 = await billingApi.rectifyInvoice(invoice.id, {
        serie_id: rectSerieId,
        data_emissio: todayStr(),
        motiu_rectificacio: rectReason.trim(),
        emit_immediately: true,
        lines: invoice.lines.map((l) => ({
          article_id: l.article_id,
          descripcio: l.descripcio,
          quantitat: l.quantitat,
          preu_unitari: Math.abs(l.preu_unitari),
          iva_percentatge: l.iva_percentatge,
          causa_exempcio: l.causa_exempcio,
        })),
      })
      setRectOpen(false)
      navigate(`/billing/invoices/${r1.id}`)
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const draftBase = lines.reduce((acc, l) => acc + l.quantitat * l.preu_unitari, 0)
  const draftIva = lines.reduce(
    (acc, l) => acc + l.quantitat * l.preu_unitari * (l.iva_percentatge / 100),
    0,
  )

  if (loading) {
    return (
      <Container maxWidth="lg" sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Container>
    )
  }

  const isIssued = invoice?.estat === 'emesa'

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2, '@media print': { display: 'none' } }}
      >
        <Box>
          <Button component={RouterLink} to="/billing/invoices" size="small" sx={{ mb: 0.5 }}>
            ‹ {t('billing.nav.invoices')}
          </Button>
          <Typography variant="h4" fontWeight={700}>
            {isIssued
              ? `${t('billing.invoices.detailTitle')} — ${invoice.numero_factura ?? ''}`
              : isNew
                ? t('billing.invoices.newInvoice')
                : t('billing.invoices.draftDetailTitle')}
          </Typography>
        </Box>
        {isIssued && (
          <Stack direction="row" spacing={1}>
            <Button variant="outlined" onClick={() => window.print()}>
              {t('billing.invoices.printPdf')}
            </Button>
            {invoice.tipus_factura === 'F1' && (
              <Button variant="contained" onClick={() => setRectOpen(true)}>
                {t('billing.invoices.createRectificative')}
              </Button>
            )}
          </Stack>
        )}
      </Stack>

      {feedback && (
        <Alert
          severity={feedback.severity}
          sx={{ mb: 2, '@media print': { display: 'none' } }}
          onClose={() => setFeedback(null)}
        >
          {feedback.text}
        </Alert>
      )}

      {isIssued && invoice ? (
        <Stack spacing={3}>
          <Alert severity="info" sx={{ '@media print': { display: 'none' } }}>
            {t('billing.invoices.immutableNotice')}
          </Alert>

          <Stack
            direction={{ xs: 'column', md: 'row' }}
            spacing={2}
            sx={{ '@media print': { display: 'none' } }}
          >
            <Card variant="outlined" sx={{ flex: 1 }}>
              <CardContent>
                <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1.5 }}>
                  {t('billing.invoices.paymentStatus')}
                </Typography>
                <Box component="form" onSubmit={(e) => void handleUpdatePayment(e)}>
                  <Stack spacing={1.5}>
                    <FormControl size="small" fullWidth>
                      <InputLabel id="pay-st">{t('billing.invoices.paymentStatus')}</InputLabel>
                      <Select
                        labelId="pay-st"
                        label={t('billing.invoices.paymentStatus')}
                        value={payStatus}
                        onChange={(e) => setPayStatus(e.target.value as PaymentStatus)}
                      >
                        <MenuItem value="pendent">
                          {t('billing.invoices.paymentStatuses.pendent')}
                        </MenuItem>
                        <MenuItem value="pagada">
                          {t('billing.invoices.paymentStatuses.pagada')}
                        </MenuItem>
                        <MenuItem value="impagada">
                          {t('billing.invoices.paymentStatuses.impagada')}
                        </MenuItem>
                      </Select>
                    </FormControl>
                    <TextField
                      size="small"
                      type="date"
                      label={t('billing.invoices.paymentDate')}
                      InputLabelProps={{ shrink: true }}
                      value={payDate}
                      onChange={(e) => setPayDate(e.target.value)}
                    />
                    <TextField
                      size="small"
                      label={t('billing.invoices.paymentNotes')}
                      value={payNotes}
                      onChange={(e) => setPayNotes(e.target.value)}
                    />
                    <Button type="submit" variant="contained" size="small">
                      {t('billing.invoices.updatePayment')}
                    </Button>
                  </Stack>
                </Box>
              </CardContent>
            </Card>

            <Card variant="outlined" sx={{ flex: 1 }}>
              <CardContent>
                <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1 }}>
                  {t('billing.invoices.verifactuTitle')}
                </Typography>
                <Chip size="small" label={invoice.verifactu.estat} sx={{ mb: 1 }} />
                <Typography variant="caption" display="block" color="text.secondary">
                  {`Hash: ${invoice.verifactu.hash ?? '—'}`}
                </Typography>
                <Typography variant="caption" display="block" color="text.secondary">
                  {`Prev. hash: ${invoice.verifactu.prev_hash ?? '—'}`}
                </Typography>
                <Typography variant="caption" display="block" color="text.secondary">
                  {`Ref: ${invoice.verifactu.response_ref ?? '—'}`}
                </Typography>
                {invoice.rectificatives.length > 0 && (
                  <Box sx={{ mt: 2 }}>
                    <Typography variant="caption" fontWeight={700} display="block">
                      {t('billing.invoices.rectificatives')}
                    </Typography>
                    {invoice.rectificatives.map((r) => (
                      <Button
                        key={r.id}
                        component={RouterLink}
                        to={`/billing/invoices/${r.id}`}
                        size="small"
                      >
                        {`${r.numero_factura ?? 'ESB'} (${formatEur(r.total)})`}
                      </Button>
                    ))}
                  </Box>
                )}
              </CardContent>
            </Card>
          </Stack>

          <InvoicePrintView invoice={invoice} />
        </Stack>
      ) : (
        <Card variant="outlined">
          <CardContent>
            <Stack spacing={2}>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl fullWidth size="small">
                  <InputLabel id="inv-client">{t('billing.invoices.client')}</InputLabel>
                  <Select
                    labelId="inv-client"
                    label={t('billing.invoices.client')}
                    value={clientId}
                    onChange={(e) => setClientId(e.target.value)}
                  >
                    {clients.map((c) => (
                      <MenuItem key={c.id} value={c.id}>
                        {`${c.nom_fiscal} (${c.nif_cif || '—'})`}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <FormControl fullWidth size="small">
                  <InputLabel id="inv-serie">{t('billing.invoices.series')}</InputLabel>
                  <Select
                    labelId="inv-serie"
                    label={t('billing.invoices.series')}
                    value={serieId}
                    onChange={(e) => setSerieId(e.target.value)}
                  >
                    {seriesList.map((s) => (
                      <MenuItem key={s.id} value={s.id}>
                        {`${s.codi} · ${s.prefix}`}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <FormControl fullWidth size="small">
                  <InputLabel id="inv-pm">{t('billing.invoices.paymentMethod')}</InputLabel>
                  <Select
                    labelId="inv-pm"
                    label={t('billing.invoices.paymentMethod')}
                    value={formaPagament}
                    onChange={(e) => setFormaPagament(e.target.value as PaymentMethod)}
                  >
                    <MenuItem value="transferencia">
                      {t('athletes.paymentMethods.transferencia')}
                    </MenuItem>
                    <MenuItem value="sepa">{t('athletes.paymentMethods.sepa')}</MenuItem>
                    <MenuItem value="targeta">{t('athletes.paymentMethods.targeta')}</MenuItem>
                    <MenuItem value="efectiu">{t('athletes.paymentMethods.efectiu')}</MenuItem>
                  </Select>
                </FormControl>
              </Stack>

              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  fullWidth
                  size="small"
                  type="date"
                  label={t('billing.invoices.issueDate')}
                  InputLabelProps={{ shrink: true }}
                  value={dataEmissio}
                  onChange={(e) => setDataEmissio(e.target.value)}
                />
                <TextField
                  fullWidth
                  size="small"
                  type="date"
                  label={t('billing.invoices.dueDate')}
                  InputLabelProps={{ shrink: true }}
                  value={dataVenciment}
                  onChange={(e) => setDataVenciment(e.target.value)}
                />
                <TextField
                  fullWidth
                  size="small"
                  label={t('billing.invoices.period')}
                  value={periode}
                  onChange={(e) => setPeriode(e.target.value)}
                />
              </Stack>

              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('billing.invoices.articleOptional')}</TableCell>
                    <TableCell>{t('billing.invoices.description')}</TableCell>
                    <TableCell>{t('billing.invoices.quantity')}</TableCell>
                    <TableCell>{t('billing.invoices.unitPrice')}</TableCell>
                    <TableCell>{t('billing.invoices.vatPct')}</TableCell>
                    <TableCell align="right">{t('billing.invoices.lineTotal')}</TableCell>
                    <TableCell />
                  </TableRow>
                </TableHead>
                <TableBody>
                  {lines.map((line, idx) => (
                    <TableRow key={idx}>
                      <TableCell sx={{ minWidth: 160 }}>
                        <Select
                          size="small"
                          fullWidth
                          displayEmpty
                          value={line.article_id ?? ''}
                          onChange={(e) => handleSelectArticle(idx, e.target.value)}
                        >
                          <MenuItem value="">{t('billing.invoices.freeConcept')}</MenuItem>
                          {articles.map((a) => (
                            <MenuItem key={a.id} value={a.id}>
                              {a.nom}
                            </MenuItem>
                          ))}
                        </Select>
                      </TableCell>
                      <TableCell>
                        <TextField
                          size="small"
                          fullWidth
                          value={line.descripcio}
                          onChange={(e) => updateLine(idx, { descripcio: e.target.value })}
                        />
                      </TableCell>
                      <TableCell sx={{ width: 90 }}>
                        <TextField
                          size="small"
                          type="number"
                          value={line.quantitat}
                          onChange={(e) => updateLine(idx, { quantitat: Number(e.target.value) })}
                        />
                      </TableCell>
                      <TableCell sx={{ width: 110 }}>
                        <TextField
                          size="small"
                          type="number"
                          value={line.preu_unitari}
                          onChange={(e) =>
                            updateLine(idx, { preu_unitari: Number(e.target.value) })
                          }
                        />
                      </TableCell>
                      <TableCell sx={{ width: 95 }}>
                        <TextField
                          size="small"
                          type="number"
                          value={line.iva_percentatge}
                          onChange={(e) =>
                            updateLine(idx, { iva_percentatge: Number(e.target.value) })
                          }
                        />
                      </TableCell>
                      <TableCell align="right">
                        {formatEur(
                          line.quantitat * line.preu_unitari * (1 + line.iva_percentatge / 100),
                        )}
                      </TableCell>
                      <TableCell>
                        {lines.length > 1 && (
                          <Button
                            size="small"
                            color="error"
                            onClick={() => setLines((prev) => prev.filter((_, i) => i !== idx))}
                          >
                            ×
                          </Button>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>

              <Stack direction="row" justifyContent="space-between" alignItems="flex-start">
                <Button size="small" onClick={() => setLines((prev) => [...prev, emptyLine()])}>
                  + {t('billing.invoices.addLine')}
                </Button>
                <Box sx={{ textAlign: 'right' }}>
                  <Typography variant="body2">
                    {`${t('billing.invoices.baseTotal')}: ${formatEur(draftBase)}`}
                  </Typography>
                  <Typography variant="body2">
                    {`${t('billing.invoices.vatTotal')}: ${formatEur(draftIva)}`}
                  </Typography>
                  <Typography variant="h6" fontWeight={700} color="primary">
                    {`${t('billing.invoices.grandTotal')}: ${formatEur(draftBase + draftIva)}`}
                  </Typography>
                </Box>
              </Stack>

              <TextField
                fullWidth
                size="small"
                multiline
                minRows={2}
                label={t('billing.invoices.notes')}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
              />

              <Stack direction="row" justifyContent="space-between">
                {!isNew ? (
                  <Button color="error" variant="outlined" onClick={() => setDeleteOpen(true)}>
                    {t('billing.invoices.deleteDraft')}
                  </Button>
                ) : (
                  <Box />
                )}
                <Stack direction="row" spacing={1}>
                  <Button variant="outlined" onClick={() => void handleSave(false)}>
                    {t('billing.invoices.saveDraft')}
                  </Button>
                  <Button
                    variant="contained"
                    onClick={() => (isNew ? void handleSave(true) : void handleIssueExisting())}
                  >
                    {t('billing.invoices.issueInvoice')}
                  </Button>
                </Stack>
              </Stack>
            </Stack>
          </CardContent>
        </Card>
      )}

      {/* Delete draft dialog */}
      <Dialog open={deleteOpen} onClose={() => setDeleteOpen(false)}>
        <DialogTitle>{t('billing.invoices.deleteDraft')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">{t('billing.invoices.confirmDeleteDraft')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteOpen(false)}>{t('common.cancel')}</Button>
          <Button color="error" variant="contained" onClick={() => void handleDeleteDraft()}>
            {t('billing.invoices.deleteDraft')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Rectificative dialog */}
      <Dialog open={rectOpen} onClose={() => setRectOpen(false)} fullWidth maxWidth="sm">
        <Box component="form" onSubmit={(e) => void handleRectify(e)}>
          <DialogTitle>{t('billing.invoices.createRectificative')}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ pt: 1 }}>
              <Alert severity="warning">{t('billing.invoices.rectificativeHint')}</Alert>
              <FormControl fullWidth size="small">
                <InputLabel id="rect-serie">{t('billing.invoices.series')}</InputLabel>
                <Select
                  labelId="rect-serie"
                  label={t('billing.invoices.series')}
                  value={rectSerieId}
                  onChange={(e) => setRectSerieId(e.target.value)}
                >
                  {rectSeriesList.map((s) => (
                    <MenuItem key={s.id} value={s.id}>
                      {`${s.codi} · ${s.prefix}`}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <TextField
                required
                fullWidth
                size="small"
                label={t('billing.invoices.rectificativeReason')}
                value={rectReason}
                onChange={(e) => setRectReason(e.target.value)}
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setRectOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained" disabled={!rectSerieId}>
              {t('billing.invoices.createRectificative')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Container>
  )
}
