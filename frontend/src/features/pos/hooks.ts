import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { posApi } from './api';
import type { CreatePOSSaleRequest } from '../../types/api';

export function usePOSEvents() {
  return useQuery({
    queryKey: ['pos', 'events'],
    queryFn: posApi.getAssignedEvents,
    staleTime: 0,
    refetchOnMount: 'always',
  });
}

export function useCreatePOSSale() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreatePOSSaleRequest) => posApi.createSale(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'sales'] });
      queryClient.invalidateQueries({ queryKey: ['pos', 'events'] });
      queryClient.invalidateQueries({ queryKey: ['events'] });
    },
  });
}

export function usePOSSales() {
  return useQuery({
    queryKey: ['pos', 'sales'],
    queryFn: posApi.getMySales,
    staleTime: 0,
    refetchOnMount: 'always',
  });
}
