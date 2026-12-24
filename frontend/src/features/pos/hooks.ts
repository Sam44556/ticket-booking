import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { posApi } from './api';
import type { CreatePOSSaleRequest } from '../../types/api';

export function useCreatePOSSale() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: CreatePOSSaleRequest) => posApi.createSale(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['pos', 'sales'] });
    },
  });
}

export function usePOSSales() {
  return useQuery({
    queryKey: ['pos', 'sales'],
    queryFn: posApi.getMySales,
  });
}
