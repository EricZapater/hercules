import {
  Box,
  Button,
  Card,
  CardActions,
  CardContent,
  CardMedia,
  Chip,
  CircularProgress,
  Container,
  FormControl,
  Grid,
  InputLabel,
  LinearProgress,
  MenuItem,
  Pagination,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import type { AthleteProgressStatus } from '../api'
import { useAcademyStore } from '../store'

export function AcademyCatalogView() {
  const { t } = useTranslation()
  const { categories, tags, catalog, loading, error, fetchCategories, fetchTags, fetchCatalog } =
    useAcademyStore()

  const [search, setSearch] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [tag, setTag] = useState('')
  const [status, setStatus] = useState<AthleteProgressStatus | ''>('')
  const [page, setPage] = useState(1)

  const pageSize = 10 as const

  const load = useCallback(async () => {
    await fetchCatalog({
      search,
      categoria_id: categoryId || undefined,
      tag: tag || undefined,
      estat: status,
      page,
      page_size: pageSize,
    }).catch(() => undefined)
  }, [fetchCatalog, search, categoryId, tag, status, page])

  useEffect(() => {
    void fetchCategories().catch(() => undefined)
    void fetchTags().catch(() => undefined)
  }, [fetchCategories, fetchTags])

  useEffect(() => {
    void load()
  }, [load])

  const summary = catalog?.summary
  const overallPct =
    summary && summary.total_published > 0
      ? Math.round((summary.completed_count / summary.total_published) * 100)
      : 0
  const totalPages = catalog ? Math.max(1, Math.ceil(catalog.total / pageSize)) : 1

  const statusChip = (estat: AthleteProgressStatus) => {
    if (estat === 'completada')
      return <Chip size="small" color="success" label={t('academy.status.completed')} />
    if (estat === 'vista')
      return <Chip size="small" color="info" label={t('academy.status.viewed')} />
    return <Chip size="small" label={t('academy.status.pending')} />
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
          <Typography variant="h4" fontWeight={700}>
            {t('academy.catalog.title')}
          </Typography>
          <Typography color="text.secondary">{t('academy.catalog.subtitle')}</Typography>
        </Box>
        {summary && (
          <Card variant="outlined" sx={{ minWidth: 240 }}>
            <CardContent sx={{ py: 1.5, '&:last-child': { pb: 1.5 } }}>
              <Stack direction="row" justifyContent="space-between" sx={{ mb: 0.5 }}>
                <Typography variant="caption" fontWeight={700}>
                  {t('academy.catalog.yourProgress')}
                </Typography>
                <Typography variant="caption">
                  {t('academy.catalog.progressRatio', {
                    completed: summary.completed_count,
                    total: summary.total_published,
                    pct: overallPct,
                  })}
                </Typography>
              </Stack>
              <LinearProgress
                variant="determinate"
                value={overallPct}
                sx={{ height: 7, borderRadius: 4 }}
              />
            </CardContent>
          </Card>
        )}
      </Stack>

      <Card variant="outlined" sx={{ p: 2, mb: 3 }}>
        <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5}>
          <TextField
            size="small"
            label={t('academy.filters.search')}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
            sx={{ flex: 1 }}
          />
          <FormControl size="small" sx={{ minWidth: 170 }}>
            <InputLabel id="cat-cat-label">{t('academy.filters.category')}</InputLabel>
            <Select
              labelId="cat-cat-label"
              label={t('academy.filters.category')}
              value={categoryId}
              onChange={(e) => {
                setCategoryId(e.target.value)
                setPage(1)
              }}
            >
              <MenuItem value="">{t('academy.filters.all')}</MenuItem>
              {categories.map((c) => (
                <MenuItem key={c.id} value={c.id}>
                  {c.nom}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 130 }}>
            <InputLabel id="cat-tag-label">{t('academy.filters.tag')}</InputLabel>
            <Select
              labelId="cat-tag-label"
              label={t('academy.filters.tag')}
              value={tag}
              onChange={(e) => {
                setTag(e.target.value)
                setPage(1)
              }}
            >
              <MenuItem value="">{t('academy.filters.all')}</MenuItem>
              {tags.map((tg) => (
                <MenuItem key={tg} value={tg}>
                  #{tg}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 150 }}>
            <InputLabel id="cat-status-label">{t('academy.filters.status')}</InputLabel>
            <Select
              labelId="cat-status-label"
              label={t('academy.filters.status')}
              value={status}
              onChange={(e) => {
                setStatus(e.target.value as AthleteProgressStatus | '')
                setPage(1)
              }}
            >
              <MenuItem value="">{t('academy.filters.all')}</MenuItem>
              <MenuItem value="pendent">{t('academy.status.pending')}</MenuItem>
              <MenuItem value="vista">{t('academy.status.viewed')}</MenuItem>
              <MenuItem value="completada">{t('academy.status.completed')}</MenuItem>
            </Select>
          </FormControl>
        </Stack>
      </Card>

      {loading ? (
        <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
          <CircularProgress />
        </Box>
      ) : error ? (
        <Card variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
          <Typography color="error" fontWeight={600} gutterBottom>
            {t('academy.errors.loadCatalog')}
          </Typography>
          <Button variant="contained" onClick={() => void load()}>
            {t('academy.actions.retry')}
          </Button>
        </Card>
      ) : !catalog || catalog.items.length === 0 ? (
        <Card variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
          <Typography fontWeight={600} gutterBottom>
            {t('academy.catalog.emptyTitle')}
          </Typography>
          <Typography color="text.secondary" sx={{ mb: 2 }}>
            {t('academy.catalog.emptySubtitle')}
          </Typography>
          <Button
            variant="outlined"
            onClick={() => {
              setSearch('')
              setCategoryId('')
              setTag('')
              setStatus('')
              setPage(1)
            }}
          >
            {t('academy.actions.clearFilters')}
          </Button>
        </Card>
      ) : (
        <>
          <Grid container spacing={2.5}>
            {catalog.items.map((item) => (
              <Grid item xs={12} sm={6} md={4} key={item.id}>
                <Card
                  variant="outlined"
                  sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}
                >
                  {item.portada_url ? (
                    <CardMedia
                      component="img"
                      height="150"
                      image={item.portada_url}
                      alt={item.titol}
                    />
                  ) : (
                    <Box
                      sx={{
                        height: 150,
                        bgcolor: 'action.hover',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        color: 'text.secondary',
                        fontWeight: 700,
                      }}
                    >
                      {item.categoria_nom}
                    </Box>
                  )}
                  <CardContent sx={{ flex: 1 }}>
                    <Stack
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                      sx={{ mb: 1 }}
                    >
                      <Typography variant="caption" fontWeight={700} color="secondary">
                        {item.categoria_nom.toUpperCase()}
                      </Typography>
                      {statusChip(item.estat)}
                    </Stack>
                    <Typography variant="h6" fontWeight={700} sx={{ mb: 0.5 }}>
                      {item.titol}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                      {item.excerpt}
                    </Typography>
                    {item.tags.length > 0 && (
                      <Stack direction="row" spacing={0.5} flexWrap="wrap" sx={{ mb: 1 }}>
                        {item.tags.map((tg) => (
                          <Chip key={tg} size="small" label={`#${tg}`} variant="outlined" />
                        ))}
                      </Stack>
                    )}
                    {item.checklist_total_count > 0 && (
                      <Typography variant="caption" color="text.secondary">
                        {t('academy.catalog.checklistProgress', {
                          done: item.checklist_completed_count,
                          total: item.checklist_total_count,
                        })}
                      </Typography>
                    )}
                  </CardContent>
                  <CardActions
                    sx={{
                      px: 2,
                      py: 1.25,
                      borderTop: '1px solid',
                      borderColor: 'divider',
                      justifyContent: 'space-between',
                    }}
                  >
                    <Typography variant="caption" color="text.secondary">
                      {t('academy.manage.resourcesSummary', {
                        videos: item.videos_count,
                        docs: item.documents_count,
                      })}
                    </Typography>
                    <Button
                      size="small"
                      variant={item.estat === 'completada' ? 'outlined' : 'contained'}
                      component={RouterLink}
                      to={`/academy/lessons/${item.id}`}
                    >
                      {item.estat === 'completada'
                        ? t('academy.catalog.review')
                        : item.estat === 'vista'
                          ? t('academy.catalog.continue')
                          : t('academy.catalog.open')}
                    </Button>
                  </CardActions>
                </Card>
              </Grid>
            ))}
          </Grid>
          {totalPages > 1 && (
            <Stack alignItems="center" sx={{ mt: 3 }}>
              <Pagination count={totalPages} page={page} onChange={(_, p) => setPage(p)} />
            </Stack>
          )}
        </>
      )}
    </Container>
  )
}
