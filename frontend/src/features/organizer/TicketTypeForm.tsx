import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useCreateTicketType, useUpdateTicketType } from './hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { getApiErrorMessage } from '../../lib/axios';
import type { TicketType } from '../../types/api';

const ticketSchema = z.object({
  name: z.string().min(2, 'Name must be at least 2 characters'),
  type: z.enum(['regular', 'vip', 'early_bird', 'other']),
  description: z.string().max(1000).optional(),
  price: z.string().refine((val) => !isNaN(Number(val)) && Number(val) >= 0, {
    message: 'Price must be a valid non-negative number',
  }),
  quantity: z.string().refine((val) => Number.isInteger(Number(val)) && Number(val) > 0, {
    message: 'Quantity must be a whole number greater than 0',
  }),
  maxPerOrder: z.string().refine((val) => Number.isInteger(Number(val)) && Number(val) > 0, {
    message: 'Max per purchase must be greater than 0',
  }),
  salesStartDate: z.string().optional(),
  salesEndDate: z.string().optional(),
});

type TicketFormData = z.infer<typeof ticketSchema>;

interface TicketTypeFormProps {
  eventId: string;
  ticket?: TicketType;
  onSuccess: () => void;
  onCancel: () => void;
}

function toDateTimeLocal(value?: string): string {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  const offset = date.getTimezoneOffset() * 60000;
  return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}

export function TicketTypeForm({ eventId, ticket, onSuccess, onCancel }: TicketTypeFormProps) {
  const { mutate: createTicket, isPending: isCreating, error: createError } = useCreateTicketType(eventId);
  const { mutate: updateTicket, isPending: isUpdating, error: updateError } = useUpdateTicketType();
  const isEditing = !!ticket;
  const isPending = isCreating || isUpdating;
  const activeError = isEditing ? updateError : createError;

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<TicketFormData>({
    resolver: zodResolver(ticketSchema),
    defaultValues: ticket
      ? {
          name: ticket.name,
          type: ticket.type ?? 'regular',
          description: ticket.description ?? '',
          price: (ticket.priceInCents / 100).toFixed(2),
          quantity: String(ticket.quantity),
          maxPerOrder: String(ticket.maxPerOrder ?? 10),
          salesStartDate: toDateTimeLocal(ticket.salesStartDate),
          salesEndDate: toDateTimeLocal(ticket.salesEndDate),
        }
      : {
          type: 'regular',
          description: '',
          maxPerOrder: '10',
          salesStartDate: '',
          salesEndDate: '',
        },
  });

  const onSubmit = (data: TicketFormData) => {
    const payload = {
      name: data.name,
      type: data.type,
      description: data.description ?? '',
      priceInCents: Math.round(Number(data.price) * 100),
      quantity: Number(data.quantity),
      maxPerOrder: Number(data.maxPerOrder),
      salesStartDate: data.salesStartDate || undefined,
      salesEndDate: data.salesEndDate || undefined,
      isActive: ticket?.isActive ?? true,
    };

    if (isEditing && ticket) {
      updateTicket({ ticketId: ticket.id, data: payload }, { onSuccess });
      return;
    }

    createTicket(payload, { onSuccess });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="ticket-type-form space-y-4">
      {activeError && (
        <ErrorMessage
          message={getApiErrorMessage(activeError, `Could not ${isEditing ? 'update' : 'create'} ticket type.`)}
        />
      )}

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Ticket Name"
          placeholder="e.g., General Admission"
          error={errors.name?.message}
          {...register('name')}
        />
        <div>
          <label htmlFor="ticket-category" className="block text-sm font-medium text-gray-700 mb-1">
            Category
          </label>
          <select id="ticket-category" className="form-control" {...register('type')}>
            <option value="regular">Regular</option>
            <option value="vip">VIP</option>
            <option value="early_bird">Early Bird</option>
            <option value="other">Other</option>
          </select>
          {errors.type && <p className="mt-1 text-sm text-red-600">{errors.type.message}</p>}
        </div>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-1">
          Description
        </label>
        <textarea
          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          rows={3}
          placeholder="Ticket description..."
          {...register('description')}
        />
        {errors.description && (
          <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
        )}
      </div>

      <div className="grid grid-cols-3 gap-4">
        <Input
          label="Price (ETB)"
          type="number"
          step="0.01"
          placeholder="100.00"
          error={errors.price?.message}
          {...register('price')}
        />

        <Input
          label="Quantity"
          type="number"
          placeholder="100"
          error={errors.quantity?.message}
          {...register('quantity')}
        />

        <Input
          label="Max per Purchase"
          type="number"
          placeholder="10"
          error={errors.maxPerOrder?.message}
          {...register('maxPerOrder')}
        />
      </div>

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Sales Start (Optional)"
          type="datetime-local"
          error={errors.salesStartDate?.message}
          {...register('salesStartDate')}
        />

        <Input
          label="Sales End (Optional)"
          type="datetime-local"
          error={errors.salesEndDate?.message}
          {...register('salesEndDate')}
        />
      </div>

      <div className="flex justify-end space-x-2">
        <Button type="button" variant="secondary" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={isPending}>
          {isEditing ? 'Save Changes' : 'Create Ticket Type'}
        </Button>
      </div>
    </form>
  );
}
