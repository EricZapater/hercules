import {
  Alert,
  Avatar,
  Box,
  Button,
  Checkbox,
  CircularProgress,
  Container,
  Divider,
  FormControlLabel,
  FormGroup,
  MenuItem,
  Paper,
  Radio,
  RadioGroup,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { setAppLanguage, type SupportedLanguage } from '../../../i18n'
import { useAuthStore } from '../../auth/store'
import { formsApi, type PublicFormResponse } from '../api'

export function FormPublicView() {
  const { nom_web: nomWeb, slug } = useParams<{ nom_web: string; slug: string }>()
  const { t, i18n } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const setPublicBranding = useAuthStore((s) => s.setPublicBranding)

  const [data, setData] = useState<PublicFormResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [notFound, setNotFound] = useState(false)

  const [nom, setNom] = useState('')
  const [cognoms, setCognoms] = useState('')
  const [email, setEmail] = useState('')
  const [website, setWebsite] = useState('') // honeypot ocult
  const [answers, setAnswers] = useState<
    Record<string, string | number | boolean | string[] | null>
  >({})

  const [submitting, setSubmitting] = useState(false)
  const [submitted, setSubmitted] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const sameTenantUser =
    user && user.tenant?.nom_web && nomWeb && user.tenant.nom_web === nomWeb ? user : null

  useEffect(() => {
    if (!nomWeb || !slug) {
      setNotFound(true)
      setLoading(false)
      return
    }
    let active = true
    setLoading(true)
    setNotFound(false)
    formsApi
      .getPublicForm(nomWeb, slug)
      .then((res) => {
        if (!active) return
        setData(res)
        setPublicBranding(res.tenant)
        if (!localStorage.getItem('hercules_lang')) {
          setAppLanguage(res.tenant.idioma_defecte)
        }
      })
      .catch(() => {
        if (!active) return
        setPublicBranding(null)
        setNotFound(true)
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [nomWeb, slug, setPublicBranding])

  useEffect(() => {
    if (sameTenantUser) {
      setNom(sameTenantUser.nom ?? '')
      setCognoms(sameTenantUser.cognoms ?? '')
      setEmail(sameTenantUser.email ?? '')
    }
  }, [sameTenantUser])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (!nomWeb || !slug || !data) return
    setError(null)
    setSubmitting(true)
    try {
      const answerInputs = data.form.questions.map((q) => {
        const raw = answers[q.id]
        if (q.tipus === 'number') {
          if (raw === undefined || raw === null || raw === '') {
            return { question_id: q.id, value: null }
          }
          const num = Number(raw)
          return { question_id: q.id, value: Number.isNaN(num) ? null : num }
        }
        return { question_id: q.id, value: raw ?? null }
      })

      await formsApi.submitPublicResponse(nomWeb, slug, {
        nom: nom.trim(),
        cognoms: cognoms.trim(),
        email: email.trim(),
        answers: answerInputs,
        website,
      })
      setSubmitted(true)
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'FORM_ALREADY_SUBMITTED') {
        setError(t('forms.public.alreadySubmitted'))
      } else if (apiErr.status === 429 || apiErr.code === 'RATE_LIMIT_EXCEEDED') {
        setError(t('forms.public.rateLimited'))
      } else if (apiErr.code === 'VALIDATION_ERROR') {
        setError(t('forms.public.validationError'))
      } else {
        setError(apiErr.message)
      }
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <Box
        sx={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
      >
        <CircularProgress aria-label={t('common.loading')} />
      </Box>
    )
  }

  if (notFound || !data) {
    return (
      <Container maxWidth="sm" sx={{ py: 10 }}>
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography variant="h5" fontWeight={700} gutterBottom>
            {t('forms.public.notFoundTitle')}
          </Typography>
          <Typography color="text.secondary" sx={{ mb: 3 }}>
            {t('forms.public.notFoundBody')}
          </Typography>
          <Button component={RouterLink} to="/login" variant="outlined">
            {t('forms.public.backHome')}
          </Button>
        </Paper>
      </Container>
    )
  }

  const brand = data.tenant

  return (
    <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
      <Box
        sx={{
          bgcolor: 'background.paper',
          borderBottom: '1px solid',
          borderColor: 'divider',
          px: 3,
          py: 1.5,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <Stack direction="row" spacing={1.25} alignItems="center">
          <Avatar
            src={brand.logo_url ?? undefined}
            variant="rounded"
            sx={{ width: 34, height: 34, bgcolor: 'primary.main', fontSize: 13 }}
          >
            {brand.nom_comercial.slice(0, 2).toUpperCase()}
          </Avatar>
          <Typography fontWeight={700} color="primary">
            {brand.nom_comercial}
          </Typography>
        </Stack>
        <Select
          size="small"
          value={(i18n.language || 'ca').slice(0, 2)}
          onChange={(e) => setAppLanguage(e.target.value as SupportedLanguage)}
          inputProps={{ 'aria-label': t('app.language') }}
        >
          <MenuItem value="ca">CA</MenuItem>
          <MenuItem value="es">ES</MenuItem>
          <MenuItem value="en">EN</MenuItem>
        </Select>
      </Box>

      <Container maxWidth="sm" sx={{ py: 4 }}>
        <Paper variant="outlined" sx={{ overflow: 'hidden' }}>
          {data.form.imatge_portada_url ? (
            <Box sx={{ position: 'relative' }}>
              <Box
                component="img"
                src={data.form.imatge_portada_url}
                alt={data.form.titol}
                sx={{ width: '100%', height: 180, objectFit: 'cover', display: 'block' }}
              />
              <Box sx={{ p: 3, bgcolor: 'primary.main', color: 'primary.contrastText' }}>
                <Typography variant="h5" fontWeight={700}>
                  {data.form.titol}
                </Typography>
                {data.form.descripcio && (
                  <Typography variant="body2" sx={{ mt: 0.5, opacity: 0.92 }}>
                    {data.form.descripcio}
                  </Typography>
                )}
              </Box>
            </Box>
          ) : (
            <Box sx={{ p: 3, bgcolor: 'primary.main', color: 'primary.contrastText' }}>
              <Typography variant="h5" fontWeight={700}>
                {data.form.titol}
              </Typography>
              {data.form.descripcio && (
                <Typography variant="body2" sx={{ mt: 0.5, opacity: 0.92 }}>
                  {data.form.descripcio}
                </Typography>
              )}
            </Box>
          )}

          <Box sx={{ p: 3 }}>
            {submitted ? (
              <Box sx={{ textAlign: 'center', py: 3 }}>
                <Alert severity="success" sx={{ mb: 2, justifyContent: 'center' }}>
                  <Typography fontWeight={700}>{t('forms.public.successTitle')}</Typography>
                </Alert>
                <Typography color="text.secondary">
                  {t('forms.public.successBody', { club: brand.nom_comercial })}
                </Typography>
              </Box>
            ) : (
              <Box component="form" onSubmit={(e) => void handleSubmit(e)}>
                {sameTenantUser && (
                  <Alert severity="info" sx={{ mb: 2 }}>
                    {sameTenantUser.role === 'athlete'
                      ? t('forms.public.loggedInAthleteNotice', {
                          name: `${sameTenantUser.nom} ${sameTenantUser.cognoms}`.trim(),
                          email: sameTenantUser.email,
                        })
                      : t('forms.public.loggedInCoachNotice', {
                          name: `${sameTenantUser.nom} ${sameTenantUser.cognoms}`.trim(),
                          email: sameTenantUser.email,
                        })}
                  </Alert>
                )}

                {error && (
                  <Alert severity="error" sx={{ mb: 2 }}>
                    {error}
                  </Alert>
                )}

                {/* Honeypot ocult anti-spam */}
                <Box sx={{ position: 'absolute', left: '-9999px' }} aria-hidden="true">
                  <input
                    tabIndex={-1}
                    autoComplete="off"
                    name="website"
                    value={website}
                    onChange={(e) => setWebsite(e.target.value)}
                  />
                </Box>

                <Typography variant="overline" color="primary" fontWeight={700}>
                  {t('forms.public.contactSection')}
                </Typography>
                <Divider sx={{ mb: 2 }} />

                <Stack spacing={2} sx={{ mb: 3 }}>
                  <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                    <TextField
                      label={t('forms.public.nom')}
                      required
                      fullWidth
                      size="small"
                      value={nom}
                      onChange={(e) => setNom(e.target.value)}
                    />
                    <TextField
                      label={t('forms.public.cognoms')}
                      fullWidth
                      size="small"
                      value={cognoms}
                      onChange={(e) => setCognoms(e.target.value)}
                    />
                  </Stack>
                  <TextField
                    label={t('forms.public.email')}
                    type="email"
                    required
                    fullWidth
                    size="small"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    helperText={t('forms.public.emailHelper')}
                  />
                </Stack>

                <Typography variant="overline" color="primary" fontWeight={700}>
                  {t('forms.public.questionsSection')}
                </Typography>
                <Divider sx={{ mb: 2 }} />

                <Stack spacing={2.5} sx={{ mb: 3 }}>
                  {data.form.questions.map((q, idx) => (
                    <Box key={q.id}>
                      <Typography
                        variant="body2"
                        fontWeight={600}
                        component="label"
                        htmlFor={`public-q-${q.id}`}
                        sx={{ mb: 0.75, display: 'block' }}
                      >
                        {idx + 1}. {q.pregunta}
                        {q.obligatori && (
                          <Box component="span" sx={{ color: 'error.main', ml: 0.5 }}>
                            *
                          </Box>
                        )}
                      </Typography>

                      {q.tipus === 'text' && (
                        <TextField
                          id={`public-q-${q.id}`}
                          size="small"
                          fullWidth
                          required={q.obligatori}
                          inputProps={{ 'aria-label': q.pregunta }}
                          value={String(answers[q.id] ?? '')}
                          onChange={(e) => setAnswers((p) => ({ ...p, [q.id]: e.target.value }))}
                        />
                      )}

                      {q.tipus === 'textarea' && (
                        <TextField
                          id={`public-q-${q.id}`}
                          size="small"
                          fullWidth
                          multiline
                          minRows={3}
                          required={q.obligatori}
                          inputProps={{ 'aria-label': q.pregunta }}
                          value={String(answers[q.id] ?? '')}
                          onChange={(e) => setAnswers((p) => ({ ...p, [q.id]: e.target.value }))}
                        />
                      )}

                      {q.tipus === 'number' && (
                        <TextField
                          id={`public-q-${q.id}`}
                          size="small"
                          type="number"
                          fullWidth
                          required={q.obligatori}
                          inputProps={{ 'aria-label': q.pregunta }}
                          value={answers[q.id] ?? ''}
                          onChange={(e) => setAnswers((p) => ({ ...p, [q.id]: e.target.value }))}
                        />
                      )}

                      {q.tipus === 'select' && (
                        <Select
                          id={`public-q-${q.id}`}
                          size="small"
                          fullWidth
                          displayEmpty
                          required={q.obligatori}
                          inputProps={{ 'aria-label': q.pregunta }}
                          value={String(answers[q.id] ?? '')}
                          onChange={(e) => setAnswers((p) => ({ ...p, [q.id]: e.target.value }))}
                        >
                          <MenuItem value="">{t('forms.public.selectPlaceholder')}</MenuItem>
                          {(q.opcions ?? []).map((opt) => (
                            <MenuItem key={opt} value={opt}>
                              {opt}
                            </MenuItem>
                          ))}
                        </Select>
                      )}

                      {q.tipus === 'multiselect' && (
                        <FormGroup>
                          {(q.opcions ?? []).map((opt) => {
                            const current = Array.isArray(answers[q.id])
                              ? (answers[q.id] as string[])
                              : []
                            const checked = current.includes(opt)
                            return (
                              <FormControlLabel
                                key={opt}
                                control={
                                  <Checkbox
                                    size="small"
                                    checked={checked}
                                    onChange={(e) => {
                                      const next = e.target.checked
                                        ? [...current, opt]
                                        : current.filter((v) => v !== opt)
                                      setAnswers((p) => ({ ...p, [q.id]: next }))
                                    }}
                                  />
                                }
                                label={opt}
                              />
                            )
                          })}
                        </FormGroup>
                      )}

                      {q.tipus === 'boolean' && (
                        <RadioGroup
                          row
                          value={
                            answers[q.id] === undefined || answers[q.id] === null
                              ? ''
                              : String(answers[q.id])
                          }
                          onChange={(e) =>
                            setAnswers((p) => ({ ...p, [q.id]: e.target.value === 'true' }))
                          }
                        >
                          <FormControlLabel
                            value="true"
                            control={<Radio size="small" required={q.obligatori} />}
                            label={t('forms.public.yes')}
                          />
                          <FormControlLabel
                            value="false"
                            control={<Radio size="small" required={q.obligatori} />}
                            label={t('forms.public.no')}
                          />
                        </RadioGroup>
                      )}
                    </Box>
                  ))}
                </Stack>

                <Button type="submit" variant="contained" fullWidth disabled={submitting}>
                  {submitting ? t('forms.public.submitting') : t('forms.public.submit')}
                </Button>
              </Box>
            )}
          </Box>
        </Paper>
      </Container>
    </Box>
  )
}
