import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { ScannerDashboard } from './ScannerDashboard';
import { CheckInHistoryPage } from './CheckInHistoryPage';
import { useMyCheckIns, useScannerEvents, useScanTicket } from './hooks';
import { useAuthStore } from '../../store/authStore';
import type { CheckIn, Event } from '../../types/api';

vi.mock('html5-qrcode', () => ({
  Html5QrcodeScanner: vi.fn().mockImplementation(function () {
    return {
      render: vi.fn(),
      clear: vi.fn().mockResolvedValue(undefined),
    };
  }),
}));

vi.mock('./hooks', () => ({
  useScannerEvents: vi.fn(),
  useMyCheckIns: vi.fn(),
  useScanTicket: vi.fn(),
}));

const sampleEvents: Event[] = [
  {
    id: 'ev-1',
    organizerId: 'org-1',
    name: 'Summer Festival',
    description: 'Live concert',
    category: 'concert',
    venue: 'Main Arena',
    startDate: '2027-02-01T18:00:00Z',
    endDate: '2027-02-01T23:00:00Z',
    status: 'published',
    createdAt: '',
    updatedAt: '',
  },
];

const sampleCheckIns: CheckIn[] = [
  {
    id: 'ci-1',
    ticketId: 'ticket-abc-123',
    eventId: 'ev-1',
    scannedBy: 'scan-1',
    scannedAt: '2026-12-28T19:00:00Z',
    status: 'checked_in',
  },
];

beforeEach(() => {
  useAuthStore.setState({
    user: {
      id: 'scan-1',
      email: 'scanner@example.com',
      fullName: 'Gate Scanner',
      phone: '0911000000',
      role: 'scanner',
      createdAt: '',
      updatedAt: '',
    },
    token: 'tok',
    isAuthenticated: true,
  });

  vi.mocked(useScannerEvents).mockReturnValue({
    data: sampleEvents,
    isLoading: false,
    error: null,
  } as ReturnType<typeof useScannerEvents>);

  vi.mocked(useMyCheckIns).mockReturnValue({
    data: sampleCheckIns,
    isLoading: false,
    error: null,
  } as ReturnType<typeof useMyCheckIns>);
});

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
  vi.clearAllMocks();
});

describe('Scanner pages', () => {
  it('checks in a ticket manually on ScannerDashboard and shows the result', async () => {
    const user = userEvent.setup();
    const mutate = vi.fn((_, options) => {
      options?.onSuccess?.({
        id: 'ci-2',
        ticketId: 'ticket-9988',
        eventId: 'ev-1',
        scannedBy: 'scan-1',
        scannedAt: '2026-12-28T20:00:00Z',
        status: 'checked_in',
      });
    });

    vi.mocked(useScanTicket).mockReturnValue({
      mutate,
      isPending: false,
    } as unknown as ReturnType<typeof useScanTicket>);

    render(
      <MemoryRouter>
        <ScannerDashboard />
      </MemoryRouter>
    );

    expect(screen.getByText('Summer Festival')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Manual/i }));
    await user.type(screen.getByLabelText(/Enter QR Token or Ticket Code/i), 'TKT-11111111');
    await user.click(screen.getByRole('button', { name: 'Check In' }));

    expect(mutate).toHaveBeenCalledWith(
      { ticketIdentifier: 'TKT-11111111', eventId: 'ev-1' },
      expect.any(Object)
    );
    expect(screen.getByText(/checked in successfully/i)).toBeInTheDocument();
  });

  it('renders and filters CheckInHistoryPage', async () => {
    const user = userEvent.setup();
    vi.mocked(useScanTicket).mockReturnValue({
      mutate: vi.fn(),
      isPending: false,
    } as unknown as ReturnType<typeof useScanTicket>);

    render(
      <MemoryRouter>
        <CheckInHistoryPage />
      </MemoryRouter>
    );

    expect(screen.getByText('ticket-abc-123')).toBeInTheDocument();
    await user.type(screen.getByLabelText('Search check-ins'), 'does-not-match');
    expect(screen.queryByText('ticket-abc-123')).not.toBeInTheDocument();
  });
});
