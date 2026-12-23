import DownloadIcon from '@mui/icons-material/Download'
import OpenInNewIcon from '@mui/icons-material/OpenInNew'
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
  FormControl,
  FormControlLabel,
  Grid2,
  InputLabel,
  LinearProgress,
  Link,
  MenuItem,
  Paper,
  Select,
  Stack,
  Typography,
} from '@mui/material'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { useAuthStore } from '../../auth/store'
import { clubApi, type ClubParticipant } from '../api'
import { ElevationProfileChart } from '../components/ElevationProfileChart'
import { GpxMapView } from '../components/GpxMapView'
import { extractApiErrorCode, useClubStore } from '../store'

function isSafeHttpUrl(url?: string | null): boolean {
  if (!url) return false
  return url.startsWith('https://') || url.startsWith('http://')
}

export function ClubEventDetailView() {
  const { t, i18n } = useTranslation()
  const { eventId } = useParams<{ eventId: string }>()
  const user = useAuthStore((s) => s.user)
  const isCoach = user?.role === 'coach'

  const event = useClubStore((s) => s.currentEvent)
  const loadingDetail = useClubStore((s) => s.loadingDetail)
  const detailNotFound = useClubStore((s) => s.detailNotFound)
  const registrations = useClubStore((s) => s.registrations)
  const tracksByModality = useClubStore((s) => s.tracksByModality)
  const fetchEventDetail = useClubStore((s) => s.fetchEventDetail)
  const fetchRegistrations = useClubStore((s) => s.fetchRegistrations)
  const fetchModalityTrack = useClubStore((s) => s.fetchModalityTrack)
  const resetDetail = useClubStore((s) => s.resetDetail)

  const [selectedModalityId, setSelectedModalityId] = useState('')
  const [compareAll, setCompareAll] = useState(false)
  const [regModalityId, setRegModalityId] = useState('')
  const [filterModalityId, setFilterModalityId] = useState('')
  const [actionError, setActionError] = useState<string | null>(null)
  const [busyAction, setBusyAction] = useState(false)

  const [coachDialogParticipant, setCoachDialogParticipant] = useState<ClubParticipant | null>(null)
  const [coachNewModalityId, setCoachNewModalityId] = useState('')

  useEffect(() => {
    if (!eventId) return
    void fetchEventDetail(eventId)
    void fetchRegistrations(eventId)
    return () => resetDetail()
  }, [eventId, fetchEventDetail, fetchRegistrations, resetDetail])

  useEffect(() => {
    if (!event || event.modalities.length === 0) return
    if (!selectedModalityId || !event.modalities.some((m) => m.id === selectedModalityId)) {
      setSelectedModalityId(event.modalities[0].id)
    }
  }, [event, selectedModalityId])

  useEffect(() => {
    if (!event || event.modalities.length === 0) return
    const preferred = event.my_registration?.modality_id ?? event.modalities[0].id
    setRegModalityId(preferred)
  }, [event])

  useEffect(() => {
    if (!event || !eventId) return
    const modsToLoad = compareAll
      ? event.modalities.filter((m) => m.has_gpx)
      : event.modalities.filter((m) => m.id === selectedModalityId && m.has_gpx)
    modsToLoad.forEach((m) => {
      void fetchModalityTrack(eventId, m.id)
    })
  }, [event, eventId, selectedModalityId, compareAll, fetchModalityTrack])

  const activeModality = useMemo(
    () => event?.modalities.find((m) => m.id === selectedModalityId) ?? null,
    [event, selectedModalityId],
  )

  const visibleTracks = useMemo(() => {
    if (!event) return []
    const ids = compareAll
      ? event.modalities.map((m) => m.id)
      : selectedModalityId
        ? [selectedModalityId]
        : []
    return ids
      .map((id) => tracksByModality[id])
      .filter((tr): tr is NonNullable<typeof tr> => Boolean(tr))
  }, [event, compareAll, selectedModalityId, tracksByModality])

  const activeTrack = selectedModalityId ? tracksByModality[selectedModalityId] : undefined

  const refreshAll = async () => {
    if (!eventId) return
    await Promise.all([
      fetchEventDetail(eventId),
      fetchRegistrations(eventId, filterModalityId || undefined),
    ])
  }

  const handleRegister = async () => {
    if (!eventId || !regModalityId) return
    setBusyAction(true)
    setActionError(null)
    try {
      await clubApi.registerMe(eventId, regModalityId)
      await refreshAll()
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    } finally {
      setBusyAction(false)
    }
  }

  const handleChangeMyModality = async () => {
    if (!eventId || !regModalityId) return
    setBusyAction(true)
    setActionError(null)
    try {
      await clubApi.updateMyRegistration(eventId, regModalityId)
      await refreshAll()
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    } finally {
      setBusyAction(false)
    }
  }

  const handleCancelMyRegistration = async () => {
    if (!eventId) return
    setBusyAction(true)
    setActionError(null)
    try {
      await clubApi.cancelMyRegistration(eventId)
      await refreshAll()
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    } finally {
      setBusyAction(false)
    }
  }

  const handleFilterParticipants = (modId: string) => {
    setFilterModalityId(modId)
    if (eventId) void fetchRegistrations(eventId, modId || undefined)
  }

  const handleCoachChangeModality = async () => {
    if (!eventId || !coachDialogParticipant || !coachNewModalityId) return
    setActionError(null)
    try {
      await clubApi.coachUpdateRegistration(eventId, coachDialogParticipant.id, coachNewModalityId)
      setCoachDialogParticipant(null)
      await refreshAll()
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    }
  }

  const handleCoachRemoveParticipant = async (registrationId: string) => {
    if (!eventId) return
    setActionError(null)
    try {
      await clubApi.coachRemoveRegistration(eventId, registrationId)
      await refreshAll()
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    }
  }

  const handleDownloadGpx = async () => {
    if (!eventId || !activeModality) return
    try {
      const blob = await clubApi.downloadModalityGpx(eventId, activeModality.id)
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = activeModality.gpx_filename ?? 'track.gpx'
      a.click()
      URL.revokeObjectURL(url)
    } catch (err) {
      setActionError(extractApiErrorCode(err))
    }
  }

  if (loadingDetail) {
    return (
      <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Box>
    )
  }

  if (detailNotFound || !event) {
    return (
      <Container maxWidth="sm" sx={{ py: 8 }}>
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography variant="h6" fontWeight={700} color="error" gutterBottom>
            {t('club.detail.notFoundTitle')}
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
            {t('club.detail.notFoundBody')}
          </Typography>
          <Button component={RouterLink} to="/club" variant="contained">
            {t('club.backToList')}
          </Button>
        </Paper>
      </Container>
    )
  }

  const isFull =
    event.limit_places !== null &&
    event.limit_places !== undefined &&
    event.registrations_count >= event.limit_places
  const pct =
    event.limit_places && event.limit_places > 0
      ? Math.min(100, Math.round((event.registrations_count / event.limit_places) * 100))
      : 0

  const formattedDate = new Intl.DateTimeFormat(i18n.language || 'ca', {
    weekday: 'long',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(event.data_hora))

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Button component={RouterLink} to="/club" size="small" sx={{ mb: 1.5 }}>
        ← {t('club.backToList')}
      </Button>

      {/* Hero */}
      <Paper variant="outlined" sx={{ overflow: 'hidden', borderRadius: 2, mb: 3 }}>
        {event.portada_url && (
          <Box
            component="img"
            src={event.portada_url}
            alt={event.titol}
            sx={{ width: '100%', height: 200, objectFit: 'cover', display: 'block' }}
          />
        )}
        <Stack
          direction={{ xs: 'column', md: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'flex-start', md: 'flex-start' }}
          spacing={2}
          sx={{ p: 3 }}
        >
          <Box>
            <Stack direction="row" spacing={1} flexWrap="wrap" sx={{ mb: 1 }}>
              <Chip size="small" label={t(`club.types.${event.tipus}`)} />
              <Chip
                size="small"
                color={
                  event.estat === 'oberta'
                    ? 'success'
                    : event.estat === 'esborrany'
                      ? 'warning'
                      : event.estat === 'realitzada'
                        ? 'info'
                        : 'default'
                }
                label={t(`club.statuses.${event.estat}`)}
              />
              <Chip
                size="small"
                color="secondary"
                variant="outlined"
                label={t(`club.sports.${event.esport}`)}
              />
            </Stack>
            <Typography variant="h4" fontWeight={700} gutterBottom>
              {event.titol}
            </Typography>
            <Stack direction="row" spacing={2} flexWrap="wrap" alignItems="center">
              <Typography variant="body2" fontWeight={600}>
                {formattedDate}
              </Typography>
              {event.punt_trobada && (
                <Typography variant="body2" color="text.secondary">
                  {event.punt_trobada}
                </Typography>
              )}
              {isSafeHttpUrl(event.google_maps_url) && (
                <Link
                  href={event.google_maps_url ?? undefined}
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.5, fontWeight: 600 }}
                >
                  {t('club.detail.openMaps')}
                  <OpenInNewIcon fontSize="inherit" />
                </Link>
              )}
            </Stack>
          </Box>

          <Stack
            spacing={1.5}
            alignItems={{ xs: 'flex-start', md: 'flex-end' }}
            sx={{ minWidth: 230 }}
          >
            <Paper variant="outlined" sx={{ p: 1.5, width: '100%' }}>
              <Stack direction="row" justifyContent="space-between" sx={{ mb: 0.5 }}>
                <Typography variant="caption" color="text.secondary">
                  {t('club.detail.occupancy')}
                </Typography>
                <Typography variant="caption" fontWeight={700}>
                  {event.limit_places
                    ? t('club.list.spots', {
                        count: event.registrations_count,
                        limit: event.limit_places,
                      })
                    : t('club.list.registrations', { count: event.registrations_count })}
                </Typography>
              </Stack>
              {event.limit_places && (
                <LinearProgress
                  variant="determinate"
                  value={pct}
                  color={isFull ? 'warning' : 'secondary'}
                  sx={{ height: 7, borderRadius: 4 }}
                />
              )}
            </Paper>
            {isCoach && (
              <Button
                component={RouterLink}
                to={`/club/${event.id}/edit`}
                variant="outlined"
                size="small"
              >
                {t('club.editEvent')}
              </Button>
            )}
          </Stack>
        </Stack>
      </Paper>

      {actionError && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
          {t(`club.errors.${actionError}`, { defaultValue: t('club.errors.GENERIC') })}
        </Alert>
      )}

      <Grid2 container spacing={2.5}>
        {/* Columna esquerra: mapa + perfil + descripció */}
        <Grid2 size={{ xs: 12, lg: 7.5 }}>
          <Paper variant="outlined" sx={{ p: 2.5, mb: 2.5 }}>
            <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
              {t('club.detail.routeSection')}
            </Typography>

            <Stack direction="row" spacing={1} flexWrap="wrap" alignItems="center" sx={{ mb: 2 }}>
              {event.modalities.map((m) => (
                <Paper
                  key={m.id}
                  variant="outlined"
                  onClick={() => setSelectedModalityId(m.id)}
                  sx={{
                    px: 1.5,
                    py: 1,
                    cursor: 'pointer',
                    borderWidth: m.id === selectedModalityId ? 2 : 1,
                    borderColor: m.id === selectedModalityId ? m.color_hex : 'divider',
                  }}
                >
                  <Stack direction="row" spacing={0.75} alignItems="center">
                    <Box sx={{ width: 9, height: 9, borderRadius: '50%', bgcolor: m.color_hex }} />
                    <Typography variant="body2" fontWeight={700}>
                      {m.nom}
                    </Typography>
                  </Stack>
                  <Typography variant="caption" color="text.secondary">
                    {m.distancia_km !== null && m.distancia_km !== undefined
                      ? `${m.distancia_km} km · `
                      : ''}
                    {m.desnivell_positiu !== null && m.desnivell_positiu !== undefined
                      ? `+${m.desnivell_positiu} m · `
                      : ''}
                    {t(`club.levels.${m.nivell}`)}
                  </Typography>
                </Paper>
              ))}
              {event.modalities.filter((m) => m.has_gpx).length > 1 && (
                <FormControlLabel
                  control={
                    <Checkbox
                      size="small"
                      checked={compareAll}
                      onChange={(e) => setCompareAll(e.target.checked)}
                    />
                  }
                  label={<Typography variant="caption">{t('club.detail.compareAll')}</Typography>}
                />
              )}
            </Stack>

            {activeModality?.has_gpx ? (
              <Stack spacing={2}>
                <GpxMapView
                  tracks={visibleTracks}
                  activeModalityId={selectedModalityId}
                  startEndLabel={t('club.detail.startEnd')}
                />
                <Stack
                  direction="row"
                  justifyContent="space-between"
                  alignItems="center"
                  flexWrap="wrap"
                  gap={1}
                >
                  <Stack direction="row" spacing={2} alignItems="center">
                    <Typography variant="body2" fontWeight={600}>
                      {activeModality.nom}
                    </Typography>
                    {isSafeHttpUrl(activeModality.enllac_extern) && (
                      <Link
                        href={activeModality.enllac_extern ?? undefined}
                        target="_blank"
                        rel="noopener noreferrer"
                        variant="caption"
                        sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.5 }}
                      >
                        {t('club.detail.externalLink')}
                        <OpenInNewIcon fontSize="inherit" />
                      </Link>
                    )}
                  </Stack>
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<DownloadIcon />}
                    onClick={() => void handleDownloadGpx()}
                  >
                    {t('club.detail.downloadGpx')}
                  </Button>
                </Stack>
                {activeTrack && <ElevationProfileChart track={activeTrack} />}
              </Stack>
            ) : (
              <Alert severity="info">
                <Typography variant="subtitle2" fontWeight={700}>
                  {t('club.detail.noGpxTitle')}
                </Typography>
                <Typography variant="body2">{t('club.detail.noGpxBody')}</Typography>
              </Alert>
            )}
          </Paper>

          {event.descripcio && (
            <Paper variant="outlined" sx={{ p: 2.5 }}>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                {t('club.detail.descriptionSection')}
              </Typography>
              <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap' }}>
                {event.descripcio}
              </Typography>
            </Paper>
          )}
        </Grid2>

        {/* Columna dreta: inscripció + participants */}
        <Grid2 size={{ xs: 12, lg: 4.5 }}>
          <Paper variant="outlined" sx={{ p: 2.5, mb: 2.5 }}>
            <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
              {t('club.detail.myRegistrationTitle')}
            </Typography>

            {event.estat === 'esborrany' && (
              <Alert severity="warning">{t('club.detail.draftBody')}</Alert>
            )}
            {event.estat === 'tancada' && (
              <Alert severity="info">{t('club.detail.closedBody')}</Alert>
            )}
            {event.estat === 'realitzada' && (
              <Alert severity="info">{t('club.detail.doneBody')}</Alert>
            )}

            {event.estat === 'oberta' && event.my_registration && (
              <Stack spacing={1.5}>
                <Alert severity="success">
                  {t('club.detail.enrolledBanner', {
                    modality: event.my_registration.modality_nom,
                  })}
                </Alert>
                <FormControl fullWidth size="small">
                  <InputLabel>{t('club.detail.chooseModality')}</InputLabel>
                  <Select
                    label={t('club.detail.chooseModality')}
                    value={regModalityId}
                    onChange={(e) => setRegModalityId(e.target.value)}
                  >
                    {event.modalities.map((m) => (
                      <MenuItem key={m.id} value={m.id}>
                        {m.nom}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <Stack direction="row" spacing={1}>
                  <Button
                    variant="contained"
                    fullWidth
                    disabled={busyAction || regModalityId === event.my_registration.modality_id}
                    onClick={() => void handleChangeMyModality()}
                  >
                    {t('club.detail.changeModality')}
                  </Button>
                  <Button
                    color="error"
                    variant="outlined"
                    disabled={busyAction}
                    onClick={() => void handleCancelMyRegistration()}
                  >
                    {t('club.detail.cancelRegistration')}
                  </Button>
                </Stack>
              </Stack>
            )}

            {event.estat === 'oberta' && !event.my_registration && (
              <Stack spacing={1.5}>
                {isFull ? (
                  <>
                    <Alert severity="warning">
                      <Typography variant="subtitle2" fontWeight={700}>
                        {t('club.detail.eventFullTitle')}
                      </Typography>
                      <Typography variant="body2">{t('club.detail.eventFullBody')}</Typography>
                    </Alert>
                    <Button variant="contained" disabled fullWidth>
                      {t('club.detail.eventFullTitle')}
                    </Button>
                  </>
                ) : (
                  <>
                    <FormControl fullWidth size="small">
                      <InputLabel id="club-register-modality">
                        {t('club.detail.chooseModality')}
                      </InputLabel>
                      <Select
                        labelId="club-register-modality"
                        label={t('club.detail.chooseModality')}
                        value={regModalityId}
                        onChange={(e) => setRegModalityId(e.target.value)}
                      >
                        {event.modalities.map((m) => (
                          <MenuItem key={m.id} value={m.id}>
                            {m.nom}
                          </MenuItem>
                        ))}
                      </Select>
                    </FormControl>
                    <Button
                      variant="contained"
                      fullWidth
                      disabled={busyAction || !regModalityId}
                      onClick={() => void handleRegister()}
                    >
                      {t('club.detail.register')}
                    </Button>
                  </>
                )}
              </Stack>
            )}
          </Paper>

          {/* Participants */}
          <Paper variant="outlined" sx={{ p: 2.5 }}>
            <Stack
              direction="row"
              justifyContent="space-between"
              alignItems="center"
              sx={{ mb: 1.5 }}
            >
              <Typography variant="h6" fontWeight={700}>
                {t('club.detail.participantsTitle', { count: registrations?.total ?? 0 })}
              </Typography>
              {registrations?.spots_remaining !== null &&
                registrations?.spots_remaining !== undefined && (
                  <Typography variant="caption" color="text.secondary">
                    {t('club.detail.spotsFree', { count: registrations.spots_remaining })}
                  </Typography>
                )}
            </Stack>

            <Stack direction="row" spacing={0.75} flexWrap="wrap" useFlexGap sx={{ mb: 1.5 }}>
              <Chip
                size="small"
                label={t('club.detail.allModalities', { count: registrations?.total ?? 0 })}
                color={filterModalityId === '' ? 'primary' : 'default'}
                onClick={() => handleFilterParticipants('')}
              />
              {registrations?.by_modality.map((mc) => (
                <Chip
                  key={mc.modality_id}
                  size="small"
                  label={`${mc.modality_nom} (${mc.count})`}
                  color={filterModalityId === mc.modality_id ? 'primary' : 'default'}
                  onClick={() => handleFilterParticipants(mc.modality_id)}
                />
              ))}
            </Stack>

            {!registrations || registrations.items.length === 0 ? (
              <Typography variant="body2" color="text.secondary">
                {t('club.detail.noParticipants')}
              </Typography>
            ) : (
              <Stack divider={<Divider flexItem />} spacing={0}>
                {registrations.items.map((p) => (
                  <Stack
                    key={p.id}
                    direction="row"
                    justifyContent="space-between"
                    alignItems="center"
                    sx={{ py: 1.25 }}
                  >
                    <Box>
                      <Stack direction="row" spacing={0.75} alignItems="center">
                        <Typography variant="body2" fontWeight={700}>
                          {p.nom} {p.cognoms}
                        </Typography>
                        <Chip
                          size="small"
                          label={t(`club.roles.${p.role}`)}
                          color={p.role === 'coach' ? 'primary' : 'default'}
                          variant="outlined"
                          sx={{ height: 20, fontSize: 10 }}
                        />
                      </Stack>
                      <Typography variant="caption" color="text.secondary">
                        {p.modality_nom}
                      </Typography>
                    </Box>
                    {isCoach && (
                      <Stack direction="row" spacing={0.5}>
                        <Button
                          size="small"
                          onClick={() => {
                            setCoachDialogParticipant(p)
                            setCoachNewModalityId(p.modality_id)
                          }}
                        >
                          {t('club.detail.coachChange')}
                        </Button>
                        <Button
                          size="small"
                          color="error"
                          onClick={() => void handleCoachRemoveParticipant(p.id)}
                        >
                          {t('club.detail.coachRemove')}
                        </Button>
                      </Stack>
                    )}
                  </Stack>
                ))}
              </Stack>
            )}

            <Typography variant="caption" color="text.secondary" display="block" sx={{ mt: 1.5 }}>
              {t('club.detail.privacyNote')}
            </Typography>
          </Paper>
        </Grid2>
      </Grid2>

      <Dialog
        open={Boolean(coachDialogParticipant)}
        onClose={() => setCoachDialogParticipant(null)}
        fullWidth
        maxWidth="xs"
      >
        <DialogTitle>{t('club.detail.coachChangeTitle')}</DialogTitle>
        <DialogContent sx={{ pt: 1 }}>
          <FormControl fullWidth size="small" sx={{ mt: 1 }}>
            <InputLabel>{t('club.detail.chooseModality')}</InputLabel>
            <Select
              label={t('club.detail.chooseModality')}
              value={coachNewModalityId}
              onChange={(e) => setCoachNewModalityId(e.target.value)}
            >
              {event.modalities.map((m) => (
                <MenuItem key={m.id} value={m.id}>
                  {m.nom}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCoachDialogParticipant(null)}>{t('common.cancel')}</Button>
          <Button variant="contained" onClick={() => void handleCoachChangeModality()}>
            {t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
