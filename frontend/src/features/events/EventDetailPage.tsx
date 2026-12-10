import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Calendar, MapPin, Clock } from 'lucide-react';
import { useEvent, useEventTickets } from './hooks';
import { useCreateBooking } from '../bookings/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { formatDate, formatDateTime, formatCurrency } from '../../utils/format';
import { useAuthStore } from '../../store/authStore';

export function EventDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { isAuthenticated } = useAuthStore();
  
  const { data: event, isLoading: eventLoading, error: eventError } = useEvent(id!);
  const { data: tickets, isLoading: ticketsLoading } = useEventTickets(id!);
  const { mutate: createBooking, isPending: isBooking } = useCreateBooking();

  const [selectedTickets, setSelectedTickets] = useState<Record<string, number>>({});

  if (eventLoading || ticketsLoading) return <Layout><LoadingSpinner /></Layout>;
  if (eventError || !event) return <Layout><ErrorMessage message="Event not found" /></Layout>;

  const handleQuantityChange = (ticketId: string, quantity: number) => {
    if (quantity <= 0) {
      const { [ticketId]: _, ...rest } = selectedTickets;
      setSelectedTickets(rest);
    } else {
      setSelectedTickets({ ...selectedTickets, [ticketId]: quantity });
    }
  };

  const calculateTotal = () => {
    if (!tickets) return 0;
    return tickets.reduce((total, ticket) => {
      const quantity = selectedTickets[ticket.id] || 0;
      return total + ticket.priceInCents * quantity;
    }, 0);
  };

  const handleBooking = () => {
    if (!isAuthenticated) {
      navigate('/login');
      return;
    }

    const items = Object.entries(selectedTickets).map(([ticketTypeId, quantity]) => ({
      ticketTypeId,
      quantity,
    }));

    if (items.length === 0) return;

    createBooking(
      { eventId: event.id, items },
      {
        onSuccess: (booking) => {
          navigate(`/bookings/${booking.id}`);
        },
      }
    );
  };

  const totalTickets = Object.values(selectedTickets).reduce((a, b) => a + b, 0);

  return (
    <Layout>
      <div className="max-w-4xl mx-auto space-y-6">
        <Card>
          {event.imageUrl && (
            <img
              src={event.imageUrl}
              alt={event.name}
              className="w-full h-64 object-cover rounded-t-lg"
            />
          )}
          <CardHeader>
            <div className="flex justify-between items-start">
              <CardTitle>{event.name}</CardTitle>
              <span
                className={`px-3 py-1 text-sm font-semibold rounded-full ${
                  event.status === 'published'
                    ? 'bg-green-100 text-green-800'
                    : event.status === 'cancelled'
                    ? 'bg-red-100 text-red-800'
                    : 'bg-gray-100 text-gray-800'
                }`}
              >
                {event.status}
              </span>
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <p className="text-gray-700">{event.description}</p>
              
              <div className="space-y-2">
                <div className="flex items-center text-gray-600">
                  <Calendar className="h-5 w-5 mr-3" />
                  <span>
                    {formatDate(event.startDate)} - {formatDate(event.endDate)}
                  </span>
                </div>
                <div className="flex items-center text-gray-600">
                  <Clock className="h-5 w-5 mr-3" />
                  <span>{formatDateTime(event.startDate)}</span>
                </div>
                <div className="flex items-center text-gray-600">
                  <MapPin className="h-5 w-5 mr-3" />
                  <span>{event.venue}</span>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {event.status === 'published' && tickets && tickets.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Available Tickets</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {tickets.map((ticket) => {
                  const available = ticket.quantity - ticket.quantitySold;
                  const quantity = selectedTickets[ticket.id] || 0;

                  return (
                    <div
                      key={ticket.id}
                      className="flex items-center justify-between p-4 border rounded-lg"
                    >
                      <div className="flex-1">
                        <h4 className="font-semibold text-gray-900">{ticket.name}</h4>
                        <p className="text-sm text-gray-600">{ticket.description}</p>
                        <p className="text-lg font-bold text-blue-600 mt-1">
                          {formatCurrency(ticket.priceInCents)}
                        </p>
                        <p className="text-sm text-gray-500">
                          {available} tickets available
                        </p>
                      </div>
                      
                      <div className="flex items-center space-x-2">
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => handleQuantityChange(ticket.id, quantity - 1)}
                          disabled={quantity === 0}
                        >
                          -
                        </Button>
                        <span className="w-12 text-center font-semibold">{quantity}</span>
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => handleQuantityChange(ticket.id, quantity + 1)}
                          disabled={quantity >= available}
                        >
                          +
                        </Button>
                      </div>
                    </div>
                  );
                })}

                {totalTickets > 0 && (
                  <div className="border-t pt-4 space-y-4">
                    <div className="flex justify-between items-center text-lg font-semibold">
                      <span>Total ({totalTickets} tickets)</span>
                      <span className="text-blue-600">{formatCurrency(calculateTotal())}</span>
                    </div>
                    <Button
                      className="w-full"
                      size="lg"
                      onClick={handleBooking}
                      isLoading={isBooking}
                    >
                      Book Now
                    </Button>
                  </div>
                )}
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </Layout>
  );
}
