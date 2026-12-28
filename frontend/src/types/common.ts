// Common types used across the application
export type UserRole = 'admin' | 'organizer' | 'customer' | 'pos_operator' | 'scanner';

export type BookingStatus = 'pending' | 'confirmed' | 'cancelled';
export type PaymentStatus = 'pending' | 'completed' | 'failed' | 'refunded';
export type EventStatus = 'draft' | 'published' | 'cancelled' | 'completed';
export type PayoutStatus = 'pending' | 'approved' | 'rejected' | 'completed';

export interface PaginationParams {
  page?: number;
  limit?: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: {
    page: number;
    limit: number;
    totalPages: number;
    totalItems: number;
  };
}

export interface ApiError {
  error: string;
  message?: string;
  details?: Record<string, unknown>;
}
