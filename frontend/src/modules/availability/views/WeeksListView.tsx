import {
  Alert,
  Box,
  Button,
  Card,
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
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { availabilityApi, type Week, type WeekStatus } from '../api'
import { CoachAvailabilityNav } from '../components/CoachAvailabilityNav'
import { useAvailabilityStore } from '../store'
import { formatWeekRange, getCurrentMondayISO, isMondayISO } from '../utils'

export function WeeksListView() {
  const { t } = useTranslation()
  const {
    weeks,
    weeksTotal,
    weeksPage,
    weeksPageSize,
    weeksStatusFilter,
    weeksLoading,
    weeksError,
    fetchWeeks,
    setWeeksPage,
    setWeeksPageSize,
    setWeeksStatusFilter,
  } = useAvailabilityStore()

  const minMonday = getCurrentMondayISO()
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  // Open week dialog
  const [openModal, setOpenModal] = useState(false)
  const [weekStart, setWeekStart] = useState(minMonday)
  const [openError, setOpenError] = useState<string | null>(null)
  const [opening, setOpening] = useState(false)

  // Close confirmation dialog
  const [closingWeek, setClosingWeek] = useState<Week | null>(null)
  const [updatingStatus, setUpdatingStatus] = useState(false)

  useEffect(() => {
    void fetchWeeks()
  }, [fetchWeeks, weeksStatusFilter, weeksPage, weeksPageSize])

  const mapError = (err: unknown) => {
    const apiErr = extractApiError(err)
    return t(`availability.errors.${apiErr.code}`, {
      defaultValue: t('availability.errors.generic'),
    })
  }

  const handleOpenWeek = async () => {
    if (!weekStart || !isMondayISO(weekStart)) {
      setOpenError(t('availability.errors.WEEK_START_NOT_MONDAY'))
      return
    }
    if (weekStart < minMonday) {
      setOpenError(t('availability.errors.WEEK_IN_PAST'))
      return
    }
    setOpening(true)
    setOpenError(null)
    try {
      await availabilityApi.openWeek(weekStart)
      setOpenModal(false)
      setFeedback({ severity: 'success', text: t('availability.weeks.opened') })
      await fetchWeeks()
    } catch (err) {
      setOpenError(mapError(err))
    } finally {
      setOpening(false)
    }
  }

  const handleChangeStatus = async (week: Week, estat: WeekStatus) => {
    setUpdatingStatus(true)
    setFeedback(null)
    try {
      await availabilityApi.updateWeekStatus(week.id, estat)
      setClosingWeek(null)
      setFeedback({
        severity: 'success',
        text:
          estat === 'tancada' ? t('availability.weeks.closed') : t('availability.weeks.reopened'),
      })
      await fetchWeeks()
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    } finally {
      setUpdatingStatus(false)
    }
  }

  const from = weeksTotal === 0 ? 0 : (weeksPage - 1) * weeksPageSize + 1
  const to = Math.min(weeksPage * weeksPageSize, weeksTotal)
  const hasNext = weeksPage * weeksPageSize < weeksTotal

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
            {t('availability.weeks.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('availability.weeks.subtitle')}
          </Typography>
        </Box>
        <Button
          variant="contained"
          onClick={() => {
            setWeekStart(minMonday)
            setOpenError(null)
            setOpenModal(true)
          }}
        >
          {t('availability.weeks.openBtn')}
        </Button>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Card variant="outlined">
        <Stack
          direction="row"
          justifyContent="space-between"
          alignItems="center"
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
          flexWrap="wrap"
          gap={1}
        >
          <FormControl size="small" sx={{ minWidth: 160 }}>
            <InputLabel id="weeks-status-label">{t('availability.weeks.filterStatus')}</InputLabel>
            <Select
              labelId="weeks-status-label"
              label={t('availability.weeks.filterStatus')}
              value={weeksStatusFilter}
              onChange={(e) => setWeeksStatusFilter(e.target.value as '' | WeekStatus)}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="oberta">{t('availability.status.oberta')}</MenuItem>
              <MenuItem value="tancada">{t('availability.status.tancada')}</MenuItem>
            </Select>
          </FormControl>
          <Typography variant="caption" color="text.secondary">
            {t('availability.weeks.sortHint')}
          </Typography>
        </Stack>

        {weeksLoading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : weeksError ? (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button color="inherit" size="small" onClick={() => void fetchWeeks()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {t('availability.weeks.loadError')}
            </Alert>
          </Box>
        ) : weeks.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={700}>{t('availability.weeks.emptyTitle')}</Typography>
            <Typography variant="body2" color="text.secondary">
              {t('availability.weeks.emptyDesc')}
            </Typography>
          </Box>
        ) : (
          <>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('availability.weeks.colRange')}</TableCell>
                    <TableCell>{t('availability.weeks.colStatus')}</TableCell>
                    <TableCell>{t('availability.weeks.colProgress')}</TableCell>
                    <TableCell align="right">{t('common.actions')}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {weeks.map((week) => (
                    <TableRow key={week.id}>
                      <TableCell>
                        <Typography fontWeight={600}>{formatWeekRange(week.week_start)}</Typography>
                      </TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          color={week.estat === 'oberta' ? 'success' : 'default'}
                          label={t(`availability.status.${week.estat}`)}
                        />
                      </TableCell>
                      <TableCell>
                        {t('availability.weeks.progressValue', {
                          done: week.atletes_completats,
                          total: week.atletes_total,
                        })}
                      </TableCell>
                      <TableCell align="right">
                        <Stack direction="row" spacing={1} justifyContent="flex-end">
                          <Button
                            size="small"
                            variant="outlined"
                            component={RouterLink}
                            to={`/availability/weeks/${week.id}/matrix`}
                          >
                            {t('availability.weeks.viewMatrix')}
                          </Button>
                          {week.estat === 'oberta' ? (
                            <Button
                              size="small"
                              variant="outlined"
                              onClick={() => setClosingWeek(week)}
                            >
                              {t('availability.weeks.close')}
                            </Button>
                          ) : (
                            <Button
                              size="small"
                              variant="outlined"
                              disabled={updatingStatus}
                              onClick={() => void handleChangeStatus(week, 'oberta')}
                            >
                              {t('availability.weeks.reopen')}
                            </Button>
                          )}
                        </Stack>
                      </TableCell>
                    </TableRow>
                  ))}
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
                {t('common.showing', { from, to, total: weeksTotal })}
              </Typography>
              <Stack direction="row" spacing={1} alignItems="center">
                <Select
                  size="small"
                  value={weeksPageSize}
                  onChange={(e) => setWeeksPageSize(Number(e.target.value) as 10 | 20 | 50)}
                >
                  <MenuItem value={10}>10 / {t('common.perPage')}</MenuItem>
                  <MenuItem value={20}>20 / {t('common.perPage')}</MenuItem>
                  <MenuItem value={50}>50 / {t('common.perPage')}</MenuItem>
                </Select>
                <Button
                  size="small"
                  disabled={weeksPage <= 1}
                  onClick={() => setWeeksPage(weeksPage - 1)}
                >
                  {t('common.previous')}
                </Button>
                <Button
                  size="small"
                  disabled={!hasNext}
                  onClick={() => setWeeksPage(weeksPage + 1)}
                >
                  {t('common.next')}
                </Button>
              </Stack>
            </Stack>
          </>
        )}
      </Card>

      {/* Open Week Dialog */}
      <Dialog open={openModal} onClose={() => setOpenModal(false)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('availability.weeks.openModalTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            {openError && <Alert severity="error">{openError}</Alert>}
            <TextField
              type="date"
              label={t('availability.weeks.openModalField')}
              value={weekStart}
              onChange={(e) => setWeekStart(e.target.value)}
              inputProps={{ min: minMonday }}
              InputLabelProps={{ shrink: true }}
              helperText={t('availability.weeks.openModalHelper')}
              fullWidth
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpenModal(false)}>{t('common.cancel')}</Button>
          <Button variant="contained" disabled={opening} onClick={() => void handleOpenWeek()}>
            {t('availability.weeks.openModalSubmit')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Close Confirmation Dialog */}
      <Dialog
        open={Boolean(closingWeek)}
        onClose={() => setClosingWeek(null)}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>{t('availability.weeks.closeModalTitle')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">
            {t('availability.weeks.closeModalMessage', {
              range: closingWeek ? formatWeekRange(closingWeek.week_start) : '',
            })}
          </Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setClosingWeek(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={updatingStatus}
            onClick={() => closingWeek && void handleChangeStatus(closingWeek, 'tancada')}
          >
            {t('availability.weeks.closeModalConfirm')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
