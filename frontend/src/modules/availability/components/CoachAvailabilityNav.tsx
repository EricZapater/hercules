import { Button, Stack } from '@mui/material'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useLocation } from 'react-router-dom'

export function CoachAvailabilityNav() {
  const { t } = useTranslation()
  const { pathname } = useLocation()

  const isWeeks = pathname === '/availability/weeks'
  const isMatrix = pathname.includes('/matrix')
  const isActivities = pathname === '/availability/activities'

  return (
    <Stack
      direction="row"
      spacing={1}
      sx={{ mb: 2.5, borderBottom: '1px solid', borderColor: 'divider', pb: 1.5 }}
      flexWrap="wrap"
      useFlexGap
    >
      <Button
        component={RouterLink}
        to="/availability/weeks"
        size="small"
        variant={isWeeks ? 'contained' : 'text'}
      >
        {t('availability.nav.weeks')}
      </Button>
      <Button
        component={RouterLink}
        to="/availability/matrix"
        size="small"
        variant={isMatrix ? 'contained' : 'text'}
      >
        {t('availability.nav.matrix')}
      </Button>
      <Button
        component={RouterLink}
        to="/availability/activities"
        size="small"
        variant={isActivities ? 'contained' : 'text'}
      >
        {t('availability.nav.activities')}
      </Button>
    </Stack>
  )
}
