import api from '../../lib/axios';
import type { CheckIn, Event, ScanTicketRequest } from '../../types/api';

type BackendEvent = Omit<Event, 'name' | 'venue' | 'startDate' | 'endDate'> & {
  title: string;
  venueName: string;
  venueAddress?: string;
  startsAt: string;
  endsAt: string;
  eventImage?: string;
};

type BackendCheckIn = CheckIn & { checkedInAt?: string };

function mapScannerEvent(event: BackendEvent): Event {
  return {
    ...event,
    name: event.title,
    venue: event.venueName,
    venueAddress: event.venueAddress,
    startDate: event.startsAt,
    endDate: event.endsAt,
    imageUrl: event.eventImage,
  };
}

export const checkinApi = {
  getAssignedEvents: async (): Promise<Event[]> => {
    const response = await api.get<BackendEvent[]>('/scanner/events');
    const events = Array.isArray(response.data) ? response.data : [];
    return events.map(mapScannerEvent);
  },

  scanTicket: async (data: ScanTicketRequest): Promise<CheckIn> => {
    const response = await api.post<BackendCheckIn>('/check-ins/scan', {
      qr_code: data.ticketIdentifier,
    });
    return {
      ...response.data,
      scannedAt: response.data.checkedInAt ?? response.data.scannedAt,
      status: 'checked_in',
    };
  },

  getMyCheckIns: async (eventId?: string): Promise<CheckIn[]> => {
    const response = await api.get<BackendCheckIn[]>('/check-ins', {
      params: eventId ? { event_id: eventId } : undefined,
    });
    const list = Array.isArray(response.data) ? response.data : [];
    return list.map((checkIn) => ({
      ...checkIn,
      scannedAt: checkIn.checkedInAt ?? checkIn.scannedAt,
      status: 'checked_in',
    }));
  },
};
