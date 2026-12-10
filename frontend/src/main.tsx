import React, { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, Routes, Route, Link, useNavigate } from 'react-router-dom';
import './index.css';

// ============ STYLES ============
const styles = {
  page: { minHeight: '100vh', backgroundColor: '#f9fafb' },
  container: { maxWidth: '80rem', margin: '0 auto' },
  card: { backgroundColor: 'white', borderRadius: '0.5rem', padding: '2rem', boxShadow: '0 1px 3px rgba(0,0,0,0.1)' },
  button: { padding: '0.5rem 1rem', borderRadius: '0.5rem', border: 'none', fontWeight: '500', cursor: 'pointer' },
  btnPrimary: { backgroundColor: '#2563eb', color: 'white' },
  btnSecondary: { backgroundColor: '#e5e7eb', color: '#374151' },
};

// ============ NAVBAR ============
function Navbar() {
  const navigate = useNavigate();
  const user = localStorage.getItem('user') ? JSON.parse(localStorage.getItem('user')!) : null;

  const handleLogout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    navigate('/');
  };

  return (
    <nav style={{ backgroundColor: 'white', borderBottom: '1px solid #e5e7eb', padding: '1rem 0', boxShadow: '0 1px 3px rgba(0,0,0,0.1)' }}>
      <div style={{ maxWidth: '80rem', margin: '0 auto', padding: '0 1rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Link to="/" style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', fontSize: '1.5rem', fontWeight: 'bold', color: '#111827', textDecoration: 'none' }}>
          🎫 Ticket Booking
        </Link>
        <div style={{ display: 'flex', gap: '1.5rem', alignItems: 'center' }}>
          <Link to="/events" style={{ color: '#374151', textDecoration: 'none', fontWeight: '500', cursor: 'pointer' }}>Events</Link>
          {user ? (
            <>
              <span style={{ color: '#6b7280' }}>Welcome, {user.full_name}!</span>
              <Link to="/dashboard" style={{ color: '#374151', textDecoration: 'none', fontWeight: '500', cursor: 'pointer' }}>Dashboard</Link>
              <button onClick={handleLogout} style={{ ...styles.button, ...styles.btnSecondary }}>Logout</button>
            </>
          ) : (
            <>
              <Link to="/login" style={{ color: '#374151', textDecoration: 'none', fontWeight: '500', cursor: 'pointer' }}>Login</Link>
              <Link to="/register" style={{ color: '#374151', textDecoration: 'none', fontWeight: '500', cursor: 'pointer' }}>Register</Link>
            </>
          )}
        </div>
      </div>
    </nav>
  );
}

// ============ HOME PAGE ============
function HomePage() {
  const navigate = useNavigate();
  return (
    <div style={styles.page}>
      <Navbar />
      <div style={{ ...styles.container, padding: '4rem 1rem', textAlign: 'center' }}>
        <h1 style={{ fontSize: '3rem', fontWeight: 'bold', marginBottom: '1rem' }}>Welcome to Ticket Booking</h1>
        <p style={{ fontSize: '1.2rem', color: '#6b7280', marginBottom: '2rem' }}>Discover and book tickets for amazing events</p>
        <div style={{ display: 'flex', gap: '1rem', justifyContent: 'center' }}>
          <button onClick={() => navigate('/events')} style={{ ...styles.button, ...styles.btnPrimary, fontSize: '1rem', padding: '0.75rem 1.5rem' }}>Browse Events</button>
          <button onClick={() => navigate('/register')} style={{ ...styles.button, ...styles.btnSecondary, fontSize: '1rem', padding: '0.75rem 1.5rem' }}>Create Account</button>
        </div>
      </div>
    </div>
  );
}

// ============ EVENTS PAGE ============
function EventsPage() {
  const events = [
    { id: 1, title: 'Summer Concert 2026', date: '2026-07-15', price: '$45' },
    { id: 2, title: 'Tech Conference', date: '2026-08-20', price: '$99' },
    { id: 3, title: 'Music Festival', date: '2026-09-10', price: '$65' },
  ];

  return (
    <div style={styles.page}>
      <Navbar />
      <div style={{ ...styles.container, padding: '3rem 1rem' }}>
        <h1 style={{ fontSize: '2rem', fontWeight: 'bold', marginBottom: '2rem' }}>Upcoming Events</h1>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: '2rem' }}>
          {events.map(event => (
            <div key={event.id} style={styles.card}>
              <div style={{ fontSize: '3rem', marginBottom: '1rem' }}>🎉</div>
              <h3 style={{ fontSize: '1.25rem', fontWeight: '600', marginBottom: '0.5rem' }}>{event.title}</h3>
              <p style={{ color: '#6b7280', marginBottom: '0.5rem' }}>📅 {event.date}</p>
              <p style={{ fontSize: '1.5rem', fontWeight: 'bold', color: '#2563eb', marginBottom: '1rem' }}>{event.price}</p>
              <button style={{ ...styles.button, ...styles.btnPrimary, width: '100%' }}>Book Now</button>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

// ============ LOGIN PAGE ============
function LoginPage() {
  const navigate = useNavigate();
  const [email, setEmail] = React.useState('');
  const [password, setPassword] = React.useState('');
  const [loading, setLoading] = React.useState(false);
  const [error, setError] = React.useState('');

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');

    try {
      const response = await fetch('http://localhost:8080/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });

      const data = await response.json();

      if (response.ok && data.token) {
        localStorage.setItem('token', data.token);
        localStorage.setItem('user', JSON.stringify(data.user));
        navigate('/dashboard');
      } else {
        setError(data.message || 'Login failed');
      }
    } catch (err) {
      setError('Connection error. Make sure backend is running on http://localhost:8080');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={styles.page}>
      <Navbar />
      <div style={{ ...styles.container, padding: '3rem 1rem', maxWidth: '400px' }}>
        <h1 style={{ fontSize: '2rem', fontWeight: 'bold', marginBottom: '2rem', textAlign: 'center' }}>Sign In</h1>
        <div style={styles.card}>
          {error && <div style={{ color: '#dc2626', marginBottom: '1rem', padding: '0.75rem', backgroundColor: '#fee2e2', borderRadius: '0.5rem' }}>{error}</div>}
          <form onSubmit={handleLogin}>
            <div style={{ marginBottom: '1rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Email</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="your@email.com"
                required
              />
            </div>
            <div style={{ marginBottom: '1.5rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Password</label>
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="••••••••"
                required
              />
            </div>
            <button
              type="submit"
              disabled={loading}
              style={{ ...styles.button, ...styles.btnPrimary, width: '100%', marginBottom: '1rem', opacity: loading ? 0.6 : 1, cursor: loading ? 'not-allowed' : 'pointer' }}
            >
              {loading ? 'Signing In...' : 'Sign In'}
            </button>
          </form>
          <p style={{ textAlign: 'center', color: '#6b7280' }}>
            Don't have an account?{' '}
            <span
              style={{ color: '#2563eb', cursor: 'pointer', fontWeight: '500' }}
              onClick={() => navigate('/register')}
            >
              Register
            </span>
          </p>
        </div>
      </div>
    </div>
  );
}

// ============ REGISTER PAGE ============
function RegisterPage() {
  const navigate = useNavigate();
  const [fullName, setFullName] = React.useState('');
  const [email, setEmail] = React.useState('');
  const [phone, setPhone] = React.useState('');
  const [password, setPassword] = React.useState('');
  const [loading, setLoading] = React.useState(false);
  const [error, setError] = React.useState('');

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');

    try {
      const response = await fetch('http://localhost:8080/api/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
          full_name: fullName,
          email, 
          phone,
          password
        })
      });

      const data = await response.json();
      console.log('Registration response:', { status: response.status, data });

      if (response.ok) {
        alert('Registration successful! Please login.');
        navigate('/login');
      } else {
        setError(data.message || data.error || JSON.stringify(data) || 'Registration failed');
      }
    } catch (err) {
      console.error('Registration error:', err);
      setError('Connection error. Make sure backend is running on http://localhost:8080');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={styles.page}>
      <Navbar />
      <div style={{ ...styles.container, padding: '3rem 1rem', maxWidth: '400px' }}>
        <h1 style={{ fontSize: '2rem', fontWeight: 'bold', marginBottom: '2rem', textAlign: 'center' }}>Create Account</h1>
        <div style={styles.card}>
          {error && <div style={{ color: '#dc2626', marginBottom: '1rem', padding: '0.75rem', backgroundColor: '#fee2e2', borderRadius: '0.5rem' }}>{error}</div>}
          <form onSubmit={handleRegister}>
            <div style={{ marginBottom: '1rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Full Name</label>
              <input
                type="text"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="John Doe"
                required
              />
            </div>
            <div style={{ marginBottom: '1rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Email</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="your@email.com"
                required
              />
            </div>
            <div style={{ marginBottom: '1rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Phone</label>
              <input
                type="tel"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="+1234567890"
                required
              />
            </div>
            <div style={{ marginBottom: '1.5rem' }}>
              <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: '500' }}>Password (min 8 characters)</label>
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                style={{ width: '100%', padding: '0.75rem', border: '1px solid #e5e7eb', borderRadius: '0.5rem', fontSize: '1rem', boxSizing: 'border-box' }}
                placeholder="••••••••"
                required
              />
            </div>
            <button
              type="submit"
              disabled={loading}
              style={{ ...styles.button, ...styles.btnPrimary, width: '100%', marginBottom: '1rem', opacity: loading ? 0.6 : 1, cursor: loading ? 'not-allowed' : 'pointer' }}
            >
              {loading ? 'Creating Account...' : 'Create Account'}
            </button>
          </form>
          <p style={{ textAlign: 'center', color: '#6b7280' }}>
            Already have an account?{' '}
            <span
              style={{ color: '#2563eb', cursor: 'pointer', fontWeight: '500' }}
              onClick={() => navigate('/login')}
            >
              Login
            </span>
          </p>
        </div>
      </div>
    </div>
  );
}

// ============ DASHBOARD PAGE ============
function DashboardPage() {
  const user = localStorage.getItem('user') ? JSON.parse(localStorage.getItem('user')!) : null;

  if (!user) {
    return (
      <div style={styles.page}>
        <Navbar />
        <div style={{ ...styles.container, padding: '3rem 1rem', textAlign: 'center' }}>
          <p style={{ fontSize: '1.1rem', color: '#6b7280' }}>Please login to view your dashboard</p>
        </div>
      </div>
    );
  }

  return (
    <div style={styles.page}>
      <Navbar />
      <div style={{ ...styles.container, padding: '3rem 1rem' }}>
        <h1 style={{ fontSize: '2rem', fontWeight: 'bold', marginBottom: '2rem' }}>Dashboard</h1>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))', gap: '2rem' }}>
          <div style={styles.card}>
            <div style={{ fontSize: '2rem', marginBottom: '0.5rem' }}>📊</div>
            <h3 style={{ fontSize: '1rem', fontWeight: '600', marginBottom: '0.5rem' }}>My Bookings</h3>
            <p style={{ fontSize: '1.5rem', fontWeight: 'bold', color: '#2563eb' }}>3</p>
          </div>
          <div style={styles.card}>
            <div style={{ fontSize: '2rem', marginBottom: '0.5rem' }}>🎫</div>
            <h3 style={{ fontSize: '1rem', fontWeight: '600', marginBottom: '0.5rem' }}>Tickets</h3>
            <p style={{ fontSize: '1.5rem', fontWeight: 'bold', color: '#2563eb' }}>5</p>
          </div>
          <div style={styles.card}>
            <div style={{ fontSize: '2rem', marginBottom: '0.5rem' }}>💰</div>
            <h3 style={{ fontSize: '1rem', fontWeight: '600', marginBottom: '0.5rem' }}>Total Spent</h3>
            <p style={{ fontSize: '1.5rem', fontWeight: 'bold', color: '#2563eb' }}>$245</p>
          </div>
        </div>
      </div>
    </div>
  );
}

// ============ MAIN APP ============
function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/events" element={<EventsPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/dashboard" element={<DashboardPage />} />
      </Routes>
    </BrowserRouter>
  );
}

// ============ RENDER APP ============
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>
);
