import { Alert, Box, Button, Container, Paper, Stack, TextField, Typography } from '@mui/material'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useSearchParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { authApi } from '../api'

export function ResetPasswordView() {
  const { t } = useTranslation()
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''

  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [invalidToken, setInvalidToken] = useState(token.length < 16)
  const [success, setSuccess] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    if (newPassword.length < 8) {
      setError(t('auth.reset.minHint'))
      return
    }
    if (newPassword !== confirmPassword) {
      setError(t('auth.reset.mismatch'))
      return
    }
    setSubmitting(true)
    try {
      await authApi.resetPassword({ token, new_password: newPassword })
      setSuccess(true)
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'INVALID_TOKEN') {
        setInvalidToken(true)
      } else {
        setError(apiErr.message)
      }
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
          {success ? (
            <>
              <Typography variant="h5" fontWeight={700} gutterBottom>
                {t('auth.reset.successTitle')}
              </Typography>
              <Alert severity="success" sx={{ mb: 2 }}>
                {t('auth.reset.successMessage')}
              </Alert>
              <Button component={RouterLink} to="/login" variant="contained" fullWidth>
                {t('auth.reset.goToLogin')}
              </Button>
            </>
          ) : invalidToken ? (
            <>
              <Typography variant="h5" fontWeight={700} gutterBottom>
                {t('auth.reset.invalidTitle')}
              </Typography>
              <Alert severity="error" sx={{ mb: 2 }}>
                {t('auth.reset.invalidMessage')}
              </Alert>
              <Button component={RouterLink} to="/forgot-password" variant="outlined" fullWidth>
                {t('auth.reset.requestNew')}
              </Button>
            </>
          ) : (
            <>
              <Typography variant="h5" fontWeight={700} gutterBottom>
                {t('auth.reset.title')}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                {t('auth.reset.subtitle')}
              </Typography>
              <Box component="form" onSubmit={handleSubmit} noValidate>
                <Stack spacing={2}>
                  <TextField
                    label={t('auth.reset.newPassword')}
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    helperText={t('auth.reset.minHint')}
                    required
                    fullWidth
                  />
                  <TextField
                    label={t('auth.reset.confirmPassword')}
                    type="password"
                    value={confirmPassword}
                    onChange={(e) => setConfirmPassword(e.target.value)}
                    required
                    fullWidth
                  />
                  {error && <Alert severity="error">{error}</Alert>}
                  <Button type="submit" variant="contained" fullWidth disabled={submitting}>
                    {t('auth.reset.submit')}
                  </Button>
                </Stack>
              </Box>
            </>
          )}
        </Paper>
      </Container>
    </Box>
  )
}
