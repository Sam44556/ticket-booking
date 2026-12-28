import api from '../../lib/axios';
import type {
  Organizer, 
  TicketType, 
  CreateTicketTypeRequest, 
  UpdateTicketTypeRequest,
  EventSalesStats,
  Balance,
  POSStaffMember,
  CreateStaffMemberRequest,
} from '../../types/api';
import type { OrganizerRegisterRequest } from '../../types/auth';

function toIsoOrNull(value?: string): string | null {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}

function buildTicketPayload(data: UpdateTicketTypeRequest) {
  return {
    name: data.name,
    type: data.type || 'regular',
    description: data.description ?? '',
    price: data.priceInCents ?? 0,
    currency: 'ETB',
    quantity_total: data.quantity ?? 1,
    max_per_order: data.maxPerOrder ?? 10,
    sales_starts_at: toIsoOrNull(data.salesStartDate),
    sales_ends_at: toIsoOrNull(data.salesEndDate),
    is_active: data.isActive ?? true,
  };
}

export const organizerApi = {
  registerOrganizer: async (data: OrganizerRegisterRequest): Promise<Organizer> => {
    const response = await api.post<Organizer>('/organizers/register', data);
    return response.data;
  },

  getOrganizerProfile: async (): Promise<Organizer> => {
    const response = await api.get<Organizer>('/organizers/me');
    return response.data;
  },

  getBalance: async (): Promise<Balance> => {
    const response = await api.get<Balance>('/payouts/balance');
    return response.data;
  },

  getEventSales: async (eventId: string): Promise<EventSalesStats> => {
    const response = await api.get<EventSalesStats>(`/organizers/events/${eventId}/sales`);
    return response.data;
  },

  // Ticket Management
  createTicketType: async (eventId: string, data: CreateTicketTypeRequest): Promise<TicketType> => {
    const response = await api.post<TicketType>(
      `/events/${eventId}/tickets`,
      buildTicketPayload(data)
    );
    return response.data;
  },

  updateTicketType: async (ticketId: string, data: UpdateTicketTypeRequest): Promise<TicketType> => {
    const response = await api.put<TicketType>(
      `/tickets/${ticketId}`,
      buildTicketPayload(data)
    );
    return response.data;
  },

  deleteTicketType: async (ticketId: string): Promise<void> => {
    await api.delete(`/tickets/${ticketId}`);
  },

  // POS & Scanner Staff Management
  createStaffMember: async (data: CreateStaffMemberRequest): Promise<POSStaffMember> => {
    const response = await api.post<POSStaffMember>('/pos/staff', data);
    return response.data;
  },

  updateStaffRole: async (userId: string, role: 'pos_operator' | 'scanner'): Promise<void> => {
    await api.put(`/pos/staff/${userId}/role`, { role });
  },

  assignPOSStaff: async (eventId: string, userId: string): Promise<void> => {
    await api.post(`/pos/staff`, { eventId, userId });
  },

  removePOSStaff: async (userId: string): Promise<void> => {
    await api.delete(`/pos/staff/${userId}`);
  },

  getPOSStaff: async (eventId?: string): Promise<POSStaffMember[]> => {
    const response = await api.get<POSStaffMember[]>('/pos/staff', { params: { eventId } });
    return response.data;
  },
};
