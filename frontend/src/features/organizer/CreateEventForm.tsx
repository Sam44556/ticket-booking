import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useCreateEvent, useUpdateEvent } from '../events/hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { getApiErrorMessage } from '../../lib/axios';
import type { Event } from '../../types/api';

const eventSchema = z.object({
  name: z.string().min(3, 'Name must be at least 3 characters'),
  description: z.string().min(10, 'Description must be at least 10 characters'),
  venue: z.string().min(2, 'Venue is required'),
  venueAddress: z.string().min(2, 'Please enter a city or address'),
  category: z.string().min(2, 'Choose an event category'),
  startDate: z.string().min(1, 'Choose a start date and time'),
  endDate: z.string().min(1, 'Choose an end date and time'),
  imageUrl: z.string().url('Enter a valid image URL').optional().or(z.literal('')),
});

type EventFormData = z.infer<typeof eventSchema>;

interface CreateEventFormProps {
  event?: Event;
  onSuccess: () => void;
}

function toDateTimeLocal(value?: string): string {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  const offset = date.getTimezoneOffset() * 60000;
  return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}

export function CreateEventForm({ event, onSuccess }: CreateEventFormProps) {
  const { mutate: createEvent, isPending: isCreating, error: createError } = useCreateEvent();
  const { mutate: updateEvent, isPending: isUpdating, error: updateError } = useUpdateEvent(event?.id ?? '');
  const isEditing = !!event;
  const isPending = isCreating || isUpdating;
  const activeError = isEditing ? updateError : createError;

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<EventFormData>({
    resolver: zodResolver(eventSchema),
    defaultValues: event
      ? {
          name: event.name,
          description: event.description,
          venue: event.venue,
          venueAddress: event.venueAddress ?? '',
          category: event.category ?? '',
          startDate: toDateTimeLocal(event.startDate),
          endDate: toDateTimeLocal(event.endDate),
          imageUrl: event.imageUrl ?? '',
        }
      : undefined,
  });

  const onSubmit = (data: EventFormData) => {
    const payload = {
      ...data,
      imageUrl: data.imageUrl || undefined,
    };

    if (isEditing) {
      updateEvent(payload, { onSuccess });
      return;
    }

    createEvent(payload, { onSuccess });
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="event-form space-y-4">
      {activeError && (
        <ErrorMessage
          message={getApiErrorMessage(activeError, `Could not ${isEditing ? 'update' : 'create'} event.`)}
        />
      )}
      <Input
        label="Event Name"
        placeholder="Summer Music Festival"
        error={errors.name?.message}
        {...register('name')}
      />

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-1">
          Description
        </label>
        <textarea
          className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          rows={4}
          placeholder="Describe your event..."
          {...register('description')}
        />
        {errors.description && (
          <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
        )}
      </div>

      <Input
        label="Venue"
        placeholder="City Convention Center"
        error={errors.venue?.message}
        {...register('venue')}
      />

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="City or address"
          placeholder="Addis Ababa, Ethiopia"
          error={errors.venueAddress?.message}
          {...register('venueAddress')}
        />
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1" htmlFor="event-category">Category</label>
          <select id="event-category" className="form-control" {...register('category')}>
            <option value="">Select a category</option>
            <option value="concert">Music</option>
            <option value="conference">Business &amp; technology</option>
            <option value="workshop">Workshop</option>
            <option value="sports">Sports</option>
            <option value="other">Arts, culture &amp; more</option>
          </select>
          {errors.category && <p className="mt-1 text-sm text-red-600">{errors.category.message}</p>}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="Start Date"
          type="datetime-local"
          error={errors.startDate?.message}
          {...register('startDate')}
        />

        <Input
          label="End Date"
          type="datetime-local"
          error={errors.endDate?.message}
          {...register('endDate')}
        />
      </div>

      <Input
        label="Image URL (Optional)"
        type="url"
        placeholder="https://example.com/image.jpg"
        error={errors.imageUrl?.message}
        {...register('imageUrl')}
      />

      <div className="flex justify-end space-x-2">
        <Button type="submit" isLoading={isPending}>
          {isEditing ? 'Save Changes' : 'Create Event'}
        </Button>
      </div>
    </form>
  );
}
