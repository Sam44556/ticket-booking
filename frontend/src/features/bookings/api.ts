import api from '../../lib/axios';
import type { Booking, CreateBookingRequest, Ticket } from '../../types/api';

type BackendBooking = {
  id: string;
  customerUserId?: string;
  userId?: string;
  eventId: string;
  status: Booking['status'];
  totalAmount: number;
  createdAt: string;
  updatedAt: string;
  items: Array<{
    ticketTypeId: string;
    quantity: number;
    unitPrice: number;
  }>;
};

function mapBooking(booking: BackendBooking): Booking {
  return {
    id: booking.id,
    userId: booking.userId ?? booking.customerUserId ?? '',
    eventId: booking.eventId,
    status: booking.status,
    createdAt: booking.createdAt,
    updatedAt: booking.updatedAt,
    totalAmountInCents: booking.totalAmount,
    items: booking.items.map((item) => ({
      ticketTypeId: item.ticketTypeId,
      quantity: item.quantity,
      priceInCents: item.unitPrice,
    })),
  };
}

export const bookingsApi = {
  createBooking: async (data: CreateBookingRequest): Promise<Booking> => {
    const response = await api.post<BackendBooking>('/bookings', {
      event_id: data.eventId,
      buyer_name: data.buyerName,
      buyer_email: data.buyerEmail,
      buyer_phone: data.buyerPhone,
      idempotency_key: data.idempotencyKey,
      items: data.items.map((item) => ({
        ticket_type_id: item.ticketTypeId,
        quantity: item.quantity,
      })),
    });
    return mapBooking(response.data);
  },

  getBookings: async (): Promise<Booking[]> => {
    const response = await api.get<BackendBooking[]>('/bookings');
    return (response.data ?? []).map(mapBooking);
  },

  getBooking: async (id: string): Promise<Booking> => {
    const response = await api.get<BackendBooking>(`/bookings/${id}`);
    return mapBooking(response.data);
  },

  cancelBooking: async (id: string): Promise<void> => {
    await api.post(`/bookings/${id}/cancel`);
  },

  getBookingTickets: async (bookingId: string): Promise<Ticket[]> => {
    const response = await api.get<Array<Ticket & { status?: string; qrCode?: string; issuedAt?: string }>>(
      `/bookings/${bookingId}/tickets`
    );
    return (response.data ?? []).map((ticket) => ({
      ...ticket,
      uniqueIdentifier: ticket.qrCode ?? ticket.uniqueIdentifier,
      isCheckedIn: ticket.status === 'used',
      createdAt: ticket.issuedAt ?? ticket.createdAt,
    }));
  },
};
