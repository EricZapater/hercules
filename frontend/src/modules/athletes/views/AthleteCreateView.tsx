import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Checkbox,
  Chip,
  Container,
  FormControl,
  FormControlLabel,
  FormHelperText,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { isAxiosError } from 'axios'
import { type FormEvent, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate } from 'react-router-dom'

import { useAuthStore } from '../../auth/store'
import { tenantsApi, type TenantCoach } from '../../tenants/api'
import { athletesApi, type Language } from '../api'

function generateTempPassword(): string {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789!@#$%'
  const values = new Uint32Array(12)
  crypto.getRandomValues(values)
  return Array.from(values, (v) => chars[v % chars.length]).join('')
}

export function AthleteCreateView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const isTenantAdmin = user?.role === 'coach' && user.is_tenant_admin

  const [nom, setNom] = useState('')
  const [cognoms, setCognoms] = useState('')
  const [email, setEmail] = useState('')
  const [dataNaixement, setDataNaixement] = useState('')
  const [idioma, setIdioma] = useState<Language>(user?.tenant?.idioma_defecte ?? 'ca')
  const [coachId, setCoachId] = useState(user?.id ?? '')
  const [temporaryPassword, setTemporaryPassword] = useState('')
  const [notesEntrenador, setNotesEntrenador] = useState('')
  const [sendWelcomeEmail, setSendWelcomeEmail] = useState(true)
  const [coaches, setCoaches] = useState<TenantCoach[]>([])
  const [submitting, setSubmitting] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  useEffect(() => {
    if (!isTenantAdmin) return
    let active = true
    tenantsApi
      .listCoaches({ actiu: true, page: 1, page_size: 50 })
      .then((res) => {
        if (active) setCoaches(res.items)
      })
      .catch(() => {
        if (active) setCoaches([])
      })
    return () => {
      active = false
    }
  }, [isTenantAdmin])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setErrorMsg(null)
    setFieldErrors({})

    if (dataNaixement && !/^\d{4}-\d{2}-\d{2}$/.test(dataNaixement)) {
      setFieldErrors({ data_naixement: t('athletes.create.birthDateInvalid') })
      return
    }

    setSubmitting(true)
    try {
      const created = await athletesApi.createAthlete({
        nom: nom.trim(),
        cognoms: cognoms.trim(),
        email: email.trim(),
        data_naixement: dataNaixement.trim() || null,
        idioma,
        coach_id: isTenantAdmin ? coachId || null : undefined,
        temporary_password: temporaryPassword,
        notes_entrenador: notesEntrenador.trim(),
        send_welcome_email: sendWelcomeEmail,
      })
      navigate(`/athletes/${created.id}`, { replace: true })
    } catch (err) {
      if (isAxiosError(err)) {
        const apiErr = err.response?.data?.error as
          { code?: string; fields?: Record<string, string> } | undefined
        if (err.response?.status === 409 && apiErr?.code === 'EMAIL_TAKEN') {
          setErrorMsg(t('athletes.create.emailTaken'))
          setFieldErrors({ email: t('athletes.create.emailTaken') })
        } else if (err.response?.status === 409 && apiErr?.code === 'ATHLETE_LIMIT_REACHED') {
          setErrorMsg(t('tenants.form.athleteLimitReached'))
        } else if (err.response?.status === 400) {
          setErrorMsg(t('athletes.create.validationError'))
          setFieldErrors(apiErr?.fields ?? {})
        } else {
          setErrorMsg(t('common.error'))
        }
      } else {
        setErrorMsg(t('common.error'))
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Button component={RouterLink} to="/athletes" size="small" sx={{ mb: 2 }}>
        ‹ {t('athletes.create.backToList')}
      </Button>

      <Typography variant="h4" fontWeight={700} gutterBottom>
        {t('athletes.create.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
        {t('athletes.create.subtitle')}
      </Typography>

      <Card variant="outlined">
        <CardContent>
          <Box component="form" onSubmit={(e) => void handleSubmit(e)}>
            <Stack spacing={2.5}>
              {errorMsg && <Alert severity="error">{errorMsg}</Alert>}

              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  fullWidth
                  required
                  label={t('athletes.create.firstName')}
                  value={nom}
                  onChange={(e) => setNom(e.target.value)}
                  error={Boolean(fieldErrors.nom)}
                  helperText={fieldErrors.nom}
                />
                <TextField
                  fullWidth
                  label={t('athletes.create.lastName')}
                  value={cognoms}
                  onChange={(e) => setCognoms(e.target.value)}
                  error={Boolean(fieldErrors.cognoms)}
                  helperText={fieldErrors.cognoms}
                />
              </Stack>

              <TextField
                fullWidth
                required
                type="email"
                label={t('athletes.create.email')}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                error={Boolean(fieldErrors.email)}
                helperText={fieldErrors.email ?? t('athletes.create.emailHint')}
              />

              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  fullWidth
                  type="date"
                  label={t('athletes.create.birthDate')}
                  value={dataNaixement}
                  onChange={(e) => setDataNaixement(e.target.value)}
                  InputLabelProps={{ shrink: true }}
                  error={Boolean(fieldErrors.data_naixement)}
                  helperText={fieldErrors.data_naixement}
                />
                <FormControl fullWidth>
                  <InputLabel id="create-athlete-lang-label">
                    {t('athletes.create.language')}
                  </InputLabel>
                  <Select
                    labelId="create-athlete-lang-label"
                    label={t('athletes.create.language')}
                    value={idioma}
                    onChange={(e) => setIdioma(e.target.value as Language)}
                  >
                    <MenuItem value="ca">{t('athletes.languages.ca')}</MenuItem>
                    <MenuItem value="es">{t('athletes.languages.es')}</MenuItem>
                    <MenuItem value="en">{t('athletes.languages.en')}</MenuItem>
                  </Select>
                </FormControl>
              </Stack>

              {isTenantAdmin ? (
                <FormControl fullWidth error={Boolean(fieldErrors.coach_id)}>
                  <InputLabel id="create-athlete-coach-label">
                    {t('athletes.create.coach')}
                  </InputLabel>
                  <Select
                    labelId="create-athlete-coach-label"
                    label={t('athletes.create.coach')}
                    value={coachId}
                    onChange={(e) => setCoachId(e.target.value)}
                  >
                    {coaches.length === 0 && user && (
                      <MenuItem value={user.id}>{`${user.nom} ${user.cognoms}`.trim()}</MenuItem>
                    )}
                    {coaches.map((c) => (
                      <MenuItem key={c.id} value={c.id}>
                        {`${c.nom} ${c.cognoms}`.trim()}
                      </MenuItem>
                    ))}
                  </Select>
                  <FormHelperText>
                    {fieldErrors.coach_id ?? t('athletes.create.coachHint')}
                  </FormHelperText>
                </FormControl>
              ) : (
                <TextField
                  fullWidth
                  disabled
                  label={t('athletes.create.coach')}
                  value={t('athletes.create.coachSelfAssigned', {
                    name: `${user?.nom ?? ''} ${user?.cognoms ?? ''}`.trim(),
                  })}
                />
              )}

              <Stack direction="row" spacing={1.5} alignItems="flex-start">
                <TextField
                  fullWidth
                  required
                  type="password"
                  label={t('athletes.create.tempPassword')}
                  value={temporaryPassword}
                  onChange={(e) => setTemporaryPassword(e.target.value)}
                  error={Boolean(fieldErrors.temporary_password)}
                  helperText={
                    fieldErrors.temporary_password ?? t('athletes.create.tempPasswordHint')
                  }
                />
                <Button
                  variant="outlined"
                  sx={{ mt: 1, whiteSpace: 'nowrap' }}
                  onClick={() => setTemporaryPassword(generateTempPassword())}
                >
                  {t('athletes.create.generatePassword')}
                </Button>
              </Stack>

              <Box>
                <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: 1 }}>
                  <Typography variant="body2" fontWeight={600}>
                    {t('athletes.create.coachNotes')}
                  </Typography>
                  <Chip size="small" color="warning" label={t('athletes.create.privateBadge')} />
                </Stack>
                <TextField
                  fullWidth
                  multiline
                  minRows={3}
                  value={notesEntrenador}
                  onChange={(e) => setNotesEntrenador(e.target.value)}
                  helperText={t('athletes.create.coachNotesHint')}
                />
              </Box>

              <FormControlLabel
                control={
                  <Checkbox
                    checked={sendWelcomeEmail}
                    onChange={(e) => setSendWelcomeEmail(e.target.checked)}
                  />
                }
                label={t('athletes.create.sendWelcome')}
              />

              <Stack direction="row" spacing={1.5} justifyContent="flex-end">
                <Button component={RouterLink} to="/athletes" variant="outlined">
                  {t('common.cancel')}
                </Button>
                <Button type="submit" variant="contained" disabled={submitting}>
                  {t('athletes.create.submit')}
                </Button>
              </Stack>
            </Stack>
          </Box>
        </CardContent>
      </Card>
    </Container>
  )
}
