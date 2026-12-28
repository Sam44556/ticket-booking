import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { OrganizerStaffPage } from './OrganizerStaffPage';
import { organizerApi } from './api';
import { useAuthStore } from '../../store/authStore';

vi.mock('./api', () => ({
  organizerApi: {
    getPOSStaff: vi.fn(),
    createStaffMember: vi.fn(),
    updateStaffRole: vi.fn(),
    removePOSStaff: vi.fn(),
  },
}));

function renderStaffPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  useAuthStore.setState({
    user: {
      id: 'org-user-1',
      email: 'org@example.com',
      fullName: 'Organizer',
      phone: '+251911000000',
      role: 'organizer',
      isActive: true,
      createdAt: '',
      updatedAt: '',
    },
    token: 'token',
    isAuthenticated: true,
  });

  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <OrganizerStaffPage />
      </MemoryRouter>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
});

describe('OrganizerStaffPage', () => {
  it('allows an organizer to create a POS operator or scanner account', async () => {
    const user = userEvent.setup();
    vi.mocked(organizerApi.getPOSStaff)
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([
        {
          id: 'staff-1',
          userId: 'u-scanner-1',
          fullName: 'Gate Scanner',
          email: 'scanner@example.com',
          phone: '+251911223344',
          role: 'scanner',
          assignedBy: 'org-user-1',
          createdAt: '2026-12-28T10:00:00Z',
        },
      ]);
    vi.mocked(organizerApi.createStaffMember).mockResolvedValue({
      id: 'staff-1',
      userId: 'u-scanner-1',
      fullName: 'Gate Scanner',
      email: 'scanner@example.com',
      phone: '+251911223344',
      role: 'scanner',
      assignedBy: 'org-user-1',
    });

    renderStaffPage();

    expect(await screen.findByRole('heading', { name: /no pos or scanner accounts yet/i })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /add pos \/ scanner/i }));
    await user.type(screen.getByLabelText('Full Name'), 'Gate Scanner');
    await user.type(screen.getByLabelText('Email'), 'scanner@example.com');
    await user.type(screen.getByLabelText('Phone'), '+251911223344');
    await user.type(screen.getByLabelText('Password'), 'password123');
    await user.selectOptions(screen.getByLabelText('Account Role'), 'scanner');
    await user.click(screen.getByRole('button', { name: 'Create account' }));

    await waitFor(() => {
      expect(organizerApi.createStaffMember).toHaveBeenCalledWith({
        fullName: 'Gate Scanner',
        email: 'scanner@example.com',
        phone: '+251911223344',
        password: 'password123',
        role: 'scanner',
      });
    });
    expect(await screen.findByText('Gate Scanner')).toBeInTheDocument();
  });
});
