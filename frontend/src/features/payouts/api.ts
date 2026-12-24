import api from '../../lib/axios';
import type { Payout, RequestPayoutRequest } from '../../types/api';

export const payoutsApi = {
  requestPayout: async (data: RequestPayoutRequest): Promise<Payout> => {
    const response = await api.post<Payout>('/payouts', data);
    return response.data;
  },

  getMyPayouts: async (): Promise<Payout[]> => {
    const response = await api.get<Payout[]>('/payouts');
    return response.data;
  },

  getAllPayouts: async (): Promise<Payout[]> => {
    const response = await api.get<Payout[]>('/payouts/admin/all');
    return response.data;
  },

  approvePayout: async (payoutId: string): Promise<void> => {
    await api.post(`/payouts/admin/${payoutId}/approve`);
  },

  rejectPayout: async (payoutId: string, reason: string): Promise<void> => {
    await api.post(`/payouts/admin/${payoutId}/reject`, { reason });
  },
};
