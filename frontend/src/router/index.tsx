import { Box, CircularProgress } from '@mui/material'
import { type ReactNode } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'

import { AppShell } from '../components/AppShell'
import { AcademyCatalogView } from '../modules/academy/views/AcademyCatalogView'
import { AcademyLessonDetailView } from '../modules/academy/views/AcademyLessonDetailView'
import { AcademyLessonEditorView } from '../modules/academy/views/AcademyLessonEditorView'
import { AcademyLessonProgressView } from '../modules/academy/views/AcademyLessonProgressView'
import { AcademyManageListView } from '../modules/academy/views/AcademyManageListView'
import { ArticlesListView } from '../modules/articles/views/ArticlesListView'
import { AthleteCreateView } from '../modules/athletes/views/AthleteCreateView'
import { AthleteDetailView } from '../modules/athletes/views/AthleteDetailView'
import { AthleteMyBillingProfileView } from '../modules/athletes/views/AthleteMyBillingProfileView'
import { AthletesListView } from '../modules/athletes/views/AthletesListView'
import { useAuthStore } from '../modules/auth/store'
import { ActivitiesCatalogView } from '../modules/availability/views/ActivitiesCatalogView'
import { AthleteTemplatesView } from '../modules/availability/views/AthleteTemplatesView'
import { AthleteWeekCalendarView } from '../modules/availability/views/AthleteWeekCalendarView'
import { CoachMatrixView } from '../modules/availability/views/CoachMatrixView'
import { WeeksListView } from '../modules/availability/views/WeeksListView'
import { ForceChangePasswordView } from '../modules/auth/views/ForceChangePasswordView'
import { ForgotPasswordView } from '../modules/auth/views/ForgotPasswordView'
import { LoginView } from '../modules/auth/views/LoginView'
import { ProfileView } from '../modules/auth/views/ProfileView'
import { ResetPasswordView } from '../modules/auth/views/ResetPasswordView'
import { VerifyEmailChangeView } from '../modules/auth/views/VerifyEmailChangeView'
import { AthleteMyInvoicesView } from '../modules/billing/views/AthleteMyInvoicesView'
import { BillingClientsView } from '../modules/billing/views/BillingClientsView'
import { BillingMonthlyGridView } from '../modules/billing/views/BillingMonthlyGridView'
import { BillingSettingsView } from '../modules/billing/views/BillingSettingsView'
import { InvoiceFormDetailView } from '../modules/billing/views/InvoiceFormDetailView'
import { InvoicesListView } from '../modules/billing/views/InvoicesListView'
import { ClubEventDetailView } from '../modules/club/views/ClubEventDetailView'
import { ClubEventEditorView } from '../modules/club/views/ClubEventEditorView'
import { ClubEventsListView } from '../modules/club/views/ClubEventsListView'
import { FormBuilderView } from '../modules/forms/views/FormBuilderView'
import { FormPublicView } from '../modules/forms/views/FormPublicView'
import { FormResponsesView } from '../modules/forms/views/FormResponsesView'
import { FormsListView } from '../modules/forms/views/FormsListView'
import { TenantBrandingView } from '../modules/tenants/views/TenantBrandingView'
import { TenantCoachesView } from '../modules/tenants/views/TenantCoachesView'
import { TenantsListView } from '../modules/tenants/views/TenantsListView'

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
  { path: '/login', element: <LoginView /> },
  { path: '/t/:nom_web/login', element: <LoginView /> },
  { path: '/t/:nom_web/forms/:slug', element: <FormPublicView /> },
  { path: '/forgot-password', element: <ForgotPasswordView /> },
  { path: '/reset-password', element: <ResetPasswordView /> },
  { path: '/verify-email-change', element: <VerifyEmailChangeView /> },
  {
    path: '/force-change-password',
    element: (
      <RequireForceChangeGuard>
        <ForceChangePasswordView />
      </RequireForceChangeGuard>
    ),
  },
  {
    path: '/',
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
