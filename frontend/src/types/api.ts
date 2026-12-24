import type { EventStatus, BookingStatus, PaymentStatus, PayoutStatus } from './common';

// Event Types
export interface Event {
  id: string;
  organizerId: string;
  name: string;
  description: string;
  venue: string;
  venueAddress?: string;
  category?: string;
  startDate: string;
  endDate: string;
  status: EventStatus;
  imageUrl?: string;
  createdAt: string;
  updatedAt: string;
}

export type CreateEventRequest = {
  name: string;
  description: string;
  venue: string;
  venueAddress: string;
  category: string;
  startDate: string;
  endDate: string;
  imageUrl?: string;
};

export type UpdateEventRequest = Partial<CreateEventRequest>;

// Ticket Types
export interface TicketType {
  id: string;
  eventId: string;
  name: string;
  description: string;
  priceInCents: number;
  quantity: number;
  quantitySold: number;
  salesStartDate: string;
  salesEndDate: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateTicketTypeRequest {
  name: string;
  description: string;
  priceInCents: number;
  quantity: number;
  salesStartDate: string;
  salesEndDate: string;
}

export type UpdateTicketTypeRequest = Partial<CreateTicketTypeRequest>;

// Booking Types
export interface BookingItem {
  ticketTypeId: string;
  quantity: number;
  priceInCents: number;
}

export interface Booking {
  id: string;
  userId: string;
  eventId: string;
  status: BookingStatus;
  totalAmountInCents: number;
  items: BookingItem[];
  createdAt: string;
  updatedAt: string;
}

export interface CreateBookingRequest {
  eventId: string;
  buyerName: string;
  buyerEmail: string;
  buyerPhone: string;
  idempotencyKey: string;
  items: Array<{
    ticketTypeId: string;
    quantity: number;
  }>;
}

// Payment Types
export interface Payment {
  id: string;
  bookingId: string;
  userId: string;
  amountInCents: number;
  status: PaymentStatus;
  paymentMethod: string;
  transactionRef?: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreatePaymentRequest {
  bookingId: string;
  paymentMethod: string;
  idempotencyKey: string;
}

export interface ProcessPaymentRequest {
  transactionRef: string;
}

// POS Types
export interface POSSale {
  id: string;
  eventId: string;
  operatorId: string;
  items: BookingItem[];
  totalAmountInCents: number;
  paymentMethod: string;
  createdAt: string;
}

export interface CreatePOSSaleRequest {
  eventId: string;
  items: Array<{
    ticketTypeId: string;
    quantity: number;
  }>;
  paymentMethod: string;
}

export interface POSStaffMember {
  id: string;
  userId: string;
  eventId: string;
  assignedBy: string;
  assignedAt: string;
}

// Check-in Types
export interface CheckIn {
  id: string;
  ticketId: string;
  eventId: string;
  scannedBy: string;
  scannedAt: string;
  status: string;
}

export interface ScanTicketRequest {
  ticketIdentifier: string;
  eventId: string;
}

export interface Ticket {
  id: string;
  bookingId: string;
  ticketTypeId: string;
  userId: string;
  eventId: string;
  uniqueIdentifier: string;
  qrCode: string;
  isCheckedIn: boolean;
  checkedInAt?: string;
  createdAt: string;
}

// Payout Types
export interface Payout {
  id: string;
  organizerId: string;
  amountInCents: number;
  status: PayoutStatus;
  requestedAt: string;
  processedAt?: string;
  rejectionReason?: string;
}

export interface RequestPayoutRequest {
  amountInCents: number;
}

export interface Balance {
  organizerId: string;
  availableBalanceInCents: number;
  pendingBalanceInCents: number;
  totalEarnedInCents: number;
  lastUpdated: string;
}

// Organizer Types
export interface Organizer {
  id: string;
  userId: string;
  businessName: string;
  businessEmail: string;
  businessPhone: string;
  businessAddress: string;
  tinNumber: string;
  bankAccountName: string;
  bankAccountNumber: string;
  bankName: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

// Analytics Types
export interface EventSalesStats {
  eventId: string;
  totalRevenue: number;
  totalTicketsSold: number;
  totalBookings: number;
  ticketTypeBreakdown: Array<{
    ticketTypeId: string;
    name: string;
    sold: number;
    revenue: number;
  }>;
}

export interface DashboardStats {
  totalEvents: number;
  totalRevenue: number;
  totalTicketsSold: number;
  totalBookings: number;
}
