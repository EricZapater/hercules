import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline'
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
  FormControlLabel,
  Grid,
  IconButton,
  InputLabel,
  LinearProgress,
  MenuItem,
  Select,
  Stack,
  Switch,
  TextField,
  ToggleButton,
  ToggleButtonGroup,
  Typography,
} from '@mui/material'
import axios from 'axios'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import {
  academyApi,
  type ChecklistItemInput,
  type LessonDocument,
  type LessonImage,
  type LessonVideo,
} from '../api'
import { SafeMarkdown } from '../components/SafeMarkdown'
import { useAcademyStore } from '../store'

function extractErrorMsg(err: unknown, fallback: string): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as { error?: { message?: string } } | undefined
    if (data?.error?.message) return data.error.message
  }
  return fallback
}

export function AcademyLessonEditorView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { lessonId } = useParams<{ lessonId: string }>()
  const isNew = !lessonId

  const { categories, fetchCategories, fetchManageLesson } = useAcademyStore()

  const [loading, setLoading] = useState(!isNew)
  const [saving, setSaving] = useState(false)
  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  const [titol, setTitol] = useState('')
  const [categoriaId, setCategoriaId] = useState('')
  const [ordre, setOrdre] = useState('0')
  const [publicada, setPublicada] = useState(false)
  const [tags, setTags] = useState<string[]>([])
  const [tagDraft, setTagDraft] = useState('')
  const [descripcio, setDescripcio] = useState('')
  const [mdMode, setMdMode] = useState<'split' | 'edit' | 'preview'>('split')
  const [checklist, setChecklist] = useState<ChecklistItemInput[]>([])

  const [portadaUrl, setPortadaUrl] = useState<string | null>(null)
  const [videos, setVideos] = useState<LessonVideo[]>([])
  const [images, setImages] = useState<LessonImage[]>([])
  const [documents, setDocuments] = useState<LessonDocument[]>([])

  const [extVideoTitle, setExtVideoTitle] = useState('')
  const [extVideoUrl, setExtVideoUrl] = useState('')
  const [uploadVideoTitle, setUploadVideoTitle] = useState('')
  const [videoUploadProgress, setVideoUploadProgress] = useState<number | null>(null)

  const [catFieldError, setCatFieldError] = useState('')
  const [titleFieldError, setTitleFieldError] = useState('')

  const hydrateLesson = useCallback(
    async (id: string) => {
      const detail = await fetchManageLesson(id)
      setTitol(detail.titol)
      setCategoriaId(detail.categoria_id)
      setOrdre(String(detail.ordre))
      setPublicada(detail.publicada)
      setTags(detail.tags)
      setDescripcio(detail.descripcio)
      setPortadaUrl(detail.portada_url ?? null)
      setVideos(detail.videos)
      setImages(detail.images)
      setDocuments(detail.documents)
      setChecklist(detail.checklist_items.map((c) => ({ id: c.id, text: c.text })))
    },
    [fetchManageLesson],
  )

  useEffect(() => {
    void fetchCategories().catch(() => undefined)
  }, [fetchCategories])

  useEffect(() => {
    if (!lessonId) return
    setLoading(true)
    void hydrateLesson(lessonId)
      .catch(() => setFeedback({ type: 'error', text: t('academy.errors.loadLesson') }))
      .finally(() => setLoading(false))
  }, [lessonId, hydrateLesson, t])

  const handleAddTag = () => {
    const clean = tagDraft.trim().toLowerCase().replace(/^#+/, '')
    if (!clean || tags.includes(clean) || tags.length >= 20) {
      setTagDraft('')
      return
    }
    setTags([...tags, clean])
    setTagDraft('')
  }

  const handleSave = async () => {
    setFeedback(null)
    setCatFieldError('')
    setTitleFieldError('')
    let valid = true
    if (titol.trim().length < 2) {
      setTitleFieldError(t('academy.editor.titleRequired'))
      valid = false
    }
    if (!categoriaId) {
      setCatFieldError(t('academy.editor.categoryRequired'))
      valid = false
    }
    if (!valid) return

    setSaving(true)
    try {
      const cleanedChecklist = checklist
        .map((c) => ({ id: c.id, text: c.text.trim() }))
        .filter((c) => c.text.length > 0)
      const parsedOrdre = Number.isFinite(Number(ordre)) ? Math.max(0, Number(ordre)) : 0

      if (isNew) {
        const created = await academyApi.createLesson({
          titol: titol.trim(),
          descripcio,
          categoria_id: categoriaId,
          tags,
          ordre: parsedOrdre,
          publicada,
          checklist_items: cleanedChecklist,
        })
        setFeedback({ type: 'success', text: t('academy.editor.savedMsg') })
        navigate(`/academy/manage/${created.id}/edit`, { replace: true })
      } else {
        await academyApi.updateLesson(lessonId, {
          titol: titol.trim(),
          descripcio,
          categoria_id: categoriaId,
          tags,
          ordre: parsedOrdre,
          publicada,
          checklist_items: cleanedChecklist,
        })
        await hydrateLesson(lessonId)
        setFeedback({ type: 'success', text: t('academy.editor.savedMsg') })
      }
    } catch (err) {
      setFeedback({ type: 'error', text: extractErrorMsg(err, t('academy.errors.generic')) })
    } finally {
      setSaving(false)
    }
  }

  const handleCoverUpload = async (file: File | null) => {
    if (!file || !lessonId) return
    setFeedback(null)
    try {
      const url = await academyApi.uploadCover(lessonId, file)
      setPortadaUrl(url)
      setFeedback({ type: 'success', text: t('academy.editor.coverUploaded') })
    } catch (err) {
      setFeedback({ type: 'error', text: extractErrorMsg(err, t('academy.errors.invalidImage')) })
    }
  }

  const handleCoverDelete = async () => {
    if (!lessonId) return
    try {
      await academyApi.deleteCover(lessonId)
      setPortadaUrl(null)
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleAddExternalVideo = async () => {
    if (!lessonId) return
    if (!extVideoTitle.trim() || !extVideoUrl.trim()) {
      setFeedback({ type: 'error', text: t('academy.editor.videoFieldsRequired') })
      return
    }
    try {
      const v = await academyApi.addExternalVideo(lessonId, {
        titol: extVideoTitle.trim(),
        url: extVideoUrl.trim(),
      })
      setVideos([...videos, v])
      setExtVideoTitle('')
      setExtVideoUrl('')
    } catch (err) {
      setFeedback({
        type: 'error',
        text: extractErrorMsg(err, t('academy.editor.invalidVideoUrl')),
      })
    }
  }

  const handleUploadVideoFile = async (file: File | null) => {
    if (!file || !lessonId) return
    setFeedback(null)
    const allowedMimes = ['video/mp4', 'video/webm', 'video/quicktime']
    if (!allowedMimes.includes(file.type)) {
      setFeedback({ type: 'error', text: t('academy.editor.invalidVideoFile') })
      return
    }
    setVideoUploadProgress(0)
    try {
      const titolVideo = uploadVideoTitle.trim() || file.name
      const presign = await academyApi.presignVideoUpload(lessonId, {
        titol: titolVideo,
        filename: file.name,
        mime_type: file.type as 'video/mp4' | 'video/webm' | 'video/quicktime',
        size_bytes: file.size,
      })
      await academyApi.uploadPresignedVideo(presign, file, (pct) => setVideoUploadProgress(pct))
      const saved = await academyApi.confirmVideoUpload(lessonId, {
        upload_token: presign.upload_token,
        titol: titolVideo,
      })
      setVideos((prev) => [...prev, saved])
      setUploadVideoTitle('')
      setFeedback({ type: 'success', text: t('academy.editor.videoUploaded') })
    } catch (err) {
      setFeedback({
        type: 'error',
        text: extractErrorMsg(err, t('academy.editor.invalidVideoFile')),
      })
    } finally {
      setVideoUploadProgress(null)
    }
  }

  const handleMoveVideo = async (idx: number, dir: -1 | 1) => {
    if (!lessonId) return
    const tIdx = idx + dir
    if (tIdx < 0 || tIdx >= videos.length) return
    const next = [...videos]
    ;[next[idx], next[tIdx]] = [next[tIdx], next[idx]]
    try {
      const updated = await academyApi.reorderVideos(
        lessonId,
        next.map((v) => v.id),
      )
      setVideos(updated)
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleUploadImage = async (file: File | null) => {
    if (!file || !lessonId) return
    try {
      const img = await academyApi.uploadImage(lessonId, file)
      setImages((prev) => [...prev, img])
    } catch (err) {
      setFeedback({ type: 'error', text: extractErrorMsg(err, t('academy.errors.invalidImage')) })
    }
  }

  const handleMoveImage = async (idx: number, dir: -1 | 1) => {
    if (!lessonId) return
    const tIdx = idx + dir
    if (tIdx < 0 || tIdx >= images.length) return
    const next = [...images]
    ;[next[idx], next[tIdx]] = [next[tIdx], next[idx]]
    const updated = await academyApi.reorderImages(
      lessonId,
      next.map((i) => i.id),
    )
    setImages(updated)
  }

  const handleUploadDocument = async (file: File | null) => {
    if (!file || !lessonId) return
    try {
      const doc = await academyApi.uploadDocument(lessonId, file)
      setDocuments((prev) => [...prev, doc])
    } catch (err) {
      setFeedback({
        type: 'error',
        text: extractErrorMsg(err, t('academy.editor.invalidDocument')),
      })
    }
  }

  const moveChecklistItem = (idx: number, dir: -1 | 1) => {
    const tIdx = idx + dir
    if (tIdx < 0 || tIdx >= checklist.length) return
    const next = [...checklist]
    ;[next[idx], next[tIdx]] = [next[tIdx], next[idx]]
    setChecklist(next)
  }

  if (loading) {
    return (
      <Box sx={{ py: 10, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Box>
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
          <Typography variant="caption" color="text.secondary">
            <RouterLink to="/academy/manage">{t('academy.manage.title')}</RouterLink> /{' '}
            {isNew ? t('academy.editor.newTitle') : t('academy.editor.editTitle')}
          </Typography>
          <Typography variant="h4" fontWeight={700}>
            {isNew ? t('academy.editor.newTitle') : titol || t('academy.editor.editTitle')}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1.5} alignItems="center" flexWrap="wrap">
          <FormControlLabel
            control={
              <Switch checked={publicada} onChange={(e) => setPublicada(e.target.checked)} />
            }
            label={publicada ? t('academy.status.published') : t('academy.status.draft')}
          />
          {!isNew && (
            <Button
              variant="outlined"
              component={RouterLink}
              to={`/academy/manage/${lessonId}/progress`}
            >
              {t('academy.actions.progress')}
            </Button>
          )}
          <Button variant="outlined" component={RouterLink} to="/academy/manage">
            {t('academy.actions.back')}
          </Button>
          <Button variant="contained" disabled={saving} onClick={() => void handleSave()}>
            {t('academy.actions.save')}
          </Button>
        </Stack>
      </Stack>

      {feedback && (
        <Alert severity={feedback.type} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      {/* 1. Metadades */}
      <Card variant="outlined" sx={{ mb: 2.5 }}>
        <CardContent>
          <Typography variant="h6" fontWeight={700} sx={{ mb: 2 }}>
            {t('academy.editor.metaTitle')}
          </Typography>
          <Grid container spacing={2}>
            <Grid item xs={12} md={6}>
              <TextField
                label={t('academy.editor.titleLabel')}
                value={titol}
                onChange={(e) => setTitol(e.target.value)}
                required
                error={Boolean(titleFieldError)}
                helperText={titleFieldError}
                fullWidth
              />
            </Grid>
            <Grid item xs={12} md={4}>
              <FormControl fullWidth required error={Boolean(catFieldError)}>
                <InputLabel id="lesson-cat-label">{t('academy.filters.category')}</InputLabel>
                <Select
                  labelId="lesson-cat-label"
                  label={t('academy.filters.category')}
                  value={categoriaId}
                  onChange={(e) => setCategoriaId(e.target.value)}
                >
                  {categories.map((c) => (
                    <MenuItem key={c.id} value={c.id}>
                      {c.nom}
                    </MenuItem>
                  ))}
                </Select>
                {catFieldError && (
                  <Typography variant="caption" color="error" sx={{ mt: 0.5, ml: 1.5 }}>
                    {catFieldError}
                  </Typography>
                )}
              </FormControl>
            </Grid>
            <Grid item xs={12} md={2}>
              <TextField
                label={t('academy.table.order')}
                type="number"
                value={ordre}
                onChange={(e) => setOrdre(e.target.value)}
                inputProps={{ min: 0 }}
                fullWidth
              />
            </Grid>
            <Grid item xs={12}>
              <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" sx={{ mb: 1 }}>
                {tags.map((tg) => (
                  <Chip
                    key={tg}
                    label={`#${tg}`}
                    onDelete={() => setTags(tags.filter((x) => x !== tg))}
                  />
                ))}
              </Stack>
              <Stack direction="row" spacing={1}>
                <TextField
                  size="small"
                  label={t('academy.editor.addTagLabel')}
                  value={tagDraft}
                  onChange={(e) => setTagDraft(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      handleAddTag()
                    }
                  }}
                />
                <Button variant="outlined" onClick={handleAddTag}>
                  {t('academy.actions.add')}
                </Button>
              </Stack>
            </Grid>
          </Grid>
        </CardContent>
      </Card>

      {/* 2. Markdown */}
      <Card variant="outlined" sx={{ mb: 2.5 }}>
        <CardContent>
          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            justifyContent="space-between"
            alignItems={{ xs: 'flex-start', sm: 'center' }}
            sx={{ mb: 1.5 }}
          >
            <Box>
              <Typography variant="h6" fontWeight={700}>
                {t('academy.editor.markdownTitle')}
              </Typography>
              <Typography variant="caption" color="text.secondary">
                {t('academy.editor.markdownSafeHint')}
              </Typography>
            </Box>
            <ToggleButtonGroup
              size="small"
              exclusive
              value={mdMode}
              onChange={(_, v: 'split' | 'edit' | 'preview' | null) => v && setMdMode(v)}
            >
              <ToggleButton value="split">{t('academy.editor.mdSplit')}</ToggleButton>
              <ToggleButton value="edit">{t('academy.editor.mdEdit')}</ToggleButton>
              <ToggleButton value="preview">{t('academy.editor.mdPreview')}</ToggleButton>
            </ToggleButtonGroup>
          </Stack>
          <Grid container spacing={2}>
            {mdMode !== 'preview' && (
              <Grid item xs={12} md={mdMode === 'split' ? 6 : 12}>
                <TextField
                  multiline
                  minRows={8}
                  fullWidth
                  label={t('academy.editor.markdownLabel')}
                  value={descripcio}
                  onChange={(e) => setDescripcio(e.target.value)}
                />
              </Grid>
            )}
            {mdMode !== 'edit' && (
              <Grid item xs={12} md={mdMode === 'split' ? 6 : 12}>
                <Box
                  sx={{
                    p: 2,
                    border: '1px solid',
                    borderColor: 'divider',
                    borderRadius: 1,
                    minHeight: 215,
                    bgcolor: 'background.default',
                  }}
                >
                  <SafeMarkdown content={descripcio || ''} />
                </Box>
              </Grid>
            )}
          </Grid>
        </CardContent>
      </Card>

      {/* Multimèdia disponible un cop creada la lliçó */}
      {isNew ? (
        <Alert severity="info" sx={{ mb: 2.5 }}>
          {t('academy.editor.saveFirstForMedia')}
        </Alert>
      ) : (
        <>
          {/* 3. Portada */}
          <Card variant="outlined" sx={{ mb: 2.5 }}>
            <CardContent>
              <Typography variant="h6" fontWeight={700}>
                {t('academy.editor.coverTitle')}
              </Typography>
              <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 2 }}>
                {t('academy.editor.coverHint')}
              </Typography>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} alignItems="center">
                {portadaUrl && (
                  <Box
                    component="img"
                    src={portadaUrl}
                    alt={t('academy.editor.coverTitle')}
                    sx={{ width: 190, height: 110, objectFit: 'cover', borderRadius: 1 }}
                  />
                )}
                <Stack direction="row" spacing={1}>
                  <Button variant="outlined" component="label">
                    {portadaUrl
                      ? t('academy.editor.replaceCover')
                      : t('academy.editor.uploadCover')}
                    <input
                      hidden
                      type="file"
                      accept="image/jpeg,image/png,image/webp"
                      onChange={(e) => void handleCoverUpload(e.target.files?.[0] ?? null)}
                    />
                  </Button>
                  {portadaUrl && (
                    <Button color="error" onClick={() => void handleCoverDelete()}>
                      {t('academy.actions.delete')}
                    </Button>
                  )}
                </Stack>
              </Stack>
            </CardContent>
          </Card>

          {/* 4. Vídeos */}
          <Card variant="outlined" sx={{ mb: 2.5 }}>
            <CardContent>
              <Typography variant="h6" fontWeight={700}>
                {t('academy.editor.videosTitle')}
              </Typography>
              <Typography variant="caption" color="text.secondary" display="block" sx={{ mb: 2 }}>
                {t('academy.editor.videosHint')}
              </Typography>

              <Stack spacing={1} sx={{ mb: 2 }}>
                {videos.map((v, idx) => (
                  <Stack
                    key={v.id}
                    direction="row"
                    spacing={1}
                    alignItems="center"
                    sx={{ p: 1.25, border: '1px solid', borderColor: 'divider', borderRadius: 1 }}
                  >
                    <IconButton
                      size="small"
                      disabled={idx === 0}
                      onClick={() => void handleMoveVideo(idx, -1)}
                    >
                      <ArrowUpwardIcon fontSize="small" />
                    </IconButton>
                    <IconButton
                      size="small"
                      disabled={idx === videos.length - 1}
                      onClick={() => void handleMoveVideo(idx, 1)}
                    >
                      <ArrowDownwardIcon fontSize="small" />
                    </IconButton>
                    <Box sx={{ flex: 1 }}>
                      <Stack direction="row" spacing={1} alignItems="center">
                        <Typography fontWeight={600} variant="body2">
                          {v.titol}
                        </Typography>
                        <Chip size="small" label={v.source.toUpperCase()} variant="outlined" />
                      </Stack>
                      <Typography variant="caption" color="text.secondary">
                        {v.external_url ?? v.playback_url}
                      </Typography>
                    </Box>
                    <IconButton
                      color="error"
                      size="small"
                      aria-label={t('academy.actions.delete')}
                      onClick={async () => {
                        await academyApi.deleteVideo(lessonId, v.id)
                        setVideos(videos.filter((x) => x.id !== v.id))
                      }}
                    >
                      <DeleteOutlineIcon fontSize="small" />
                    </IconButton>
                  </Stack>
                ))}
              </Stack>

              <Divider sx={{ my: 2 }} />
              <Grid container spacing={2}>
                <Grid item xs={12} md={6}>
                  <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1 }}>
                    {t('academy.editor.addExternalVideo')}
                  </Typography>
                  <Stack spacing={1}>
                    <TextField
                      size="small"
                      label={t('academy.editor.videoTitleLabel')}
                      value={extVideoTitle}
                      onChange={(e) => setExtVideoTitle(e.target.value)}
                    />
                    <TextField
                      size="small"
                      label={t('academy.editor.videoUrlLabel')}
                      value={extVideoUrl}
                      onChange={(e) => setExtVideoUrl(e.target.value)}
                    />
                    <Button variant="outlined" onClick={() => void handleAddExternalVideo()}>
                      {t('academy.editor.addExternalVideoBtn')}
                    </Button>
                  </Stack>
                </Grid>
                <Grid item xs={12} md={6}>
                  <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1 }}>
                    {t('academy.editor.uploadR2Video')}
                  </Typography>
                  <Stack spacing={1}>
                    <TextField
                      size="small"
                      label={t('academy.editor.videoTitleLabel')}
                      value={uploadVideoTitle}
                      onChange={(e) => setUploadVideoTitle(e.target.value)}
                    />
                    <Button
                      variant="contained"
                      component="label"
                      disabled={videoUploadProgress !== null}
                    >
                      {t('academy.editor.uploadR2VideoBtn')}
                      <input
                        hidden
                        type="file"
                        accept="video/mp4,video/webm,video/quicktime"
                        onChange={(e) => void handleUploadVideoFile(e.target.files?.[0] ?? null)}
                      />
                    </Button>
                    {videoUploadProgress !== null && (
                      <Box>
                        <LinearProgress variant="determinate" value={videoUploadProgress} />
                        <Typography variant="caption">
                          {t('academy.editor.uploadingPct', { pct: videoUploadProgress })}
                        </Typography>
                      </Box>
                    )}
                  </Stack>
                </Grid>
              </Grid>
            </CardContent>
          </Card>

          {/* 5. Galeria i 6. Documents */}
          <Grid container spacing={2} sx={{ mb: 2.5 }}>
            <Grid item xs={12} md={6}>
              <Card variant="outlined" sx={{ height: '100%' }}>
                <CardContent>
                  <Stack
                    direction="row"
                    justifyContent="space-between"
                    alignItems="center"
                    sx={{ mb: 1.5 }}
                  >
                    <Typography variant="h6" fontWeight={700}>
                      {t('academy.editor.galleryTitle')}
                    </Typography>
                    <Button size="small" variant="outlined" component="label">
                      {t('academy.editor.addImageBtn')}
                      <input
                        hidden
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        onChange={(e) => void handleUploadImage(e.target.files?.[0] ?? null)}
                      />
                    </Button>
                  </Stack>
                  <Stack spacing={1}>
                    {images.map((img, idx) => (
                      <Stack
                        key={img.id}
                        direction="row"
                        spacing={1}
                        alignItems="center"
                        sx={{ p: 1, border: '1px solid', borderColor: 'divider', borderRadius: 1 }}
                      >
                        <Box
                          component="img"
                          src={img.url}
                          alt={img.peu ?? ''}
                          sx={{ width: 64, height: 48, objectFit: 'cover', borderRadius: 0.5 }}
                        />
                        <TextField
                          size="small"
                          label={t('academy.editor.imageCaption')}
                          defaultValue={img.peu ?? ''}
                          onBlur={async (e) => {
                            const updated = await academyApi.updateImage(
                              lessonId,
                              img.id,
                              e.target.value.trim() || null,
                            )
                            setImages(images.map((x) => (x.id === img.id ? updated : x)))
                          }}
                          sx={{ flex: 1 }}
                        />
                        <IconButton
                          size="small"
                          disabled={idx === 0}
                          onClick={() => void handleMoveImage(idx, -1)}
                        >
                          <ArrowUpwardIcon fontSize="small" />
                        </IconButton>
                        <IconButton
                          size="small"
                          disabled={idx === images.length - 1}
                          onClick={() => void handleMoveImage(idx, 1)}
                        >
                          <ArrowDownwardIcon fontSize="small" />
                        </IconButton>
                        <IconButton
                          size="small"
                          color="error"
                          onClick={async () => {
                            await academyApi.deleteImage(lessonId, img.id)
                            setImages(images.filter((x) => x.id !== img.id))
                          }}
                        >
                          <DeleteOutlineIcon fontSize="small" />
                        </IconButton>
                      </Stack>
                    ))}
                  </Stack>
                </CardContent>
              </Card>
            </Grid>
            <Grid item xs={12} md={6}>
              <Card variant="outlined" sx={{ height: '100%' }}>
                <CardContent>
                  <Stack
                    direction="row"
                    justifyContent="space-between"
                    alignItems="center"
                    sx={{ mb: 1.5 }}
                  >
                    <Box>
                      <Typography variant="h6" fontWeight={700}>
                        {t('academy.editor.documentsTitle')}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {t('academy.editor.documentsHint')}
                      </Typography>
                    </Box>
                    <Button size="small" variant="outlined" component="label">
                      {t('academy.editor.addDocumentBtn')}
                      <input
                        hidden
                        type="file"
                        accept=".pdf,.docx,.xlsx,.pptx,.txt,.csv"
                        onChange={(e) => void handleUploadDocument(e.target.files?.[0] ?? null)}
                      />
                    </Button>
                  </Stack>
                  <Stack spacing={1}>
                    {documents.map((doc) => (
                      <Stack
                        key={doc.id}
                        direction="row"
                        spacing={1}
                        alignItems="center"
                        justifyContent="space-between"
                        sx={{ p: 1, border: '1px solid', borderColor: 'divider', borderRadius: 1 }}
                      >
                        <Box>
                          <Typography variant="body2" fontWeight={600}>
                            {doc.nom_fitxer}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            {Math.max(1, Math.round(doc.mida_bytes / 1024))} KB
                          </Typography>
                        </Box>
                        <Stack direction="row" spacing={0.5}>
                          <Button
                            size="small"
                            href={doc.url}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            {t('academy.actions.download')}
                          </Button>
                          <IconButton
                            size="small"
                            color="error"
                            onClick={async () => {
                              await academyApi.deleteDocument(lessonId, doc.id)
                              setDocuments(documents.filter((x) => x.id !== doc.id))
                            }}
                          >
                            <DeleteOutlineIcon fontSize="small" />
                          </IconButton>
                        </Stack>
                      </Stack>
                    ))}
                  </Stack>
                </CardContent>
              </Card>
            </Grid>
          </Grid>
        </>
      )}

      {/* 7. Checklist */}
      <Card variant="outlined">
        <CardContent>
          <Stack direction="row" justifyContent="space-between" alignItems="center" sx={{ mb: 1 }}>
            <Box>
              <Typography variant="h6" fontWeight={700}>
                {t('academy.editor.checklistTitle')}
              </Typography>
              <Typography variant="caption" color="text.secondary">
                {t('academy.editor.checklistIndependentNote')}
              </Typography>
            </Box>
            <Button
              size="small"
              variant="outlined"
              onClick={() => setChecklist([...checklist, { text: '' }])}
            >
              {t('academy.editor.addChecklistItem')}
            </Button>
          </Stack>
          <Stack spacing={1}>
            {checklist.map((item, idx) => (
              <Stack key={item.id ?? `new-${idx}`} direction="row" spacing={1} alignItems="center">
                <IconButton
                  size="small"
                  disabled={idx === 0}
                  onClick={() => moveChecklistItem(idx, -1)}
                >
                  <ArrowUpwardIcon fontSize="small" />
                </IconButton>
                <IconButton
                  size="small"
                  disabled={idx === checklist.length - 1}
                  onClick={() => moveChecklistItem(idx, 1)}
                >
                  <ArrowDownwardIcon fontSize="small" />
                </IconButton>
                <TextField
                  size="small"
                  fullWidth
                  placeholder={t('academy.editor.checklistPlaceholder')}
                  value={item.text}
                  onChange={(e) => {
                    const next = [...checklist]
                    next[idx] = { ...next[idx], text: e.target.value }
                    setChecklist(next)
                  }}
                />
                <IconButton
                  size="small"
                  color="error"
                  onClick={() => setChecklist(checklist.filter((_, i) => i !== idx))}
                >
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              </Stack>
            ))}
          </Stack>
        </CardContent>
      </Card>
    </Container>
  )
}
