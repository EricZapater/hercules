import {
  Alert,
  Box,
  Button,
  Checkbox,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  FormControlLabel,
  Grid,
  MenuItem,
  Paper,
  Select,
  Snackbar,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TablePagination,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { useAuthStore } from '../../auth/store'
import {
  formsApi,
  type FormResponseDetail,
  type FormResponseStatus,
  type FormResponseSummary,
} from '../api'
import { useFormsStore } from '../store'

const STATUS_COLORS: Record<FormResponseStatus, 'warning' | 'info' | 'success' | 'default'> = {
  pendent: 'warning',
  contactat: 'info',
  acceptat: 'success',
  descartat: 'default',
}

function generateTempPassword(): string {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789!@#'
  let out = ''
  for (let i = 0; i < 12; i++) {
    out += chars[Math.floor(Math.random() * chars.length)]
  }
  return out
}

function formatAnswerDisplay(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'boolean') return value ? 'Sí' : 'No'
  if (Array.isArray(value)) return value.join(', ')
  return String(value)
}

export function FormResponsesView() {
  const { formId } = useParams<{ formId: string }>()
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const isTenantAdmin = Boolean(user?.is_tenant_admin)

  const {
    currentForm,
    coaches,
    responses,
    responsesTotal,
    responsesPage,
    responsesPageSize,
    responsesSearch,
    responsesEstat,
    responsesCoachId,
    responsesLoading,
    responsesError,
    fetchFormDetail,
    fetchCoaches,
    fetchResponses,
    setResponsesSearch,
    setResponsesEstat,
    setResponsesCoachId,
    setResponsesPage,
    setResponsesPageSize,
  } = useFormsStore()

  const [detail, setDetail] = useState<FormResponseDetail | null>(null)
  const [editEstat, setEditEstat] = useState<FormResponseStatus>('pendent')
  const [editCoachId, setEditCoachId] = useState<string>('')
  const [editNotes, setEditNotes] = useState('')
  const [savingDetail, setSavingDetail] = useState(false)

  const [athTarget, setAthTarget] = useState<FormResponseSummary | null>(null)
  const [athNom, setAthNom] = useState('')
  const [athCognoms, setAthCognoms] = useState('')
  const [athEmail, setAthEmail] = useState('')
  const [athPassword, setAthPassword] = useState('')
  const [athCoachId, setAthCoachId] = useState('')
  const [athIdioma, setAthIdioma] = useState<'ca' | 'es' | 'en'>('ca')
  const [athBirthDate, setAthBirthDate] = useState('')
  const [athNotes, setAthNotes] = useState('')
  const [athSendWelcome, setAthSendWelcome] = useState(true)
  const [creatingAthlete, setCreatingAthlete] = useState(false)
  const [athError, setAthError] = useState<string | null>(null)

  const [actionError, setActionError] = useState<string | null>(null)
  const [snack, setSnack] = useState<string | null>(null)

  useEffect(() => {
    if (!formId) return
    void fetchFormDetail(formId)
    void fetchCoaches()
  }, [formId, fetchFormDetail, fetchCoaches])

  useEffect(() => {
    if (!formId) return
    void fetchResponses(formId)
  }, [
    formId,
    fetchResponses,
    responsesSearch,
    responsesEstat,
    responsesCoachId,
    responsesPage,
    responsesPageSize,
  ])

  const openDetail = async (row: FormResponseSummary) => {
    if (!formId) return
    setActionError(null)
    try {
      const full = await formsApi.getResponse(formId, row.id)
      setDetail(full)
      setEditEstat(full.estat)
      setEditCoachId(full.assigned_coach_id ?? '')
      setEditNotes(full.notes_internes)
    } catch (err) {
      setActionError(extractApiError(err).message)
    }
  }

  const handleSaveDetail = async () => {
    if (!formId || !detail) return
    setSavingDetail(true)
    setActionError(null)
    try {
      const updated = await formsApi.updateResponse(formId, detail.id, {
        estat: editEstat,
        assigned_coach_id: editCoachId === '' ? null : editCoachId,
        notes_internes: editNotes,
      })
      setDetail(updated)
      await fetchResponses(formId)
      setSnack(t('forms.responses.updated'))
    } catch (err) {
      setActionError(extractApiError(err).message)
    } finally {
      setSavingDetail(false)
    }
  }

  const openCreateAthlete = (row: FormResponseSummary) => {
    setAthTarget(row)
    setAthNom(row.nom)
    setAthCognoms(row.cognoms)
    setAthEmail(row.email)
    setAthPassword(generateTempPassword())
    setAthCoachId(row.assigned_coach_id ?? user?.id ?? '')
    setAthIdioma((user?.tenant?.idioma_defecte ?? 'ca') as 'ca' | 'es' | 'en')
    setAthBirthDate('')
    setAthNotes('')
    setAthSendWelcome(true)
    setAthError(null)
  }

  const handleCreateAthlete = async () => {
    if (!formId || !athTarget) return
    setCreatingAthlete(true)
    setAthError(null)
    try {
      const res = await formsApi.createAthleteFromResponse(formId, athTarget.id, {
        nom: athNom.trim(),
        cognoms: athCognoms.trim(),
        email: athEmail.trim(),
        temporary_password: athPassword,
        coach_id: isTenantAdmin && athCoachId ? athCoachId : undefined,
        idioma: athIdioma,
        data_naixement: athBirthDate || null,
        notes_entrenador: athNotes.trim(),
        send_welcome_email: athSendWelcome,
      })
      setAthTarget(null)
      if (detail?.id === athTarget.id) {
        setDetail(res.response)
        setEditEstat(res.response.estat)
      }
      await Promise.all([fetchResponses(formId), fetchFormDetail(formId)])
      setSnack(t('forms.responses.athleteCreated'))
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'EMAIL_TAKEN') {
        setAthError(t('forms.responses.emailTaken'))
      } else if (apiErr.code === 'RESPONSE_ALREADY_LINKED') {
        setAthError(t('forms.responses.alreadyLinkedError'))
      } else {
        setAthError(apiErr.message)
      }
    } finally {
      setCreatingAthlete(false)
    }
  }

  const handleExportCSV = async () => {
    if (!formId) return
    setActionError(null)
    try {
      const { blob, filename } = await formsApi.exportResponsesCSV(formId, {
        search: responsesSearch,
        estat: responsesEstat,
        assigned_coach_id: responsesCoachId || undefined,
      })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      document.body.appendChild(a)
      a.click()
      a.remove()
      URL.revokeObjectURL(url)
      setSnack(t('forms.responses.exportedCsv'))
    } catch (err) {
      setActionError(extractApiError(err).message)
    }
  }

  const formTitle = currentForm?.titol ?? ''

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
        <RouterLink to="/forms" style={{ color: 'inherit' }}>
          {t('forms.list.title')}
        </RouterLink>{' '}
        / {formTitle} / {t('forms.list.actionResponses')}
      </Typography>

      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('forms.responses.title', { title: formTitle })}
          </Typography>
          <Typography color="text.secondary">
            {t('forms.responses.subtitle', {
              total: currentForm?.responses_count ?? responsesTotal,
              pending: currentForm?.pending_responses_count ?? 0,
            })}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1}>
          {formId && (
            <Button component={RouterLink} to={`/forms/${formId}/edit`} variant="outlined">
              {t('forms.responses.editForm')}
            </Button>
          )}
          <Button variant="contained" onClick={() => void handleExportCSV()}>
            ↓ {t('forms.responses.exportCsv')}
          </Button>
        </Stack>
      </Stack>

      {actionError && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      )}

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <TextField
            size="small"
            placeholder={t('forms.responses.searchPlaceholder')}
            value={responsesSearch}
            onChange={(e) => setResponsesSearch(e.target.value)}
            sx={{ minWidth: 220 }}
          />
          <Select
            size="small"
            displayEmpty
            value={responsesEstat}
            onChange={(e) => setResponsesEstat(e.target.value as FormResponseStatus | '')}
            inputProps={{ 'aria-label': t('forms.responses.statusFilter') }}
            sx={{ minWidth: 150 }}
          >
            <MenuItem value="">{t('forms.responses.all')}</MenuItem>
            <MenuItem value="pendent">{t('forms.responses.statuses.pendent')}</MenuItem>
            <MenuItem value="contactat">{t('forms.responses.statuses.contactat')}</MenuItem>
            <MenuItem value="acceptat">{t('forms.responses.statuses.acceptat')}</MenuItem>
            <MenuItem value="descartat">{t('forms.responses.statuses.descartat')}</MenuItem>
          </Select>
          <Select
            size="small"
            displayEmpty
            value={responsesCoachId}
            onChange={(e) => setResponsesCoachId(e.target.value)}
            inputProps={{ 'aria-label': t('forms.responses.coachFilter') }}
            sx={{ minWidth: 180 }}
          >
            <MenuItem value="">{t('forms.responses.all')}</MenuItem>
            <MenuItem value="unassigned">{t('forms.responses.unassigned')}</MenuItem>
            {coaches.map((c) => (
              <MenuItem key={c.id} value={c.id}>
                {`${c.nom} ${c.cognoms}`.trim()}
              </MenuItem>
            ))}
          </Select>
        </Stack>

        {responsesLoading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress aria-label={t('common.loading')} />
          </Box>
        ) : responsesError ? (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button
                  color="inherit"
                  size="small"
                  onClick={() => formId && void fetchResponses(formId)}
                >
                  {t('common.retry')}
                </Button>
              }
            >
              {t('forms.responses.loadError')}
            </Alert>
          </Box>
        ) : responses.length === 0 ? (
          <Box sx={{ py: 6, px: 2, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('forms.responses.emptyTitle')}</Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
              {t('forms.responses.emptySubtitle')}
            </Typography>
          </Box>
        ) : (
          <>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('forms.responses.colDate')}</TableCell>
                    <TableCell>{t('forms.responses.colRespondent')}</TableCell>
                    <TableCell>{t('forms.responses.colStatus')}</TableCell>
                    <TableCell>{t('forms.responses.colCoach')}</TableCell>
                    <TableCell>{t('forms.responses.colAthlete')}</TableCell>
                    <TableCell align="right">{t('forms.responses.colActions')}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {responses.map((row) => (
                    <TableRow key={row.id} hover>
                      <TableCell>{row.created_at.slice(0, 10)}</TableCell>
                      <TableCell>
                        <Typography fontWeight={600}>
                          {`${row.nom} ${row.cognoms}`.trim()}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {row.email}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          color={STATUS_COLORS[row.estat]}
                          label={t(`forms.responses.statuses.${row.estat}`)}
                        />
                      </TableCell>
                      <TableCell>
                        {row.assigned_coach_name ?? (
                          <Typography variant="caption" color="text.secondary">
                            {t('forms.responses.unassigned')}
                          </Typography>
                        )}
                      </TableCell>
                      <TableCell>
                        {row.athlete_id ? (
                          <Stack direction="row" spacing={1} alignItems="center">
                            <Chip
                              size="small"
                              color="info"
                              label={t('forms.responses.linkedBadge')}
                            />
                            {row.can_view_athlete && (
                              <RouterLink
                                to={`/athletes/${row.athlete_id}`}
                                style={{ fontSize: 12 }}
                              >
                                {t('forms.responses.viewAthlete')}
                              </RouterLink>
                            )}
                          </Stack>
                        ) : (
                          <Typography variant="caption" color="text.secondary">
                            {t('forms.responses.notLinked')}
                          </Typography>
                        )}
                      </TableCell>
                      <TableCell align="right">
                        <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => void openDetail(row)}
                          >
                            {t('forms.responses.viewDetail')}
                          </Button>
                          {row.athlete_id ? (
                            <Button size="small" disabled>
                              {t('forms.responses.alreadyLinked')}
                            </Button>
                          ) : (
                            <Button
                              size="small"
                              variant="contained"
                              color="secondary"
                              onClick={() => openCreateAthlete(row)}
                            >
                              {t('forms.responses.createAthlete')}
                            </Button>
                          )}
                        </Stack>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
            <TablePagination
              component="div"
              count={responsesTotal}
              page={responsesPage - 1}
              onPageChange={(_, p) => setResponsesPage(p + 1)}
              rowsPerPage={responsesPageSize}
              rowsPerPageOptions={[10, 20, 50]}
              onRowsPerPageChange={(e) =>
                setResponsesPageSize(Number(e.target.value) as 10 | 20 | 50)
              }
            />
          </>
        )}
      </Paper>

      {/* Dialog Detall de resposta */}
      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} maxWidth="sm" fullWidth>
        <DialogTitle>{t('forms.responses.detailTitle')}</DialogTitle>
        {detail && (
          <>
            <DialogContent>
              <Stack direction="row" justifyContent="space-between" sx={{ mb: 2 }}>
                <Box>
                  <Typography fontWeight={700}>
                    {`${detail.nom} ${detail.cognoms}`.trim()}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {detail.email}
                  </Typography>
                </Box>
                <Box sx={{ textAlign: 'right' }}>
                  <Chip
                    size="small"
                    color={STATUS_COLORS[detail.estat]}
                    label={t(`forms.responses.statuses.${detail.estat}`)}
                  />
                  <Typography
                    variant="caption"
                    color="text.secondary"
                    sx={{ display: 'block', mt: 0.5 }}
                  >
                    {t('forms.responses.submittedAt', {
                      date: detail.created_at.slice(0, 16).replace('T', ' '),
                    })}
                  </Typography>
                </Box>
              </Stack>

              <Paper variant="outlined" sx={{ p: 2, bgcolor: 'grey.50', mb: 2 }}>
                <Stack spacing={1.25}>
                  {detail.answers.map((ans) => (
                    <Box key={ans.question_id}>
                      <Typography variant="caption" color="text.secondary" fontWeight={600}>
                        {ans.ordre + 1}. {ans.pregunta}
                      </Typography>
                      <Typography variant="body2">{formatAnswerDisplay(ans.value)}</Typography>
                    </Box>
                  ))}
                </Stack>
              </Paper>

              <Divider sx={{ mb: 2 }} />

              <Grid container spacing={2}>
                <Grid item xs={12} sm={6}>
                  <Typography variant="caption" fontWeight={600} sx={{ display: 'block', mb: 0.5 }}>
                    {t('forms.responses.trackingStatus')}
                  </Typography>
                  <Select
                    size="small"
                    fullWidth
                    value={editEstat}
                    onChange={(e) => setEditEstat(e.target.value as FormResponseStatus)}
                  >
                    <MenuItem value="pendent">{t('forms.responses.statuses.pendent')}</MenuItem>
                    <MenuItem value="contactat">{t('forms.responses.statuses.contactat')}</MenuItem>
                    <MenuItem value="acceptat">{t('forms.responses.statuses.acceptat')}</MenuItem>
                    <MenuItem value="descartat">{t('forms.responses.statuses.descartat')}</MenuItem>
                  </Select>
                </Grid>
                <Grid item xs={12} sm={6}>
                  <Typography variant="caption" fontWeight={600} sx={{ display: 'block', mb: 0.5 }}>
                    {t('forms.responses.assignedCoach')}
                  </Typography>
                  <Select
                    size="small"
                    fullWidth
                    displayEmpty
                    value={editCoachId}
                    onChange={(e) => setEditCoachId(e.target.value)}
                  >
                    <MenuItem value="">{t('forms.responses.unassigned')}</MenuItem>
                    {coaches.map((c) => (
                      <MenuItem key={c.id} value={c.id}>
                        {`${c.nom} ${c.cognoms}`.trim()}
                      </MenuItem>
                    ))}
                  </Select>
                </Grid>
                <Grid item xs={12}>
                  <TextField
                    label={t('forms.responses.internalNotes')}
                    size="small"
                    fullWidth
                    multiline
                    minRows={2}
                    value={editNotes}
                    onChange={(e) => setEditNotes(e.target.value)}
                  />
                </Grid>
              </Grid>
            </DialogContent>
            <DialogActions>
              {!detail.athlete_id && (
                <Button color="secondary" onClick={() => openCreateAthlete(detail)}>
                  {t('forms.responses.createAthlete')}
                </Button>
              )}
              <Box sx={{ flex: 1 }} />
              <Button onClick={() => setDetail(null)}>{t('common.cancel')}</Button>
              <Button
                variant="contained"
                disabled={savingDetail}
                onClick={() => void handleSaveDetail()}
              >
                {t('forms.responses.saveChanges')}
              </Button>
            </DialogActions>
          </>
        )}
      </Dialog>

      {/* Dialog Crear atleta des de resposta */}
      <Dialog open={Boolean(athTarget)} onClose={() => setAthTarget(null)} maxWidth="sm" fullWidth>
        <DialogTitle>{t('forms.responses.createAthleteTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            <Alert severity="info">{t('forms.responses.createAthleteInfo')}</Alert>
            {athError && <Alert severity="error">{athError}</Alert>}
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField
                label={t('forms.public.nom')}
                required
                fullWidth
                size="small"
                value={athNom}
                onChange={(e) => setAthNom(e.target.value)}
              />
              <TextField
                label={t('forms.public.cognoms')}
                fullWidth
                size="small"
                value={athCognoms}
                onChange={(e) => setAthCognoms(e.target.value)}
              />
            </Stack>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField
                label={t('forms.public.email')}
                type="email"
                required
                fullWidth
                size="small"
                value={athEmail}
                onChange={(e) => setAthEmail(e.target.value)}
              />
              <TextField
                label={t('forms.responses.birthDate')}
                type="date"
                fullWidth
                size="small"
                InputLabelProps={{ shrink: true }}
                value={athBirthDate}
                onChange={(e) => setAthBirthDate(e.target.value)}
              />
            </Stack>
            <Stack direction="row" spacing={1}>
              <TextField
                label={t('forms.responses.temporaryPassword')}
                required
                fullWidth
                size="small"
                value={athPassword}
                onChange={(e) => setAthPassword(e.target.value)}
              />
              <Button
                variant="outlined"
                size="small"
                onClick={() => setAthPassword(generateTempPassword())}
              >
                {t('forms.responses.generatePassword')}
              </Button>
            </Stack>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <Box sx={{ flex: 1 }}>
                <Typography variant="caption" fontWeight={600} sx={{ display: 'block', mb: 0.5 }}>
                  {t('forms.responses.assignedCoach')}
                </Typography>
                <Select
                  size="small"
                  fullWidth
                  disabled={!isTenantAdmin}
                  value={isTenantAdmin ? athCoachId : (user?.id ?? '')}
                  onChange={(e) => setAthCoachId(e.target.value)}
                >
                  {coaches.map((c) => (
                    <MenuItem key={c.id} value={c.id}>
                      {`${c.nom} ${c.cognoms}`.trim()}
                    </MenuItem>
                  ))}
                </Select>
                {!isTenantAdmin && (
                  <Typography variant="caption" color="text.secondary">
                    {t('forms.responses.coachFixedHelper')}
                  </Typography>
                )}
              </Box>
              <Box sx={{ flex: 1 }}>
                <Typography variant="caption" fontWeight={600} sx={{ display: 'block', mb: 0.5 }}>
                  {t('forms.responses.language')}
                </Typography>
                <Select
                  size="small"
                  fullWidth
                  value={athIdioma}
                  onChange={(e) => setAthIdioma(e.target.value as 'ca' | 'es' | 'en')}
                >
                  <MenuItem value="ca">Català (ca)</MenuItem>
                  <MenuItem value="es">Español (es)</MenuItem>
                  <MenuItem value="en">English (en)</MenuItem>
                </Select>
              </Box>
            </Stack>
            <TextField
              label={t('forms.responses.coachNotes')}
              size="small"
              fullWidth
              multiline
              minRows={2}
              value={athNotes}
              onChange={(e) => setAthNotes(e.target.value)}
            />
            <FormControlLabel
              control={
                <Checkbox
                  checked={athSendWelcome}
                  onChange={(e) => setAthSendWelcome(e.target.checked)}
                />
              }
              label={t('forms.responses.sendWelcomeEmail')}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAthTarget(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={creatingAthlete}
            onClick={() => void handleCreateAthlete()}
          >
            {t('forms.responses.createAthlete')}
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar
        open={Boolean(snack)}
        autoHideDuration={3000}
        onClose={() => setSnack(null)}
        message={snack}
      />
    </Container>
  )
}
