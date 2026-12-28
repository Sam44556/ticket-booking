import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  ArrowRight,
  Calendar,
  CalendarDays,
  CheckCircle2,
  Clock3,
  MapPin,
  Search,
  Sparkles,
  Ticket,
} from 'lucide-react';
import { useBookings } from '../bookings/hooks';
import { useEvents } from '../events/hooks';
import { DEFAULT_EVENT_IMAGES, getEventImage } from '../events/eventImages';
import { useAuthStore } from '../../store/authStore';
import { Layout } from '../../components/layout/Layout';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency, formatDate, formatDateTime } from '../../utils/format';

type BookingFilter = 'all' | 'confirmed' | 'pending';

export function AttendeeDashboard() {
  const navigate = useNavigate();
  const user = useAuthStore((state) => state.user);
  const { data: bookings, isLoading, error } = useBookings();
  const { data: eventsData, isLoading: eventsLoading } = useEvents({ limit: 20 });

  const [query, setQuery] = useState('');
  const [location, setLocation] = useState('');
  const [date, setDate] = useState('');
  const [category, setCategory] = useState('');
  const [bookingFilter, setBookingFilter] = useState<BookingFilter>('all');
  const [selectedCategory, setSelectedCategory] = useState('');

  const allBookings = bookings ?? [];
  const confirmedBookings = allBookings.filter((b) => b.status === 'confirmed');
  const pendingBookings = allBookings.filter((b) => b.status === 'pending');

  const filteredBookings = allBookings.filter((booking) =>
    bookingFilter === 'all' ? true : booking.status === bookingFilter
  );

  const publishedEvents = (eventsData?.data ?? []).filter((event) => event.status === 'published');
  const categories = [...new Set(publishedEvents.map((event) => event.category).filter(Boolean))] as string[];
  const showcasedEvents = publishedEvents
    .filter((event) => (!selectedCategory ? true : event.category === selectedCategory))
    .slice(0, 4);

  const firstName = user?.fullName?.trim().split(/\s+/)[0];

  const searchEvents = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const params = new URLSearchParams();
    if (query.trim()) params.set('q', query.trim());
    if (location.trim()) params.set('location', location.trim());
    if (date) params.set('date', date);
    if (category) params.set('category', category);
    navigate(`/events${params.size ? `?${params.toString()}` : ''}`);
  };

  return (
    <Layout mainClassName="home-main">
      <div className="home-page attendee-overview">
        <section className="attendee-hero">
          <div className="hero-shade" />
          <div className="hero-copy">
            <span className="eyebrow eyebrow-light">
              <Sparkles size={14} /> Your attendee space
            </span>
            <h1>{firstName ? `Welcome back, ${firstName}.` : 'Your next night out awaits.'}</h1>
            <p>
              Keep your bookings and passes close by, and jump straight into live music,
              conferences, and local experiences.
            </p>
          </div>

          <form className="hero-search" onSubmit={searchEvents}>
            <label className="hero-search-field">
              <span className="search-icon search-icon-date"><CalendarDays size={20} /></span>
              <span className="search-field-copy">
                <span className="search-label">When</span>
                <input
                  aria-label="Event date"
                  type="date"
                  value={date}
                  onChange={(event) => setDate(event.target.value)}
                />
              </span>
            </label>
            <label className="hero-search-field">
              <span className="search-icon search-icon-place"><MapPin size={20} /></span>
              <span className="search-field-copy">
                <span className="search-label">Where</span>
                <input
                  aria-label="Location"
                  placeholder="City or venue"
                  value={location}
                  onChange={(event) => setLocation(event.target.value)}
                />
              </span>
            </label>
            <label className="hero-search-field">
              <span className="search-icon search-icon-category"><Sparkles size={20} /></span>
              <span className="search-field-copy">
                <span className="search-label">Discover</span>
                <select
                  aria-label="Event category"
                  value={category}
                  onChange={(event) => setCategory(event.target.value)}
                >
                  <option value="">All experiences</option>
                  {categories.map((item) => (
                    <option key={item} value={item}>{item}</option>
                  ))}
                </select>
              </span>
            </label>
            <label className="hero-search-keyword">
              <Search size={18} />
              <input
                aria-label="Search events"
                placeholder="Artist, event, or venue"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
              />
            </label>
            <button type="submit" className="button button-primary hero-search-submit">
              <Search size={17} /> Find events
            </button>
          </form>

          <div className="attendee-stat-strip" role="group" aria-label="Booking summary">
            <button
              type="button"
              className={`attendee-stat-pill${bookingFilter === 'all' ? ' attendee-stat-pill-active' : ''}`}
              onClick={() => setBookingFilter('all')}
            >
              <span className="attendee-stat-icon attendee-stat-icon-blue"><Calendar size={18} /></span>
              <span className="attendee-stat-copy">
                <small>Total bookings</small>
                <strong>{allBookings.length}</strong>
              </span>
            </button>
            <button
              type="button"
              className={`attendee-stat-pill${bookingFilter === 'confirmed' ? ' attendee-stat-pill-active' : ''}`}
              onClick={() => setBookingFilter('confirmed')}
            >
              <span className="attendee-stat-icon attendee-stat-icon-green"><CheckCircle2 size={18} /></span>
              <span className="attendee-stat-copy">
                <small>Confirmed</small>
                <strong>{confirmedBookings.length}</strong>
              </span>
            </button>
            <button
              type="button"
              className={`attendee-stat-pill${bookingFilter === 'pending' ? ' attendee-stat-pill-active' : ''}`}
              onClick={() => setBookingFilter('pending')}
            >
              <span className="attendee-stat-icon attendee-stat-icon-yellow"><Clock3 size={18} /></span>
              <span className="attendee-stat-copy">
                <small>Pending</small>
                <strong>{pendingBookings.length}</strong>
              </span>
            </button>
          </div>
        </section>

        <section className="attendee-section section-wrap" aria-labelledby="attendee-shortcuts-title">
          <div className="section-heading">
            <div>
              <span className="eyebrow">Quick access</span>
              <h2 id="attendee-shortcuts-title">Where do you want to go?</h2>
              <p>Jump straight into live shows, your order history, or your ready-to-scan tickets.</p>
            </div>
          </div>

          <div className="attendee-spot-grid">
            <Link to="/events" className="event-card attendee-spot-card">
              <div className="event-card-image">
                <img src={DEFAULT_EVENT_IMAGES[0]} alt="" loading="lazy" />
                <span className="event-category">Discover</span>
              </div>
              <div className="event-card-body">
                <h3>Browse events</h3>
                <p className="event-card-description">
                  Find an event nearby, compare ticket tiers, and lock in your spot.
                </p>
                <div className="event-card-action">
                  Explore calendar <ArrowRight size={15} />
                </div>
              </div>
            </Link>

            <Link to="/attendee/bookings" className="event-card attendee-spot-card">
              <div className="event-card-image">
                <img src={DEFAULT_EVENT_IMAGES[2]} alt="" loading="lazy" />
                <span className="event-category">{allBookings.length} orders</span>
              </div>
              <div className="event-card-body">
                <h3>My bookings</h3>
                <p className="event-card-description">
                  Review your booking status, payment total, and reservation details.
                </p>
                <div className="event-card-action">
                  View bookings <ArrowRight size={15} />
                </div>
              </div>
            </Link>

            <Link to="/tickets" className="event-card attendee-spot-card">
              <div className="event-card-image">
                <img src={DEFAULT_EVENT_IMAGES[3]} alt="" loading="lazy" />
                <span className="event-category">{confirmedBookings.length} ready</span>
              </div>
              <div className="event-card-body">
                <h3>My tickets</h3>
                <p className="event-card-description">
                  Open your booking passes and digital QR codes when arriving at the venue.
                </p>
                <div className="event-card-action">
                  Open tickets <ArrowRight size={15} />
                </div>
              </div>
            </Link>
          </div>
        </section>

        <section className="attendee-section section-wrap" aria-labelledby="attendee-bookings-title">
          <div className="section-heading">
            <div>
              <span className="eyebrow">Your activity</span>
              <h2 id="attendee-bookings-title">Recent bookings</h2>
              <p>Filter your bookings right here or open a reservation for full ticket details.</p>
            </div>
            <div className="attendee-filter-pills" role="tablist" aria-label="Filter bookings">
              {(
                [
                  ['all', `All (${allBookings.length})`],
                  ['confirmed', `Confirmed (${confirmedBookings.length})`],
                  ['pending', `Pending (${pendingBookings.length})`],
                ] as const
              ).map(([value, label]) => (
                <button
                  key={value}
                  type="button"
                  role="tab"
                  aria-selected={bookingFilter === value}
                  className={`attendee-filter-pill${bookingFilter === value ? ' attendee-filter-pill-active' : ''}`}
                  onClick={() => setBookingFilter(value)}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          {isLoading ? (
            <LoadingSpinner />
          ) : error ? (
            <ErrorMessage message={getApiErrorMessage(error, 'Could not load your bookings.')} />
          ) : filteredBookings.length ? (
            <div className="attendee-booking-grid">
              {filteredBookings.slice(0, 3).map((booking) => (
                <div className="attendee-booking-card" key={booking.id}>
                  <div className="attendee-booking-top">
                    <span className="font-mono text-sm font-semibold">
                      #{booking.id.slice(0, 8)}
                    </span>
                    <span className={`status-pill status-pill-${booking.status}`}>
                      {booking.status}
                    </span>
                  </div>
                  <div className="attendee-booking-amount">
                    {formatCurrency(booking.totalAmountInCents)}
                  </div>
                  <div className="event-meta">
                    <CalendarDays size={15} />
                    <span>{formatDateTime(booking.createdAt)}</span>
                  </div>
                  <div className="attendee-booking-links">
                    <Link to={`/bookings/${booking.id}`} className="text-link">
                      Booking details <ArrowRight size={14} />
                    </Link>
                    {booking.status === 'confirmed' && (
                      <Link to="/tickets" className="text-button">
                        <Ticket size={14} /> Open pass
                      </Link>
                    )}
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="empty-state empty-state-bordered">
              <Ticket size={24} />
              <h3>
                {bookingFilter === 'all'
                  ? 'No bookings yet'
                  : `No ${bookingFilter} bookings`}
              </h3>
              <p>
                {bookingFilter === 'all'
                  ? 'Browse upcoming events and reserve your first seat.'
                  : 'Try switching filters or browse upcoming events to book a new pass.'}
              </p>
              <Link to="/events" className="button button-primary">
                Browse events
              </Link>
            </div>
          )}
        </section>

        <section className="attendee-featured section-wrap" aria-labelledby="attendee-featured-title">
          <div className="section-heading">
            <div>
              <span className="eyebrow">On the calendar</span>
              <h2 id="attendee-featured-title">Events worth going out for</h2>
              <p>Handpicked live shows and gatherings currently open for booking.</p>
            </div>
            <Link className="text-link" to="/events">
              Explore all events <ArrowRight size={17} />
            </Link>
          </div>

          {categories.length > 0 && (
            <div className="attendee-filter-pills attendee-category-pills" role="group" aria-label="Filter featured events by category">
              <button
                type="button"
                className={`attendee-filter-pill${selectedCategory === '' ? ' attendee-filter-pill-active' : ''}`}
                onClick={() => setSelectedCategory('')}
              >
                All experiences
              </button>
              {categories.map((item) => (
                <button
                  key={item}
                  type="button"
                  className={`attendee-filter-pill${selectedCategory === item ? ' attendee-filter-pill-active' : ''}`}
                  onClick={() => setSelectedCategory(item)}
                >
                  {item}
                </button>
              ))}
            </div>
          )}

          {eventsLoading ? (
            <LoadingSpinner />
          ) : showcasedEvents.length ? (
            <div className="featured-grid">
              {showcasedEvents.map((event, index) => (
                <Link className="event-card" to={`/events/${event.id}`} key={event.id}>
                  <div className="event-card-image">
                    <img src={getEventImage(event.imageUrl, index)} alt="" loading="lazy" />
                    <span className="event-category">{event.category || 'Live event'}</span>
                  </div>
                  <div className="event-card-body">
                    <h3>{event.name}</h3>
                    <p className="event-card-description">{event.description}</p>
                    <div className="event-meta">
                      <CalendarDays size={15} />
                      {formatDate(event.startDate)}
                    </div>
                    <div className="event-meta">
                      <MapPin size={15} />
                      {event.venue}
                    </div>
                  </div>
                </Link>
              ))}
            </div>
          ) : (
            <div className="empty-state empty-state-bordered">
              <Sparkles size={24} />
              <h3>Something exciting is on the way</h3>
              <p>There aren’t any matching published events right now. Check the full calendar soon.</p>
              <Link to="/events" className="button button-secondary">Browse events</Link>
            </div>
          )}
        </section>

        <section className="home-organizer attendee-ticket-banner section-wrap">
          <div>
            <span className="eyebrow">Ready for the doors</span>
            <h2>Keep your passes one tap away.</h2>
            <p>Access confirmed QR tickets anytime for quick check-in at the venue entrance.</p>
          </div>
          <Link to="/tickets" className="button button-light">
            Open my tickets <ArrowRight size={17} />
          </Link>
        </section>
      </div>
    </Layout>
  );
}
