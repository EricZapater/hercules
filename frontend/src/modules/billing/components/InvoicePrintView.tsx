import {
  Avatar,
  Box,
  Divider,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography,
} from '@mui/material'
import { useTranslation } from 'react-i18next'

import type { InvoiceDetail } from '../api'

function formatEur(value: number): string {
  return `${value.toFixed(2).replace('.', ',')} €`
}

export function InvoicePrintView({ invoice }: { invoice: InvoiceDetail }) {
  const { t } = useTranslation()
  const emissor = invoice.emissor_snapshot
  const client = invoice.client_snapshot

  return (
    <Paper
      variant="outlined"
      sx={{
        p: 4,
        maxWidth: 820,
        mx: 'auto',
        bgcolor: 'common.white',
        '@media print': { border: 'none', boxShadow: 'none', p: 0, maxWidth: '100%' },
      }}
    >
      <Stack
        direction="row"
        justifyContent="space-between"
        alignItems="flex-start"
        sx={{ pb: 2, mb: 2, borderBottom: '2px solid', borderColor: 'primary.main' }}
      >
        <Stack direction="row" spacing={1.5} alignItems="center">
          <Avatar
            src={emissor?.logo_url ?? undefined}
            variant="rounded"
            sx={{ width: 48, height: 48, bgcolor: 'primary.main', fontWeight: 700 }}
          >
            {(emissor?.rao_social ?? 'H').slice(0, 2).toUpperCase()}
          </Avatar>
          <Box>
            <Typography variant="h6" fontWeight={700} color="primary">
              {emissor?.rao_social ?? '—'}
            </Typography>
            <Typography variant="caption" display="block">
              {emissor?.nif_cif ? `NIF/CIF: ${emissor.nif_cif}` : ''}
            </Typography>
            <Typography variant="caption" display="block">
              {[emissor?.adreca, emissor?.cp, emissor?.poblacio, emissor?.provincia]
                .filter(Boolean)
                .join(' · ')}
            </Typography>
            <Typography variant="caption" display="block">
              {[emissor?.email_administracio, emissor?.telefon].filter(Boolean).join(' · ')}
            </Typography>
          </Box>
        </Stack>
        <Box sx={{ textAlign: 'right' }}>
          <Typography variant="h6" fontWeight={800} color="primary">
            {invoice.numero_factura ?? t('billing.invoices.draftBadge')}
          </Typography>
          <Typography variant="caption" display="block">
            {`${t('billing.invoices.type')}: ${invoice.tipus_factura}`}
          </Typography>
          <Typography variant="caption" display="block">
            {`${t('billing.invoices.issueDate')}: ${invoice.data_emissio}`}
          </Typography>
          {invoice.data_venciment && (
            <Typography variant="caption" display="block">
              {`${t('billing.invoices.dueDate')}: ${invoice.data_venciment}`}
            </Typography>
          )}
          {invoice.factura_origen_numero && (
            <Typography variant="caption" display="block">
              {`${t('billing.invoices.originInvoice')}: ${invoice.factura_origen_numero}`}
            </Typography>
          )}
        </Box>
      </Stack>

      <Stack direction="row" justifyContent="space-between" sx={{ mb: 2.5 }} spacing={2}>
        <Box>
          <Typography variant="caption" color="text.secondary" fontWeight={700}>
            {t('billing.invoices.client').toUpperCase()}
          </Typography>
          <Typography variant="body2" fontWeight={700}>
            {client?.nom_fiscal ?? invoice.client_nom_fiscal}
          </Typography>
          <Typography variant="caption" display="block">
            {`${client?.tipus_id_fiscal ?? 'NIF'}: ${client?.nif_cif ?? invoice.client_nif_cif}`}
          </Typography>
          <Typography variant="caption" display="block">
            {[client?.adreca, client?.cp, client?.poblacio, client?.provincia, client?.pais]
              .filter(Boolean)
              .join(' · ')}
          </Typography>
        </Box>
        <Box sx={{ textAlign: 'right' }}>
          <Typography variant="caption" color="text.secondary" fontWeight={700}>
            {t('billing.invoices.paymentMethod').toUpperCase()}
          </Typography>
          <Typography variant="body2">
            {t(`athletes.paymentMethods.${invoice.forma_pagament}`)}
          </Typography>
          {emissor?.iban_principal && (
            <Typography variant="caption" display="block" sx={{ fontFamily: 'monospace' }}>
              {emissor.iban_principal}
            </Typography>
          )}
        </Box>
      </Stack>

      <Table size="small" sx={{ mb: 2 }}>
        <TableHead>
          <TableRow>
            <TableCell>{t('billing.invoices.description')}</TableCell>
            <TableCell align="right">{t('billing.invoices.quantity')}</TableCell>
            <TableCell align="right">{t('billing.invoices.unitPrice')}</TableCell>
            <TableCell align="right">{t('billing.invoices.vatPct')}</TableCell>
            <TableCell align="right">{t('billing.invoices.lineTotal')}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {invoice.lines.map((line) => (
            <TableRow key={line.id}>
              <TableCell>
                {line.descripcio}
                {line.causa_exempcio && (
                  <Typography variant="caption" display="block" color="text.secondary">
                    {line.causa_exempcio}
                  </Typography>
                )}
              </TableCell>
              <TableCell align="right">{line.quantitat}</TableCell>
              <TableCell align="right">{formatEur(line.preu_unitari)}</TableCell>
              <TableCell align="right">{line.iva_percentatge.toFixed(2)} %</TableCell>
              <TableCell align="right">{formatEur(line.total_linia)}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Stack direction="row" justifyContent="space-between" alignItems="flex-end" spacing={2}>
        <Box
          data-testid="verifactu-qr-block"
          sx={{
            width: 120,
            minHeight: 120,
            border: '1px dashed',
            borderColor: 'divider',
            borderRadius: 1,
            p: 1,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            textAlign: 'center',
            bgcolor: 'grey.50',
          }}
        >
          <Typography variant="caption" fontWeight={700}>
            {t('billing.invoices.qrPlaceholder')}
          </Typography>
          {invoice.verifactu.qr_data && (
            <Typography variant="caption" sx={{ wordBreak: 'break-all', mt: 0.5 }}>
              {invoice.verifactu.qr_data}
            </Typography>
          )}
        </Box>

        <Box sx={{ minWidth: 260 }}>
          {invoice.iva_breakdown.map((b) => (
            <Stack
              key={`${b.iva_percentatge}-${b.causa_exempcio}`}
              direction="row"
              justifyContent="space-between"
            >
              <Typography variant="caption">
                {`${t('billing.invoices.baseTotal')} (${b.iva_percentatge}%): ${formatEur(b.base)}`}
              </Typography>
              <Typography variant="caption">{formatEur(b.quota_iva)}</Typography>
            </Stack>
          ))}
          <Divider sx={{ my: 1 }} />
          <Stack direction="row" justifyContent="space-between">
            <Typography variant="body2">{t('billing.invoices.baseTotal')}</Typography>
            <Typography variant="body2" fontWeight={600}>
              {formatEur(invoice.base_imposable)}
            </Typography>
          </Stack>
          <Stack direction="row" justifyContent="space-between">
            <Typography variant="body2">{t('billing.invoices.vatTotal')}</Typography>
            <Typography variant="body2" fontWeight={600}>
              {formatEur(invoice.total_iva)}
            </Typography>
          </Stack>
          <Divider sx={{ my: 1 }} />
          <Stack direction="row" justifyContent="space-between">
            <Typography variant="subtitle1" fontWeight={800} color="primary">
              {t('billing.invoices.grandTotal')}
            </Typography>
            <Typography
              variant="subtitle1"
              fontWeight={800}
              color={invoice.total < 0 ? 'error.main' : 'primary'}
            >
              {formatEur(invoice.total)}
            </Typography>
          </Stack>
        </Box>
      </Stack>

      {(emissor?.peu_legal || invoice.causa_exempcio) && (
        <Box sx={{ mt: 3, pt: 1.5, borderTop: '1px solid', borderColor: 'divider' }}>
          {invoice.causa_exempcio && (
            <Typography variant="caption" display="block" color="text.secondary">
              {`${t('billing.invoices.exemption')}: ${invoice.causa_exempcio}`}
            </Typography>
          )}
          {emissor?.peu_legal && (
            <Typography variant="caption" display="block" color="text.secondary">
              {emissor.peu_legal}
            </Typography>
          )}
        </Box>
      )}
    </Paper>
  )
}
