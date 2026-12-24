import { useState } from 'react';
import type { ChangeEvent, FormEvent } from 'react';
import { CalendarDays, ChevronLeft, ChevronRight, MapPin, Search, SlidersHorizontal, Users } from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';
import { useEvents } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { formatDate } from '../../utils/format';
import type { Event } from '../../types/api';

const cardPhotos = [
  'https://images.unsplash.com/photo-1506157786151-b8491531f063?auto=format&fit=crop&w=800&q=85',
  'https://images.unsplash.com/photo-1459749411175-04bf5292ceea?auto=format&fit=crop&w=800&q=85',
  'https://images.unsplash.com/photo-1470229722913-7c0e2dbbafd3?auto=format&fit=crop&w=800&q=85',
  'https://images.unsplash.com/photo-1501386761578-eac5c94b800a?auto=format&fit=crop&w=800&q=85',
];

const sameDay = (first: Date, second: Date) =>
  first.getFullYear() === second.getFullYear() &&
  first.getMonth() === second.getMonth() &&
  first.getDate() === second.getDate();

function matchesDate(event: Event, filter: string) {
  if (!filter) return true;
  const date = new Date(event.startDate);
  const now = new Date();
  if (Number.isNaN(date.getTime())) return false;
  if (filter === 'today') return sameDay(date, now);
  if (filter === 'weekend') {
    const saturday = new Date(now);
    saturday.setDate(now.getDate() + ((6 - now.getDay() + 7) % 7));
    const sunday = new Date(saturday);
    sunday.setDate(saturday.getDate() + 1);
    return date >= new Date(saturday.setHours(0, 0, 0, 0)) && date <= new Date(sunday.setHours(23, 59, 59, 999));
  }
  if (filter.startsWith('date:')) return date.toDateString() === new Date(filter.slice(5)).toDateString();
  return date >= new Date(now.setHours(0, 0, 0, 0));
}

export function EventsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const { data, isLoading, error } = useEvents({ limit: 100 });
  const [query, setQuery] = useState(searchParams.get('q') ?? '');
  const [location, setLocation] = useState(searchParams.get('location') ?? '');
  const [selectedCategories, setSelectedCategories] = useState<string[]>(
    searchParams.get('category') ? [searchParams.get('category')!] : []
  );
  const [dateFilter, setDateFilter] = useState(searchParams.get('date') ?? 'upcoming');
  const [sort, setSort] = useState('soonest');
  const [page, setPage] = useState(1);
  const pageSize = 9;

  const events = (data?.data ?? []).filter((event) => event.status === 'published');
  const categories = [...new Set(events.map((event) => event.category).filter(Boolean))] as string[];

  const normalizedQuery = query.trim().toLowerCase();
  const normalizedLocation = location.trim().toLowerCase();
  const filteredEvents = events.filter((event) => {
    const text = `${event.name} ${event.description} ${event.category ?? ''}`.toLowerCase();
    const matchesQuery = !normalizedQuery || text.includes(normalizedQuery);
    const matchesLocation = !normalizedLocation ||
      `${event.venue} ${event.venueAddress ?? ''}`.toLowerCase().includes(normalizedLocation);
    const matchesCategory = !selectedCategories.length || selectedCategories.includes(event.category ?? '');
    return matchesQuery && matchesLocation && matchesCategory && matchesDate(event, dateFilter);
  }).sort((first, second) =>
    sort === 'name'
      ? first.name.localeCompare(second.name)
      : new Date(first.startDate).getTime() - new Date(second.startDate).getTime()
  );

  const totalPages = Math.max(1, Math.ceil(filteredEvents.length / pageSize));
  const visibleEvents = filteredEvents.slice((page - 1) * pageSize, page * pageSize);

  const updateSearch = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const params = new URLSearchParams();
    if (query.trim()) params.set('q', query.trim());
    if (location.trim()) params.set('location', location.trim());
    if (selectedCategories[0]) params.set('category', selectedCategories[0]);
    if (dateFilter) params.set('date', dateFilter);
    setSearchParams(params);
    setPage(1);
  };

  const toggleCategory = (event: ChangeEvent<HTMLInputElement>) => {
    setSelectedCategories((current) =>
      event.target.checked
        ? [...current, event.target.value]
        : current.filter((category) => category !== event.target.value)
    );
    setPage(1);
  };

  const clearFilters = () => {
    setQuery('');
    setLocation('');
    setSelectedCategories([]);
    setDateFilter('upcoming');
    setSearchParams({});
    setPage(1);
  };

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error) return <Layout><ErrorMessage message="Couldn’t load events from the server. Please try again." /></Layout>;

  return (
    <Layout>
      <div className="events-page">
        <div className="events-page-heading">
          <div className="breadcrumbs"><Link to="/">Home</Link><span>/</span><strong>Discover</strong></div>
          <span className="eyebrow">Find your next favorite thing</span>
          <h1>Discover events</h1>
          <p>From live music to one-of-a-kind local experiences, there’s a good reason to get out.</p>
        </div>

        <div className="events-toolbar">
          <form className="events-search" onSubmit={updateSearch}>
            <label className="events-search-input">
              <Search size={18} />
              <input aria-label="Search events" placeholder="Search events, artists, or venues..." value={query} onChange={(event) => setQuery(event.target.value)} />
            </label>
            <label className="events-search-input location-search">
              <MapPin size={18} />
              <input aria-label="Filter by location" placeholder="City or venue" value={location} onChange={(event) => setLocation(event.target.value)} />
            </label>
            <button type="submit" className="button button-primary">Search</button>
          </form>
          <label className="sort-control">
            <SlidersHorizontal size={16} />
            <span>Sort by</span>
            <select aria-label="Sort events" value={sort} onChange={(event) => { setSort(event.target.value); setPage(1); }}>
              <option value="soonest">Soonest</option>
              <option value="name">Name</option>
            </select>
          </label>
        </div>

        <div className="events-layout">
          <aside className="filter-panel">
            <div className="filter-panel-heading">
              <h2>Filters</h2>
              <button type="button" className="text-button" onClick={clearFilters}>Clear all</button>
            </div>
            <fieldset className="filter-group">
              <legend>Categories</legend>
              {categories.length ? categories.map((category) => (
                <label className="filter-option" key={category}>
                  <input type="checkbox" value={category} checked={selectedCategories.includes(category!)} onChange={toggleCategory} />
                  <span>{category}</span>
                </label>
              )) : <p className="filter-hint">Categories will appear when events are published.</p>}
            </fieldset>
            <fieldset className="filter-group">
              <legend>Date</legend>
              {[
                ['upcoming', 'Any upcoming date'],
                ['today', 'Today'],
                ['weekend', 'This weekend'],
              ].map(([value, label]) => (
                <label className="filter-option" key={value}>
                  <input type="radio" name="date" checked={dateFilter === value} onChange={() => { setDateFilter(value); setPage(1); }} />
                  <span>{label}</span>
                </label>
              ))}
              <label className="filter-option filter-date-input">
                <CalendarDays size={15} />
                <input aria-label="Pick a date" type="date" value={dateFilter.startsWith('date:') ? dateFilter.slice(5) : ''} onChange={(event) => { setDateFilter(event.target.value ? `date:${event.target.value}` : ''); setPage(1); }} />
              </label>
            </fieldset>
            <div className="filter-tip"><Users size={17} /><span>Good plans are better shared. Invite your favorite people.</span></div>
          </aside>

          <section className="events-results" aria-live="polite">
            <div className="results-summary">
              <span>Showing <strong>{filteredEvents.length ? (page - 1) * pageSize + 1 : 0}–{Math.min(page * pageSize, filteredEvents.length)}</strong> of <strong>{filteredEvents.length}</strong> events</span>
              <span className="results-context">A little inspiration for your calendar</span>
            </div>
            {visibleEvents.length ? (
              <div className="events-grid">
                {visibleEvents.map((event, index) => (
                  <Link className="event-card" to={`/events/${event.id}`} key={event.id}>
                    <div className="event-card-image">
                      <img src={event.imageUrl || cardPhotos[index % cardPhotos.length]} alt="" loading="lazy" />
                      <span className="event-category">{event.category || 'Live event'}</span>
                    </div>
                    <div className="event-card-body">
                      <h3>{event.name}</h3>
                      <p className="event-card-description">{event.description}</p>
                      <div className="event-meta"><CalendarDays size={15} />{formatDate(event.startDate)}</div>
                      <div className="event-meta"><MapPin size={15} />{event.venue}</div>
                      <span className="event-card-action">See event <ChevronRight size={16} /></span>
                    </div>
                  </Link>
                ))}
              </div>
            ) : (
              <div className="empty-state empty-state-bordered">
                <Search size={25} />
                <h2>No events match those filters</h2>
                <p>Try a different search, location, or date to see what’s happening.</p>
                <button type="button" className="button button-secondary" onClick={clearFilters}>Clear filters</button>
              </div>
            )}
            {totalPages > 1 && (
              <nav className="pagination" aria-label="Event pages">
                <button type="button" aria-label="Previous page" disabled={page === 1} onClick={() => setPage((current) => current - 1)}><ChevronLeft size={17} /></button>
                {Array.from({ length: totalPages }, (_, index) => index + 1).map((pageNumber) => (
                  <button type="button" key={pageNumber} aria-current={pageNumber === page ? 'page' : undefined} className={pageNumber === page ? 'active' : ''} onClick={() => setPage(pageNumber)}>{pageNumber}</button>
                ))}
                <button type="button" aria-label="Next page" disabled={page === totalPages} onClick={() => setPage((current) => current + 1)}><ChevronRight size={17} /></button>
              </nav>
            )}
          </section>
        </div>
      </div>
    </Layout>
  );
}
