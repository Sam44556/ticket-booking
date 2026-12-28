import { useState } from 'react';
import { Plus, Edit, Trash2 } from 'lucide-react';
import { useEventTickets } from '../events/hooks';
import { useDeleteTicketType } from './hooks';
import { Modal } from '../../components/ui/Modal';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import type { TicketType } from '../../types/api';
import { formatCurrency } from '../../utils/format';
import { TicketTypeForm } from './TicketTypeForm';

interface ManageTicketsModalProps {
  eventId: string;
  isOpen: boolean;
  onClose: () => void;
}

export function ManageTicketsModal({ eventId, isOpen, onClose }: ManageTicketsModalProps) {
  const { data: tickets, isLoading } = useEventTickets(eventId);
  const { mutate: deleteTicket, error: deleteError } = useDeleteTicketType();

  const [showCreateForm, setShowCreateForm] = useState(false);
  const [editingTicket, setEditingTicket] = useState<TicketType | null>(null);

  const handleDelete = (ticketId: string) => {
    if (confirm('Are you sure you want to delete this ticket type?')) {
      deleteTicket(ticketId);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Manage Ticket Types" size="xl">
      {showCreateForm || editingTicket ? (
        <TicketTypeForm
          eventId={eventId}
          ticket={editingTicket ?? undefined}
          onSuccess={() => {
            setShowCreateForm(false);
            setEditingTicket(null);
          }}
          onCancel={() => {
            setShowCreateForm(false);
            setEditingTicket(null);
          }}
        />
      ) : (
        <div className="ticket-type-list space-y-4">
          <div className="flex justify-end">
            <Button onClick={() => setShowCreateForm(true)}>
              <Plus className="h-4 w-4 mr-2" />
              Add Ticket Type
            </Button>
          </div>
          {deleteError && (
            <ErrorMessage message={getApiErrorMessage(deleteError, 'Could not delete ticket type.')} />
          )}

          {isLoading ? (
            <LoadingSpinner />
          ) : tickets && tickets.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Price</TableHead>
                  <TableHead>Quantity</TableHead>
                  <TableHead>Sold</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {tickets.map((ticket) => (
                  <TableRow key={ticket.id}>
                    <TableCell className="font-semibold">{ticket.name}</TableCell>
                    <TableCell>{formatCurrency(ticket.priceInCents)}</TableCell>
                    <TableCell>{ticket.quantity}</TableCell>
                    <TableCell>{ticket.quantitySold}</TableCell>
                    <TableCell>
                      <div className="flex space-x-2">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Edit ${ticket.name}`}
                          onClick={() => setEditingTicket(ticket)}
                        >
                          <Edit className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Delete ${ticket.name}`}
                          onClick={() => handleDelete(ticket.id)}
                        >
                          <Trash2 className="h-4 w-4 text-red-600" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <div className="text-center py-12">
              <p className="text-gray-500 mb-4">No ticket types created yet</p>
              <Button onClick={() => setShowCreateForm(true)}>
                <Plus className="h-4 w-4 mr-2" />
                Create First Ticket Type
              </Button>
            </div>
          )}
        </div>
      )}
    </Modal>
  );
}
