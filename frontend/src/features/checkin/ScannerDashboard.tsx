import { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { Html5QrcodeScanner } from 'html5-qrcode';
import { Camera, CheckCircle, ClipboardCheck, Keyboard, ScanLine, XCircle } from 'lucide-react';
import { useMyCheckIns, useScannerEvents, useScanTicket } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatDate } from '../../utils/format';

export function ScannerDashboard() {
  const { data: events, isLoading: eventsLoading, error: eventsError } = useScannerEvents();
  const { data: checkIns } = useMyCheckIns();
  const eventList = events ?? [];

  const [selectedEventId, setSelectedEventId] = useState<string>('');
  const assignedEvent =
    eventList.find((evt) => evt.id === selectedEventId) ?? eventList[0] ?? null;

  const { mutate: scanTicket, isPending: isScanning } = useScanTicket();

  const [scanMode, setScanMode] = useState<'camera' | 'manual'>('camera');
  const [manualCode, setManualCode] = useState('');
  const [lastScanResult, setLastScanResult] = useState<{
    success: boolean;
    message: string;
    ticketId?: string;
  } | null>(null);

  const lastScannedCodeRef = useRef<{ code: string; at: number } | null>(null);

  const handleScan = useCallback(
    (rawIdentifier: string) => {
      const ticketIdentifier = rawIdentifier.trim();
      if (!assignedEvent || !ticketIdentifier || isScanning) return;

      const now = Date.now();
      if (
        lastScannedCodeRef.current &&
        lastScannedCodeRef.current.code === ticketIdentifier &&
        now - lastScannedCodeRef.current.at < 3000
      ) {
        return;
      }
      lastScannedCodeRef.current = { code: ticketIdentifier, at: now };

      scanTicket(
        { ticketIdentifier, eventId: assignedEvent.id },
        {
          onSuccess: (record) => {
            setLastScanResult({
              success: true,
              message: `Ticket ${record.ticketId.slice(0, 8)} checked in successfully!`,
              ticketId: record.ticketId,
            });
          },
          onError: (error: unknown) => {
            setLastScanResult({
              success: false,
              message: getApiErrorMessage(error, 'Check-in failed'),
            });
          },
        }
      );
    },
    [assignedEvent, isScanning, scanTicket]
  );

  useEffect(() => {
    if (scanMode !== 'camera' || !assignedEvent) return;

    const scanner = new Html5QrcodeScanner(
      'qr-reader',
      { fps: 10, qrbox: { width: 250, height: 250 } },
      false
    );

    scanner.render(
      (decodedText) => {
        handleScan(decodedText);
      },
      () => {
        // Ignore continuous frame-level decode misses while camera focuses
      }
    );

    return () => {
      void scanner.clear().catch(() => {});
    };
  }, [scanMode, assignedEvent, handleScan]);

  const handleManualScan = () => {
    if (manualCode.trim()) {
      handleScan(manualCode.trim());
      setManualCode('');
    }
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
          title="Scan tickets"
          description="Check in attendees at the venue using the camera QR scanner or a ticket code"
          eyebrow="Check-in"
          action={
            <Link to="/scanner/history">
              <Button variant="secondary">
                <ClipboardCheck size={16} /> History ({checkIns?.length ?? 0})
              </Button>
            </Link>
          }
        />

        {!assignedEvent ? (
          <Card>
            <CardContent className="empty-state">
              <h2>No published events available</h2>
              <p>Published events from your assigned organizer will appear here for door check-in.</p>
            </CardContent>
          </Card>
        ) : (
          <>
            <div className="pos-event-selector" role="tablist" aria-label="Assigned events">
              {eventList.map((event) => {
                const isSelected = event.id === assignedEvent.id;
                return (
                  <button
                    key={event.id}
                    type="button"
                    role="tab"
                    aria-selected={isSelected}
                    className={`pos-event-pill${isSelected ? ' pos-event-pill-active' : ''}`}
                    onClick={() => {
                      setSelectedEventId(event.id);
                      setLastScanResult(null);
                    }}
                  >
                    <strong>{event.name}</strong>
                    <small>{formatDate(event.startDate)} · {event.venue}</small>
                  </button>
                );
              })}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <Card>
                <CardContent className="p-6">
                  <p className="text-sm text-gray-600">Scan mode</p>
                  <div className="flex gap-2 mt-2">
                    <Button
                      size="sm"
                      variant={scanMode === 'camera' ? 'primary' : 'secondary'}
                      onClick={() => setScanMode('camera')}
                    >
                      <Camera className="h-4 w-4" />
                      Camera
                    </Button>
                    <Button
                      size="sm"
                      variant={scanMode === 'manual' ? 'primary' : 'secondary'}
                      onClick={() => setScanMode('manual')}
                    >
                      <Keyboard className="h-4 w-4" />
                      Manual
                    </Button>
                  </div>
                </CardContent>
              </Card>

              <Card>
                <CardContent className="p-6">
                  <p className="text-sm text-gray-600">Total scanned by you</p>
                  <p className="text-3xl font-bold mt-2">{checkIns?.length ?? 0}</p>
                </CardContent>
              </Card>
            </div>

            <Card>
              <CardHeader>
                <CardTitle>
                  <ScanLine className="inline-block mr-2 h-5 w-5" />
                  Ticket scanner · {assignedEvent.name}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                {lastScanResult && (
                  <div
                    role="status"
                    className={`p-4 rounded-lg flex items-center gap-2 ${
                      lastScanResult.success
                        ? 'bg-green-50 text-green-800'
                        : 'bg-red-50 text-red-800'
                    }`}
                  >
                    {lastScanResult.success ? (
                      <CheckCircle className="h-5 w-5 flex-shrink-0" />
                    ) : (
                      <XCircle className="h-5 w-5 flex-shrink-0" />
                    )}
                    <span>{lastScanResult.message}</span>
                  </div>
                )}

                {scanMode === 'camera' ? (
                  <div id="qr-reader" className="w-full" />
                ) : (
                  <div className="space-y-4">
                    <Input
                      label="Enter QR Token or Ticket Code"
                      placeholder="Paste QR token or type TKT-..."
                      value={manualCode}
                      onChange={(e) => setManualCode(e.target.value)}
                      onKeyDown={(e) => e.key === 'Enter' && handleManualScan()}
                    />
                    <Button
                      onClick={handleManualScan}
                      isLoading={isScanning}
                      disabled={!manualCode.trim()}
                    >
                      Check In
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>
          </>
        )}
      </div>
    </Layout>
  );
}
