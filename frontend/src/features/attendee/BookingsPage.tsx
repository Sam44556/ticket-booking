import { Link } from 'react-router-dom';
import { useBookings } from '../bookings/hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency, formatDateTime } from '../../utils/format';

export function BookingsPage() {
  const { data: bookings, isLoading, error } = useBookings();

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error) return <Layout><ErrorMessage message={getApiErrorMessage(error, 'Could not load your bookings.')} /></Layout>;

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading title="My bookings" description="Review your booking status, payment total, and details" eyebrow="Attendee" />
        <Card>
          <CardContent className="p-6">
            {bookings?.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Booking ID</TableHead>
                    <TableHead>Date</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Total</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {bookings.map((booking) => (
                    <TableRow key={booking.id}>
                      <TableCell className="font-mono text-sm">{booking.id.slice(0, 8)}...</TableCell>
                      <TableCell>{formatDateTime(booking.createdAt)}</TableCell>
                      <TableCell><span className={`status-pill status-pill-${booking.status}`}>{booking.status}</span></TableCell>
                      <TableCell className="font-semibold">{formatCurrency(booking.totalAmountInCents)}</TableCell>
                      <TableCell>
                        <Link to={`/bookings/${booking.id}`}><Button variant="ghost" size="sm">View details</Button></Link>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="empty-state">
                <h2>No bookings yet</h2>
                <p>Browse events to find one you want to attend.</p>
                <Link to="/events"><Button>Browse events</Button></Link>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
