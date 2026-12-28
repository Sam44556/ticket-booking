import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Search, Ticket } from 'lucide-react';
import { usePOSSales } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency, formatDateTime } from '../../utils/format';

type MethodFilter = 'all' | 'cash' | 'card';

export function POSSalesPage() {
  const { data: sales, isLoading, error } = usePOSSales();
  const [search, setSearch] = useState('');
  const [methodFilter, setMethodFilter] = useState<MethodFilter>('all');

  const allSales = sales ?? [];
  const filteredSales = allSales.filter((sale) => {
    const matchesMethod = methodFilter === 'all' || sale.paymentMethod === methodFilter;
    const term = search.trim().toLowerCase();
    const matchesSearch =
      !term ||
      (sale.bookingReference ?? '').toLowerCase().includes(term) ||
      (sale.eventTitle ?? '').toLowerCase().includes(term) ||
      (sale.buyerName ?? '').toLowerCase().includes(term);
    return matchesMethod && matchesSearch;
  });

  const filteredRevenue = filteredSales.reduce((sum, sale) => sum + sale.totalAmountInCents, 0);
  const filteredTickets = filteredSales.reduce(
    (sum, sale) => sum + sale.items.reduce((itemSum, item) => itemSum + item.quantity, 0),
    0
  );

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Sales history"
          description="Search completed walk-in sales, ticket counts, and payment methods"
          eyebrow="Point of sale"
          action={<Link to="/pos/sell"><Button><Ticket size={16} /> New sale</Button></Link>}
        />

        {isLoading ? (
          <LoadingSpinner />
        ) : error ? (
          <ErrorMessage message={getApiErrorMessage(error, 'Could not load sales history.')} />
        ) : (
          <>
            <div className="events-toolbar">
              <div className="events-search">
                <label className="events-search-input">
                  <Search size={16} />
                  <input
                    aria-label="Search POS sales"
                    placeholder="Search reference, event, or buyer"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                  />
                </label>
              </div>
              <div className="attendee-filter-pills" role="tablist" aria-label="Filter by payment method">
                {(
                  [
                    ['all', `All (${allSales.length})`],
                    ['cash', 'Cash'],
                    ['card', 'Card'],
                  ] as const
                ).map(([value, label]) => (
                  <button
                    key={value}
                    type="button"
                    role="tab"
                    aria-selected={methodFilter === value}
                    className={`attendee-filter-pill${methodFilter === value ? ' attendee-filter-pill-active' : ''}`}
                    onClick={() => setMethodFilter(value)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            <div className="results-summary">
              <span>
                Showing <strong>{filteredSales.length}</strong> sales ·{' '}
                <strong>{filteredTickets}</strong> tickets
              </span>
              <span>
                Total: <strong>{formatCurrency(filteredRevenue)}</strong>
              </span>
            </div>

            <Card>
              <CardContent className="p-6">
                {filteredSales.length ? (
                  <div className="overflow-x-auto">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Time</TableHead>
                          <TableHead>Reference</TableHead>
                          <TableHead>Event</TableHead>
                          <TableHead>Buyer</TableHead>
                          <TableHead>Tickets</TableHead>
                          <TableHead>Payment</TableHead>
                          <TableHead>Total</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {filteredSales.map((sale) => (
                          <TableRow key={sale.id}>
                            <TableCell>{formatDateTime(sale.createdAt)}</TableCell>
                            <TableCell className="font-mono font-semibold">
                              {sale.bookingReference || sale.id.slice(0, 8)}
                            </TableCell>
                            <TableCell>{sale.eventTitle || '—'}</TableCell>
                            <TableCell>{sale.buyerName || 'Walk-in Customer'}</TableCell>
                            <TableCell>
                              {sale.items.map((i) => `${i.quantity}× ${i.ticketName || 'Ticket'}`).join(', ') ||
                                `${sale.items.reduce((sum, item) => sum + item.quantity, 0)} tickets`}
                            </TableCell>
                            <TableCell>
                              <span className="status-pill status-pill-confirmed capitalize">{sale.paymentMethod}</span>
                            </TableCell>
                            <TableCell className="font-semibold">{formatCurrency(sale.totalAmountInCents)}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                ) : (
                  <div className="empty-state">
                    <h2>No matching sales</h2>
                    <p>Completed sales matching your search or payment filter will appear here.</p>
                    <Link to="/pos/sell"><Button>Open sell terminal</Button></Link>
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
