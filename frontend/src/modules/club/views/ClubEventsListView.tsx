import AddIcon from '@mui/icons-material/Add'
import {
  Alert,
  Box,
  Button,
  Card,
  CardActions,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  FormControl,
  Grid2,
  InputLabel,
  LinearProgress,
  MenuItem,
  Pagination,
  Paper,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { useAuthStore } from '../../auth/store'
import type { ClubEventStatus, ClubEventTimeScope, ClubEventType, ClubSport } from '../api'
import { useClubStore } from '../store'

const EVENT_TYPES: ClubEventType[] = ['sortida', 'cursa', 'esdeveniment']
const EVENT_STATUSES: ClubEventStatus[] = ['esborrany', 'oberta', 'tancada', 'realitzada']
const SPORTS: ClubSport[] = [
  'running',
  'trail',
  'ciclisme',
  'btt',
  'gravel',
  'natacio',
  'triatlo',
  'senderisme',
  'altres',
]
const SCOPES: ClubEventTimeScope[] = ['propers', 'passats', 'tots']

function statusColor(status: ClubEventStatus): 'success' | 'warning' | 'default' | 'info' {
  switch (status) {
    case 'oberta':
      return 'success'
    case 'esborrany':
      return 'warning'
    case 'realitzada':
      return 'info'
    default:
      return 'default'
  }
}

export function ClubEventsListView() {
  const { t, i18n } = useTranslation()
  const user = useAuthStore((s) => s.user)
  const isCoach = user?.role === 'coach'

  const events = useClubStore((s) => s.events)
  const total = useClubStore((s) => s.total)
  const page = useClubStore((s) => s.page)
  const pageSize = useClubStore((s) => s.pageSize)
  const loadingList = useClubStore((s) => s.loadingList)
  const listError = useClubStore((s) => s.listError)
  const filters = useClubStore((s) => s.filters)
  const fetchEvents = useClubStore((s) => s.fetchEvents)

  useEffect(() => {
    void fetchEvents({ page: 1 })
  }, [fetchEvents])

  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const visibleStatuses = isCoach ? EVENT_STATUSES : EVENT_STATUSES.filter((s) => s !== 'esborrany')

  const handleClearFilters = () => {
    void fetchEvents({
      search: '',
      tipus: '',
      estat: '',
      esport: '',
      scope: 'tots',
      page: 1,
    })
  }

  const formatDate = (iso: string) => {
    try {
      return new Intl.DateTimeFormat(i18n.language || 'ca', {
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      }).format(new Date(iso))
    } catch {
      return iso
    }
  }

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'flex-end' }}
        spacing={2}
        sx={{ mb: 3 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700} gutterBottom>
            {t('club.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('club.subtitle')}
          </Typography>
        </Box>
        {isCoach && (
          <Button component={RouterLink} to="/club/new" variant="contained" startIcon={<AddIcon />}>
            {t('club.newEvent')}
          </Button>
        )}
      </Stack>

      <Paper variant="outlined" sx={{ p: 2, mb: 3 }}>
        <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5} alignItems="center">
          <TextField
            size="small"
            fullWidth
            placeholder={t('club.list.searchPlaceholder')}
            value={filters.search ?? ''}
            onChange={(e) => void fetchEvents({ search: e.target.value, page: 1 })}
          />
          <FormControl size="small" sx={{ minWidth: 145, width: { xs: '100%', md: 'auto' } }}>
            <InputLabel id="club-filter-type">{t('club.list.typeLabel')}</InputLabel>
            <Select
              labelId="club-filter-type"
              label={t('club.list.typeLabel')}
              value={filters.tipus ?? ''}
              onChange={(e) =>
                void fetchEvents({ tipus: e.target.value as ClubEventType | '', page: 1 })
              }
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              {EVENT_TYPES.map((tp) => (
                <MenuItem key={tp} value={tp}>
                  {t(`club.types.${tp}`)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 145, width: { xs: '100%', md: 'auto' } }}>
            <InputLabel id="club-filter-status">{t('club.list.statusLabel')}</InputLabel>
            <Select
              labelId="club-filter-status"
              label={t('club.list.statusLabel')}
              value={filters.estat ?? ''}
              onChange={(e) =>
                void fetchEvents({ estat: e.target.value as ClubEventStatus | '', page: 1 })
              }
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              {visibleStatuses.map((st) => (
                <MenuItem key={st} value={st}>
                  {t(`club.statuses.${st}`)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 145, width: { xs: '100%', md: 'auto' } }}>
            <InputLabel id="club-filter-sport">{t('club.list.sportLabel')}</InputLabel>
            <Select
              labelId="club-filter-sport"
              label={t('club.list.sportLabel')}
              value={filters.esport ?? ''}
              onChange={(e) =>
                void fetchEvents({ esport: e.target.value as ClubSport | '', page: 1 })
              }
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              {SPORTS.map((sp) => (
                <MenuItem key={sp} value={sp}>
                  {t(`club.sports.${sp}`)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 135, width: { xs: '100%', md: 'auto' } }}>
            <InputLabel id="club-filter-scope">{t('club.list.scopeLabel')}</InputLabel>
            <Select
              labelId="club-filter-scope"
              label={t('club.list.scopeLabel')}
              value={filters.scope ?? 'propers'}
              onChange={(e) =>
                void fetchEvents({ scope: e.target.value as ClubEventTimeScope, page: 1 })
              }
            >
              {SCOPES.map((sc) => (
                <MenuItem key={sc} value={sc}>
                  {t(`club.scopes.${sc}`)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Stack>
      </Paper>

      {loadingList && (
        <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      )}

      {!loadingList && listError && (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center' }}>
          <Typography color="error" fontWeight={700} gutterBottom>
            {t('club.list.errorTitle')}
          </Typography>
          <Button variant="contained" onClick={() => void fetchEvents()}>
            {t('common.retry')}
          </Button>
        </Paper>
      )}

      {!loadingList && !listError && events.length === 0 && (
        <Paper variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
          <Typography variant="h6" fontWeight={700} gutterBottom>
            {t('club.list.emptyTitle')}
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
            {t('club.list.emptySubtitle')}
          </Typography>
          <Button variant="outlined" onClick={handleClearFilters}>
            {t('common.clearFilters')}
          </Button>
        </Paper>
      )}

      {!loadingList && !listError && events.length > 0 && (
        <>
          <Grid2 container spacing={2.5}>
            {events.map((ev) => {
              const isFull =
                ev.limit_places !== null &&
                ev.limit_places !== undefined &&
                ev.registrations_count >= ev.limit_places
              const pct =
                ev.limit_places && ev.limit_places > 0
                  ? Math.min(100, Math.round((ev.registrations_count / ev.limit_places) * 100))
                  : 0

              return (
                <Grid2 key={ev.id} size={{ xs: 12, sm: 6, md: 4 }}>
                  <Card
                    variant="outlined"
                    sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}
                  >
                    <Box
                      sx={{
                        height: 136,
                        px: 1.5,
                        py: 1.5,
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'flex-start',
                        borderBottom: '1px solid',
                        borderColor: 'divider',
                        bgcolor: ev.estat === 'esborrany' ? 'primary.50' : 'secondary.50',
                        backgroundImage: ev.portada_url ? `url(${ev.portada_url})` : undefined,
                        backgroundSize: 'cover',
                        backgroundPosition: 'center',
                      }}
                    >
                      <Chip
                        size="small"
                        label={t(`club.types.${ev.tipus}`)}
                        sx={{ bgcolor: 'rgba(255,255,255,0.92)', fontWeight: 700 }}
                      />
                      <Stack
                        direction="row"
                        spacing={0.5}
                        flexWrap="wrap"
                        justifyContent="flex-end"
                      >
                        {ev.my_registration && (
                          <Chip
                            size="small"
                            color="primary"
                            label={t('club.list.enrolledModality', {
                              nom: ev.my_registration.modality_nom,
                            })}
                          />
                        )}
                        <Chip
                          size="small"
                          color={statusColor(ev.estat)}
                          label={t(`club.statuses.${ev.estat}`)}
                        />
                      </Stack>
                    </Box>

                    <CardContent sx={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 1 }}>
                      <Stack direction="row" justifyContent="space-between" alignItems="center">
                        <Typography
                          variant="caption"
                          fontWeight={700}
                          color="secondary"
                          sx={{ textTransform: 'uppercase' }}
                        >
                          {t(`club.sports.${ev.esport}`)}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {ev.modalities.length === 1
                            ? t('club.list.modalitySingle')
                            : t('club.list.modalitiesCount', { count: ev.modalities.length })}
                          {ev.has_gpx ? ' · GPX' : ''}
                        </Typography>
                      </Stack>

                      <Typography
                        variant="h6"
                        fontWeight={700}
                        component={RouterLink}
                        to={`/club/${ev.id}`}
                        sx={{
                          lineHeight: 1.25,
                          color: 'text.primary',
                          textDecoration: 'none',
                          '&:hover': { textDecoration: 'underline', color: 'primary.main' },
                        }}
                      >
                        {ev.titol}
                      </Typography>

                      <Typography variant="caption" fontWeight={600}>
                        {formatDate(ev.data_hora)}
                      </Typography>
                      {ev.punt_trobada && (
                        <Typography variant="caption" color="text.secondary">
                          {ev.punt_trobada}
                        </Typography>
                      )}

                      {ev.modalities.length > 0 && (
                        <Stack direction="row" spacing={0.5} flexWrap="wrap" useFlexGap>
                          {ev.modalities.map((m) => (
                            <Chip
                              key={m.id}
                              size="small"
                              variant="outlined"
                              label={`${m.nom}${m.distancia_km !== null && m.distancia_km !== undefined ? ` · ${m.distancia_km} km` : ''}`}
                              sx={{
                                borderColor: m.color_hex,
                                fontSize: 11,
                              }}
                            />
                          ))}
                        </Stack>
                      )}

                      {isCoach && ev.estat === 'esborrany' && ev.modalities.length === 0 && (
                        <Alert severity="warning" sx={{ py: 0.25, px: 1, fontSize: 11 }}>
                          {t('club.list.draftNeedsModality')}
                        </Alert>
                      )}

                      <Box sx={{ mt: 'auto', pt: 1 }}>
                        <Stack direction="row" justifyContent="space-between" sx={{ mb: 0.5 }}>
                          <Typography variant="caption" color="text.secondary">
                            {ev.limit_places
                              ? isFull
                                ? t('club.list.spotsFull', {
                                    count: ev.registrations_count,
                                    limit: ev.limit_places,
                                  })
                                : t('club.list.spots', {
                                    count: ev.registrations_count,
                                    limit: ev.limit_places,
                                  })
                              : `${t('club.list.registrations', { count: ev.registrations_count })} · ${t('club.list.noLimit')}`}
                          </Typography>
                        </Stack>
                        {ev.limit_places && (
                          <LinearProgress
                            variant="determinate"
                            value={pct}
                            color={isFull ? 'warning' : 'secondary'}
                            sx={{ height: 6, borderRadius: 4 }}
                          />
                        )}
                      </Box>
                    </CardContent>

                    <CardActions
                      sx={{
                        borderTop: '1px solid',
                        borderColor: 'divider',
                        justifyContent: isCoach ? 'space-between' : 'flex-end',
                        px: 2,
                      }}
                    >
                      {isCoach && (
                        <Button component={RouterLink} to={`/club/${ev.id}/edit`} size="small">
                          {t('common.edit')}
                        </Button>
                      )}
                      <Button
                        component={RouterLink}
                        to={`/club/${ev.id}`}
                        size="small"
                        variant="contained"
                      >
                        {t('club.list.viewDetail')}
                      </Button>
                    </CardActions>
                  </Card>
                </Grid2>
              )
            })}
          </Grid2>

          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            justifyContent="space-between"
            alignItems="center"
            spacing={2}
            sx={{ mt: 3 }}
          >
            <Stack direction="row" spacing={1.5} alignItems="center">
              <Typography variant="caption" color="text.secondary">
                {t('common.showing', {
                  from: (page - 1) * pageSize + 1,
                  to: Math.min(total, page * pageSize),
                  total,
                })}
              </Typography>
              <Select
                size="small"
                value={pageSize}
                onChange={(e) =>
                  void fetchEvents({
                    page_size: Number(e.target.value) as 10 | 20 | 50,
                    page: 1,
                  })
                }
              >
                {[10, 20, 50].map((sz) => (
                  <MenuItem key={sz} value={sz}>
                    {sz} / {t('common.perPage')}
                  </MenuItem>
                ))}
              </Select>
            </Stack>
            <Pagination
              count={totalPages}
              page={page}
              color="primary"
              onChange={(_, p) => void fetchEvents({ page: p })}
            />
          </Stack>
        </>
      )}
    </Container>
  )
}
