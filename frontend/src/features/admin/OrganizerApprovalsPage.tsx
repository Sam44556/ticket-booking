import { useState } from 'react';
import { Eye } from 'lucide-react';
import { useApproveOrganizer, usePendingOrganizers, useRejectOrganizer } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Modal } from '../../components/ui/Modal';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import type { Organizer } from '../../types/api';
import { formatDateTime } from '../../utils/format';

export function OrganizerApprovalsPage() {
  const { data: organizers, isLoading, error } = usePendingOrganizers();
  const { mutate: approveOrganizer, error: approveError } = useApproveOrganizer();
  const { mutate: rejectOrganizer, error: rejectError } = useRejectOrganizer();
  const [selectedOrganizer, setSelectedOrganizer] = useState<Organizer | null>(null);

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error) return <Layout><ErrorMessage message={getApiErrorMessage(error, 'Could not load organizer applications.')} /></Layout>;

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading title="Organizer approvals" description="Review businesses and verification photos before granting event access" eyebrow="Administration" />
        {(approveError || rejectError) && <ErrorMessage message={getApiErrorMessage(approveError || rejectError, 'Could not update this organizer application.')} />}
        <Card>
          <CardContent className="p-6">
            {organizers?.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Business</TableHead>
                    <TableHead>Email</TableHead>
                    <TableHead>Phone</TableHead>
                    <TableHead>Verification Photo</TableHead>
                    <TableHead>Requested</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {organizers.map((organizer) => (
                    <TableRow key={organizer.id}>
                      <TableCell className="font-semibold">{organizer.organizationName}</TableCell>
                      <TableCell>{organizer.contactEmail}</TableCell>
                      <TableCell>{organizer.contactPhone}</TableCell>
                      <TableCell>
                        {organizer.verificationDocument ? (
                          <button
                            type="button"
                            className="inline-flex items-center gap-2 text-sm font-semibold text-blue-600 hover:underline"
                            onClick={() => setSelectedOrganizer(organizer)}
                          >
                            <img
                              src={organizer.verificationDocument}
                              alt={`${organizer.organizationName} verification`}
                              className="h-10 w-14 rounded border border-gray-200 object-cover"
                            />
                            <Eye size={14} aria-hidden="true" />
                            View
                          </button>
                        ) : (
                          <span className="text-xs text-gray-500">No document</span>
                        )}
                      </TableCell>
                      <TableCell>{formatDateTime(organizer.createdAt)}</TableCell>
                      <TableCell>
                        <div className="flex gap-2">
                          <Button size="sm" onClick={() => approveOrganizer(organizer.id)}>Approve</Button>
                          <Button variant="danger" size="sm" onClick={() => rejectOrganizer(organizer.id)}>Reject</Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <div className="empty-state">
                <h2>No pending applications</h2>
                <p>New organizer applications will appear here for review.</p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Modal
        isOpen={!!selectedOrganizer}
        onClose={() => setSelectedOrganizer(null)}
        title={selectedOrganizer ? `${selectedOrganizer.organizationName} — Verification Document` : 'Verification Document'}
        size="lg"
      >
        {selectedOrganizer && (
          <div className="space-y-4">
            <div className="text-sm text-gray-600 space-y-1">
              <p><strong>Email:</strong> {selectedOrganizer.contactEmail}</p>
              <p><strong>Phone:</strong> {selectedOrganizer.contactPhone}</p>
              {selectedOrganizer.address && <p><strong>Address:</strong> {selectedOrganizer.address}</p>}
              {selectedOrganizer.description && <p><strong>Description:</strong> {selectedOrganizer.description}</p>}
            </div>
            {selectedOrganizer.verificationDocument && (
              <img
                src={selectedOrganizer.verificationDocument}
                alt={`${selectedOrganizer.organizationName} verification document`}
                className="max-h-[65vh] w-full rounded-lg border border-gray-200 object-contain bg-gray-50"
              />
            )}
            <div className="flex justify-end gap-2">
              <Button
                variant="danger"
                onClick={() => {
                  rejectOrganizer(selectedOrganizer.id);
                  setSelectedOrganizer(null);
                }}
              >
                Reject
              </Button>
              <Button
                onClick={() => {
                  approveOrganizer(selectedOrganizer.id);
                  setSelectedOrganizer(null);
                }}
              >
                Approve
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </Layout>
  );
}
