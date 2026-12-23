import {
  Alert,
  Box,
  Button,
  Checkbox,
  Chip,
  CircularProgress,
  Container,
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
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  billingApi,
  type BillingSeries,
  type MonthlyBillingGenerateResponse,
  type MonthlyBillingGridResponse,
} from '../api'
import { BillingSubNav } from '../components/BillingSubNav'

function currentPeriod(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

function todayStr(): string {
  return new Date().toISOString().slice(0, 10)
}

function formatEur(v: number): string {
  return `${v.toFixed(2).replace('.', ',')} €`
}

export function BillingMonthlyGridView() {
  const { t } = useTranslation()
  const [periode, setPeriode] = useState(currentPeriod())
  const [dataEmissio, setDataEmissio] = useState(todayStr())
  const [seriesList, setSeriesList] = useState<BillingSeries[]>([])
  const [serieId, setSerieId] = useState('')
  const [grid, setGrid] = useState<MonthlyBillingGridResponse | null>(null)
  const [selected, setSelected] = useState<string[]>([])
  const [loading, setLoading] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [result, setResult] = useState<MonthlyBillingGenerateResponse | null>(null)
  const [error, setError] = useState<string | null>(null)
  const fetchSeqRef = useRef(0)

  useEffect(() => {
    let active = true
    billingApi
      .listSeries({ tipus: 'ordinaria', activa: true })
      .then((sRes) => {
        if (!active) return
        setSeriesList(sRes.items)
        setSerieId((prev) => prev || sRes.items[0]?.id || '')
      })
      .catch(() => {
        if (active) setError(t('common.error'))
      })
    return () => {
      active = false
    }
  }, [t])

  const loadGrid = useCallback(async () => {
    if (!/^\d{4}-\d{2}$/.test(periode)) return
    const seq = ++fetchSeqRef.current
    setLoading(true)
    setError(null)
    try {
      const g = await billingApi.getMonthlyGrid(periode)
      if (seq !== fetchSeqRef.current) return
      setGrid(g)
      setSelected(g.items.filter((i) => i.fiscal_complete).map((i) => i.athlete_id))
    } catch {
      if (seq === fetchSeqRef.current) setError(t('common.error'))
    } finally {
      if (seq === fetchSeqRef.current) setLoading(false)
    }
  }, [periode, t])

  useEffect(() => {
    void loadGrid()
  }, [loadGrid])

  const toggleAll = () => {
    if (!grid) return
    if (selected.length === grid.items.length) setSelected([])
    else setSelected(grid.items.map((i) => i.athlete_id))
  }

  const toggleOne = (athleteId: string) => {
    setSelected((prev) =>
      prev.includes(athleteId) ? prev.filter((id) => id !== athleteId) : [...prev, athleteId],
    )
  }

  const handleGenerate = async (mode: 'esborrany' | 'emesa') => {
    if (!serieId || selected.length === 0) return
    setSubmitting(true)
    setError(null)
    setResult(null)
    try {
      const res = await billingApi.generateMonthly({
        periode,
        serie_id: serieId,
        data_emissio: dataEmissio,
        mode,
        athlete_ids: selected,
      })
      setResult(res)
      await loadGrid()
    } catch {
      setError(t('common.error'))
    } finally {
      setSubmitting(false)
    }
  }

  const selectedSet = useMemo(() => new Set(selected), [selected])

  const selectedTotal = useMemo(
    () =>
      grid?.items
        .filter((i) => selectedSet.has(i.athlete_id))
        .reduce((acc, item) => acc + item.total, 0) ?? 0,
    [grid, selectedSet],
  )

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2 }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('billing.monthlyGrid.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('billing.monthlyGrid.subtitle')}
          </Typography>
        </Box>
        <BillingSubNav />
      </Stack>

      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}
      {grid && !grid.config_complete && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {t('billing.settings.configIncomplete', {
            fields: grid.missing_config_fields.join(', '),
          })}
        </Alert>
      )}
      {result && (
        <Stack spacing={1} sx={{ mb: 2 }}>
          {result.created.length > 0 && (
            <Alert severity="success">
              {t('billing.monthlyGrid.createdSummary', { count: result.created.length })}
            </Alert>
          )}
          {result.errors.length > 0 && (
            <Alert severity="warning">
              {t('billing.monthlyGrid.errorsSummary', { count: result.errors.length })}
              {' — '}
              {result.errors.map((e) => `${e.athlete_nom} (${e.code})`).join(', ')}
            </Alert>
          )}
        </Stack>
      )}

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', md: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'stretch', md: 'center' }}
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5}>
            <TextField
              size="small"
              label={t('billing.monthlyGrid.period')}
              value={periode}
              onChange={(e) => setPeriode(e.target.value)}
            />
            <FormControl size="small" sx={{ minWidth: 180 }}>
              <InputLabel id="mg-series">{t('billing.monthlyGrid.series')}</InputLabel>
              <Select
                labelId="mg-series"
                label={t('billing.monthlyGrid.series')}
                value={serieId}
                onChange={(e) => setSerieId(e.target.value)}
              >
                {seriesList.map((s) => (
                  <MenuItem key={s.id} value={s.id}>
                    {`${s.codi} · ${s.prefix}`}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <TextField
              size="small"
              type="date"
              label={t('billing.monthlyGrid.issueDate')}
              InputLabelProps={{ shrink: true }}
              value={dataEmissio}
              onChange={(e) => setDataEmissio(e.target.value)}
            />
          </Stack>
          <Stack direction="row" spacing={1}>
            <Button
              variant="outlined"
              disabled={submitting || selected.length === 0 || !serieId}
              onClick={() => void handleGenerate('esborrany')}
            >
              {t('billing.monthlyGrid.createDrafts', { count: selected.length })}
            </Button>
            <Button
              variant="contained"
              disabled={
                submitting ||
                selected.length === 0 ||
                !serieId ||
                Boolean(grid && !grid.config_complete)
              }
              onClick={() => void handleGenerate('emesa')}
            >
              {t('billing.monthlyGrid.issueSelected', { count: selected.length })}
            </Button>
          </Stack>
        </Stack>

        {loading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : !grid || grid.items.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('billing.monthlyGrid.emptyTitle')}</Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell padding="checkbox">
                    <Checkbox
                      checked={selected.length === grid.items.length && grid.items.length > 0}
                      onChange={toggleAll}
                    />
                  </TableCell>
                  <TableCell>{t('billing.clients.athlete')}</TableCell>
                  <TableCell>{t('articles.title')}</TableCell>
                  <TableCell>{t('articles.periodicity')}</TableCell>
                  <TableCell>{t('billing.monthlyGrid.lastIssued')}</TableCell>
                  <TableCell align="right">{t('billing.invoices.baseTotal')}</TableCell>
                  <TableCell align="right">{t('billing.invoices.vatTotal')}</TableCell>
                  <TableCell align="right">{t('billing.invoices.grandTotal')}</TableCell>
                  <TableCell>{t('billing.settings.tabFiscal')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {grid.items.map((item) => (
                  <TableRow key={item.athlete_id}>
                    <TableCell padding="checkbox">
                      <Checkbox
                        checked={selected.includes(item.athlete_id)}
                        onChange={() => toggleOne(item.athlete_id)}
                      />
                    </TableCell>
                    <TableCell>
                      <strong>{`${item.athlete_nom} ${item.athlete_cognoms}`.trim()}</strong>
                    </TableCell>
                    <TableCell>{item.article_nom}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        variant="outlined"
                        color="info"
                        label={t(`articles.periodicityLabels.${item.periodicitat_mesos}`)}
                      />
                    </TableCell>
                    <TableCell>
                      {item.last_issued_date ? (
                        <>
                          {item.last_issued_date}
                          {item.last_issued_number && (
                            <Typography
                              variant="caption"
                              display="block"
                              color="text.secondary"
                              sx={{ fontFamily: 'monospace' }}
                            >
                              {item.last_issued_number}
                            </Typography>
                          )}
                        </>
                      ) : (
                        t('billing.monthlyGrid.none')
                      )}
                    </TableCell>
                    <TableCell align="right">{formatEur(item.base_imposable)}</TableCell>
                    <TableCell align="right">{formatEur(item.iva_import)}</TableCell>
                    <TableCell align="right">
                      <strong>{formatEur(item.total)}</strong>
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={item.fiscal_complete ? 'success' : 'warning'}
                        label={
                          item.fiscal_complete
                            ? t('billing.clients.fiscalComplete')
                            : t('billing.clients.fiscalIncomplete')
                        }
                      />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}

        <Box
          sx={{
            p: 1.5,
            borderTop: '1px solid',
            borderColor: 'divider',
            bgcolor: 'grey.50',
          }}
        >
          <Typography variant="body2">
            {t('billing.monthlyGrid.selectedSummary', {
              count: selected.length,
              total: formatEur(selectedTotal),
            })}
          </Typography>
        </Box>
      </Paper>
    </Container>
  )
}
