import { createBrowserRouter } from 'react-router-dom';
import { LoginPage } from '../features/auth/LoginPage';
import { RegisterPage } from '../features/auth/RegisterPage';
import { EventsPage } from '../features/events/EventsPage';
import { EventDetailPage } from '../features/events/EventDetailPage';
import { BookingDetailPage } from '../features/bookings/BookingDetailPage';
import { TicketsPage } from '../features/tickets/TicketsPage';
import { ProtectedRoute } from '../components/shared/ProtectedRoute';
import { HomePage } from '../features/home/HomePage';
import { AttendeeDashboard } from '../features/attendee/AttendeeDashboard';
import { OrganizerDashboard } from '../features/organizer/OrganizerDashboard';
import { POSDashboard } from '../features/pos/POSDashboard';
import { ScannerDashboard } from '../features/checkin/ScannerDashboard';
import { AdminDashboard } from '../features/admin/AdminDashboard';
import { Layout } from '../components/layout/Layout';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout mainClassName="home-main"><HomePage /></Layout>,
  },
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/register',
    element: <RegisterPage />,
  },
  {
    path: '/events',
    element: <EventsPage />,
  },
  {
    path: '/events/:id',
    element: <EventDetailPage />,
  },
  {
    path: '/bookings/:id',
    element: (
      <ProtectedRoute allowedRoles={['attendee']}>
        <BookingDetailPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/tickets',
    element: (
      <ProtectedRoute allowedRoles={['attendee']}>
        <TicketsPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/attendee/dashboard',
    element: (
      <ProtectedRoute allowedRoles={['attendee']}>
        <AttendeeDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/organizer/dashboard',
    element: (
      <ProtectedRoute allowedRoles={['organizer']}>
        <OrganizerDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/pos/dashboard',
    element: (
      <ProtectedRoute allowedRoles={['pos_operator']}>
        <POSDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/scanner/dashboard',
    element: (
      <ProtectedRoute allowedRoles={['scanner']}>
        <ScannerDashboard />
      </ProtectedRoute>
    ),
  },
  {
    path: '/admin/dashboard',
    element: (
      <ProtectedRoute allowedRoles={['admin']}>
        <AdminDashboard />
      </ProtectedRoute>
    ),
  },
]);
