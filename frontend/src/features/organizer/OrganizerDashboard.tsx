import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Plus, Calendar, DollarSign, Users, Ticket } from 'lucide-react';
import { useEvents } from '../events/hooks';
import { useBalance } from './hooks';
import { useAuthStore } from '../../store/authStore';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatDate, formatCurrency } from '../../utils/format';
import { Modal } from '../../components/ui/Modal';
import { CreateEventForm } from './CreateEventForm';
import { ManageTicketsModal } from './ManageTicketsModal';

export function OrganizerDashboard() {
  const { user } = useAuthStore();
  const { data: eventsData, isLoading } = useEvents();
  const { data: balance } = useBalance();
  
  const [showCreateEvent, setShowCreateEvent] = useState(false);
  const [selectedEventForTickets, setSelectedEventForTickets] = useState<string | null>(null);

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;

  const events = eventsData?.data || [];

  return (
    <Layout>
      <div className="space-y-6">
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Organizer Dashboard</h1>
            <p className="text-gray-600 mt-2">Manage your events and track revenue</p>
          </div>
          <Button onClick={() => setShowCreateEvent(true)}>
            <Plus className="h-4 w-4 mr-2" />
            Create Event
          </Button>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Events</p>
                  <p className="text-3xl font-bold text-gray-900">{events.length}</p>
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
                  <p className="text-sm text-gray-600">Available Balance</p>
                  <p className="text-2xl font-bold text-green-600">
                    {balance ? formatCurrency(balance.availableBalanceInCents) : 'Loading...'}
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
                  <p className="text-sm text-gray-600">Pending Balance</p>
                  <p className="text-2xl font-bold text-yellow-600">
                    {balance ? formatCurrency(balance.pendingBalanceInCents) : 'Loading...'}
                  </p>
                </div>
                <div className="p-3 bg-yellow-100 rounded-full">
                  <DollarSign className="h-8 w-8 text-yellow-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Earned</p>
                  <p className="text-2xl font-bold text-purple-600">
                    {balance ? formatCurrency(balance.totalEarnedInCents) : 'Loading...'}
                  </p>
                </div>
                <div className="p-3 bg-purple-100 rounded-full">
                  <DollarSign className="h-8 w-8 text-purple-600" />
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Events Table */}
        <Card>
          <CardHeader>
            <CardTitle>My Events</CardTitle>
          </CardHeader>
          <CardContent>
            {events.length > 0 ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Event Name</TableHead>
                    <TableHead>Date</TableHead>
                    <TableHead>Venue</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {events.map((event) => (
                    <TableRow key={event.id}>
                      <TableCell className="font-semibold">{event.name}</TableCell>
                      <TableCell>{formatDate(event.startDate)}</TableCell>
                      <TableCell>{event.venue}</TableCell>
                      <TableCell>
                        <span
                          className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                            event.status === 'published'
                              ? 'bg-green-100 text-green-800'
                              : event.status === 'cancelled'
                              ? 'bg-red-100 text-red-800'
                              : 'bg-gray-100 text-gray-800'
                          }`}
                        >
                          {event.status}
                        </span>
                      </TableCell>
                      <TableCell>
                        <div className="flex space-x-2">
                          <Link to={`/events/${event.id}`}>
                            <Button variant="ghost" size="sm">View</Button>
                          </Link>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => setSelectedEventForTickets(event.id)}
                          >
                            <Ticket className="h-4 w-4 mr-1" />
                            Tickets
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="text-center py-12">
                <p className="text-gray-500 mb-4">You haven't created any events yet</p>
                <Button onClick={() => setShowCreateEvent(true)}>
                  <Plus className="h-4 w-4 mr-2" />
                  Create Your First Event
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Create Event Modal */}
      <Modal
        isOpen={showCreateEvent}
        onClose={() => setShowCreateEvent(false)}
        title="Create New Event"
        size="lg"
      >
        <CreateEventForm onSuccess={() => setShowCreateEvent(false)} />
      </Modal>

      {/* Manage Tickets Modal */}
      {selectedEventForTickets && (
        <ManageTicketsModal
          eventId={selectedEventForTickets}
          isOpen={!!selectedEventForTickets}
          onClose={() => setSelectedEventForTickets(null)}
        />
      )}
    </Layout>
  );
}
