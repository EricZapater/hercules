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
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import {
  billingApi,
  type BillingClient,
  type BillingClientInput,
  type FiscalIdType,
  type PaymentMethod,
} from '../api'
import { BillingSubNav } from '../components/BillingSubNav'

const FISCAL_ID_TYPES: FiscalIdType[] = ['NIF', 'NIE', 'CIF', 'Passaport', 'Altre']
const PAYMENT_METHODS: PaymentMethod[] = ['transferencia', 'sepa', 'targeta', 'efectiu']

function emptyClient(): BillingClientInput {
  return {
    nom_fiscal: '',
    tipus_id_fiscal: 'NIF',
    nif_cif: '',
    adreca: '',
    cp: '',
    poblacio: '',
    provincia: '',
    pais: 'ES',
    email: '',
    telefon: '',
    forma_pagament: 'transferencia',
    iban: null,
  }
}

export function BillingClientsView() {
  const { t } = useTranslation()
  const [items, setItems] = useState<BillingClient[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [tipus, setTipus] = useState<'' | 'atleta' | 'extern'>('')
  const [actiuFilter, setActiuFilter] = useState<'active' | 'inactive' | 'all'>('active')
  const [loading, setLoading] = useState(false)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<BillingClient | null>(null)
  const [form, setForm] = useState<BillingClientInput>(emptyClient())
  const [deactivateTarget, setDeactivateTarget] = useState<BillingClient | null>(null)

  const loadClients = useCallback(async () => {
    setLoading(true)
    try {
      const res = await billingApi.listClients({
        search: search.trim() || undefined,
        tipus: tipus || undefined,
        actiu: actiuFilter === 'active' ? true : actiuFilter === 'inactive' ? false : undefined,
        page,
        page_size: 20,
      })
      setItems(res.items)
      setTotal(res.total)
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    } finally {
      setLoading(false)
    }
  }, [search, tipus, actiuFilter, page, t])

  useEffect(() => {
    void loadClients()
  }, [loadClients])

  const openModal = (client?: BillingClient) => {
    setEditing(client ?? null)
    if (client) {
      setForm({
        nom_fiscal: client.nom_fiscal,
        tipus_id_fiscal: client.tipus_id_fiscal,
        nif_cif: client.nif_cif,
        adreca: client.adreca,
        cp: client.cp,
        poblacio: client.poblacio,
        provincia: client.provincia,
        pais: client.pais,
        email: client.email,
        telefon: client.telefon,
        forma_pagament: client.forma_pagament,
        iban: client.iban,
      })
    } else {
      setForm(emptyClient())
    }
    setModalOpen(true)
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    try {
      const payload = { ...form, iban: form.iban?.trim() || null }
      if (editing) await billingApi.updateClient(editing.id, payload)
      else await billingApi.createClient(payload)
      setModalOpen(false)
      setFeedback({ severity: 'success', text: t('billing.clients.saved') })
      await loadClients()
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

  const handleDeactivate = async () => {
    if (!deactivateTarget) return
    try {
      await billingApi.updateClientStatus(deactivateTarget.id, false, true)
      setDeactivateTarget(null)
      await loadClients()
    } catch {
      setFeedback({ severity: 'error', text: t('common.error') })
    }
  }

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
            {t('billing.clients.title')}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t('billing.clients.subtitle')}
          </Typography>
        </Box>
        <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
          <BillingSubNav />
          <Button variant="contained" size="small" onClick={() => openModal()}>
            + {t('billing.clients.newClient')}
          </Button>
        </Stack>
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
        >
          <TextField
            size="small"
            placeholder={t('billing.clients.searchPlaceholder')}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
            sx={{ minWidth: 240 }}
          />
          <FormControl size="small" sx={{ minWidth: 150 }}>
            <InputLabel id="bc-type-filter">{t('billing.clients.type')}</InputLabel>
            <Select
              labelId="bc-type-filter"
              label={t('billing.clients.type')}
              value={tipus}
              onChange={(e) => {
                setTipus(e.target.value as '' | 'atleta' | 'extern')
                setPage(1)
              }}
            >
              <MenuItem value="">{t('common.all')}</MenuItem>
              <MenuItem value="atleta">{t('billing.clients.athlete')}</MenuItem>
              <MenuItem value="extern">{t('billing.clients.extern')}</MenuItem>
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 150 }}>
            <InputLabel id="bc-status-filter">{t('common.status')}</InputLabel>
            <Select
              labelId="bc-status-filter"
              label={t('common.status')}
              value={actiuFilter}
              onChange={(e) => {
                setActiuFilter(e.target.value as 'active' | 'inactive' | 'all')
                setPage(1)
              }}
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
        ) : items.length === 0 ? (
          <Box sx={{ p: 5, textAlign: 'center' }}>
            <Typography fontWeight={600}>{t('billing.clients.emptyTitle')}</Typography>
          </Box>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('athletes.fiscal.nomFiscal')}</TableCell>
                  <TableCell>{t('billing.clients.type')}</TableCell>
                  <TableCell>{t('athletes.fiscal.nifCif')}</TableCell>
                  <TableCell>{t('athletes.fiscal.city')}</TableCell>
                  <TableCell>{t('athletes.detail.paymentMethod')}</TableCell>
                  <TableCell>{t('common.status')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((c) => (
                  <TableRow key={c.id}>
                    <TableCell>
                      <Typography variant="body2" fontWeight={600}>
                        {c.nom_fiscal}
                      </Typography>
                      {c.email && (
                        <Typography variant="caption" color="text.secondary">
                          {c.email}
                        </Typography>
                      )}
                    </TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={c.athlete_id ? 'info' : 'secondary'}
                        variant="outlined"
                        label={
                          c.athlete_id ? t('billing.clients.athlete') : t('billing.clients.extern')
                        }
                      />
                    </TableCell>
                    <TableCell>
                      {c.fiscal_complete ? (
                        <Typography variant="body2" sx={{ fontFamily: 'monospace' }}>
                          {c.nif_cif}
                        </Typography>
                      ) : (
                        <Chip
                          size="small"
                          color="warning"
                          label={t('billing.clients.fiscalIncomplete')}
                        />
                      )}
                    </TableCell>
                    <TableCell>{c.poblacio || '—'}</TableCell>
                    <TableCell>{t(`athletes.paymentMethods.${c.forma_pagament}`)}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        color={c.actiu ? 'success' : 'default'}
                        label={c.actiu ? t('common.active') : t('common.inactive')}
                      />
                    </TableCell>
                    <TableCell align="right">
                      <Stack direction="row" spacing={1} justifyContent="flex-end">
                        <Button size="small" onClick={() => openModal(c)}>
                          {t('common.edit')}
                        </Button>
                        {c.actiu ? (
                          <Button size="small" color="error" onClick={() => setDeactivateTarget(c)}>
                            {t('articles.deactivate')}
                          </Button>
                        ) : (
                          <Button
                            size="small"
                            onClick={() =>
                              void billingApi.updateClientStatus(c.id, true).then(loadClients)
                            }
                          >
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

      <Dialog open={modalOpen} onClose={() => setModalOpen(false)} fullWidth maxWidth="sm">
        <Box component="form" onSubmit={(e) => void handleSave(e)}>
          <DialogTitle>
            {editing ? t('billing.clients.editClient') : t('billing.clients.newClient')}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ pt: 1 }}>
              <TextField
                required
                label={t('athletes.fiscal.nomFiscal')}
                value={form.nom_fiscal}
                onChange={(e) => setForm({ ...form, nom_fiscal: e.target.value })}
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl fullWidth>
                  <InputLabel id="bc-id-type">{t('athletes.fiscal.idType')}</InputLabel>
                  <Select
                    labelId="bc-id-type"
                    label={t('athletes.fiscal.idType')}
                    value={form.tipus_id_fiscal}
                    onChange={(e) =>
                      setForm({ ...form, tipus_id_fiscal: e.target.value as FiscalIdType })
                    }
                  >
                    {FISCAL_ID_TYPES.map((ft) => (
                      <MenuItem key={ft} value={ft}>
                        {ft}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <TextField
                  fullWidth
                  label={t('athletes.fiscal.nifCif')}
                  value={form.nif_cif}
                  onChange={(e) => setForm({ ...form, nif_cif: e.target.value })}
                />
              </Stack>
              <TextField
                label={t('athletes.fiscal.address')}
                value={form.adreca}
                onChange={(e) => setForm({ ...form, adreca: e.target.value })}
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  fullWidth
                  label={t('athletes.fiscal.cp')}
                  value={form.cp}
                  onChange={(e) => setForm({ ...form, cp: e.target.value })}
                />
                <TextField
                  fullWidth
                  label={t('athletes.fiscal.city')}
                  value={form.poblacio}
                  onChange={(e) => setForm({ ...form, poblacio: e.target.value })}
                />
                <TextField
                  fullWidth
                  label={t('athletes.fiscal.country')}
                  value={form.pais}
                  onChange={(e) => setForm({ ...form, pais: e.target.value })}
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  fullWidth
                  label="Email"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                />
                <TextField
                  fullWidth
                  label={t('athletes.fiscal.phone')}
                  value={form.telefon}
                  onChange={(e) => setForm({ ...form, telefon: e.target.value })}
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl fullWidth>
                  <InputLabel id="bc-pay">{t('athletes.detail.paymentMethod')}</InputLabel>
                  <Select
                    labelId="bc-pay"
                    label={t('athletes.detail.paymentMethod')}
                    value={form.forma_pagament}
                    onChange={(e) =>
                      setForm({ ...form, forma_pagament: e.target.value as PaymentMethod })
                    }
                  >
                    {PAYMENT_METHODS.map((pm) => (
                      <MenuItem key={pm} value={pm}>
                        {t(`athletes.paymentMethods.${pm}`)}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <TextField
                  fullWidth
                  label={t('athletes.detail.iban')}
                  value={form.iban ?? ''}
                  onChange={(e) => setForm({ ...form, iban: e.target.value || null })}
                />
              </Stack>
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setModalOpen(false)}>{t('common.cancel')}</Button>
            <Button type="submit" variant="contained">
              {t('common.save')}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      <Dialog open={Boolean(deactivateTarget)} onClose={() => setDeactivateTarget(null)}>
        <DialogTitle>{t('articles.confirmDeactivateTitle')}</DialogTitle>
        <DialogContent>
          <Alert severity="warning">{t('billing.clients.confirmDeactivate')}</Alert>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeactivateTarget(null)}>{t('common.cancel')}</Button>
          <Button color="error" variant="contained" onClick={() => void handleDeactivate()}>
            {t('articles.confirmDeactivateBtn')}
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  )
}
