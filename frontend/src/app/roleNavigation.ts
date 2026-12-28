import type { UserRole } from '../types/common';

export const roleDashboardPaths: Record<UserRole, string> = {
  admin: '/admin/dashboard',
  organizer: '/organizer/dashboard',
  customer: '/attendee/dashboard',
  pos_operator: '/pos/dashboard',
  scanner: '/scanner/dashboard',
};
