import { Link } from 'react-router-dom';
import { ArrowRight, CalendarDays, DollarSign, MapPin, ReceiptText, ShoppingCart, Sparkles, Ticket } from 'lucide-react';
import { usePOSEvents, usePOSSales } from './hooks';
import { getEventImage } from '../events/eventImages';
import { Layout } from '../../components/layout/Layout';
import { MetricCard } from '../../components/shared/MetricCard';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency, formatDate, formatDateTime } from '../../utils/format';

export function POSDashboard() {
  const { data: sales, isLoading: salesLoading, error: salesError } = usePOSSales();
  const { data: events, isLoading: eventsLoading, error: eventsError } = usePOSEvents();

  const totalRevenue = sales?.reduce((sum, sale) => sum + sale.totalAmountInCents, 0) ?? 0;
  const totalTicketsSold =
    sales?.reduce(
      (sum, sale) => sum + sale.items.reduce((itemSum, item) => itemSum + item.quantity, 0),
      0
    ) ?? 0;
  const recentSales = (sales ?? []).slice(0, 5);
  const activeEvents = events ?? [];

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <section className="pos-hero">
          <div className="pos-hero-copy">
            <span className="eyebrow eyebrow-light">
              <Sparkles size={14} /> Point of sale workspace
            </span>
            <h1>Box office &amp; walk-in sales</h1>
            <p>
              Issue instant venue tickets, accept cash or card payments, and track your live shift totals in one place.
            </p>
          </div>
          <div className="pos-hero-actions">
            <Link to="/pos/sell">
              <Button size="lg">
                <Ticket size={17} /> Open sell terminal <ArrowRight size={16} />
              </Button>
            </Link>
            <Link to="/pos/sales">
              <Button variant="secondary" size="lg">
                <ReceiptText size={17} /> Sales history
              </Button>
            </Link>
          </div>
        </section>

        {salesError && (
          <ErrorMessage message={getApiErrorMessage(salesError, 'Could not load sales totals.')} />
        )}
        {eventsError && (
          <ErrorMessage message={getApiErrorMessage(eventsError, 'Could not load assigned events.')} />
        )}

        {salesLoading || eventsLoading ? (
          <LoadingSpinner />
        ) : (
          <>
            <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
              <MetricCard label="Sales completed" value={sales?.length ?? 0} icon={<ShoppingCart className="h-5 w-5" />} tone="blue" />
              <MetricCard label="Tickets issued" value={totalTicketsSold} icon={<Ticket className="h-5 w-5" />} tone="purple" />
              <MetricCard label="Total revenue" value={formatCurrency(totalRevenue)} icon={<DollarSign className="h-5 w-5" />} tone="green" />
              <MetricCard label="Active events" value={activeEvents.length} icon={<CalendarDays className="h-5 w-5" />} tone="yellow" />
            </div>

            <section className="space-y-4" aria-labelledby="pos-events-heading">
              <div className="section-heading">
                <div>
                  <span className="eyebrow">Ready to sell</span>
                  <h2 id="pos-events-heading">Assigned venue events</h2>
                  <p>Pick an event to launch the ticket counter with live availability.</p>
                </div>
                <Link className="text-link" to="/pos/sell">
                  Go to terminal <ArrowRight size={16} />
                </Link>
              </div>

              {activeEvents.length ? (
                <div className="featured-grid">
                  {activeEvents.map((event, index) => (
                    <Link className="event-card" to={`/pos/sell?event=${encodeURIComponent(event.id)}`} key={event.id}>
                      <div className="event-card-image">
                        <img src={getEventImage(event.imageUrl, index)} alt="" loading="lazy" />
                        <span className="event-category">{event.category || 'Live event'}</span>
                      </div>
                      <div className="event-card-body">
                        <h3>{event.name}</h3>
                        <p className="event-card-description">{event.description}</p>
                        <div className="event-meta"><CalendarDays size={15} />{formatDate(event.startDate)}</div>
                        <div className="event-meta"><MapPin size={15} />{event.venue}</div>
                        <div className="event-card-action">Sell tickets <ArrowRight size={15} /></div>
                      </div>
                    </Link>
                  ))}
                </div>
              ) : (
                <Card>
                  <CardContent className="empty-state">
                    <h2>No published events available</h2>
                    <p>When your organizer publishes an event, it will appear here ready for walk-in sales.</p>
                  </CardContent>
                </Card>
              )}
            </section>

            <Card>
              <CardHeader>
                <div className="flex items-center justify-between gap-4">
                  <CardTitle>Recent transactions</CardTitle>
                  <Link className="text-link" to="/pos/sales">
                    View all <ArrowRight size={15} />
                  </Link>
                </div>
              </CardHeader>
              <CardContent>
                {recentSales.length ? (
                  <div className="space-y-3">
                    {recentSales.map((sale) => (
                      <div className="pos-ticket-row" key={sale.id}>
                        <div>
                          <h3>
                            {sale.bookingReference ? `${sale.bookingReference} · ` : ''}
                            {sale.eventTitle || 'Venue ticket sale'}
                          </h3>
                          <p>
                            {sale.buyerName || 'Walk-in Customer'} · {formatDateTime(sale.createdAt)} ·{' '}
                            {sale.items.reduce((sum, item) => sum + item.quantity, 0)} tickets
                          </p>
                        </div>
                        <div className="flex items-center gap-3">
                          <span className="status-pill status-pill-confirmed capitalize">{sale.paymentMethod}</span>
                          <strong className="font-semibold">{formatCurrency(sale.totalAmountInCents)}</strong>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="empty-state">
                    <h2>No sales recorded yet</h2>
                    <p>Completed walk-in sales will appear here immediately.</p>
                  </div>
                )}
              </CardContent>
            </Card>
          </>
        )}
      </div>
    </Layout>
  );
}
