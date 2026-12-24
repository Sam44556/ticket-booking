import api from '../../lib/axios';
import type { Payment, CreatePaymentRequest, ProcessPaymentRequest } from '../../types/api';

export const paymentsApi = {
  createPayment: async (data: CreatePaymentRequest): Promise<Payment> => {
    const response = await api.post<Payment & { amount?: number }>('/payments', {
      booking_id: data.bookingId,
      method: data.paymentMethod === 'cash' ? 'cash' : 'online',
      idempotency_key: data.idempotencyKey,
    });
    return {
      ...response.data,
      amountInCents: Number(response.data.amount ?? 0),
    };
  },

  processPayment: async (paymentId: string, data: ProcessPaymentRequest): Promise<Payment> => {
    const response = await api.post<Payment>(`/payments/${paymentId}/process`, {
      payment_id: paymentId,
      transaction_ref: data.transactionRef,
    });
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
