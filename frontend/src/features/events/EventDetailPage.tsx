import { useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { ArrowLeft, CalendarDays, Check, Clock3, MapPin, Minus, Plus, ShieldCheck, Ticket } from 'lucide-react';
import { useEvent, useEventTickets } from './hooks';
import { useCreateBooking } from '../bookings/hooks';
import { Layout } from '../../components/layout/Layout';
import { Button } from '../../components/ui/Button';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { formatDate, formatDateTime, formatCurrency } from '../../utils/format';
import { getApiErrorMessage } from '../../lib/axios';
import { useAuthStore } from '../../store/authStore';

const eventFallback = 'https://images.unsplash.com/photo-1506157786151-b8491531f063?auto=format&fit=crop&w=1800&q=90';

export function EventDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuthStore();
  const { data: event, isLoading: eventLoading, error: eventError } = useEvent(id ?? '');
  const { data: tickets, isLoading: ticketsLoading } = useEventTickets(id ?? '');
  const { mutate: createBooking, isPending: isBooking, error: bookingError } = useCreateBooking();
  const [selectedTickets, setSelectedTickets] = useState<Record<string, number>>({});
  const [buyer, setBuyer] = useState({ name: '', email: '', phone: '' });

  const buyerDetails = {
    name: buyer.name || user?.fullName || '',
    email: buyer.email || user?.email || '',
    phone: buyer.phone || user?.phone || '',
  };

  const totalTickets = Object.values(selectedTickets).reduce((sum, quantity) => sum + quantity, 0);
  const totalPrice = useMemo(
    () => (tickets ?? []).reduce((total, ticket) => total + ticket.priceInCents * (selectedTickets[ticket.id] ?? 0), 0),
    [selectedTickets, tickets]
  );

  if (eventLoading || ticketsLoading) return <Layout><LoadingSpinner /></Layout>;
  if (eventError || !event) return <Layout><ErrorMessage message="This event isn’t available right now." /></Layout>;

  const changeQuantity = (ticketId: string, quantity: number, available: number) => {
    setSelectedTickets((current) => {
      const next = { ...current };
      if (quantity <= 0) delete next[ticketId];
      else next[ticketId] = Math.min(quantity, available);
      return next;
    });
  };

  const handleBooking = (submitEvent: FormEvent<HTMLFormElement>) => {
    submitEvent.preventDefault();
    if (!isAuthenticated) {
      navigate('/login', { state: { from: `/events/${event.id}` } });
      return;
    }

    const items = Object.entries(selectedTickets).map(([ticketTypeId, quantity]) => ({ ticketTypeId, quantity }));
    if (!items.length || !buyerDetails.name.trim() || !buyerDetails.email.trim() || !buyerDetails.phone.trim()) return;

    createBooking(
      {
        eventId: event.id,
        buyerName: buyerDetails.name.trim(),
        buyerEmail: buyerDetails.email.trim(),
        buyerPhone: buyerDetails.phone.trim(),
        idempotencyKey: crypto.randomUUID(),
        items,
      },
      { onSuccess: (booking) => navigate(`/bookings/${booking.id}`) }
    );
  };

  const availableTickets = (tickets ?? []).filter((ticket) => ticket.quantity - ticket.quantitySold > 0);

  return (
    <Layout>
      <div className="event-detail-page">
        <button type="button" className="back-link" onClick={() => navigate(-1)}><ArrowLeft size={17} /> Back to events</button>
        <div className="event-detail-hero">
          <img src={event.imageUrl || eventFallback} alt="" />
          <div className="event-detail-image-shade" />
          <div className="event-detail-hero-copy">
            <span className="event-category event-category-large">{event.category || 'Live event'}</span>
            <h1>{event.name}</h1>
            <div className="event-detail-hero-meta">
              <span><CalendarDays size={16} />{formatDate(event.startDate)}</span>
              <span><MapPin size={16} />{event.venue}</span>
            </div>
          </div>
        </div>

        <div className="event-detail-columns">
          <section className="event-about">
            <span className="eyebrow">The details</span>
            <h2>Make a day of it.</h2>
            <p className="event-long-description">{event.description}</p>
            <div className="event-information">
              <div><span className="detail-icon"><CalendarDays size={19} /></span><span><strong>Date and time</strong><small>{formatDateTime(event.startDate)}{event.endDate ? ` – ${formatDateTime(event.endDate)}` : ''}</small></span></div>
              <div><span className="detail-icon"><MapPin size={19} /></span><span><strong>Location</strong><small>{event.venue}{event.venueAddress ? ` · ${event.venueAddress}` : ''}</small></span></div>
              <div><span className="detail-icon"><Clock3 size={19} /></span><span><strong>Doors open</strong><small>Check your ticket for event-day details</small></span></div>
            </div>
            <div className="trust-note"><ShieldCheck size={18} /><span>Secure booking. Your tickets will be ready in your account.</span></div>
          </section>

          <aside className="booking-panel">
            <div className="booking-panel-heading">
              <div><span className="eyebrow">Make it yours</span><h2>Choose your tickets</h2></div>
              <span className="booking-icon"><Ticket size={20} /></span>
            </div>
            {availableTickets.length ? (
              <form onSubmit={handleBooking}>
                <div className="ticket-options">
                  {availableTickets.map((ticket) => {
                    const available = ticket.quantity - ticket.quantitySold;
                    const maxPerOrder = ticket.maxPerOrder ?? 0;
                    const maxSelectable = maxPerOrder > 0 ? Math.min(available, maxPerOrder) : available;
                    const quantity = selectedTickets[ticket.id] ?? 0;
                    const defaultMeta =
                      maxPerOrder > 0 && maxPerOrder < available
                        ? `${available} spots left · max ${maxPerOrder} per order`
                        : `${available} spots left`;
                    return (
                      <div className={`ticket-option${quantity ? ' ticket-option-selected' : ''}`} key={ticket.id}>
                        <div className="ticket-option-copy">
                          <h3>{ticket.name}</h3>
                          <p>{ticket.description || defaultMeta}</p>
                          <strong>{formatCurrency(ticket.priceInCents)}</strong>
                        </div>
                        <div className="ticket-stepper">
                          <button type="button" aria-label={`Remove one ${ticket.name} ticket`} disabled={quantity < 1} onClick={() => changeQuantity(ticket.id, quantity - 1, maxSelectable)}><Minus size={14} /></button>
                          <span>{quantity}</span>
                          <button type="button" aria-label={`Add one ${ticket.name} ticket`} disabled={quantity >= maxSelectable} onClick={() => changeQuantity(ticket.id, quantity + 1, maxSelectable)}><Plus size={14} /></button>
                        </div>
                      </div>
                    );
                  })}
                </div>
                {totalTickets > 0 && (
                  <>
                    {isAuthenticated && (
                      <div className="buyer-details">
                        <h3>Who’s going?</h3>
                        <label>Name<input required minLength={2} maxLength={100} value={buyerDetails.name} onChange={(e) => setBuyer({ ...buyer, name: e.target.value })} autoComplete="name" /></label>
                        <label>Email<input required type="email" value={buyerDetails.email} onChange={(e) => setBuyer({ ...buyer, email: e.target.value })} autoComplete="email" /></label>
                        <label>Phone<input required minLength={7} maxLength={20} type="tel" value={buyerDetails.phone} onChange={(e) => setBuyer({ ...buyer, phone: e.target.value })} autoComplete="tel" /></label>
                      </div>
                    )}
                    <div className="booking-total">
                      <span>{totalTickets} {totalTickets === 1 ? 'ticket' : 'tickets'}</span>
                      <strong>{formatCurrency(totalPrice)}</strong>
                    </div>
                  </>
                )}
                {bookingError && (
                  <p className="form-error">
                    {getApiErrorMessage(bookingError, 'We couldn’t reserve those tickets. Please check availability and try again.')}
                  </p>
                )}
                <Button type="submit" className="w-full" size="lg" isLoading={isBooking} disabled={!totalTickets}>
                  {isAuthenticated ? <><Check size={17} /> Continue to checkout</> : 'Sign in to book'}
                </Button>
                {!isAuthenticated && <p className="booking-login-hint">You’ll need an account to finish your booking.</p>}
              </form>
            ) : (
              <div className="empty-ticket-state"><Ticket size={24} /><p>Tickets aren’t on sale just yet. Check back soon.</p></div>
            )}
          </aside>
        </div>
      </div>
    </Layout>
  );
}
