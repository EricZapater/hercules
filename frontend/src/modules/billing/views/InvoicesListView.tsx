import {
  Alert,
  Box,
  Button,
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
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import {
  billingApi,
  type InvoiceStatus,
  type InvoiceSummary,
  type InvoiceType,
  type PaymentStatus,
} from '../api'
import { BillingSubNav } from '../components/BillingSubNav'

function formatEur(v: number): string {
  return `${v.toFixed(2).replace('.', ',')} €`
}

export function InvoicesListView() {
  const { t } = useTranslation()
  const [items, setItems] = useState<InvoiceSummary[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [estat, setEstat] = useState<'' | InvoiceStatus>('')
  const [tipus, setTipus] = useState<'' | InvoiceType>('')
  const [cobrament, setCobrament] = useState<'' | PaymentStatus>('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await billingApi.listInvoices({
        search: search.trim() || undefined,
        estat: estat || undefined,
        tipus_factura: tipus || undefined,
        estat_cobrament: cobrament || undefined,
        page,
        page_size: 20,
      })
      setItems(res.items)
      setTotal(res.total)
    } catch {
      setError(t('common.error'))
    } finally {
      setLoading(false)
    }
  }, [search, estat, tipus, cobrament, page, t])

  useEffect(() => {
    void load()
  }, [load])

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
            {t('billing.invoices.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('billing.invoices.subtitle')}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
          <BillingSubNav />
          <Button
            component={RouterLink}
            to="/billing/invoices/new"
            variant="contained"
            size="small"
          >
            + {t('billing.invoices.newInvoice')}
          </Button>
        </Stack>
      </Stack>

      <Paper variant="outlined">
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <TextField
            size="small"
            placeholder={t('billing.invoices.searchPlaceholder')}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
            sx={{ minWidth: 220 }}
          />
          <FormControl size="small" sx={{ minWidth: 140 }}>
            <InputLabel id="inv-st">{t('billing.invoices.status')}</InputLabel>
            <Select
              labelId="inv-st"
              label={t('billing.invoices.status')}
              value={estat}
              onChange={(e) => {
                setEstat(e.target.value as '' | InvoiceStatus)
                setPage(1)
              }}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="esborrany">{t('billing.invoices.statuses.esborrany')}</MenuItem>
              <MenuItem value="emesa">{t('billing.invoices.statuses.emesa')}</MenuItem>
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 120 }}>
            <InputLabel id="inv-type">{t('billing.invoices.type')}</InputLabel>
            <Select
              labelId="inv-type"
              label={t('billing.invoices.type')}
              value={tipus}
              onChange={(e) => {
                setTipus(e.target.value as '' | InvoiceType)
                setPage(1)
              }}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="F1">F1</MenuItem>
              <MenuItem value="R1">R1</MenuItem>
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 140 }}>
            <InputLabel id="inv-pay">{t('billing.invoices.paymentStatus')}</InputLabel>
            <Select
              labelId="inv-pay"
              label={t('billing.invoices.paymentStatus')}
              value={cobrament}
              onChange={(e) => {
                setCobrament(e.target.value as '' | PaymentStatus)
                setPage(1)
              }}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="pendent">{t('billing.invoices.paymentStatuses.pendent')}</MenuItem>
              <MenuItem value="pagada">{t('billing.invoices.paymentStatuses.pagada')}</MenuItem>
              <MenuItem value="impagada">{t('billing.invoices.paymentStatuses.impagada')}</MenuItem>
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
                <Button color="inherit" size="small" onClick={() => void load()}>
                  {t('common.retry')}
                </Button>
              }
            >
              {error}
            </Alert>
          </Box>
        ) : items.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('billing.invoices.emptyTitle')}</Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('billing.invoices.number')}</TableCell>
                  <TableCell>{t('billing.invoices.type')}</TableCell>
                  <TableCell>{t('billing.invoices.client')}</TableCell>
                  <TableCell>{t('billing.invoices.issueDate')}</TableCell>
                  <TableCell>{t('billing.invoices.status')}</TableCell>
                  <TableCell>{t('billing.invoices.paymentStatus')}</TableCell>
                  <TableCell align="right">{t('billing.invoices.grandTotal')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((inv) => (
                  <TableRow key={inv.id}>
                    <TableCell sx={{ fontFamily: 'monospace', fontWeight: 700 }}>
                      {inv.numero_factura ?? (
                        <Chip size="small" label={t('billing.invoices.draftBadge')} />
                      )}
                      {inv.factura_origen_numero && (
                        <Typography variant="caption" display="block" color="text.secondary">
                          {inv.factura_origen_numero}
                        </Typography>
                      )}
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        variant="outlined"
                        color={inv.tipus_factura === 'R1' ? 'warning' : 'default'}
                        label={inv.tipus_factura}
                      />
                    </TableCell>
                    <TableCell>
                      <Typography variant="body2" fontWeight={600}>
                        {inv.client_nom_fiscal}
                      </Typography>
                      <Typography
                        variant="caption"
                        color="text.secondary"
                        sx={{ fontFamily: 'monospace' }}
                      >
                        {inv.client_nif_cif}
                      </Typography>
                    </TableCell>
                    <TableCell>{inv.data_emissio}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={inv.estat === 'emesa' ? 'success' : 'info'}
                        label={t(`billing.invoices.statuses.${inv.estat}`)}
                      />
                    </TableCell>
                    <TableCell>
                      {inv.estat === 'emesa' ? (
                        <Chip
                          size="small"
                          color={
                            inv.estat_cobrament === 'pagada'
                              ? 'success'
                              : inv.estat_cobrament === 'impagada'
                                ? 'error'
                                : 'warning'
                          }
                          label={t(`billing.invoices.paymentStatuses.${inv.estat_cobrament}`)}
                        />
                      ) : (
                        '—'
                      )}
                    </TableCell>
                    <TableCell
                      align="right"
                      sx={{
                        fontWeight: 700,
                        color: inv.total < 0 ? 'error.main' : 'inherit',
                      }}
                    >
                      {formatEur(inv.total)}
                    </TableCell>
                    <TableCell align="right">
                      <Button
                        component={RouterLink}
                        to={`/billing/invoices/${inv.id}`}
                        size="small"
                      >
                        {t('billing.myInvoices.viewDetail')}
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}

        <Stack direction="row" justifyContent="space-between" sx={{ p: 1.5 }}>
          <Typography variant="caption" color="text.secondary">
            {`${total}`}
          </Typography>
          <Stack direction="row" spacing={1}>
            <Button size="small" disabled={page <= 1} onClick={() => setPage(page - 1)}>
              {t('common.previous')}
            </Button>
            <Button size="small" disabled={page * 20 >= total} onClick={() => setPage(page + 1)}>
              {t('common.next')}
            </Button>
          </Stack>
        </Stack>
      </Paper>
    </Container>
  )
}
