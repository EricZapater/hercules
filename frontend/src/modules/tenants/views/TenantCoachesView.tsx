import {
  Alert,
  Box,
  Button,
  Checkbox,
  Chip,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  FormControlLabel,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TablePagination,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { extractApiError } from '../../../api/client'
import { authApi } from '../../auth/api'
import { tenantsApi, type Language, type TenantCoach } from '../api'
import { useTenantsStore } from '../store'

export function TenantCoachesView() {
  const { t } = useTranslation()
  const coaches = useTenantsStore((s) => s.coaches)
  const total = useTenantsStore((s) => s.coachesTotal)
  const activeAdmins = useTenantsStore((s) => s.activeAdminsCount)
  const fetchCoaches = useTenantsStore((s) => s.fetchCoaches)

  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'inactive'>('all')
  const [page, setPage] = useState(0)
  const [pageSize, setPageSize] = useState<10 | 20 | 50>(10)

  const [banner, setBanner] = useState<{
    type: 'success' | 'warning' | 'error'
    text: string
  } | null>(null)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<TenantCoach | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [deactivateTarget, setDeactivateTarget] = useState<TenantCoach | null>(null)

  const [nom, setNom] = useState('')
  const [cognoms, setCognoms] = useState('')
  const [email, setEmail] = useState('')
  const [idioma, setIdioma] = useState<Language>('ca')
  const [isTenantAdmin, setIsTenantAdmin] = useState(false)
  const [tempPassword, setTempPassword] = useState('')

  const reload = useCallback(() => {
    void fetchCoaches({
      search: search.trim() || undefined,
      actiu: statusFilter === 'all' ? undefined : statusFilter === 'active',
      page: page + 1,
      page_size: pageSize,
    })
  }, [fetchCoaches, search, statusFilter, page, pageSize])

  useEffect(() => {
    reload()
  }, [reload])

  const openCreate = () => {
    setEditing(null)
    setFormError(null)
    setNom('')
    setCognoms('')
    setEmail('')
    setIdioma('ca')
    setIsTenantAdmin(false)
    setTempPassword('')
    setDialogOpen(true)
  }

  const openEdit = (c: TenantCoach) => {
    setEditing(c)
    setFormError(null)
    setNom(c.nom)
    setCognoms(c.cognoms ?? '')
    setEmail(c.email)
    setIdioma(c.idioma)
    setIsTenantAdmin(c.is_tenant_admin)
    setDialogOpen(true)
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    setBanner(null)
    try {
      if (editing) {
        await tenantsApi.updateCoach(editing.id, {
          nom,
          cognoms,
          idioma,
          is_tenant_admin: isTenantAdmin,
        })
      } else {
        await tenantsApi.createCoach({
          nom,
          cognoms,
          email,
          idioma,
          is_tenant_admin: isTenantAdmin,
          temporary_password: tempPassword,
        })
      }
      setDialogOpen(false)
      reload()
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'LAST_TENANT_ADMIN') {
        setFormError(t('tenants.coaches.lastAdminWarning'))
      } else if (apiErr.code === 'COACH_LIMIT_REACHED') {
        setFormError(t('tenants.form.coachLimitReached'))
      } else if (apiErr.code === 'EMAIL_TAKEN') {
        setFormError(t('tenants.form.emailTaken'))
      } else {
        setFormError(apiErr.message)
      }
    }
  }

  const handleToggleAdmin = async (c: TenantCoach) => {
    setBanner(null)
    try {
      await tenantsApi.updateCoach(c.id, { is_tenant_admin: !c.is_tenant_admin })
      reload()
    } catch (err) {
      const apiErr = extractApiError(err)
      setBanner({
        type: apiErr.code === 'LAST_TENANT_ADMIN' ? 'warning' : 'error',
        text:
          apiErr.code === 'LAST_TENANT_ADMIN'
            ? t('tenants.coaches.lastAdminWarning')
            : apiErr.message,
      })
    }
  }

  const handleSendReset = async (c: TenantCoach) => {
    setBanner(null)
    try {
      await authApi.assistedPasswordReset(c.id)
      setBanner({ type: 'success', text: t('tenants.coaches.resetSent', { email: c.email }) })
    } catch (err) {
      setBanner({ type: 'error', text: extractApiError(err).message })
    }
  }

  const handleConfirmDeactivate = async () => {
    if (!deactivateTarget) return
    setBanner(null)
    try {
      await tenantsApi.updateCoachStatus(deactivateTarget.id, false, true)
      setDeactivateTarget(null)
      reload()
    } catch (err) {
      const apiErr = extractApiError(err)
      setDeactivateTarget(null)
      setBanner({
        type: apiErr.code === 'LAST_TENANT_ADMIN' ? 'warning' : 'error',
        text:
          apiErr.code === 'LAST_TENANT_ADMIN'
            ? t('tenants.coaches.lastAdminWarning')
            : apiErr.message,
      })
    }
  }

  const handleReactivate = async (c: TenantCoach) => {
    await tenantsApi.updateCoachStatus(c.id, true)
    reload()
  }

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'stretch', sm: 'flex-start' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700} gutterBottom>
            {t('tenants.coaches.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('tenants.coaches.subtitle')}
          </Typography>
        </Box>
        <Button variant="contained" onClick={openCreate}>
          {t('tenants.coaches.newButton')}
        </Button>
      </Stack>

      {banner && (
        <Alert severity={banner.type} sx={{ mb: 2 }} onClose={() => setBanner(null)}>
          {banner.text}
        </Alert>
      )}

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'stretch', sm: 'center' }}
          spacing={2}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5}>
            <TextField
              size="small"
              placeholder={t('tenants.coaches.searchPlaceholder')}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(0)
              }}
              sx={{ minWidth: 240 }}
            />
            <FormControl size="small" sx={{ minWidth: 150 }}>
              <InputLabel id="coach-status-filter">{t('common.status')}</InputLabel>
              <Select
                labelId="coach-status-filter"
                label={t('common.status')}
                value={statusFilter}
                onChange={(e) => {
                  setStatusFilter(e.target.value as 'all' | 'active' | 'inactive')
                  setPage(0)
                }}
              >
                <MenuItem value="all">{t('common.all')}</MenuItem>
                <MenuItem value="active">{t('common.active')}</MenuItem>
                <MenuItem value="inactive">{t('common.inactive')}</MenuItem>
              </Select>
            </FormControl>
          </Stack>
          <Typography variant="caption" color="text.secondary">
            {t('tenants.coaches.summaryCount', { total, admins: activeAdmins })}
          </Typography>
        </Stack>

        <TableContainer>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('tenants.coaches.colName')}</TableCell>
                <TableCell>{t('tenants.coaches.colEmail')}</TableCell>
                <TableCell>{t('tenants.coaches.colAdmin')}</TableCell>
                <TableCell>{t('tenants.coaches.colLanguage')}</TableCell>
                <TableCell>{t('common.status')}</TableCell>
                <TableCell align="right">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {coaches.map((c) => (
                <TableRow key={c.id} hover sx={{ opacity: c.actiu ? 1 : 0.7 }}>
                  <TableCell>
                    <strong>
                      {c.nom} {c.cognoms}
                    </strong>
                  </TableCell>
                  <TableCell>{c.email}</TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      label={
                        c.is_tenant_admin
                          ? t('tenants.coaches.adminYes')
                          : t('tenants.coaches.adminNo')
                      }
                      color={c.is_tenant_admin ? 'primary' : 'default'}
                      variant="outlined"
                    />
                  </TableCell>
                  <TableCell>{c.idioma.toUpperCase()}</TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      label={c.actiu ? t('common.active') : t('common.inactive')}
                      color={c.actiu ? 'success' : 'default'}
                      variant="outlined"
                    />
                  </TableCell>
                  <TableCell align="right">
                    <Stack direction="row" spacing={0.75} justifyContent="flex-end" flexWrap="wrap">
                      <Button size="small" variant="outlined" onClick={() => openEdit(c)}>
                        {t('common.edit')}
                      </Button>
                      {c.actiu && (
                        <>
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => void handleToggleAdmin(c)}
                          >
                            {c.is_tenant_admin
                              ? t('tenants.coaches.removeAdmin')
                              : t('tenants.coaches.makeAdmin')}
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => void handleSendReset(c)}
                          >
                            {t('tenants.coaches.sendReset')}
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            color="error"
                            onClick={() => setDeactivateTarget(c)}
                          >
                            {t('tenants.coaches.deactivate')}
                          </Button>
                        </>
                      )}
                      {!c.actiu && (
                        <Button
                          size="small"
                          variant="outlined"
                          onClick={() => void handleReactivate(c)}
                        >
                          {t('tenants.coaches.reactivate')}
                        </Button>
                      )}
                    </Stack>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>

        <TablePagination
          component="div"
          count={total}
          page={page}
          onPageChange={(_, nextPage) => setPage(nextPage)}
          rowsPerPage={pageSize}
          rowsPerPageOptions={[10, 20, 50]}
          onRowsPerPageChange={(e) => {
            setPageSize(Number(e.target.value) as 10 | 20 | 50)
            setPage(0)
          }}
        />
      </Paper>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} fullWidth maxWidth="sm">
        <Box component="form" onSubmit={handleSave}>
          <DialogTitle>
            {editing ? t('tenants.coaches.editModalTitle') : t('tenants.coaches.createModalTitle')}
          </DialogTitle>
          <DialogContent>
            {formError && (
              <Alert severity="error" sx={{ mb: 2 }}>
                {formError}
              </Alert>
            )}
            <Stack spacing={2} sx={{ mt: 1 }}>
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
              {!editing && (
                <TextField
                  label={t('auth.login.email')}
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                  fullWidth
                />
              )}
              <FormControl fullWidth>
                <InputLabel id="coach-lang-label">{t('tenants.coaches.colLanguage')}</InputLabel>
                <Select
                  labelId="coach-lang-label"
                  label={t('tenants.coaches.colLanguage')}
                  value={idioma}
                  onChange={(e) => setIdioma(e.target.value as Language)}
                >
                  <MenuItem value="ca">Català</MenuItem>
                  <MenuItem value="es">Español</MenuItem>
                  <MenuItem value="en">English</MenuItem>
                </Select>
              </FormControl>
              <FormControlLabel
                control={
                  <Checkbox
                    checked={isTenantAdmin}
                    onChange={(e) => setIsTenantAdmin(e.target.checked)}
                  />
                }
                label={t('tenants.coaches.adminCheckbox')}
              />
              {!editing && (
                <TextField
                  label={t('tenants.form.tempPassword')}
                  type="password"
                  value={tempPassword}
                  onChange={(e) => setTempPassword(e.target.value)}
                  helperText={t('tenants.form.tempPasswordHint')}
                  required
                  fullWidth
                />
              )}
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setDialogOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained">
              {editing ? t('common.save') : t('common.create')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      <Dialog open={Boolean(deactivateTarget)} onClose={() => setDeactivateTarget(null)}>
        <DialogTitle>
          {t('tenants.coaches.confirmDeactivateTitle', { name: deactivateTarget?.nom ?? '' })}
        </DialogTitle>
        <DialogContent>
          <Alert severity="warning">{t('tenants.coaches.confirmDeactivateBody')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivateTarget(null)}>{t('common.cancel')}</Button>
          <Button variant="contained" color="error" onClick={() => void handleConfirmDeactivate()}>
            {t('tenants.coaches.deactivate')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
