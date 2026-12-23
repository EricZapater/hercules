import { Box, CircularProgress, CssBaseline, ThemeProvider } from '@mui/material'
import { Suspense, useEffect, useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { RouterProvider } from 'react-router-dom'

import { ErrorBoundary } from './components/ErrorBoundary'
import { useAuthStore } from './modules/auth/store'
import { router } from './router'
import { createTenantTheme } from './theme/createTenantTheme'

export function App() {
  const { i18n } = useTranslation()
  const initialize = useAuthStore((s) => s.initialize)
  const userTenant = useAuthStore((s) => s.user?.tenant)
  const publicBranding = useAuthStore((s) => s.publicBranding)

  useEffect(() => {
    void initialize()
  }, [initialize])

  const activeBranding = userTenant ?? publicBranding
  const theme = useMemo(
    () =>
      createTenantTheme({
        primaryColor: activeBranding?.color_primari,
        secondaryColor: activeBranding?.color_secundari,
        language: i18n.language,
      }),
    [activeBranding?.color_primari, activeBranding?.color_secundari, i18n.language],
  )

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <ErrorBoundary>
        <Suspense
          fallback={
            <Box
              sx={{
                minHeight: '100vh',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <CircularProgress />
            </Box>
          }
        >
          <RouterProvider router={router} />
        </Suspense>
      </ErrorBoundary>
    </ThemeProvider>
  )
}

export default App
