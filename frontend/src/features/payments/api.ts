import api from '../../lib/axios';
import { Payment, CreatePaymentRequest, ProcessPaymentRequest } from '../../types/api';

export const paymentsApi = {
  createPayment: async (data: CreatePaymentRequest): Promise<Payment> => {
    const response = await api.post<Payment>('/payments', data);
    return response.data;
  },

  processPayment: async (paymentId: string, data: ProcessPaymentRequest): Promise<Payment> => {
    const response = await api.post<Payment>(`/payments/${paymentId}/process`, data);
    return response.data;
  },

  refundPayment: async (paymentId: string): Promise<void> => {
    await api.post(`/payments/${paymentId}/refund`);
  },

  getPayment: async (id: string): Promise<Payment> => {
    const response = await api.get<Payment>(`/payments/${id}`);
    return response.data;
  },
};
