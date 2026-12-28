import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Ban, Edit, Globe, Plus, Ticket, Trash2 } from 'lucide-react';
import { useCancelEvent, useDeleteEvent, useOrganizerEvents, usePublishEvent } from '../events/hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Modal } from '../../components/ui/Modal';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import type { Event } from '../../types/api';
import { formatDate } from '../../utils/format';
import { CreateEventForm } from './CreateEventForm';
import { ManageTicketsModal } from './ManageTicketsModal';

export function OrganizerEventsPage() {
  const { data: eventsData, isLoading, error } = useOrganizerEvents();
  const { mutate: publishEvent, isPending: isPublishing, error: publishError } = usePublishEvent();
  const { mutate: cancelEvent, isPending: isCancelling, error: cancelError } = useCancelEvent();
  const { mutate: deleteEvent, isPending: isDeleting, error: deleteError } = useDeleteEvent();

  const [showCreateEvent, setShowCreateEvent] = useState(false);
  const [editingEvent, setEditingEvent] = useState<Event | null>(null);
  const [selectedEventForTickets, setSelectedEventForTickets] = useState<string | null>(null);
  const events = eventsData?.data ?? [];
  const actionError = publishError || cancelError || deleteError;

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="My events"
          description="Create, edit, publish, and configure ticket types for your events"
          eyebrow="Organizer"
          action={<Button onClick={() => setShowCreateEvent(true)}><Plus size={16} />Create event</Button>}
        />
        {actionError && (
          <ErrorMessage message={getApiErrorMessage(actionError, 'Could not update this event.')} />
        )}
        {isLoading ? (
          <LoadingSpinner />
        ) : error ? (
          <ErrorMessage message={getApiErrorMessage(error, 'Could not load your events.')} />
        ) : (
          <Card>
            <CardContent className="p-6">
              {events.length ? (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Event</TableHead>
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
                        <TableCell><span className={`status-pill status-pill-${event.status}`}>{event.status}</span></TableCell>
                        <TableCell>
                          <div className="flex flex-wrap gap-2">
                            <Link to={`/events/${event.id}`}><Button variant="ghost" size="sm">Preview</Button></Link>
                            <Button variant="ghost" size="sm" onClick={() => setSelectedEventForTickets(event.id)}>
                              <Ticket size={15} />Tickets
                            </Button>
                            {event.status !== 'cancelled' && (
                              <Button variant="ghost" size="sm" onClick={() => setEditingEvent(event)}>
                                <Edit size={15} />Edit
                              </Button>
                            )}
                            {event.status === 'draft' && (
                              <>
                                <Button
                                  size="sm"
                                  disabled={isPublishing}
                                  onClick={() => publishEvent(event.id)}
                                >
                                  <Globe size={15} />Publish
                                </Button>
                                <Button
                                  variant="danger"
                                  size="sm"
                                  disabled={isDeleting}
                                  onClick={() => {
                                    if (confirm(`Delete draft event "${event.name}"?`)) {
                                      deleteEvent(event.id);
                                    }
                                  }}
                                >
                                  <Trash2 size={15} />Delete
                                </Button>
                              </>
                            )}
                            {event.status === 'published' && (
                              <Button
                                variant="danger"
                                size="sm"
                                disabled={isCancelling}
                                onClick={() => {
                                  if (confirm(`Cancel published event "${event.name}"?`)) {
                                    cancelEvent(event.id);
                                  }
                                }}
                              >
                                <Ban size={15} />Cancel
                              </Button>
                            )}
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              ) : (
                <div className="empty-state">
                  <h2>No events yet</h2>
                  <p>Create your first event to start publishing tickets.</p>
                  <Button onClick={() => setShowCreateEvent(true)}><Plus size={16} />Create event</Button>
                </div>
              )}
            </CardContent>
          </Card>
        )}
      </div>
      <Modal isOpen={showCreateEvent} onClose={() => setShowCreateEvent(false)} title="Create new event" size="lg">
        <CreateEventForm onSuccess={() => setShowCreateEvent(false)} />
      </Modal>
      <Modal isOpen={!!editingEvent} onClose={() => setEditingEvent(null)} title="Edit event" size="lg">
        {editingEvent && (
          <CreateEventForm event={editingEvent} onSuccess={() => setEditingEvent(null)} />
        )}
      </Modal>
      {selectedEventForTickets && (
        <ManageTicketsModal
          eventId={selectedEventForTickets}
          isOpen
          onClose={() => setSelectedEventForTickets(null)}
        />
      )}
    </Layout>
  );
}
