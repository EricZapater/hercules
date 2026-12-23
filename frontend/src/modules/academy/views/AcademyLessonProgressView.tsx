import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  FormControl,
  Grid,
  InputLabel,
  LinearProgress,
  MenuItem,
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
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useParams } from 'react-router-dom'

import { useAuthStore } from '../../auth/store'
import type { CoachProgressFilterStatus } from '../api'
import { useAcademyStore } from '../store'

export function AcademyLessonProgressView() {
  const { t } = useTranslation()
  const { lessonId } = useParams<{ lessonId: string }>()
  const user = useAuthStore((s) => s.user)
  const { coaches, progressReport, loading, error, fetchFilterCoaches, fetchProgressReport } =
    useAcademyStore()

  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<CoachProgressFilterStatus | ''>('')
  const [coachId, setCoachId] = useState('')
  const [page, setPage] = useState(0)
  const [pageSize, setPageSize] = useState<10 | 20 | 50>(20)

  const isAdmin = Boolean(user?.is_tenant_admin)

  const load = useCallback(async () => {
    if (!lessonId) return
    await fetchProgressReport(lessonId, {
      search,
      estat: status,
      coach_id: isAdmin ? coachId || undefined : undefined,
      page: page + 1,
      page_size: pageSize,
    }).catch(() => undefined)
  }, [lessonId, fetchProgressReport, search, status, coachId, isAdmin, page, pageSize])

  useEffect(() => {
    if (isAdmin) {
      void fetchFilterCoaches().catch(() => undefined)
    }
  }, [isAdmin, fetchFilterCoaches])

  useEffect(() => {
    void load()
  }, [load])

  const kpis = progressReport?.kpis
  const statusChip = (estat: string) => {
    if (estat === 'completada')
      return <Chip size="small" color="success" label={t('academy.status.completed')} />
    if (estat === 'vista')
      return <Chip size="small" color="info" label={t('academy.status.viewed')} />
    return <Chip size="small" label={t('academy.status.notViewed')} />
  }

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
          <Typography variant="caption" color="text.secondary">
            <RouterLink to="/academy/manage">{t('academy.manage.title')}</RouterLink> /{' '}
            {t('academy.progress.title')}
          </Typography>
          <Typography variant="h4" fontWeight={700}>
            {progressReport?.lesson.titol ?? t('academy.progress.title')}
          </Typography>
          {progressReport && (
            <Typography color="text.secondary">
              {progressReport.lesson.categoria_nom} ·{' '}
              {progressReport.lesson.publicada
                ? t('academy.status.published')
                : t('academy.status.draft')}
            </Typography>
          )}
        </Box>
        <Stack direction="row" spacing={1}>
          {lessonId && (
            <Button
              variant="outlined"
              component={RouterLink}
              to={`/academy/manage/${lessonId}/edit`}
            >
              {t('academy.actions.edit')}
            </Button>
          )}
          <Button variant="outlined" component={RouterLink} to="/academy/manage">
            {t('academy.actions.back')}
          </Button>
        </Stack>
      </Stack>

      <Grid container spacing={2} sx={{ mb: 2 }}>
        {[
          { label: t('academy.progress.kpiActive'), value: kpis?.active_athletes_count ?? 0 },
          { label: t('academy.progress.kpiViewed'), value: kpis?.viewed_count ?? 0 },
          { label: t('academy.progress.kpiCompleted'), value: kpis?.completed_count ?? 0 },
          { label: t('academy.progress.kpiPending'), value: kpis?.pending_count ?? 0 },
        ].map((kpi) => (
          <Grid item xs={6} md={3} key={kpi.label}>
            <Card variant="outlined">
              <CardContent>
                <Typography variant="caption" color="text.secondary">
                  {kpi.label}
                </Typography>
                <Typography variant="h4" fontWeight={800}>
                  {kpi.value}
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>

      <Alert severity="info" sx={{ mb: 2 }}>
        {isAdmin ? t('academy.scope.allTenant') : t('academy.scope.assignedOnly')}
      </Alert>

      <Card variant="outlined">
        <Box sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}>
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5}>
            <TextField
              size="small"
              label={t('academy.progress.searchAthlete')}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(0)
              }}
              sx={{ flex: 1 }}
            />
            <FormControl size="small" sx={{ minWidth: 170 }}>
              <InputLabel id="prog-status-label">{t('academy.filters.status')}</InputLabel>
              <Select
                labelId="prog-status-label"
                label={t('academy.filters.status')}
                value={status}
                onChange={(e) => {
                  setStatus(e.target.value as CoachProgressFilterStatus | '')
                  setPage(0)
                }}
              >
                <MenuItem value="">{t('academy.filters.all')}</MenuItem>
                <MenuItem value="no_vista">{t('academy.status.notViewed')}</MenuItem>
                <MenuItem value="vista">{t('academy.status.viewed')}</MenuItem>
                <MenuItem value="completada">{t('academy.status.completed')}</MenuItem>
              </Select>
            </FormControl>
            {isAdmin && (
              <FormControl size="small" sx={{ minWidth: 190 }}>
                <InputLabel id="prog-coach-label">{t('academy.progress.coachFilter')}</InputLabel>
                <Select
                  labelId="prog-coach-label"
                  label={t('academy.progress.coachFilter')}
                  value={coachId}
                  onChange={(e) => {
                    setCoachId(e.target.value)
                    setPage(0)
                  }}
                >
                  <MenuItem value="">{t('academy.filters.all')}</MenuItem>
                  {coaches.map((c) => (
                    <MenuItem key={c.id} value={c.id}>
                      {c.nom} {c.cognoms}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
            )}
          </Stack>
        </Box>

        {loading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : error ? (
          <Box sx={{ p: 4, textAlign: 'center' }}>
            <Typography color="error" gutterBottom>
              {t('academy.errors.loadProgress')}
            </Typography>
            <Button variant="contained" onClick={() => void load()}>
              {t('academy.actions.retry')}
            </Button>
          </Box>
        ) : !progressReport || progressReport.items.length === 0 ? (
          <Box sx={{ p: 4, textAlign: 'center' }}>
            <Typography fontWeight={600} gutterBottom>
              {t('academy.progress.emptyTitle')}
            </Typography>
            <Button
              variant="outlined"
              onClick={() => {
                setSearch('')
                setStatus('')
                setCoachId('')
                setPage(0)
              }}
            >
              {t('academy.actions.clearFilters')}
            </Button>
          </Box>
        ) : (
          <>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('academy.progress.athlete')}</TableCell>
                    <TableCell>{t('academy.progress.coach')}</TableCell>
                    <TableCell>{t('academy.filters.status')}</TableCell>
                    <TableCell>{t('academy.progress.firstViewed')}</TableCell>
                    <TableCell>{t('academy.progress.completedAt')}</TableCell>
                    <TableCell>{t('academy.progress.checklist')}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {progressReport.items.map((item) => {
                    const pct =
                      item.checklist_total_count > 0
                        ? Math.round(
                            (item.checklist_completed_count / item.checklist_total_count) * 100,
                          )
                        : 0
                    return (
                      <TableRow key={item.athlete_id} hover>
                        <TableCell>
                          <Typography variant="body2" fontWeight={600}>
                            {item.nom} {item.cognoms}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            {item.email}
                          </Typography>
                        </TableCell>
                        <TableCell>{item.coach_nom}</TableCell>
                        <TableCell>{statusChip(item.estat)}</TableCell>
                        <TableCell>
                          {item.first_viewed_at
                            ? new Date(item.first_viewed_at).toLocaleString()
                            : '—'}
                        </TableCell>
                        <TableCell>
                          {item.completed_at ? new Date(item.completed_at).toLocaleString() : '—'}
                        </TableCell>
                        <TableCell sx={{ minWidth: 130 }}>
                          <Stack direction="row" spacing={1} alignItems="center">
                            <LinearProgress
                              variant="determinate"
                              value={pct}
                              sx={{ flex: 1, height: 6, borderRadius: 4 }}
                            />
                            <Typography variant="caption">
                              {item.checklist_completed_count} / {item.checklist_total_count}
                            </Typography>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </TableBody>
              </Table>
            </TableContainer>
            <TablePagination
              component="div"
              count={progressReport.total}
              page={page}
              rowsPerPage={pageSize}
              rowsPerPageOptions={[10, 20, 50]}
              onPageChange={(_, p) => setPage(p)}
              onRowsPerPageChange={(e) => {
                setPageSize(Number(e.target.value) as 10 | 20 | 50)
                setPage(0)
              }}
            />
          </>
        )}
      </Card>
    </Container>
  )
}
