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
export type TicketCategory = 'regular' | 'vip' | 'early_bird' | 'other';

export interface TicketType {
  id: string;
  eventId: string;
  name: string;
  type?: TicketCategory;
  description: string;
  priceInCents: number;
  quantity: number;
  quantitySold: number;
  maxPerOrder?: number;
  salesStartDate: string;
  salesEndDate: string;
  isActive?: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface CreateTicketTypeRequest {
  name: string;
  type?: TicketCategory;
  description: string;
  priceInCents: number;
  quantity: number;
  maxPerOrder?: number;
  salesStartDate?: string;
  salesEndDate?: string;
  isActive?: boolean;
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
export interface POSSaleItem {
  ticketTypeId: string;
  ticketName?: string;
  quantity: number;
  priceInCents: number;
  subtotalInCents?: number;
}

export interface POSSale {
  id: string;
  bookingReference?: string;
  eventId: string;
  eventTitle?: string;
  operatorId: string;
  buyerName?: string;
  items: POSSaleItem[];
  totalAmountInCents: number;
  currency?: string;
  paymentMethod: string;
  status?: string;
  createdAt: string;
}

export interface CreatePOSSaleRequest {
  eventId: string;
  buyerName?: string;
  buyerEmail?: string;
  buyerPhone?: string;
  idempotencyKey?: string;
  items: Array<{
    ticketTypeId: string;
    quantity: number;
  }>;
  paymentMethod: 'cash' | 'card';
}

export interface POSIssuedTicket {
  id: string;
  ticketCode: string;
  qrCode: string;
  ticketName?: string;
}

export interface POSSaleReceipt {
  bookingId: string;
  bookingReference: string;
  paymentId: string;
  paymentReference: string;
  totalAmountInCents: number;
  currency: string;
  paymentMethod?: string;
  tickets: string[];
  issuedTickets?: POSIssuedTicket[];
}

export interface POSStaffMember {
  id: string;
  organizerId?: string;
  userId: string;
  fullName?: string;
  email?: string;
  phone?: string;
  role: 'pos_operator' | 'scanner';
  eventId?: string;
  assignedBy: string;
  assignedAt?: string;
  createdAt?: string;
}

export interface CreateStaffMemberRequest {
  fullName: string;
  email: string;
  phone: string;
  password: string;
  role: 'pos_operator' | 'scanner';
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
export type PayoutMethod = 'bank_transfer' | 'mobile_money' | 'other';

export interface Payout {
  id: string;
  payoutReference?: string;
  organizerId: string;
  amountInCents: number;
  currency?: string;
  method?: PayoutMethod;
  status: PayoutStatus;
  requestedAt: string;
  processedAt?: string;
  rejectionReason?: string;
}

export interface RequestPayoutRequest {
  amountInCents: number;
  currency?: string;
  method: PayoutMethod;
  destinationDetails: Record<string, string>;
}

export interface Balance {
  organizerId: string;
  currency: string;
  availableAmount: number;
  pendingPayoutAmount: number;
  totalEarnedAmount: number;
}

// Organizer Types
export interface Organizer {
  id: string;
  userId: string;
  organizationName: string;
  contactEmail: string;
  contactPhone: string;
  description: string;
  address: string;
  verificationDocument?: string;
  verificationStatus: 'pending' | 'approved' | 'rejected';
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
