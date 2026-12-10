import { Calendar, DollarSign, Users, Ticket } from 'lucide-react';
import { useDashboardStats, usePendingOrganizers, useApproveOrganizer, useRejectOrganizer } from './hooks';
import { useAllPayouts, useApprovePayout, useRejectPayout } from '../payouts/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatDateTime, formatCurrency } from '../../utils/format';

export function AdminDashboard() {
  const { data: stats, isLoading: statsLoading } = useDashboardStats();
  const { data: pendingOrganizers } = usePendingOrganizers();
  const { data: payouts } = useAllPayouts();
  
  const { mutate: approveOrganizer } = useApproveOrganizer();
  const { mutate: rejectOrganizer } = useRejectOrganizer();
  const { mutate: approvePayout } = useApprovePayout();
  const { mutate: rejectPayout } = useRejectPayout();

  if (statsLoading) return <Layout><LoadingSpinner /></Layout>;

  const pendingPayouts = payouts?.filter(p => p.status === 'pending') || [];

  return (
    <Layout>
      <div className="space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Admin Dashboard</h1>
          <p className="text-gray-600 mt-2">Platform overview and management</p>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Events</p>
                  <p className="text-3xl font-bold text-gray-900">{stats?.totalEvents || 0}</p>
                </div>
                <div className="p-3 bg-blue-100 rounded-full">
                  <Calendar className="h-8 w-8 text-blue-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Revenue</p>
                  <p className="text-2xl font-bold text-green-600">
                    {stats ? formatCurrency(stats.totalRevenue) : '-'}
                  </p>
                </div>
                <div className="p-3 bg-green-100 rounded-full">
                  <DollarSign className="h-8 w-8 text-green-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Tickets Sold</p>
                  <p className="text-3xl font-bold text-purple-600">{stats?.totalTicketsSold || 0}</p>
                </div>
                <div className="p-3 bg-purple-100 rounded-full">
                  <Ticket className="h-8 w-8 text-purple-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Bookings</p>
                  <p className="text-3xl font-bold text-orange-600">{stats?.totalBookings || 0}</p>
                </div>
                <div className="p-3 bg-orange-100 rounded-full">
                  <Users className="h-8 w-8 text-orange-600" />
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Pending Organizers */}
        {pendingOrganizers && pendingOrganizers.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Pending Organizer Approvals</CardTitle>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Business Name</TableHead>
                    <TableHead>Email</TableHead>
                    <TableHead>Phone</TableHead>
                    <TableHead>Requested</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {pendingOrganizers.map((org) => (
                    <TableRow key={org.id}>
                      <TableCell className="font-semibold">{org.businessName}</TableCell>
                      <TableCell>{org.businessEmail}</TableCell>
                      <TableCell>{org.businessPhone}</TableCell>
                      <TableCell>{formatDateTime(org.createdAt)}</TableCell>
                      <TableCell>
                        <div className="flex space-x-2">
                          <Button
                            size="sm"
                            onClick={() => approveOrganizer(org.id)}
                          >
                            Approve
                          </Button>
                          <Button
                            variant="danger"
                            size="sm"
                            onClick={() => rejectOrganizer(org.id)}
                          >
                            Reject
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        )}

        {/* Pending Payouts */}
        {pendingPayouts.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Pending Payout Requests</CardTitle>
            </CardHeader>
            <CardContent>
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
                      <TableCell className="font-mono text-sm">
                        {payout.organizerId.slice(0, 12)}...
                      </TableCell>
                      <TableCell className="font-semibold">
                        {formatCurrency(payout.amountInCents)}
                      </TableCell>
                      <TableCell>{formatDateTime(payout.requestedAt)}</TableCell>
                      <TableCell>
                        <div className="flex space-x-2">
                          <Button
                            size="sm"
                            onClick={() => approvePayout(payout.id)}
                          >
                            Approve
                          </Button>
                          <Button
                            variant="danger"
                            size="sm"
                            onClick={() => {
                              const reason = prompt('Enter rejection reason:');
                              if (reason) {
                                rejectPayout({ payoutId: payout.id, reason });
                              }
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
            </CardContent>
          </Card>
        )}
      </div>
    </Layout>
  );
}
