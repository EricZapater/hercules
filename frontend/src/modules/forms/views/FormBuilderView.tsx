import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  FormControlLabel,
  Grid,
  MenuItem,
  Paper,
  Select,
  Snackbar,
  Stack,
  Switch,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState, type ChangeEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { useAuthStore } from '../../auth/store'
import { formsApi, type FormQuestionInput, type FormQuestionType } from '../api'

const QUESTION_TYPES: FormQuestionType[] = [
  'text',
  'textarea',
  'number',
  'select',
  'multiselect',
  'boolean',
]

interface DraftQuestion {
  key: string
  id?: string
  pregunta: string
  tipus: FormQuestionType
  opcions: string[]
  obligatori: boolean
  newOption: string
}

function slugifyTitle(input: string): string {
  return input
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[^a-z0-9\s-]/g, '')
    .trim()
    .replace(/\s+/g, '-')
    .replace(/-+/g, '-')
    .slice(0, 100)
}

function makeDraftKey(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
}

export function FormBuilderView() {
  const { formId } = useParams<{ formId?: string }>()
  const isEdit = Boolean(formId)
  const { t } = useTranslation()
  const navigate = useNavigate()
  const tenant = useAuthStore((s) => s.user?.tenant)

  const [loading, setLoading] = useState(isEdit)
  const [saving, setSaving] = useState(false)
  const [uploadingCover, setUploadingCover] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [snack, setSnack] = useState<string | null>(null)

  const [titol, setTitol] = useState('')
  const [slug, setSlug] = useState('')
  const [slugTouched, setSlugTouched] = useState(isEdit)
  const [descripcio, setDescripcio] = useState('')
  const [coverUrl, setCoverUrl] = useState<string | null>(null)
  const [actiu, setActiu] = useState(true)
  const [notificar, setNotificar] = useState(true)
  const [nomWeb, setNomWeb] = useState(tenant?.nom_web ?? '')
  const [responsesCount, setResponsesCount] = useState(0)
  const [structureLocked, setStructureLocked] = useState(false)
  const [questions, setQuestions] = useState<DraftQuestion[]>([
    {
      key: makeDraftKey(),
      pregunta: '',
      tipus: 'text',
      opcions: [],
      obligatori: true,
      newOption: '',
    },
  ])

  useEffect(() => {
    if (!formId) {
      setLoading(false)
      return
    }
    let active = true
    setLoading(true)
    formsApi
      .getById(formId)
      .then((detail) => {
        if (!active) return
        setTitol(detail.titol)
        setSlug(detail.slug)
        setSlugTouched(true)
        setDescripcio(detail.descripcio)
        setCoverUrl(detail.imatge_portada_url)
        setActiu(detail.actiu)
        setNotificar(detail.notificar_entrenadors)
        setNomWeb(detail.nom_web)
        setResponsesCount(detail.responses_count)
        setStructureLocked(detail.structure_locked)
        setQuestions(
          detail.questions.map((q) => ({
            key: q.id,
            id: q.id,
            pregunta: q.pregunta,
            tipus: q.tipus,
            opcions: q.opcions ?? [],
            obligatori: q.obligatori,
            newOption: '',
          })),
        )
      })
      .catch(() => {
        if (active) setError(t('common.error'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [formId, t])

  const handleTitleChange = (val: string) => {
    setTitol(val)
    if (!slugTouched) {
      setSlug(slugifyTitle(val))
    }
  }

  const updateQuestion = (index: number, patch: Partial<DraftQuestion>) => {
    setQuestions((prev) => prev.map((q, i) => (i === index ? { ...q, ...patch } : q)))
  }

  const moveQuestion = (index: number, dir: -1 | 1) => {
    const target = index + dir
    setQuestions((prev) => {
      if (target < 0 || target >= prev.length) return prev
      const copy = [...prev]
      const [item] = copy.splice(index, 1)
      copy.splice(target, 0, item)
      return copy
    })
  }

  const addQuestion = () => {
    setQuestions((prev) => [
      ...prev,
      {
        key: makeDraftKey(),
        pregunta: '',
        tipus: 'text',
        opcions: [],
        obligatori: false,
        newOption: '',
      },
    ])
  }

  const removeQuestion = (index: number) => {
    setQuestions((prev) => (prev.length <= 1 ? prev : prev.filter((_, i) => i !== index)))
  }

  const addOption = (index: number) => {
    setQuestions((prev) =>
      prev.map((q, i) => {
        if (i !== index) return q
        const val = q.newOption.trim()
        if (!val || q.opcions.includes(val)) return { ...q, newOption: '' }
        return { ...q, opcions: [...q.opcions, val], newOption: '' }
      }),
    )
  }

  const removeOption = (qIndex: number, optIndex: number) => {
    setQuestions((prev) =>
      prev.map((q, i) =>
        i === qIndex ? { ...q, opcions: q.opcions.filter((_, oi) => oi !== optIndex) } : q,
      ),
    )
  }

  const buildQuestionPayload = (): FormQuestionInput[] =>
    questions.map((q, i) => ({
      id: q.id,
      ordre: i,
      pregunta: q.pregunta.trim(),
      tipus: q.tipus,
      opcions: q.tipus === 'select' || q.tipus === 'multiselect' ? q.opcions : null,
      obligatori: q.obligatori,
    }))

  const handleSave = async () => {
    setError(null)
    setSaving(true)
    try {
      if (isEdit && formId) {
        const updated = await formsApi.update(formId, {
          titol: titol.trim(),
          slug: slug.trim(),
          descripcio: descripcio.trim(),
          actiu,
          notificar_entrenadors: notificar,
          questions: structureLocked ? undefined : buildQuestionPayload(),
        })
        setSlug(updated.slug)
        setResponsesCount(updated.responses_count)
        setStructureLocked(updated.structure_locked)
        setQuestions(
          updated.questions.map((q) => ({
            key: q.id,
            id: q.id,
            pregunta: q.pregunta,
            tipus: q.tipus,
            opcions: q.opcions ?? [],
            obligatori: q.obligatori,
            newOption: '',
          })),
        )
        setSnack(t('forms.builder.saved'))
      } else {
        const created = await formsApi.create({
          titol: titol.trim(),
          slug: slug.trim() || undefined,
          descripcio: descripcio.trim(),
          actiu,
          notificar_entrenadors: notificar,
          questions: buildQuestionPayload(),
        })
        setSnack(t('forms.builder.saved'))
        navigate(`/forms/${created.id}/edit`, { replace: true })
      }
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'FORM_SLUG_TAKEN') {
        setError(t('forms.builder.slugTaken'))
      } else if (apiErr.code === 'FORM_HAS_RESPONSES') {
        setError(t('forms.builder.hasResponsesConflict'))
      } else if (apiErr.code === 'VALIDATION_ERROR') {
        setError(t('forms.builder.validationError'))
      } else {
        setError(apiErr.message)
      }
    } finally {
      setSaving(false)
    }
  }

  const handleClone = async () => {
    if (!formId) return
    setError(null)
    try {
      const cloned = await formsApi.clone(formId)
      navigate(`/forms/${cloned.id}/edit`, { replace: true })
    } catch (err) {
      setError(extractApiError(err).message)
    }
  }

  const handleCoverChange = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file || !formId) return
    setError(null)
    setUploadingCover(true)
    try {
      const res = await formsApi.uploadCover(formId, file)
      setCoverUrl(res.imatge_portada_url)
      setSnack(t('forms.builder.coverUploaded'))
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.status === 413 || apiErr.code === 'FILE_TOO_LARGE') {
        setError(t('forms.builder.coverTooLarge'))
      } else if (apiErr.code === 'INVALID_IMAGE_TYPE') {
        setError(t('forms.builder.coverInvalidType'))
      } else {
        setError(apiErr.message)
      }
    } finally {
      setUploadingCover(false)
    }
  }

  const handleRemoveCover = async () => {
    if (!formId) return
    setError(null)
    try {
      await formsApi.deleteCover(formId)
      setCoverUrl(null)
      setSnack(t('forms.builder.coverDeleted'))
    } catch (err) {
      setError(extractApiError(err).message)
    }
  }

  if (loading) {
    return (
      <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress aria-label={t('common.loading')} />
      </Box>
    )
  }

  const previewImg = coverUrl ?? tenant?.logo_url ?? null

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
        <RouterLink to="/forms" style={{ color: 'inherit' }}>
          {t('forms.list.title')}
        </RouterLink>{' '}
        / {isEdit ? t('forms.builder.editTitle') : t('forms.builder.createTitle')}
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
            {isEdit ? t('forms.builder.editTitle') : t('forms.builder.createTitle')}
          </Typography>
          <Typography color="text.secondary">{t('forms.builder.subtitle')}</Typography>
        </Box>
        <Stack direction="row" spacing={1} flexWrap="wrap">
          {isEdit && nomWeb && slug && (
            <Button
              component={RouterLink}
              to={`/t/${nomWeb}/forms/${slug}`}
              target="_blank"
              variant="outlined"
            >
              {t('forms.builder.previewPublic')}
            </Button>
          )}
          {isEdit && (
            <Button variant="outlined" onClick={() => void handleClone()}>
              {t('forms.builder.clone')}
            </Button>
          )}
          <Button variant="contained" disabled={saving} onClick={() => void handleSave()}>
            {t('forms.builder.save')}
          </Button>
        </Stack>
      </Stack>

      {error && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError(null)}>
          {error}
        </Alert>
      )}

      <Grid container spacing={2.5}>
        <Grid item xs={12} md={4}>
          <Stack spacing={2}>
            <Paper variant="outlined" sx={{ p: 2.5 }}>
              <Typography variant="h6" fontWeight={700} sx={{ mb: 2 }}>
                {t('forms.builder.generalConfig')}
              </Typography>
              <Stack spacing={2}>
                <TextField
                  label={t('forms.builder.fieldTitle')}
                  required
                  fullWidth
                  size="small"
                  value={titol}
                  onChange={(e) => handleTitleChange(e.target.value)}
                />
                <TextField
                  label={t('forms.builder.fieldSlug')}
                  required
                  fullWidth
                  size="small"
                  value={slug}
                  onChange={(e) => {
                    setSlugTouched(true)
                    setSlug(e.target.value.toLowerCase())
                  }}
                  helperText={t('forms.builder.slugHelper')}
                />
                <TextField
                  label={t('forms.builder.fieldDescription')}
                  fullWidth
                  multiline
                  minRows={3}
                  size="small"
                  value={descripcio}
                  onChange={(e) => setDescripcio(e.target.value)}
                />

                <Box>
                  <Typography variant="subtitle2" sx={{ mb: 1 }}>
                    {t('forms.builder.coverLabel')}
                  </Typography>
                  {coverUrl && (
                    <Box
                      component="img"
                      src={coverUrl}
                      alt={titol}
                      sx={{
                        width: '100%',
                        height: 120,
                        objectFit: 'cover',
                        borderRadius: 1,
                        border: '1px solid',
                        borderColor: 'divider',
                        mb: 1,
                      }}
                    />
                  )}
                  {isEdit ? (
                    <Stack direction="row" spacing={1}>
                      <Button
                        variant="outlined"
                        component="label"
                        size="small"
                        disabled={uploadingCover}
                      >
                        {coverUrl
                          ? t('forms.builder.coverReplace')
                          : t('forms.builder.coverUpload')}
                        <input
                          type="file"
                          hidden
                          accept="image/jpeg,image/png,image/webp"
                          onChange={(e) => void handleCoverChange(e)}
                        />
                      </Button>
                      {coverUrl && (
                        <Button size="small" color="error" onClick={() => void handleRemoveCover()}>
                          {t('forms.builder.coverRemove')}
                        </Button>
                      )}
                    </Stack>
                  ) : (
                    <Typography variant="caption" color="text.secondary">
                      {t('forms.builder.coverSaveFirst')}
                    </Typography>
                  )}
                  <Typography
                    variant="caption"
                    color="text.secondary"
                    sx={{ display: 'block', mt: 0.5 }}
                  >
                    {t('forms.builder.coverHelper')}
                  </Typography>
                </Box>

                <FormControlLabel
                  control={<Switch checked={actiu} onChange={(e) => setActiu(e.target.checked)} />}
                  label={
                    <Box>
                      <Typography variant="body2" fontWeight={600}>
                        {t('forms.builder.activeLabel')}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {t('forms.builder.activeHelper')}
                      </Typography>
                    </Box>
                  }
                />
                <FormControlLabel
                  control={
                    <Switch checked={notificar} onChange={(e) => setNotificar(e.target.checked)} />
                  }
                  label={
                    <Box>
                      <Typography variant="body2" fontWeight={600}>
                        {t('forms.builder.notifyLabel')}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {t('forms.builder.notifyHelper')}
                      </Typography>
                    </Box>
                  }
                />
              </Stack>
            </Paper>

            <Paper variant="outlined" sx={{ overflow: 'hidden' }}>
              <Box sx={{ px: 2, py: 1.5, borderBottom: '1px solid', borderColor: 'divider' }}>
                <Typography variant="subtitle2" fontWeight={700}>
                  {t('forms.builder.ogPreviewTitle')}
                </Typography>
              </Box>
              {previewImg ? (
                <Box
                  component="img"
                  src={previewImg}
                  alt="OG"
                  sx={{ width: '100%', height: 110, objectFit: 'cover', display: 'block' }}
                />
              ) : (
                <Box
                  sx={{
                    height: 90,
                    bgcolor: 'primary.main',
                    color: 'primary.contrastText',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: 12,
                  }}
                >
                  {tenant?.nom_comercial ?? t('app.name')}
                </Box>
              )}
              <Box sx={{ p: 1.5, bgcolor: 'grey.50' }}>
                <Typography
                  variant="caption"
                  color="text.secondary"
                  sx={{ textTransform: 'uppercase' }}
                >
                  {tenant?.nom_comercial ?? t('app.name')}
                </Typography>
                <Typography variant="subtitle2" fontWeight={700}>
                  {titol || t('forms.builder.fieldTitle')}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  {descripcio || tenant?.nom_comercial || ''}
                </Typography>
              </Box>
            </Paper>
          </Stack>
        </Grid>

        <Grid item xs={12} md={8}>
          <Paper variant="outlined" sx={{ p: 2.5 }}>
            <Stack
              direction="row"
              justifyContent="space-between"
              alignItems="center"
              sx={{ mb: 2 }}
              flexWrap="wrap"
              gap={1}
            >
              <Typography variant="h6" fontWeight={700}>
                {t('forms.builder.questionsTitle', { count: questions.length })}
              </Typography>
              {!structureLocked && (
                <Button variant="contained" size="small" onClick={addQuestion}>
                  + {t('forms.builder.addQuestion')}
                </Button>
              )}
            </Stack>

            <Alert severity="info" sx={{ mb: 2 }}>
              {t('forms.builder.fixedContactNotice')}
            </Alert>

            {structureLocked && (
              <Alert
                severity="warning"
                sx={{ mb: 2 }}
                action={
                  <Button color="inherit" size="small" onClick={() => void handleClone()}>
                    {t('forms.builder.cloneNewVersion')}
                  </Button>
                }
              >
                {t('forms.builder.lockedNotice', { count: responsesCount })}
              </Alert>
            )}

            <Stack spacing={1.5}>
              {questions.map((q, index) => (
                <Paper
                  key={q.key}
                  variant="outlined"
                  sx={{ p: 2, bgcolor: structureLocked ? 'grey.50' : 'background.paper' }}
                >
                  <Stack
                    direction="row"
                    justifyContent="space-between"
                    alignItems="center"
                    sx={{ mb: 1.5 }}
                  >
                    <Stack direction="row" spacing={1} alignItems="center">
                      <Typography variant="subtitle2" fontWeight={700} color="primary">
                        #{index + 1} · {t(`forms.builder.types.${q.tipus}`)}
                      </Typography>
                      {structureLocked && (
                        <Chip size="small" color="warning" label={t('forms.builder.lockedBadge')} />
                      )}
                    </Stack>
                    {!structureLocked && (
                      <Stack direction="row" spacing={0.5}>
                        <Button
                          size="small"
                          disabled={index === 0}
                          onClick={() => moveQuestion(index, -1)}
                          aria-label={t('forms.builder.moveUp')}
                        >
                          ↑
                        </Button>
                        <Button
                          size="small"
                          disabled={index === questions.length - 1}
                          onClick={() => moveQuestion(index, 1)}
                          aria-label={t('forms.builder.moveDown')}
                        >
                          ↓
                        </Button>
                        <Button
                          size="small"
                          color="error"
                          disabled={questions.length <= 1}
                          onClick={() => removeQuestion(index)}
                        >
                          {t('forms.builder.removeQuestion')}
                        </Button>
                      </Stack>
                    )}
                  </Stack>

                  <Grid container spacing={1.5}>
                    <Grid item xs={12} sm={8}>
                      <TextField
                        label={t('forms.builder.questionText')}
                        size="small"
                        fullWidth
                        disabled={structureLocked}
                        value={q.pregunta}
                        onChange={(e) => updateQuestion(index, { pregunta: e.target.value })}
                      />
                    </Grid>
                    <Grid item xs={12} sm={4}>
                      <Select
                        size="small"
                        fullWidth
                        disabled={structureLocked}
                        value={q.tipus}
                        inputProps={{ 'aria-label': t('forms.builder.questionType') }}
                        onChange={(e) => {
                          const tipus = e.target.value as FormQuestionType
                          updateQuestion(index, {
                            tipus,
                            opcions: tipus === 'select' || tipus === 'multiselect' ? q.opcions : [],
                          })
                        }}
                      >
                        {QUESTION_TYPES.map((qt) => (
                          <MenuItem key={qt} value={qt}>
                            {t(`forms.builder.types.${qt}`)}
                          </MenuItem>
                        ))}
                      </Select>
                    </Grid>
                  </Grid>

                  {(q.tipus === 'select' || q.tipus === 'multiselect') && (
                    <Box sx={{ mt: 1.5 }}>
                      <Typography
                        variant="caption"
                        color="text.secondary"
                        sx={{ display: 'block', mb: 0.5 }}
                      >
                        {t('forms.builder.optionsLabel')}
                      </Typography>
                      <Stack
                        direction="row"
                        spacing={0.75}
                        flexWrap="wrap"
                        sx={{ mb: structureLocked ? 0 : 1 }}
                      >
                        {q.opcions.map((opt, oi) => (
                          <Chip
                            key={opt}
                            size="small"
                            color="primary"
                            variant="outlined"
                            label={opt}
                            onDelete={structureLocked ? undefined : () => removeOption(index, oi)}
                          />
                        ))}
                      </Stack>
                      {!structureLocked && (
                        <Stack direction="row" spacing={1}>
                          <TextField
                            size="small"
                            placeholder={t('forms.builder.optionPlaceholder')}
                            value={q.newOption}
                            onChange={(e) => updateQuestion(index, { newOption: e.target.value })}
                            onKeyDown={(e) => {
                              if (e.key === 'Enter') {
                                e.preventDefault()
                                addOption(index)
                              }
                            }}
                          />
                          <Button size="small" variant="outlined" onClick={() => addOption(index)}>
                            + {t('forms.builder.addOption')}
                          </Button>
                        </Stack>
                      )}
                    </Box>
                  )}

                  <FormControlLabel
                    sx={{ mt: 1 }}
                    control={
                      <Switch
                        size="small"
                        disabled={structureLocked}
                        checked={q.obligatori}
                        onChange={(e) => updateQuestion(index, { obligatori: e.target.checked })}
                      />
                    }
                    label={
                      <Typography variant="caption">
                        {q.obligatori ? t('forms.builder.required') : t('forms.builder.optional')}
                      </Typography>
                    }
                  />
                </Paper>
              ))}
            </Stack>
          </Paper>
        </Grid>
      </Grid>

      <Snackbar
        open={Boolean(snack)}
        autoHideDuration={3000}
        onClose={() => setSnack(null)}
        message={snack}
      />
    </Container>
  )
}
