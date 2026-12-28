import api from '../../lib/axios';
import type { Event, CreateEventRequest, UpdateEventRequest, TicketType } from '../../types/api';
import type { PaginatedResponse, PaginationParams } from '../../types/common';

type BackendEvent = Omit<Event, 'name' | 'venue' | 'startDate' | 'endDate'> & {
  title: string;
  venueName: string;
  venueAddress: string;
  startsAt: string;
  endsAt: string;
  eventImage?: string;
};

function mapEvent(event: BackendEvent): Event {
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

function mapTicket(ticket: Record<string, unknown>): TicketType {
  const quantity = Number(ticket.quantityTotal ?? ticket.quantity ?? 0);
  const sold = Number(ticket.quantitySold ?? 0);
  const reserved = Number(ticket.quantityReserved ?? 0);

  return {
    id: String(ticket.id ?? ''),
    eventId: String(ticket.eventId ?? ''),
    name: String(ticket.name ?? 'Ticket'),
    type: (ticket.type as TicketType['type']) || 'regular',
    description: String(ticket.description ?? ''),
    priceInCents: Number(ticket.priceInCents ?? ticket.price ?? 0),
    quantity,
    quantitySold: sold + reserved,
    maxPerOrder: Number(ticket.maxPerOrder ?? 10),
    salesStartDate: String(ticket.salesStartsAt ?? ticket.salesStartDate ?? ''),
    salesEndDate: String(ticket.salesEndsAt ?? ticket.salesEndDate ?? ''),
    isActive: ticket.isActive === undefined ? true : Boolean(ticket.isActive),
    createdAt: String(ticket.createdAt ?? ''),
    updatedAt: String(ticket.updatedAt ?? ''),
  };
}

export const eventsApi = {
  getEvents: async (params?: PaginationParams): Promise<PaginatedResponse<Event>> => {
    const response = await api.get<BackendEvent[] | { data: BackendEvent[]; pagination?: PaginatedResponse<Event>['pagination'] }>(
      '/events',
      { params }
    );
    const pageData = Array.isArray(response.data) ? undefined : response.data;
    const rawEvents = pageData?.data ?? response.data;
    const events = Array.isArray(rawEvents) ? rawEvents : [];
    const mapped = events.map(mapEvent);
    const page = params?.page ?? 1;
    const limit = params?.limit ?? Math.max(mapped.length, 1);

    return {
      data: mapped,
      pagination: {
        page: pageData?.pagination?.page ?? page,
        limit: pageData?.pagination?.limit ?? limit,
        totalPages: pageData?.pagination?.totalPages ?? Math.max(1, Math.ceil(mapped.length / limit)),
        totalItems: pageData?.pagination?.totalItems ?? mapped.length,
      },
    };
  },

  getOrganizerEvents: async (): Promise<PaginatedResponse<Event>> => {
    const response = await api.get<BackendEvent[]>('/organizer/events');
    const events = Array.isArray(response.data) ? response.data : [];
    const mapped = events.map(mapEvent);
    return {
      data: mapped,
      pagination: {
        page: 1,
        limit: Math.max(mapped.length, 1),
        totalPages: 1,
        totalItems: mapped.length,
      },
    };
  },

  getEvent: async (id: string): Promise<Event> => {
    const response = await api.get<BackendEvent>(`/events/${id}`);
    return mapEvent(response.data);
  },

  getEventTickets: async (eventId: string): Promise<TicketType[]> => {
    const response = await api.get<Record<string, unknown>[]>(`/events/${eventId}/tickets`);
    const tickets = Array.isArray(response.data) ? response.data : [];
    return tickets.map(mapTicket);
  },

  createEvent: async (data: CreateEventRequest): Promise<Event> => {
    const response = await api.post<BackendEvent>('/events', {
      title: data.name,
      description: data.description,
      category: data.category,
      venue_name: data.venue,
      venue_address: data.venueAddress,
      starts_at: new Date(data.startDate).toISOString(),
      ends_at: new Date(data.endDate).toISOString(),
      event_image: data.imageUrl || '',
    });
    return mapEvent(response.data);
  },

  updateEvent: async (id: string, data: UpdateEventRequest): Promise<Event> => {
    const response = await api.put<BackendEvent>(`/events/${id}`, {
      title: data.name,
      description: data.description,
      category: data.category,
      venue_name: data.venue,
      venue_address: data.venueAddress,
      starts_at: data.startDate ? new Date(data.startDate).toISOString() : undefined,
      ends_at: data.endDate ? new Date(data.endDate).toISOString() : undefined,
      event_image: data.imageUrl || '',
    });
    return mapEvent(response.data);
  },

  deleteEvent: async (id: string): Promise<void> => {
    await api.delete(`/events/${id}`);
  },

  publishEvent: async (id: string): Promise<void> => {
    await api.post(`/events/${id}/publish`);
  },

  cancelEvent: async (id: string): Promise<void> => {
    await api.post(`/events/${id}/cancel`);
  },
};
