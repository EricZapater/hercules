import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  CircularProgress,
  Container,
  FormControl,
  Grid2,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { isAxiosError } from 'axios'
import { type FormEvent, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  athletesApi,
  type AthleteFiscalData,
  type AthleteSelfBillingProfile,
  type FiscalIdType,
} from '../api'

const FISCAL_ID_TYPES: FiscalIdType[] = ['NIF', 'NIE', 'CIF', 'Passaport', 'Altre']

function formatBirthDate(value?: string | null): string {
  if (!value) return '—'
  const [y, m, d] = value.split('-')
  if (!y || !m || !d) return value
  return `${d}/${m}/${y}`
}

export function AthleteMyBillingProfileView() {
  const { t } = useTranslation()
  const [profile, setProfile] = useState<AthleteSelfBillingProfile | null>(null)
  const [fiscal, setFiscal] = useState<AthleteFiscalData>({
    nom_fiscal: '',
    tipus_id_fiscal: 'NIF',
    nif_cif: '',
    adreca: '',
    cp: '',
    poblacio: '',
    provincia: '',
    pais: 'ES',
    telefon: '',
  })
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState(false)
  const [saving, setSaving] = useState(false)
  const [feedback, setFeedback] = useState<{ severity: 'success' | 'error'; text: string } | null>(
    null,
  )
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  useEffect(() => {
    let active = true
    athletesApi
      .getMyBillingProfile()
      .then((res) => {
        if (!active) return
        setProfile(res)
        setFiscal(res.fiscal)
        setLoading(false)
      })
      .catch(() => {
        if (!active) return
        setLoadError(true)
        setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setFeedback(null)
    setFieldErrors({})
    try {
      const updated = await athletesApi.updateMyBillingProfile({ fiscal })
      setProfile(updated)
      setFiscal(updated.fiscal)
      setFeedback({ severity: 'success', text: t('athletes.selfBilling.saved') })
    } catch (err) {
      if (isAxiosError(err) && err.response?.status === 400) {
        const fields =
          (err.response.data?.error as { fields?: Record<string, string> } | undefined)?.fields ??
          {}
        setFieldErrors(fields)
        setFeedback({ severity: 'error', text: t('athletes.selfBilling.error') })
      } else {
        setFeedback({ severity: 'error', text: t('common.error') })
      }
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <Container maxWidth="md" sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress />
      </Container>
    )
  }

  if (loadError || !profile) {
    return (
      <Container maxWidth="md" sx={{ py: 4 }}>
        <Alert severity="error">{t('athletes.selfBilling.loadError')}</Alert>
      </Container>
    )
  }

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Typography variant="h4" fontWeight={700} gutterBottom>
        {t('athletes.selfBilling.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
        {t('athletes.selfBilling.subtitle')}
      </Typography>

      <Stack spacing={3}>
        <Card variant="outlined">
          <CardContent>
            <Typography variant="h6" fontWeight={600} gutterBottom>
              {t('athletes.selfBilling.summaryTitle')}
            </Typography>
            <Grid2 container spacing={2} sx={{ mt: 0.5 }}>
              <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
                <Typography variant="caption" color="text.secondary">
                  {t('athletes.selfBilling.assignedCoach')}
                </Typography>
                <Typography fontWeight={600}>{profile.coach_nom}</Typography>
              </Grid2>
              <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
                <Typography variant="caption" color="text.secondary">
                  {t('athletes.selfBilling.birthDate')}
                </Typography>
                <Typography fontWeight={600}>{formatBirthDate(profile.data_naixement)}</Typography>
              </Grid2>
              <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
                <Typography variant="caption" color="text.secondary">
                  {t('athletes.selfBilling.paymentMethod')}
                </Typography>
                <Typography fontWeight={600}>
                  {t(`athletes.paymentMethods.${profile.forma_pagament}`)}
                </Typography>
              </Grid2>
              <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
                <Typography variant="caption" color="text.secondary">
                  {t('athletes.selfBilling.billingStatus')}
                </Typography>
                <Typography
                  fontWeight={600}
                  color={profile.pausat_facturacio ? 'warning.main' : 'success.main'}
                >
                  {profile.pausat_facturacio
                    ? t('athletes.selfBilling.billingPaused')
                    : t('athletes.selfBilling.billingActive')}
                </Typography>
              </Grid2>
            </Grid2>
          </CardContent>
        </Card>

        <Card variant="outlined">
          <CardContent>
            <Box component="form" onSubmit={(e) => void handleSubmit(e)}>
              <Typography variant="h6" fontWeight={600}>
                {t('athletes.selfBilling.fiscalTitle')}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                {t('athletes.selfBilling.fiscalDesc')}
              </Typography>

              <Stack spacing={2}>
                {feedback && <Alert severity={feedback.severity}>{feedback.text}</Alert>}

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.nomFiscal')}
                    value={fiscal.nom_fiscal}
                    onChange={(e) => setFiscal({ ...fiscal, nom_fiscal: e.target.value })}
                    error={Boolean(fieldErrors['fiscal.nom_fiscal'])}
                    helperText={fieldErrors['fiscal.nom_fiscal']}
                  />
                  <FormControl fullWidth>
                    <InputLabel id="self-fiscal-id-type-label">
                      {t('athletes.fiscal.idType')}
                    </InputLabel>
                    <Select
                      labelId="self-fiscal-id-type-label"
                      label={t('athletes.fiscal.idType')}
                      value={fiscal.tipus_id_fiscal}
                      onChange={(e) =>
                        setFiscal({ ...fiscal, tipus_id_fiscal: e.target.value as FiscalIdType })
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
                    value={fiscal.nif_cif}
                    onChange={(e) => setFiscal({ ...fiscal, nif_cif: e.target.value })}
                    error={Boolean(fieldErrors['fiscal.nif_cif'])}
                    helperText={fieldErrors['fiscal.nif_cif']}
                  />
                </Stack>

                <TextField
                  fullWidth
                  label={t('athletes.fiscal.address')}
                  value={fiscal.adreca}
                  onChange={(e) => setFiscal({ ...fiscal, adreca: e.target.value })}
                />

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.cp')}
                    value={fiscal.cp}
                    onChange={(e) => setFiscal({ ...fiscal, cp: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.city')}
                    value={fiscal.poblacio}
                    onChange={(e) => setFiscal({ ...fiscal, poblacio: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.province')}
                    value={fiscal.provincia}
                    onChange={(e) => setFiscal({ ...fiscal, provincia: e.target.value })}
                  />
                </Stack>

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.country')}
                    value={fiscal.pais}
                    onChange={(e) => setFiscal({ ...fiscal, pais: e.target.value })}
                  />
                  <TextField
                    fullWidth
                    label={t('athletes.fiscal.phone')}
                    value={fiscal.telefon}
                    onChange={(e) => setFiscal({ ...fiscal, telefon: e.target.value })}
                    error={Boolean(fieldErrors['fiscal.telefon'])}
                    helperText={
                      fieldErrors['fiscal.telefon'] ? t('athletes.fiscal.invalidPhone') : undefined
                    }
                  />
                </Stack>

                <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
                  <Button type="submit" variant="contained" disabled={saving}>
                    {t('athletes.selfBilling.save')}
                  </Button>
                </Box>
              </Stack>
            </Box>
          </CardContent>
        </Card>
      </Stack>
    </Container>
  )
}
