import {
  Alert,
  Avatar,
  Box,
  Button,
  Chip,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  FormControl,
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
import { tenantsApi, type Language, type TenantSummary } from '../api'
import { useTenantsStore } from '../store'

export function TenantsListView() {
  const { t } = useTranslation()
  const tenants = useTenantsStore((s) => s.tenants)
  const total = useTenantsStore((s) => s.tenantsTotal)
  const loading = useTenantsStore((s) => s.tenantsLoading)
  const loadError = useTenantsStore((s) => s.tenantsError)
  const fetchTenants = useTenantsStore((s) => s.fetchTenants)

  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'inactive'>('all')
  const [page, setPage] = useState(0)
  const [pageSize, setPageSize] = useState<10 | 20 | 50>(10)

  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<TenantSummary | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)
  const [deactivateTarget, setDeactivateTarget] = useState<TenantSummary | null>(null)

  const [nomComercial, setNomComercial] = useState('')
  const [nomWeb, setNomWeb] = useState('')
  const [idiomaDefecte, setIdiomaDefecte] = useState<Language>('ca')
  const [colorPrimari, setColorPrimari] = useState('#1e3a5f')
  const [colorSecundari, setColorSecundari] = useState('#0d9488')
  const [adminNom, setAdminNom] = useState('')
  const [adminCognoms, setAdminCognoms] = useState('')
  const [adminEmail, setAdminEmail] = useState('')
  const [adminPassword, setAdminPassword] = useState('')

  const [maxActiveAthletes, setMaxActiveAthletes] = useState('')
  const [maxCoaches, setMaxCoaches] = useState('')
  const [maxStorageMB, setMaxStorageMB] = useState('')
  const [smtpHost, setSmtpHost] = useState('')
  const [smtpPort, setSmtpPort] = useState('587')
  const [smtpUser, setSmtpUser] = useState('')
  const [smtpPass, setSmtpPass] = useState('')
  const [smtpFrom, setSmtpFrom] = useState('')

  const reload = useCallback(() => {
    void fetchTenants({
      search: search.trim() || undefined,
      actiu: statusFilter === 'all' ? undefined : statusFilter === 'active',
      page: page + 1,
      page_size: pageSize,
    })
  }, [fetchTenants, search, statusFilter, page, pageSize])

  useEffect(() => {
    reload()
  }, [reload])

  const openCreate = () => {
    setEditing(null)
    setFormError(null)
    setNomComercial('')
    setNomWeb('')
    setIdiomaDefecte('ca')
    setColorPrimari('#1e3a5f')
    setColorSecundari('#0d9488')
    setAdminNom('')
    setAdminCognoms('')
    setAdminEmail('')
    setAdminPassword('')
    setMaxActiveAthletes('')
    setMaxCoaches('')
    setMaxStorageMB('')
    setSmtpHost('')
    setSmtpPort('587')
    setSmtpUser('')
    setSmtpPass('')
    setSmtpFrom('')
    setDialogOpen(true)
  }

  const openEdit = (item: TenantSummary) => {
    setEditing(item)
    setFormError(null)
    setNomComercial(item.nom_comercial)
    setNomWeb(item.nom_web)
    setIdiomaDefecte(item.idioma_defecte)
    setMaxActiveAthletes(item.max_active_athletes != null ? String(item.max_active_athletes) : '')
    setMaxCoaches(item.max_coaches != null ? String(item.max_coaches) : '')
    setMaxStorageMB(item.max_storage_mb != null ? String(item.max_storage_mb) : '')
    setSmtpHost(item.smtp_host ?? '')
    setSmtpPort(item.smtp_port ? String(item.smtp_port) : '587')
    setSmtpUser(item.smtp_user ?? '')
    setSmtpPass('')
    setSmtpFrom(item.smtp_from ?? '')
    setDialogOpen(true)
  }

  const parseOptionalInt = (raw: string): number | null => {
    const trimmed = raw.trim()
    if (!trimmed) return null
    const n = Number.parseInt(trimmed, 10)
    return Number.isNaN(n) ? null : n
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)
    setSuccessMsg(null)
    const parsedAthletes = parseOptionalInt(maxActiveAthletes)
    const parsedCoaches = parseOptionalInt(maxCoaches)
    const parsedStorage = parseOptionalInt(maxStorageMB)
    const parsedPort = parseOptionalInt(smtpPort) ?? 587
    try {
      if (editing) {
        await tenantsApi.updatePlatformTenantBasic(editing.id, {
          nom_comercial: nomComercial,
          nom_web: nomWeb,
          idioma_defecte: idiomaDefecte,
          max_active_athletes: parsedAthletes,
          clear_max_active_athletes: parsedAthletes === null,
          max_coaches: parsedCoaches,
          clear_max_coaches: parsedCoaches === null,
          max_storage_mb: parsedStorage,
          clear_max_storage_mb: parsedStorage === null,
          smtp_host: smtpHost.trim(),
          smtp_port: parsedPort,
          smtp_user: smtpUser.trim(),
          smtp_from: smtpFrom.trim(),
          ...(smtpPass ? { smtp_pass: smtpPass } : {}),
        })
      } else {
        await tenantsApi.createPlatformTenant({
          nom_comercial: nomComercial,
          nom_web: nomWeb,
          idioma_defecte: idiomaDefecte,
          color_primari: colorPrimari,
          color_secundari: colorSecundari,
          max_active_athletes: parsedAthletes,
          max_coaches: parsedCoaches,
          max_storage_mb: parsedStorage,
          smtp_host: smtpHost.trim() || undefined,
          smtp_port: parsedPort,
          smtp_user: smtpUser.trim() || undefined,
          smtp_pass: smtpPass || undefined,
          smtp_from: smtpFrom.trim() || undefined,
          initial_admin: {
            nom: adminNom,
            cognoms: adminCognoms,
            email: adminEmail,
            temporary_password: adminPassword,
          },
        })
        setSuccessMsg(t('tenants.form.createSuccess'))
      }
      setDialogOpen(false)
      reload()
    } catch (err) {
      const apiErr = extractApiError(err)
      if (apiErr.code === 'NOM_WEB_TAKEN') {
        setFormError(t('tenants.form.nomWebTaken'))
      } else if (apiErr.code === 'EMAIL_TAKEN') {
        setFormError(t('tenants.form.emailTaken'))
      } else {
        setFormError(apiErr.message)
      }
    }
  }

  const handleConfirmDeactivate = async () => {
    if (!deactivateTarget) return
    await tenantsApi.updatePlatformTenantStatus(deactivateTarget.id, false, true)
    setDeactivateTarget(null)
    reload()
  }

  const handleReactivate = async (item: TenantSummary) => {
    await tenantsApi.updatePlatformTenantStatus(item.id, true)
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
            {t('tenants.list.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('tenants.list.subtitle')}
          </Typography>
        </Box>
        <Button variant="contained" onClick={openCreate}>
          {t('tenants.list.newButton')}
        </Button>
      </Stack>

      {successMsg && (
        <Alert severity="success" sx={{ mb: 2 }} onClose={() => setSuccessMsg(null)}>
          {successMsg}
        </Alert>
      )}

      {loadError && (
        <Alert
          severity="error"
          sx={{ mb: 2 }}
          action={
            <Button color="inherit" size="small" onClick={reload}>
              {t('common.retry')}
            </Button>
          }
        >
          {t('tenants.list.loadError')}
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
              placeholder={t('tenants.list.searchPlaceholder')}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(0)
              }}
              sx={{ minWidth: 240 }}
            />
            <FormControl size="small" sx={{ minWidth: 150 }}>
              <InputLabel id="tenant-status-filter">{t('common.status')}</InputLabel>
              <Select
                labelId="tenant-status-filter"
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
            {t('tenants.list.totalCount', { count: total })}
          </Typography>
        </Stack>

        <TableContainer>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('tenants.list.colTenant')}</TableCell>
                <TableCell>{t('tenants.list.colNomWeb')}</TableCell>
                <TableCell>{t('tenants.list.colLanguage')}</TableCell>
                <TableCell>{t('tenants.list.colUsers')}</TableCell>
                <TableCell>{t('tenants.list.colStorage')}</TableCell>
                <TableCell>{t('common.status')}</TableCell>
                <TableCell align="right">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {!loading && tenants.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={7} align="center" sx={{ py: 5 }}>
                    <Typography fontWeight={600} gutterBottom>
                      {t('tenants.list.emptyTitle')}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                      {t('tenants.list.emptyDesc')}
                    </Typography>
                    <Button
                      size="small"
                      variant="outlined"
                      onClick={() => {
                        setSearch('')
                        setStatusFilter('all')
                        setPage(0)
                      }}
                    >
                      {t('common.clearFilters')}
                    </Button>
                  </TableCell>
                </TableRow>
              ) : (
                tenants.map((item) => (
                  <TableRow key={item.id} hover sx={{ opacity: item.actiu ? 1 : 0.7 }}>
                    <TableCell>
                      <Stack direction="row" spacing={1.5} alignItems="center">
                        <Avatar
                          src={item.logo_url ?? undefined}
                          variant="rounded"
                          sx={{ width: 32, height: 32, fontSize: 12, bgcolor: item.color_primari }}
                        >
                          {item.nom_comercial.slice(0, 2).toUpperCase()}
                        </Avatar>
                        <Typography variant="body2" fontWeight={600}>
                          {item.nom_comercial}
                        </Typography>
                      </Stack>
                    </TableCell>
                    <TableCell>
                      <Typography variant="body2" fontFamily="monospace">
                        {item.nom_web}
                      </Typography>
                    </TableCell>
                    <TableCell>{item.idioma_defecte.toUpperCase()}</TableCell>
                    <TableCell>
                      <Typography variant="body2">
                        {item.coaches_count}
                        {item.max_coaches != null ? `/${item.max_coaches}` : ''} ·{' '}
                        {item.active_athletes_count ?? 0}
                        {item.max_active_athletes != null ? `/${item.max_active_athletes}` : ''}
                      </Typography>
                    </TableCell>
                    <TableCell>
                      <Stack direction="row" spacing={0.75} alignItems="center">
                        <Typography variant="body2">
                          {((item.storage_used_bytes ?? 0) / (1024 * 1024)).toFixed(1)} MB
                          {item.max_storage_mb != null ? ` / ${item.max_storage_mb} MB` : ''}
                        </Typography>
                        {item.smtp_host && (
                          <Chip
                            size="small"
                            label={t('tenants.list.smtpCustom')}
                            color="info"
                            variant="outlined"
                          />
                        )}
                      </Stack>
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        label={item.actiu ? t('common.active') : t('common.inactive')}
                        color={item.actiu ? 'success' : 'default'}
                        variant="outlined"
                      />
                    </TableCell>
                    <TableCell align="right">
                      <Stack direction="row" spacing={1} justifyContent="flex-end">
                        <Button size="small" variant="outlined" onClick={() => openEdit(item)}>
                          {t('common.edit')}
                        </Button>
                        {item.actiu ? (
                          <Button
                            size="small"
                            variant="outlined"
                            color="error"
                            onClick={() => setDeactivateTarget(item)}
                          >
                            {t('tenants.list.deactivate')}
                          </Button>
                        ) : (
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => void handleReactivate(item)}
                          >
                            {t('tenants.list.reactivate')}
                          </Button>
                        )}
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))
              )}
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
            {editing ? t('tenants.form.editTitle') : t('tenants.form.createTitle')}
          </DialogTitle>
          <DialogContent>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
              {editing ? t('tenants.form.editDesc') : t('tenants.form.createDesc')}
            </Typography>
            {formError && (
              <Alert severity="error" sx={{ mb: 2 }}>
                {formError}
              </Alert>
            )}
            <Stack spacing={2}>
              <TextField
                label={t('tenants.form.nomComercial')}
                value={nomComercial}
                onChange={(e) => setNomComercial(e.target.value)}
                required
                fullWidth
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('tenants.form.nomWeb')}
                  value={nomWeb}
                  onChange={(e) => setNomWeb(e.target.value)}
                  helperText={t('tenants.form.nomWebHint', { nomWeb: nomWeb || 'club' })}
                  required
                  fullWidth
                />
                <FormControl fullWidth>
                  <InputLabel id="tenant-form-lang">{t('tenants.form.defaultLanguage')}</InputLabel>
                  <Select
                    labelId="tenant-form-lang"
                    label={t('tenants.form.defaultLanguage')}
                    value={idiomaDefecte}
                    onChange={(e) => setIdiomaDefecte(e.target.value as Language)}
                  >
                    <MenuItem value="ca">Català</MenuItem>
                    <MenuItem value="es">Español</MenuItem>
                    <MenuItem value="en">English</MenuItem>
                  </Select>
                </FormControl>
              </Stack>
              {!editing && (
                <>
                  <Stack direction="row" spacing={2}>
                    <TextField
                      label={t('tenants.form.primaryColor')}
                      value={colorPrimari}
                      onChange={(e) => setColorPrimari(e.target.value)}
                      fullWidth
                    />
                    <TextField
                      label={t('tenants.form.secondaryColor')}
                      value={colorSecundari}
                      onChange={(e) => setColorSecundari(e.target.value)}
                      fullWidth
                    />
                  </Stack>
                  <Divider />
                  <Typography variant="subtitle2" fontWeight={700}>
                    {t('tenants.form.sectionAdmin')}
                  </Typography>
                  <Typography variant="caption" color="text.secondary" sx={{ mt: -1 }}>
                    {t('tenants.form.sectionAdminHint')}
                  </Typography>
                  <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                    <TextField
                      label={t('auth.profile.firstName')}
                      value={adminNom}
                      onChange={(e) => setAdminNom(e.target.value)}
                      required
                      fullWidth
                    />
                    <TextField
                      label={t('auth.profile.lastName')}
                      value={adminCognoms}
                      onChange={(e) => setAdminCognoms(e.target.value)}
                      fullWidth
                    />
                  </Stack>
                  <TextField
                    label={t('auth.login.email')}
                    type="email"
                    value={adminEmail}
                    onChange={(e) => setAdminEmail(e.target.value)}
                    required
                    fullWidth
                  />
                  <TextField
                    label={t('tenants.form.tempPassword')}
                    type="password"
                    value={adminPassword}
                    onChange={(e) => setAdminPassword(e.target.value)}
                    helperText={t('tenants.form.tempPasswordHint')}
                    required
                    fullWidth
                  />
                </>
              )}
              <Divider />
              <Typography variant="subtitle2" fontWeight={700}>
                {t('tenants.form.sectionQuotas')}
              </Typography>
              <Typography variant="caption" color="text.secondary" sx={{ mt: -1 }}>
                {t('tenants.form.sectionQuotasHint')}
              </Typography>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('tenants.form.maxActiveAthletes')}
                  type="number"
                  inputProps={{ min: 0 }}
                  value={maxActiveAthletes}
                  onChange={(e) => setMaxActiveAthletes(e.target.value)}
                  placeholder={t('tenants.list.unlimited')}
                  fullWidth
                />
                <TextField
                  label={t('tenants.form.maxCoaches')}
                  type="number"
                  inputProps={{ min: 1 }}
                  value={maxCoaches}
                  onChange={(e) => setMaxCoaches(e.target.value)}
                  placeholder={t('tenants.list.unlimited')}
                  fullWidth
                />
                <TextField
                  label={t('tenants.form.maxStorageMB')}
                  type="number"
                  inputProps={{ min: 0 }}
                  value={maxStorageMB}
                  onChange={(e) => setMaxStorageMB(e.target.value)}
                  placeholder={t('tenants.list.unlimited')}
                  fullWidth
                />
              </Stack>
              <Divider />
              <Typography variant="subtitle2" fontWeight={700}>
                {t('tenants.form.sectionSmtp')}
              </Typography>
              <Typography variant="caption" color="text.secondary" sx={{ mt: -1 }}>
                {t('tenants.form.sectionSmtpHint')}
              </Typography>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('tenants.form.smtpHost')}
                  value={smtpHost}
                  onChange={(e) => setSmtpHost(e.target.value)}
                  placeholder="smtp.example.com"
                  fullWidth
                />
                <TextField
                  label={t('tenants.form.smtpPort')}
                  type="number"
                  inputProps={{ min: 1, max: 65535 }}
                  value={smtpPort}
                  onChange={(e) => setSmtpPort(e.target.value)}
                  sx={{ width: { xs: '100%', sm: 140 } }}
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('tenants.form.smtpUser')}
                  value={smtpUser}
                  onChange={(e) => setSmtpUser(e.target.value)}
                  fullWidth
                />
                <TextField
                  label={t('tenants.form.smtpPass')}
                  type="password"
                  value={smtpPass}
                  onChange={(e) => setSmtpPass(e.target.value)}
                  helperText={
                    editing?.smtp_pass_configured
                      ? t('tenants.form.smtpPassConfiguredHint')
                      : undefined
                  }
                  fullWidth
                />
              </Stack>
              <TextField
                label={t('tenants.form.smtpFrom')}
                type="email"
                value={smtpFrom}
                onChange={(e) => setSmtpFrom(e.target.value)}
                placeholder="noreply@club.cat"
                fullWidth
              />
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
          {t('tenants.list.confirmTitle', { name: deactivateTarget?.nom_comercial ?? '' })}
        </DialogTitle>
        <DialogContent>
          <Alert severity="warning">{t('tenants.list.confirmBody')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivateTarget(null)}>{t('common.cancel')}</Button>
          <Button variant="contained" color="error" onClick={() => void handleConfirmDeactivate()}>
            {t('tenants.list.confirmAction')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
