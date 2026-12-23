import MenuIcon from '@mui/icons-material/Menu'
import {
  AppBar,
  Avatar,
  Box,
  Button,
  Chip,
  Divider,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemText,
  Stack,
  Toolbar,
  Typography,
} from '@mui/material'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink, Outlet, useLocation, useNavigate } from 'react-router-dom'

import { useAuthStore } from '../modules/auth/store'

interface NavItem {
  to: string
  label: string
  matchPrefix: string
}

export function AppShell() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const location = useLocation()
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const [drawerOpen, setDrawerOpen] = useState(false)

  if (!user) return null

  const brandName = user.tenant?.nom_comercial ?? t('app.name')
  const roleLabel =
    user.role === 'coach' && user.is_tenant_admin
      ? `${t('app.roles.coach')} · ${t('app.roles.club_admin')}`
      : t(`app.roles.${user.role}`)

  const navItems: NavItem[] = []
  if (user.role === 'platform_admin') {
    navItems.push({
      to: '/platform/tenants',
      label: t('app.nav.tenants'),
      matchPrefix: '/platform/tenants',
    })
  }
  if (user.role === 'coach') {
    navItems.push(
      { to: '/athletes', label: t('app.nav.athletes'), matchPrefix: '/athletes' },
      { to: '/availability/weeks', label: t('app.nav.availability'), matchPrefix: '/availability' },
      { to: '/forms', label: t('app.nav.forms'), matchPrefix: '/forms' },
      { to: '/academy/manage', label: t('app.nav.academy'), matchPrefix: '/academy' },
      { to: '/club', label: t('app.nav.club'), matchPrefix: '/club' },
    )
  }
  if (user.role === 'coach' && user.is_tenant_admin) {
    navItems.push(
      { to: '/articles', label: t('app.nav.articles'), matchPrefix: '/articles' },
      { to: '/billing/invoices', label: t('app.nav.billing'), matchPrefix: '/billing' },
      { to: '/tenant/coaches', label: t('app.nav.coaches'), matchPrefix: '/tenant/coaches' },
      { to: '/tenant/branding', label: t('app.nav.branding'), matchPrefix: '/tenant/branding' },
    )
  }
  if (user.role === 'athlete') {
    navItems.push(
      { to: '/availability', label: t('app.nav.availability'), matchPrefix: '/availability' },
      { to: '/academy', label: t('app.nav.academy'), matchPrefix: '/academy' },
      { to: '/club', label: t('app.nav.club'), matchPrefix: '/club' },
      { to: '/my/invoices', label: t('app.nav.myInvoices'), matchPrefix: '/my/invoices' },
      {
        to: '/my/billing-profile',
        label: t('app.nav.myBilling'),
        matchPrefix: '/my/billing-profile',
      },
    )
  }
  navItems.push({ to: '/profile', label: t('app.nav.profile'), matchPrefix: '/profile' })

  const isActive = (prefix: string) =>
    location.pathname === prefix || location.pathname.startsWith(`${prefix}/`)

  // Coach admin té 10 enllaços: mostrem menú compacte sota `lg` (1200px) i compactem padding a desktop
  const desktopBreakpoint = user.role === 'coach' && user.is_tenant_admin ? 'lg' : 'md'

  const handleLogout = async () => {
    setDrawerOpen(false)
    const nomWeb = user.tenant?.nom_web
    await logout()
    navigate(nomWeb ? `/t/${nomWeb}/login` : '/login', { replace: true })
  }

  return (
    <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppBar
        position="sticky"
        color="inherit"
        elevation={0}
        sx={{
          borderBottom: '1px solid',
          borderColor: 'divider',
          '@media print': { display: 'none' },
        }}
      >
        <Toolbar
          sx={{ justifyContent: 'space-between', gap: 1, minHeight: 56, px: { xs: 1.5, sm: 2 } }}
        >
          <Stack direction="row" spacing={1} alignItems="center" sx={{ minWidth: 0 }}>
            <IconButton
              aria-label="Obrir menú de navegació"
              edge="start"
              onClick={() => setDrawerOpen(true)}
              sx={{ display: { xs: 'inline-flex', [desktopBreakpoint]: 'none' } }}
            >
              <MenuIcon />
            </IconButton>

            <Stack
              direction="row"
              spacing={1}
              alignItems="center"
              sx={{ minWidth: 0, flexShrink: 0 }}
            >
              <Avatar
                src={user.tenant?.logo_url ?? undefined}
                variant="rounded"
                sx={{ width: 30, height: 30, fontSize: 12, bgcolor: 'primary.main', flexShrink: 0 }}
              >
                {brandName.slice(0, 2).toUpperCase()}
              </Avatar>
              <Typography
                fontWeight={700}
                color="primary"
                noWrap
                sx={{ maxWidth: { xs: 160, sm: 220, lg: 160, xl: 220 }, fontSize: '0.95rem' }}
              >
                {brandName}
              </Typography>
            </Stack>

            <Stack
              direction="row"
              spacing={0.25}
              sx={{
                display: { xs: 'none', [desktopBreakpoint]: 'flex' },
                alignItems: 'center',
                ml: 1,
              }}
            >
              {navItems.map((item) => {
                const active = isActive(item.matchPrefix)
                return (
                  <Button
                    key={item.to}
                    component={RouterLink}
                    to={item.to}
                    size="small"
                    variant="text"
                    sx={{
                      px: 1,
                      minWidth: 'auto',
                      whiteSpace: 'nowrap',
                      fontSize: '0.8rem',
                      fontWeight: active ? 700 : 500,
                      bgcolor: active ? 'action.selected' : 'transparent',
                    }}
                  >
                    {item.label}
                  </Button>
                )
              })}
            </Stack>
          </Stack>

          <Stack direction="row" spacing={1} alignItems="center" sx={{ flexShrink: 0 }}>
            <Chip
              size="small"
              label={roleLabel}
              variant="outlined"
              sx={{ display: { xs: 'none', xl: 'inline-flex' }, maxWidth: 220 }}
            />
            <Button
              size="small"
              variant="outlined"
              onClick={() => void handleLogout()}
              sx={{ whiteSpace: 'nowrap', px: 1.25 }}
            >
              {t('app.logout')}
            </Button>
          </Stack>
        </Toolbar>
      </AppBar>

      <Drawer anchor="left" open={drawerOpen} onClose={() => setDrawerOpen(false)}>
        <Box sx={{ width: 270, display: 'flex', flexDirection: 'column', height: '100%' }}>
          <Box sx={{ p: 2 }}>
            <Stack direction="row" spacing={1.25} alignItems="center" sx={{ mb: 1 }}>
              <Avatar
                src={user.tenant?.logo_url ?? undefined}
                variant="rounded"
                sx={{ width: 32, height: 32, fontSize: 13, bgcolor: 'primary.main' }}
              >
                {brandName.slice(0, 2).toUpperCase()}
              </Avatar>
              <Typography fontWeight={700} color="primary" noWrap>
                {brandName}
              </Typography>
            </Stack>
            <Chip size="small" label={roleLabel} variant="outlined" />
          </Box>
          <Divider />
          <List sx={{ flex: 1, py: 1 }}>
            {navItems.map((item) => {
              const active = isActive(item.matchPrefix)
              return (
                <ListItemButton
                  key={item.to}
                  component={RouterLink}
                  to={item.to}
                  selected={active}
                  onClick={() => setDrawerOpen(false)}
                >
                  <ListItemText
                    primary={item.label}
                    primaryTypographyProps={{ fontWeight: active ? 700 : 400 }}
                  />
                </ListItemButton>
              )
            })}
          </List>
          <Divider />
          <Box sx={{ p: 2 }}>
            <Button fullWidth variant="outlined" onClick={() => void handleLogout()}>
              {t('app.logout')}
            </Button>
          </Box>
        </Box>
      </Drawer>

      <Outlet />
    </Box>
  )
}
