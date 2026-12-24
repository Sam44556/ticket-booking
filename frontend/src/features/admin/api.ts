import api from '../../lib/axios';
import type { Organizer, DashboardStats } from '../../types/api';

export const adminApi = {
  getPendingOrganizers: async (): Promise<Organizer[]> => {
    const response = await api.get<Organizer[]>('/admin/organizers/pending');
    return response.data;
  },

  approveOrganizer: async (organizerId: string): Promise<void> => {
    await api.post(`/admin/organizers/${organizerId}/approve`);
  },

  rejectOrganizer: async (organizerId: string): Promise<void> => {
    await api.post(`/admin/organizers/${organizerId}/reject`);
  },

  getDashboardStats: async (): Promise<DashboardStats> => {
    const response = await api.get<DashboardStats>('/admin/stats');
    return response.data;
  },
};
