import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import {
  Alert,
  Avatar,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  Grid,
  IconButton,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TablePagination,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from '@mui/material'
import axios from 'axios'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate } from 'react-router-dom'

import { useAuthStore } from '../../auth/store'
import { academyApi, type AcademyCategory, type ManageLessonSummary } from '../api'
import { useAcademyStore } from '../store'

function extractApiErrorCode(err: unknown): string {
  if (axios.isAxiosError(err)) {
    return (err.response?.data as { error?: { code?: string } } | undefined)?.error?.code ?? ''
  }
  return ''
}

export function AcademyManageListView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const {
    categories,
    tags,
    manageList,
    loading,
    error,
    fetchCategories,
    fetchTags,
    fetchManageLessons,
  } = useAcademyStore()

  const [tab, setTab] = useState<'lessons' | 'categories'>('lessons')
  const [search, setSearch] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [tag, setTag] = useState('')
  const [statusFilter, setStatusFilter] = useState<'all' | 'published' | 'draft'>('all')
  const [sort, setSort] = useState<'ordre' | 'updated_at'>('ordre')
  const [page, setPage] = useState(0)
  const [pageSize, setPageSize] = useState<10 | 20 | 50>(20)

  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<ManageLessonSummary | null>(null)

  const [editingCat, setEditingCat] = useState<AcademyCategory | null>(null)
  const [catName, setCatName] = useState('')
  const [catOrder, setCatOrder] = useState('')
  const [catError, setCatError] = useState('')

  const loadLessons = useCallback(async () => {
    await fetchManageLessons({
      search,
      categoria_id: categoryId || undefined,
      tag: tag || undefined,
      publicada: statusFilter === 'all' ? undefined : statusFilter === 'published',
      sort,
      page: page + 1,
      page_size: pageSize,
    }).catch(() => undefined)
  }, [fetchManageLessons, search, categoryId, tag, statusFilter, sort, page, pageSize])

  useEffect(() => {
    void fetchCategories().catch(() => undefined)
    void fetchTags().catch(() => undefined)
  }, [fetchCategories, fetchTags])

  useEffect(() => {
    void loadLessons()
  }, [loadLessons])

  const handleTogglePublish = async (lesson: ManageLessonSummary) => {
    setFeedback(null)
    try {
      await academyApi.updateLessonPublish(lesson.id, !lesson.publicada)
      await loadLessons()
      await fetchCategories()
      setFeedback({
        type: 'success',
        text: !lesson.publicada
          ? t('academy.manage.publishedMsg')
          : t('academy.manage.unpublishedMsg'),
      })
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleMoveLesson = async (index: number, direction: -1 | 1) => {
    const items = manageList?.items ?? []
    const targetIdx = index + direction
    if (targetIdx < 0 || targetIdx >= items.length) return
    const next = [...items]
    const tmp = next[index]
    next[index] = next[targetIdx]
    next[targetIdx] = tmp
    try {
      await academyApi.reorderLessons(next.map((l) => l.id))
      await loadLessons()
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleConfirmDeleteLesson = async () => {
    if (!deleteTarget) return
    try {
      await academyApi.deleteLesson(deleteTarget.id)
      setDeleteTarget(null)
      await loadLessons()
      await fetchCategories()
      setFeedback({ type: 'success', text: t('academy.manage.deletedMsg') })
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleUnpublishFromModal = async () => {
    if (!deleteTarget) return
    try {
      await academyApi.updateLessonPublish(deleteTarget.id, false)
      setDeleteTarget(null)
      await loadLessons()
      setFeedback({ type: 'success', text: t('academy.manage.unpublishedMsg') })
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const resetCategoryForm = () => {
    setEditingCat(null)
    setCatName('')
    setCatOrder('')
    setCatError('')
  }

  const handleSaveCategory = async () => {
    setCatError('')
    const trimmed = catName.trim()
    if (trimmed.length < 2 || trimmed.length > 100) {
      setCatError(t('academy.categories.nameValidation'))
      return
    }
    const ordre = catOrder.trim() === '' ? undefined : Number(catOrder)
    try {
      if (editingCat) {
        await academyApi.updateCategory(editingCat.id, { nom: trimmed, ordre })
      } else {
        await academyApi.createCategory({ nom: trimmed, ordre })
      }
      resetCategoryForm()
      await fetchCategories()
      setFeedback({ type: 'success', text: t('academy.categories.savedMsg') })
    } catch (err) {
      const code = extractApiErrorCode(err)
      if (code === 'CATEGORY_NAME_TAKEN') {
        setCatError(t('academy.categories.nameTaken'))
      } else {
        setCatError(t('academy.errors.generic'))
      }
    }
  }

  const handleMoveCategory = async (index: number, direction: -1 | 1) => {
    const targetIdx = index + direction
    if (targetIdx < 0 || targetIdx >= categories.length) return
    const next = [...categories]
    const tmp = next[index]
    next[index] = next[targetIdx]
    next[targetIdx] = tmp
    try {
      await academyApi.reorderCategories(next.map((c) => c.id))
      await fetchCategories()
    } catch {
      setFeedback({ type: 'error', text: t('academy.errors.generic') })
    }
  }

  const handleDeleteCategory = async (cat: AcademyCategory) => {
    setFeedback(null)
    try {
      await academyApi.deleteCategory(cat.id)
      await fetchCategories()
      setFeedback({ type: 'success', text: t('academy.categories.deletedMsg') })
    } catch (err) {
      const code = extractApiErrorCode(err)
      if (code === 'CATEGORY_HAS_LESSONS') {
        setFeedback({ type: 'error', text: t('academy.categories.hasLessons', { nom: cat.nom }) })
      } else {
        setFeedback({ type: 'error', text: t('academy.errors.generic') })
      }
    }
  }

  const clearFilters = () => {
    setSearch('')
    setCategoryId('')
    setTag('')
    setStatusFilter('all')
    setPage(0)
  }

  const scopeText =
    user?.is_tenant_admin || manageList?.scope === 'all_tenant'
      ? t('academy.scope.allTenant')
      : t('academy.scope.assignedOnly')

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
            {t('academy.manage.title')}
          </Typography>
          <Typography color="text.secondary">{t('academy.manage.subtitle')}</Typography>
        </Box>
        <Stack direction="row" spacing={1}>
          <Button variant="outlined" onClick={() => setTab('categories')}>
            {t('academy.manage.newCategory')}
          </Button>
          <Button variant="contained" component={RouterLink} to="/academy/manage/new">
            {t('academy.manage.newLesson')}
          </Button>
        </Stack>
      </Stack>

      <Tabs value={tab} onChange={(_, v: 'lessons' | 'categories') => setTab(v)} sx={{ mb: 2 }}>
        <Tab
          value="lessons"
          label={`${t('academy.manage.tabLessons')} (${manageList?.total ?? 0})`}
        />
        <Tab
          value="categories"
          label={`${t('academy.manage.tabCategories')} (${categories.length})`}
        />
      </Tabs>

      {feedback && (
        <Alert severity={feedback.type} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      {tab === 'lessons' && (
        <>
          <Alert severity="info" sx={{ mb: 2 }}>
            {scopeText}
          </Alert>

          <Card variant="outlined">
            <Box sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}>
              <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5} alignItems="center">
                <TextField
                  size="small"
                  label={t('academy.filters.search')}
                  value={search}
                  onChange={(e) => {
                    setSearch(e.target.value)
                    setPage(0)
                  }}
                  sx={{ minWidth: 220, flex: 1 }}
                />
                <FormControl size="small" sx={{ minWidth: 165 }}>
                  <InputLabel id="acad-cat-filter-label">
                    {t('academy.filters.category')}
                  </InputLabel>
                  <Select
                    labelId="acad-cat-filter-label"
                    label={t('academy.filters.category')}
                    value={categoryId}
                    onChange={(e) => {
                      setCategoryId(e.target.value)
                      setPage(0)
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
                  <InputLabel id="acad-tag-filter-label">{t('academy.filters.tag')}</InputLabel>
                  <Select
                    labelId="acad-tag-filter-label"
                    label={t('academy.filters.tag')}
                    value={tag}
                    onChange={(e) => {
                      setTag(e.target.value)
                      setPage(0)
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
                <FormControl size="small" sx={{ minWidth: 140 }}>
                  <InputLabel id="acad-status-filter-label">
                    {t('academy.filters.status')}
                  </InputLabel>
                  <Select
                    labelId="acad-status-filter-label"
                    label={t('academy.filters.status')}
                    value={statusFilter}
                    onChange={(e) => {
                      setStatusFilter(e.target.value as 'all' | 'published' | 'draft')
                      setPage(0)
                    }}
                  >
                    <MenuItem value="all">{t('academy.filters.all')}</MenuItem>
                    <MenuItem value="published">{t('academy.status.published')}</MenuItem>
                    <MenuItem value="draft">{t('academy.status.draft')}</MenuItem>
                  </Select>
                </FormControl>
                <FormControl size="small" sx={{ minWidth: 140 }}>
                  <InputLabel id="acad-sort-label">{t('academy.filters.sort')}</InputLabel>
                  <Select
                    labelId="acad-sort-label"
                    label={t('academy.filters.sort')}
                    value={sort}
                    onChange={(e) => setSort(e.target.value as 'ordre' | 'updated_at')}
                  >
                    <MenuItem value="ordre">{t('academy.filters.sortOrder')}</MenuItem>
                    <MenuItem value="updated_at">{t('academy.filters.sortUpdated')}</MenuItem>
                  </Select>
                </FormControl>
              </Stack>
            </Box>

            {loading ? (
              <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
                <CircularProgress />
              </Box>
            ) : error ? (
              <Box sx={{ p: 4, textAlign: 'center' }}>
                <Typography color="error" fontWeight={600} gutterBottom>
                  {t('academy.errors.loadLessons')}
                </Typography>
                <Button variant="contained" onClick={() => void loadLessons()}>
                  {t('academy.actions.retry')}
                </Button>
              </Box>
            ) : !manageList || manageList.items.length === 0 ? (
              <Box sx={{ p: 5, textAlign: 'center' }}>
                <Typography fontWeight={600} gutterBottom>
                  {t('academy.manage.emptyTitle')}
                </Typography>
                <Typography color="text.secondary" sx={{ mb: 2 }}>
                  {t('academy.manage.emptySubtitle')}
                </Typography>
                <Stack direction="row" spacing={1} justifyContent="center">
                  <Button variant="outlined" onClick={clearFilters}>
                    {t('academy.actions.clearFilters')}
                  </Button>
                  <Button variant="contained" component={RouterLink} to="/academy/manage/new">
                    {t('academy.manage.newLesson')}
                  </Button>
                </Stack>
              </Box>
            ) : (
              <>
                <TableContainer>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell width={96}>{t('academy.table.order')}</TableCell>
                        <TableCell>{t('academy.table.lesson')}</TableCell>
                        <TableCell>{t('academy.table.category')}</TableCell>
                        <TableCell>{t('academy.table.status')}</TableCell>
                        <TableCell>{t('academy.table.resources')}</TableCell>
                        <TableCell>{t('academy.table.progress')}</TableCell>
                        <TableCell align="right">{t('academy.table.actions')}</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {manageList.items.map((lesson, idx) => (
                        <TableRow key={lesson.id} hover>
                          <TableCell>
                            <Stack direction="row" alignItems="center" spacing={0.25}>
                              <IconButton
                                size="small"
                                aria-label={t('academy.actions.moveUp')}
                                disabled={idx === 0 || sort !== 'ordre'}
                                onClick={() => void handleMoveLesson(idx, -1)}
                              >
                                <ArrowUpwardIcon fontSize="small" />
                              </IconButton>
                              <IconButton
                                size="small"
                                aria-label={t('academy.actions.moveDown')}
                                disabled={idx === manageList.items.length - 1 || sort !== 'ordre'}
                                onClick={() => void handleMoveLesson(idx, 1)}
                              >
                                <ArrowDownwardIcon fontSize="small" />
                              </IconButton>
                            </Stack>
                          </TableCell>
                          <TableCell>
                            <Stack direction="row" spacing={1.5} alignItems="center">
                              <Avatar
                                variant="rounded"
                                src={lesson.portada_url ?? undefined}
                                sx={{ width: 52, height: 36, fontSize: 11 }}
                              >
                                {lesson.titol.slice(0, 2).toUpperCase()}
                              </Avatar>
                              <Box>
                                <Typography variant="body2" fontWeight={600}>
                                  {lesson.titol}
                                </Typography>
                                {lesson.tags.length > 0 && (
                                  <Stack
                                    direction="row"
                                    spacing={0.5}
                                    flexWrap="wrap"
                                    sx={{ mt: 0.5 }}
                                  >
                                    {lesson.tags.map((tg) => (
                                      <Chip
                                        key={tg}
                                        size="small"
                                        label={`#${tg}`}
                                        variant="outlined"
                                      />
                                    ))}
                                  </Stack>
                                )}
                              </Box>
                            </Stack>
                          </TableCell>
                          <TableCell>{lesson.categoria_nom}</TableCell>
                          <TableCell>
                            <Chip
                              size="small"
                              color={lesson.publicada ? 'success' : 'default'}
                              label={
                                lesson.publicada
                                  ? t('academy.status.published')
                                  : t('academy.status.draft')
                              }
                            />
                          </TableCell>
                          <TableCell>
                            <Typography variant="caption" display="block">
                              {t('academy.manage.resourcesSummary', {
                                videos: lesson.videos_count,
                                docs: lesson.documents_count,
                              })}
                            </Typography>
                            <Typography variant="caption" color="text.secondary">
                              {t('academy.manage.checklistSummary', {
                                count: lesson.checklist_count,
                              })}
                            </Typography>
                          </TableCell>
                          <TableCell>
                            <Typography variant="caption" display="block" fontWeight={600}>
                              {t('academy.manage.progressSummary', {
                                viewed: lesson.progress.viewed_count,
                                completed: lesson.progress.completed_count,
                                total: lesson.progress.active_athletes_count,
                              })}
                            </Typography>
                          </TableCell>
                          <TableCell align="right">
                            <Stack
                              direction="row"
                              spacing={0.5}
                              justifyContent="flex-end"
                              flexWrap="wrap"
                            >
                              <Button
                                size="small"
                                onClick={() => navigate(`/academy/manage/${lesson.id}/progress`)}
                              >
                                {t('academy.actions.progress')}
                              </Button>
                              <Button
                                size="small"
                                onClick={() => navigate(`/academy/manage/${lesson.id}/edit`)}
                              >
                                {t('academy.actions.edit')}
                              </Button>
                              <Button size="small" onClick={() => void handleTogglePublish(lesson)}>
                                {lesson.publicada
                                  ? t('academy.actions.unpublish')
                                  : t('academy.actions.publish')}
                              </Button>
                              <Button
                                size="small"
                                color="error"
                                onClick={() => setDeleteTarget(lesson)}
                              >
                                {t('academy.actions.delete')}
                              </Button>
                            </Stack>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </TableContainer>
                <TablePagination
                  component="div"
                  count={manageList.total}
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
        </>
      )}

      {tab === 'categories' && (
        <Grid container spacing={2}>
          <Grid item xs={12} md={7}>
            <Card variant="outlined">
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell width={96}>{t('academy.table.order')}</TableCell>
                      <TableCell>{t('academy.categories.name')}</TableCell>
                      <TableCell>{t('academy.categories.lessonsCount')}</TableCell>
                      <TableCell align="right">{t('academy.table.actions')}</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {categories.length === 0 ? (
                      <TableRow>
                        <TableCell colSpan={4} align="center" sx={{ py: 4 }}>
                          <Typography color="text.secondary">
                            {t('academy.categories.empty')}
                          </Typography>
                        </TableCell>
                      </TableRow>
                    ) : (
                      categories.map((cat, idx) => (
                        <TableRow key={cat.id} hover>
                          <TableCell>
                            <Stack direction="row" spacing={0.25}>
                              <IconButton
                                size="small"
                                disabled={idx === 0}
                                aria-label={t('academy.actions.moveUp')}
                                onClick={() => void handleMoveCategory(idx, -1)}
                              >
                                <ArrowUpwardIcon fontSize="small" />
                              </IconButton>
                              <IconButton
                                size="small"
                                disabled={idx === categories.length - 1}
                                aria-label={t('academy.actions.moveDown')}
                                onClick={() => void handleMoveCategory(idx, 1)}
                              >
                                <ArrowDownwardIcon fontSize="small" />
                              </IconButton>
                            </Stack>
                          </TableCell>
                          <TableCell>
                            <Typography fontWeight={600}>{cat.nom}</Typography>
                          </TableCell>
                          <TableCell>
                            <Chip size="small" label={cat.lessons_count} variant="outlined" />
                          </TableCell>
                          <TableCell align="right">
                            <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                              <Button
                                size="small"
                                onClick={() => {
                                  setEditingCat(cat)
                                  setCatName(cat.nom)
                                  setCatOrder(String(cat.ordre))
                                  setCatError('')
                                }}
                              >
                                {t('academy.actions.edit')}
                              </Button>
                              <Button
                                size="small"
                                color="error"
                                onClick={() => void handleDeleteCategory(cat)}
                              >
                                {t('academy.actions.delete')}
                              </Button>
                            </Stack>
                          </TableCell>
                        </TableRow>
                      ))
                    )}
                  </TableBody>
                </Table>
              </TableContainer>
            </Card>
          </Grid>
          <Grid item xs={12} md={5}>
            <Card variant="outlined">
              <CardContent>
                <Typography variant="h6" fontWeight={700} gutterBottom>
                  {editingCat
                    ? t('academy.categories.editTitle')
                    : t('academy.categories.createTitle')}
                </Typography>
                <Stack spacing={2}>
                  <TextField
                    label={t('academy.categories.name')}
                    value={catName}
                    onChange={(e) => setCatName(e.target.value)}
                    required
                    error={Boolean(catError)}
                    helperText={catError || t('academy.categories.nameHelp')}
                    fullWidth
                  />
                  <TextField
                    label={t('academy.table.order')}
                    type="number"
                    value={catOrder}
                    onChange={(e) => setCatOrder(e.target.value)}
                    inputProps={{ min: 0 }}
                    fullWidth
                  />
                  <Stack direction="row" spacing={1} justifyContent="flex-end">
                    {editingCat && (
                      <Button onClick={resetCategoryForm}>{t('academy.actions.cancel')}</Button>
                    )}
                    <Button variant="contained" onClick={() => void handleSaveCategory()}>
                      {editingCat ? t('academy.actions.save') : t('academy.categories.createBtn')}
                    </Button>
                  </Stack>
                </Stack>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      )}

      {/* Modal confirmació esborrat físic (Q4-A) */}
      <Dialog
        open={Boolean(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>
          {t('academy.manage.deleteTitle', { titol: deleteTarget?.titol ?? '' })}
        </DialogTitle>
        <DialogContent>
          <Typography sx={{ mb: 2 }}>{t('academy.manage.deleteWarning')}</Typography>
          <Alert severity="warning">{t('academy.manage.deleteRecommendUnpublish')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteTarget(null)}>{t('academy.actions.cancel')}</Button>
          {deleteTarget?.publicada && (
            <Button onClick={() => void handleUnpublishFromModal()}>
              {t('academy.actions.unpublish')}
            </Button>
          )}
          <Button
            color="error"
            variant="contained"
            onClick={() => void handleConfirmDeleteLesson()}
          >
            {t('academy.actions.confirmDelete')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
