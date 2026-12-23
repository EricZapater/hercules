import { Button, Stack } from '@mui/material'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, useLocation } from 'react-router-dom'

export function BillingSubNav() {
  const { t } = useTranslation()
  const { pathname } = useLocation()

  const links = [
    { to: '/billing/invoices', label: t('billing.nav.invoices') },
    { to: '/billing/monthly-grid', label: t('billing.nav.monthlyGrid') },
    { to: '/billing/clients', label: t('billing.nav.clients') },
    { to: '/billing/settings', label: t('billing.nav.settings') },
  ]

  return (
    <Stack
      direction="row"
      spacing={1}
      sx={{ flexWrap: 'wrap', '@media print': { display: 'none' } }}
    >
      {links.map((link) => {
        const active = pathname.startsWith(link.to)
        return (
          <Button
            key={link.to}
            component={RouterLink}
            to={link.to}
            size="small"
            variant={active ? 'contained' : 'outlined'}
          >
            {link.label}
          </Button>
        )
      })}
    </Stack>
  )
}
