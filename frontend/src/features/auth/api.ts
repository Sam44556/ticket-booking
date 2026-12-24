import api from '../../lib/axios';
import type {
  LoginRequest, 
  RegisterRequest, 
  AuthResponse, 
  OrganizerRegisterRequest,
  User 
} from '../../types/auth';

export const authApi = {
  login: async (data: LoginRequest): Promise<AuthResponse> => {
    const response = await api.post<{
      accessToken: string;
      user: User;
    }>('/auth/login', data);
    return { token: response.data.accessToken, user: response.data.user };
  },

  register: async (data: RegisterRequest): Promise<User> => {
    const response = await api.post<User>('/auth/register', data);
    return response.data;
  },

  getProfile: async (): Promise<User> => {
    const response = await api.get<User>('/auth/profile');
    return response.data;
  },

  registerOrganizer: async (data: OrganizerRegisterRequest): Promise<void> => {
    await api.post('/organizers/register', data);
  },
};
