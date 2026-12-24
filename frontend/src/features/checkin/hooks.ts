import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { checkinApi } from './api';
import type { ScanTicketRequest } from '../../types/api';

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
    queryKey: ['checkins', eventId],
    queryFn: () => checkinApi.getMyCheckIns(eventId),
  });
}
