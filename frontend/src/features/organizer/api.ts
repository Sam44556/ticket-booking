import api from '../../lib/axios';
import { 
  Organizer, 
  TicketType, 
  CreateTicketTypeRequest, 
  UpdateTicketTypeRequest,
  EventSalesStats,
  Balance,
  POSStaffMember 
} from '../../types/api';

export const organizerApi = {
  getOrganizerProfile: async (): Promise<Organizer> => {
    const response = await api.get<Organizer>('/organizers/me');
    return response.data;
  },

  getBalance: async (): Promise<Balance> => {
    const response = await api.get<Balance>('/organizers/balance');
    return response.data;
  },

  getEventSales: async (eventId: string): Promise<EventSalesStats> => {
    const response = await api.get<EventSalesStats>(`/organizers/events/${eventId}/sales`);
    return response.data;
  },

  // Ticket Management
  createTicketType: async (eventId: string, data: CreateTicketTypeRequest): Promise<TicketType> => {
    const response = await api.post<TicketType>(`/events/${eventId}/tickets`, data);
    return response.data;
  },

  updateTicketType: async (ticketId: string, data: UpdateTicketTypeRequest): Promise<TicketType> => {
    const response = await api.put<TicketType>(`/tickets/${ticketId}`, data);
    return response.data;
  },

  deleteTicketType: async (ticketId: string): Promise<void> => {
    await api.delete(`/tickets/${ticketId}`);
  },

  // POS Staff Management
  assignPOSStaff: async (eventId: string, userId: string): Promise<void> => {
    await api.post(`/pos/staff`, { eventId, userId });
  },

  removePOSStaff: async (staffId: string): Promise<void> => {
    await api.delete(`/pos/staff/${staffId}`);
  },

  getPOSStaff: async (eventId?: string): Promise<POSStaffMember[]> => {
    const response = await api.get<POSStaffMember[]>('/pos/staff', { params: { eventId } });
    return response.data;
  },
};
