import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { AttendeeDashboard } from './AttendeeDashboard';
import { useBookings } from '../bookings/hooks';
import { useEvents } from '../events/hooks';
import { useAuthStore } from '../../store/authStore';
import type { Booking, Event } from '../../types/api';

vi.mock('../bookings/hooks', () => ({
  useBookings: vi.fn(),
}));

vi.mock('../events/hooks', () => ({
  useEvents: vi.fn(),
}));

const sampleBookings: Booking[] = [
  {
    id: 'bk-confirmed-1234',
    userId: 'u1',
    eventId: 'ev-1',
    status: 'confirmed',
    totalAmountInCents: 25000,
    items: [],
    createdAt: '2026-12-20T18:00:00Z',
    updatedAt: '2026-12-20T18:00:00Z',
  },
  {
    id: 'bk-pending-5678',
    userId: 'u1',
    eventId: 'ev-2',
    status: 'pending',
    totalAmountInCents: 15000,
    items: [],
    createdAt: '2026-12-21T18:00:00Z',
    updatedAt: '2026-12-21T18:00:00Z',
  },
];

const sampleEvents: Event[] = [
  {
    id: 'ev-1',
    organizerId: 'org-1',
    name: 'Addis Jazz Night',
    description: 'Live contemporary jazz under the city lights.',
    category: 'concert',
    venue: 'Skylight Stage',
    startDate: '2027-01-10T19:00:00Z',
    endDate: '2027-01-10T23:00:00Z',
    status: 'published',
    createdAt: '',
    updatedAt: '',
  },
  {
    id: 'ev-2',
    organizerId: 'org-1',
    name: 'Design Systems Summit',
    description: 'Full-day conference for frontend builders.',
    category: 'conference',
    venue: 'Millennium Hall',
    startDate: '2027-01-15T09:00:00Z',
    endDate: '2027-01-15T17:00:00Z',
    status: 'published',
    createdAt: '',
    updatedAt: '',
  },
];

beforeEach(() => {
  useAuthStore.setState({
    user: {
      id: 'u1',
      email: 'alex@example.com',
      fullName: 'Alex Mekonnen',
      phone: '0911000000',
      role: 'customer',
      createdAt: '',
      updatedAt: '',
    },
    token: 'tok',
    isAuthenticated: true,
  });

  vi.mocked(useBookings).mockReturnValue({
    data: sampleBookings,
    isLoading: false,
    error: null,
  } as ReturnType<typeof useBookings>);

  vi.mocked(useEvents).mockReturnValue({
    data: {
      data: sampleEvents,
      pagination: { page: 1, limit: 20, totalPages: 1, totalItems: 2 },
    },
    isLoading: false,
    error: null,
  } as ReturnType<typeof useEvents>);
});

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
  vi.clearAllMocks();
});

describe('AttendeeDashboard', () => {
  it('renders attendee content without organizer application prompts and supports interactive filters', async () => {
    const user = userEvent.setup();

    render(
      <MemoryRouter>
        <AttendeeDashboard />
      </MemoryRouter>
    );

    const main = within(screen.getByRole('main'));
    expect(main.getByRole('heading', { name: 'Welcome back, Alex.' })).toBeInTheDocument();
    expect(main.getByRole('link', { name: /Explore calendar/i })).toHaveAttribute('href', '/events');
    expect(main.getByRole('link', { name: /View bookings/i })).toHaveAttribute('href', '/attendee/bookings');
    expect(main.getByRole('link', { name: /Open tickets/i })).toHaveAttribute('href', '/tickets');

    expect(screen.queryByText(/organizer application/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/organizer request under review/i)).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: 'Confirmed (1)' }));
    expect(screen.getByText('#bk-confi')).toBeInTheDocument();
    expect(screen.queryByText('#bk-pendi')).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'conference' }));
    expect(screen.getByText('Design Systems Summit')).toBeInTheDocument();
    expect(screen.queryByText('Addis Jazz Night')).not.toBeInTheDocument();
  });
});
