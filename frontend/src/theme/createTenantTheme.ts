import { caES, enUS, esES } from '@mui/material/locale'
import { createTheme, type Theme } from '@mui/material/styles'

export interface TenantBrandingColors {
  primaryColor?: string
  secondaryColor?: string
  language?: string
}

const DEFAULT_PRIMARY = '#1e3a5f'
const DEFAULT_SECONDARY = '#0d9488'

const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/

function safeHex(color: string | undefined, fallback: string): string {
  if (color && HEX_COLOR_RE.test(color)) {
    return color
  }
  return fallback
}

function resolveMuiLocale(lang?: string) {
  const code = (lang || 'ca').slice(0, 2).toLowerCase()
  if (code === 'es') return esES
  if (code === 'en') return enUS
  return caES
}

export function createTenantTheme(branding?: TenantBrandingColors): Theme {
  const code = (branding?.language || 'ca').slice(0, 2).toLowerCase()
  const ofWord = code === 'en' ? 'of' : 'de'

  return createTheme(
    {
      palette: {
        primary: {
          main: safeHex(branding?.primaryColor, DEFAULT_PRIMARY),
        },
        secondary: {
          main: safeHex(branding?.secondaryColor, DEFAULT_SECONDARY),
        },
        background: {
          default: '#f8fafc',
          paper: '#ffffff',
        },
      },
      shape: {
        borderRadius: 10,
      },
      typography: {
        fontFamily: '"Inter", "Roboto", "Helvetica", "Arial", sans-serif',
      },
      components: {
        MuiTablePagination: {
          defaultProps: {
            labelDisplayedRows: ({ from, to, count }) =>
              `${from}–${to} ${ofWord} ${count !== -1 ? count : `> ${to}`}`,
          },
        },
      },
    },
    resolveMuiLocale(branding?.language),
  )
}
