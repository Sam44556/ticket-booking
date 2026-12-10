import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { adminApi } from './api';

export function usePendingOrganizers() {
  return useQuery({
    queryKey: ['admin', 'organizers', 'pending'],
    queryFn: adminApi.getPendingOrganizers,
  });
}

export function useApproveOrganizer() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (organizerId: string) => adminApi.approveOrganizer(organizerId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'organizers'] });
    },
  });
}

export function useRejectOrganizer() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (organizerId: string) => adminApi.rejectOrganizer(organizerId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'organizers'] });
    },
  });
}

export function useDashboardStats() {
  return useQuery({
    queryKey: ['admin', 'stats'],
    queryFn: adminApi.getDashboardStats,
  });
}
