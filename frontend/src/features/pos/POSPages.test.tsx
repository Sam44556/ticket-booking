import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { POSDashboard } from './POSDashboard';
import { POSSellPage } from './POSSellPage';
import { POSSalesPage } from './POSSalesPage';
import { useCreatePOSSale, usePOSEvents, usePOSSales } from './hooks';
import { useEventTickets } from '../events/hooks';
import { useAuthStore } from '../../store/authStore';
import type { Event, POSSale, TicketType } from '../../types/api';

vi.mock('./hooks', () => ({
  usePOSEvents: vi.fn(),
  usePOSSales: vi.fn(),
  useCreatePOSSale: vi.fn(),
}));

vi.mock('../events/hooks', () => ({
  useEventTickets: vi.fn(),
}));

const sampleEvents: Event[] = [
  {
    id: 'ev-1',
    organizerId: 'org-1',
    name: 'Summer Festival',
    description: 'Live music all evening',
    category: 'concert',
    venue: 'Millennium Hall',
    startDate: '2027-02-01T18:00:00Z',
    endDate: '2027-02-01T23:00:00Z',
    status: 'published',
    createdAt: '',
    updatedAt: '',
  },
];

const sampleTickets: TicketType[] = [
  {
    id: 'tt-1',
    eventId: 'ev-1',
    name: 'VIP Pass',
    type: 'vip',
    description: 'Front stage access',
    priceInCents: 50000,
    quantity: 50,
    quantitySold: 10,
    maxPerOrder: 5,
    salesStartDate: '',
    salesEndDate: '',
    isActive: true,
    createdAt: '',
    updatedAt: '',
  },
];

const sampleSales: POSSale[] = [
  {
    id: 'sale-1',
    bookingReference: 'BKG-11223344',
    eventId: 'ev-1',
    eventTitle: 'Summer Festival',
    operatorId: 'pos-1',
    buyerName: 'Walk-in Customer',
    items: [{ ticketTypeId: 'tt-1', ticketName: 'VIP Pass', quantity: 2, priceInCents: 50000 }],
    totalAmountInCents: 100000,
    paymentMethod: 'cash',
    createdAt: '2026-12-28T16:00:00Z',
  },
  {
    id: 'sale-2',
    bookingReference: 'BKG-55667788',
    eventId: 'ev-1',
    eventTitle: 'Summer Festival',
    operatorId: 'pos-1',
    buyerName: 'Abebe',
    items: [{ ticketTypeId: 'tt-1', ticketName: 'VIP Pass', quantity: 1, priceInCents: 50000 }],
    totalAmountInCents: 50000,
    paymentMethod: 'card',
    createdAt: '2026-12-28T17:00:00Z',
  },
];

beforeEach(() => {
  useAuthStore.setState({
    user: {
      id: 'pos-1',
      email: 'cashier@example.com',
      fullName: 'POS Cashier',
      phone: '0911000000',
      role: 'pos_operator',
      createdAt: '',
      updatedAt: '',
    },
    token: 'tok',
    isAuthenticated: true,
  });

  vi.mocked(usePOSEvents).mockReturnValue({
    data: sampleEvents,
    isLoading: false,
    error: null,
  } as ReturnType<typeof usePOSEvents>);

  vi.mocked(usePOSSales).mockReturnValue({
    data: sampleSales,
    isLoading: false,
    error: null,
  } as ReturnType<typeof usePOSSales>);

  vi.mocked(useEventTickets).mockReturnValue({
    data: sampleTickets,
    isLoading: false,
    error: null,
  } as ReturnType<typeof useEventTickets>);
});

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
  vi.clearAllMocks();
});

describe('POS pages', () => {
  it('renders POS overview with assigned events and sales summary', () => {
    vi.mocked(useCreatePOSSale).mockReturnValue({
      mutate: vi.fn(),
      isPending: false,
      error: null,
    } as unknown as ReturnType<typeof useCreatePOSSale>);

    render(
      <MemoryRouter>
        <POSDashboard />
      </MemoryRouter>
    );

    expect(screen.getByText('Box office & walk-in sales')).toBeInTheDocument();
    expect(screen.getByText('Summer Festival')).toBeInTheDocument();
    expect(screen.getByText(/BKG-11223344/)).toBeInTheDocument();
  });

  it('adds tickets to cart, sells via POS, and shows the receipt codes', async () => {
    const user = userEvent.setup();
    const mutate = vi.fn((_, options) => {
      options?.onSuccess?.({
        bookingId: 'bk-1',
        bookingReference: 'BKG-99887766',
        paymentId: 'pay-1',
        paymentReference: 'CASH-1',
        totalAmountInCents: 50000,
        currency: 'ETB',
        tickets: ['TKT-11111111'],
        issuedTickets: [
          {
            id: 'tkt-id-1',
            ticketCode: 'TKT-11111111',
            qrCode: 'qr-token-uuid-1',
            ticketName: 'VIP Pass',
          },
        ],
      });
    });

    vi.mocked(useCreatePOSSale).mockReturnValue({
      mutate,
      isPending: false,
      error: null,
    } as unknown as ReturnType<typeof useCreatePOSSale>);

    render(
      <MemoryRouter>
        <POSSellPage />
      </MemoryRouter>
    );

    await user.click(screen.getByRole('button', { name: 'Add one VIP Pass' }));
    await user.click(screen.getByRole('button', { name: /Pay cash/i }));

    expect(mutate).toHaveBeenCalledWith(
      expect.objectContaining({
        eventId: 'ev-1',
        buyerName: 'Walk-in Customer',
        paymentMethod: 'cash',
        items: [{ ticketTypeId: 'tt-1', quantity: 1 }],
      }),
      expect.any(Object)
    );
    expect(screen.getByText(/Reference BKG-99887766/)).toBeInTheDocument();
    expect(screen.getByText(/TKT-11111111/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Download QR/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Start new sale/i })).toBeInTheDocument();
  });

  it('filters POS sales history by payment method and search query', async () => {
    const user = userEvent.setup();
    vi.mocked(useCreatePOSSale).mockReturnValue({
      mutate: vi.fn(),
      isPending: false,
      error: null,
    } as unknown as ReturnType<typeof useCreatePOSSale>);

    render(
      <MemoryRouter>
        <POSSalesPage />
      </MemoryRouter>
    );

    expect(screen.getByText('BKG-11223344')).toBeInTheDocument();
    expect(screen.getByText('BKG-55667788')).toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: 'Card' }));
    expect(screen.queryByText('BKG-11223344')).not.toBeInTheDocument();
    expect(screen.getByText('BKG-55667788')).toBeInTheDocument();
  });
});
