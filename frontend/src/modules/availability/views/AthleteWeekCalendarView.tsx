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
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { availabilityApi, type Activity, type DayIndex, type Entry, type EntryView } from '../api'
import { useAvailabilityStore } from '../store'
import {
  DAY_INDICES,
  formatHours,
  formatWeekRange,
  groupEntriesByDay,
  isValidHalfHourStep,
  sumDayHours,
} from '../utils'

interface SlotFormState {
  editIndex: number | null // index in currentMyWeek.entries
  dia: DayIndex
  activitatId: string
  durada: string
  notes: string
}

export function AthleteWeekCalendarView() {
  const { t } = useTranslation()
  const daysShort = t('availability.daysShort', { returnObjects: true }) as string[]
  const daysFull = t('availability.daysFull', { returnObjects: true }) as string[]

  const {
    myWeeks,
    selectedWeekId,
    currentMyWeek,
    myLoading,
    myError,
    fetchMyWeeks,
    setSelectedWeekId,
    fetchMyWeek,
    setCurrentMyWeek,
  } = useAvailabilityStore()

  const [activities, setActivities] = useState<Activity[]>([])
  const [notesDraft, setNotesDraft] = useState('')
  const [saving, setSaving] = useState(false)
  const [feedback, setFeedback] = useState<{
    severity: 'success' | 'info' | 'warning' | 'error'
    text: string
  } | null>(null)

  // Slot dialog state
  const [slotForm, setSlotForm] = useState<SlotFormState | null>(null)
  const [slotError, setSlotError] = useState<string | null>(null)

  // Copy day dialog state
  const [copyOpen, setCopyOpen] = useState(false)
  const [copyFrom, setCopyFrom] = useState<DayIndex>(0)
  const [copyTargets, setCopyTargets] = useState<DayIndex[]>([])
  const [copyError, setCopyError] = useState<string | null>(null)

  const loadInitial = async () => {
    const [weeksList, actsRes] = await Promise.all([
      fetchMyWeeks(),
      availabilityApi.listActivities(true).catch(() => ({ items: [] as Activity[] })),
    ])
    setActivities(actsRes.items)
    if (weeksList.length === 0) return
    const currentValid = weeksList.some((w) => w.week.id === selectedWeekId)
    if (!currentValid) {
      const openFirst = weeksList.find((w) => w.week.estat === 'oberta')
      setSelectedWeekId((openFirst ?? weeksList[0]).week.id)
    }
  }

  useEffect(() => {
    void loadInitial()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    if (!selectedWeekId) return
    void fetchMyWeek(selectedWeekId)
  }, [selectedWeekId, fetchMyWeek])

  useEffect(() => {
    setNotesDraft(currentMyWeek?.notes_generals ?? '')
  }, [currentMyWeek?.week.id, currentMyWeek?.notes_generals])

  const mapError = (err: unknown) => {
    const apiErr = extractApiError(err)
    return t(`availability.errors.${apiErr.code}`, {
      defaultValue: t('availability.errors.generic'),
    })
  }

  const toEntryPayload = (views: EntryView[]): Entry[] =>
    views.map((v) => ({
      dia: v.dia,
      ordre: v.ordre,
      activitat_id: v.activitat_id,
      durada_hores: v.durada_hores,
      notes: v.notes ?? null,
    }))

  const persistWeek = async (entries: Entry[], notes: string | null) => {
    if (!currentMyWeek) return false
    const wasCompleted = currentMyWeek.estat_atleta === 'completada'
    setSaving(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.saveMyWeek(currentMyWeek.week.id, {
        entries,
        notes_generals: notes,
      })
      setCurrentMyWeek(updated)
      setFeedback({
        severity: wasCompleted ? 'info' : 'success',
        text: wasCompleted
          ? t('availability.calendar.revertedToDraft')
          : t('availability.calendar.savedOk'),
      })
      return true
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
      return false
    } finally {
      setSaving(false)
    }
  }

  const openAddSlot = (dia: DayIndex) => {
    setSlotError(null)
    setSlotForm({
      editIndex: null,
      dia,
      activitatId: activities[0]?.id ?? '',
      durada: '1',
      notes: '',
    })
  }

  const openEditSlot = (entry: EntryView) => {
    if (!currentMyWeek) return
    const idx = currentMyWeek.entries.indexOf(entry)
    setSlotError(null)
    setSlotForm({
      editIndex: idx,
      dia: entry.dia as DayIndex,
      activitatId: entry.activitat_id,
      durada: String(entry.durada_hores),
      notes: entry.notes ?? '',
    })
  }

  const handleSaveSlot = async () => {
    if (!slotForm || !currentMyWeek) return
    const parsedDurada = Number(slotForm.durada.replace(',', '.'))
    if (!isValidHalfHourStep(parsedDurada)) {
      setSlotError(t('availability.errors.INVALID_DURATION'))
      return
    }
    if (!slotForm.activitatId) {
      setSlotError(t('availability.errors.INACTIVE_ACTIVITY'))
      return
    }

    const list = toEntryPayload(currentMyWeek.entries)
    const nextEntry: Entry = {
      dia: slotForm.dia,
      ordre:
        slotForm.editIndex !== null
          ? list[slotForm.editIndex].ordre
          : list.filter((e) => e.dia === slotForm.dia).length,
      activitat_id: slotForm.activitatId,
      durada_hores: parsedDurada,
      notes: slotForm.notes.trim() || null,
    }
    if (slotForm.editIndex !== null) {
      list[slotForm.editIndex] = nextEntry
    } else {
      list.push(nextEntry)
    }
    if (sumDayHours(list, slotForm.dia) > 24) {
      setSlotError(t('availability.errors.DAY_HOURS_EXCEEDED'))
      return
    }

    const ok = await persistWeek(list, currentMyWeek.notes_generals ?? null)
    if (ok) {
      setSlotForm(null)
    } else {
      setSlotError(t('availability.errors.generic'))
    }
  }

  const handleDeleteSlot = async () => {
    if (!slotForm || slotForm.editIndex === null || !currentMyWeek) return
    const list = toEntryPayload(currentMyWeek.entries)
    list.splice(slotForm.editIndex, 1)
    const ok = await persistWeek(list, currentMyWeek.notes_generals ?? null)
    if (ok) setSlotForm(null)
  }

  const handleMoveSlot = async (entry: EntryView, delta: -1 | 1) => {
    if (!currentMyWeek) return
    const dayEntries = currentMyWeek.entries
      .filter((e) => e.dia === entry.dia)
      .sort((a, b) => a.ordre - b.ordre)
    const pos = dayEntries.indexOf(entry)
    const target = pos + delta
    if (pos < 0 || target < 0 || target >= dayEntries.length) return
    const reordered = [...dayEntries]
    const [moved] = reordered.splice(pos, 1)
    reordered.splice(target, 0, moved)

    const others = currentMyWeek.entries.filter((e) => e.dia !== entry.dia)
    const next: Entry[] = [
      ...toEntryPayload(others),
      ...reordered.map((v, idx) => ({
        dia: v.dia,
        ordre: idx,
        activitat_id: v.activitat_id,
        durada_hores: v.durada_hores,
        notes: v.notes ?? null,
      })),
    ]
    await persistWeek(next, currentMyWeek.notes_generals ?? null)
  }

  const handleToggleStatus = async () => {
    if (!currentMyWeek) return
    const nextStatus = currentMyWeek.estat_atleta === 'completada' ? 'esborrany' : 'completada'
    setSaving(true)
    setFeedback(null)
    try {
      const updated = await availabilityApi.setMyWeekStatus(currentMyWeek.week.id, nextStatus)
      setCurrentMyWeek(updated)
      setFeedback({
        severity: 'success',
        text:
          nextStatus === 'completada'
            ? t('availability.calendar.completedOk')
            : t('availability.calendar.draftOk'),
      })
    } catch (err) {
      setFeedback({ severity: 'error', text: mapError(err) })
    } finally {
      setSaving(false)
    }
  }

  const handleCopyDay = async () => {
    if (!currentMyWeek || copyTargets.length === 0) return
    const wasCompleted = currentMyWeek.estat_atleta === 'completada'
    setSaving(true)
    setCopyError(null)
    try {
      const updated = await availabilityApi.copyMyDay(currentMyWeek.week.id, copyFrom, copyTargets)
      setCurrentMyWeek(updated)
      setCopyOpen(false)
      setFeedback({
        severity: wasCompleted ? 'info' : 'success',
        text: wasCompleted
          ? t('availability.calendar.revertedToDraft')
          : t('availability.calendar.copySuccess'),
      })
    } catch (err) {
      setCopyError(mapError(err))
    } finally {
      setSaving(false)
    }
  }

  const toggleCopyTarget = (day: DayIndex) => {
    setCopyTargets((prev) => (prev.includes(day) ? prev.filter((d) => d !== day) : [...prev, day]))
  }

  const isClosed = currentMyWeek?.week.estat === 'tancada'
  const grouped = groupEntriesByDay(currentMyWeek?.entries ?? [])

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', md: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', md: 'center' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('availability.calendar.title')}
          </Typography>
          {currentMyWeek && (
            <Typography variant="body2" color="text.secondary">
              {t('availability.calendar.subtitle', {
                range: formatWeekRange(currentMyWeek.week.week_start),
              })}
            </Typography>
          )}
        </Box>
        <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap alignItems="center">
          {myWeeks.length > 0 && (
            <FormControl size="small" sx={{ minWidth: 230 }}>
              <InputLabel id="my-week-label">{t('availability.calendar.weekSelect')}</InputLabel>
              <Select
                labelId="my-week-label"
                label={t('availability.calendar.weekSelect')}
                value={
                  myWeeks.some((item) => item.week.id === selectedWeekId) ? selectedWeekId : ''
                }
                onChange={(e) => setSelectedWeekId(e.target.value)}
              >
                {myWeeks.map((item) => (
                  <MenuItem key={item.week.id} value={item.week.id}>
                    {formatWeekRange(item.week.week_start)} (
                    {t(`availability.status.${item.week.estat}`)})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          )}
          <Button variant="outlined" component={RouterLink} to="/availability/templates">
            {t('availability.calendar.templatesBtn')}
          </Button>
          {currentMyWeek && !isClosed && (
            <Button variant="contained" disabled={saving} onClick={() => void handleToggleStatus()}>
              {currentMyWeek.estat_atleta === 'completada'
                ? t('availability.calendar.markDraft')
                : t('availability.calendar.markCompleted')}
            </Button>
          )}
        </Stack>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      {myLoading && !currentMyWeek ? (
        <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      ) : myError ? (
        <Alert
          severity="error"
          action={
            <Button
              color="inherit"
              size="small"
              onClick={() =>
                selectedWeekId ? void fetchMyWeek(selectedWeekId) : void loadInitial()
              }
            >
              {t('common.retry')}
            </Button>
          }
        >
          {t('availability.calendar.loadError')}
        </Alert>
      ) : myWeeks.length === 0 ? (
        <Card variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
          <Typography fontWeight={700}>{t('availability.calendar.emptyWeeksTitle')}</Typography>
          <Typography variant="body2" color="text.secondary">
            {t('availability.calendar.emptyWeeksDesc')}
          </Typography>
        </Card>
      ) : currentMyWeek ? (
        <>
          {isClosed ? (
            <Alert
              severity="error"
              sx={{ mb: 2 }}
              action={<Chip size="small" label={t('availability.status.tancada')} />}
            >
              {t('availability.calendar.closedBanner')}
            </Alert>
          ) : (
            <Alert
              severity="info"
              sx={{ mb: 2 }}
              action={
                <Button
                  size="small"
                  variant="outlined"
                  onClick={() => {
                    setCopyFrom(0)
                    setCopyTargets([])
                    setCopyError(null)
                    setCopyOpen(true)
                  }}
                >
                  {t('availability.calendar.copyDayBtn')}
                </Button>
              }
            >
              <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
                <Chip
                  size="small"
                  color={currentMyWeek.estat_atleta === 'completada' ? 'success' : 'info'}
                  label={t(`availability.status.${currentMyWeek.estat_atleta}`)}
                />
                <span>{t('availability.calendar.statusHint')}</span>
              </Stack>
            </Alert>
          )}

          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: {
                xs: '1fr',
                sm: 'repeat(2, 1fr)',
                md: 'repeat(4, 1fr)',
                lg: 'repeat(7, 1fr)',
              },
              gap: 1.5,
              opacity: isClosed ? 0.65 : 1,
            }}
          >
            {DAY_INDICES.map((dia) => {
              const daySlots = grouped[dia]
              const totalHours = sumDayHours(currentMyWeek.entries, dia)
              return (
                <Card
                  key={dia}
                  variant="outlined"
                  sx={{ p: 1.25, minHeight: 190, display: 'flex', flexDirection: 'column' }}
                >
                  <Stack
                    direction="row"
                    justifyContent="space-between"
                    alignItems="center"
                    sx={{ mb: 1 }}
                  >
                    <Typography variant="caption" fontWeight={700} color="text.secondary">
                      {daysShort[dia].toUpperCase()}
                    </Typography>
                    <Typography variant="caption" fontWeight={600} color="text.secondary">
                      {formatHours(totalHours)}
                    </Typography>
                  </Stack>

                  <Stack spacing={0.75} sx={{ flexGrow: 1 }}>
                    {daySlots.map((slot, idx) => (
                      <Box
                        key={`${dia}-${slot.ordre}-${slot.activitat_id}-${idx}`}
                        sx={{
                          borderLeft: '4px solid',
                          borderLeftColor: slot.activitat_color,
                          bgcolor: 'action.hover',
                          borderRadius: 1,
                          p: 0.75,
                        }}
                      >
                        <Typography variant="caption" fontWeight={700} display="block">
                          {slot.activitat_icona ? `${slot.activitat_icona} ` : ''}
                          {slot.activitat_nom}
                        </Typography>
                        <Typography variant="caption" color="text.secondary" display="block">
                          {formatHours(slot.durada_hores)}
                        </Typography>
                        {slot.notes && (
                          <Typography variant="caption" color="text.secondary" display="block">
                            {slot.notes}
                          </Typography>
                        )}
                        {!isClosed && (
                          <Stack direction="row" spacing={0.5} sx={{ mt: 0.5 }} flexWrap="wrap">
                            <Button
                              size="small"
                              sx={{ minWidth: 0, px: 0.5, fontSize: 11 }}
                              onClick={() => openEditSlot(slot)}
                            >
                              {t('common.edit')}
                            </Button>
                            <Button
                              size="small"
                              disabled={idx === 0 || saving}
                              sx={{ minWidth: 0, px: 0.5, fontSize: 11 }}
                              onClick={() => void handleMoveSlot(slot, -1)}
                              aria-label={t('availability.calendar.moveUp')}
                            >
                              ↑
                            </Button>
                            <Button
                              size="small"
                              disabled={idx === daySlots.length - 1 || saving}
                              sx={{ minWidth: 0, px: 0.5, fontSize: 11 }}
                              onClick={() => void handleMoveSlot(slot, 1)}
                              aria-label={t('availability.calendar.moveDown')}
                            >
                              ↓
                            </Button>
                          </Stack>
                        )}
                      </Box>
                    ))}
                  </Stack>

                  {!isClosed && (
                    <Button
                      size="small"
                      variant="outlined"
                      fullWidth
                      sx={{ mt: 1, borderStyle: 'dashed' }}
                      onClick={() => openAddSlot(dia)}
                    >
                      {t('availability.calendar.addSlot')}
                    </Button>
                  )}
                </Card>
              )
            })}
          </Box>

          <Card variant="outlined" sx={{ p: 2, mt: 2 }}>
            <TextField
              label={t('availability.calendar.generalNotes')}
              value={notesDraft}
              onChange={(e) => setNotesDraft(e.target.value)}
              fullWidth
              multiline
              minRows={2}
              disabled={isClosed}
            />
            {!isClosed && (
              <Box sx={{ mt: 1.5 }}>
                <Button
                  size="small"
                  variant="contained"
                  disabled={saving}
                  onClick={() =>
                    void persistWeek(
                      toEntryPayload(currentMyWeek.entries),
                      notesDraft.trim() || null,
                    )
                  }
                >
                  {t('availability.calendar.saveNotes')}
                </Button>
              </Box>
            )}
          </Card>
        </>
      ) : null}

      {/* Add / Edit Slot Dialog */}
      <Dialog open={Boolean(slotForm)} onClose={() => setSlotForm(null)} maxWidth="xs" fullWidth>
        <DialogTitle>
          {slotForm?.editIndex !== null
            ? t('availability.calendar.slotEditTitle')
            : t('availability.calendar.slotCreateTitle')}
        </DialogTitle>
        <DialogContent>
          {slotForm && (
            <Stack spacing={2} sx={{ mt: 1 }}>
              {slotError && <Alert severity="error">{slotError}</Alert>}
              <FormControl size="small" fullWidth>
                <InputLabel id="slot-day-label">{t('availability.calendar.slotDay')}</InputLabel>
                <Select
                  labelId="slot-day-label"
                  label={t('availability.calendar.slotDay')}
                  value={slotForm.dia}
                  onChange={(e) =>
                    setSlotForm({ ...slotForm, dia: Number(e.target.value) as DayIndex })
                  }
                >
                  {DAY_INDICES.map((d) => (
                    <MenuItem key={d} value={d}>
                      {daysFull[d]}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>

              <FormControl size="small" fullWidth>
                <InputLabel id="slot-act-label">
                  {t('availability.calendar.slotActivity')}
                </InputLabel>
                <Select
                  labelId="slot-act-label"
                  label={t('availability.calendar.slotActivity')}
                  value={slotForm.activitatId}
                  onChange={(e) => setSlotForm({ ...slotForm, activitatId: e.target.value })}
                >
                  {activities.map((a) => (
                    <MenuItem key={a.id} value={a.id}>
                      {a.icona ? `${a.icona} ` : ''}
                      {a.nom}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>

              <TextField
                size="small"
                type="number"
                label={t('availability.calendar.slotDuration')}
                value={slotForm.durada}
                onChange={(e) => setSlotForm({ ...slotForm, durada: e.target.value })}
                inputProps={{ step: 0.5, min: 0.5, max: 24 }}
                helperText={t('availability.calendar.slotDurationHelper')}
                fullWidth
              />

              <TextField
                size="small"
                label={t('availability.calendar.slotNotes')}
                value={slotForm.notes}
                onChange={(e) => setSlotForm({ ...slotForm, notes: e.target.value })}
                fullWidth
                multiline
                minRows={2}
              />
            </Stack>
          )}
        </DialogContent>
        <DialogActions>
          {slotForm?.editIndex !== null && (
            <Button
              color="error"
              disabled={saving}
              onClick={() => void handleDeleteSlot()}
              sx={{ mr: 'auto' }}
            >
              {t('availability.calendar.slotDelete')}
            </Button>
          )}
          <Button onClick={() => setSlotForm(null)}>{t('common.cancel')}</Button>
          <Button variant="contained" disabled={saving} onClick={() => void handleSaveSlot()}>
            {t('availability.calendar.slotSave')}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Copy Day Dialog */}
      <Dialog open={copyOpen} onClose={() => setCopyOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('availability.calendar.copyTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            {copyError && <Alert severity="error">{copyError}</Alert>}
            <FormControl size="small" fullWidth>
              <InputLabel id="copy-from-label">{t('availability.calendar.copyFrom')}</InputLabel>
              <Select
                labelId="copy-from-label"
                label={t('availability.calendar.copyFrom')}
                value={copyFrom}
                onChange={(e) => {
                  const next = Number(e.target.value) as DayIndex
                  setCopyFrom(next)
                  setCopyTargets((prev) => prev.filter((d) => d !== next))
                }}
              >
                {DAY_INDICES.map((d) => (
                  <MenuItem key={d} value={d}>
                    {daysFull[d]}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <Box>
              <Typography variant="caption" fontWeight={700} color="text.secondary">
                {t('availability.calendar.copyToLabel')}
              </Typography>
              <Stack direction="row" spacing={0.75} flexWrap="wrap" useFlexGap sx={{ mt: 1 }}>
                {DAY_INDICES.filter((d) => d !== copyFrom).map((d) => (
                  <Chip
                    key={d}
                    label={daysShort[d]}
                    clickable
                    color={copyTargets.includes(d) ? 'primary' : 'default'}
                    variant={copyTargets.includes(d) ? 'filled' : 'outlined'}
                    onClick={() => toggleCopyTarget(d)}
                  />
                ))}
              </Stack>
            </Box>

            <Alert severity="warning">{t('availability.calendar.copyWarn')}</Alert>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCopyOpen(false)}>{t('common.cancel')}</Button>
          <Button
            variant="contained"
            disabled={saving || copyTargets.length === 0}
            onClick={() => void handleCopyDay()}
          >
            {t('availability.calendar.copyConfirm')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
