import { Alert, Box, Button, CircularProgress, Container, Paper, Typography } from '@mui/material'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useSearchParams } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import { authApi } from '../api'
import { useAuthStore } from '../store'

type VerifyState =
  | { kind: 'loading' }
  | { kind: 'success'; email: string }
  | { kind: 'invalid' }
  | { kind: 'conflict' }

export function VerifyEmailChangeView() {
  const { t } = useTranslation()
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const refreshMe = useAuthStore((s) => s.refreshMe)
  const attemptedTokenRef = useRef<string | null>(null)

  const [state, setState] = useState<VerifyState>(
    token.length < 16 ? { kind: 'invalid' } : { kind: 'loading' },
  )

  useEffect(() => {
    if (token.length < 16) return
    if (attemptedTokenRef.current === token) return
    attemptedTokenRef.current = token
    let active = true
    authApi
      .verifyEmailChange(token)
      .then((res) => {
        if (!active) return
        setState({ kind: 'success', email: res.email })
        if (useAuthStore.getState().user) {
          void refreshMe()
        }
      })
      .catch((err) => {
        if (!active) return
        const apiErr = extractApiError(err)
        setState({ kind: apiErr.status === 409 ? 'conflict' : 'invalid' })
      })
    return () => {
      active = false
    }
  }, [token, refreshMe])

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
          {state.kind === 'loading' && (
            <>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                {t('auth.verifyEmail.loadingTitle')}
              </Typography>
              <CircularProgress size={28} sx={{ my: 2 }} />
              <Typography variant="body2" color="text.secondary">
                {t('auth.verifyEmail.loadingDesc')}
              </Typography>
            </>
          )}
          {state.kind === 'success' && (
            <>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                {t('auth.verifyEmail.successTitle')}
              </Typography>
              <Alert severity="success" sx={{ mb: 2 }}>
                {t('auth.verifyEmail.successMessage', { email: state.email })}
              </Alert>
              <Button component={RouterLink} to="/profile" variant="contained" fullWidth>
                {t('auth.verifyEmail.goToProfile')}
              </Button>
            </>
          )}
          {state.kind === 'invalid' && (
            <>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                {t('auth.verifyEmail.invalidTitle')}
              </Typography>
              <Alert severity="error" sx={{ mb: 2 }}>
                {t('auth.verifyEmail.invalidMessage')}
              </Alert>
              <Button component={RouterLink} to="/profile" variant="outlined" fullWidth>
                {t('auth.verifyEmail.goToProfile')}
              </Button>
            </>
          )}
          {state.kind === 'conflict' && (
            <>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                {t('auth.verifyEmail.conflictTitle')}
              </Typography>
              <Alert severity="error" sx={{ mb: 2 }}>
                {t('auth.verifyEmail.conflictMessage')}
              </Alert>
              <Button component={RouterLink} to="/profile" variant="outlined" fullWidth>
                {t('auth.verifyEmail.goToProfile')}
              </Button>
            </>
          )}
        </Paper>
      </Container>
    </Box>
  )
}
