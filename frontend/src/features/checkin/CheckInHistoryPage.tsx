import { useState } from 'react';
import { Link } from 'react-router-dom';
import { ScanLine, Search } from 'lucide-react';
import { useMyCheckIns } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatDateTime } from '../../utils/format';

export function CheckInHistoryPage() {
  const { data: checkIns, isLoading, error } = useMyCheckIns();
  const [search, setSearch] = useState('');

  const allCheckIns = checkIns ?? [];
  const filteredCheckIns = allCheckIns.filter((item) => {
    const term = search.trim().toLowerCase();
    return !term || item.ticketId.toLowerCase().includes(term);
  });

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error) {
    return (
      <Layout>
        <ErrorMessage message={getApiErrorMessage(error, 'Could not load check-in history.')} />
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Check-in history"
          description="Review recent tickets scanned during gate check-in"
          eyebrow="Check-in"
          action={
            <Link to="/scanner/dashboard">
              <Button><ScanLine size={16} /> Open scanner</Button>
            </Link>
          }
        />

        <div className="events-toolbar">
          <div className="events-search">
            <label className="events-search-input">
              <Search size={16} />
              <input
                aria-label="Search check-ins"
                placeholder="Search by ticket ID"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
              />
            </label>
          </div>
          <span className="text-sm text-gray-600 px-3">
            <strong>{filteredCheckIns.length}</strong> checked in
          </span>
        </div>

        <Card>
          <CardContent className="p-6">
            {filteredCheckIns.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Ticket ID</TableHead>
                    <TableHead>Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredCheckIns.slice(0, 50).map((checkIn) => (
                    <TableRow key={checkIn.id}>
                      <TableCell>{formatDateTime(checkIn.scannedAt)}</TableCell>
                      <TableCell className="font-mono text-sm">{checkIn.ticketId}</TableCell>
                      <TableCell>
                        <span className="status-pill status-pill-confirmed">Checked in</span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="empty-state">
                <h2>No check-ins yet</h2>
                <p>Scanned tickets will appear here as soon as attendees enter.</p>
                <Link to="/scanner/dashboard"><Button>Open scanner</Button></Link>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
