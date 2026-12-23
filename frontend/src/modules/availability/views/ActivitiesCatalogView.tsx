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
  FormControlLabel,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Switch,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { extractApiError } from '../../../api/client'
import { useAuthStore } from '../../auth/store'
import { availabilityApi, type Activity, type CronConfig, type DayIndex } from '../api'
import { CoachAvailabilityNav } from '../components/CoachAvailabilityNav'
import { DAY_INDICES } from '../utils'

const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/

export function ActivitiesCatalogView() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const isAdmin = user?.role === 'coach' && user.is_tenant_admin
  const daysFull = t('availability.daysFull', { returnObjects: true }) as string[]

  const [activities, setActivities] = useState<Activity[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  // Activity modal state
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<Activity | null>(null)
  const [nom, setNom] = useState('')
  const [color, setColor] = useState('#0d9488')
  const [icona, setIcona] = useState('')
  const [dialogError, setDialogError] = useState<string | null>(null)
  const [savingActivity, setSavingActivity] = useState(false)

  // Deactivate modal state
  const [deactivating, setDeactivating] = useState<Activity | null>(null)
  const [submittingDeactivate, setSubmittingDeactivate] = useState(false)

  // Cron state
  const [cron, setCron] = useState<CronConfig>({
    activat: false,
    dia_setmana: 4,
    hora: '18:00',
    timezone: 'Europe/Madrid',
  })
  const [savingCron, setSavingCron] = useState(false)

  const loadData = useCallback(async () => {
    setLoading(true)
    setError(false)
    try {
      const [actsRes, cronRes] = await Promise.all([
        availabilityApi.listActivities(),
        availabilityApi.getCronConfig(),
      ])
      setActivities(actsRes.items)
      setCron(cronRes)
    } catch {
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadData()
  }, [loadData])

  const mapError = (err: unknown) => {
    const apiErr = extractApiError(err)
    return t(`availability.errors.${apiErr.code}`, {
      defaultValue: t('availability.errors.generic'),
    })
  }

  const openCreate = () => {
    setEditing(null)
    setNom('')
    setColor('#0d9488')
    setIcona('')
    setDialogError(null)
    setDialogOpen(true)
  }

  const openEdit = (activity: Activity) => {
    setEditing(activity)
    setNom(activity.nom)
    setColor(activity.color)
    setIcona(activity.icona ?? '')
    setDialogError(null)
    setDialogOpen(true)
  }

  const handleSaveActivity = async () => {
    const trimmedNom = nom.trim()
    if (!trimmedNom || trimmedNom.length > 60) {
      setDialogError(t('availability.activities.invalidName'))
      return
    }
    if (!HEX_COLOR_RE.test(color.trim())) {
      setDialogError(t('availability.activities.invalidColor'))
      return
    }
    setSavingActivity(true)
    setDialogError(null)
    try {
      const trimmedIcon = icona.trim()
      if (editing) {
        await availabilityApi.updateActivity(editing.id, {
          nom: trimmedNom,
          color: color.trim(),
          icona: trimmedIcon || null,
        })
      } else {
        await availabilityApi.createActivity({
          nom: trimmedNom,
          color: color.trim(),
          icona: trimmedIcon || null,
        })
      }
      setDialogOpen(false)
      setFeedback({ severity: 'success', text: t('availability.activities.saved') })
      await loadData()
    } catch (err) {
      setDialogError(mapError(err))
    } finally {
      setSavingActivity(false)
    }
  }

  const handleMove = async (index: number, delta: -1 | 1) => {
    const target = index + delta
    if (target < 0 || target >= activities.length) return
    const next = [...activities]
    const [moved] = next.splice(index, 1)
    next.splice(target, 0, moved)
    try {
      await availabilityApi.reorderActivities(next.map((a) => a.id))
      setActivities(next.map((a, idx) => ({ ...a, ordre: idx })))
      setFeedback({ severity: 'success', text: t('availability.activities.reordered') })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    }
  }

  const handleConfirmDeactivate = async () => {
    if (!deactivating) return
    setSubmittingDeactivate(true)
    try {
      await availabilityApi.deactivateActivity(deactivating.id)
      setDeactivating(null)
      setFeedback({ severity: 'success', text: t('availability.activities.deactivated') })
      await loadData()
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    } finally {
      setSubmittingDeactivate(false)
    }
  }

  const handleReactivate = async (activity: Activity) => {
    try {
      await availabilityApi.reactivateActivity(activity.id)
      setFeedback({ severity: 'success', text: t('availability.activities.reactivated') })
      await loadData()
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    }
  }

  const handleSaveCron = async () => {
    setSavingCron(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.updateCronConfig({
        activat: cron.activat,
        dia_setmana: cron.dia_setmana,
        hora: cron.hora,
      })
      setCron(updated)
      setFeedback({ severity: 'success', text: t('availability.activities.cronSaved') })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    } finally {
      setSavingCron(false)
    }
  }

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
            {t('availability.activities.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('availability.activities.subtitle')}
          </Typography>
        </Box>
        {isAdmin && (
          <Button variant="contained" onClick={openCreate}>
            {t('availability.activities.newBtn')}
          </Button>
        )}
      </Stack>

      {!isAdmin && (
        <Alert severity="info" sx={{ mb: 2 }}>
          {t('availability.activities.readOnlyBanner')}
        </Alert>
      )}

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      {loading ? (
        <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      ) : error ? (
        <Alert
          severity="error"
          action={
            <Button color="inherit" size="small" onClick={() => void loadData()}>
              {t('common.retry')}
            </Button>
          }
        >
          {t('availability.activities.loadError')}
        </Alert>
      ) : (
        <>
          <Card variant="outlined" sx={{ mb: 4 }}>
            {activities.length === 0 ? (
              <Box sx={{ p: 4, textAlign: 'center' }}>
                <Typography fontWeight={700}>{t('availability.activities.emptyTitle')}</Typography>
                <Typography variant="body2" color="text.secondary">
                  {t('availability.activities.emptyDesc')}
                </Typography>
              </Box>
            ) : (
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>{t('availability.activities.colName')}</TableCell>
                      <TableCell>{t('availability.activities.colColor')}</TableCell>
                      <TableCell>{t('availability.activities.colIcon')}</TableCell>
                      <TableCell>{t('availability.activities.colOrder')}</TableCell>
                      <TableCell>{t('availability.activities.colStatus')}</TableCell>
                      {isAdmin && <TableCell align="right">{t('common.actions')}</TableCell>}
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {activities.map((act, index) => (
                      <TableRow key={act.id} sx={{ opacity: act.activa ? 1 : 0.65 }}>
                        <TableCell>
                          <Typography fontWeight={600}>{act.nom}</Typography>
                        </TableCell>
                        <TableCell>
                          <Stack direction="row" spacing={1} alignItems="center">
                            <Box
                              sx={{
                                width: 12,
                                height: 12,
                                borderRadius: '50%',
                                bgcolor: act.color,
                                border: '1px solid',
                                borderColor: 'divider',
                              }}
                            />
                            <Typography variant="body2" fontFamily="monospace">
                              {act.color}
                            </Typography>
                          </Stack>
                        </TableCell>
                        <TableCell>{act.icona || '—'}</TableCell>
                        <TableCell>{act.ordre}</TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            color={act.activa ? 'success' : 'default'}
                            label={
                              act.activa
                                ? t('availability.status.activa')
                                : t('availability.status.inactiva')
                            }
                          />
                        </TableCell>
                        {isAdmin && (
                          <TableCell align="right">
                            <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                              <Button
                                size="small"
                                variant="outlined"
                                disabled={index === 0}
                                onClick={() => void handleMove(index, -1)}
                              >
                                {t('availability.activities.moveUp')}
                              </Button>
                              <Button
                                size="small"
                                variant="outlined"
                                disabled={index === activities.length - 1}
                                onClick={() => void handleMove(index, 1)}
                              >
                                {t('availability.activities.moveDown')}
                              </Button>
                              <Button size="small" variant="outlined" onClick={() => openEdit(act)}>
                                {t('common.edit')}
                              </Button>
                              {act.activa ? (
                                <Button
                                  size="small"
                                  variant="outlined"
                                  color="error"
                                  onClick={() => setDeactivating(act)}
                                >
                                  {t('availability.activities.deactivate')}
                                </Button>
                              ) : (
                                <Button
                                  size="small"
                                  variant="outlined"
                                  onClick={() => void handleReactivate(act)}
                                >
                                  {t('availability.activities.reactivate')}
                                </Button>
                              )}
                            </Stack>
                          </TableCell>
                        )}
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            )}
          </Card>

          <Typography
            variant="overline"
            color="text.secondary"
            fontWeight={700}
            sx={{ display: 'block', mb: 1 }}
          >
            {t('availability.activities.cronTitle')}
          </Typography>
          <Card variant="outlined" sx={{ p: 3 }}>
            <Stack
              direction={{ xs: 'column', md: 'row' }}
              spacing={2}
              alignItems={{ xs: 'stretch', md: 'center' }}
            >
              <FormControlLabel
                control={
                  <Switch
                    checked={cron.activat}
                    disabled={!isAdmin}
                    onChange={(e) => setCron((prev) => ({ ...prev, activat: e.target.checked }))}
                  />
                }
                label={t('availability.activities.cronEnabled')}
              />
              <FormControl size="small" sx={{ minWidth: 170 }} disabled={!isAdmin}>
                <InputLabel id="cron-day-label">{t('availability.activities.cronDay')}</InputLabel>
                <Select
                  labelId="cron-day-label"
                  label={t('availability.activities.cronDay')}
                  value={cron.dia_setmana}
                  onChange={(e) =>
                    setCron((prev) => ({
                      ...prev,
                      dia_setmana: Number(e.target.value) as DayIndex,
                    }))
                  }
                >
                  {DAY_INDICES.map((d) => (
                    <MenuItem key={d} value={d}>
                      {daysFull[d]}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <TextField
                size="small"
                type="time"
                label={t('availability.activities.cronTime')}
                value={cron.hora}
                disabled={!isAdmin}
                onChange={(e) => setCron((prev) => ({ ...prev, hora: e.target.value }))}
                InputLabelProps={{ shrink: true }}
              />
              <TextField
                size="small"
                label={t('availability.activities.cronTimezone')}
                value={t('availability.activities.cronTimezoneFixed')}
                disabled
              />
            </Stack>
            {isAdmin && (
              <Box sx={{ mt: 2 }}>
                <Button
                  variant="contained"
                  size="small"
                  disabled={savingCron}
                  onClick={() => void handleSaveCron()}
                >
                  {t('availability.activities.cronSave')}
                </Button>
              </Box>
            )}
          </Card>
        </>
      )}

      {/* Create / Edit Activity Dialog */}
      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>
          {editing
            ? t('availability.activities.editTitle')
            : t('availability.activities.createTitle')}
        </DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            {dialogError && <Alert severity="error">{dialogError}</Alert>}
            <TextField
              label={t('availability.activities.fieldName')}
              value={nom}
              onChange={(e) => setNom(e.target.value)}
              fullWidth
              required
              autoFocus
            />
            <TextField
              label={t('availability.activities.fieldColor')}
              value={color}
              onChange={(e) => setColor(e.target.value)}
              fullWidth
              required
              placeholder="#0d9488"
            />
            <TextField
              label={t('availability.activities.fieldIcon')}
              value={icona}
              onChange={(e) => setIcona(e.target.value)}
              fullWidth
              placeholder="🏃"
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDialogOpen(false)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={savingActivity}
            onClick={() => void handleSaveActivity()}
          >
            {t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Deactivate Confirmation Dialog */}
      <Dialog
        open={Boolean(deactivating)}
        onClose={() => setDeactivating(null)}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>{t('availability.activities.deactivateTitle')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">
            {t('availability.activities.deactivateMessage', { name: deactivating?.nom ?? '' })}
          </Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivating(null)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            color="error"
            disabled={submittingDeactivate}
            onClick={() => void handleConfirmDeactivate()}
          >
            {t('availability.activities.confirmDeactivate')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
