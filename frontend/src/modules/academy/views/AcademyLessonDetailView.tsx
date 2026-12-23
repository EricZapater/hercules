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
  DialogContent,
  DialogTitle,
  Divider,
  FormControlLabel,
  Grid,
  Stack,
  Typography,
} from '@mui/material'
import axios from 'axios'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { academyApi, type LessonImage } from '../api'
import { SafeMarkdown } from '../components/SafeMarkdown'
import { useAcademyStore } from '../store'

export function AcademyLessonDetailView() {
  const { t } = useTranslation()
  const { lessonId } = useParams<{ lessonId: string }>()
  const { athleteLesson, setAthleteLesson } = useAcademyStore()

  const [loading, setLoading] = useState(true)
  const [notFound, setNotFound] = useState(false)
  const [loadError, setLoadError] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)
  const [busyCompletion, setBusyCompletion] = useState(false)
  const [lightboxImage, setLightboxImage] = useState<LessonImage | null>(null)

  const load = useCallback(async () => {
    if (!lessonId) return
    setLoading(true)
    setNotFound(false)
    setLoadError(false)
    try {
      const detail = await academyApi.getAthleteLessonDetail(lessonId)
      setAthleteLesson(detail)
    } catch (err) {
      if (axios.isAxiosError(err) && err.response?.status === 404) {
        setNotFound(true)
      } else {
        setLoadError(true)
      }
    } finally {
      setLoading(false)
    }
  }, [lessonId, setAthleteLesson])

  useEffect(() => {
    void load()
    return () => setAthleteLesson(null)
  }, [load, setAthleteLesson])

  const handleToggleCompletion = async () => {
    if (!lessonId || !athleteLesson) return
    setActionError(null)
    setBusyCompletion(true)
    try {
      const next = await academyApi.setAthleteLessonCompletion(
        lessonId,
        !athleteLesson.progress.completed,
      )
      setAthleteLesson({ ...athleteLesson, progress: next })
    } catch {
      setActionError(t('academy.errors.updateProgress'))
    } finally {
      setBusyCompletion(false)
    }
  }

  const handleToggleChecklist = async (itemId: string, completed: boolean) => {
    if (!lessonId || !useAcademyStore.getState().athleteLesson) return
    setActionError(null)
    try {
      const res = await academyApi.setAthleteChecklistItem(lessonId, itemId, completed)
      const latest = useAcademyStore.getState().athleteLesson
      if (!latest) return
      setAthleteLesson({
        ...latest,
        checklist_items: latest.checklist_items.map((it) =>
          it.id === itemId ? { ...it, completed: res.completed } : it,
        ),
        progress: {
          ...latest.progress,
          checklist_completed_count: res.checklist_completed_count,
          checklist_total_count: res.checklist_total_count,
        },
      })
    } catch {
      setActionError(t('academy.errors.updateProgress'))
    }
  }

  if (loading) {
    return (
      <Box sx={{ py: 10, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Box>
    )
  }

  if (notFound) {
    return (
      <Container maxWidth="sm" sx={{ py: 8 }}>
        <Card variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography variant="h6" fontWeight={700} gutterBottom>
            {t('academy.detail.notFoundTitle')}
          </Typography>
          <Typography color="text.secondary" sx={{ mb: 2 }}>
            {t('academy.detail.notFoundSubtitle')}
          </Typography>
          <Button variant="contained" component={RouterLink} to="/academy">
            {t('academy.detail.backToCatalog')}
          </Button>
        </Card>
      </Container>
    )
  }

  if (loadError || !athleteLesson) {
    return (
      <Container maxWidth="sm" sx={{ py: 8 }}>
        <Card variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography color="error" fontWeight={600} gutterBottom>
            {t('academy.errors.loadLesson')}
          </Typography>
          <Button variant="contained" onClick={() => void load()}>
            {t('academy.actions.retry')}
          </Button>
        </Card>
      </Container>
    )
  }

  const isCompleted = athleteLesson.progress.completed

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Typography variant="body2" sx={{ mb: 2 }}>
        <RouterLink to="/academy">← {t('academy.detail.backToCatalog')}</RouterLink>
      </Typography>

      {actionError && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      )}

      {isCompleted && (
        <Alert
          severity="success"
          sx={{ mb: 2 }}
          action={
            <Button
              size="small"
              color="inherit"
              disabled={busyCompletion}
              onClick={() => void handleToggleCompletion()}
            >
              {t('academy.detail.markIncomplete')}
            </Button>
          }
        >
          {t('academy.detail.completedBanner')}
        </Alert>
      )}

      <Card variant="outlined" sx={{ overflow: 'hidden', mb: 3 }}>
        {athleteLesson.portada_url && (
          <Box
            component="img"
            src={athleteLesson.portada_url}
            alt={athleteLesson.titol}
            sx={{ width: '100%', maxHeight: 240, objectFit: 'cover' }}
          />
        )}
        <CardContent>
          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            justifyContent="space-between"
            alignItems={{ xs: 'flex-start', sm: 'center' }}
            spacing={2}
          >
            <Box>
              <Typography variant="caption" fontWeight={700} color="secondary">
                {athleteLesson.categoria_nom.toUpperCase()}
              </Typography>
              <Typography variant="h4" fontWeight={700} sx={{ my: 0.5 }}>
                {athleteLesson.titol}
              </Typography>
              <Stack direction="row" spacing={0.75} alignItems="center" flexWrap="wrap">
                <Chip
                  size="small"
                  color={isCompleted ? 'success' : 'info'}
                  label={
                    isCompleted ? t('academy.status.completed') : t('academy.detail.autoViewedChip')
                  }
                />
                {athleteLesson.tags.map((tg) => (
                  <Chip key={tg} size="small" label={`#${tg}`} variant="outlined" />
                ))}
              </Stack>
            </Box>
            <Stack alignItems={{ xs: 'flex-start', sm: 'flex-end' }} spacing={0.5}>
              <Button
                variant={isCompleted ? 'outlined' : 'contained'}
                color={isCompleted ? 'success' : 'primary'}
                disabled={busyCompletion}
                onClick={() => void handleToggleCompletion()}
              >
                {isCompleted
                  ? t('academy.detail.markIncomplete')
                  : t('academy.detail.markComplete')}
              </Button>
              <Typography variant="caption" color="text.secondary">
                {t('academy.detail.manualCompletionHint')}
              </Typography>
            </Stack>
          </Stack>
        </CardContent>
      </Card>

      <Grid container spacing={2.5}>
        <Grid item xs={12} md={8}>
          {athleteLesson.videos.length > 0 && (
            <Card variant="outlined" sx={{ mb: 2.5 }}>
              <CardContent>
                <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
                  {t('academy.detail.videosTitle')}
                </Typography>
                <Stack spacing={2}>
                  {athleteLesson.videos.map((v) => (
                    <Box
                      key={v.id}
                      sx={{
                        border: '1px solid',
                        borderColor: 'divider',
                        borderRadius: 1.5,
                        overflow: 'hidden',
                      }}
                    >
                      {v.source === 'r2' ? (
                        <Box
                          component="video"
                          controls
                          src={v.playback_url}
                          sx={{ width: '100%', display: 'block', bgcolor: '#000' }}
                        />
                      ) : (
                        <Box
                          sx={{
                            position: 'relative',
                            paddingTop: '56.25%',
                            bgcolor: '#0f172a',
                          }}
                        >
                          <Box
                            component="iframe"
                            src={v.embed_url ?? v.playback_url}
                            title={v.titol}
                            sandbox="allow-scripts allow-same-origin allow-presentation"
                            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                            allowFullScreen
                            sx={{
                              position: 'absolute',
                              inset: 0,
                              width: '100%',
                              height: '100%',
                              border: 0,
                            }}
                          />
                        </Box>
                      )}
                      <Box sx={{ px: 1.5, py: 1, bgcolor: 'background.default' }}>
                        <Typography variant="body2" fontWeight={600}>
                          {v.titol}
                        </Typography>
                      </Box>
                    </Box>
                  ))}
                </Stack>
              </CardContent>
            </Card>
          )}

          <Card variant="outlined" sx={{ mb: 2.5 }}>
            <CardContent>
              <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
                {t('academy.detail.contentTitle')}
              </Typography>
              <SafeMarkdown content={athleteLesson.descripcio} />
            </CardContent>
          </Card>

          {athleteLesson.images.length > 0 && (
            <Card variant="outlined">
              <CardContent>
                <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
                  {t('academy.editor.galleryTitle')}
                </Typography>
                <Grid container spacing={1.5}>
                  {athleteLesson.images.map((img) => (
                    <Grid item xs={6} sm={4} key={img.id}>
                      <Card
                        variant="outlined"
                        sx={{ cursor: 'pointer' }}
                        onClick={() => setLightboxImage(img)}
                      >
                        <Box
                          component="img"
                          src={img.url}
                          alt={img.peu ?? ''}
                          sx={{ width: '100%', height: 120, objectFit: 'cover', display: 'block' }}
                        />
                        {img.peu && (
                          <Box sx={{ p: 1 }}>
                            <Typography variant="caption" color="text.secondary">
                              {img.peu}
                            </Typography>
                          </Box>
                        )}
                      </Card>
                    </Grid>
                  ))}
                </Grid>
              </CardContent>
            </Card>
          )}
        </Grid>

        <Grid item xs={12} md={4}>
          {athleteLesson.checklist_items.length > 0 && (
            <Card variant="outlined" sx={{ mb: 2.5 }}>
              <CardContent>
                <Stack
                  direction="row"
                  justifyContent="space-between"
                  alignItems="center"
                  sx={{ mb: 1 }}
                >
                  <Typography variant="h6" fontWeight={700}>
                    {t('academy.progress.checklist')}
                  </Typography>
                  <Chip
                    size="small"
                    color="info"
                    label={`${athleteLesson.progress.checklist_completed_count} / ${athleteLesson.progress.checklist_total_count}`}
                  />
                </Stack>
                <Stack divider={<Divider />}>
                  {athleteLesson.checklist_items.map((item) => (
                    <FormControlLabel
                      key={item.id}
                      control={
                        <Checkbox
                          checked={item.completed}
                          onChange={(e) => void handleToggleChecklist(item.id, e.target.checked)}
                        />
                      }
                      label={
                        <Typography
                          variant="body2"
                          sx={{
                            textDecoration: item.completed ? 'line-through' : 'none',
                            color: item.completed ? 'text.secondary' : 'text.primary',
                          }}
                        >
                          {item.text}
                        </Typography>
                      }
                    />
                  ))}
                </Stack>
                <Typography
                  variant="caption"
                  color="text.secondary"
                  display="block"
                  sx={{ mt: 1.5 }}
                >
                  {t('academy.detail.checklistIndependentHint')}
                </Typography>
              </CardContent>
            </Card>
          )}

          {athleteLesson.documents.length > 0 && (
            <Card variant="outlined">
              <CardContent>
                <Typography variant="h6" fontWeight={700} sx={{ mb: 1.5 }}>
                  {t('academy.editor.documentsTitle')}
                </Typography>
                <Stack spacing={1}>
                  {athleteLesson.documents.map((doc) => (
                    <Stack
                      key={doc.id}
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                      sx={{ p: 1, border: '1px solid', borderColor: 'divider', borderRadius: 1 }}
                    >
                      <Box sx={{ minWidth: 0 }}>
                        <Typography variant="body2" fontWeight={600} noWrap>
                          {doc.nom_fitxer}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {Math.max(1, Math.round(doc.mida_bytes / 1024))} KB
                        </Typography>
                      </Box>
                      <Button size="small" href={doc.url} target="_blank" rel="noopener noreferrer">
                        {t('academy.actions.download')}
                      </Button>
                    </Stack>
                  ))}
                </Stack>
              </CardContent>
            </Card>
          )}
        </Grid>
      </Grid>

      <Dialog
        open={Boolean(lightboxImage)}
        onClose={() => setLightboxImage(null)}
        maxWidth="md"
        fullWidth
      >
        <DialogTitle>{lightboxImage?.peu ?? t('academy.editor.galleryTitle')}</DialogTitle>
        <DialogContent>
          {lightboxImage && (
            <Box
              component="img"
              src={lightboxImage.url}
              alt={lightboxImage.peu ?? ''}
              sx={{ width: '100%', maxHeight: '75vh', objectFit: 'contain' }}
            />
          )}
        </DialogContent>
      </Dialog>
    </Container>
  )
}
