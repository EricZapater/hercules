import { Box, CircularProgress } from '@mui/material'
import { type ComponentType, lazy, type ReactNode } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'

import { AppShell } from '../components/AppShell'
import { RouteErrorFallback } from '../components/ErrorBoundary'
import { useAuthStore } from '../modules/auth/store'

function lazyNamed<T extends Record<string, unknown>, K extends keyof T>(
  loader: () => Promise<T>,
  key: K,
) {
  return lazy(async () => ({ default: (await loader())[key] as ComponentType }))
}

const AcademyCatalogView = lazyNamed(
  () => import('../modules/academy/views/AcademyCatalogView'),
  'AcademyCatalogView',
)
const AcademyLessonDetailView = lazyNamed(
  () => import('../modules/academy/views/AcademyLessonDetailView'),
  'AcademyLessonDetailView',
)
const AcademyLessonEditorView = lazyNamed(
  () => import('../modules/academy/views/AcademyLessonEditorView'),
  'AcademyLessonEditorView',
)
const AcademyLessonProgressView = lazyNamed(
  () => import('../modules/academy/views/AcademyLessonProgressView'),
  'AcademyLessonProgressView',
)
const AcademyManageListView = lazyNamed(
  () => import('../modules/academy/views/AcademyManageListView'),
  'AcademyManageListView',
)
const ArticlesListView = lazyNamed(
  () => import('../modules/articles/views/ArticlesListView'),
  'ArticlesListView',
)
const AthleteCreateView = lazyNamed(
  () => import('../modules/athletes/views/AthleteCreateView'),
  'AthleteCreateView',
)
const AthleteDetailView = lazyNamed(
  () => import('../modules/athletes/views/AthleteDetailView'),
  'AthleteDetailView',
)
const AthleteMyBillingProfileView = lazyNamed(
  () => import('../modules/athletes/views/AthleteMyBillingProfileView'),
  'AthleteMyBillingProfileView',
)
const AthletesListView = lazyNamed(
  () => import('../modules/athletes/views/AthletesListView'),
  'AthletesListView',
)
const ActivitiesCatalogView = lazyNamed(
  () => import('../modules/availability/views/ActivitiesCatalogView'),
  'ActivitiesCatalogView',
)
const AthleteTemplatesView = lazyNamed(
  () => import('../modules/availability/views/AthleteTemplatesView'),
  'AthleteTemplatesView',
)
const AthleteWeekCalendarView = lazyNamed(
  () => import('../modules/availability/views/AthleteWeekCalendarView'),
  'AthleteWeekCalendarView',
)
const CoachMatrixView = lazyNamed(
  () => import('../modules/availability/views/CoachMatrixView'),
  'CoachMatrixView',
)
const WeeksListView = lazyNamed(
  () => import('../modules/availability/views/WeeksListView'),
  'WeeksListView',
)
const ForceChangePasswordView = lazyNamed(
  () => import('../modules/auth/views/ForceChangePasswordView'),
  'ForceChangePasswordView',
)
const ForgotPasswordView = lazyNamed(
  () => import('../modules/auth/views/ForgotPasswordView'),
  'ForgotPasswordView',
)
const LoginView = lazyNamed(() => import('../modules/auth/views/LoginView'), 'LoginView')
const ProfileView = lazyNamed(() => import('../modules/auth/views/ProfileView'), 'ProfileView')
const ResetPasswordView = lazyNamed(
  () => import('../modules/auth/views/ResetPasswordView'),
  'ResetPasswordView',
)
const VerifyEmailChangeView = lazyNamed(
  () => import('../modules/auth/views/VerifyEmailChangeView'),
  'VerifyEmailChangeView',
)
const AthleteMyInvoicesView = lazyNamed(
  () => import('../modules/billing/views/AthleteMyInvoicesView'),
  'AthleteMyInvoicesView',
)
const BillingClientsView = lazyNamed(
  () => import('../modules/billing/views/BillingClientsView'),
  'BillingClientsView',
)
const BillingMonthlyGridView = lazyNamed(
  () => import('../modules/billing/views/BillingMonthlyGridView'),
  'BillingMonthlyGridView',
)
const BillingSettingsView = lazyNamed(
  () => import('../modules/billing/views/BillingSettingsView'),
  'BillingSettingsView',
)
const InvoiceFormDetailView = lazyNamed(
  () => import('../modules/billing/views/InvoiceFormDetailView'),
  'InvoiceFormDetailView',
)
const InvoicesListView = lazyNamed(
  () => import('../modules/billing/views/InvoicesListView'),
  'InvoicesListView',
)
const ClubEventDetailView = lazyNamed(
  () => import('../modules/club/views/ClubEventDetailView'),
  'ClubEventDetailView',
)
const ClubEventEditorView = lazyNamed(
  () => import('../modules/club/views/ClubEventEditorView'),
  'ClubEventEditorView',
)
const ClubEventsListView = lazyNamed(
  () => import('../modules/club/views/ClubEventsListView'),
  'ClubEventsListView',
)
const FormBuilderView = lazyNamed(
  () => import('../modules/forms/views/FormBuilderView'),
  'FormBuilderView',
)
const FormPublicView = lazyNamed(
  () => import('../modules/forms/views/FormPublicView'),
  'FormPublicView',
)
const FormResponsesView = lazyNamed(
  () => import('../modules/forms/views/FormResponsesView'),
  'FormResponsesView',
)
const FormsListView = lazyNamed(
  () => import('../modules/forms/views/FormsListView'),
  'FormsListView',
)
const TenantBrandingView = lazyNamed(
  () => import('../modules/tenants/views/TenantBrandingView'),
  'TenantBrandingView',
)
const TenantCoachesView = lazyNamed(
  () => import('../modules/tenants/views/TenantCoachesView'),
  'TenantCoachesView',
)
const TenantsListView = lazyNamed(
  () => import('../modules/tenants/views/TenantsListView'),
  'TenantsListView',
)

export function RequireAuthGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  const isInitialized = useAuthStore((s) => s.isInitialized)

  if (!isInitialized) {
    return (
      <Box
        sx={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
      >
        <CircularProgress />
      </Box>
    )
  }
  if (!user) {
    return <Navigate to="/login" replace />
  }
  if (user.must_change_password) {
    return <Navigate to="/force-change-password" replace />
  }
  return <>{children}</>
}

export function RequireForceChangeGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  const isInitialized = useAuthStore((s) => s.isInitialized)
  if (!isInitialized) return null
  if (!user) return <Navigate to="/login" replace />
  if (!user.must_change_password) return <Navigate to="/" replace />
  return <>{children}</>
}

export function RequirePlatformAdminGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  if (!user || user.role !== 'platform_admin') return <Navigate to="/" replace />
  return <>{children}</>
}

export function RequireTenantAdminGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  if (!user || user.role !== 'coach' || !user.is_tenant_admin) return <Navigate to="/" replace />
  return <>{children}</>
}

export function RequireCoachGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  if (!user || user.role !== 'coach') return <Navigate to="/" replace />
  return <>{children}</>
}

export function RequireAthleteGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  if (!user || user.role !== 'athlete') return <Navigate to="/" replace />
  return <>{children}</>
}

export function RequireTenantUserGuard({ children }: { children: ReactNode }) {
  const user = useAuthStore((s) => s.user)
  if (!user || (user.role !== 'coach' && user.role !== 'athlete')) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}

export function AvailabilityIndexRoute() {
  const user = useAuthStore((s) => s.user)
  if (user?.role === 'athlete') return <AthleteWeekCalendarView />
  if (user?.role === 'coach') return <Navigate to="/availability/weeks" replace />
  return <Navigate to="/" replace />
}

export function AcademyIndexRoute() {
  const user = useAuthStore((s) => s.user)
  if (user?.role === 'athlete') return <AcademyCatalogView />
  if (user?.role === 'coach') return <Navigate to="/academy/manage" replace />
  return <Navigate to="/" replace />
}

export function HomeRedirect() {
  const user = useAuthStore((s) => s.user)
  if (!user) return <Navigate to="/login" replace />
  if (user.must_change_password) return <Navigate to="/force-change-password" replace />
  if (user.role === 'platform_admin') return <Navigate to="/platform/tenants" replace />
  if (user.role === 'coach') return <Navigate to="/athletes" replace />
  if (user.role === 'athlete') return <Navigate to="/availability" replace />
  return <Navigate to="/profile" replace />
}

// eslint-disable-next-line react-refresh/only-export-components
export const router = createBrowserRouter([
  { path: '/login', element: <LoginView />, errorElement: <RouteErrorFallback /> },
  { path: '/t/:nom_web/login', element: <LoginView />, errorElement: <RouteErrorFallback /> },
  {
    path: '/t/:nom_web/forms/:slug',
    element: <FormPublicView />,
    errorElement: <RouteErrorFallback />,
  },
  {
    path: '/forgot-password',
    element: <ForgotPasswordView />,
    errorElement: <RouteErrorFallback />,
  },
  { path: '/reset-password', element: <ResetPasswordView />, errorElement: <RouteErrorFallback /> },
  {
    path: '/verify-email-change',
    element: <VerifyEmailChangeView />,
    errorElement: <RouteErrorFallback />,
  },
  {
    path: '/force-change-password',
    errorElement: <RouteErrorFallback />,
    element: (
      <RequireForceChangeGuard>
        <ForceChangePasswordView />
      </RequireForceChangeGuard>
    ),
  },
  {
    path: '/',
    errorElement: <RouteErrorFallback />,
    element: (
      <RequireAuthGuard>
        <AppShell />
      </RequireAuthGuard>
    ),
    children: [
      { index: true, element: <HomeRedirect /> },
      { path: 'profile', element: <ProfileView /> },
      {
        path: 'platform/tenants',
        element: (
          <RequirePlatformAdminGuard>
            <TenantsListView />
          </RequirePlatformAdminGuard>
        ),
      },
      {
        path: 'tenant/branding',
        element: (
          <RequireTenantAdminGuard>
            <TenantBrandingView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'tenant/coaches',
        element: (
          <RequireTenantAdminGuard>
            <TenantCoachesView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'athletes',
        element: (
          <RequireCoachGuard>
            <AthletesListView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'athletes/new',
        element: (
          <RequireCoachGuard>
            <AthleteCreateView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'athletes/:athleteId',
        element: (
          <RequireCoachGuard>
            <AthleteDetailView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'availability',
        element: <AvailabilityIndexRoute />,
      },
      {
        path: 'availability/weeks',
        element: (
          <RequireCoachGuard>
            <WeeksListView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'availability/matrix',
        element: (
          <RequireCoachGuard>
            <CoachMatrixView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'availability/weeks/:weekId/matrix',
        element: (
          <RequireCoachGuard>
            <CoachMatrixView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'availability/activities',
        element: (
          <RequireCoachGuard>
            <ActivitiesCatalogView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'availability/templates',
        element: (
          <RequireAthleteGuard>
            <AthleteTemplatesView />
          </RequireAthleteGuard>
        ),
      },
      {
        path: 'forms',
        element: (
          <RequireCoachGuard>
            <FormsListView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'forms/new',
        element: (
          <RequireCoachGuard>
            <FormBuilderView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'forms/:formId/edit',
        element: (
          <RequireCoachGuard>
            <FormBuilderView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'forms/:formId/responses',
        element: (
          <RequireCoachGuard>
            <FormResponsesView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'academy',
        element: <AcademyIndexRoute />,
      },
      {
        path: 'academy/lessons/:lessonId',
        element: (
          <RequireAthleteGuard>
            <AcademyLessonDetailView />
          </RequireAthleteGuard>
        ),
      },
      {
        path: 'academy/manage',
        element: (
          <RequireCoachGuard>
            <AcademyManageListView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'academy/manage/new',
        element: (
          <RequireCoachGuard>
            <AcademyLessonEditorView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'academy/manage/:lessonId/edit',
        element: (
          <RequireCoachGuard>
            <AcademyLessonEditorView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'academy/manage/:lessonId/progress',
        element: (
          <RequireCoachGuard>
            <AcademyLessonProgressView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'club',
        element: (
          <RequireTenantUserGuard>
            <ClubEventsListView />
          </RequireTenantUserGuard>
        ),
      },
      {
        path: 'club/new',
        element: (
          <RequireCoachGuard>
            <ClubEventEditorView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'club/:eventId/edit',
        element: (
          <RequireCoachGuard>
            <ClubEventEditorView />
          </RequireCoachGuard>
        ),
      },
      {
        path: 'club/:eventId',
        element: (
          <RequireTenantUserGuard>
            <ClubEventDetailView />
          </RequireTenantUserGuard>
        ),
      },
      {
        path: 'articles',
        element: (
          <RequireTenantAdminGuard>
            <ArticlesListView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing',
        element: <Navigate to="/billing/invoices" replace />,
      },
      {
        path: 'billing/invoices',
        element: (
          <RequireTenantAdminGuard>
            <InvoicesListView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing/invoices/new',
        element: (
          <RequireTenantAdminGuard>
            <InvoiceFormDetailView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing/invoices/:invoiceId',
        element: (
          <RequireTenantAdminGuard>
            <InvoiceFormDetailView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing/monthly-grid',
        element: (
          <RequireTenantAdminGuard>
            <BillingMonthlyGridView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing/clients',
        element: (
          <RequireTenantAdminGuard>
            <BillingClientsView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'billing/settings',
        element: (
          <RequireTenantAdminGuard>
            <BillingSettingsView />
          </RequireTenantAdminGuard>
        ),
      },
      {
        path: 'my/invoices',
        element: (
          <RequireAthleteGuard>
            <AthleteMyInvoicesView />
          </RequireAthleteGuard>
        ),
      },
      {
        path: 'my/billing-profile',
        element: (
          <RequireAthleteGuard>
            <AthleteMyBillingProfileView />
          </RequireAthleteGuard>
        ),
      },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
])
