import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { Navbar } from './Navbar';
import { useAuthStore } from '../../store/authStore';
import type { User } from '../../types/auth';
import type { UserRole } from '../../types/common';
import { RoleHomeRoute } from '../../app/RoleHomeRoute';
import { ProtectedRoute } from '../shared/ProtectedRoute';

const testUser = (role: UserRole): User => ({
  id: 'user-1',
  email: 'user@example.com',
  fullName: 'Test User',
  phone: '1234567890',
  role,
  createdAt: '',
  updatedAt: '',
});

function renderNavbar(role: UserRole) {
  useAuthStore.setState({ user: testUser(role), token: 'token', isAuthenticated: true });
  return render(
    <MemoryRouter>
      <Navbar />
    </MemoryRouter>
  );
}

afterEach(() => {
  cleanup();
  useAuthStore.getState().clearAuth();
});

describe('Navbar role navigation', () => {
  it('shows public browsing and sign-in navigation to guests', () => {
    useAuthStore.setState({ user: null, token: null, isAuthenticated: false });
    render(
      <MemoryRouter>
        <Navbar />
      </MemoryRouter>
    );
    const navigation = within(screen.getByRole('navigation', { name: 'Main navigation' }));

    expect(navigation.getByRole('link', { name: 'Home' })).toHaveAttribute('href', '/');
    expect(navigation.getByRole('link', { name: 'Events' })).toHaveAttribute('href', '/events');
    expect(navigation.getByRole('link', { name: 'Register as Organization' })).toHaveAttribute('href', '/register?role=organizer');
    expect(navigation.getByRole('link', { name: 'Log in' })).toHaveAttribute('href', '/login');
  });

  it('keeps public browsing links for customers and links to their dashboard', () => {
    renderNavbar('customer');
    const navigation = within(screen.getByRole('navigation', { name: 'Main navigation' }));

    expect(navigation.getByRole('link', { name: 'Overview' })).toHaveAttribute('href', '/attendee/dashboard');
    expect(navigation.getByRole('link', { name: 'Browse events' })).toHaveAttribute('href', '/events');
    expect(navigation.getByRole('link', { name: 'My bookings' })).toHaveAttribute('href', '/attendee/bookings');
    expect(navigation.getByRole('link', { name: 'My tickets' })).toHaveAttribute('href', '/tickets');
    expect(navigation.queryByRole('link', { name: 'Organizer application' })).not.toBeInTheDocument();
  });

  it.each([
    ['admin', ['Overview', 'Organizers', 'Payouts'], ['/admin/dashboard', '/admin/organizers', '/admin/payouts']],
    ['organizer', ['Overview', 'My Events', 'POS & Scanners', 'Balance & payouts'], ['/organizer/dashboard', '/organizer/events', '/organizer/staff', '/organizer/balance']],
    ['pos_operator', ['Overview', 'Sell tickets', 'Sales history'], ['/pos/dashboard', '/pos/sell', '/pos/sales']],
    ['scanner', ['Scan tickets', 'Check-in history'], ['/scanner/dashboard', '/scanner/history']],
  ] as const)('%s sees only its role navigation', (role, labels, paths) => {
    renderNavbar(role);
    const navigation = within(screen.getByRole('navigation', { name: 'Main navigation' }));

    expect(navigation.getAllByRole('link')).toHaveLength(labels.length);
    labels.forEach((label, index) => {
      expect(navigation.getByRole('link', { name: label })).toHaveAttribute('href', paths[index]);
    });
    expect(navigation.queryByRole('link', { name: 'Browse events' })).not.toBeInTheDocument();
    expect(navigation.queryByRole('link', { name: 'My bookings' })).not.toBeInTheDocument();
    expect(navigation.queryByRole('link', { name: 'My tickets' })).not.toBeInTheDocument();
  });

  it('sends staff away from the customer home page to their own dashboard', () => {
    useAuthStore.setState({ user: testUser('admin'), token: 'token', isAuthenticated: true });
    render(
      <MemoryRouter initialEntries={['/']}>
        <Routes>
          <Route path="/" element={<RoleHomeRoute />} />
          <Route path="/admin/dashboard" element={<h1>Admin workspace</h1>} />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByRole('heading', { name: 'Admin workspace' })).toBeInTheDocument();
  });

  it('redirects a user from another role’s page to their own dashboard', () => {
    useAuthStore.setState({ user: testUser('scanner'), token: 'token', isAuthenticated: true });
    render(
      <MemoryRouter initialEntries={['/admin/payouts']}>
        <Routes>
          <Route
            path="/admin/payouts"
            element={<ProtectedRoute allowedRoles={['admin']}><h1>Admin payouts</h1></ProtectedRoute>}
          />
          <Route path="/scanner/dashboard" element={<h1>Scanner workspace</h1>} />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByRole('heading', { name: 'Scanner workspace' })).toBeInTheDocument();
  });
});
