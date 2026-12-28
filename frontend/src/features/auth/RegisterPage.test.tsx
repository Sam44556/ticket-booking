import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RegisterPage } from './RegisterPage';
import { OrganizerApprovalGate } from '../organizer/OrganizerApprovalGate';
import { authApi } from './api';
import { organizerApi } from '../organizer/api';
import { useAuthStore } from '../../store/authStore';
import type { Organizer } from '../../types/api';
import type { User } from '../../types/auth';

vi.mock('./api', () => ({
  authApi: {
    register: vi.fn(),
    login: vi.fn(),
    refreshSession: vi.fn(),
    getProfile: vi.fn(),
  },
}));

vi.mock('../organizer/api', () => ({
  organizerApi: {
    registerOrganizer: vi.fn(),
    getOrganizerProfile: vi.fn(),
  },
}));

const registeredAttendee: User = {
  id: 'user-1',
  email: 'attendee@example.com',
  fullName: 'Attendee User',
  phone: '+251912345678',
  role: 'customer',
  isActive: true,
  createdAt: '',
  updatedAt: '',
};

const pendingOrganizerUser: User = {
  id: 'user-2',
  email: 'org@example.com',
  fullName: 'Organizer User',
  phone: '+251912345678',
  role: 'organizer',
  isActive: false,
  createdAt: '',
  updatedAt: '',
};

const pendingOrganizer: Organizer = {
  id: 'org-1',
  userId: pendingOrganizerUser.id,
  organizationName: 'Addis Live Events',
  contactEmail: pendingOrganizerUser.email,
  contactPhone: pendingOrganizerUser.phone,
  description: 'Concerts and festivals',
  address: 'Bole, Addis Ababa',
  verificationStatus: 'pending',
  createdAt: '',
  updatedAt: '',
};

function renderRegisterPage(initialEntry = '/register') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialEntry]}>
        <Routes>
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/login" element={<h1>Sign in page</h1>} />
          <Route
            path="/organizer/dashboard"
            element={
              <OrganizerApprovalGate>
                <h1>Organizer overview</h1>
              </OrganizerApprovalGate>
            }
          />
        </Routes>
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

describe('RegisterPage', () => {
  it('registers an organizer with role organizer, inactive status, and shows pending approval on the organizer page', async () => {
    const user = userEvent.setup();
    vi.mocked(authApi.register).mockResolvedValue(pendingOrganizerUser);
    vi.mocked(authApi.login).mockResolvedValue({ user: pendingOrganizerUser, token: 'jwt-token' });
    vi.mocked(organizerApi.registerOrganizer).mockResolvedValue(pendingOrganizer);
    vi.mocked(organizerApi.getOrganizerProfile).mockResolvedValue(pendingOrganizer);

    renderRegisterPage('/register?role=organizer');

    await user.type(screen.getByLabelText('Full Name'), 'Organizer User');
    await user.type(screen.getByLabelText('Email'), 'org@example.com');
    await user.type(screen.getByLabelText('Phone'), '+251912345678');
    await user.type(screen.getByLabelText('Password'), 'password123');
    await user.type(screen.getByLabelText('Organization Name'), 'Addis Live Events');
    await user.type(screen.getByLabelText('Address'), 'Bole, Addis Ababa');
    await user.type(screen.getByLabelText('Description'), 'Concerts and festivals');
    const photoFile = new File(['fake-image-bytes'], 'license.png', { type: 'image/png' });
    await user.upload(screen.getByLabelText('Legal Organization Verification Photo'), photoFile);
    await waitFor(() => expect(screen.getByAltText('Organization verification preview')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /submit organizer request/i }));

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Application under review' })).toBeInTheDocument();
    });
    expect(screen.getByText(/your request is being processed/i)).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Organizer overview' })).not.toBeInTheDocument();
    expect(authApi.register).toHaveBeenCalledWith({
      fullName: 'Organizer User',
      email: 'org@example.com',
      phone: '+251912345678',
      password: 'password123',
      role: 'organizer',
    });
    expect(useAuthStore.getState().user?.role).toBe('organizer');
    expect(useAuthStore.getState().user?.isActive).toBe(false);
    expect(organizerApi.registerOrganizer).toHaveBeenCalledWith(
      expect.objectContaining({
        organizationName: 'Addis Live Events',
        contactEmail: 'org@example.com',
        contactPhone: '+251912345678',
        address: 'Bole, Addis Ababa',
        description: 'Concerts and festivals',
        verificationDocument: expect.stringMatching(/^data:image\/png;base64,/),
      })
    );
  });

  it('registers an attendee and navigates to login', async () => {
    const user = userEvent.setup();
    vi.mocked(authApi.register).mockResolvedValue(registeredAttendee);

    renderRegisterPage('/register');

    await user.type(screen.getByLabelText('Full Name'), 'Attendee User');
    await user.type(screen.getByLabelText('Email'), 'attendee@example.com');
    await user.type(screen.getByLabelText('Phone'), '+251912345678');
    await user.type(screen.getByLabelText('Password'), 'password123');
    await user.click(screen.getByRole('button', { name: /create account/i }));

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Sign in page' })).toBeInTheDocument();
    });
    expect(organizerApi.registerOrganizer).not.toHaveBeenCalled();
  });
});
