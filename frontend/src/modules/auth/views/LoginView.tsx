import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Link,
  MenuItem,
  Paper,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'

import { setAppLanguage, type SupportedLanguage } from '../../../i18n'
import { tenantsApi } from '../../tenants/api'
import { useAuthStore } from '../store'

export function LoginView() {
  const { nom_web: nomWeb } = useParams<{ nom_web?: string }>()
  const { t, i18n } = useTranslation()
  const navigate = useNavigate()
  const login = useAuthStore((s) => s.login)
  const publicBranding = useAuthStore((s) => s.publicBranding)
  const setPublicBranding = useAuthStore((s) => s.setPublicBranding)

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [loadingBrand, setLoadingBrand] = useState(Boolean(nomWeb))
  const [tenantNotFound, setTenantNotFound] = useState(false)

  useEffect(() => {
    let active = true
    if (!nomWeb) {
      setPublicBranding(null)
      setTenantNotFound(false)
      setLoadingBrand(false)
      return
    }
    setLoadingBrand(true)
    setTenantNotFound(false)
    tenantsApi
      .getPublicBranding(nomWeb)
      .then((b) => {
        if (!active) return
        setPublicBranding(b)
        if (!localStorage.getItem('hercules_lang')) {
          setAppLanguage(b.idioma_defecte)
        }
      })
      .catch(() => {
        if (!active) return
        setPublicBranding(null)
        setTenantNotFound(true)
      })
      .finally(() => {
        if (active) setLoadingBrand(false)
      })
    return () => {
      active = false
    }
  }, [nomWeb, setPublicBranding])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const user = await login({ email, password })
      if (user.must_change_password) {
        navigate('/force-change-password', { replace: true })
        return
      }
      if (user.role === 'platform_admin') {
        navigate('/platform/tenants', { replace: true })
        return
      }
      navigate(user.is_tenant_admin ? '/tenant/coaches' : '/profile', { replace: true })
    } catch (err) {
      const axiosErr = err as { response?: { status?: number }; code?: string }
      const status = axiosErr?.response?.status
      if ((status !== undefined && status >= 500) || axiosErr?.code === 'ERR_NETWORK') {
        setError(t('common.error'))
      } else {
        setError(t('auth.login.invalidCredentials'))
      }
    } finally {
      setSubmitting(false)
    }
  }

  if (loadingBrand) {
    return (
      <Box
        sx={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
      >
        <CircularProgress aria-label={t('common.loading')} />
      </Box>
    )
  }

  if (tenantNotFound) {
    return (
      <Box sx={{ minHeight: '100vh', display: 'flex', alignItems: 'center', py: 6 }}>
        <Container maxWidth="xs">
          <Paper variant="outlined" sx={{ p: 4 }}>
            <Alert severity="error" sx={{ mb: 2 }}>
              {t('auth.login.tenantNotFound')}
            </Alert>
            <Button component={RouterLink} to="/login" variant="outlined" fullWidth>
              {t('auth.login.goToGeneralLogin')}
            </Button>
          </Paper>
        </Container>
      </Box>
    )
  }

  const brandName = publicBranding?.nom_comercial ?? t('app.name')
  const brandInitials = brandName
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? '')
    .join('')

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
        <Paper
          variant="outlined"
          sx={{
            p: 4,
            borderTop: publicBranding ? '4px solid' : undefined,
            borderTopColor: publicBranding ? 'primary.main' : undefined,
          }}
        >
          <Stack direction="row" spacing={1.5} alignItems="center" sx={{ mb: 2.5 }}>
            {publicBranding?.logo_url ? (
              <Box
                component="img"
                src={publicBranding.logo_url}
                alt={brandName}
                sx={{ width: 42, height: 42, borderRadius: 2, objectFit: 'contain' }}
              />
            ) : (
              <Box
                sx={{
                  width: 42,
                  height: 42,
                  borderRadius: 2,
                  border: '1px solid',
                  borderColor: 'primary.main',
                  color: 'primary.main',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontWeight: 800,
                }}
              >
                {brandInitials || 'H'}
              </Box>
            )}
            <Box>
              <Typography variant="subtitle1" fontWeight={700} color="primary">
                {brandName}
              </Typography>
              <Typography variant="caption" color="text.secondary">
                {t('app.subtitle')}
              </Typography>
            </Box>
          </Stack>

          <Typography variant="h5" fontWeight={700} gutterBottom>
            {publicBranding ? t('auth.login.tenantTitle') : t('auth.login.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
            {publicBranding ? t('auth.login.tenantSubtitle') : t('auth.login.subtitle')}
          </Typography>

          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}

          <Box component="form" onSubmit={handleSubmit} noValidate>
            <Stack spacing={2}>
              <TextField
                label={t('auth.login.email')}
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                fullWidth
                autoComplete="email"
              />
              <TextField
                label={t('auth.login.password')}
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                fullWidth
                autoComplete="current-password"
              />
              <Button
                type="submit"
                variant="contained"
                fullWidth
                size="large"
                disabled={submitting}
              >
                {t('auth.login.submit')}
              </Button>
            </Stack>
          </Box>

          <Stack
            direction="row"
            justifyContent="space-between"
            alignItems="center"
            sx={{ mt: 2.5 }}
          >
            <Select
              size="small"
              variant="standard"
              value={i18n.language as SupportedLanguage}
              onChange={(e) => setAppLanguage(e.target.value as SupportedLanguage)}
              inputProps={{ 'aria-label': t('app.language') }}
            >
              <MenuItem value="ca">Català</MenuItem>
              <MenuItem value="es">Español</MenuItem>
              <MenuItem value="en">English</MenuItem>
            </Select>
            <Link component={RouterLink} to="/forgot-password" variant="body2" fontWeight={600}>
              {t('auth.login.forgot')}
            </Link>
          </Stack>
        </Paper>
      </Container>
    </Box>
  )
}
