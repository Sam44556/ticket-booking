import api from '../../lib/axios';
import type { POSSale, CreatePOSSaleRequest } from '../../types/api';

export const posApi = {
  createSale: async (data: CreatePOSSaleRequest): Promise<POSSale> => {
    const response = await api.post<POSSale>('/pos/sales', data);
    return response.data;
  },

  getMySales: async (): Promise<POSSale[]> => {
    const response = await api.get<POSSale[]>('/pos/my-sales');
    return response.data;
  },
};
