import { lazy } from 'react';

export const LoginPage = lazy(() =>
  import('../features/auth/LoginPage').then((m) => ({ default: m.LoginPage }))
);
export const RegisterPage = lazy(() =>
  import('../features/auth/RegisterPage').then((m) => ({ default: m.RegisterPage }))
);
export const EventsPage = lazy(() =>
  import('../features/events/EventsPage').then((m) => ({ default: m.EventsPage }))
);
export const EventDetailPage = lazy(() =>
  import('../features/events/EventDetailPage').then((m) => ({ default: m.EventDetailPage }))
);
export const BookingDetailPage = lazy(() =>
  import('../features/bookings/BookingDetailPage').then((m) => ({ default: m.BookingDetailPage }))
);
export const TicketsPage = lazy(() =>
  import('../features/tickets/TicketsPage').then((m) => ({ default: m.TicketsPage }))
);
export const AttendeeDashboard = lazy(() =>
  import('../features/attendee/AttendeeDashboard').then((m) => ({ default: m.AttendeeDashboard }))
);
export const BookingsPage = lazy(() =>
  import('../features/attendee/BookingsPage').then((m) => ({ default: m.BookingsPage }))
);
export const OrganizerDashboard = lazy(() =>
  import('../features/organizer/OrganizerDashboard').then((m) => ({ default: m.OrganizerDashboard }))
);
export const OrganizerEventsPage = lazy(() =>
  import('../features/organizer/OrganizerEventsPage').then((m) => ({ default: m.OrganizerEventsPage }))
);
export const OrganizerBalancePage = lazy(() =>
  import('../features/organizer/OrganizerBalancePage').then((m) => ({ default: m.OrganizerBalancePage }))
);
export const OrganizerStaffPage = lazy(() =>
  import('../features/organizer/OrganizerStaffPage').then((m) => ({ default: m.OrganizerStaffPage }))
);
export const OrganizerApplicationPage = lazy(() =>
  import('../features/organizer/OrganizerApplicationPage').then((m) => ({ default: m.OrganizerApplicationPage }))
);
export const OrganizerApprovalGate = lazy(() =>
  import('../features/organizer/OrganizerApprovalGate').then((m) => ({ default: m.OrganizerApprovalGate }))
);
export const POSDashboard = lazy(() =>
  import('../features/pos/POSDashboard').then((m) => ({ default: m.POSDashboard }))
);
export const POSSellPage = lazy(() =>
  import('../features/pos/POSSellPage').then((m) => ({ default: m.POSSellPage }))
);
export const POSSalesPage = lazy(() =>
  import('../features/pos/POSSalesPage').then((m) => ({ default: m.POSSalesPage }))
);
export const ScannerDashboard = lazy(() =>
  import('../features/checkin/ScannerDashboard').then((m) => ({ default: m.ScannerDashboard }))
);
export const CheckInHistoryPage = lazy(() =>
  import('../features/checkin/CheckInHistoryPage').then((m) => ({ default: m.CheckInHistoryPage }))
);
export const AdminDashboard = lazy(() =>
  import('../features/admin/AdminDashboard').then((m) => ({ default: m.AdminDashboard }))
);
export const OrganizerApprovalsPage = lazy(() =>
  import('../features/admin/OrganizerApprovalsPage').then((m) => ({ default: m.OrganizerApprovalsPage }))
);
export const PayoutApprovalsPage = lazy(() =>
  import('../features/admin/PayoutApprovalsPage').then((m) => ({ default: m.PayoutApprovalsPage }))
);
