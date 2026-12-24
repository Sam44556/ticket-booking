import { useState, useEffect, useCallback } from 'react';
import { Html5QrcodeScanner } from 'html5-qrcode';
import { CheckCircle, XCircle, Camera } from 'lucide-react';
import { useScanTicket, useMyCheckIns } from './hooks';
import { usePOSStaff } from '../organizer/hooks';
import { Layout } from '../../components/layout/Layout';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { formatDateTime } from '../../utils/format';
import { getApiErrorMessage } from '../../lib/axios';

export function ScannerDashboard() {
  const { data: staff, isLoading: staffLoading } = usePOSStaff();
  const assignedEvent = staff && staff.length > 0 ? staff[0].eventId : null;
  
  const { data: checkIns, isLoading: checkInsLoading } = useMyCheckIns(assignedEvent || undefined);
  const { mutate: scanTicket, isPending: isScanning } = useScanTicket();

  const [scanMode, setScanMode] = useState<'camera' | 'manual'>('camera');
  const [manualCode, setManualCode] = useState('');
  const [lastScanResult, setLastScanResult] = useState<{
    success: boolean;
    message: string;
  } | null>(null);

  const handleScan = useCallback((ticketIdentifier: string) => {
    if (!assignedEvent) return;

    scanTicket(
      { ticketIdentifier, eventId: assignedEvent },
      {
        onSuccess: () => {
          setLastScanResult({
            success: true,
            message: 'Ticket checked in successfully!',
          });
          setTimeout(() => setLastScanResult(null), 3000);
        },
        onError: (error: unknown) => {
          setLastScanResult({
            success: false,
            message: getApiErrorMessage(error, 'Check-in failed'),
          });
          setTimeout(() => setLastScanResult(null), 3000);
        },
      }
    );
  }, [assignedEvent, scanTicket]);

  useEffect(() => {
    if (scanMode === 'camera' && assignedEvent) {
      const scanner = new Html5QrcodeScanner(
        'qr-reader',
        { fps: 10, qrbox: { width: 250, height: 250 } },
        false
      );

      scanner.render(
        (decodedText) => {
          handleScan(decodedText);
        },
        (error) => {
          console.log(error);
        }
      );

      return () => {
        scanner.clear();
      };
    }
  }, [scanMode, assignedEvent, handleScan]);

  const handleManualScan = () => {
    if (manualCode.trim()) {
      handleScan(manualCode.trim());
      setManualCode('');
    }
  };

  if (staffLoading || checkInsLoading) return <Layout><LoadingSpinner /></Layout>;

  if (!assignedEvent) {
    return (
      <Layout>
        <Card>
          <CardContent className="p-12 text-center">
            <p className="text-gray-500">You are not assigned to any events</p>
          </CardContent>
        </Card>
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Scanner Dashboard</h1>
          <p className="text-gray-600 mt-2">Check in attendees at the venue</p>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Total Check-ins</p>
                  <p className="text-3xl font-bold text-gray-900">{checkIns?.length || 0}</p>
                </div>
                <div className="p-3 bg-green-100 rounded-full">
                  <CheckCircle className="h-8 w-8 text-green-600" />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-600">Scan Mode</p>
                  <div className="flex space-x-2 mt-2">
                    <Button
                      size="sm"
                      variant={scanMode === 'camera' ? 'primary' : 'secondary'}
                      onClick={() => setScanMode('camera')}
                    >
                      <Camera className="h-4 w-4 mr-1" />
                      Camera
                    </Button>
                    <Button
                      size="sm"
                      variant={scanMode === 'manual' ? 'primary' : 'secondary'}
                      onClick={() => setScanMode('manual')}
                    >
                      Manual
                    </Button>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Scanner */}
        <Card>
          <CardHeader>
            <CardTitle>Scan Ticket</CardTitle>
          </CardHeader>
          <CardContent>
            {lastScanResult && (
              <div
                className={`mb-4 p-4 rounded-lg flex items-center ${
                  lastScanResult.success
                    ? 'bg-green-50 text-green-800'
                    : 'bg-red-50 text-red-800'
                }`}
              >
                {lastScanResult.success ? (
                  <CheckCircle className="h-5 w-5 mr-2" />
                ) : (
                  <XCircle className="h-5 w-5 mr-2" />
                )}
                {lastScanResult.message}
              </div>
            )}

            {scanMode === 'camera' ? (
              <div id="qr-reader" className="w-full" />
            ) : (
              <div className="space-y-4">
                <Input
                  label="Enter Ticket Code"
                  placeholder="Paste or type ticket identifier..."
                  value={manualCode}
                  onChange={(e) => setManualCode(e.target.value)}
                  onKeyPress={(e) => e.key === 'Enter' && handleManualScan()}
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

        {/* Check-in History */}
        <Card>
          <CardHeader>
            <CardTitle>Recent Check-ins</CardTitle>
          </CardHeader>
          <CardContent>
            {checkIns && checkIns.length > 0 ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Ticket ID</TableHead>
                    <TableHead>Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {checkIns.slice(0, 20).map((checkIn) => (
                    <TableRow key={checkIn.id}>
                      <TableCell>{formatDateTime(checkIn.scannedAt)}</TableCell>
                      <TableCell className="font-mono text-sm">
                        {checkIn.ticketId.slice(0, 12)}...
                      </TableCell>
                      <TableCell>
                        <span className="inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                          {checkIn.status}
                        </span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="text-center py-12">
                <p className="text-gray-500">No check-ins yet</p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
