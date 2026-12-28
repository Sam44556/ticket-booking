import axios from 'axios';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { OrganizerApplicationPage } from './OrganizerApplicationPage';
import { organizerApi } from './api';
import { authApi } from '../auth/api';
import { useAuthStore } from '../../store/authStore';
import type { Organizer } from '../../types/api';
import type { User } from '../../types/auth';

vi.mock('./api', () => ({
  organizerApi: {
    getOrganizerProfile: vi.fn(),
    registerOrganizer: vi.fn(),
  },
}));

vi.mock('../auth/api', () => ({
  authApi: { refreshSession: vi.fn() },
}));

const testUser: User = {
  id: 'user-1',
  email: 'organizer@example.com',
  fullName: 'Organizer Applicant',
  phone: '1234567890',
  role: 'customer',
  createdAt: '',
  updatedAt: '',
};

const organizerProfile: Organizer = {
  id: 'organizer-1',
  userId: testUser.id,
  organizationName: 'City Hall',
  contactEmail: testUser.email,
  contactPhone: testUser.phone,
  description: '',
  address: '',
  verificationStatus: 'pending',
  createdAt: '',
  updatedAt: '',
};

function renderApplicationPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/organizer/application']}>
        <Routes>
          <Route path="/organizer/application" element={<OrganizerApplicationPage />} />
          <Route path="/organizer/dashboard" element={<h1>Organizer dashboard</h1>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  vi.mocked(organizerApi.registerOrganizer).mockResolvedValue(organizerProfile);
  useAuthStore.setState({ user: testUser, token: 'old-token', isAuthenticated: true });
});

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
  vi.restoreAllMocks();
});

describe('OrganizerApplicationPage', () => {
  it('explains that a pending application is being reviewed', async () => {
    vi.mocked(organizerApi.getOrganizerProfile).mockResolvedValue(organizerProfile);

    renderApplicationPage();

    expect(await screen.findByRole('heading', { name: 'Application under review' })).toBeInTheDocument();
    expect(screen.getByText(/access organizer tools after an administrator approves/i)).toBeInTheDocument();
  });

  it('offers the application form when the user has no organizer profile', async () => {
    const notFound = Object.assign(new Error('not found'), { response: { status: 404 } });
    vi.spyOn(axios, 'isAxiosError').mockReturnValue(true);
    vi.mocked(organizerApi.getOrganizerProfile).mockRejectedValue(notFound);

    renderApplicationPage();

    expect(await screen.findByRole('heading', { name: 'Apply to become an organizer' })).toBeInTheDocument();
    expect(screen.getByLabelText('Organization name')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Submit application' })).toBeInTheDocument();
  });

  it('submits organization details and shows the pending review status', async () => {
    const user = userEvent.setup();
    const notFound = Object.assign(new Error('not found'), { response: { status: 404 } });
    vi.spyOn(axios, 'isAxiosError').mockReturnValue(true);
    vi.mocked(organizerApi.getOrganizerProfile)
      .mockRejectedValueOnce(notFound)
      .mockResolvedValue(organizerProfile);

    renderApplicationPage();

    await screen.findByRole('heading', { name: 'Apply to become an organizer' });
    await user.type(screen.getByLabelText('Organization name'), 'City Hall');
    await user.clear(screen.getByLabelText('Contact email'));
    await user.type(screen.getByLabelText('Contact email'), 'organizer@example.com');
    await user.clear(screen.getByLabelText('Contact phone'));
    await user.type(screen.getByLabelText('Contact phone'), '1234567890');
    await user.type(screen.getByLabelText('Address'), '1 Main Street');
    await user.type(screen.getByLabelText('Description'), 'A local event venue');
    const photoFile = new File(['fake-image-bytes'], 'license.png', { type: 'image/png' });
    await user.upload(screen.getByLabelText('Legal Organization Verification Photo'), photoFile);
    await waitFor(() => expect(screen.getByAltText('Organization verification preview')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: 'Submit application' }));

    await screen.findByRole('heading', { name: 'Application under review' });
    expect(organizerApi.registerOrganizer).toHaveBeenCalledWith(
      expect.objectContaining({
        organizationName: 'City Hall',
        contactEmail: 'organizer@example.com',
        contactPhone: '1234567890',
        address: '1 Main Street',
        description: 'A local event venue',
        verificationDocument: expect.stringMatching(/^data:image\/png;base64,/),
      })
    );
  });

  it('refreshes the session and opens organizer tools after approval', async () => {
    vi.mocked(organizerApi.getOrganizerProfile).mockResolvedValue({
      ...organizerProfile,
      verificationStatus: 'approved',
    });
    const approvedUser = { ...testUser, role: 'organizer' as const, isActive: true };
    vi.mocked(authApi.refreshSession).mockResolvedValue({ user: approvedUser, token: 'new-token' });

    renderApplicationPage();

    await waitFor(() => expect(screen.getByRole('heading', { name: 'Organizer dashboard' })).toBeInTheDocument());
    expect(useAuthStore.getState().user?.role).toBe('organizer');
    expect(useAuthStore.getState().token).toBe('new-token');
  });
});
