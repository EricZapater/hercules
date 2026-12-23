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
  MenuItem,
  Paper,
  Select,
  Snackbar,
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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useNavigate } from 'react-router-dom'

import { extractApiError } from '../../../api/client'
import type { FormSummary } from '../api'
import { useFormsStore } from '../store'

export function FormsListView() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const {
    items,
    total,
    page,
    pageSize,
    search,
    actiuFilter,
    loading,
    error,
    setSearch,
    setActiuFilter,
    setPage,
    setPageSize,
    fetchForms,
    cloneForm,
    toggleFormStatus,
    deleteForm,
  } = useFormsStore()

  const [deleteTarget, setDeleteTarget] = useState<FormSummary | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [snack, setSnack] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    void fetchForms()
  }, [fetchForms, search, actiuFilter, page, pageSize])

  const handleCopyLink = async (form: FormSummary) => {
    const url = `${window.location.origin}/t/${form.nom_web}/forms/${form.slug}`
    try {
      await navigator.clipboard.writeText(url)
    } catch {
      // Fallback silenciós en entorns sense clipboard API.
    }
    setSnack(t('forms.list.linkCopied'))
  }

  const handleClone = async (form: FormSummary) => {
    setActionError(null)
    try {
      await cloneForm(form.id)
      setSnack(t('forms.list.cloned'))
    } catch (err) {
      setActionError(extractApiError(err).message)
    }
  }

  const handleToggleStatus = async (form: FormSummary) => {
    setActionError(null)
    try {
      await toggleFormStatus(form.id, !form.actiu)
      setSnack(t('forms.list.statusUpdated'))
    } catch (err) {
      setActionError(extractApiError(err).message)
    }
  }

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return
    setSubmitting(true)
    setActionError(null)
    try {
      await deleteForm(deleteTarget.id)
      setDeleteTarget(null)
      setSnack(t('forms.list.deleted'))
    } catch (err) {
      const apiErr = extractApiError(err)
      setDeleteTarget(null)
      setActionError(
        apiErr.code === 'FORM_HAS_RESPONSES' ? t('forms.list.hasResponsesError') : apiErr.message,
      )
    } finally {
      setSubmitting(false)
    }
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
          <Typography variant="h4" fontWeight={700}>
            {t('forms.list.title')}
          </Typography>
          <Typography color="text.secondary">{t('forms.list.subtitle')}</Typography>
        </Box>
        <Button component={RouterLink} to="/forms/new" variant="contained">
          + {t('forms.list.newForm')}
        </Button>
      </Stack>

      {actionError && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      )}

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'stretch', sm: 'center' }}
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5}>
            <TextField
              size="small"
              placeholder={t('forms.list.searchPlaceholder')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              sx={{ minWidth: 240 }}
            />
            <Select
              size="small"
              value={actiuFilter}
              onChange={(e) => setActiuFilter(e.target.value as 'all' | 'active' | 'inactive')}
              inputProps={{ 'aria-label': t('forms.list.statusFilter') }}
              sx={{ minWidth: 150 }}
            >
              <MenuItem value="all">{t('forms.list.allStatuses')}</MenuItem>
              <MenuItem value="active">{t('forms.list.active')}</MenuItem>
              <MenuItem value="inactive">{t('forms.list.inactive')}</MenuItem>
            </Select>
          </Stack>
          <Typography variant="body2" color="text.secondary">
            {t('forms.list.countLabel', { count: total })}
          </Typography>
        </Stack>

        {loading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress aria-label={t('common.loading')} />
          </Box>
        ) : error ? (
          <Box sx={{ p: 3 }}>
            <Alert
              severity="error"
              action={
                <Button color="inherit" size="small" onClick={() => void fetchForms()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {t('forms.list.loadError')}
            </Alert>
          </Box>
        ) : items.length === 0 ? (
          <Box sx={{ py: 6, px: 2, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('forms.list.emptyTitle')}</Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
              {t('forms.list.emptySubtitle')}
            </Typography>
          </Box>
        ) : (
          <>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('forms.list.colForm')}</TableCell>
                    <TableCell>{t('forms.list.colStatus')}</TableCell>
                    <TableCell>{t('forms.list.colNotify')}</TableCell>
                    <TableCell>{t('forms.list.colResponses')}</TableCell>
                    <TableCell>{t('forms.list.colUpdated')}</TableCell>
                    <TableCell align="right">{t('forms.list.colActions')}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {items.map((form) => (
                    <TableRow key={form.id} hover>
                      <TableCell>
                        <Typography fontWeight={600}>{form.titol}</Typography>
                        <Typography
                          variant="caption"
                          color="text.secondary"
                          sx={{ fontFamily: 'monospace' }}
                        >
                          /t/{form.nom_web}/forms/{form.slug}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          label={form.actiu ? t('forms.list.active') : t('forms.list.inactive')}
                          color={form.actiu ? 'success' : 'default'}
                          variant={form.actiu ? 'filled' : 'outlined'}
                        />
                      </TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          label={
                            form.notificar_entrenadors
                              ? t('forms.list.notifyYes')
                              : t('forms.list.notifyNo')
                          }
                          color={form.notificar_entrenadors ? 'info' : 'default'}
                          variant="outlined"
                        />
                      </TableCell>
                      <TableCell>
                        <Stack spacing={0.5} alignItems="flex-start">
                          <Typography variant="body2" fontWeight={600}>
                            {t('forms.list.responsesCount', { count: form.responses_count })}
                          </Typography>
                          {form.pending_responses_count > 0 && (
                            <Chip
                              size="small"
                              color="warning"
                              label={t('forms.list.pendingCount', {
                                count: form.pending_responses_count,
                              })}
                            />
                          )}
                        </Stack>
                      </TableCell>
                      <TableCell>{form.updated_at.slice(0, 10)}</TableCell>
                      <TableCell align="right">
                        <Stack
                          direction="row"
                          spacing={0.5}
                          justifyContent="flex-end"
                          flexWrap="wrap"
                        >
                          <Button
                            size="small"
                            variant="contained"
                            onClick={() => navigate(`/forms/${form.id}/responses`)}
                          >
                            {t('forms.list.actionResponses')}
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => navigate(`/forms/${form.id}/edit`)}
                          >
                            {t('forms.list.actionEdit')}
                          </Button>
                          <Button size="small" onClick={() => void handleClone(form)}>
                            {t('forms.list.actionClone')}
                          </Button>
                          <Button size="small" onClick={() => void handleCopyLink(form)}>
                            {t('forms.list.actionCopyLink')}
                          </Button>
                          <Button size="small" onClick={() => void handleToggleStatus(form)}>
                            {form.actiu
                              ? t('forms.list.actionDeactivate')
                              : t('forms.list.actionActivate')}
                          </Button>
                          {form.responses_count === 0 && (
                            <Button
                              size="small"
                              color="error"
                              onClick={() => setDeleteTarget(form)}
                            >
                              {t('forms.list.actionDelete')}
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
              page={page - 1}
              onPageChange={(_, p) => setPage(p + 1)}
              rowsPerPage={pageSize}
              rowsPerPageOptions={[10, 20, 50]}
              onRowsPerPageChange={(e) => setPageSize(Number(e.target.value) as 10 | 20 | 50)}
            />
          </>
        )}
      </Paper>

      <Dialog
        open={Boolean(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
        maxWidth="xs"
        fullWidth
      >
        <DialogTitle>{t('forms.list.deleteConfirmTitle')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">
            {t('forms.list.deleteConfirmBody', { title: deleteTarget?.titol ?? '' })}
          </Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteTarget(null)}>{t('common.cancel')}</Button>
          <Button
            color="error"
            variant="contained"
            disabled={submitting}
            onClick={() => void handleConfirmDelete()}
          >
            {t('forms.list.deleteConfirmButton')}
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar
        open={Boolean(snack)}
        autoHideDuration={3000}
        onClose={() => setSnack(null)}
        message={snack}
      />
    </Container>
  )
}
