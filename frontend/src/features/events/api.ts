import api from '../../lib/axios';
import { Event, CreateEventRequest, UpdateEventRequest, TicketType } from '../../types/api';
import { PaginatedResponse, PaginationParams } from '../../types/common';

export const eventsApi = {
  getEvents: async (params?: PaginationParams): Promise<PaginatedResponse<Event>> => {
    const response = await api.get<PaginatedResponse<Event>>('/events', { params });
    return response.data;
  },

  getEvent: async (id: string): Promise<Event> => {
    const response = await api.get<Event>(`/events/${id}`);
    return response.data;
  },

  getEventTickets: async (eventId: string): Promise<TicketType[]> => {
    const response = await api.get<TicketType[]>(`/events/${eventId}/tickets`);
    return response.data;
  },

  createEvent: async (data: CreateEventRequest): Promise<Event> => {
    const response = await api.post<Event>('/events', data);
    return response.data;
  },

  updateEvent: async (id: string, data: UpdateEventRequest): Promise<Event> => {
    const response = await api.put<Event>(`/events/${id}`, data);
    return response.data;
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
