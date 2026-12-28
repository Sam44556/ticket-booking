import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import {
  ArrowRight,
  Building2,
  CalendarDays,
  ClipboardCheck,
  LayoutDashboard,
  LogOut,
  Menu,
  ReceiptText,
  ScanLine,
  Ticket,
  User,
  Users,
  Wallet,
  X,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';
import { roleDashboardPaths } from '../../app/roleNavigation';
import type { UserRole } from '../../types/common';

interface NavigationItem {
  to: string;
  label: string;
  icon: LucideIcon;
};

const navigationByRole: Record<UserRole, NavigationItem[]> = {
  admin: [
    { to: '/admin/dashboard', label: 'Overview', icon: LayoutDashboard },
    { to: '/admin/organizers', label: 'Organizers', icon: Users },
    { to: '/admin/payouts', label: 'Payouts', icon: Wallet },
  ],
  organizer: [
    { to: '/organizer/dashboard', label: 'Overview', icon: LayoutDashboard },
    { to: '/organizer/events', label: 'My Events', icon: CalendarDays },
    { to: '/organizer/staff', label: 'POS & Scanners', icon: Users },
    { to: '/organizer/balance', label: 'Balance & payouts', icon: Wallet },
  ],
  customer: [
    { to: '/attendee/dashboard', label: 'Overview', icon: LayoutDashboard },
    { to: '/events', label: 'Browse events', icon: CalendarDays },
    { to: '/attendee/bookings', label: 'My bookings', icon: ClipboardCheck },
    { to: '/tickets', label: 'My tickets', icon: Ticket },
  ],
  pos_operator: [
    { to: '/pos/dashboard', label: 'Overview', icon: LayoutDashboard },
    { to: '/pos/sell', label: 'Sell tickets', icon: Ticket },
    { to: '/pos/sales', label: 'Sales history', icon: ReceiptText },
  ],
  scanner: [
    { to: '/scanner/dashboard', label: 'Scan tickets', icon: ScanLine },
    { to: '/scanner/history', label: 'Check-in history', icon: ClipboardCheck },
  ],
};

export function Navbar() {
  const { user, isAuthenticated, clearAuth } = useAuthStore();
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);
  const dashboardPath = user ? roleDashboardPaths[user.role] : '/';
  const isHome = location.pathname === '/' && (!user || user.role === 'customer');
  const roleClass = user ? ` site-nav-role-${user.role.replace('_', '-')}` : '';
  const publicLinks: NavigationItem[] = [
    { to: '/', label: 'Home', icon: LayoutDashboard },
    { to: '/events', label: 'Events', icon: CalendarDays },
    { to: '/register?role=organizer', label: 'Register as Organization', icon: Building2 },
  ];
  const navigationLinks = user ? navigationByRole[user.role] : publicLinks;
  const isActive = (to: string) => {
    if (to.includes('?')) {
      return `${location.pathname}${location.search}` === to;
    }
    return location.pathname === to || (to === '/events' && location.pathname.startsWith('/events'));
  };

  const handleLogout = () => {
    clearAuth();
    navigate('/');
    setMenuOpen(false);
  };

  const closeMenu = () => setMenuOpen(false);

  return (
    <header className={`site-nav${isHome ? ' site-nav-hero' : ''}${roleClass}`}>
      <div className="nav-inner">
        <Link to={dashboardPath} className="brand" aria-label="Evently home" onClick={closeMenu}>
          <span className="brand-mark"><Ticket size={19} strokeWidth={2.5} /></span>
          <span>event<span className="brand-accent">ly</span></span>
        </Link>
        <nav className={`nav-links${menuOpen ? ' nav-links-open' : ''}`} aria-label="Main navigation">
          {navigationLinks.map((item) => (
            <Link
              key={item.label}
              to={item.to}
              className={`nav-link${isActive(item.to) ? ' nav-link-active' : ''}`}
              aria-current={isActive(item.to) ? 'page' : undefined}
              onClick={closeMenu}
            >
              <item.icon size={15} aria-hidden="true" />
              <span>{item.label}</span>
            </Link>
          ))}
          {!isAuthenticated && (
            <Link to="/login" className="nav-mobile-login" onClick={closeMenu}>Log in</Link>
          )}
        </nav>
        <div className="nav-actions">
          {isAuthenticated && user ? (
            <>
              <Link className="nav-user" to={dashboardPath} title={`${user.fullName} dashboard`}>
                <span className="nav-avatar"><User size={16} /></span>
                <span className="nav-user-name">{user.fullName}</span>
              </Link>
              <button type="button" className="button button-outline nav-logout" onClick={handleLogout}><LogOut size={15} /> Sign out</button>
            </>
          ) : (
            <>
              <Link to="/login" className="nav-login">Log in</Link>
              <Link to="/register" className="button button-primary nav-register">Sign up <ArrowRight size={15} /></Link>
            </>
          )}
        </div>
        <button type="button" className="mobile-nav-toggle" aria-label={menuOpen ? 'Close menu' : 'Open menu'} aria-expanded={menuOpen} onClick={() => setMenuOpen((open) => !open)}>
          {menuOpen ? <X size={21} /> : <Menu size={21} />}
        </button>
      </div>
    </header>
  );
}
