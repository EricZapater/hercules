import {
  Alert,
  Box,
  Button,
  Card,
  Checkbox,
  Chip,
  CircularProgress,
  Collapse,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  FormControlLabel,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from '@mui/material'
import { Fragment, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { useAuthStore } from '../../auth/store'
import { tenantsApi, type TenantCoach } from '../../tenants/api'
import {
  availabilityApi,
  type AthleteWeek,
  type MatrixAthleteStatus,
  type MatrixRow,
  type Week,
} from '../api'
import { CoachAvailabilityNav } from '../components/CoachAvailabilityNav'
import { useAvailabilityStore } from '../store'
import { DAY_INDICES, formatHours, formatWeekRange, groupEntriesByDay, sumDayHours } from '../utils'

function statusChipColor(status: MatrixAthleteStatus): 'success' | 'info' | 'error' {
  if (status === 'completada') return 'success'
  if (status === 'esborrany') return 'info'
  return 'error'
}

export function CoachMatrixView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { weekId: routeWeekId } = useParams<{ weekId?: string }>()
  const user = useAuthStore((s) => s.user)
  const isAdmin = user?.role === 'coach' && user.is_tenant_admin
  const daysShort = t('availability.daysShort', { returnObjects: true }) as string[]

  const {
    matrixWeek,
    matrixItems,
    matrixTotal,
    matrixPage,
    matrixPageSize,
    matrixActiu,
    matrixEstat,
    matrixAbsent,
    matrixCoachId,
    matrixLoading,
    matrixError,
    fetchMatrix,
    setMatrixPage,
    setMatrixPageSize,
    setMatrixActiu,
    setMatrixEstat,
    setMatrixAbsent,
    setMatrixCoachId,
    clearMatrixFilters,
    replaceMatrixRow,
  } = useAvailabilityStore()

  const [weekOptions, setWeekOptions] = useState<Week[]>([])
  const [weeksLoaded, setWeeksLoaded] = useState(false)
  const [selectedWeekId, setSelectedWeekId] = useState(routeWeekId ?? '')
  const [coaches, setCoaches] = useState<TenantCoach[]>([])

  const [feedback, setFeedback] = useState<{
    severity: 'success' | 'warning' | 'error'
    text: string
  } | null>(null)

  // Expanded athlete detail
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [detailCache, setDetailCache] = useState<Record<string, AthleteWeek>>({})
  const [detailLoadingId, setDetailLoadingId] = useState<string | null>(null)
  const [detailErrorId, setDetailErrorId] = useState<string | null>(null)

  // Managed modal
  const [managingRow, setManagingRow] = useState<MatrixRow | null>(null)
  const [sendManagedEmail, setSendManagedEmail] = useState(true)
  const [submittingAction, setSubmittingAction] = useState(false)

  useEffect(() => {
    let active = true
    availabilityApi
      .listWeeks({ page: 1, page_size: 50 })
      .then((res) => {
        if (!active) return
        setWeekOptions(res.items)
        if (routeWeekId) {
          setSelectedWeekId(routeWeekId)
        } else if (res.items.length > 0) {
          setSelectedWeekId(res.items[0].id)
        }
        setWeeksLoaded(true)
      })
      .catch(() => {
        if (active) setWeeksLoaded(true)
      })
    return () => {
      active = false
    }
  }, [routeWeekId])

  useEffect(() => {
    if (!isAdmin) return
    let active = true
    tenantsApi
      .listCoaches({ page: 1, page_size: 50 })
      .then((res) => {
        if (active) setCoaches(res.items)
      })
      .catch(() => {
        if (active) setCoaches([])
      })
    return () => {
      active = false
    }
  }, [isAdmin])

  useEffect(() => {
    if (!selectedWeekId) return
    setExpandedId(null)
    setDetailCache({})
    void fetchMatrix(selectedWeekId)
  }, [
    selectedWeekId,
    matrixActiu,
    matrixEstat,
    matrixAbsent,
    matrixCoachId,
    matrixPage,
    matrixPageSize,
    fetchMatrix,
  ])

  const mapError = (err: unknown) => {
    const apiErr = extractApiError(err)
    return {
      code: apiErr.code,
      status: apiErr.status,
      text: t(`availability.errors.${apiErr.code}`, {
        defaultValue: t('availability.errors.generic'),
      }),
    }
  }

  const handleToggleDetail = async (athleteId: string) => {
    if (!selectedWeekId) return
    if (expandedId === athleteId) {
      setExpandedId(null)
      return
    }
    setExpandedId(athleteId)
    setDetailErrorId(null)
    if (detailCache[athleteId]) return
    setDetailLoadingId(athleteId)
    try {
      const detail = await availabilityApi.getAthleteWeekDetail(selectedWeekId, athleteId)
      setDetailCache((prev) => ({ ...prev, [athleteId]: detail }))
    } catch {
      setDetailErrorId(athleteId)
    } finally {
      setDetailLoadingId(null)
    }
  }

  const handleConfirmManaged = async () => {
    if (!managingRow || !selectedWeekId) return
    setSubmittingAction(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.setAthleteWeekManaged(
        selectedWeekId,
        managingRow.athlete_id,
        true,
        sendManagedEmail,
      )
      replaceMatrixRow(updated)
      setManagingRow(null)
      setFeedback({ severity: 'success', text: t('availability.matrix.managedOk') })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err).text })
    } finally {
      setSubmittingAction(false)
    }
  }

  const handleUnmarkManaged = async (row: MatrixRow) => {
    if (!selectedWeekId) return
    setSubmittingAction(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.setAthleteWeekManaged(
        selectedWeekId,
        row.athlete_id,
        false,
        false,
      )
      replaceMatrixRow(updated)
      setFeedback({ severity: 'success', text: t('availability.matrix.managedOk') })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err).text })
    } finally {
      setSubmittingAction(false)
    }
  }

  const handleToggleAbsent = async (row: MatrixRow) => {
    if (!selectedWeekId) return
    setSubmittingAction(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.setAthleteWeekAbsent(
        selectedWeekId,
        row.athlete_id,
        !row.absent,
      )
      replaceMatrixRow(updated)
      setFeedback({ severity: 'success', text: t('availability.matrix.absentOk') })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err).text })
    } finally {
      setSubmittingAction(false)
    }
  }

  const handleSendReminder = async (row: MatrixRow) => {
    if (!selectedWeekId) return
    setSubmittingAction(true)
    setFeedback(null)
    try {
      const res = await availabilityApi.sendAthleteReminder(selectedWeekId, row.athlete_id)
      replaceMatrixRow({ ...row, last_reminder_at: res.last_reminder_at })
      setFeedback({
        severity: 'success',
        text: t('availability.matrix.reminderOk', { name: `${row.nom} ${row.cognoms}`.trim() }),
      })
    } catch (err) {
      const mapped = mapError(err)
      setFeedback({
        severity: mapped.status === 429 ? 'warning' : 'error',
        text: mapped.text,
      })
    } finally {
      setSubmittingAction(false)
    }
  }

  const from = matrixTotal === 0 ? 0 : (matrixPage - 1) * matrixPageSize + 1
  const to = Math.min(matrixPage * matrixPageSize, matrixTotal)
  const hasNext = matrixPage * matrixPageSize < matrixTotal

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <CoachAvailabilityNav />

      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('availability.matrix.title')}
          </Typography>
          {matrixWeek && (
            <Typography variant="body2" color="text.secondary">
              {t('availability.matrix.subtitle', { range: formatWeekRange(matrixWeek.week_start) })}
            </Typography>
          )}
        </Box>
        {weekOptions.length > 0 && (
          <FormControl size="small" sx={{ minWidth: 230 }}>
            <InputLabel id="matrix-week-label">{t('availability.matrix.weekSelect')}</InputLabel>
            <Select
              labelId="matrix-week-label"
              label={t('availability.matrix.weekSelect')}
              value={selectedWeekId}
              onChange={(e) => {
                const next = e.target.value
                setSelectedWeekId(next)
                navigate(`/availability/weeks/${next}/matrix`, { replace: true })
              }}
            >
              {weekOptions.map((w) => (
                <MenuItem key={w.id} value={w.id}>
                  {formatWeekRange(w.week_start)} ({t(`availability.status.${w.estat}`)})
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        )}
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      {!weeksLoaded ? (
        <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      ) : weekOptions.length === 0 && !selectedWeekId ? (
        <Card variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
          <Typography fontWeight={700}>{t('availability.matrix.emptyWeeksTitle')}</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
            {t('availability.matrix.emptyWeeksDesc')}
          </Typography>
          <Button variant="contained" component={RouterLink} to="/availability/weeks">
            {t('availability.nav.weeks')}
          </Button>
        </Card>
      ) : (
        <Card variant="outlined">
          <Stack
            direction="row"
            justifyContent="space-between"
            alignItems="center"
            sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
            flexWrap="wrap"
            gap={1.5}
          >
            <Stack direction="row" spacing={1.5} flexWrap="wrap" useFlexGap>
              <FormControl size="small" sx={{ minWidth: 130 }}>
                <InputLabel id="matrix-active-label">
                  {t('availability.matrix.filterAthletes')}
                </InputLabel>
                <Select
                  labelId="matrix-active-label"
                  label={t('availability.matrix.filterAthletes')}
                  value={matrixActiu}
                  onChange={(e) => setMatrixActiu(e.target.value as 'active' | 'inactive')}
                >
                  <MenuItem value="active">{t('availability.matrix.filterActive')}</MenuItem>
                  <MenuItem value="inactive">{t('availability.matrix.filterInactive')}</MenuItem>
                </Select>
              </FormControl>

              <FormControl size="small" sx={{ minWidth: 150 }}>
                <InputLabel id="matrix-status-label">
                  {t('availability.matrix.filterStatus')}
                </InputLabel>
                <Select
                  labelId="matrix-status-label"
                  label={t('availability.matrix.filterStatus')}
                  value={matrixEstat}
                  onChange={(e) => setMatrixEstat(e.target.value as '' | MatrixAthleteStatus)}
                >
                  <MenuItem value="">{t('common.all')}</MenuItem>
                  <MenuItem value="sense_omplir">{t('availability.status.sense_omplir')}</MenuItem>
                  <MenuItem value="esborrany">{t('availability.status.esborrany')}</MenuItem>
                  <MenuItem value="completada">{t('availability.status.completada')}</MenuItem>
                </Select>
              </FormControl>

              <FormControl size="small" sx={{ minWidth: 160 }}>
                <InputLabel id="matrix-absent-label">
                  {t('availability.matrix.filterAbsent')}
                </InputLabel>
                <Select
                  labelId="matrix-absent-label"
                  label={t('availability.matrix.filterAbsent')}
                  value={matrixAbsent}
                  onChange={(e) => setMatrixAbsent(e.target.value as 'all' | 'only' | 'exclude')}
                >
                  <MenuItem value="all">{t('availability.matrix.filterAbsentShow')}</MenuItem>
                  <MenuItem value="only">{t('availability.matrix.filterAbsentOnly')}</MenuItem>
                  <MenuItem value="exclude">
                    {t('availability.matrix.filterAbsentExclude')}
                  </MenuItem>
                </Select>
              </FormControl>

              {isAdmin && (
                <FormControl size="small" sx={{ minWidth: 170 }}>
                  <InputLabel id="matrix-coach-label">
                    {t('availability.matrix.filterCoach')}
                  </InputLabel>
                  <Select
                    labelId="matrix-coach-label"
                    label={t('availability.matrix.filterCoach')}
                    value={matrixCoachId}
                    onChange={(e) => setMatrixCoachId(e.target.value)}
                  >
                    <MenuItem value="">{t('common.all')}</MenuItem>
                    {coaches.map((c) => (
                      <MenuItem key={c.id} value={c.id}>
                        {`${c.nom} ${c.cognoms}`.trim()}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
              )}
            </Stack>

            <Typography variant="caption" color="text.secondary">
              {t('availability.matrix.countLabel', { count: matrixTotal })}
            </Typography>
          </Stack>

          {matrixLoading ? (
            <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
              <CircularProgress />
            </Box>
          ) : matrixError ? (
            <Box sx={{ p: 3 }}>
              <Alert
                severity="error"
                action={
                  <Button
                    color="inherit"
                    size="small"
                    onClick={() => selectedWeekId && void fetchMatrix(selectedWeekId)}
                  >
                    {t('common.retry')}
                  </Button>
                }
              >
                {t('availability.matrix.loadError')}
              </Alert>
            </Box>
          ) : matrixItems.length === 0 ? (
            <Box sx={{ p: 5, textAlign: 'center' }}>
              <Typography fontWeight={700} sx={{ mb: 1.5 }}>
                {t('availability.matrix.emptyTitle')}
              </Typography>
              <Button size="small" variant="outlined" onClick={clearMatrixFilters}>
                {t('common.clearFilters')}
              </Button>
            </Box>
          ) : (
            <>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>{t('availability.matrix.colAthlete')}</TableCell>
                      <TableCell>{t('availability.matrix.colCoach')}</TableCell>
                      <TableCell>{t('availability.matrix.colStatus')}</TableCell>
                      <TableCell>{t('availability.matrix.colHours')}</TableCell>
                      <TableCell>{t('availability.matrix.colManagement')}</TableCell>
                      <TableCell align="right">{t('common.actions')}</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {matrixItems.map((row) => {
                      const isExpanded = expandedId === row.athlete_id
                      const detail = detailCache[row.athlete_id]
                      const canRemind =
                        row.actiu &&
                        !row.absent &&
                        row.estat_atleta !== 'completada' &&
                        matrixWeek?.estat === 'oberta'

                      return (
                        <Fragment key={row.athlete_id}>
                          <TableRow sx={{ opacity: row.absent || !row.actiu ? 0.72 : 1 }}>
                            <TableCell>
                              <Typography fontWeight={600}>
                                {`${row.nom} ${row.cognoms}`.trim()}
                              </Typography>
                            </TableCell>
                            <TableCell>{row.coach_nom}</TableCell>
                            <TableCell>
                              <Chip
                                size="small"
                                color={statusChipColor(row.estat_atleta)}
                                label={t(`availability.status.${row.estat_atleta}`)}
                              />
                            </TableCell>
                            <TableCell>
                              {row.total_hores > 0 ? formatHours(row.total_hores) : '—'}
                            </TableCell>
                            <TableCell>
                              <Stack direction="row" spacing={0.5} flexWrap="wrap">
                                {row.gestionada && (
                                  <Chip
                                    size="small"
                                    color="secondary"
                                    label={t('availability.status.gestionada')}
                                  />
                                )}
                                {row.absent && (
                                  <Chip
                                    size="small"
                                    color="warning"
                                    label={t('availability.status.absent')}
                                  />
                                )}
                                {!row.gestionada && !row.absent && '—'}
                              </Stack>
                            </TableCell>
                            <TableCell align="right">
                              <Stack
                                direction="row"
                                spacing={0.5}
                                justifyContent="flex-end"
                                flexWrap="wrap"
                                useFlexGap
                              >
                                <Button
                                  size="small"
                                  variant="outlined"
                                  onClick={() => void handleToggleDetail(row.athlete_id)}
                                >
                                  {isExpanded
                                    ? t('availability.matrix.hideDetailBtn')
                                    : t('availability.matrix.detailBtn')}
                                </Button>
                                {row.gestionada ? (
                                  <Button
                                    size="small"
                                    variant="outlined"
                                    disabled={submittingAction}
                                    onClick={() => void handleUnmarkManaged(row)}
                                  >
                                    {t('availability.matrix.unmarkManaged')}
                                  </Button>
                                ) : (
                                  <Button
                                    size="small"
                                    variant="outlined"
                                    disabled={submittingAction}
                                    onClick={() => {
                                      setSendManagedEmail(true)
                                      setManagingRow(row)
                                    }}
                                  >
                                    {t('availability.matrix.markManaged')}
                                  </Button>
                                )}
                                <Button
                                  size="small"
                                  variant="outlined"
                                  disabled={submittingAction}
                                  onClick={() => void handleToggleAbsent(row)}
                                >
                                  {row.absent
                                    ? t('availability.matrix.unmarkAbsent')
                                    : t('availability.matrix.markAbsent')}
                                </Button>
                                <Button
                                  size="small"
                                  variant="contained"
                                  disabled={!canRemind || submittingAction}
                                  onClick={() => void handleSendReminder(row)}
                                >
                                  {t('availability.matrix.sendReminder')}
                                </Button>
                              </Stack>
                            </TableCell>
                          </TableRow>

                          <TableRow>
                            <TableCell colSpan={6} sx={{ py: 0, borderBottom: isExpanded ? 1 : 0 }}>
                              <Collapse in={isExpanded} unmountOnExit>
                                <Box sx={{ py: 2, px: 1 }}>
                                  {detailLoadingId === row.athlete_id ? (
                                    <CircularProgress size={20} />
                                  ) : detailErrorId === row.athlete_id ? (
                                    <Alert severity="error">
                                      {t('availability.matrix.detailError')}
                                    </Alert>
                                  ) : detail ? (
                                    <>
                                      <Box
                                        sx={{
                                          display: 'grid',
                                          gridTemplateColumns: {
                                            xs: '1fr',
                                            sm: 'repeat(2, 1fr)',
                                            md: 'repeat(7, 1fr)',
                                          },
                                          gap: 1,
                                        }}
                                      >
                                        {(() => {
                                          const grouped = groupEntriesByDay(detail.entries)
                                          return DAY_INDICES.map((d) => (
                                            <Box
                                              key={d}
                                              sx={{
                                                border: '1px solid',
                                                borderColor: 'divider',
                                                borderRadius: 2,
                                                p: 1,
                                                bgcolor: 'background.paper',
                                              }}
                                            >
                                              <Stack
                                                direction="row"
                                                justifyContent="space-between"
                                                sx={{ mb: 0.75 }}
                                              >
                                                <Typography variant="caption" fontWeight={700}>
                                                  {daysShort[d]}
                                                </Typography>
                                                <Typography
                                                  variant="caption"
                                                  color="text.secondary"
                                                >
                                                  {formatHours(sumDayHours(detail.entries, d))}
                                                </Typography>
                                              </Stack>
                                              {grouped[d].map((entry, idx) => (
                                                <Box
                                                  key={`${d}-${idx}`}
                                                  sx={{
                                                    borderLeft: '4px solid',
                                                    borderLeftColor: entry.activitat_color,
                                                    bgcolor: 'action.hover',
                                                    borderRadius: 1,
                                                    px: 0.75,
                                                    py: 0.5,
                                                    mb: 0.5,
                                                  }}
                                                >
                                                  <Typography variant="caption" fontWeight={600}>
                                                    {entry.activitat_icona
                                                      ? `${entry.activitat_icona} `
                                                      : ''}
                                                    {entry.activitat_nom}
                                                  </Typography>
                                                  <Typography
                                                    variant="caption"
                                                    color="text.secondary"
                                                    display="block"
                                                  >
                                                    {formatHours(entry.durada_hores)}
                                                    {entry.notes ? ` · ${entry.notes}` : ''}
                                                  </Typography>
                                                </Box>
                                              ))}
                                            </Box>
                                          ))
                                        })()}
                                      </Box>
                                      <Typography
                                        variant="caption"
                                        color="text.secondary"
                                        sx={{ display: 'block', mt: 1 }}
                                      >
                                        <strong>{t('availability.matrix.detailNotes')}:</strong>{' '}
                                        {detail.notes_generals ||
                                          t('availability.matrix.detailNoNotes')}
                                      </Typography>
                                    </>
                                  ) : null}
                                </Box>
                              </Collapse>
                            </TableCell>
                          </TableRow>
                        </Fragment>
                      )
                    })}
                  </TableBody>
                </Table>
              </TableContainer>

              <Stack
                direction="row"
                justifyContent="space-between"
                alignItems="center"
                sx={{ px: 2, py: 1.5, borderTop: '1px solid', borderColor: 'divider' }}
                flexWrap="wrap"
                gap={1}
              >
                <Typography variant="caption" color="text.secondary">
                  {t('common.showing', { from, to, total: matrixTotal })}
                </Typography>
                <Stack direction="row" spacing={1} alignItems="center">
                  <Select
                    size="small"
                    value={matrixPageSize}
                    onChange={(e) => setMatrixPageSize(Number(e.target.value) as 10 | 20 | 50)}
                  >
                    <MenuItem value={10}>10 / {t('common.perPage')}</MenuItem>
                    <MenuItem value={20}>20 / {t('common.perPage')}</MenuItem>
                    <MenuItem value={50}>50 / {t('common.perPage')}</MenuItem>
                  </Select>
                  <Button
                    size="small"
                    disabled={matrixPage <= 1}
                    onClick={() => setMatrixPage(matrixPage - 1)}
                  >
                    {t('common.previous')}
                  </Button>
                  <Button
                    size="small"
                    disabled={!hasNext}
                    onClick={() => setMatrixPage(matrixPage + 1)}
                  >
                    {t('common.next')}
                  </Button>
                </Stack>
              </Stack>
            </>
          )}
        </Card>
      )}

      {/* Mark managed dialog */}
      <Dialog
        open={Boolean(managingRow)}
        onClose={() => setManagingRow(null)}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>{t('availability.matrix.managedTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={1.5} sx={{ mt: 1 }}>
            <Alert severity="info">
              {t('availability.matrix.managedDesc', {
                name: managingRow ? `${managingRow.nom} ${managingRow.cognoms}`.trim() : '',
              })}
            </Alert>
            <FormControlLabel
              control={
                <Checkbox
                  checked={sendManagedEmail}
                  onChange={(e) => setSendManagedEmail(e.target.checked)}
                />
              }
              label={t('availability.matrix.managedSendEmail')}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setManagingRow(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={submittingAction}
            onClick={() => void handleConfirmManaged()}
          >
            {t('availability.matrix.managedConfirm')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
