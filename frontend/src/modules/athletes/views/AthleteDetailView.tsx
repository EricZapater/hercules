import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Divider,
  FormControl,
  InputLabel,
  MenuItem,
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
import { type FormEvent, useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { authApi } from '../../auth/api'
import { articlesApi, type Article } from '../../articles/api'
import { useAuthStore } from '../../auth/store'
import { tenantsApi, type TenantCoach } from '../../tenants/api'
import {
  athletesApi,
  type AthleteBilling,
  type AthleteDetail,
  type AthleteFiscalData,
  type AthleteStatusHistoryItem,
  type DeactivationReason,
  type FiscalIdType,
  type Language,
  type PaymentMethod,
} from '../api'
import { DeactivateAthleteDialog } from './DeactivateAthleteDialog'

const FISCAL_ID_TYPES: FiscalIdType[] = ['NIF', 'NIE', 'CIF', 'Passaport', 'Altre']
const PAYMENT_METHODS: PaymentMethod[] = ['transferencia', 'sepa', 'targeta', 'efectiu']

function emptyFiscal(): AthleteFiscalData {
  return {
    nom_fiscal: '',
    tipus_id_fiscal: 'NIF',
    nif_cif: '',
    adreca: '',
    cp: '',
    poblacio: '',
    provincia: '',
    pais: 'ES',
    telefon: '',
  }
}

function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

export function AthleteDetailView() {
  const { t } = useTranslation()
  const { athleteId = '' } = useParams<{ athleteId: string }>()
  const user = useAuthStore((s) => s.user)
  const isTenantAdmin = user?.role === 'coach' && user.is_tenant_admin

  const [tab, setTab] = useState(0)
  const [athlete, setAthlete] = useState<AthleteDetail | null>(null)
  const [history, setHistory] = useState<AthleteStatusHistoryItem[]>([])
  const [billing, setBilling] = useState<AthleteBilling | null>(null)
  const [coaches, setCoaches] = useState<TenantCoach[]>([])
  const [quotaArticles, setQuotaArticles] = useState<Article[]>([])
  const [articleQuotaId, setArticleQuotaId] = useState<string>('')
  const [loading, setLoading] = useState(true)
  const [notFound, setNotFound] = useState(false)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  // Personal form
  const [nom, setNom] = useState('')
  const [cognoms, setCognoms] = useState('')
  const [dataNaixement, setDataNaixement] = useState('')
  const [idioma, setIdioma] = useState<Language>('ca')
  const [notesEntrenador, setNotesEntrenador] = useState('')
  const [savingPersonal, setSavingPersonal] = useState(false)

  // Reassign form
  const [newCoachId, setNewCoachId] = useState('')
  const [reassignNotes, setReassignNotes] = useState('')
  const [reassigning, setReassigning] = useState(false)

  // Billing form
  const [fiscal, setFiscal] = useState<AthleteFiscalData>(emptyFiscal())
  const [formaPagament, setFormaPagament] = useState<PaymentMethod>('transferencia')
  const [iban, setIban] = useState('')
  const [pausatFacturacio, setPausatFacturacio] = useState(false)
  const [savingBilling, setSavingBilling] = useState(false)

  // Deactivation modal
  const [deactivateOpen, setDeactivateOpen] = useState(false)
  const [submittingStatus, setSubmittingStatus] = useState(false)

  const syncPersonalForm = (a: AthleteDetail) => {
    setNom(a.nom)
    setCognoms(a.cognoms)
    setDataNaixement(a.data_naixement ?? '')
    setIdioma(a.idioma)
    setNotesEntrenador(a.notes_entrenador)
    setNewCoachId(a.coach_id)
  }

  const syncBillingForm = (b: AthleteBilling) => {
    setBilling(b)
    setFiscal(b.fiscal)
    setFormaPagament(b.forma_pagament)
    setIban(b.iban ?? '')
    setArticleQuotaId(b.article_quota_id ?? '')
    setPausatFacturacio(b.pausat_facturacio)
  }

  const loadData = useCallback(async () => {
    if (!athleteId) return
    setLoading(true)
    setNotFound(false)
    try {
      const [det, hist] = await Promise.all([
        athletesApi.getAthlete(athleteId),
        athletesApi.listStatusHistory(athleteId),
      ])
      setAthlete(det)
      syncPersonalForm(det)
      setHistory(hist.items)

      if (isTenantAdmin) {
        const [bill, coachRes] = await Promise.all([
          athletesApi.getAthleteBilling(athleteId),
          tenantsApi.listCoaches({ actiu: true, page: 1, page_size: 50 }),
        ])
        syncBillingForm(bill)
        setCoaches(coachRes.items)
        try {
          const arts = await articlesApi.list({
            categoria: 'quota_recurrent',
            page: 1,
            page_size: 50,
          })
          setQuotaArticles(arts.items)
        } catch {
          setQuotaArticles([])
        }
      }
    } catch {
      setNotFound(true)
    } finally {
      setLoading(false)
    }
  }, [athleteId, isTenantAdmin])

  useEffect(() => {
    void loadData()
  }, [loadData])

  const handleSavePersonal = async (e: FormEvent) => {
    e.preventDefault()
    if (!athlete) return
    setSavingPersonal(true)
    setFeedback(null)
    try {
      const updated = await athletesApi.updateAthlete(athlete.id, {
        nom: nom.trim(),
        cognoms: cognoms.trim(),
        data_naixement: dataNaixement.trim() || null,
        idioma,
        notes_entrenador: notesEntrenador.trim(),
      })
      setAthlete(updated)
      syncPersonalForm(updated)
      setFeedback({ severity: 'success', text: t('athletes.detail.personalSaved') })
    } catch {
      setFeedback({ severity: 'error', text: t('athletes.create.validationError') })
    } finally {
      setSavingPersonal(false)
    }
  }

  const handleReassignCoach = async (e: FormEvent) => {
    e.preventDefault()
    if (!athlete || !newCoachId) return
    setReassigning(true)
    setFeedback(null)
    try {
      const updated = await athletesApi.reassignCoach(athlete.id, {
        new_coach_id: newCoachId,
        observacions: reassignNotes.trim(),
      })
      setAthlete(updated)
      syncPersonalForm(updated)
      setReassignNotes('')
      const hist = await athletesApi.listStatusHistory(athlete.id)
      setHistory(hist.items)
      setFeedback({ severity: 'success', text: t('athletes.detail.reassignSaved') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setReassigning(false)
    }
  }

  const handleSendReset = async () => {
    if (!athlete) return
    setFeedback(null)
    try {
      await authApi.assistedPasswordReset(athlete.user_id)
      setFeedback({
        severity: 'success',
        text: t('athletes.list.resetSent', { email: athlete.email }),
      })
    } catch {
      setFeedback({ severity: 'error', text: t('athletes.list.resetError') })
    }
  }

  const handleConfirmDeactivate = async (motiu: DeactivationReason, observacions: string) => {
    if (!athlete) return
    setSubmittingStatus(true)
    setFeedback(null)
    try {
      const updated = await athletesApi.updateAthleteStatus(athlete.id, {
        actiu: false,
        confirm: true,
        motiu,
        observacions,
      })
      setAthlete(updated)
      setDeactivateOpen(false)
      const hist = await athletesApi.listStatusHistory(athlete.id)
      setHistory(hist.items)
      setFeedback({ severity: 'success', text: t('athletes.list.statusUpdated') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setSubmittingStatus(false)
    }
  }

  const handleReactivate = async () => {
    if (!athlete) return
    setFeedback(null)
    try {
      const updated = await athletesApi.updateAthleteStatus(athlete.id, { actiu: true })
      setAthlete(updated)
      const hist = await athletesApi.listStatusHistory(athlete.id)
      setHistory(hist.items)
      setFeedback({ severity: 'success', text: t('athletes.list.statusUpdated') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleSaveBilling = async (e: FormEvent) => {
    e.preventDefault()
    if (!athlete) return
    setSavingBilling(true)
    setFeedback(null)
    try {
      const updated = await athletesApi.updateAthleteBilling(athlete.id, {
        fiscal,
        forma_pagament: formaPagament,
        iban: iban.trim() || null,
        article_quota_id: articleQuotaId || null,
        pausat_facturacio: pausatFacturacio,
      })
      syncBillingForm(updated)
      setFeedback({ severity: 'success', text: t('athletes.detail.billingSaved') })
    } catch {
      setFeedback({ severity: 'error', text: t('athletes.detail.billingInvalid') })
    } finally {
      setSavingBilling(false)
    }
  }

  if (loading) {
    return (
      <Container maxWidth="lg" sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Container>
    )
  }

  if (notFound || !athlete) {
    return (
      <Container maxWidth="md" sx={{ py: 4 }}>
        <Button component={RouterLink} to="/athletes" size="small" sx={{ mb: 2 }}>
          ‹ {t('athletes.detail.backToList')}
        </Button>
        <Alert severity="error">{t('athletes.detail.notFound')}</Alert>
      </Container>
    )
  }

  const fullName = `${athlete.nom} ${athlete.cognoms}`.trim()

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Button component={RouterLink} to="/athletes" size="small" sx={{ mb: 2 }}>
        ‹ {t('athletes.detail.backToList')}
      </Button>

      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2 }}
      >
        <Box>
          <Stack direction="row" spacing={1.5} alignItems="center">
            <Typography variant="h4" fontWeight={700}>
              {fullName}
            </Typography>
            <Chip
              size="small"
              color={athlete.actiu ? 'success' : 'default'}
              label={athlete.actiu ? t('common.active') : t('common.inactive')}
            />
          </Stack>
          <Typography variant="body2" color="text.secondary">
            {`${athlete.email} · ${t('athletes.detail.assignedCoach')}: ${athlete.coach_nom}`}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1}>
          {athlete.actiu ? (
            <>
              <Button variant="outlined" size="small" onClick={() => void handleSendReset()}>
                {t('athletes.detail.sendReset')}
              </Button>
              <Button
                variant="outlined"
                color="error"
                size="small"
                onClick={() => setDeactivateOpen(true)}
              >
                {t('athletes.detail.deactivate')}
              </Button>
            </>
          ) : (
            <Button variant="outlined" size="small" onClick={() => void handleReactivate()}>
              {t('athletes.detail.reactivate')}
            </Button>
          )}
        </Stack>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Tabs value={tab} onChange={(_, next: number) => setTab(next)} sx={{ mb: 2 }}>
        <Tab label={t('athletes.detail.tabPersonal')} />
        <Tab label={t('athletes.detail.tabHistory')} />
        {isTenantAdmin && <Tab label={t('athletes.detail.tabBilling')} />}
      </Tabs>

      {tab === 0 && (
        <Card variant="outlined">
          <CardContent>
            <Box component="form" onSubmit={(e) => void handleSavePersonal(e)}>
              <Typography variant="h6" fontWeight={600}>
                {t('athletes.detail.personalTitle')}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                {t('athletes.detail.personalDesc')}
              </Typography>

              <Stack spacing={2}>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    required
                    label={t('athletes.create.firstName')}
                    value={nom}
                    onChange={(e) => setNom(e.target.value)}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.create.lastName')}
                    value={cognoms}
                    onChange={(e) => setCognoms(e.target.value)}
                  />
                </Stack>

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    disabled
                    label={t('athletes.detail.emailReadonly')}
                    value={athlete.email}
                  />
                  <TextField
                    fullWidth
                    type="date"
                    label={t('athletes.create.birthDate')}
                    value={dataNaixement}
                    onChange={(e) => setDataNaixement(e.target.value)}
                    InputLabelProps={{ shrink: true }}
                  />
                  <FormControl fullWidth>
                    <InputLabel id="detail-lang-label">{t('athletes.create.language')}</InputLabel>
                    <Select
                      labelId="detail-lang-label"
                      label={t('athletes.create.language')}
                      value={idioma}
                      onChange={(e) => setIdioma(e.target.value as Language)}
                    >
                      <MenuItem value="ca">{t('athletes.languages.ca')}</MenuItem>
                      <MenuItem value="es">{t('athletes.languages.es')}</MenuItem>
                      <MenuItem value="en">{t('athletes.languages.en')}</MenuItem>
                    </Select>
                  </FormControl>
                </Stack>

                <Box>
                  <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: 1 }}>
                    <Typography variant="body2" fontWeight={600}>
                      {t('athletes.create.coachNotes')}
                    </Typography>
                    <Chip
                      size="small"
                      color="warning"
                      label={t('athletes.detail.privateCoachNote')}
                    />
                  </Stack>
                  <TextField
                    fullWidth
                    multiline
                    minRows={3}
                    value={notesEntrenador}
                    onChange={(e) => setNotesEntrenador(e.target.value)}
                  />
                </Box>

                <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
                  <Button type="submit" variant="contained" disabled={savingPersonal}>
                    {t('athletes.detail.savePersonal')}
                  </Button>
                </Box>
              </Stack>
            </Box>

            {isTenantAdmin && (
              <>
                <Divider sx={{ my: 3 }} />
                <Box component="form" onSubmit={(e) => void handleReassignCoach(e)}>
                  <Typography variant="h6" fontWeight={600}>
                    {t('athletes.detail.reassignTitle')}
                  </Typography>
                  <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                    {t('athletes.detail.reassignDesc')}
                  </Typography>
                  <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                    <FormControl fullWidth>
                      <InputLabel id="reassign-coach-label">
                        {t('athletes.detail.newCoach')}
                      </InputLabel>
                      <Select
                        labelId="reassign-coach-label"
                        label={t('athletes.detail.newCoach')}
                        value={newCoachId}
                        onChange={(e) => setNewCoachId(e.target.value)}
                      >
                        {coaches.map((c) => (
                          <MenuItem key={c.id} value={c.id}>
                            {`${c.nom} ${c.cognoms}`.trim()}
                          </MenuItem>
                        ))}
                      </Select>
                    </FormControl>
                    <TextField
                      fullWidth
                      label={t('athletes.detail.observations')}
                      value={reassignNotes}
                      onChange={(e) => setReassignNotes(e.target.value)}
                      inputProps={{ maxLength: 500 }}
                    />
                  </Stack>
                  <Box sx={{ display: 'flex', justifyContent: 'flex-end', mt: 2 }}>
                    <Button type="submit" variant="outlined" disabled={reassigning}>
                      {t('athletes.detail.reassignSubmit')}
                    </Button>
                  </Box>
                </Box>
              </>
            )}
          </CardContent>
        </Card>
      )}

      {tab === 1 && (
        <Card variant="outlined">
          <CardContent>
            <Typography variant="h6" fontWeight={600}>
              {t('athletes.detail.historyTitle')}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
              {t('athletes.detail.historyDesc')}
            </Typography>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('athletes.detail.colDate')}</TableCell>
                    <TableCell>{t('athletes.detail.colAction')}</TableCell>
                    <TableCell>{t('athletes.detail.colReason')}</TableCell>
                    <TableCell>{t('athletes.detail.colObservations')}</TableCell>
                    <TableCell>{t('athletes.detail.colChangedBy')}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {history.length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={5} align="center" sx={{ py: 4 }}>
                        <Typography variant="body2" color="text.secondary">
                          {t('athletes.detail.historyEmpty')}
                        </Typography>
                      </TableCell>
                    </TableRow>
                  ) : (
                    history.map((h) => (
                      <TableRow key={h.id}>
                        <TableCell>{formatDateTime(h.created_at)}</TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            variant="outlined"
                            color={
                              h.accio === 'activated'
                                ? 'success'
                                : h.accio === 'deactivated'
                                  ? 'default'
                                  : 'info'
                            }
                            label={t(`athletes.historyActions.${h.accio}`)}
                          />
                        </TableCell>
                        <TableCell>
                          {h.motiu ? (
                            <Chip
                              size="small"
                              color="warning"
                              variant="outlined"
                              label={t(`athletes.reasons.${h.motiu}`)}
                            />
                          ) : (
                            '—'
                          )}
                        </TableCell>
                        <TableCell>{h.observacions || '—'}</TableCell>
                        <TableCell>{h.changed_by_nom}</TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          </CardContent>
        </Card>
      )}

      {tab === 2 && isTenantAdmin && (
        <Card variant="outlined">
          <CardContent>
            <Box component="form" onSubmit={(e) => void handleSaveBilling(e)}>
              <Typography variant="h6" fontWeight={600}>
                {t('athletes.detail.billingTitle')}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                {t('athletes.detail.billingDesc')}
              </Typography>

              <Stack spacing={2}>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.nomFiscal')}
                    value={fiscal.nom_fiscal}
                    onChange={(e) => setFiscal({ ...fiscal, nom_fiscal: e.target.value })}
                  />
                  <FormControl fullWidth>
                    <InputLabel id="admin-fiscal-id-type-label">
                      {t('athletes.fiscal.idType')}
                    </InputLabel>
                    <Select
                      labelId="admin-fiscal-id-type-label"
                      label={t('athletes.fiscal.idType')}
                      value={fiscal.tipus_id_fiscal}
                      onChange={(e) =>
                        setFiscal({ ...fiscal, tipus_id_fiscal: e.target.value as FiscalIdType })
                      }
                    >
                      {FISCAL_ID_TYPES.map((ft) => (
                        <MenuItem key={ft} value={ft}>
                          {ft}
                        </MenuItem>
                      ))}
                    </Select>
                  </FormControl>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.nifCif')}
                    value={fiscal.nif_cif}
                    onChange={(e) => setFiscal({ ...fiscal, nif_cif: e.target.value })}
                  />
                </Stack>

                <TextField
                  fullWidth
                  label={t('athletes.fiscal.address')}
                  value={fiscal.adreca}
                  onChange={(e) => setFiscal({ ...fiscal, adreca: e.target.value })}
                />

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.cp')}
                    value={fiscal.cp}
                    onChange={(e) => setFiscal({ ...fiscal, cp: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.city')}
                    value={fiscal.poblacio}
                    onChange={(e) => setFiscal({ ...fiscal, poblacio: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.province')}
                    value={fiscal.provincia}
                    onChange={(e) => setFiscal({ ...fiscal, provincia: e.target.value })}
                  />
                </Stack>

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.country')}
                    value={fiscal.pais}
                    onChange={(e) => setFiscal({ ...fiscal, pais: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.phone')}
                    value={fiscal.telefon}
                    onChange={(e) => setFiscal({ ...fiscal, telefon: e.target.value })}
                  />
                </Stack>

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <FormControl fullWidth>
                    <InputLabel id="admin-payment-method-label">
                      {t('athletes.detail.paymentMethod')}
                    </InputLabel>
                    <Select
                      labelId="admin-payment-method-label"
                      label={t('athletes.detail.paymentMethod')}
                      value={formaPagament}
                      onChange={(e) => setFormaPagament(e.target.value as PaymentMethod)}
                    >
                      {PAYMENT_METHODS.map((pm) => (
                        <MenuItem key={pm} value={pm}>
                          {t(`athletes.paymentMethods.${pm}`)}
                        </MenuItem>
                      ))}
                    </Select>
                  </FormControl>
                  <TextField
                    fullWidth
                    label={t('athletes.detail.iban')}
                    value={iban}
                    onChange={(e) => setIban(e.target.value)}
                  />
                  <FormControl fullWidth>
                    <InputLabel id="admin-quota-article-label">
                      {t('athletes.detail.quotaLabel')}
                    </InputLabel>
                    <Select
                      labelId="admin-quota-article-label"
                      label={t('athletes.detail.quotaLabel')}
                      value={articleQuotaId}
                      onChange={(e) => setArticleQuotaId(e.target.value)}
                    >
                      <MenuItem value="">{t('athletes.detail.noQuota')}</MenuItem>
                      {quotaArticles
                        .filter((a) => a.actiu || a.id === articleQuotaId)
                        .map((a) => (
                          <MenuItem key={a.id} value={a.id} disabled={!a.actiu}>
                            {`${a.codi ? `${a.codi} · ` : ''}${a.nom} (${a.preu_pvp.toFixed(2)} €)${a.actiu ? '' : ` ${t('athletes.detail.inactiveQuota')}`}`}
                          </MenuItem>
                        ))}
                    </Select>
                  </FormControl>
                </Stack>

                <Alert
                  severity={pausatFacturacio ? 'warning' : 'info'}
                  action={
                    <Button
                      color="inherit"
                      size="small"
                      onClick={() => setPausatFacturacio(!pausatFacturacio)}
                    >
                      {pausatFacturacio
                        ? t('athletes.detail.resumeBilling')
                        : t('athletes.detail.pauseBilling')}
                    </Button>
                  }
                >
                  {pausatFacturacio ? (
                    <>
                      <strong>{t('athletes.detail.billingPaused')}</strong>
                      {billing?.pausat_facturacio_by_nom && billing?.pausat_facturacio_at
                        ? ` — ${t('athletes.detail.pausedBy', {
                            name: billing.pausat_facturacio_by_nom,
                            date: formatDateTime(billing.pausat_facturacio_at),
                          })}`
                        : ''}
                    </>
                  ) : (
                    t('athletes.list.billingNormal')
                  )}
                </Alert>

                <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
                  <Button type="submit" variant="contained" disabled={savingBilling}>
                    {t('athletes.detail.saveBilling')}
                  </Button>
                </Box>
              </Stack>
            </Box>
          </CardContent>
        </Card>
      )}

      <DeactivateAthleteDialog
        open={deactivateOpen}
        athleteName={fullName}
        submitting={submittingStatus}
        onClose={() => setDeactivateOpen(false)}
        onConfirm={handleConfirmDeactivate}
      />
    </Container>
  )
}
