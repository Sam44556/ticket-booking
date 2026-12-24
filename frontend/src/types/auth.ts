import type { UserRole } from './common';

export interface User {
  id: string;
  email: string;
  fullName: string;
  phone: string;
  role: UserRole;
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
}

export interface AuthResponse {
  user: User;
  token: string;
}

export interface OrganizerRegisterRequest {
  businessName: string;
  businessEmail: string;
  businessPhone: string;
  businessAddress: string;
  tinNumber: string;
  bankAccountName: string;
  bankAccountNumber: string;
  bankName: string;
}
