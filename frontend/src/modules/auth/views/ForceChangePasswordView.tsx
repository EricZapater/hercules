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
import { useNavigate } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { authApi } from '../api'
import { useAuthStore } from '../store'

export function ForceChangePasswordView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const refreshMe = useAuthStore((s) => s.refreshMe)
  const logout = useAuthStore((s) => s.logout)

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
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
      await authApi.changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      })
      await refreshMe()
      const user = useAuthStore.getState().user
      if (user?.role === 'platform_admin') {
        navigate('/platform/tenants', { replace: true })
      } else {
        navigate(user?.is_tenant_admin ? '/tenant/coaches' : '/profile', { replace: true })
      }
    } catch (err) {
      const apiErr = extractApiError(err)
      setError(apiErr.status === 401 ? t('auth.forceChange.wrongCurrent') : apiErr.message)
    } finally {
      setSubmitting(false)
    }
  }

  const handleLogout = async () => {
    await logout()
    navigate('/login', { replace: true })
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
          <Typography variant="h5" fontWeight={700} gutterBottom>
            {t('auth.forceChange.title')}
          </Typography>
          <Alert severity="warning" sx={{ mb: 2.5 }}>
            {t('auth.forceChange.banner')}
          </Alert>
          <Box component="form" onSubmit={handleSubmit} noValidate>
            <Stack spacing={2}>
              <TextField
                label={t('auth.forceChange.currentPassword')}
                type="password"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
                required
                fullWidth
              />
              <TextField
                label={t('auth.forceChange.newPassword')}
                type="password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                helperText={t('auth.reset.minHint')}
                required
                fullWidth
              />
              <TextField
                label={t('auth.forceChange.confirmPassword')}
                type="password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                required
                fullWidth
              />
              {error && <Alert severity="error">{error}</Alert>}
              <Button type="submit" variant="contained" fullWidth disabled={submitting}>
                {t('auth.forceChange.submit')}
              </Button>
            </Stack>
          </Box>
          <Box sx={{ textAlign: 'center', mt: 2 }}>
            <Link component="button" type="button" variant="body2" onClick={handleLogout}>
              {t('auth.forceChange.logoutLink')}
            </Link>
          </Box>
        </Paper>
      </Container>
    </Box>
  )
}
