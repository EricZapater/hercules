import { Alert, Box, Button, Container, Paper, Typography } from '@mui/material'
import { Component, type ErrorInfo, type ReactNode } from 'react'

interface Props {
  children: ReactNode
}

interface State {
  hasError: boolean
}

export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false }

  static getDerivedStateFromError(): State {
    return { hasError: true }
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    console.error('Unhandled render error:', error, info.componentStack)
  }

  private handleReload = (): void => {
    window.location.reload()
  }

  private handleGoHome = (): void => {
    this.setState({ hasError: false })
    window.location.assign('/')
  }

  render(): ReactNode {
    if (this.state.hasError) {
      return (
        <Box
          sx={{
            minHeight: '100vh',
            display: 'flex',
            alignItems: 'center',
            bgcolor: 'background.default',
            py: 6,
          }}
        >
          <Container maxWidth="sm">
            <Paper variant="outlined" sx={{ p: 4 }}>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                S&apos;ha produït un error inesperat
              </Typography>
              <Alert severity="error" sx={{ mb: 3 }}>
                Alguna cosa no ha anat bé en renderitzar aquesta pantalla. Pots recarregar la pàgina
                o tornar a l&apos;inici.
              </Alert>
              <Box sx={{ display: 'flex', gap: 1.5 }}>
                <Button variant="contained" onClick={this.handleReload}>
                  Recarregar
                </Button>
                <Button variant="outlined" onClick={this.handleGoHome}>
                  Anar a l&apos;inici
                </Button>
              </Box>
            </Paper>
          </Container>
        </Box>
      )
    }
    return this.props.children
  }
}

export function RouteErrorFallback() {
  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        bgcolor: 'background.default',
        py: 6,
      }}
    >
      <Container maxWidth="sm">
        <Paper variant="outlined" sx={{ p: 4 }}>
          <Typography variant="h6" fontWeight={700} gutterBottom>
            Error carregant la vista
          </Typography>
          <Alert severity="error" sx={{ mb: 3 }}>
            No s&apos;ha pogut carregar aquesta secció. Torna-ho a provar o recarrega la pàgina.
          </Alert>
          <Box sx={{ display: 'flex', gap: 1.5 }}>
            <Button variant="contained" onClick={() => window.location.reload()}>
              Recarregar
            </Button>
            <Button variant="outlined" onClick={() => window.location.assign('/')}>
              Anar a l&apos;inici
            </Button>
          </Box>
        </Paper>
      </Container>
    </Box>
  )
}
