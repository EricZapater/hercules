import {
  Alert,
  Box,
  Button,
  Card,
  Chip,
  CircularProgress,
  Container,
  FormControl,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { authApi } from '../../auth/api'
import { useAuthStore } from '../../auth/store'
import { tenantsApi, type TenantCoach } from '../../tenants/api'
import { athletesApi, type AthleteSummary, type DeactivationReason } from '../api'
import { useAthletesStore } from '../store'
import { DeactivateAthleteDialog } from './DeactivateAthleteDialog'

function formatBirthDate(value?: string | null): string {
  if (!value) return '—'
  const [y, m, d] = value.split('-')
  if (!y || !m || !d) return value
  return `${d}/${m}/${y}`
}

export function AthletesListView() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const isTenantAdmin = user?.role === 'coach' && user.is_tenant_admin

  const {
    items,
    total,
    loading,
    error,
    search,
    statusFilter,
    coachFilter,
    page,
    pageSize,
    fetchAthletes,
    setSearch,
    setStatusFilter,
    setCoachFilter,
    setPage,
    setPageSize,
    clearFilters,
  } = useAthletesStore()

  const [coaches, setCoaches] = useState<TenantCoach[]>([])
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )
  const [deactivating, setDeactivating] = useState<AthleteSummary | null>(null)
  const [submittingStatus, setSubmittingStatus] = useState(false)

  useEffect(() => {
    void fetchAthletes()
  }, [fetchAthletes, search, statusFilter, coachFilter, page, pageSize])

  useEffect(() => {
    if (!isTenantAdmin) return
    let active = true
    tenantsApi
      .listCoaches({ page: 1, page_size: 50 })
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

  const handleSendReset = async (item: AthleteSummary) => {
    setFeedback(null)
    try {
      await authApi.assistedPasswordReset(item.user_id)
      setFeedback({
        severity: 'success',
        text: t('athletes.list.resetSent', { email: item.email }),
      })
    } catch {
      setFeedback({ severity: 'error', text: t('athletes.list.resetError') })
    }
  }

  const handleConfirmDeactivate = async (motiu: DeactivationReason, observacions: string) => {
    if (!deactivating) return
    setSubmittingStatus(true)
    setFeedback(null)
    try {
      await athletesApi.updateAthleteStatus(deactivating.id, {
        actiu: false,
        confirm: true,
        motiu,
        observacions,
      })
      setDeactivating(null)
      setFeedback({ severity: 'success', text: t('athletes.list.statusUpdated') })
      await fetchAthletes()
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setSubmittingStatus(false)
    }
  }

  const handleReactivate = async (item: AthleteSummary) => {
    setFeedback(null)
    try {
      await athletesApi.updateAthleteStatus(item.id, { actiu: true })
      setFeedback({ severity: 'success', text: t('athletes.list.statusUpdated') })
      await fetchAthletes()
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)
  const totalPages = Math.max(1, Math.ceil(total / pageSize))

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('athletes.list.title')}
          </Typography>
          <Typography color="text.secondary" variant="body2">
            {isTenantAdmin ? t('athletes.list.subtitleAdmin') : t('athletes.list.subtitleCoach')}
          </Typography>
        </Box>
        <Button component={RouterLink} to="/athletes/new" variant="contained">
          {t('athletes.list.newButton')}
        </Button>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Card variant="outlined">
        <Stack
          direction={{ xs: 'column', md: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'stretch', md: 'center' }}
          spacing={2}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5} sx={{ flex: 1 }}>
            <TextField
              size="small"
              placeholder={t('athletes.list.searchPlaceholder')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              sx={{ minWidth: 240 }}
            />
            <FormControl size="small" sx={{ minWidth: 150 }}>
              <InputLabel id="athletes-status-filter-label">{t('common.status')}</InputLabel>
              <Select
                labelId="athletes-status-filter-label"
                label={t('common.status')}
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value as 'all' | 'active' | 'inactive')}
              >
                <MenuItem value="active">{t('common.active')}</MenuItem>
                <MenuItem value="inactive">{t('common.inactive')}</MenuItem>
                <MenuItem value="all">{t('common.all')}</MenuItem>
              </Select>
            </FormControl>
            {isTenantAdmin && (
              <FormControl size="small" sx={{ minWidth: 180 }}>
                <InputLabel id="athletes-coach-filter-label">
                  {t('athletes.list.coachFilter')}
                </InputLabel>
                <Select
                  labelId="athletes-coach-filter-label"
                  label={t('athletes.list.coachFilter')}
                  value={coachFilter}
                  onChange={(e) => setCoachFilter(e.target.value)}
                >
                  <MenuItem value="">{t('athletes.list.allCoaches')}</MenuItem>
                  {coaches.map((c) => (
                    <MenuItem key={c.id} value={c.id}>
                      {`${c.nom} ${c.cognoms}`.trim()}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
            )}
          </Stack>
          <Typography variant="body2" color="text.secondary">
            {t('athletes.list.totalCount', { count: total })}
          </Typography>
        </Stack>

        {error && (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button color="inherit" size="small" onClick={() => void fetchAthletes()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {t('athletes.list.loadError')}
            </Alert>
          </Box>
        )}

        <TableContainer>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('athletes.list.colAthlete')}</TableCell>
                <TableCell>{t('athletes.list.colBirthDate')}</TableCell>
                <TableCell>{t('athletes.list.colEmail')}</TableCell>
                <TableCell>{t('athletes.list.colCoach')}</TableCell>
                <TableCell>{t('athletes.list.colLanguage')}</TableCell>
                <TableCell>{t('common.status')}</TableCell>
                {isTenantAdmin && <TableCell>{t('athletes.list.colBilling')}</TableCell>}
                <TableCell align="right">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {loading && (
                <TableRow>
                  <TableCell colSpan={isTenantAdmin ? 8 : 7} align="center" sx={{ py: 5 }}>
                    <CircularProgress size={24} />
                  </TableCell>
                </TableRow>
              )}

              {!loading && !error && items.length === 0 && (
                <TableRow>
                  <TableCell colSpan={isTenantAdmin ? 8 : 7} align="center" sx={{ py: 5 }}>
                    <Typography fontWeight={600} gutterBottom>
                      {t('athletes.list.emptyTitle')}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                      {t('athletes.list.emptyDesc')}
                    </Typography>
                    <Button size="small" variant="outlined" onClick={clearFilters}>
                      {t('common.clearFilters')}
                    </Button>
                  </TableCell>
                </TableRow>
              )}

              {!loading &&
                items.map((item) => {
                  const fullName = `${item.nom} ${item.cognoms}`.trim()
                  return (
                    <TableRow key={item.id} sx={!item.actiu ? { opacity: 0.72 } : undefined}>
                      <TableCell>
                        <Typography fontWeight={600} variant="body2">
                          {fullName}
                        </Typography>
                      </TableCell>
                      <TableCell>{formatBirthDate(item.data_naixement)}</TableCell>
                      <TableCell>{item.email}</TableCell>
                      <TableCell>{item.coach_nom}</TableCell>
                      <TableCell>{item.idioma.toUpperCase()}</TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          label={item.actiu ? t('common.active') : t('common.inactive')}
                          color={item.actiu ? 'success' : 'default'}
                          variant="outlined"
                        />
                      </TableCell>
                      {isTenantAdmin && (
                        <TableCell>
                          {!item.actiu || item.pausat_facturacio === null ? (
                            '—'
                          ) : (
                            <Chip
                              size="small"
                              label={
                                item.pausat_facturacio
                                  ? t('athletes.list.billingPaused')
                                  : t('athletes.list.billingNormal')
                              }
                              color={item.pausat_facturacio ? 'warning' : 'success'}
                              variant="outlined"
                            />
                          )}
                        </TableCell>
                      )}
                      <TableCell align="right">
                        <Stack direction="row" spacing={0.75} justifyContent="flex-end">
                          <Button
                            component={RouterLink}
                            to={`/athletes/${item.id}`}
                            size="small"
                            variant="outlined"
                          >
                            {t('athletes.list.viewDetail')}
                          </Button>
                          {item.actiu ? (
                            <>
                              <Button
                                size="small"
                                variant="outlined"
                                onClick={() => void handleSendReset(item)}
                              >
                                {t('athletes.list.sendReset')}
                              </Button>
                              <Button
                                size="small"
                                color="error"
                                variant="outlined"
                                onClick={() => setDeactivating(item)}
                              >
                                {t('athletes.list.deactivate')}
                              </Button>
                            </>
                          ) : (
                            <Button
                              size="small"
                              variant="outlined"
                              onClick={() => void handleReactivate(item)}
                            >
                              {t('athletes.list.reactivate')}
                            </Button>
                          )}
                        </Stack>
                      </TableCell>
                    </TableRow>
                  )
                })}
            </TableBody>
          </Table>
        </TableContainer>

        <Stack
          direction="row"
          justifyContent="space-between"
          alignItems="center"
          sx={{ px: 2, py: 1.5, borderTop: '1px solid', borderColor: 'divider' }}
        >
          <Typography variant="caption" color="text.secondary">
            {t('common.showing', { from, to, total })}
          </Typography>
          <Stack direction="row" spacing={1.5} alignItems="center">
            <Select
              size="small"
              value={pageSize}
              onChange={(e) => setPageSize(Number(e.target.value) as 10 | 20 | 50)}
            >
              {[10, 20, 50].map((s) => (
                <MenuItem key={s} value={s}>
                  {`${s} / ${t('common.perPage')}`}
                </MenuItem>
              ))}
            </Select>
            <Button size="small" disabled={page <= 1} onClick={() => setPage(page - 1)}>
              {t('common.previous')}
            </Button>
            <Button size="small" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>
              {t('common.next')}
            </Button>
          </Stack>
        </Stack>
      </Card>

      <DeactivateAthleteDialog
        open={Boolean(deactivating)}
        athleteName={deactivating ? `${deactivating.nom} ${deactivating.cognoms}`.trim() : ''}
        submitting={submittingStatus}
        onClose={() => setDeactivating(null)}
        onConfirm={handleConfirmDeactivate}
      />
    </Container>
  )
}
