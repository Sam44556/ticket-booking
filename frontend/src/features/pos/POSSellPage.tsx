import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { QRCodeCanvas } from 'qrcode.react';
import { Banknote, Check, CheckCircle2, Copy, CreditCard, Download, RotateCcw, User } from 'lucide-react';
import { useCreatePOSSale, usePOSEvents } from './hooks';
import { useEventTickets } from '../events/hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import type { POSSaleReceipt } from '../../types/api';
import { formatCurrency, formatDate } from '../../utils/format';

export function POSSellPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const { data: events, isLoading: eventsLoading, error: eventsError } = usePOSEvents();
  const eventList = events ?? [];
  const requestedEventId = searchParams.get('event');
  const selectedEvent =
    eventList.find((item) => item.id === requestedEventId) ?? eventList[0] ?? null;

  const { data: tickets, isLoading: ticketsLoading, error: ticketsError } = useEventTickets(
    selectedEvent?.id ?? ''
  );
  const { mutate: createSale, isPending: isCreating, error: saleError } = useCreatePOSSale();

  const [cart, setCart] = useState<Record<string, number>>({});
  const [buyerName, setBuyerName] = useState('Walk-in Customer');
  const [buyerEmail, setBuyerEmail] = useState('');
  const [buyerPhone, setBuyerPhone] = useState('');
  const [receipt, setReceipt] = useState<POSSaleReceipt | null>(null);
  const [copiedTicketId, setCopiedTicketId] = useState<string | null>(null);
  const [qrDownloadError, setQrDownloadError] = useState('');

  const issuedQRTickets = receipt
    ? receipt.issuedTickets && receipt.issuedTickets.length > 0
      ? receipt.issuedTickets
      : receipt.tickets.map((code, index) => ({
          id: `${receipt.bookingId || 'pos'}-${index}`,
          ticketCode: code,
          qrCode: code,
          ticketName: 'Ticket',
        }))
    : [];

  const handleDownloadTicketQR = (ticketId: string, ticketCode: string) => {
    const wrapper = Array.from(document.querySelectorAll<HTMLElement>('[data-pos-ticket-qr]'))
      .find((el) => el.dataset.posTicketQr === ticketId);
    const canvas = wrapper?.querySelector<HTMLCanvasElement>('canvas');
    if (!canvas) {
      setQrDownloadError('Could not prepare the QR code image. Please try again.');
      return;
    }
    const download = document.createElement('a');
    download.download = `${ticketCode || `ticket-${ticketId.slice(0, 8)}`}.png`;
    download.href = canvas.toDataURL('image/png');
    download.click();
    setQrDownloadError('');
  };

  const handleCopyToken = async (ticketId: string, qrValue: string) => {
    try {
      await navigator.clipboard?.writeText(qrValue);
      setCopiedTicketId(ticketId);
      setTimeout(() => setCopiedTicketId((curr) => (curr === ticketId ? null : curr)), 2000);
    } catch {
      setQrDownloadError('Copy failed. Please download the QR PNG instead.');
    }
  };

  const selectEvent = (eventId: string) => {
    setCart({});
    setReceipt(null);
    setSearchParams({ event: eventId });
  };

  const calculateTotal = () =>
    tickets?.reduce((total, ticket) => total + ticket.priceInCents * (cart[ticket.id] ?? 0), 0) ?? 0;

  const totalItems = Object.values(cart).reduce((sum, quantity) => sum + quantity, 0);

  const changeQuantity = (ticketId: string, quantity: number, maxAllowed: number) => {
    setReceipt(null);
    setCart((current) => {
      if (quantity <= 0) {
        const next = { ...current };
        delete next[ticketId];
        return next;
      }
      return { ...current, [ticketId]: Math.min(quantity, maxAllowed) };
    });
  };

  const checkout = (paymentMethod: 'cash' | 'card') => {
    if (!selectedEvent) return;
    const items = Object.entries(cart).map(([ticketTypeId, quantity]) => ({ ticketTypeId, quantity }));
    if (!items.length) return;

    createSale(
      {
        eventId: selectedEvent.id,
        buyerName: buyerName.trim() || 'Walk-in Customer',
        buyerEmail: buyerEmail.trim() || undefined,
        buyerPhone: buyerPhone.trim() || undefined,
        idempotencyKey: crypto.randomUUID(),
        items,
        paymentMethod,
      },
      {
        onSuccess: (createdReceipt) => {
          setCart({});
          setReceipt(createdReceipt);
        },
      }
    );
  };

  if (eventsLoading) return <Layout><LoadingSpinner /></Layout>;
  if (eventsError) {
    return (
      <Layout>
        <ErrorMessage message={getApiErrorMessage(eventsError, 'Could not load your assigned events.')} />
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Sell tickets"
          description="Select an assigned event, choose ticket quantities, and complete an in-person sale"
          eyebrow="Point of sale"
        />

        {!selectedEvent ? (
          <Card>
            <CardContent className="empty-state">
              <h2>No published events available</h2>
              <p>You can sell tickets as soon as your organizer publishes an event.</p>
            </CardContent>
          </Card>
        ) : (
          <>
            <div className="pos-event-selector" role="tablist" aria-label="Assigned events">
              {eventList.map((event) => {
                const isSelected = event.id === selectedEvent.id;
                return (
                  <button
                    key={event.id}
                    type="button"
                    role="tab"
                    aria-selected={isSelected}
                    className={`pos-event-pill${isSelected ? ' pos-event-pill-active' : ''}`}
                    onClick={() => selectEvent(event.id)}
                  >
                    <strong>{event.name}</strong>
                    <small>{formatDate(event.startDate)} · {event.venue}</small>
                  </button>
                );
              })}
            </div>

            {ticketsLoading ? (
              <LoadingSpinner />
            ) : ticketsError ? (
              <ErrorMessage message={getApiErrorMessage(ticketsError, 'Could not load ticket types.')} />
            ) : tickets?.length ? (
              <div className="pos-workspace">
                <Card>
                  <CardHeader>
                    <div className="flex items-center justify-between gap-4">
                      <CardTitle>Select tickets · {selectedEvent.name}</CardTitle>
                      {totalItems > 0 && (
                        <Button variant="ghost" size="sm" onClick={() => setCart({})}>
                          <RotateCcw size={14} /> Clear
                        </Button>
                      )}
                    </div>
                  </CardHeader>
                  <CardContent className="pos-ticket-list">
                    {tickets.map((ticket) => {
                      const available = Math.max(0, ticket.quantity - ticket.quantitySold);
                      const maxAllowed =
                        (ticket.maxPerOrder ?? 0) > 0
                          ? Math.min(available, ticket.maxPerOrder!)
                          : available;
                      const quantity = cart[ticket.id] ?? 0;
                      const isDisabled = !ticket.isActive || available <= 0;

                      return (
                        <div className="pos-ticket-row" key={ticket.id}>
                          <div>
                            <h3>{ticket.name}</h3>
                            <p>
                              {formatCurrency(ticket.priceInCents)} ·{' '}
                              {available > 0 ? `${available} available` : 'Sold out'}
                              {ticket.maxPerOrder ? ` · max ${ticket.maxPerOrder}/order` : ''}
                            </p>
                          </div>
                          <div className="ticket-stepper">
                            <Button
                              variant="secondary"
                              size="sm"
                              aria-label={`Remove one ${ticket.name}`}
                              onClick={() => changeQuantity(ticket.id, quantity - 1, maxAllowed)}
                              disabled={quantity <= 0}
                            >
                              −
                            </Button>
                            <span>{quantity}</span>
                            <Button
                              variant="secondary"
                              size="sm"
                              aria-label={`Add one ${ticket.name}`}
                              onClick={() => changeQuantity(ticket.id, quantity + 1, maxAllowed)}
                              disabled={isDisabled || quantity >= maxAllowed}
                            >
                              +
                            </Button>
                          </div>
                        </div>
                      );
                    })}
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle>Cart &amp; checkout</CardTitle>
                  </CardHeader>
                  <CardContent className="pos-cart">
                    {receipt ? (
                      <div className="pos-receipt-card" role="status">
                        <div className="pos-receipt-header">
                          <CheckCircle2 size={22} />
                          <div>
                            <strong>Sale completed</strong>
                            <p>Reference {receipt.bookingReference}</p>
                          </div>
                        </div>
                        <div className="pos-cart-total">
                          <span>Total paid</span>
                          <strong>{formatCurrency(receipt.totalAmountInCents)}</strong>
                        </div>
                        {issuedQRTickets.length > 0 && (
                          <div className="pos-qr-list">
                            <small>Ticket QR codes ready to share with the buyer</small>
                            {qrDownloadError && <p className="notice notice-error">{qrDownloadError}</p>}
                            {issuedQRTickets.map((ticket, index) => {
                              const qrValue = ticket.qrCode || ticket.ticketCode;
                              return (
                                <div className="pos-qr-card" key={ticket.id}>
                                  <div className="pos-qr-meta">
                                    <strong>{ticket.ticketName || 'Ticket'} #{index + 1}</strong>
                                    <span className="font-mono text-xs text-gray-600">{ticket.ticketCode}</span>
                                  </div>
                                  <div className="pos-qr-canvas" data-pos-ticket-qr={ticket.id}>
                                    <QRCodeCanvas value={qrValue} size={152} />
                                  </div>
                                  <div className="pos-qr-actions">
                                    <Button
                                      variant="secondary"
                                      size="sm"
                                      onClick={() => handleDownloadTicketQR(ticket.id, ticket.ticketCode)}
                                    >
                                      <Download size={14} /> Download QR
                                    </Button>
                                    <Button
                                      variant="ghost"
                                      size="sm"
                                      onClick={() => void handleCopyToken(ticket.id, qrValue)}
                                    >
                                      {copiedTicketId === ticket.id ? <Check size={14} /> : <Copy size={14} />}
                                      {copiedTicketId === ticket.id ? 'Copied' : 'Copy code'}
                                    </Button>
                                  </div>
                                </div>
                              );
                            })}
                          </div>
                        )}
                        <Button className="w-full" onClick={() => setReceipt(null)}>
                          Start new sale
                        </Button>
                      </div>
                    ) : totalItems > 0 ? (
                      <>
                        <div className="pos-buyer-fields">
                          <div className="flex items-center gap-2 text-sm font-semibold text-gray-700">
                            <User size={15} /> Walk-in buyer details
                          </div>
                          <Input
                            label="Buyer name"
                            value={buyerName}
                            onChange={(e) => setBuyerName(e.target.value)}
                            placeholder="Walk-in Customer"
                          />
                          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                            <Input
                              label="Email (optional)"
                              type="email"
                              value={buyerEmail}
                              onChange={(e) => setBuyerEmail(e.target.value)}
                              placeholder="buyer@example.com"
                            />
                            <Input
                              label="Phone (optional)"
                              type="tel"
                              value={buyerPhone}
                              onChange={(e) => setBuyerPhone(e.target.value)}
                              placeholder="0911000000"
                            />
                          </div>
                        </div>

                        <div className="pos-cart-items">
                          {Object.entries(cart).map(([ticketId, quantity]) => {
                            const ticket = tickets.find((item) => item.id === ticketId);
                            return ticket ? (
                              <div key={ticketId}>
                                <span>{ticket.name} × {quantity}</span>
                                <strong>{formatCurrency(ticket.priceInCents * quantity)}</strong>
                              </div>
                            ) : null;
                          })}
                        </div>

                        <div className="pos-cart-total">
                          <span>Total ({totalItems} {totalItems === 1 ? 'ticket' : 'tickets'})</span>
                          <strong>{formatCurrency(calculateTotal())}</strong>
                        </div>

                        {saleError && (
                          <ErrorMessage message={getApiErrorMessage(saleError, 'Could not complete this sale.')} />
                        )}

                        <div className="pos-checkout-actions">
                          <Button onClick={() => checkout('cash')} isLoading={isCreating}>
                            <Banknote size={16} /> Pay cash
                          </Button>
                          <Button variant="secondary" onClick={() => checkout('card')} isLoading={isCreating}>
                            <CreditCard size={16} /> Pay by card
                          </Button>
                        </div>
                      </>
                    ) : (
                      <div className="empty-state">
                        <h2>Your cart is empty</h2>
                        <p>Use + on any ticket tier to prepare an in-person sale.</p>
                      </div>
                    )}
                  </CardContent>
                </Card>
              </div>
            ) : (
              <Card>
                <CardContent className="empty-state">
                  <h2>No tickets available</h2>
                  <p>This event does not have ticket types configured yet.</p>
                </CardContent>
              </Card>
            )}
          </>
        )}
      </div>
    </Layout>
  );
}
