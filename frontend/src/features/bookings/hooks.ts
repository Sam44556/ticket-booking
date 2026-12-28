import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { bookingsApi } from './api';
import type { CreateBookingRequest } from '../../types/api';

export function useCreateBooking() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (data: CreateBookingRequest) => bookingsApi.createBooking(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bookings'] });
    },
  });
}

export function useBookings(enabled = true) {
  return useQuery({
    queryKey: ['bookings'],
    queryFn: bookingsApi.getBookings,
    enabled,
  });
}

export function useBooking(id: string) {
  return useQuery({
    queryKey: ['bookings', id],
    queryFn: () => bookingsApi.getBooking(id),
    enabled: !!id,
  });
}

export function useCancelBooking() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: (id: string) => bookingsApi.cancelBooking(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bookings'] });
    },
  });
}

export function useBookingTickets(bookingId: string) {
  return useQuery({
    queryKey: ['bookings', bookingId, 'tickets'],
    queryFn: () => bookingsApi.getBookingTickets(bookingId),
    enabled: !!bookingId,
  });
}
