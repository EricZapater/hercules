import {
  Box,
  FormControl,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  Typography,
} from '@mui/material'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

export interface BrandColorPreset {
  id: string
  labelKey: string
  primary: string
  secondary: string
}

export const BRAND_COLOR_PRESETS: BrandColorPreset[] = [
  {
    id: 'classic',
    labelKey: 'tenants.branding.presets.classic',
    primary: '#1e3a5f',
    secondary: '#0d9488',
  },
  {
    id: 'montseny',
    labelKey: 'tenants.branding.presets.montseny',
    primary: '#14532d',
    secondary: '#d97706',
  },
  {
    id: 'alpine',
    labelKey: 'tenants.branding.presets.alpine',
    primary: '#0f172a',
    secondary: '#0284c7',
  },
  {
    id: 'energy',
    labelKey: 'tenants.branding.presets.energy',
    primary: '#991b1b',
    secondary: '#f59e0b',
  },
  {
    id: 'ocean',
    labelKey: 'tenants.branding.presets.ocean',
    primary: '#1d4ed8',
    secondary: '#06b6d4',
  },
  {
    id: 'volcano',
    labelKey: 'tenants.branding.presets.volcano',
    primary: '#27272a',
    secondary: '#ea580c',
  },
  {
    id: 'royal',
    labelKey: 'tenants.branding.presets.royal',
    primary: '#4c1d95',
    secondary: '#db2777',
  },
]

const HEX_RE = /^#[0-9a-fA-F]{6}$/

function normalizeHex(value: string, fallback: string): string {
  const trimmed = value.trim()
  return HEX_RE.test(trimmed) ? trimmed.toLowerCase() : fallback
}

interface BrandColorPickerProps {
  primaryColor: string
  secondaryColor: string
  onChangePrimary: (color: string) => void
  onChangeSecondary: (color: string) => void
}

export function BrandColorPicker({
  primaryColor,
  secondaryColor,
  onChangePrimary,
  onChangeSecondary,
}: BrandColorPickerProps) {
  const { t } = useTranslation()
  const presetLabelId = useId()
  const primaryId = useId()
  const secondaryId = useId()

  const safePrimary = normalizeHex(primaryColor, '#1e3a5f')
  const safeSecondary = normalizeHex(secondaryColor, '#0d9488')

  const matchedPreset = BRAND_COLOR_PRESETS.find(
    (p) => p.primary === safePrimary && p.secondary === safeSecondary,
  )
  const selectedPresetId = matchedPreset?.id ?? 'custom'

  const handlePresetChange = (presetId: string) => {
    const preset = BRAND_COLOR_PRESETS.find((p) => p.id === presetId)
    if (!preset) return
    onChangePrimary(preset.primary)
    onChangeSecondary(preset.secondary)
  }

  return (
    <Stack spacing={2}>
      <FormControl fullWidth size="small">
        <InputLabel id={presetLabelId}>{t('tenants.branding.presetLabel')}</InputLabel>
        <Select
          labelId={presetLabelId}
          label={t('tenants.branding.presetLabel')}
          value={selectedPresetId}
          onChange={(e) => handlePresetChange(e.target.value)}
        >
          {BRAND_COLOR_PRESETS.map((preset) => (
            <MenuItem key={preset.id} value={preset.id}>
              <Stack direction="row" spacing={1.5} alignItems="center">
                <Stack direction="row" spacing={0.5} alignItems="center">
                  <Box
                    sx={{
                      width: 16,
                      height: 16,
                      borderRadius: '50%',
                      bgcolor: preset.primary,
                      border: '1px solid rgba(0,0,0,0.15)',
                    }}
                  />
                  <Box
                    sx={{
                      width: 16,
                      height: 16,
                      borderRadius: '50%',
                      bgcolor: preset.secondary,
                      border: '1px solid rgba(0,0,0,0.15)',
                    }}
                  />
                </Stack>
                <Typography variant="body2">{t(preset.labelKey)}</Typography>
              </Stack>
            </MenuItem>
          ))}
          <MenuItem value="custom">
            <Stack direction="row" spacing={1.5} alignItems="center">
              <Stack direction="row" spacing={0.5} alignItems="center">
                <Box
                  sx={{
                    width: 16,
                    height: 16,
                    borderRadius: '50%',
                    bgcolor: safePrimary,
                    border: '1px solid rgba(0,0,0,0.15)',
                  }}
                />
                <Box
                  sx={{
                    width: 16,
                    height: 16,
                    borderRadius: '50%',
                    bgcolor: safeSecondary,
                    border: '1px solid rgba(0,0,0,0.15)',
                  }}
                />
              </Stack>
              <Typography variant="body2">{t('tenants.branding.presets.custom')}</Typography>
            </Stack>
          </MenuItem>
        </Select>
      </FormControl>

      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
        <Paper
          component="label"
          htmlFor={primaryId}
          variant="outlined"
          sx={{
            flex: 1,
            p: 1.5,
            display: 'flex',
            alignItems: 'center',
            gap: 1.5,
            cursor: 'pointer',
            '&:hover': { borderColor: 'text.primary' },
          }}
        >
          <Box
            component="input"
            id={primaryId}
            type="color"
            aria-label={t('tenants.form.primaryColor')}
            value={safePrimary}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => onChangePrimary(e.target.value)}
            sx={{
              width: 40,
              height: 40,
              p: 0,
              border: 'none',
              borderRadius: 1,
              cursor: 'pointer',
              bgcolor: 'transparent',
              '&::-webkit-color-swatch-wrapper': { p: 0 },
              '&::-webkit-color-swatch': {
                border: '1px solid rgba(0,0,0,0.18)',
                borderRadius: '6px',
              },
            }}
          />
          <Box>
            <Typography variant="caption" color="text.secondary" display="block">
              {t('tenants.form.primaryColor')}
            </Typography>
            <Typography variant="body2" fontFamily="monospace" fontWeight={600}>
              {safePrimary.toUpperCase()}
            </Typography>
          </Box>
        </Paper>

        <Paper
          component="label"
          htmlFor={secondaryId}
          variant="outlined"
          sx={{
            flex: 1,
            p: 1.5,
            display: 'flex',
            alignItems: 'center',
            gap: 1.5,
            cursor: 'pointer',
            '&:hover': { borderColor: 'text.primary' },
          }}
        >
          <Box
            component="input"
            id={secondaryId}
            type="color"
            aria-label={t('tenants.form.secondaryColor')}
            value={safeSecondary}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) => onChangeSecondary(e.target.value)}
            sx={{
              width: 40,
              height: 40,
              p: 0,
              border: 'none',
              borderRadius: 1,
              cursor: 'pointer',
              bgcolor: 'transparent',
              '&::-webkit-color-swatch-wrapper': { p: 0 },
              '&::-webkit-color-swatch': {
                border: '1px solid rgba(0,0,0,0.18)',
                borderRadius: '6px',
              },
            }}
          />
          <Box>
            <Typography variant="caption" color="text.secondary" display="block">
              {t('tenants.form.secondaryColor')}
            </Typography>
            <Typography variant="body2" fontFamily="monospace" fontWeight={600}>
              {safeSecondary.toUpperCase()}
            </Typography>
          </Box>
        </Paper>
      </Stack>
    </Stack>
  )
}
