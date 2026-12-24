import api from '../../lib/axios';
import type { CheckIn, ScanTicketRequest } from '../../types/api';

export const checkinApi = {
  scanTicket: async (data: ScanTicketRequest): Promise<CheckIn> => {
    const response = await api.post<CheckIn & { checkedInAt?: string }>('/check-ins/scan', {
      qr_code: data.ticketIdentifier,
    });
    return {
      ...response.data,
      scannedAt: response.data.checkedInAt ?? response.data.scannedAt,
      status: 'checked_in',
    };
  },

  getMyCheckIns: async (eventId?: string): Promise<CheckIn[]> => {
    const response = await api.get<Array<CheckIn & { checkedInAt?: string }>>('/check-ins', {
      params: eventId ? { event_id: eventId } : undefined,
    });
    return (response.data ?? []).map((checkIn) => ({
      ...checkIn,
      scannedAt: checkIn.checkedInAt ?? checkIn.scannedAt,
      status: 'checked_in',
    }));
  },
};
