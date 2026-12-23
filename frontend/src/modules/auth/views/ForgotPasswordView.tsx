import {
  Alert,
  Box,
  Button,
  Container,
  Link,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { authApi } from '../api'

export function ForgotPasswordView() {
  const { t } = useTranslation()
  const [email, setEmail] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [sent, setSent] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    if (!email.includes('@')) {
      setError(t('auth.forgot.invalidEmail'))
      return
    }
    setSubmitting(true)
    try {
      await authApi.forgotPassword({ email })
      setSent(true)
    } catch {
      setError(t('auth.forgot.invalidEmail'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        bgcolor: 'background.default',
        py: 6,
      }}
    >
      <Container maxWidth="xs">
        <Paper variant="outlined" sx={{ p: 4 }}>
          {sent ? (
            <>
              <Typography variant="h5" fontWeight={700} gutterBottom>
                {t('auth.forgot.sentTitle')}
              </Typography>
              <Alert severity="success" sx={{ mb: 2 }}>
                {t('auth.forgot.sentMessage')}
              </Alert>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                {t('auth.forgot.expiresHint')}
              </Typography>
            </>
          ) : (
            <>
              <Typography variant="h5" fontWeight={700} gutterBottom>
                {t('auth.forgot.title')}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                {t('auth.forgot.subtitle')}
              </Typography>
              <Box component="form" onSubmit={handleSubmit} noValidate>
                <Stack spacing={2}>
                  <TextField
                    label={t('auth.login.email')}
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                    fullWidth
                  />
                  {error && <Alert severity="error">{error}</Alert>}
                  <Button type="submit" variant="contained" fullWidth disabled={submitting}>
                    {t('auth.forgot.submit')}
                  </Button>
                </Stack>
              </Box>
            </>
          )}

          <Box sx={{ mt: 2.5 }}>
            <Link component={RouterLink} to="/login" variant="body2" fontWeight={600}>
              ‹ {t('auth.forgot.backToLogin')}
            </Link>
          </Box>
        </Paper>
      </Container>
    </Box>
  )
}
