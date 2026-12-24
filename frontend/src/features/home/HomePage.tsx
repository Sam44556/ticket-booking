import { useState } from 'react';
import type { FormEvent } from 'react';
import { ArrowRight, CalendarDays, MapPin, Search, Sparkles } from 'lucide-react';
import { Link, useNavigate } from 'react-router-dom';
import { useEvents } from '../events/hooks';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatDate } from '../../utils/format';

const eventImages = [
  'https://images.unsplash.com/photo-1506157786151-b8491531f063?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1459749411175-04bf5292ceea?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1470229722913-7c0e2dbbafd3?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1501386761578-eac5c94b800a?auto=format&fit=crop&w=900&q=85',
];

export function HomePage() {
  const navigate = useNavigate();
  const { data, isLoading, error } = useEvents({ limit: 100 });
  const [query, setQuery] = useState('');
  const [location, setLocation] = useState('');
  const [date, setDate] = useState('');
  const [category, setCategory] = useState('');

  const events = (data?.data ?? [])
    .filter((event) => event.status === 'published')
    .slice(0, 4);
  const categories = [...new Set((data?.data ?? []).map((event) => event.category).filter(Boolean))] as string[];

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
    <div className="home-page">
      <section className="home-hero">
        <div className="hero-shade" />
        <div className="hero-copy">
          <span className="eyebrow eyebrow-light"><Sparkles size={14} /> Make plans worth remembering</span>
          <h1>Your next great night<br />starts right here.</h1>
          <p>Find live music, festivals, and local experiences you’ll be talking about long after the lights come up.</p>
        </div>
        <form className="hero-search" onSubmit={searchEvents}>
          <label className="hero-search-field">
            <span className="search-icon search-icon-date"><CalendarDays size={20} /></span>
            <span className="search-field-copy">
              <span className="search-label">When</span>
              <input aria-label="Event date" type="date" value={date} onChange={(event) => setDate(event.target.value)} />
            </span>
          </label>
          <label className="hero-search-field">
            <span className="search-icon search-icon-place"><MapPin size={20} /></span>
            <span className="search-field-copy">
              <span className="search-label">Where</span>
              <input aria-label="Location" placeholder="City or venue" value={location} onChange={(event) => setLocation(event.target.value)} />
            </span>
          </label>
          <label className="hero-search-field">
            <span className="search-icon search-icon-category"><Sparkles size={20} /></span>
            <span className="search-field-copy">
              <span className="search-label">Discover</span>
              <select aria-label="Event category" value={category} onChange={(event) => setCategory(event.target.value)}>
                <option value="">All experiences</option>
                {categories.map((item) => <option key={item} value={item}>{item}</option>)}
              </select>
            </span>
          </label>
          <label className="hero-search-keyword">
            <Search size={18} />
            <input aria-label="Search events" placeholder="Artist, event, or venue" value={query} onChange={(event) => setQuery(event.target.value)} />
          </label>
          <button type="submit" className="button button-primary hero-search-submit"><Search size={17} /> Find events</button>
        </form>
        <div className="hero-note"><span className="hero-note-dot" /> Good times are closer than you think</div>
      </section>

      <section className="home-featured section-wrap" aria-labelledby="featured-title">
        <div className="section-heading">
          <div>
            <span className="eyebrow">On the calendar</span>
            <h2 id="featured-title">Events worth going out for</h2>
            <p>Fresh picks from your local scene.</p>
          </div>
          <Link className="text-link" to="/events">Explore all events <ArrowRight size={17} /></Link>
        </div>

        {isLoading ? <LoadingSpinner /> : error ? (
          <div className="notice notice-error">Events couldn’t load. Check that the API is running, then try again.</div>
        ) : events.length ? (
          <div className="featured-grid">
            {events.map((event, index) => (
              <Link className="event-card" to={`/events/${event.id}`} key={event.id}>
                <div className="event-card-image">
                  <img src={event.imageUrl || eventImages[index % eventImages.length]} alt="" loading="lazy" />
                  <span className="event-category">{event.category || 'Live event'}</span>
                </div>
                <div className="event-card-body">
                  <h3>{event.name}</h3>
                  <p className="event-card-description">{event.description}</p>
                  <div className="event-meta"><CalendarDays size={15} />{formatDate(event.startDate)}</div>
                  <div className="event-meta"><MapPin size={15} />{event.venue}</div>
                </div>
              </Link>
            ))}
          </div>
        ) : (
          <div className="empty-state">
            <Sparkles size={24} />
            <h3>Something exciting is on the way</h3>
            <p>There aren’t any published events yet. Check back soon or explore what’s coming.</p>
            <Link to="/events" className="button button-secondary">Browse events</Link>
          </div>
        )}
      </section>

      <section className="home-organizer section-wrap" id="about">
        <div>
          <span className="eyebrow">For the people who make it happen</span>
          <h2>Bring your next big idea to life.</h2>
          <p>Set up your event, manage tickets, and welcome your crowd—all in one place.</p>
        </div>
        <Link to="/register" className="button button-light">Host an event <ArrowRight size={17} /></Link>
      </section>
    </div>
  );
}
