import { useState } from 'react';
import { Plus, Edit, Trash2 } from 'lucide-react';
import { useEventTickets } from '../events/hooks';
import { useCreateTicketType, useDeleteTicketType } from './hooks';
import { Modal } from '../../components/ui/Modal';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatCurrency } from '../../utils/format';
import { TicketTypeForm } from './TicketTypeForm';

interface ManageTicketsModalProps {
  eventId: string;
  isOpen: boolean;
  onClose: () => void;
}

export function ManageTicketsModal({ eventId, isOpen, onClose }: ManageTicketsModalProps) {
  const { data: tickets, isLoading } = useEventTickets(eventId);
  const { mutate: deleteTicket } = useDeleteTicketType();
  
  const [showCreateForm, setShowCreateForm] = useState(false);

  const handleDelete = (ticketId: string) => {
    if (confirm('Are you sure you want to delete this ticket type?')) {
      deleteTicket(ticketId);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Manage Ticket Types" size="xl">
      {showCreateForm ? (
        <TicketTypeForm
          eventId={eventId}
          onSuccess={() => setShowCreateForm(false)}
          onCancel={() => setShowCreateForm(false)}
        />
      ) : (
        <div className="space-y-4">
          <div className="flex justify-end">
            <Button onClick={() => setShowCreateForm(true)}>
              <Plus className="h-4 w-4 mr-2" />
              Add Ticket Type
            </Button>
          </div>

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
                        <Button variant="ghost" size="sm">
                          <Edit className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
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
