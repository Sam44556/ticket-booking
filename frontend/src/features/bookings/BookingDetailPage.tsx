import { useParams, useNavigate } from 'react-router-dom';
import { CheckCircle, XCircle } from 'lucide-react';
import { useBooking, useCancelBooking } from './hooks';
import { useProcessPayment } from '../payments/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { formatDateTime, formatCurrency } from '../../utils/format';

export function BookingDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  
  const { data: booking, isLoading, error } = useBooking(id!);
  const { mutate: processPayment, isPending: isProcessing } = useProcessPayment();
  const { mutate: cancelBooking, isPending: isCancelling } = useCancelBooking();

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error || !booking) return <Layout><ErrorMessage message="Booking not found" /></Layout>;

  const handlePayment = () => {
    // In a real application, this would integrate with a payment gateway
    // For now, we'll simulate payment completion
    processPayment(
      { 
        paymentId: booking.id, // This should be the payment ID from createPayment
        transactionRef: `TXN-${Date.now()}` 
      },
      {
        onSuccess: () => {
          navigate(`/tickets?booking=${booking.id}`);
        },
      }
    );
  };

  const handleCancel = () => {
    if (confirm('Are you sure you want to cancel this booking?')) {
      cancelBooking(booking.id, {
        onSuccess: () => {
          navigate('/attendee/dashboard');
        },
      });
    }
  };

  return (
    <Layout>
      <div className="max-w-2xl mx-auto space-y-6">
        <Card>
          <CardHeader>
            <div className="flex justify-between items-start">
              <CardTitle>Booking Details</CardTitle>
              <div className="flex items-center">
                {booking.status === 'confirmed' ? (
                  <span className="flex items-center text-green-600">
                    <CheckCircle className="h-5 w-5 mr-1" />
                    Confirmed
                  </span>
                ) : booking.status === 'cancelled' ? (
                  <span className="flex items-center text-red-600">
                    <XCircle className="h-5 w-5 mr-1" />
                    Cancelled
                  </span>
                ) : (
                  <span className="flex items-center text-yellow-600">
                    <XCircle className="h-5 w-5 mr-1" />
                    Pending
                  </span>
                )}
              </div>
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div>
                <p className="text-sm text-gray-600">Booking ID</p>
                <p className="font-mono text-sm">{booking.id}</p>
              </div>

              <div>
                <p className="text-sm text-gray-600">Created At</p>
                <p>{formatDateTime(booking.createdAt)}</p>
              </div>

              <div className="border-t pt-4">
                <h4 className="font-semibold mb-2">Ticket Items</h4>
                <div className="space-y-2">
                  {booking.items.map((item, index) => (
                    <div key={index} className="flex justify-between text-sm">
                      <span>
                        Ticket Type ({item.quantity}x)
                      </span>
                      <span>{formatCurrency(item.priceInCents * item.quantity)}</span>
                    </div>
                  ))}
                </div>
              </div>

              <div className="border-t pt-4">
                <div className="flex justify-between items-center text-lg font-semibold">
                  <span>Total Amount</span>
                  <span className="text-blue-600">{formatCurrency(booking.totalAmountInCents)}</span>
                </div>
              </div>

              <div className="border-t pt-4 space-y-2">
                {booking.status === 'pending' && (
                  <>
                    <Button
                      className="w-full"
                      size="lg"
                      onClick={handlePayment}
                      isLoading={isProcessing}
                    >
                      Proceed to Payment
                    </Button>
                    <Button
                      variant="danger"
                      className="w-full"
                      onClick={handleCancel}
                      isLoading={isCancelling}
                    >
                      Cancel Booking
                    </Button>
                  </>
                )}

                {booking.status === 'confirmed' && (
                  <Button
                    className="w-full"
                    onClick={() => navigate(`/tickets?booking=${booking.id}`)}
                  >
                    View Tickets
                  </Button>
                )}
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
