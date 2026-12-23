import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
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
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { isAxiosError } from 'axios'
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import type { Article, ArticleCategory, ArticlePeriodicity } from '../api'
import { useArticlesStore } from '../store'

const PERIODICITIES: ArticlePeriodicity[] = [1, 3, 6, 12]

function formatEur(value: number): string {
  return `${value.toFixed(2).replace('.', ',')} €`
}

function round2(value: number): number {
  return Math.round(value * 100) / 100
}

export function ArticlesListView() {
  const { t } = useTranslation()
  const {
    items,
    total,
    page,
    pageSize,
    search,
    categoria,
    actiuFilter,
    loading,
    error,
    setSearch,
    setCategoria,
    setActiuFilter,
    setPage,
    setPageSize,
    fetchArticles,
    createArticle,
    updateArticle,
    updateStatus,
  } = useArticlesStore()

  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Article | null>(null)
  const [saving, setSaving] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)

  const [codi, setCodi] = useState('')
  const [nom, setNom] = useState('')
  const [descripcio, setDescripcio] = useState('')
  const [formCat, setFormCat] = useState<ArticleCategory>('quota_recurrent')
  const [periodicitat, setPeriodicitat] = useState<ArticlePeriodicity>(1)
  const [preuBase, setPreuBase] = useState('0')
  const [ivaPct, setIvaPct] = useState('21')
  const [preuPvp, setPreuPvp] = useState('0')
  const [lastEdited, setLastEdited] = useState<'base' | 'pvp'>('base')

  const [deactivateTarget, setDeactivateTarget] = useState<Article | null>(null)

  useEffect(() => {
    void fetchArticles()
  }, [fetchArticles, page, pageSize, categoria, actiuFilter, search])

  const openCreate = () => {
    setEditing(null)
    setCodi('')
    setNom('')
    setDescripcio('')
    setFormCat('quota_recurrent')
    setPeriodicitat(1)
    setPreuBase('0')
    setIvaPct('21')
    setPreuPvp('0')
    setLastEdited('base')
    setFormError(null)
    setModalOpen(true)
  }

  const openEdit = (article: Article) => {
    setEditing(article)
    setCodi(article.codi ?? '')
    setNom(article.nom)
    setDescripcio(article.descripcio)
    setFormCat(article.categoria)
    setPeriodicitat(article.periodicitat_mesos ?? 1)
    setPreuBase(String(article.preu_base))
    setIvaPct(String(article.iva_percentatge))
    setPreuPvp(String(article.preu_pvp))
    setLastEdited('base')
    setFormError(null)
    setModalOpen(true)
  }

  const handleBaseChange = (val: string) => {
    setPreuBase(val)
    setLastEdited('base')
    const baseNum = Number(val.replace(',', '.'))
    const ivaNum = Number(ivaPct.replace(',', '.'))
    if (!Number.isNaN(baseNum) && !Number.isNaN(ivaNum)) {
      setPreuPvp(String(round2(baseNum * (1 + ivaNum / 100))))
    }
  }

  const handlePvpChange = (val: string) => {
    setPreuPvp(val)
    setLastEdited('pvp')
    const pvpNum = Number(val.replace(',', '.'))
    const ivaNum = Number(ivaPct.replace(',', '.'))
    if (!Number.isNaN(pvpNum) && !Number.isNaN(ivaNum)) {
      setPreuBase(String(round2(pvpNum / (1 + ivaNum / 100))))
    }
  }

  const handleIvaChange = (val: string) => {
    setIvaPct(val)
    const ivaNum = Number(val.replace(',', '.'))
    if (Number.isNaN(ivaNum)) return
    if (lastEdited === 'base') {
      const baseNum = Number(preuBase.replace(',', '.'))
      if (!Number.isNaN(baseNum)) setPreuPvp(String(round2(baseNum * (1 + ivaNum / 100))))
    } else {
      const pvpNum = Number(preuPvp.replace(',', '.'))
      if (!Number.isNaN(pvpNum)) setPreuBase(String(round2(pvpNum / (1 + ivaNum / 100))))
    }
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setFormError(null)
    const ivaNum = Number(ivaPct.replace(',', '.'))
    const baseNum = Number(preuBase.replace(',', '.'))
    const pvpNum = Number(preuPvp.replace(',', '.'))
    const payload = {
      codi: codi.trim() || null,
      nom: nom.trim(),
      descripcio: descripcio.trim(),
      categoria: formCat,
      periodicitat_mesos: formCat === 'quota_recurrent' ? periodicitat : null,
      iva_percentatge: ivaNum,
      ...(lastEdited === 'pvp' ? { preu_pvp: pvpNum } : { preu_base: baseNum }),
    }
    try {
      if (editing) {
        await updateArticle(editing.id, payload)
      } else {
        await createArticle(payload)
      }
      setModalOpen(false)
      setFeedback({ severity: 'success', text: t('articles.saved') })
    } catch (err) {
      if (isAxiosError(err) && err.response?.data?.error?.code === 'ARTICLE_CODE_TAKEN') {
        setFormError(t('articles.codeTaken'))
      } else {
        setFormError(t('common.error'))
      }
    } finally {
      setSaving(false)
    }
  }

  const handleConfirmDeactivate = async () => {
    if (!deactivateTarget) return
    try {
      await updateStatus(deactivateTarget.id, false, true)
      setDeactivateTarget(null)
      setFeedback({ severity: 'success', text: t('articles.statusUpdated') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleReactivate = async (article: Article) => {
    try {
      await updateStatus(article.id, true)
      setFeedback({ severity: 'success', text: t('articles.statusUpdated') })
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(total, page * pageSize)

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2.5 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('articles.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('articles.subtitle')}
          </Typography>
        </Box>
        <Button variant="contained" onClick={openCreate}>
          + {t('articles.newArticle')}
        </Button>
      </Stack>

      {feedback && (
        <Alert severity={feedback.severity} sx={{ mb: 2 }} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Alert>
      )}

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
          alignItems="center"
        >
          <TextField
            size="small"
            placeholder={t('articles.searchPlaceholder')}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            sx={{ minWidth: 240 }}
          />
          <FormControl size="small" sx={{ minWidth: 180 }}>
            <InputLabel id="art-cat-filter">{t('articles.category')}</InputLabel>
            <Select
              labelId="art-cat-filter"
              label={t('articles.category')}
              value={categoria}
              onChange={(e) => setCategoria(e.target.value as ArticleCategory | '')}
            >
              <MenuItem value="">{t('articles.allCategories')}</MenuItem>
              <MenuItem value="quota_recurrent">
                {t('articles.categories.quota_recurrent')}
              </MenuItem>
              <MenuItem value="puntual">{t('articles.categories.puntual')}</MenuItem>
              <MenuItem value="esdeveniment">{t('articles.categories.esdeveniment')}</MenuItem>
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 150 }}>
            <InputLabel id="art-status-filter">{t('common.status')}</InputLabel>
            <Select
              labelId="art-status-filter"
              label={t('common.status')}
              value={actiuFilter}
              onChange={(e) => setActiuFilter(e.target.value as 'active' | 'inactive' | 'all')}
            >
              <MenuItem value="active">{t('common.active')}</MenuItem>
              <MenuItem value="inactive">{t('common.inactive')}</MenuItem>
              <MenuItem value="all">{t('common.all')}</MenuItem>
            </Select>
          </FormControl>
        </Stack>

        {loading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : error ? (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button color="inherit" size="small" onClick={() => void fetchArticles()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {t('articles.loadError')}
            </Alert>
          </Box>
        ) : items.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('articles.emptyTitle')}</Typography>
            <Typography variant="body2" color="text.secondary">
              {t('articles.emptyDesc')}
            </Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('articles.code')}</TableCell>
                  <TableCell>{t('articles.name')}</TableCell>
                  <TableCell>{t('articles.category')}</TableCell>
                  <TableCell>{t('articles.periodicity')}</TableCell>
                  <TableCell align="right">{t('articles.basePrice')}</TableCell>
                  <TableCell align="right">{t('articles.vatPct')}</TableCell>
                  <TableCell align="right">{t('articles.pvpPrice')}</TableCell>
                  <TableCell>{t('common.status')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((article) => (
                  <TableRow key={article.id}>
                    <TableCell sx={{ fontFamily: 'monospace' }}>{article.codi ?? '—'}</TableCell>
                    <TableCell>
                      <Typography variant="body2" fontWeight={600}>
                        {article.nom}
                      </Typography>
                      {article.descripcio && (
                        <Typography variant="caption" color="text.secondary">
                          {article.descripcio}
                        </Typography>
                      )}
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        variant="outlined"
                        color={
                          article.categoria === 'quota_recurrent'
                            ? 'info'
                            : article.categoria === 'esdeveniment'
                              ? 'warning'
                              : 'default'
                        }
                        label={t(`articles.categories.${article.categoria}`)}
                      />
                    </TableCell>
                    <TableCell>
                      {article.periodicitat_mesos
                        ? t('articles.months', { count: article.periodicitat_mesos })
                        : '—'}
                    </TableCell>
                    <TableCell align="right">{formatEur(article.preu_base)}</TableCell>
                    <TableCell align="right">{article.iva_percentatge.toFixed(2)} %</TableCell>
                    <TableCell align="right">
                      <strong>{formatEur(article.preu_pvp)}</strong>
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={article.actiu ? 'success' : 'default'}
                        label={article.actiu ? t('common.active') : t('common.inactive')}
                      />
                    </TableCell>
                    <TableCell align="right">
                      <Stack direction="row" spacing={1} justifyContent="flex-end">
                        <Button size="small" onClick={() => openEdit(article)}>
                          {t('common.edit')}
                        </Button>
                        {article.actiu ? (
                          <Button
                            size="small"
                            color="error"
                            onClick={() => setDeactivateTarget(article)}
                          >
                            {t('articles.deactivate')}
                          </Button>
                        ) : (
                          <Button size="small" onClick={() => void handleReactivate(article)}>
                            {t('articles.reactivate')}
                          </Button>
                        )}
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}

        <Stack
          direction="row"
          justifyContent="space-between"
          alignItems="center"
          sx={{ p: 1.5, borderTop: '1px solid', borderColor: 'divider' }}
        >
          <Typography variant="caption" color="text.secondary">
            {t('common.showing', { from, to, total })}
          </Typography>
          <Stack direction="row" spacing={1} alignItems="center">
            <Select
              size="small"
              value={pageSize}
              onChange={(e) => setPageSize(Number(e.target.value) as 10 | 20 | 50)}
            >
              <MenuItem value={10}>10 / {t('common.perPage')}</MenuItem>
              <MenuItem value={20}>20 / {t('common.perPage')}</MenuItem>
              <MenuItem value={50}>50 / {t('common.perPage')}</MenuItem>
            </Select>
            <Button size="small" disabled={page <= 1} onClick={() => setPage(page - 1)}>
              {t('common.previous')}
            </Button>
            <Typography variant="caption">
              {page} / {totalPages}
            </Typography>
            <Button size="small" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>
              {t('common.next')}
            </Button>
          </Stack>
        </Stack>
      </Paper>

      {/* Modal crear/editar */}
      <Dialog open={modalOpen} onClose={() => setModalOpen(false)} fullWidth maxWidth="sm">
        <Box component="form" onSubmit={(e) => void handleSave(e)}>
          <DialogTitle>
            {editing ? t('articles.editArticle') : t('articles.newArticle')}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ pt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('articles.code')}
                  value={codi}
                  onChange={(e) => setCodi(e.target.value)}
                  fullWidth
                />
                <FormControl fullWidth>
                  <InputLabel id="art-form-cat">{t('articles.category')}</InputLabel>
                  <Select
                    labelId="art-form-cat"
                    label={t('articles.category')}
                    value={formCat}
                    onChange={(e) => setFormCat(e.target.value as ArticleCategory)}
                  >
                    <MenuItem value="quota_recurrent">
                      {t('articles.categories.quota_recurrent')}
                    </MenuItem>
                    <MenuItem value="puntual">{t('articles.categories.puntual')}</MenuItem>
                    <MenuItem value="esdeveniment">
                      {t('articles.categories.esdeveniment')}
                    </MenuItem>
                  </Select>
                </FormControl>
              </Stack>
              <TextField
                required
                label={t('articles.name')}
                value={nom}
                onChange={(e) => setNom(e.target.value)}
                fullWidth
              />
              <TextField
                label={t('articles.description')}
                value={descripcio}
                onChange={(e) => setDescripcio(e.target.value)}
                fullWidth
              />
              {formCat === 'quota_recurrent' && (
                <FormControl fullWidth>
                  <InputLabel id="art-form-per">{t('articles.periodicity')}</InputLabel>
                  <Select
                    labelId="art-form-per"
                    label={t('articles.periodicity')}
                    value={periodicitat}
                    onChange={(e) => setPeriodicitat(Number(e.target.value) as ArticlePeriodicity)}
                  >
                    {PERIODICITIES.map((p) => (
                      <MenuItem key={p} value={p}>
                        {t(`articles.periodicityLabels.${p}`)}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
              )}
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label={t('articles.basePrice')}
                  type="number"
                  inputProps={{ step: '0.01', min: '0' }}
                  value={preuBase}
                  onChange={(e) => handleBaseChange(e.target.value)}
                  fullWidth
                />
                <TextField
                  label={t('articles.vatPct')}
                  type="number"
                  inputProps={{ step: '0.01', min: '0', max: '100' }}
                  value={ivaPct}
                  onChange={(e) => handleIvaChange(e.target.value)}
                  fullWidth
                />
                <TextField
                  label={t('articles.pvpPrice')}
                  type="number"
                  inputProps={{ step: '0.01', min: '0' }}
                  value={preuPvp}
                  onChange={(e) => handlePvpChange(e.target.value)}
                  fullWidth
                />
              </Stack>
              <Typography variant="caption" color="secondary.main">
                ⇄ {t('articles.bidiHint')}
              </Typography>
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setModalOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained" disabled={saving}>
              {t('common.save')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      {/* Modal confirmar desactivació */}
      <Dialog open={Boolean(deactivateTarget)} onClose={() => setDeactivateTarget(null)}>
        <DialogTitle>{t('articles.confirmDeactivateTitle')}</DialogTitle>
        <DialogContent>
          <Stack spacing={1.5}>
            <Alert severity="warning">
              {t('articles.confirmDeactivateDesc', { name: deactivateTarget?.nom ?? '' })}
            </Alert>
            {(deactivateTarget?.active_athletes_count ?? 0) > 0 && (
              <Alert severity="info">
                {t('articles.activeAthletesWarn', {
                  count: deactivateTarget?.active_athletes_count ?? 0,
                })}
              </Alert>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivateTarget(null)}>{t('common.cancel')}</Button>
          <Button color="error" variant="contained" onClick={() => void handleConfirmDeactivate()}>
            {t('articles.confirmDeactivateBtn')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
