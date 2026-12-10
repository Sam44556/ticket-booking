import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useCreateTicketType } from './hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';

const ticketSchema = z.object({
  name: z.string().min(2, 'Name must be at least 2 characters'),
  description: z.string().min(5, 'Description must be at least 5 characters'),
  price: z.string().refine((val) => !isNaN(Number(val)) && Number(val) >= 0, {
    message: 'Price must be a valid number',
  }),
  quantity: z.string().refine((val) => !isNaN(Number(val)) && Number(val) > 0, {
    message: 'Quantity must be greater than 0',
  }),
  salesStartDate: z.string(),
  salesEndDate: z.string(),
});

type TicketFormData = z.infer<typeof ticketSchema>;

interface TicketTypeFormProps {
  eventId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

export function TicketTypeForm({ eventId, onSuccess, onCancel }: TicketTypeFormProps) {
  const { mutate: createTicket, isPending } = useCreateTicketType(eventId);
  
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<TicketFormData>({
    resolver: zodResolver(ticketSchema),
  });

  const onSubmit = (data: TicketFormData) => {
    createTicket(
      {
        name: data.name,
        description: data.description,
        priceInCents: Math.round(Number(data.price) * 100),
        quantity: Number(data.quantity),
        salesStartDate: data.salesStartDate,
        salesEndDate: data.salesEndDate,
      },
      {
        onSuccess: () => {
          onSuccess();
        },
      }
    );
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      <Input
        label="Ticket Name"
        placeholder="e.g., General Admission"
        error={errors.name?.message}
        {...register('name')}
      />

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

      <div className="grid grid-cols-2 gap-4">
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
      </div>

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Sales Start"
          type="datetime-local"
          error={errors.salesStartDate?.message}
          {...register('salesStartDate')}
        />

        <Input
          label="Sales End"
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
          Create Ticket Type
        </Button>
      </div>
    </form>
  );
}
