import {
  Alert,
  Avatar,
  Box,
  Button,
  Chip,
  Container,
  FormControl,
  Grid,
  InputLabel,
  LinearProgress,
  MenuItem,
  Paper,
  Select,
  Stack,
  TextField,
  Typography,
} from '@mui/material'
import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { extractApiError } from '../../../api/client'
import { useAuthStore } from '../../auth/store'
import { tenantsApi, type Language } from '../api'

export function TenantBrandingView() {
  const { t } = useTranslation()
  const setTenantBranding = useAuthStore((s) => s.setTenantBranding)
  const initialTenant = useAuthStore((s) => s.user?.tenant)
  const fileInputRef = useRef<HTMLInputElement | null>(null)

  const [nomWeb, setNomWeb] = useState(initialTenant?.nom_web ?? '')
  const [nomComercial, setNomComercial] = useState(initialTenant?.nom_comercial ?? '')
  const [colorPrimari, setColorPrimari] = useState(initialTenant?.color_primari ?? '#1e3a5f')
  const [colorSecundari, setColorSecundari] = useState(initialTenant?.color_secundari ?? '#0d9488')
  const [idiomaDefecte, setIdiomaDefecte] = useState<Language>(
    initialTenant?.idioma_defecte ?? 'ca',
  )
  const [logoUrl, setLogoUrl] = useState<string | null>(initialTenant?.logo_url ?? null)
  const [removeLogo, setRemoveLogo] = useState(false)

  const [uploading, setUploading] = useState(false)
  const [msg, setMsg] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  useEffect(() => {
    void tenantsApi.getMyBranding().then((b) => {
      setNomWeb(b.nom_web)
      setNomComercial(b.nom_comercial)
      setColorPrimari(b.color_primari)
      setColorSecundari(b.color_secundari)
      setIdiomaDefecte(b.idioma_defecte)
      setLogoUrl(b.logo_url ?? null)
    })
  }, [])

  const handleFileChange = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    setMsg(null)
    setUploading(true)
    try {
      const res = await tenantsApi.uploadMyLogo(file)
      setLogoUrl(res.logo_url)
      setRemoveLogo(false)
      setTenantBranding({
        nom_web: nomWeb,
        nom_comercial: nomComercial,
        logo_url: res.logo_url,
        color_primari: colorPrimari,
        color_secundari: colorSecundari,
        idioma_defecte: idiomaDefecte,
      })
    } catch {
      setMsg({ type: 'error', text: t('tenants.branding.uploadError') })
    } finally {
      setUploading(false)
    }
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setMsg(null)
    try {
      const updated = await tenantsApi.updateMyBranding({
        nom_comercial: nomComercial,
        color_primari: colorPrimari,
        color_secundari: colorSecundari,
        idioma_defecte: idiomaDefecte,
        remove_logo: removeLogo,
      })
      setLogoUrl(updated.logo_url ?? null)
      setRemoveLogo(false)
      setTenantBranding(updated)
      setMsg({ type: 'success', text: t('tenants.branding.saved') })
    } catch (err) {
      setMsg({ type: 'error', text: extractApiError(err).message })
    }
  }

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Typography variant="h4" fontWeight={700} gutterBottom>
        {t('tenants.branding.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
        {t('tenants.branding.subtitle')}
      </Typography>

      <Grid container spacing={3}>
        <Grid item xs={12} md={7}>
          <Paper variant="outlined" sx={{ p: 3 }}>
            <Typography variant="h6" fontWeight={700} sx={{ mb: 2 }}>
              {t('tenants.branding.configTitle')}
            </Typography>
            <Box component="form" onSubmit={handleSubmit}>
              <Stack spacing={2.5}>
                <TextField
                  label={t('tenants.form.nomComercial')}
                  value={nomComercial}
                  onChange={(e) => setNomComercial(e.target.value)}
                  required
                  fullWidth
                />

                <Box>
                  <Typography variant="caption" fontWeight={600} display="block" sx={{ mb: 1 }}>
                    {t('tenants.branding.logoLabel')}
                  </Typography>
                  <Paper
                    variant="outlined"
                    sx={{ p: 2, borderStyle: 'dashed', bgcolor: 'background.default' }}
                  >
                    <Stack direction="row" spacing={2} alignItems="center">
                      <Avatar
                        src={!removeLogo ? (logoUrl ?? undefined) : undefined}
                        variant="rounded"
                        sx={{ width: 56, height: 56, bgcolor: colorSecundari }}
                      >
                        {(nomComercial || 'H').slice(0, 2).toUpperCase()}
                      </Avatar>
                      <Box>
                        <Stack direction="row" spacing={1}>
                          <input
                            ref={fileInputRef}
                            type="file"
                            hidden
                            accept="image/png,image/jpeg,image/webp"
                            onChange={(e) => void handleFileChange(e)}
                          />
                          <Button
                            variant="outlined"
                            size="small"
                            onClick={() => fileInputRef.current?.click()}
                          >
                            {t('tenants.branding.uploadLogo')}
                          </Button>
                          {logoUrl && !removeLogo && (
                            <Button
                              size="small"
                              color="error"
                              variant="outlined"
                              onClick={() => setRemoveLogo(true)}
                            >
                              {t('tenants.branding.removeLogo')}
                            </Button>
                          )}
                        </Stack>
                        <Typography
                          variant="caption"
                          color="text.secondary"
                          display="block"
                          sx={{ mt: 0.5 }}
                        >
                          {t('tenants.branding.logoHint')}
                        </Typography>
                      </Box>
                    </Stack>
                    {uploading && (
                      <Box sx={{ mt: 1.5 }}>
                        <Typography variant="caption" color="text.secondary">
                          {t('tenants.branding.uploading')}
                        </Typography>
                        <LinearProgress sx={{ mt: 0.5 }} />
                      </Box>
                    )}
                  </Paper>
                </Box>

                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <TextField
                    label={t('tenants.form.primaryColor')}
                    value={colorPrimari}
                    onChange={(e) => setColorPrimari(e.target.value)}
                    required
                    fullWidth
                  />
                  <TextField
                    label={t('tenants.form.secondaryColor')}
                    value={colorSecundari}
                    onChange={(e) => setColorSecundari(e.target.value)}
                    required
                    fullWidth
                  />
                </Stack>

                <FormControl fullWidth>
                  <InputLabel id="branding-lang-label">
                    {t('tenants.form.defaultLanguage')}
                  </InputLabel>
                  <Select
                    labelId="branding-lang-label"
                    label={t('tenants.form.defaultLanguage')}
                    value={idiomaDefecte}
                    onChange={(e) => setIdiomaDefecte(e.target.value as Language)}
                  >
                    <MenuItem value="ca">Català</MenuItem>
                    <MenuItem value="es">Español</MenuItem>
                    <MenuItem value="en">English</MenuItem>
                  </Select>
                </FormControl>

                {msg && <Alert severity={msg.type}>{msg.text}</Alert>}

                <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
                  <Button type="submit" variant="contained">
                    {t('tenants.branding.save')}
                  </Button>
                </Box>
              </Stack>
            </Box>
          </Paper>
        </Grid>

        <Grid item xs={12} md={5}>
          <Paper variant="outlined" sx={{ p: 3 }}>
            <Typography variant="h6" fontWeight={700} gutterBottom>
              {t('tenants.branding.previewTitle')}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
              {t('tenants.branding.previewDesc')}
            </Typography>
            <Paper variant="outlined" sx={{ overflow: 'hidden' }}>
              <Box sx={{ bgcolor: colorPrimari, color: '#fff', px: 2, py: 1.5 }}>
                <Typography fontWeight={700} fontSize={14}>
                  {nomComercial || t('app.name')}
                </Typography>
              </Box>
              <Box sx={{ p: 2.5 }}>
                <Chip
                  size="small"
                  label={t('tenants.branding.previewBadge')}
                  sx={{ bgcolor: colorSecundari, color: '#fff', mb: 1.5 }}
                />
                <Typography fontWeight={700} gutterBottom>
                  {t('tenants.branding.previewWelcome')}
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                  {t('tenants.branding.previewBody')}
                </Typography>
                <Button
                  variant="contained"
                  size="small"
                  sx={{ bgcolor: colorPrimari, '&:hover': { bgcolor: colorPrimari } }}
                >
                  {t('tenants.branding.previewBtn')}
                </Button>
              </Box>
            </Paper>

            {nomWeb && (
              <Paper variant="outlined" sx={{ p: 2, mt: 2, bgcolor: 'background.default' }}>
                <Typography variant="caption" fontWeight={700} display="block" gutterBottom>
                  {t('tenants.branding.publicLinkLabel')}
                </Typography>
                <Typography variant="caption" fontFamily="monospace">
                  {window.location.origin}/t/{nomWeb}/login
                </Typography>
              </Paper>
            )}
          </Paper>
        </Grid>
      </Grid>
    </Container>
  )
}
