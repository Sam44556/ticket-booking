import api from '../../lib/axios';
import { Booking, CreateBookingRequest, Ticket } from '../../types/api';

export const bookingsApi = {
  createBooking: async (data: CreateBookingRequest): Promise<Booking> => {
    const response = await api.post<Booking>('/bookings', data);
    return response.data;
  },

  getBookings: async (): Promise<Booking[]> => {
    const response = await api.get<Booking[]>('/bookings');
    return response.data;
  },

  getBooking: async (id: string): Promise<Booking> => {
    const response = await api.get<Booking>(`/bookings/${id}`);
    return response.data;
  },

  cancelBooking: async (id: string): Promise<void> => {
    await api.post(`/bookings/${id}/cancel`);
  },

  getBookingTickets: async (bookingId: string): Promise<Ticket[]> => {
    const response = await api.get<Ticket[]>(`/bookings/${bookingId}/tickets`);
    return response.data;
  },
};
