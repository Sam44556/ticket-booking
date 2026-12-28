import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { organizerApi } from './api';
import type { CreateStaffMemberRequest, CreateTicketTypeRequest, UpdateTicketTypeRequest } from '../../types/api';
import type { OrganizerRegisterRequest } from '../../types/auth';

export function useOrganizerProfile() {
  return useQuery({
    queryKey: ['organizer', 'profile'],
    queryFn: organizerApi.getOrganizerProfile,
    retry: false,
    refetchInterval: (query) =>
      query.state.data?.verificationStatus === 'pending' ? 5000 : false,
  });
}

export function useRegisterOrganizer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: OrganizerRegisterRequest) => organizerApi.registerOrganizer(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['organizer', 'profile'] });
    },
  });
}

export function useBalance() {
  return useQuery({
    queryKey: ['organizer', 'balance'],
    queryFn: organizerApi.getBalance,
    staleTime: 0,
    refetchOnMount: 'always',
  });
}

export function useEventSales(eventId: string) {
  return useQuery({
    queryKey: ['organizer', 'events', eventId, 'sales'],
    queryFn: () => organizerApi.getEventSales(eventId),
    enabled: !!eventId,
  });
}

export function useCreateTicketType(eventId: string) {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: CreateTicketTypeRequest) => organizerApi.createTicketType(eventId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['events', eventId, 'tickets'] });
    },
  });
}

export function useUpdateTicketType() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: ({ ticketId, data }: { ticketId: string; data: UpdateTicketTypeRequest }) =>
      organizerApi.updateTicketType(ticketId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['events'] });
    },
  });
}

export function useDeleteTicketType() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (ticketId: string) => organizerApi.deleteTicketType(ticketId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['events'] });
    },
  });
}

export function usePOSStaff(eventId?: string) {
  return useQuery({
    queryKey: ['pos', 'staff', eventId],
    queryFn: () => organizerApi.getPOSStaff(eventId),
  });
}

export function useAssignPOSStaff() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: ({ eventId, userId }: { eventId: string; userId: string }) =>
      organizerApi.assignPOSStaff(eventId, userId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'staff'] });
    },
  });
}

export function useCreateStaffMember() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateStaffMemberRequest) => organizerApi.createStaffMember(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'staff'] });
    },
  });
}

export function useUpdateStaffRole() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, role }: { userId: string; role: 'pos_operator' | 'scanner' }) =>
      organizerApi.updateStaffRole(userId, role),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'staff'] });
    },
  });
}

export function useRemoveStaffMember() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (userId: string) => organizerApi.removePOSStaff(userId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'staff'] });
    },
  });
}
