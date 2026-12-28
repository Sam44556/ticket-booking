import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { checkinApi } from './api';
import type { ScanTicketRequest } from '../../types/api';

export function useScannerEvents() {
  return useQuery({
    queryKey: ['scanner', 'events'],
    queryFn: checkinApi.getAssignedEvents,
    staleTime: 0,
    refetchOnMount: 'always',
  });
}

export function useScanTicket() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: ScanTicketRequest) => checkinApi.scanTicket(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['checkins'] });
    },
  });
}

export function useMyCheckIns(eventId?: string) {
  return useQuery({
    queryKey: ['checkins', eventId ?? 'all'],
    queryFn: () => checkinApi.getMyCheckIns(eventId),
    staleTime: 0,
    refetchOnMount: 'always',
  });
}
