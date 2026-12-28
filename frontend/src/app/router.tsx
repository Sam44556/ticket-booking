import { Suspense, type ReactNode } from 'react';
import { createBrowserRouter } from 'react-router-dom';
import { ProtectedRoute } from '../components/shared/ProtectedRoute';
import { LoadingSpinner } from '../components/shared/LoadingSpinner';
import { RoleHomeRoute } from './RoleHomeRoute';
import {
  AdminDashboard,
  AttendeeDashboard,
  BookingDetailPage,
  BookingsPage,
  CheckInHistoryPage,
  EventDetailPage,
  EventsPage,
  LoginPage,
  OrganizerApplicationPage,
  OrganizerApprovalGate,
  OrganizerApprovalsPage,
  OrganizerBalancePage,
  OrganizerDashboard,
  OrganizerEventsPage,
  OrganizerStaffPage,
  POSDashboard,
  POSSalesPage,
  POSSellPage,
  PayoutApprovalsPage,
  RegisterPage,
  ScannerDashboard,
  TicketsPage,
} from './lazyPages';

function withSuspense(element: ReactNode) {
  return <Suspense fallback={<LoadingSpinner />}>{element}</Suspense>;
}

export const router = createBrowserRouter([
  {
    path: '/',
    element: <RoleHomeRoute />,
  },
  {
    path: '/login',
    element: withSuspense(<LoginPage />),
  },
  {
    path: '/register',
    element: withSuspense(<RegisterPage />),
  },
  {
    path: '/events',
    element: withSuspense(<EventsPage />),
  },
  {
    path: '/events/:id',
    element: withSuspense(<EventDetailPage />),
  },
  {
    path: '/bookings/:id',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['customer']}>
        <BookingDetailPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/tickets',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['customer']}>
        <TicketsPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/attendee/dashboard',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['customer']}>
        <AttendeeDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/attendee/bookings',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['customer']}>
        <BookingsPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/dashboard',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['organizer']}>
        <OrganizerApprovalGate><OrganizerDashboard /></OrganizerApprovalGate>
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/events',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['organizer']}>
        <OrganizerApprovalGate><OrganizerEventsPage /></OrganizerApprovalGate>
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/balance',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['organizer']}>
        <OrganizerApprovalGate><OrganizerBalancePage /></OrganizerApprovalGate>
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/staff',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['organizer']}>
        <OrganizerApprovalGate><OrganizerStaffPage /></OrganizerApprovalGate>
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/application',
    element: withSuspense(
      <ProtectedRoute>
        <OrganizerApplicationPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/pos/dashboard',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['pos_operator']}>
        <POSDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/pos/sell',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['pos_operator']}>
        <POSSellPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/pos/sales',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['pos_operator']}>
        <POSSalesPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/scanner/dashboard',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['scanner']}>
        <ScannerDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/scanner/history',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['scanner']}>
        <CheckInHistoryPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/admin/dashboard',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['admin']}>
        <AdminDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/admin/organizers',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['admin']}>
        <OrganizerApprovalsPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/admin/payouts',
    element: withSuspense(
      <ProtectedRoute allowedRoles={['admin']}>
        <PayoutApprovalsPage />
      </ProtectedRoute>
    ),
  },
]);
