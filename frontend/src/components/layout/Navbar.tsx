import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { ArrowRight, LogOut, Menu, Ticket, User, X } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';

export function Navbar() {
  const { user, isAuthenticated, clearAuth } = useAuthStore();
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);
  const isHome = location.pathname === '/';

  const handleLogout = () => {
    clearAuth();
    navigate('/');
    setMenuOpen(false);
  };

  const getDashboardLink = () => {
    if (!user) return '/';
    
    switch (user.role) {
      case 'admin':
        return '/admin/dashboard';
      case 'organizer':
        return '/organizer/dashboard';
      case 'pos_operator':
        return '/pos/dashboard';
      case 'scanner':
        return '/scanner/dashboard';
      default:
        return '/attendee/dashboard';
    }
  };

  const closeMenu = () => setMenuOpen(false);

  return (
    <header className={`site-nav${isHome ? ' site-nav-hero' : ''}`}>
      <div className="nav-inner">
        <Link to="/" className="brand" aria-label="Evently home" onClick={closeMenu}>
          <span className="brand-mark"><Ticket size={19} strokeWidth={2.5} /></span>
          <span>event<span className="brand-accent">ly</span></span>
        </Link>
        <nav className={`nav-links${menuOpen ? ' nav-links-open' : ''}`} aria-label="Main navigation">
          <Link to="/" className={isHome ? 'nav-link nav-link-active' : 'nav-link'} onClick={closeMenu}>Home</Link>
          <Link to="/events" className={location.pathname.startsWith('/events') ? 'nav-link nav-link-active' : 'nav-link'} onClick={closeMenu}>Events</Link>
          <Link to="/events" className="nav-link" onClick={closeMenu}>Categories</Link>
          <Link to="/events" className="nav-link nav-location" onClick={closeMenu}>Explore</Link>
          {isAuthenticated && <Link to={getDashboardLink()} className="nav-link nav-dashboard" onClick={closeMenu}>Dashboard</Link>}
        </nav>
        <div className="nav-actions">
          {isAuthenticated && user ? (
            <>
              <Link className="nav-user" to={getDashboardLink()} title={`${user.fullName} dashboard`}>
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
