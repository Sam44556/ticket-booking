import { useAllPayouts, useApprovePayout, useRejectPayout } from '../payouts/hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency, formatDateTime } from '../../utils/format';

export function PayoutApprovalsPage() {
  const { data: payouts, isLoading, error } = useAllPayouts();
  const { mutate: approvePayout, error: approveError } = useApprovePayout();
  const { mutate: rejectPayout, error: rejectError } = useRejectPayout();
  const pendingPayouts = payouts?.filter((payout) => payout.status === 'pending') ?? [];

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error) return <Layout><ErrorMessage message={getApiErrorMessage(error, 'Could not load payout requests.')} /></Layout>;

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading title="Payout approvals" description="Review and process organizer payout requests" eyebrow="Administration" />
        {(approveError || rejectError) && <ErrorMessage message={getApiErrorMessage(approveError || rejectError, 'Could not update this payout request.')} />}
        <Card>
          <CardContent className="p-6">
            {pendingPayouts.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Organizer ID</TableHead>
                    <TableHead>Amount</TableHead>
                    <TableHead>Requested</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {pendingPayouts.map((payout) => (
                    <TableRow key={payout.id}>
                      <TableCell className="font-mono text-sm">{payout.organizerId.slice(0, 12)}...</TableCell>
                      <TableCell className="font-semibold">{formatCurrency(payout.amountInCents)}</TableCell>
                      <TableCell>{formatDateTime(payout.requestedAt)}</TableCell>
                      <TableCell>
                        <div className="flex gap-2">
                          <Button size="sm" onClick={() => approvePayout(payout.id)}>Approve</Button>
                          <Button
                            variant="danger"
                            size="sm"
                            onClick={() => {
                              const reason = prompt('Enter rejection reason:');
                              if (reason?.trim()) rejectPayout({ payoutId: payout.id, reason: reason.trim() });
                            }}
                          >
                            Reject
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="empty-state">
                <h2>No pending payouts</h2>
                <p>New organizer payout requests will appear here for review.</p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
