import type { UserRole } from './common';

export interface User {
  id: string;
  email: string;
  fullName: string;
  phone: string;
  role: UserRole;
  isActive?: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  fullName: string;
  phone: string;
  role?: 'customer' | 'organizer';
}

export interface AuthResponse {
  user: User;
  token: string;
}

export interface OrganizerRegisterRequest {
  organizationName: string;
  contactEmail: string;
  contactPhone: string;
  description: string;
  address: string;
  verificationDocument: string;
}
