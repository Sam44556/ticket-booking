import { useState } from 'react';
import { DollarSign, ShoppingCart } from 'lucide-react';
import { usePOSSales, useCreatePOSSale } from './hooks';
import { usePOSStaff } from '../organizer/hooks';
import { useEventTickets } from '../events/hooks';
import { useAuthStore } from '../../store/authStore';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatDateTime, formatCurrency } from '../../utils/format';

export function POSDashboard() {
  const { user } = useAuthStore();
  const { data: sales, isLoading: salesLoading } = usePOSSales();
  const { data: staff, isLoading: staffLoading } = usePOSStaff();
  const { mutate: createSale, isPending: isCreating } = useCreatePOSSale();
  
  // Get first assigned event (in real app, should allow selection)
  const assignedEvent = staff && staff.length > 0 ? staff[0].eventId : null;
  const { data: tickets } = useEventTickets(assignedEvent || '');
  
  const [cart, setCart] = useState<Record<string, number>>({});

  if (salesLoading || staffLoading) return <Layout><LoadingSpinner /></Layout>;

  const handleQuantityChange = (ticketId: string, quantity: number) => {
    if (quantity <= 0) {
      const { [ticketId]: _, ...rest } = cart;
      setCart(rest);
    } else {
      setCart({ ...cart, [ticketId]: quantity });
    }
  };

  const calculateTotal = () => {
    if (!tickets) return 0;
    return tickets.reduce((total, ticket) => {
      const quantity = cart[ticket.id] || 0;
      return total + ticket.priceInCents * quantity;
    }, 0);
  };

  const handleCheckout = (paymentMethod: 'cash' | 'card') => {
    if (!assignedEvent) return;

    const items = Object.entries(cart).map(([ticketTypeId, quantity]) => ({
      ticketTypeId,
      quantity,
    }));

    if (items.length === 0) return;

    createSale(
      { eventId: assignedEvent, items, paymentMethod },
      {
        onSuccess: () => {
          setCart({});
          alert('Sale completed successfully!');
        },
      }
    );
  };

  const totalSales = sales?.reduce((sum, sale) => sum + sale.totalAmountInCents, 0) || 0;

  return (
    <Layout>
      <div className="space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">POS Terminal</h1>
          <p className="text-gray-600 mt-2">Sell tickets at the venue</p>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Today's Sales</p>
                  <p className="text-3xl font-bold text-gray-900">{sales?.length || 0}</p>
                </div>
                <div className="p-3 bg-blue-100 rounded-full">
                  <ShoppingCart className="h-8 w-8 text-blue-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Revenue</p>
                  <p className="text-3xl font-bold text-green-600">{formatCurrency(totalSales)}</p>
                </div>
                <div className="p-3 bg-green-100 rounded-full">
                  <DollarSign className="h-8 w-8 text-green-600" />
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* POS Terminal */}
        {assignedEvent && tickets && tickets.length > 0 ? (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Ticket Selection */}
            <Card>
              <CardHeader>
                <CardTitle>Select Tickets</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {tickets.map((ticket) => {
                    const available = ticket.quantity - ticket.quantitySold;
                    const quantity = cart[ticket.id] || 0;

                    return (
                      <div
                        key={ticket.id}
                        className="flex items-center justify-between p-4 border rounded-lg"
                      >
                        <div className="flex-1">
                          <h4 className="font-semibold">{ticket.name}</h4>
                          <p className="text-lg font-bold text-blue-600">
                            {formatCurrency(ticket.priceInCents)}
                          </p>
                          <p className="text-sm text-gray-500">{available} available</p>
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
                </div>
              </CardContent>
            </Card>

            {/* Cart & Checkout */}
            <Card>
              <CardHeader>
                <CardTitle>Cart</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {Object.keys(cart).length > 0 ? (
                    <>
                      <div className="space-y-2">
                        {Object.entries(cart).map(([ticketId, quantity]) => {
                          const ticket = tickets.find(t => t.id === ticketId);
                          if (!ticket) return null;

                          return (
                            <div key={ticketId} className="flex justify-between text-sm">
                              <span>
                                {ticket.name} x{quantity}
                              </span>
                              <span>{formatCurrency(ticket.priceInCents * quantity)}</span>
                            </div>
                          );
                        })}
                      </div>

                      <div className="border-t pt-4">
                        <div className="flex justify-between items-center text-xl font-bold">
                          <span>Total</span>
                          <span className="text-blue-600">{formatCurrency(calculateTotal())}</span>
                        </div>
                      </div>

                      <div className="space-y-2">
                        <Button
                          className="w-full"
                          size="lg"
                          onClick={() => handleCheckout('cash')}
                          isLoading={isCreating}
                        >
                          Pay Cash
                        </Button>
                        <Button
                          variant="secondary"
                          className="w-full"
                          size="lg"
                          onClick={() => handleCheckout('card')}
                          isLoading={isCreating}
                        >
                          Pay Card
                        </Button>
                      </div>
                    </>
                  ) : (
                    <div className="text-center py-12 text-gray-500">
                      Cart is empty
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          </div>
        ) : (
          <Card>
            <CardContent className="p-12 text-center">
              <p className="text-gray-500">
                {!assignedEvent
                  ? 'You are not assigned to any events'
                  : 'No tickets available for this event'}
              </p>
            </CardContent>
          </Card>
        )}

        {/* Sales History */}
        <Card>
          <CardHeader>
            <CardTitle>Recent Sales</CardTitle>
          </CardHeader>
          <CardContent>
            {sales && sales.length > 0 ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Tickets</TableHead>
                    <TableHead>Payment</TableHead>
                    <TableHead>Total</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {sales.map((sale) => (
                    <TableRow key={sale.id}>
                      <TableCell>{formatDateTime(sale.createdAt)}</TableCell>
                      <TableCell>
                        {sale.items.reduce((sum, item) => sum + item.quantity, 0)} tickets
                      </TableCell>
                      <TableCell className="capitalize">{sale.paymentMethod}</TableCell>
                      <TableCell className="font-semibold">
                        {formatCurrency(sale.totalAmountInCents)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="text-center py-12">
                <p className="text-gray-500">No sales yet</p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
