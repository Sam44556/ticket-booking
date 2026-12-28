import api from '../../lib/axios';
import type { Payout, PayoutMethod, RequestPayoutRequest } from '../../types/api';

type BackendPayout = {
  id: string;
  payoutReference?: string;
  organizerId: string;
  amount?: number;
  amountInCents?: number;
  currency?: string;
  method?: PayoutMethod;
  status: Payout['status'];
  requestedAt?: string;
  createdAt?: string;
  processedAt?: string;
  updatedAt?: string;
  rejectionReason?: string;
  adminNote?: string;
};

function mapPayout(raw: BackendPayout): Payout {
  return {
    id: raw.id,
    payoutReference: raw.payoutReference,
    organizerId: raw.organizerId,
    amountInCents: Number(raw.amountInCents ?? raw.amount ?? 0),
    currency: raw.currency,
    method: raw.method,
    status: raw.status,
    requestedAt: raw.requestedAt ?? raw.createdAt ?? '',
    processedAt: raw.processedAt,
    rejectionReason: raw.rejectionReason ?? raw.adminNote,
  };
}

export const payoutsApi = {
  requestPayout: async (data: RequestPayoutRequest): Promise<Payout> => {
    const response = await api.post<BackendPayout>('/payouts', {
      amount: data.amountInCents,
      currency: data.currency || 'ETB',
      method: data.method,
      destination_details: data.destinationDetails,
    });
    return mapPayout(response.data);
  },

  getMyPayouts: async (): Promise<Payout[]> => {
    const response = await api.get<BackendPayout[]>('/payouts');
    return (response.data ?? []).map(mapPayout);
  },

  getAllPayouts: async (): Promise<Payout[]> => {
    const response = await api.get<BackendPayout[]>('/payouts/admin/all');
    return (response.data ?? []).map(mapPayout);
  },

  approvePayout: async (payoutId: string): Promise<void> => {
    await api.post(`/payouts/admin/${payoutId}/approve`);
  },

  rejectPayout: async (payoutId: string, reason: string): Promise<void> => {
    await api.post(`/payouts/admin/${payoutId}/reject`, { admin_note: reason });
  },
};
