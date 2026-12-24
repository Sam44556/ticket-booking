import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { QRCodeCanvas } from 'qrcode.react';
import { Download } from 'lucide-react';
import { useBookingTickets } from '../bookings/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { ErrorMessage } from '../../components/shared/ErrorMessage';

export function TicketsPage() {
  const [searchParams] = useSearchParams();
  const bookingId = searchParams.get('booking');
  const [downloadError, setDownloadError] = useState('');

  const { data: tickets, isLoading, error } = useBookingTickets(bookingId!);

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error || !tickets) return <Layout><ErrorMessage message="Tickets not found" /></Layout>;

  const handleDownload = (ticketId: string) => {
    const ticketElement = Array.from(document.querySelectorAll<HTMLElement>('[data-ticket-qr]'))
      .find((element) => element.dataset.ticketQr === ticketId);
    const canvas = ticketElement?.querySelector<HTMLCanvasElement>('canvas');
    if (!canvas) {
      setDownloadError('Couldn’t prepare this QR code for download. Please refresh and try again.');
      return;
    }

    const download = document.createElement('a');
    download.download = `evently-ticket-${ticketId.slice(0, 8)}.png`;
    download.href = canvas.toDataURL('image/png');
    download.click();
    setDownloadError('');
  };

  return (
    <Layout>
      <div className="max-w-4xl mx-auto space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Your Tickets</h1>
          <p className="text-gray-600 mt-2">
            Present these QR codes at the event entrance
          </p>
        </div>
        {downloadError && <p className="notice notice-error">{downloadError}</p>}

        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          {tickets.map((ticket) => (
            <Card key={ticket.id}>
              <CardHeader>
                <CardTitle className="text-lg">Ticket #{ticket.id.slice(0, 8)}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="flex justify-center bg-white p-4 rounded-lg" data-ticket-qr={ticket.id}>
                    <QRCodeCanvas value={ticket.uniqueIdentifier || ticket.qrCode} size={200} />
                  </div>

                  <div className="text-center">
                    <p className="text-sm font-mono text-gray-600">
                      {ticket.uniqueIdentifier}
                    </p>
                  </div>

                  {ticket.isCheckedIn && (
                    <div className="text-center">
                      <span className="inline-flex px-3 py-1 text-sm font-semibold rounded-full bg-green-100 text-green-800">
                        Checked In
                      </span>
                    </div>
                  )}

                  <Button
                    variant="secondary"
                    className="w-full"
                    onClick={() => handleDownload(ticket.id)}
                  >
                    <Download className="h-4 w-4 mr-2" />
                    Download QR code
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    </Layout>
  );
}
