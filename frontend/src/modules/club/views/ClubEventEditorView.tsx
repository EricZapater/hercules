import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
import UploadFileIcon from '@mui/icons-material/UploadFile'
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  Grid2,
  IconButton,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { type ChangeEvent, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import {
  clubApi,
  type ClubEventDetail,
  type ClubEventModality,
  type ClubEventStatus,
  type ClubEventType,
  type ClubModalityLevel,
  type ClubSport,
} from '../api'
import { extractApiErrorCode } from '../store'

const EVENT_TYPES: ClubEventType[] = ['sortida', 'cursa', 'esdeveniment']
const EVENT_STATUSES: ClubEventStatus[] = ['esborrany', 'oberta', 'tancada', 'realitzada']
const SPORTS: ClubSport[] = [
  'running',
  'trail',
  'ciclisme',
  'btt',
  'gravel',
  'natacio',
  'triatlo',
  'senderisme',
  'altres',
]
const LEVELS: ClubModalityLevel[] = ['iniciacio', 'intermedi', 'avancat', 'obert']

function toDatetimeLocalValue(iso?: string): string {
  if (!iso) {
    const d = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)
    d.setMinutes(0, 0, 0)
    return d.toISOString().slice(0, 16)
  }
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

interface ModalityDraft {
  nom: string
  color_hex: string
  distancia_km: string
  desnivell_positiu: string
  nivell: ClubModalityLevel
  enllac_extern: string
}

const emptyModalityDraft = (): ModalityDraft => ({
  nom: '',
  color_hex: '#0d9488',
  distancia_km: '',
  desnivell_positiu: '',
  nivell: 'intermedi',
  enllac_extern: '',
})

export function ClubEventEditorView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { eventId } = useParams<{ eventId: string }>()
  const isEdit = Boolean(eventId)

  const [loading, setLoading] = useState(isEdit)
  const [saving, setSaving] = useState(false)
  const [errorCode, setErrorCode] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)
  const [notFound, setNotFound] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  const [tipus, setTipus] = useState<ClubEventType>('sortida')
  const [titol, setTitol] = useState('')
  const [descripcio, setDescripcio] = useState('')
  const [esport, setEsport] = useState<ClubSport>('trail')
  const [dataHora, setDataHora] = useState(() => toDatetimeLocalValue())
  const [puntTrobada, setPuntTrobada] = useState('')
  const [googleMapsUrl, setGoogleMapsUrl] = useState('')
  const [limitPlaces, setLimitPlaces] = useState('')
  const [estat, setEstat] = useState<ClubEventStatus>('esborrany')
  const [portadaUrl, setPortadaUrl] = useState<string | null>(null)
  const [registrationsCount, setRegistrationsCount] = useState(0)
  const [modalities, setModalities] = useState<ClubEventModality[]>([])
  const [modalityDrafts, setModalityDrafts] = useState<Record<string, ModalityDraft>>({})
  const [newMod, setNewMod] = useState<ModalityDraft>(emptyModalityDraft)
  const [autoFilledModIds, setAutoFilledModIds] = useState<Record<string, boolean>>({})

  const syncFromEvent = (ev: ClubEventDetail) => {
    setTipus(ev.tipus)
    setTitol(ev.titol)
    setDescripcio(ev.descripcio)
    setEsport(ev.esport)
    setDataHora(toDatetimeLocalValue(ev.data_hora))
    setPuntTrobada(ev.punt_trobada ?? '')
    setGoogleMapsUrl(ev.google_maps_url ?? '')
    setLimitPlaces(
      ev.limit_places !== null && ev.limit_places !== undefined ? String(ev.limit_places) : '',
    )
    setEstat(ev.estat)
    setPortadaUrl(ev.portada_url ?? null)
    setRegistrationsCount(ev.registrations_count)
    setModalities(ev.modalities)
    const drafts: Record<string, ModalityDraft> = {}
    ev.modalities.forEach((m) => {
      drafts[m.id] = {
        nom: m.nom,
        color_hex: m.color_hex,
        distancia_km:
          m.distancia_km !== null && m.distancia_km !== undefined ? String(m.distancia_km) : '',
        desnivell_positiu:
          m.desnivell_positiu !== null && m.desnivell_positiu !== undefined
            ? String(m.desnivell_positiu)
            : '',
        nivell: m.nivell,
        enllac_extern: m.enllac_extern ?? '',
      }
    })
    setModalityDrafts(drafts)
  }

  useEffect(() => {
    if (!eventId) return
    let mounted = true
    setLoading(true)
    clubApi
      .getEvent(eventId)
      .then((ev) => {
        if (!mounted) return
        syncFromEvent(ev)
        setLoading(false)
      })
      .catch((err) => {
        if (!mounted) return
        const status = (err as { response?: { status?: number } })?.response?.status
        if (status === 404) setNotFound(true)
        else setErrorCode(extractApiErrorCode(err))
        setLoading(false)
      })
    return () => {
      mounted = false
    }
  }, [eventId])

  const translateError = (code: string) =>
    t(`club.errors.${code}`, { defaultValue: t('club.errors.GENERIC') })

  const handleSaveEvent = async (overrideStatus?: ClubEventStatus) => {
    setSaving(true)
    setErrorCode(null)
    setSuccessMsg(null)
    try {
      const payload = {
        tipus,
        titol: titol.trim(),
        descripcio,
        esport,
        data_hora: new Date(dataHora).toISOString(),
        punt_trobada: puntTrobada.trim() || null,
        google_maps_url: googleMapsUrl.trim() || null,
        limit_places: limitPlaces.trim() ? Number(limitPlaces) : null,
        estat: overrideStatus ?? estat,
      }
      if (!isEdit || !eventId) {
        const created = await clubApi.createEvent(payload)
        navigate(`/club/${created.id}/edit`, { replace: true })
        return
      }
      const updated = await clubApi.updateEvent(eventId, payload)
      syncFromEvent(updated)
      setSuccessMsg(t('common.save'))
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    } finally {
      setSaving(false)
    }
  }

  const handleDeleteEvent = async () => {
    if (!eventId) return
    setErrorCode(null)
    try {
      await clubApi.deleteEvent(eventId)
      navigate('/club', { replace: true })
    } catch (err) {
      setDeleteDialogOpen(false)
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const handleUploadCover = async (e: ChangeEvent<HTMLInputElement>) => {
    if (!eventId || !e.target.files?.[0]) return
    setErrorCode(null)
    try {
      const res = await clubApi.uploadCover(eventId, e.target.files[0])
      setPortadaUrl(res.portada_url)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    } finally {
      e.target.value = ''
    }
  }

  const handleDeleteCover = async () => {
    if (!eventId) return
    setErrorCode(null)
    try {
      await clubApi.deleteCover(eventId)
      setPortadaUrl(null)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const parseDraftPayload = (d: ModalityDraft) => ({
    nom: d.nom.trim(),
    color_hex: d.color_hex.trim(),
    distancia_km: d.distancia_km.trim() !== '' ? Number(d.distancia_km) : null,
    desnivell_positiu: d.desnivell_positiu.trim() !== '' ? Number(d.desnivell_positiu) : null,
    nivell: d.nivell,
    enllac_extern: d.enllac_extern.trim() || null,
  })

  const handleAddModality = async () => {
    if (!eventId) return
    setErrorCode(null)
    try {
      await clubApi.createModality(eventId, parseDraftPayload(newMod))
      setNewMod(emptyModalityDraft())
      const refreshed = await clubApi.getEvent(eventId)
      syncFromEvent(refreshed)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const handleSaveModality = async (modId: string) => {
    if (!eventId) return
    const draft = modalityDrafts[modId]
    if (!draft) return
    setErrorCode(null)
    try {
      await clubApi.updateModality(eventId, modId, parseDraftPayload(draft))
      const refreshed = await clubApi.getEvent(eventId)
      syncFromEvent(refreshed)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const handleDeleteModality = async (modId: string) => {
    if (!eventId) return
    setErrorCode(null)
    try {
      await clubApi.deleteModality(eventId, modId)
      const refreshed = await clubApi.getEvent(eventId)
      syncFromEvent(refreshed)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const handleMoveModality = async (index: number, delta: -1 | 1) => {
    if (!eventId) return
    const target = index + delta
    if (target < 0 || target >= modalities.length) return
    const copy = [...modalities]
    const [item] = copy.splice(index, 1)
    copy.splice(target, 0, item)
    setErrorCode(null)
    try {
      const reordered = await clubApi.reorderModalities(
        eventId,
        copy.map((m) => m.id),
      )
      setModalities(reordered)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  const handleUploadGpx = async (modId: string, e: ChangeEvent<HTMLInputElement>) => {
    if (!eventId || !e.target.files?.[0]) return
    setErrorCode(null)
    setSuccessMsg(null)
    try {
      const res = await clubApi.uploadModalityGpx(eventId, modId, e.target.files[0])
      if (res.auto_filled_distance || res.auto_filled_elevation_gain) {
        setAutoFilledModIds((prev) => ({ ...prev, [modId]: true }))
        setSuccessMsg(t('club.editor.autoFilledNotice'))
      }
      const refreshed = await clubApi.getEvent(eventId)
      syncFromEvent(refreshed)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    } finally {
      e.target.value = ''
    }
  }

  const handleDeleteGpx = async (modId: string) => {
    if (!eventId) return
    setErrorCode(null)
    try {
      await clubApi.deleteModalityGpx(eventId, modId)
      const refreshed = await clubApi.getEvent(eventId)
      syncFromEvent(refreshed)
    } catch (err) {
      setErrorCode(extractApiErrorCode(err))
    }
  }

  if (loading) {
    return (
      <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Box>
    )
  }

  if (notFound) {
    return (
      <Container maxWidth="sm" sx={{ py: 8 }}>
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography variant="h6" fontWeight={700} color="error" gutterBottom>
            {t('club.detail.notFoundTitle')}
          </Typography>
          <Button component={RouterLink} to="/club" variant="outlined">
            {t('club.backToList')}
          </Button>
        </Paper>
      </Container>
    )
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
          <Button component={RouterLink} to="/club" size="small" sx={{ mb: 0.5 }}>
            ← {t('club.backToList')}
          </Button>
          <Stack direction="row" spacing={1.5} alignItems="center">
            <Typography variant="h4" fontWeight={700}>
              {isEdit ? t('club.editor.editTitle') : t('club.editor.createTitle')}
            </Typography>
            {isEdit && <Chip size="small" label={t(`club.statuses.${estat}`)} />}
          </Stack>
        </Box>
        <Stack direction="row" spacing={1} flexWrap="wrap">
          {isEdit && (
            <Button color="error" variant="outlined" onClick={() => setDeleteDialogOpen(true)}>
              {t('club.editor.deleteEvent')}
            </Button>
          )}
          <Button variant="contained" disabled={saving} onClick={() => void handleSaveEvent()}>
            {t('club.editor.saveChanges')}
          </Button>
          {isEdit && estat !== 'oberta' && (
            <Button
              color="success"
              variant="contained"
              disabled={saving}
              onClick={() => void handleSaveEvent('oberta')}
            >
              {t('club.editor.openRegistrations')}
            </Button>
          )}
        </Stack>
      </Stack>

      {errorCode && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setErrorCode(null)}>
          {translateError(errorCode)}
        </Alert>
      )}
      {successMsg && (
        <Alert severity="success" sx={{ mb: 2 }} onClose={() => setSuccessMsg(null)}>
          {successMsg}
        </Alert>
      )}

      {/* Dades generals */}
      <Paper variant="outlined" sx={{ p: 3, mb: 3 }}>
        <Typography variant="h6" fontWeight={700}>
          {t('club.editor.generalSection')}
        </Typography>
        <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 2 }}>
          {t('club.editor.generalHint')}
        </Typography>
        <Grid2 container spacing={2}>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <FormControl fullWidth size="small">
              <InputLabel id="club-editor-type">{t('club.editor.type')}</InputLabel>
              <Select
                labelId="club-editor-type"
                label={t('club.editor.type')}
                value={tipus}
                onChange={(e) => setTipus(e.target.value as ClubEventType)}
              >
                {EVENT_TYPES.map((tp) => (
                  <MenuItem key={tp} value={tp}>
                    {t(`club.types.${tp}`)}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <FormControl fullWidth size="small">
              <InputLabel id="club-editor-sport">{t('club.editor.sport')}</InputLabel>
              <Select
                labelId="club-editor-sport"
                label={t('club.editor.sport')}
                value={esport}
                onChange={(e) => setEsport(e.target.value as ClubSport)}
              >
                {SPORTS.map((sp) => (
                  <MenuItem key={sp} value={sp}>
                    {t(`club.sports.${sp}`)}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <FormControl fullWidth size="small">
              <InputLabel id="club-editor-status">{t('club.editor.status')}</InputLabel>
              <Select
                labelId="club-editor-status"
                label={t('club.editor.status')}
                value={estat}
                onChange={(e) => setEstat(e.target.value as ClubEventStatus)}
              >
                {EVENT_STATUSES.map((st) => (
                  <MenuItem key={st} value={st}>
                    {t(`club.statuses.${st}`)}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid2>

          <Grid2 size={{ xs: 12, sm: 8 }}>
            <TextField
              fullWidth
              size="small"
              required
              label={t('club.editor.title')}
              value={titol}
              onChange={(e) => setTitol(e.target.value)}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <TextField
              fullWidth
              size="small"
              required
              type="datetime-local"
              label={t('club.editor.dateTime')}
              value={dataHora}
              onChange={(e) => setDataHora(e.target.value)}
              slotProps={{ inputLabel: { shrink: true } }}
            />
          </Grid2>

          <Grid2 size={{ xs: 12, sm: 4 }}>
            <TextField
              fullWidth
              size="small"
              label={t('club.editor.meetingPoint')}
              value={puntTrobada}
              onChange={(e) => setPuntTrobada(e.target.value)}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 5 }}>
            <TextField
              fullWidth
              size="small"
              label={t('club.editor.googleMapsUrl')}
              value={googleMapsUrl}
              onChange={(e) => setGoogleMapsUrl(e.target.value)}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 3 }}>
            <TextField
              fullWidth
              size="small"
              type="number"
              label={t('club.editor.limitPlaces')}
              value={limitPlaces}
              onChange={(e) => setLimitPlaces(e.target.value)}
              slotProps={{ htmlInput: { min: 1 } }}
            />
          </Grid2>

          <Grid2 size={{ xs: 12 }}>
            <TextField
              fullWidth
              size="small"
              multiline
              minRows={3}
              label={t('club.editor.description')}
              value={descripcio}
              onChange={(e) => setDescripcio(e.target.value)}
            />
          </Grid2>
        </Grid2>
      </Paper>

      {!isEdit && <Alert severity="info">{t('club.editor.coverSaveFirst')}</Alert>}

      {isEdit && (
        <>
          {/* Portada R2 */}
          <Paper variant="outlined" sx={{ p: 3, mb: 3 }}>
            <Typography variant="h6" fontWeight={700}>
              {t('club.editor.coverSection')}
            </Typography>
            <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 2 }}>
              {t('club.editor.coverHint')}
            </Typography>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} alignItems="center">
              {portadaUrl && (
                <Box
                  component="img"
                  src={portadaUrl}
                  alt={titol}
                  sx={{
                    width: 240,
                    height: 128,
                    objectFit: 'cover',
                    borderRadius: 2,
                    border: '1px solid',
                    borderColor: 'divider',
                  }}
                />
              )}
              <Stack direction="row" spacing={1}>
                <Button
                  component="label"
                  variant="outlined"
                  size="small"
                  startIcon={<UploadFileIcon />}
                >
                  {portadaUrl ? t('club.editor.replaceCover') : t('club.editor.uploadCover')}
                  <input
                    hidden
                    type="file"
                    accept="image/png,image/jpeg,image/webp"
                    onChange={(e) => void handleUploadCover(e)}
                  />
                </Button>
                {portadaUrl && (
                  <Button
                    color="error"
                    variant="outlined"
                    size="small"
                    onClick={() => void handleDeleteCover()}
                  >
                    {t('club.editor.removeCover')}
                  </Button>
                )}
              </Stack>
            </Stack>
          </Paper>

          {/* Modalitats i GPX */}
          <Paper variant="outlined" sx={{ p: 3 }}>
            <Typography variant="h6" fontWeight={700}>
              {t('club.editor.modalitiesSection')}
            </Typography>
            <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 2 }}>
              {t('club.editor.modalitiesHint')}
            </Typography>

            {modalities.length === 0 && (
              <Alert severity="warning" sx={{ mb: 2 }}>
                {t('club.editor.noModalitiesYet')}
              </Alert>
            )}

            <Stack spacing={2} sx={{ mb: 3 }}>
              {modalities.map((m, idx) => {
                const draft = modalityDrafts[m.id] ?? emptyModalityDraft()
                const updateDraft = (patch: Partial<ModalityDraft>) =>
                  setModalityDrafts((prev) => ({
                    ...prev,
                    [m.id]: { ...draft, ...patch },
                  }))

                return (
                  <Paper key={m.id} variant="outlined" sx={{ p: 2, bgcolor: 'grey.50' }}>
                    <Stack
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                      sx={{ mb: 1.5 }}
                    >
                      <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
                        <Box
                          sx={{
                            width: 14,
                            height: 14,
                            borderRadius: 1,
                            bgcolor: draft.color_hex,
                            border: '1px solid rgba(0,0,0,0.2)',
                          }}
                        />
                        <Typography fontWeight={700}>
                          #{idx + 1} · {m.nom}
                        </Typography>
                        {autoFilledModIds[m.id] && (
                          <Chip
                            size="small"
                            color="info"
                            label={t('club.editor.autoFilledBadge')}
                          />
                        )}
                      </Stack>
                      <Stack direction="row" spacing={0.5}>
                        <IconButton
                          size="small"
                          disabled={idx === 0}
                          onClick={() => void handleMoveModality(idx, -1)}
                        >
                          <ArrowUpwardIcon fontSize="small" />
                        </IconButton>
                        <IconButton
                          size="small"
                          disabled={idx === modalities.length - 1}
                          onClick={() => void handleMoveModality(idx, 1)}
                        >
                          <ArrowDownwardIcon fontSize="small" />
                        </IconButton>
                        <Button
                          size="small"
                          variant="outlined"
                          onClick={() => void handleSaveModality(m.id)}
                        >
                          {t('club.editor.saveModality')}
                        </Button>
                        <IconButton
                          size="small"
                          color="error"
                          onClick={() => void handleDeleteModality(m.id)}
                          aria-label={t('club.editor.deleteModality')}
                        >
                          <DeleteOutlineIcon fontSize="small" />
                        </IconButton>
                      </Stack>
                    </Stack>

                    <Grid2 container spacing={1.5} sx={{ mb: 1.5 }}>
                      <Grid2 size={{ xs: 12, sm: 4 }}>
                        <TextField
                          fullWidth
                          size="small"
                          label={t('club.editor.modalityName')}
                          value={draft.nom}
                          onChange={(e) => updateDraft({ nom: e.target.value })}
                        />
                      </Grid2>
                      <Grid2 size={{ xs: 6, sm: 2 }}>
                        <TextField
                          fullWidth
                          size="small"
                          label={t('club.editor.colorHex')}
                          value={draft.color_hex}
                          onChange={(e) => updateDraft({ color_hex: e.target.value })}
                        />
                      </Grid2>
                      <Grid2 size={{ xs: 6, sm: 2 }}>
                        <TextField
                          fullWidth
                          size="small"
                          type="number"
                          label={t('club.editor.distanceKm')}
                          value={draft.distancia_km}
                          onChange={(e) => updateDraft({ distancia_km: e.target.value })}
                        />
                      </Grid2>
                      <Grid2 size={{ xs: 6, sm: 2 }}>
                        <TextField
                          fullWidth
                          size="small"
                          type="number"
                          label={t('club.editor.elevationGain')}
                          value={draft.desnivell_positiu}
                          onChange={(e) => updateDraft({ desnivell_positiu: e.target.value })}
                        />
                      </Grid2>
                      <Grid2 size={{ xs: 6, sm: 2 }}>
                        <FormControl fullWidth size="small">
                          <InputLabel>{t('club.editor.level')}</InputLabel>
                          <Select
                            label={t('club.editor.level')}
                            value={draft.nivell}
                            onChange={(e) =>
                              updateDraft({ nivell: e.target.value as ClubModalityLevel })
                            }
                          >
                            {LEVELS.map((lv) => (
                              <MenuItem key={lv} value={lv}>
                                {t(`club.levels.${lv}`)}
                              </MenuItem>
                            ))}
                          </Select>
                        </FormControl>
                      </Grid2>
                      <Grid2 size={{ xs: 12 }}>
                        <TextField
                          fullWidth
                          size="small"
                          label={t('club.editor.externalUrl')}
                          value={draft.enllac_extern}
                          onChange={(e) => updateDraft({ enllac_extern: e.target.value })}
                        />
                      </Grid2>
                    </Grid2>

                    <Stack
                      direction={{ xs: 'column', sm: 'row' }}
                      spacing={1}
                      alignItems={{ xs: 'flex-start', sm: 'center' }}
                      justifyContent="space-between"
                    >
                      <Typography
                        variant="caption"
                        color={m.has_gpx ? 'success.main' : 'text.secondary'}
                      >
                        {m.has_gpx
                          ? `${m.gpx_filename ?? 'track.gpx'}${!m.has_elevation ? ` · ${t('club.editor.gpxNoElevation')}` : ''}`
                          : t('club.detail.noGpxTitle')}
                      </Typography>
                      <Stack direction="row" spacing={1}>
                        <Button
                          component="label"
                          size="small"
                          variant="outlined"
                          startIcon={<UploadFileIcon />}
                        >
                          {m.has_gpx ? t('club.editor.replaceGpx') : t('club.editor.uploadGpx')}
                          <input
                            hidden
                            type="file"
                            accept=".gpx,application/gpx+xml,application/xml,text/xml"
                            onChange={(e) => void handleUploadGpx(m.id, e)}
                          />
                        </Button>
                        {m.has_gpx && (
                          <Button
                            size="small"
                            color="error"
                            variant="outlined"
                            onClick={() => void handleDeleteGpx(m.id)}
                          >
                            {t('club.editor.removeGpx')}
                          </Button>
                        )}
                      </Stack>
                    </Stack>
                  </Paper>
                )
              })}
            </Stack>

            {/* Nova modalitat */}
            <Paper variant="outlined" sx={{ p: 2 }}>
              <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1.5 }}>
                + {t('club.editor.addModality')}
              </Typography>
              <Grid2 container spacing={1.5}>
                <Grid2 size={{ xs: 12, sm: 4 }}>
                  <TextField
                    fullWidth
                    size="small"
                    label={t('club.editor.modalityName')}
                    value={newMod.nom}
                    onChange={(e) => setNewMod((prev) => ({ ...prev, nom: e.target.value }))}
                  />
                </Grid2>
                <Grid2 size={{ xs: 6, sm: 2 }}>
                  <TextField
                    fullWidth
                    size="small"
                    label={t('club.editor.colorHex')}
                    value={newMod.color_hex}
                    onChange={(e) => setNewMod((prev) => ({ ...prev, color_hex: e.target.value }))}
                  />
                </Grid2>
                <Grid2 size={{ xs: 6, sm: 2 }}>
                  <TextField
                    fullWidth
                    size="small"
                    type="number"
                    label={t('club.editor.distanceKm')}
                    value={newMod.distancia_km}
                    onChange={(e) =>
                      setNewMod((prev) => ({ ...prev, distancia_km: e.target.value }))
                    }
                  />
                </Grid2>
                <Grid2 size={{ xs: 6, sm: 2 }}>
                  <TextField
                    fullWidth
                    size="small"
                    type="number"
                    label={t('club.editor.elevationGain')}
                    value={newMod.desnivell_positiu}
                    onChange={(e) =>
                      setNewMod((prev) => ({ ...prev, desnivell_positiu: e.target.value }))
                    }
                  />
                </Grid2>
                <Grid2 size={{ xs: 6, sm: 2 }}>
                  <FormControl fullWidth size="small">
                    <InputLabel>{t('club.editor.level')}</InputLabel>
                    <Select
                      label={t('club.editor.level')}
                      value={newMod.nivell}
                      onChange={(e) =>
                        setNewMod((prev) => ({
                          ...prev,
                          nivell: e.target.value as ClubModalityLevel,
                        }))
                      }
                    >
                      {LEVELS.map((lv) => (
                        <MenuItem key={lv} value={lv}>
                          {t(`club.levels.${lv}`)}
                        </MenuItem>
                      ))}
                    </Select>
                  </FormControl>
                </Grid2>
                <Grid2 size={{ xs: 12, sm: 9 }}>
                  <TextField
                    fullWidth
                    size="small"
                    label={t('club.editor.externalUrl')}
                    value={newMod.enllac_extern}
                    onChange={(e) =>
                      setNewMod((prev) => ({ ...prev, enllac_extern: e.target.value }))
                    }
                  />
                </Grid2>
                <Grid2 size={{ xs: 12, sm: 3 }}>
                  <Button
                    fullWidth
                    variant="contained"
                    onClick={() => void handleAddModality()}
                    sx={{ height: 40 }}
                  >
                    {t('club.editor.addModality')}
                  </Button>
                </Grid2>
              </Grid2>
            </Paper>
          </Paper>
        </>
      )}

      <Dialog open={deleteDialogOpen} onClose={() => setDeleteDialogOpen(false)}>
        <DialogTitle>{t('club.editor.deleteConfirmTitle')}</DialogTitle>
        <DialogContent>
          {registrationsCount > 0 ? (
            <Alert severity="warning">{t('club.errors.EVENT_HAS_REGISTRATIONS')}</Alert>
          ) : (
            <Typography variant="body2">{t('club.editor.deleteConfirmBody')}</Typography>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteDialogOpen(false)}>{t('common.cancel')}</Button>
          <Button
            color="error"
            variant="contained"
            onClick={() => void handleDeleteEvent()}
            disabled={registrationsCount > 0}
          >
            {t('club.editor.deleteConfirmAction')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
