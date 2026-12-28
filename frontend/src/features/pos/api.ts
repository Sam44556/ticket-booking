import api from '../../lib/axios';
import type { CreatePOSSaleRequest, Event, POSSale, POSSaleReceipt } from '../../types/api';

type BackendEvent = Omit<Event, 'name' | 'venue' | 'startDate' | 'endDate'> & {
  title: string;
  venueName: string;
  venueAddress?: string;
  startsAt: string;
  endsAt: string;
  eventImage?: string;
};

type BackendPOSSale = {
  id: string;
  bookingReference?: string;
  eventId: string;
  eventTitle?: string;
  operatorId?: string;
  buyerName?: string;
  totalAmount?: number;
  totalAmountInCents?: number;
  currency?: string;
  paymentMethod?: string;
  status?: string;
  createdAt: string;
  items?: Array<{
    ticketTypeId: string;
    ticketName?: string;
    quantity: number;
    unitPrice?: number;
    priceInCents?: number;
    subtotal?: number;
  }>;
};

type BackendCashSaleResponse = {
  id?: string;
  bookingId?: string;
  bookingReference?: string;
  paymentId?: string;
  paymentReference?: string;
  totalAmount?: number;
  totalAmountInCents?: number;
  currency?: string;
  paymentMethod?: string;
  tickets?: string[];
  issuedTickets?: Array<{
    id?: string;
    ticketCode?: string;
    qrCode?: string;
    ticketName?: string;
  }>;
};

function mapPOSEvent(event: BackendEvent): Event {
  return {
    ...event,
    name: event.title,
    venue: event.venueName,
    venueAddress: event.venueAddress,
    startDate: event.startsAt,
    endDate: event.endsAt,
    imageUrl: event.eventImage,
  };
}

function mapPOSSale(sale: BackendPOSSale): POSSale {
  return {
    id: sale.id,
    bookingReference: sale.bookingReference,
    eventId: sale.eventId,
    eventTitle: sale.eventTitle,
    operatorId: sale.operatorId ?? '',
    buyerName: sale.buyerName,
    totalAmountInCents: Number(sale.totalAmountInCents ?? sale.totalAmount ?? 0),
    currency: sale.currency ?? 'ETB',
    paymentMethod: sale.paymentMethod ?? 'cash',
    status: sale.status ?? 'confirmed',
    createdAt: sale.createdAt,
    items: (sale.items ?? []).map((item) => ({
      ticketTypeId: item.ticketTypeId,
      ticketName: item.ticketName,
      quantity: Number(item.quantity ?? 0),
      priceInCents: Number(item.priceInCents ?? item.unitPrice ?? 0),
      subtotalInCents: Number(item.subtotal ?? 0),
    })),
  };
}

export const posApi = {
  getAssignedEvents: async (): Promise<Event[]> => {
    const response = await api.get<BackendEvent[]>('/pos/events');
    const events = Array.isArray(response.data) ? response.data : [];
    return events.map(mapPOSEvent);
  },

  createSale: async (data: CreatePOSSaleRequest): Promise<POSSaleReceipt> => {
    const payload: CreatePOSSaleRequest = {
      eventId: data.eventId,
      items: data.items,
      paymentMethod: data.paymentMethod,
      ...(data.buyerName?.trim() ? { buyerName: data.buyerName.trim() } : {}),
      ...(data.buyerEmail?.trim() ? { buyerEmail: data.buyerEmail.trim() } : {}),
      ...(data.buyerPhone?.trim() ? { buyerPhone: data.buyerPhone.trim() } : {}),
      ...(data.idempotencyKey ? { idempotencyKey: data.idempotencyKey } : {}),
    };
    const response = await api.post<BackendCashSaleResponse>('/pos/sales', payload);
    return {
      bookingId: response.data?.bookingId ?? response.data?.id ?? '',
      bookingReference: response.data?.bookingReference ?? '',
      paymentId: response.data?.paymentId ?? '',
      paymentReference: response.data?.paymentReference ?? '',
      totalAmountInCents: Number(
        response.data?.totalAmountInCents ?? response.data?.totalAmount ?? 0
      ),
      currency: response.data?.currency ?? 'ETB',
      paymentMethod: response.data?.paymentMethod ?? data.paymentMethod,
      tickets: Array.isArray(response.data?.tickets) ? response.data.tickets : [],
      issuedTickets: Array.isArray(response.data?.issuedTickets)
        ? response.data.issuedTickets.map((item, idx) => ({
            id: item.id ?? `pos-ticket-${idx}`,
            ticketCode: item.ticketCode ?? '',
            qrCode: item.qrCode ?? item.ticketCode ?? '',
            ticketName: item.ticketName,
          }))
        : [],
    };
  },

  getMySales: async (): Promise<POSSale[]> => {
    const response = await api.get<BackendPOSSale[]>('/pos/my-sales');
    const sales = Array.isArray(response.data) ? response.data : [];
    return sales.map(mapPOSSale);
  },
};
