import api from '../../lib/axios';
import { CheckIn, ScanTicketRequest } from '../../types/api';

export const checkinApi = {
  scanTicket: async (data: ScanTicketRequest): Promise<CheckIn> => {
    const response = await api.post<CheckIn>('/check-ins/scan', data);
    return response.data;
  },

  getMyCheckIns: async (eventId?: string): Promise<CheckIn[]> => {
    const response = await api.get<CheckIn[]>('/check-ins/my-scans', { params: { eventId } });
    return response.data;
  },
};
