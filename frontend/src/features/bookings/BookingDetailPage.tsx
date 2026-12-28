import { useParams, useNavigate } from 'react-router-dom';
import { ArrowLeft, CheckCircle, Ticket, XCircle } from 'lucide-react';
import { useBooking, useCancelBooking } from './hooks';
import { useCreatePayment, useProcessPayment } from '../payments/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { getApiErrorMessage } from '../../lib/axios';
import { formatDateTime, formatCurrency } from '../../utils/format';

export function BookingDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  
  const { data: booking, isLoading, error } = useBooking(id!);
  const { mutate: createPayment, isPending: isCreatingPayment, error: paymentError } = useCreatePayment();
  const { mutate: processPayment, isPending: isProcessing, error: processError } = useProcessPayment();
  const { mutate: cancelBooking, isPending: isCancelling } = useCancelBooking();
  const activePaymentError = paymentError || processError;

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error || !booking) return <Layout><ErrorMessage message="Booking not found" /></Layout>;

  const handlePayment = () => {
    createPayment(
      {
        bookingId: booking.id,
        paymentMethod: 'online',
        idempotencyKey: crypto.randomUUID(),
      },
      {
        onSuccess: (payment) => {
          processPayment(
            { paymentId: payment.id, transactionRef: `TXN-${crypto.randomUUID()}` },
            { onSuccess: () => navigate(`/tickets?booking=${booking.id}`) }
          );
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
      <div className="booking-detail-page">
        <button type="button" className="back-link" onClick={() => navigate(-1)}><ArrowLeft size={17} /> Back</button>
        <Card>
          <CardHeader>
            <div className="flex justify-between items-start">
              <CardTitle>Booking summary</CardTitle>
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
              <div className="booking-reference">
                <Ticket size={17} />
                <span>
                <p className="text-sm text-gray-600">Booking ID</p>
                <p className="font-mono text-sm">{booking.id}</p>
                </span>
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
                    {activePaymentError && (
                      <p className="form-error">
                        {getApiErrorMessage(activePaymentError, 'Payment couldn’t be started. Please try again.')}
                      </p>
                    )}
                    <Button
                      className="w-full"
                      size="lg"
                      onClick={handlePayment}
                      isLoading={isCreatingPayment || isProcessing}
                    >
                      Proceed to secure payment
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
