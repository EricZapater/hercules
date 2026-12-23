import {
  Alert,
  Box,
  Button,
  Container,
  FormControl,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { extractApiError } from '../../../api/client'
import { authApi, type Language } from '../api'
import { useAuthStore } from '../store'

export function ProfileView() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)

  const [nom, setNom] = useState(user?.nom ?? '')
  const [cognoms, setCognoms] = useState(user?.cognoms ?? '')
  const [idioma, setIdioma] = useState<Language>(user?.idioma ?? 'ca')
  const [profileMsg, setProfileMsg] = useState<{ type: 'success' | 'error'; text: string } | null>(
    null,
  )

  const [newEmail, setNewEmail] = useState('')
  const [emailPassword, setEmailPassword] = useState('')
  const [emailMsg, setEmailMsg] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [pwdMsg, setPwdMsg] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  if (!user) return null

  const roleLabel =
    user.role === 'coach' && user.is_tenant_admin
      ? `${t('app.roles.coach')} · ${t('app.roles.club_admin')}`
      : t(`app.roles.${user.role}`)

  const handleSaveProfile = async (e: FormEvent) => {
    e.preventDefault()
    setProfileMsg(null)
    try {
      const updated = await authApi.updateMe({ nom, cognoms, idioma })
      setUser(updated)
      setProfileMsg({ type: 'success', text: t('auth.profile.profileSaved') })
    } catch (err) {
      setProfileMsg({ type: 'error', text: extractApiError(err).message })
    }
  }

  const handleRequestEmailChange = async (e: FormEvent) => {
    e.preventDefault()
    setEmailMsg(null)
    try {
      const res = await authApi.requestEmailChange({
        current_password: emailPassword,
        new_email: newEmail,
      })
      setUser({ ...user, pending_email: res.pending_email })
      setNewEmail('')
      setEmailPassword('')
      setEmailMsg({
        type: 'success',
        text: t('auth.profile.emailChangeSent', { email: res.pending_email }),
      })
    } catch (err) {
      const apiErr = extractApiError(err)
      setEmailMsg({
        type: 'error',
        text: apiErr.code === 'EMAIL_TAKEN' ? t('auth.profile.emailTaken') : apiErr.message,
      })
    }
  }

  const handleChangePassword = async (e: FormEvent) => {
    e.preventDefault()
    setPwdMsg(null)
    if (newPassword.length < 8) {
      setPwdMsg({ type: 'error', text: t('auth.reset.minHint') })
      return
    }
    if (newPassword !== confirmPassword) {
      setPwdMsg({ type: 'error', text: t('auth.reset.mismatch') })
      return
    }
    try {
      await authApi.changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      })
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
      setPwdMsg({ type: 'success', text: t('auth.profile.passwordUpdated') })
    } catch (err) {
      const apiErr = extractApiError(err)
      setPwdMsg({
        type: 'error',
        text: apiErr.status === 401 ? t('auth.forceChange.wrongCurrent') : apiErr.message,
      })
    }
  }

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Typography variant="h4" fontWeight={700} gutterBottom>
        {t('auth.profile.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
        {t('auth.profile.subtitle')}
      </Typography>

      <Paper variant="outlined" sx={{ p: 3, mb: 3 }}>
        <Typography variant="h6" fontWeight={700} gutterBottom>
          {t('auth.profile.personalTitle')}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {t('auth.profile.personalDesc')}
        </Typography>
        <Box component="form" onSubmit={handleSaveProfile}>
          <Stack spacing={2}>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField
                label={t('auth.profile.firstName')}
                value={nom}
                onChange={(e) => setNom(e.target.value)}
                required
                fullWidth
              />
              <TextField
                label={t('auth.profile.lastName')}
                value={cognoms}
                onChange={(e) => setCognoms(e.target.value)}
                fullWidth
              />
            </Stack>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <FormControl fullWidth>
                <InputLabel id="profile-lang-label">
                  {t('auth.profile.preferredLanguage')}
                </InputLabel>
                <Select
                  labelId="profile-lang-label"
                  label={t('auth.profile.preferredLanguage')}
                  value={idioma}
                  onChange={(e) => setIdioma(e.target.value as Language)}
                >
                  <MenuItem value="ca">Català</MenuItem>
                  <MenuItem value="es">Español</MenuItem>
                  <MenuItem value="en">English</MenuItem>
                </Select>
              </FormControl>
              <TextField
                label={t('auth.profile.roleReadonly')}
                value={roleLabel}
                disabled
                fullWidth
              />
            </Stack>
            {profileMsg && <Alert severity={profileMsg.type}>{profileMsg.text}</Alert>}
            <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
              <Button type="submit" variant="contained">
                {t('auth.profile.saveProfile')}
              </Button>
            </Box>
          </Stack>
        </Box>
      </Paper>

      <Paper variant="outlined" sx={{ p: 3, mb: 3 }}>
        <Typography variant="h6" fontWeight={700} gutterBottom>
          {t('auth.profile.emailTitle')}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {t('auth.profile.emailDesc')}
        </Typography>
        <TextField
          label={t('auth.profile.currentEmail')}
          value={user.email}
          disabled
          fullWidth
          sx={{ mb: 2 }}
        />
        {user.pending_email && (
          <Alert severity="warning" sx={{ mb: 2 }}>
            {t('auth.profile.pendingBanner', { email: user.pending_email })}
          </Alert>
        )}
        <Box component="form" onSubmit={handleRequestEmailChange}>
          <Stack spacing={2}>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField
                label={t('auth.profile.newEmail')}
                type="email"
                value={newEmail}
                onChange={(e) => setNewEmail(e.target.value)}
                required
                fullWidth
              />
              <TextField
                label={t('auth.profile.currentPassword')}
                type="password"
                value={emailPassword}
                onChange={(e) => setEmailPassword(e.target.value)}
                required
                fullWidth
              />
            </Stack>
            {emailMsg && <Alert severity={emailMsg.type}>{emailMsg.text}</Alert>}
            <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
              <Button type="submit" variant="contained">
                {t('auth.profile.requestEmailChange')}
              </Button>
            </Box>
          </Stack>
        </Box>
      </Paper>

      <Paper variant="outlined" sx={{ p: 3 }}>
        <Typography variant="h6" fontWeight={700} gutterBottom>
          {t('auth.profile.passwordTitle')}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {t('auth.profile.passwordDesc')}
        </Typography>
        <Box component="form" onSubmit={handleChangePassword}>
          <Stack spacing={2}>
            <TextField
              label={t('auth.profile.currentPassword')}
              type="password"
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
              required
              fullWidth
            />
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField
                label={t('auth.reset.newPassword')}
                type="password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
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
            </Stack>
            {pwdMsg && <Alert severity={pwdMsg.type}>{pwdMsg.text}</Alert>}
            <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
              <Button type="submit" variant="contained">
                {t('auth.profile.updatePassword')}
              </Button>
            </Box>
          </Stack>
        </Box>
      </Paper>
    </Container>
  )
}
