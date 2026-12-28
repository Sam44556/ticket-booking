import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Plus, Trash2, UserCog } from 'lucide-react';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { Modal } from '../../components/ui/Modal';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatDateTime } from '../../utils/format';
import { useCreateStaffMember, usePOSStaff, useRemoveStaffMember, useUpdateStaffRole } from './hooks';

const staffSchema = z.object({
  fullName: z.string().min(2, 'Full name must be at least 2 characters').max(100),
  email: z.string().email('Invalid email address'),
  phone: z.string().min(7, 'Please enter a valid phone number').max(20),
  password: z.string().min(8, 'Password must be at least 8 characters').max(72),
  role: z.enum(['pos_operator', 'scanner']),
});

type StaffFormData = z.infer<typeof staffSchema>;

const roleLabels: Record<'pos_operator' | 'scanner', string> = {
  pos_operator: 'POS Operator',
  scanner: 'Scanner',
};

export function OrganizerStaffPage() {
  const { data: staff, isLoading, error } = usePOSStaff();
  const { mutate: createStaff, isPending: isCreating, error: createError } = useCreateStaffMember();
  const { mutate: updateRole, isPending: isUpdating, error: updateError } = useUpdateStaffRole();
  const { mutate: removeStaff, isPending: isRemoving, error: removeError } = useRemoveStaffMember();

  const [showAddModal, setShowAddModal] = useState(false);
  const [statusMessage, setStatusMessage] = useState('');

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<StaffFormData>({
    resolver: zodResolver(staffSchema),
    defaultValues: {
      role: 'pos_operator',
    },
  });

  const onSubmit = (data: StaffFormData) => {
    setStatusMessage('');
    createStaff(data, {
      onSuccess: (created) => {
        setStatusMessage(`${roleLabels[created.role]} account created for ${created.email || data.email}.`);
        reset({ fullName: '', email: '', phone: '', password: '', role: 'pos_operator' });
        setShowAddModal(false);
      },
    });
  };

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="POS & Scanner Staff"
          description="Create and manage point-of-sale operators and ticket scanners"
          eyebrow="Organizer team"
          action={
            <Button onClick={() => setShowAddModal(true)}>
              <Plus size={16} />
              Add POS / Scanner
            </Button>
          }
        />

        {statusMessage && <p className="notice notice-success" role="status">{statusMessage}</p>}
        {(updateError || removeError) && (
          <ErrorMessage message={getApiErrorMessage(updateError || removeError, 'Could not update staff member.')} />
        )}

        {isLoading ? (
          <LoadingSpinner />
        ) : error ? (
          <ErrorMessage message={getApiErrorMessage(error, 'Could not load your POS and scanner staff.')} />
        ) : (
          <Card>
            <CardHeader>
              <CardTitle>Assigned staff accounts</CardTitle>
            </CardHeader>
            <CardContent className="p-6">
              {staff?.length ? (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Name</TableHead>
                      <TableHead>Email</TableHead>
                      <TableHead>Phone</TableHead>
                      <TableHead>Role</TableHead>
                      <TableHead>Added</TableHead>
                      <TableHead>Actions</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {staff.map((member) => {
                      const nextRole = member.role === 'pos_operator' ? 'scanner' : 'pos_operator';
                      return (
                        <TableRow key={member.id}>
                          <TableCell className="font-semibold">{member.fullName || member.userId.slice(0, 8)}</TableCell>
                          <TableCell>{member.email || '-'}</TableCell>
                          <TableCell>{member.phone || '-'}</TableCell>
                          <TableCell>
                            <span className="status-pill status-pill-confirmed">
                              {roleLabels[member.role]}
                            </span>
                          </TableCell>
                          <TableCell>{member.createdAt ? formatDateTime(member.createdAt) : '-'}</TableCell>
                          <TableCell>
                            <div className="flex gap-2">
                              <Button
                                variant="secondary"
                                size="sm"
                                disabled={isUpdating}
                                onClick={() => updateRole({ userId: member.userId, role: nextRole })}
                              >
                                <UserCog size={14} />
                                Switch to {roleLabels[nextRole]}
                              </Button>
                              <Button
                                variant="danger"
                                size="sm"
                                disabled={isRemoving}
                                onClick={() => {
                                  if (confirm(`Remove ${member.fullName || member.email || 'this staff member'}?`)) {
                                    removeStaff(member.userId);
                                  }
                                }}
                              >
                                <Trash2 size={14} />
                                Remove
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              ) : (
                <div className="empty-state">
                  <h2>No POS or scanner accounts yet</h2>
                  <p>Add a point-of-sale operator to sell cash tickets or a scanner to check in attendees at the gate.</p>
                  <Button onClick={() => setShowAddModal(true)}>
                    <Plus size={16} />
                    Add first staff member
                  </Button>
                </div>
              )}
            </CardContent>
          </Card>
        )}
      </div>

      <Modal isOpen={showAddModal} onClose={() => setShowAddModal(false)} title="Add POS / Scanner account" size="md">
        <form onSubmit={handleSubmit(onSubmit)} className="event-form space-y-4">
          {createError && (
            <ErrorMessage message={getApiErrorMessage(createError, 'Could not create staff account.')} />
          )}
          <Input
            label="Full Name"
            placeholder="Gate Staff"
            error={errors.fullName?.message}
            {...register('fullName')}
          />
          <Input
            label="Email"
            type="email"
            placeholder="staff@example.com"
            error={errors.email?.message}
            {...register('email')}
          />
          <Input
            label="Phone"
            type="tel"
            placeholder="+251912345678"
            error={errors.phone?.message}
            {...register('phone')}
          />
          <Input
            label="Password"
            type="password"
            placeholder="At least 8 characters"
            error={errors.password?.message}
            {...register('password')}
          />
          <div>
            <label htmlFor="staff-role" className="block text-sm font-medium text-gray-700 mb-1">
              Account Role
            </label>
            <select id="staff-role" className="form-control" {...register('role')}>
              <option value="pos_operator">POS Operator (Sell cash tickets)</option>
              <option value="scanner">Scanner (Verify QR tickets at entrance)</option>
            </select>
            {errors.role?.message && <p className="mt-1 text-sm text-red-600">{errors.role.message}</p>}
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="secondary" onClick={() => setShowAddModal(false)}>
              Cancel
            </Button>
            <Button type="submit" isLoading={isCreating}>
              Create account
            </Button>
          </div>
        </form>
      </Modal>
    </Layout>
  );
}
