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
  Typography,
} from '@mui/material'
import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'

import { billingApi, type InvoiceDetail, type InvoiceSummary, type PaymentStatus } from '../api'
import { InvoicePrintView } from '../components/InvoicePrintView'

function formatEur(v: number): string {
  return `${v.toFixed(2).replace('.', ',')} €`
}

export function AthleteMyInvoicesView() {
  const { t } = useTranslation()
  const [items, setItems] = useState<InvoiceSummary[]>([])
  const [year, setYear] = useState<string>('')
  const [payFilter, setPayFilter] = useState<'' | PaymentStatus>('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [detail, setDetail] = useState<InvoiceDetail | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await billingApi.listMyInvoices({
        year: year ? Number(year) : undefined,
        estat_cobrament: payFilter || undefined,
        page: 1,
        page_size: 50,
      })
      setItems(res.items)
    } catch {
      setError(t('common.error'))
    } finally {
      setLoading(false)
    }
  }, [year, payFilter, t])

  useEffect(() => {
    void load()
  }, [load])

  const openDetail = async (id: string) => {
    try {
      const d = await billingApi.getMyInvoice(id)
      setDetail(d)
    } catch {
      setError(t('common.error'))
    }
  }

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        justifyContent="space-between"
        alignItems={{ xs: 'flex-start', sm: 'center' }}
        spacing={2}
        sx={{ mb: 2, '@media print': { display: 'none' } }}
      >
        <Box>
          <Typography variant="h4" fontWeight={700}>
            {t('billing.myInvoices.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('billing.myInvoices.subtitle')}
          </Typography>
        </Box>
        <Button component={RouterLink} to="/my/billing-profile" variant="outlined" size="small">
          {t('billing.myInvoices.updateFiscal')}
        </Button>
      </Stack>

      <Paper variant="outlined" sx={{ '@media print': { display: 'none' } }}>
        <Stack
          direction="row"
          spacing={1.5}
          sx={{ p: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <FormControl size="small" sx={{ minWidth: 140 }}>
            <InputLabel id="my-inv-year">{t('billing.myInvoices.year')}</InputLabel>
            <Select
              labelId="my-inv-year"
              label={t('billing.myInvoices.year')}
              value={year}
              onChange={(e) => setYear(e.target.value)}
            >
              <MenuItem value="">{t('billing.myInvoices.allYears')}</MenuItem>
              <MenuItem value="2026">2026</MenuItem>
              <MenuItem value="2025">2025</MenuItem>
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 160 }}>
            <InputLabel id="my-inv-pay">{t('billing.invoices.paymentStatus')}</InputLabel>
            <Select
              labelId="my-inv-pay"
              label={t('billing.invoices.paymentStatus')}
              value={payFilter}
              onChange={(e) => setPayFilter(e.target.value as '' | PaymentStatus)}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="pagada">{t('billing.invoices.paymentStatuses.pagada')}</MenuItem>
              <MenuItem value="pendent">{t('billing.invoices.paymentStatuses.pendent')}</MenuItem>
            </Select>
          </FormControl>
        </Stack>

        {loading ? (
          <Box sx={{ py: 6, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress />
          </Box>
        ) : error ? (
          <Box sx={{ p: 3 }}>
            <Alert severity="error">{error}</Alert>
          </Box>
        ) : items.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('billing.myInvoices.emptyTitle')}</Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('billing.invoices.number')}</TableCell>
                  <TableCell>{t('billing.invoices.issueDate')}</TableCell>
                  <TableCell>{t('billing.invoices.period')}</TableCell>
                  <TableCell>{t('billing.invoices.paymentStatus')}</TableCell>
                  <TableCell align="right">{t('billing.invoices.grandTotal')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((inv) => (
                  <TableRow key={inv.id}>
                    <TableCell sx={{ fontFamily: 'monospace', fontWeight: 700 }}>
                      {inv.numero_factura}
                    </TableCell>
                    <TableCell>{inv.data_emissio}</TableCell>
                    <TableCell>{inv.periode ?? '—'}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={inv.estat_cobrament === 'pagada' ? 'success' : 'warning'}
                        label={t(`billing.invoices.paymentStatuses.${inv.estat_cobrament}`)}
                      />
                    </TableCell>
                    <TableCell
                      align="right"
                      sx={{ fontWeight: 700, color: inv.total < 0 ? 'error.main' : 'inherit' }}
                    >
                      {formatEur(inv.total)}
                    </TableCell>
                    <TableCell align="right">
                      <Button size="small" onClick={() => void openDetail(inv.id)}>
                        {t('billing.myInvoices.viewDetail')}
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Paper>

      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} fullWidth maxWidth="md">
        <DialogTitle sx={{ '@media print': { display: 'none' } }}>
          {detail?.numero_factura}
        </DialogTitle>
        <DialogContent>{detail && <InvoicePrintView invoice={detail} />}</DialogContent>
        <DialogActions sx={{ '@media print': { display: 'none' } }}>
          <Button onClick={() => window.print()}>{t('billing.invoices.printPdf')}</Button>
          <Button onClick={() => setDetail(null)}>{t('common.cancel')}</Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
