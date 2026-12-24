import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { payoutsApi } from './api';
import type { RequestPayoutRequest } from '../../types/api';

export function useRequestPayout() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: RequestPayoutRequest) => payoutsApi.requestPayout(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['payouts'] });
      queryClient.invalidateQueries({ queryKey: ['organizer', 'balance'] });
    },
  });
}

export function useMyPayouts() {
  return useQuery({
    queryKey: ['payouts'],
    queryFn: payoutsApi.getMyPayouts,
  });
}

export function useAllPayouts() {
  return useQuery({
    queryKey: ['payouts', 'admin'],
    queryFn: payoutsApi.getAllPayouts,
  });
}

export function useApprovePayout() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (payoutId: string) => payoutsApi.approvePayout(payoutId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['payouts'] });
    },
  });
}

export function useRejectPayout() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: ({ payoutId, reason }: { payoutId: string; reason: string }) =>
      payoutsApi.rejectPayout(payoutId, reason),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['payouts'] });
    },
  });
}
