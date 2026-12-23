import {
  Alert,
  Box,
  Button,
  Card,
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
import { availabilityApi, type WeekTemplate } from '../api'
import { useAvailabilityStore } from '../store'
import { formatHours, formatWeekRange } from '../utils'

export function AthleteTemplatesView() {
  const { t } = useTranslation()
  const { myWeeks, templates, myLoading, myError, fetchMyWeeks, fetchTemplates } =
    useAvailabilityStore()

  const openWeeks = myWeeks.filter((w) => w.week.estat === 'oberta')

  const [feedback, setFeedback] = useState<{
    severity: 'success' | 'warning' | 'error'
    text: string
  } | null>(null)

  // Save template modal
  const [createOpen, setCreateOpen] = useState(false)
  const [templateName, setTemplateName] = useState('')
  const [sourceWeekId, setSourceWeekId] = useState('')
  const [createError, setCreateError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  // Apply template modal
  const [applying, setApplying] = useState<WeekTemplate | null>(null)
  const [targetWeekId, setTargetWeekId] = useState('')
  const [applyError, setApplyError] = useState<string | null>(null)

  // Delete template modal
  const [deleting, setDeleting] = useState<WeekTemplate | null>(null)

  useEffect(() => {
    void Promise.all([fetchTemplates(), fetchMyWeeks()])
  }, [fetchTemplates, fetchMyWeeks])

  const mapError = (err: unknown) => {
    const apiErr = extractApiError(err)
    return t(`availability.errors.${apiErr.code}`, {
      defaultValue: t('availability.errors.generic'),
    })
  }

  const handleCreateTemplate = async () => {
    if (!templateName.trim() || !sourceWeekId) return
    setSubmitting(true)
    setCreateError(null)
    try {
      await availabilityApi.createMyTemplate(templateName.trim(), sourceWeekId)
      setCreateOpen(false)
      setFeedback({ severity: 'success', text: t('availability.templates.createSuccess') })
      await fetchTemplates()
    } catch (err) {
      setCreateError(mapError(err))
    } finally {
      setSubmitting(false)
    }
  }

  const handleApplyTemplate = async () => {
    if (!applying || !targetWeekId) return
    setSubmitting(true)
    setApplyError(null)
    try {
      const res = await availabilityApi.applyMyTemplate(targetWeekId, applying.id)
      setApplying(null)
      if (res.omitted_entries > 0) {
        setFeedback({
          severity: 'warning',
          text: t('availability.templates.applyOmitted', { count: res.omitted_entries }),
        })
      } else {
        setFeedback({ severity: 'success', text: t('availability.templates.applySuccess') })
      }
    } catch (err) {
      setApplyError(mapError(err))
    } finally {
      setSubmitting(false)
    }
  }

  const handleDeleteTemplate = async () => {
    if (!deleting) return
    setSubmitting(true)
    setFeedback(null)
    try {
      await availabilityApi.deleteMyTemplate(deleting.id)
      setDeleting(null)
      setFeedback({ severity: 'success', text: t('availability.templates.deleteSuccess') })
      await fetchTemplates()
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('availability.templates.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('availability.templates.subtitle')}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1}>
          <Button variant="outlined" component={RouterLink} to="/availability">
            {t('availability.templates.backToCalendar')}
          </Button>
          <Button
            variant="contained"
            disabled={myWeeks.length === 0}
            onClick={() => {
              setTemplateName('')
              setSourceWeekId(openWeeks[0]?.week.id ?? myWeeks[0]?.week.id ?? '')
              setCreateError(null)
              setCreateOpen(true)
            }}
          >
            {t('availability.templates.saveCurrentBtn')}
          </Button>
        </Stack>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Card variant="outlined">
        {myLoading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : myError ? (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button color="inherit" size="small" onClick={() => void fetchTemplates()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {t('availability.templates.loadError')}
            </Alert>
          </Box>
        ) : templates.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={700}>{t('availability.templates.emptyTitle')}</Typography>
            <Typography variant="body2" color="text.secondary">
              {t('availability.templates.emptyDesc')}
            </Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('availability.templates.colName')}</TableCell>
                  <TableCell>{t('availability.templates.colEntries')}</TableCell>
                  <TableCell>{t('availability.templates.colHours')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {templates.map((tpl) => (
                  <TableRow key={tpl.id}>
                    <TableCell>
                      <Typography fontWeight={600}>{tpl.nom}</Typography>
                    </TableCell>
                    <TableCell>
                      {t('availability.templates.entriesCount', { count: tpl.entries_count })}
                    </TableCell>
                    <TableCell>{formatHours(tpl.total_hores)}</TableCell>
                    <TableCell align="right">
                      <Stack direction="row" spacing={1} justifyContent="flex-end">
                        <Button
                          size="small"
                          variant="contained"
                          onClick={() => {
                            setApplying(tpl)
                            setTargetWeekId(openWeeks[0]?.week.id ?? '')
                            setApplyError(null)
                          }}
                        >
                          {t('availability.templates.applyBtn')}
                        </Button>
                        <Button
                          size="small"
                          variant="outlined"
                          color="error"
                          onClick={() => setDeleting(tpl)}
                        >
                          {t('availability.templates.deleteBtn')}
                        </Button>
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Card>

      {/* Create Template Dialog */}
      <Dialog open={createOpen} onClose={() => setCreateOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('availability.templates.createTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            {createError && <Alert severity="error">{createError}</Alert>}
            <TextField
              label={t('availability.templates.fieldName')}
              value={templateName}
              onChange={(e) => setTemplateName(e.target.value)}
              fullWidth
              required
              autoFocus
            />
            <FormControl size="small" fullWidth>
              <InputLabel id="tpl-source-label">{t('availability.templates.fieldWeek')}</InputLabel>
              <Select
                labelId="tpl-source-label"
                label={t('availability.templates.fieldWeek')}
                value={sourceWeekId}
                onChange={(e) => setSourceWeekId(e.target.value)}
              >
                {myWeeks.map((item) => (
                  <MenuItem key={item.week.id} value={item.week.id}>
                    {formatWeekRange(item.week.week_start)}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCreateOpen(false)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={submitting || !templateName.trim() || !sourceWeekId}
            onClick={() => void handleCreateTemplate()}
          >
            {t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Apply Template Dialog */}
      <Dialog open={Boolean(applying)} onClose={() => setApplying(null)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('availability.templates.applyTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            {applyError && <Alert severity="error">{applyError}</Alert>}
            {openWeeks.length === 0 ? (
              <Alert severity="info">{t('availability.templates.noOpenWeeks')}</Alert>
            ) : (
              <>
                <FormControl size="small" fullWidth>
                  <InputLabel id="tpl-target-label">
                    {t('availability.templates.applyTargetWeek')}
                  </InputLabel>
                  <Select
                    labelId="tpl-target-label"
                    label={t('availability.templates.applyTargetWeek')}
                    value={targetWeekId}
                    onChange={(e) => setTargetWeekId(e.target.value)}
                  >
                    {openWeeks.map((item) => (
                      <MenuItem key={item.week.id} value={item.week.id}>
                        {formatWeekRange(item.week.week_start)}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <Alert severity="warning">{t('availability.templates.applyWarn')}</Alert>
              </>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setApplying(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={submitting || !targetWeekId || openWeeks.length === 0}
            onClick={() => void handleApplyTemplate()}
          >
            {t('availability.templates.applyConfirm')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Delete Template Dialog */}
      <Dialog open={Boolean(deleting)} onClose={() => setDeleting(null)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('availability.templates.deleteTitle')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">
            {t('availability.templates.deleteMessage', { name: deleting?.nom ?? '' })}
          </Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleting(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            color="error"
            disabled={submitting}
            onClick={() => void handleDeleteTemplate()}
          >
            {t('availability.templates.deleteConfirm')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
