import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Checkbox,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  FormControlLabel,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from '@mui/material'
import { isAxiosError } from 'axios'
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import {
  billingApi,
  type BillingSeries,
  type BillingTax,
  type SeriesType,
  type TenantBillingConfig,
} from '../api'
import { BillingSubNav } from '../components/BillingSubNav'
import { useBillingStore } from '../store'

export function BillingSettingsView() {
  const { t } = useTranslation()
  const { config, taxes, series, certificates, loadingSettings, fetchSettings } = useBillingStore()
  const [tab, setTab] = useState(0)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  // Config form
  const [cfgForm, setCfgForm] = useState<TenantBillingConfig | null>(null)
  const [savingCfg, setSavingCfg] = useState(false)

  // Tax modal
  const [taxModalOpen, setTaxModalOpen] = useState(false)
  const [editingTax, setEditingTax] = useState<BillingTax | null>(null)
  const [taxNom, setTaxNom] = useState('')
  const [taxPct, setTaxPct] = useState('21')
  const [taxCausa, setTaxCausa] = useState('')
  const [taxDefault, setTaxDefault] = useState(false)

  // Series modal
  const [seriesModalOpen, setSeriesModalOpen] = useState(false)
  const [editingSeries, setEditingSeries] = useState<BillingSeries | null>(null)
  const [serCodi, setSerCodi] = useState('')
  const [serDesc, setSerDesc] = useState('')
  const [serTipus, setSerTipus] = useState<SeriesType>('ordinaria')
  const [serAny, setSerAny] = useState(String(new Date().getFullYear()))
  const [serPrefix, setSerPrefix] = useState(`${new Date().getFullYear()}-`)
  const [serUltim, setSerUltim] = useState('0')

  // Certificate upload
  const [certFile, setCertFile] = useState<File | null>(null)
  const [certPassword, setCertPassword] = useState('')
  const [uploadingCert, setUploadingCert] = useState(false)
  const [deactivateCertOpen, setDeactivateCertOpen] = useState(false)

  useEffect(() => {
    void fetchSettings()
  }, [fetchSettings])

  useEffect(() => {
    if (config) setCfgForm(config)
  }, [config])

  const handleSaveConfig = async (e: FormEvent) => {
    e.preventDefault()
    if (!cfgForm) return
    setSavingCfg(true)
    setFeedback(null)
    try {
      await billingApi.updateConfig({
        rao_social: cfgForm.rao_social,
        nom_comercial_fiscal: cfgForm.nom_comercial_fiscal,
        nif_cif: cfgForm.nif_cif,
        adreca: cfgForm.adreca,
        cp: cfgForm.cp,
        poblacio: cfgForm.poblacio,
        provincia: cfgForm.provincia,
        pais: cfgForm.pais,
        email_administracio: cfgForm.email_administracio,
        telefon: cfgForm.telefon,
        iban_principal: cfgForm.iban_principal?.trim() || null,
        peu_legal: cfgForm.peu_legal,
        iva_defecte: cfgForm.iva_defecte,
        dia_limit_pagament: cfgForm.dia_limit_pagament,
      })
      await fetchSettings()
      setFeedback({ severity: 'success', text: t('billing.settings.configSaved') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setSavingCfg(false)
    }
  }

  const openTaxModal = (tax?: BillingTax) => {
    setEditingTax(tax ?? null)
    setTaxNom(tax?.nom ?? '')
    setTaxPct(String(tax?.percentatge ?? 21))
    setTaxCausa(tax?.causa_exempcio ?? '')
    setTaxDefault(tax?.per_defecte ?? false)
    setTaxModalOpen(true)
  }

  const handleSaveTax = async (e: FormEvent) => {
    e.preventDefault()
    const payload = {
      nom: taxNom.trim(),
      percentatge: Number(taxPct.replace(',', '.')),
      causa_exempcio: taxCausa.trim(),
      per_defecte: taxDefault,
    }
    try {
      if (editingTax) await billingApi.updateTax(editingTax.id, payload)
      else await billingApi.createTax(payload)
      setTaxModalOpen(false)
      await fetchSettings()
      setFeedback({ severity: 'success', text: t('billing.settings.taxSaved') })
    } catch (err) {
      if (isAxiosError(err) && err.response?.data?.error?.code === 'DEFAULT_TAX_REQUIRED') {
        setFeedback({ severity: 'error', text: t('billing.settings.defaultTaxError') })
      } else {
        setFeedback({ severity: 'error', text: t('common.error') })
      }
    }
  }

  const handleTaxToggle = async (tax: BillingTax, nextActive: boolean) => {
    try {
      await billingApi.updateTaxStatus(tax.id, nextActive, !nextActive)
      await fetchSettings()
    } catch (err) {
      if (isAxiosError(err) && err.response?.data?.error?.code === 'DEFAULT_TAX_REQUIRED') {
        setFeedback({ severity: 'error', text: t('billing.settings.defaultTaxError') })
      } else {
        setFeedback({ severity: 'error', text: t('common.error') })
      }
    }
  }

  const openSeriesModal = (s?: BillingSeries) => {
    setEditingSeries(s ?? null)
    setSerCodi(s?.codi ?? '')
    setSerDesc(s?.descripcio ?? '')
    setSerTipus(s?.tipus ?? 'ordinaria')
    setSerAny(String(s?.any_fiscal ?? new Date().getFullYear()))
    setSerPrefix(s?.prefix ?? `F${new Date().getFullYear()}-`)
    setSerUltim(String(s?.ultim_numero ?? 0))
    setSeriesModalOpen(true)
  }

  const handleSaveSeries = async (e: FormEvent) => {
    e.preventDefault()
    const payload = {
      codi: serCodi.trim(),
      descripcio: serDesc.trim(),
      tipus: serTipus,
      any_fiscal: Number(serAny),
      prefix: serPrefix.trim(),
      ultim_numero: Number(serUltim),
    }
    try {
      if (editingSeries) await billingApi.updateSeries(editingSeries.id, payload)
      else await billingApi.createSeries(payload)
      setSeriesModalOpen(false)
      await fetchSettings()
      setFeedback({ severity: 'success', text: t('billing.settings.seriesSaved') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleUploadCertificate = async (e: FormEvent) => {
    e.preventDefault()
    if (!certFile) return
    setUploadingCert(true)
    setFeedback(null)
    try {
      await billingApi.uploadCertificate(certFile, certPassword)
      setCertFile(null)
      setCertPassword('')
      await fetchSettings()
      setFeedback({ severity: 'success', text: t('billing.settings.certUploaded') })
    } catch (err) {
      const code = isAxiosError(err) ? err.response?.data?.error?.code : undefined
      if (code === 'CERTIFICATE_EXPIRED') {
        setFeedback({ severity: 'error', text: t('billing.settings.certExpiredError') })
      } else if (code === 'INVALID_CERTIFICATE') {
        setFeedback({ severity: 'error', text: t('billing.settings.certInvalidError') })
      } else if (code === 'ENCRYPTION_NOT_CONFIGURED') {
        setFeedback({ severity: 'error', text: t('billing.settings.certEncryptionUnavailable') })
      } else {
        setFeedback({ severity: 'error', text: t('common.error') })
      }
    } finally {
      setUploadingCert(false)
    }
  }

  const handleDeactivateCert = async () => {
    if (!certificates?.active) return
    try {
      await billingApi.deactivateCertificate(certificates.active.id)
      setDeactivateCertOpen(false)
      await fetchSettings()
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const activeCert = certificates?.active

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('billing.settings.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('billing.settings.subtitle')}
          </Typography>
        </Box>
        <BillingSubNav />
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Tabs value={tab} onChange={(_, next: number) => setTab(next)} sx={{ mb: 2 }}>
        <Tab label={t('billing.settings.tabFiscal')} />
        <Tab label={t('billing.settings.tabTaxes')} />
        <Tab label={t('billing.settings.tabSeries')} />
        <Tab label={t('billing.settings.tabCertificates')} />
      </Tabs>

      {loadingSettings && !cfgForm ? (
        <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      ) : null}

      {tab === 0 && cfgForm && (
        <Card variant="outlined">
          <CardContent>
            <Box component="form" onSubmit={(e) => void handleSaveConfig(e)}>
              <Stack spacing={2}>
                <Alert severity={cfgForm.is_complete ? 'success' : 'warning'}>
                  {cfgForm.is_complete
                    ? t('billing.settings.configComplete')
                    : t('billing.settings.configIncomplete', {
                        fields: cfgForm.missing_fields.join(', '),
                      })}
                </Alert>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('billing.settings.raoSocial')}
                    value={cfgForm.rao_social}
                    onChange={(e) => setCfgForm({ ...cfgForm, rao_social: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.nomComercialFiscal')}
                    value={cfgForm.nom_comercial_fiscal}
                    onChange={(e) =>
                      setCfgForm({ ...cfgForm, nom_comercial_fiscal: e.target.value })
                    }
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.nifCif')}
                    value={cfgForm.nif_cif}
                    onChange={(e) => setCfgForm({ ...cfgForm, nif_cif: e.target.value })}
                  />
                </Stack>
                <TextField
                  fullWidth
                  label={t('billing.settings.address')}
                  value={cfgForm.adreca}
                  onChange={(e) => setCfgForm({ ...cfgForm, adreca: e.target.value })}
                />
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('billing.settings.cp')}
                    value={cfgForm.cp}
                    onChange={(e) => setCfgForm({ ...cfgForm, cp: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.city')}
                    value={cfgForm.poblacio}
                    onChange={(e) => setCfgForm({ ...cfgForm, poblacio: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.province')}
                    value={cfgForm.provincia}
                    onChange={(e) => setCfgForm({ ...cfgForm, provincia: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.country')}
                    value={cfgForm.pais}
                    onChange={(e) => setCfgForm({ ...cfgForm, pais: e.target.value })}
                  />
                </Stack>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('billing.settings.adminEmail')}
                    value={cfgForm.email_administracio}
                    onChange={(e) =>
                      setCfgForm({ ...cfgForm, email_administracio: e.target.value })
                    }
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.phone')}
                    value={cfgForm.telefon}
                    onChange={(e) => setCfgForm({ ...cfgForm, telefon: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('billing.settings.iban')}
                    value={cfgForm.iban_principal ?? ''}
                    onChange={(e) =>
                      setCfgForm({ ...cfgForm, iban_principal: e.target.value || null })
                    }
                  />
                </Stack>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    type="number"
                    inputProps={{ step: '0.01', min: '0', max: '100' }}
                    label={t('billing.settings.defaultVat')}
                    value={cfgForm.iva_defecte}
                    onChange={(e) =>
                      setCfgForm({ ...cfgForm, iva_defecte: Number(e.target.value) })
                    }
                  />
                  <TextField
                    fullWidth
                    type="number"
                    inputProps={{ min: '1', max: '31' }}
                    label={t('billing.settings.paymentDueDay')}
                    value={cfgForm.dia_limit_pagament}
                    onChange={(e) =>
                      setCfgForm({ ...cfgForm, dia_limit_pagament: Number(e.target.value) })
                    }
                  />
                </Stack>
                <TextField
                  fullWidth
                  multiline
                  minRows={2}
                  label={t('billing.settings.legalFooter')}
                  value={cfgForm.peu_legal}
                  onChange={(e) => setCfgForm({ ...cfgForm, peu_legal: e.target.value })}
                />
                <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
                  <Button type="submit" variant="contained" disabled={savingCfg}>
                    {t('common.save')}
                  </Button>
                </Box>
              </Stack>
            </Box>
          </CardContent>
        </Card>
      )}

      {tab === 1 && (
        <Paper variant="outlined">
          <Stack direction="row" justifyContent="flex-end" sx={{ p: 2 }}>
            <Button variant="contained" size="small" onClick={() => openTaxModal()}>
              + {t('billing.settings.newTax')}
            </Button>
          </Stack>
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('billing.settings.taxName')}</TableCell>
                  <TableCell align="right">{t('billing.settings.taxPct')}</TableCell>
                  <TableCell>{t('billing.settings.exemptionReason')}</TableCell>
                  <TableCell>{t('billing.settings.isDefault')}</TableCell>
                  <TableCell>{t('common.status')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {taxes.map((tax) => (
                  <TableRow key={tax.id}>
                    <TableCell>
                      <strong>{tax.nom}</strong>
                    </TableCell>
                    <TableCell align="right">{tax.percentatge.toFixed(2)} %</TableCell>
                    <TableCell>{tax.causa_exempcio || '—'}</TableCell>
                    <TableCell>
                      {tax.per_defecte ? (
                        <Chip size="small" color="info" label={t('billing.settings.isDefault')} />
                      ) : (
                        '—'
                      )}
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={tax.actiu ? 'success' : 'default'}
                        label={tax.actiu ? t('common.active') : t('common.inactive')}
                      />
                    </TableCell>
                    <TableCell align="right">
                      <Stack direction="row" spacing={1} justifyContent="flex-end">
                        <Button size="small" onClick={() => openTaxModal(tax)}>
                          {t('common.edit')}
                        </Button>
                        <Button
                          size="small"
                          color={tax.actiu ? 'error' : 'primary'}
                          onClick={() => void handleTaxToggle(tax, !tax.actiu)}
                        >
                          {tax.actiu ? t('articles.deactivate') : t('articles.reactivate')}
                        </Button>
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </Paper>
      )}

      {tab === 2 && (
        <Paper variant="outlined">
          <Stack
            direction="row"
            justifyContent="space-between"
            alignItems="center"
            sx={{ p: 2 }}
            spacing={2}
          >
            <Alert severity="info" sx={{ py: 0 }}>
              {t('billing.settings.seriesInUse')}
            </Alert>
            <Button variant="contained" size="small" onClick={() => openSeriesModal()}>
              + {t('billing.settings.newSeries')}
            </Button>
          </Stack>
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('billing.settings.seriesCode')}</TableCell>
                  <TableCell>{t('billing.settings.seriesDesc')}</TableCell>
                  <TableCell>{t('billing.settings.seriesType')}</TableCell>
                  <TableCell>{t('billing.settings.fiscalYear')}</TableCell>
                  <TableCell>{t('billing.settings.prefix')}</TableCell>
                  <TableCell>{t('billing.settings.lastNumber')}</TableCell>
                  <TableCell>{t('billing.settings.nextNumber')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {series.map((s) => (
                  <TableRow key={s.id}>
                    <TableCell sx={{ fontFamily: 'monospace' }}>{s.codi}</TableCell>
                    <TableCell>{s.descripcio || '—'}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={s.tipus === 'ordinaria' ? 'info' : 'warning'}
                        label={t(`billing.settings.${s.tipus}`)}
                      />
                    </TableCell>
                    <TableCell>{s.any_fiscal}</TableCell>
                    <TableCell sx={{ fontFamily: 'monospace' }}>{s.prefix}</TableCell>
                    <TableCell sx={{ fontFamily: 'monospace' }}>
                      {String(s.ultim_numero).padStart(5, '0')}
                    </TableCell>
                    <TableCell sx={{ fontFamily: 'monospace', fontWeight: 700 }}>
                      {s.next_number_preview}
                    </TableCell>
                    <TableCell align="right">
                      <Button size="small" onClick={() => openSeriesModal(s)}>
                        {t('common.edit')}
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </Paper>
      )}

      {tab === 3 && (
        <Stack spacing={2}>
          <Alert severity="info">{t('billing.settings.certSecurityNote')}</Alert>
          <Card variant="outlined">
            <CardContent>
              {activeCert ? (
                <Stack spacing={1.5}>
                  <Stack direction="row" justifyContent="space-between" alignItems="center">
                    <Typography variant="h6" fontWeight={700}>
                      {activeCert.subject}
                    </Typography>
                    <Chip
                      size="small"
                      color={
                        activeCert.expiry_status === 'vigent'
                          ? 'success'
                          : activeCert.expiry_status === 'proper_a_caducar'
                            ? 'warning'
                            : 'error'
                      }
                      label={
                        activeCert.expiry_status === 'proper_a_caducar'
                          ? t('billing.settings.certExpiringSoon', {
                              days: activeCert.days_until_expiry,
                            })
                          : activeCert.expiry_status === 'vigent'
                            ? t('billing.settings.certValid')
                            : t('billing.settings.certExpired')
                      }
                    />
                  </Stack>
                  <Stack direction={{ xs: 'column', sm: 'row' }} spacing={3}>
                    <Typography variant="body2">
                      <strong>{t('billing.settings.certNif')}:</strong> {activeCert.nif || '—'}
                    </Typography>
                    <Typography variant="body2">
                      <strong>{t('billing.settings.certIssuer')}:</strong> {activeCert.issuer}
                    </Typography>
                    <Typography variant="body2" sx={{ fontFamily: 'monospace' }}>
                      <strong>{t('billing.settings.certSerial')}:</strong>{' '}
                      {activeCert.serial_number}
                    </Typography>
                  </Stack>
                  <Typography variant="caption" sx={{ fontFamily: 'monospace' }}>
                    {`${t('billing.settings.certFingerprint')}: ${activeCert.sha256_fingerprint}`}
                  </Typography>
                  <Stack direction="row" spacing={3}>
                    <Typography variant="body2">
                      <strong>{t('billing.settings.certValidFrom')}:</strong>{' '}
                      {new Date(activeCert.valid_from).toLocaleDateString()}
                    </Typography>
                    <Typography variant="body2">
                      <strong>{t('billing.settings.certValidUntil')}:</strong>{' '}
                      {new Date(activeCert.valid_until).toLocaleDateString()}
                    </Typography>
                  </Stack>
                  <Box>
                    <Button
                      color="error"
                      variant="outlined"
                      size="small"
                      onClick={() => setDeactivateCertOpen(true)}
                    >
                      {t('billing.settings.certDeactivate')}
                    </Button>
                  </Box>
                </Stack>
              ) : (
                <Typography color="text.secondary">{t('billing.settings.certEmpty')}</Typography>
              )}
            </CardContent>
          </Card>

          <Card variant="outlined">
            <CardContent>
              <Typography variant="subtitle1" fontWeight={700} sx={{ mb: 1.5 }}>
                {t('billing.settings.certUploadTitle')}
              </Typography>
              <Box component="form" onSubmit={(e) => void handleUploadCertificate(e)}>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} alignItems="center">
                  <Button variant="outlined" component="label">
                    {certFile ? certFile.name : t('billing.settings.certFile')}
                    <input
                      type="file"
                      hidden
                      accept=".p12,.pfx"
                      onChange={(e) => setCertFile(e.target.files?.[0] ?? null)}
                    />
                  </Button>
                  <TextField
                    type="password"
                    size="small"
                    required
                    label={t('billing.settings.certPassword')}
                    value={certPassword}
                    onChange={(e) => setCertPassword(e.target.value)}
                  />
                  <Button type="submit" variant="contained" disabled={!certFile || uploadingCert}>
                    {t('billing.settings.certUploadBtn')}
                  </Button>
                </Stack>
              </Box>
            </CardContent>
          </Card>

          {(certificates?.history?.length ?? 0) > 0 && (
            <Paper variant="outlined">
              <Typography variant="subtitle2" fontWeight={700} sx={{ p: 2, pb: 1 }}>
                {t('billing.settings.certHistory')}
              </Typography>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>{t('billing.settings.certSubject')}</TableCell>
                      <TableCell>{t('billing.settings.certIssuer')}</TableCell>
                      <TableCell>{t('billing.settings.certValidUntil')}</TableCell>
                      <TableCell>{t('common.status')}</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {certificates?.history.map((c) => (
                      <TableRow key={c.id}>
                        <TableCell>{c.subject}</TableCell>
                        <TableCell>{c.issuer}</TableCell>
                        <TableCell>{new Date(c.valid_until).toLocaleDateString()}</TableCell>
                        <TableCell>
                          <Chip size="small" label={t('common.inactive')} />
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            </Paper>
          )}
        </Stack>
      )}

      {/* Tax modal */}
      <Dialog open={taxModalOpen} onClose={() => setTaxModalOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={(e) => void handleSaveTax(e)}>
          <DialogTitle>
            {editingTax ? t('billing.settings.editTax') : t('billing.settings.newTax')}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ pt: 1 }}>
              <TextField
                required
                label={t('billing.settings.taxName')}
                value={taxNom}
                onChange={(e) => setTaxNom(e.target.value)}
              />
              <TextField
                required
                type="number"
                inputProps={{ step: '0.01', min: '0', max: '100' }}
                label={t('billing.settings.taxPct')}
                value={taxPct}
                onChange={(e) => setTaxPct(e.target.value)}
              />
              <TextField
                label={t('billing.settings.exemptionReason')}
                value={taxCausa}
                onChange={(e) => setTaxCausa(e.target.value)}
              />
              <FormControlLabel
                control={
                  <Checkbox
                    checked={taxDefault}
                    onChange={(e) => setTaxDefault(e.target.checked)}
                  />
                }
                label={t('billing.settings.isDefault')}
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setTaxModalOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained">
              {t('common.save')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      {/* Series modal */}
      <Dialog
        open={seriesModalOpen}
        onClose={() => setSeriesModalOpen(false)}
        fullWidth
        maxWidth="xs"
      >
        <Box component="form" onSubmit={(e) => void handleSaveSeries(e)}>
          <DialogTitle>
            {editingSeries ? t('billing.settings.editSeries') : t('billing.settings.newSeries')}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ pt: 1 }}>
              <TextField
                required
                label={t('billing.settings.seriesCode')}
                value={serCodi}
                onChange={(e) => setSerCodi(e.target.value)}
              />
              <TextField
                label={t('billing.settings.seriesDesc')}
                value={serDesc}
                onChange={(e) => setSerDesc(e.target.value)}
              />
              <FormControl fullWidth disabled={Boolean(editingSeries?.has_issued_invoices)}>
                <InputLabel id="ser-tipus-label">{t('billing.settings.seriesType')}</InputLabel>
                <Select
                  labelId="ser-tipus-label"
                  label={t('billing.settings.seriesType')}
                  value={serTipus}
                  onChange={(e) => setSerTipus(e.target.value as SeriesType)}
                >
                  <MenuItem value="ordinaria">{t('billing.settings.ordinaria')}</MenuItem>
                  <MenuItem value="rectificativa">{t('billing.settings.rectificativa')}</MenuItem>
                </Select>
              </FormControl>
              <TextField
                required
                type="number"
                disabled={Boolean(editingSeries?.has_issued_invoices)}
                label={t('billing.settings.fiscalYear')}
                value={serAny}
                onChange={(e) => setSerAny(e.target.value)}
              />
              <TextField
                required
                disabled={Boolean(editingSeries?.has_issued_invoices)}
                label={t('billing.settings.prefix')}
                value={serPrefix}
                onChange={(e) => setSerPrefix(e.target.value)}
              />
              <TextField
                type="number"
                disabled={Boolean(editingSeries?.has_issued_invoices)}
                inputProps={{ min: '0' }}
                label={t('billing.settings.lastNumber')}
                value={serUltim}
                onChange={(e) => setSerUltim(e.target.value)}
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setSeriesModalOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained">
              {t('common.save')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      {/* Deactivate certificate modal */}
      <Dialog open={deactivateCertOpen} onClose={() => setDeactivateCertOpen(false)}>
        <DialogTitle>{t('billing.settings.certDeactivate')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">{t('billing.settings.certDeactivateConfirm')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivateCertOpen(false)}>{t('common.cancel')}</Button>
          <Button color="error" variant="contained" onClick={() => void handleDeactivateCert()}>
            {t('billing.settings.certDeactivate')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
