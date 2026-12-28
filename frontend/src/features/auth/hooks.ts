import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { authApi } from './api';
import { organizerApi } from '../organizer/api';
import { useAuthStore } from '../../store/authStore';
import type { LoginRequest, RegisterRequest } from '../../types/auth';

export interface RegisterOrganizerAccountRequest extends RegisterRequest {
  organizationName: string;
  address: string;
  description: string;
  verificationDocument: string;
}

export function useLogin() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const setAuth = useAuthStore((state) => state.setAuth);

  return useMutation({
    mutationFn: (data: LoginRequest) => authApi.login(data),
    onSuccess: (response) => {
      setAuth(response.user, response.token);

      if (response.user.role === 'organizer' || response.user.role === 'customer') {
        void queryClient.prefetchQuery({
          queryKey: ['organizer', 'profile'],
          queryFn: organizerApi.getOrganizerProfile,
        });
      }

      // Navigate based on role
      switch (response.user.role) {
        case 'admin':
          navigate('/admin/dashboard');
          break;
        case 'organizer':
          navigate('/organizer/dashboard');
          break;
        case 'pos_operator':
          navigate('/pos/dashboard');
          break;
        case 'scanner':
          navigate('/scanner/dashboard');
          break;
        case 'customer':
          navigate('/attendee/dashboard');
          break;
        default:
          navigate('/events');
      }
    },
  });
}

export function useRegister() {
  const navigate = useNavigate();

  return useMutation({
    mutationFn: (data: RegisterRequest) => authApi.register(data),
    onSuccess: () => {
      navigate('/login', { state: { registered: true } });
    },
  });
}

export function useRegisterOrganizerAccount() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const setAuth = useAuthStore((state) => state.setAuth);

  return useMutation({
    mutationFn: async (data: RegisterOrganizerAccountRequest) => {
      const currentAuth = useAuthStore.getState();
      if (!currentAuth.isAuthenticated || currentAuth.user?.email !== data.email) {
        await authApi.register({
          fullName: data.fullName,
          email: data.email,
          phone: data.phone,
          password: data.password,
          role: 'organizer',
        });
        const session = await authApi.login({
          email: data.email,
          password: data.password,
        });
        setAuth(session.user, session.token);
      }

      return organizerApi.registerOrganizer({
        organizationName: data.organizationName,
        contactEmail: data.email,
        contactPhone: data.phone,
        address: data.address,
        description: data.description,
        verificationDocument: data.verificationDocument,
      });
    },
    onSuccess: (organizer) => {
      queryClient.setQueryData(['organizer', 'profile'], organizer);
      navigate('/organizer/dashboard', { state: { submitted: true } });
    },
  });
}

export function useProfile() {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);

  return useQuery({
    queryKey: ['profile'],
    queryFn: authApi.getProfile,
    enabled: isAuthenticated,
  });
}
