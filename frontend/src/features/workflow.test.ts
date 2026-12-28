import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../lib/axios', () => ({
  default: {
    post: vi.fn(),
  },
}));

import api from '../lib/axios';
import { posApi } from './pos/api';
import { checkinApi } from './checkin/api';
import { payoutsApi } from './payouts/api';

const mockedApi = vi.mocked(api);

describe('frontend ticket workflows', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('submits a POS cash sale without calculating the total in the frontend', async () => {
    mockedApi.post.mockResolvedValue({
      data: { id: 'sale-1', totalAmountInCents: 3000, paymentMethod: 'cash' },
    });

    const result = await posApi.createSale({
      eventId: 'event-1',
      items: [{ ticketTypeId: 'ticket-1', quantity: 2 }],
      paymentMethod: 'cash',
    });

    expect(mockedApi.post).toHaveBeenCalledWith('/pos/sales', {
      eventId: 'event-1',
      items: [{ ticketTypeId: 'ticket-1', quantity: 2 }],
      paymentMethod: 'cash',
    });
    expect(result.paymentMethod).toBe('cash');
  });

  it('submits a manual ticket identifier for validation', async () => {
    mockedApi.post.mockResolvedValue({
      data: { id: 'checkin-1', ticketId: 'ticket-1', status: 'checked_in' },
    });

    await checkinApi.scanTicket({
      ticketIdentifier: 'secure-ticket-code',
      eventId: 'event-1',
    });

    expect(mockedApi.post).toHaveBeenCalledWith('/check-ins/scan', {
      qr_code: 'secure-ticket-code',
    });
  });

  it('submits a payout request and exposes API rejection', async () => {
    mockedApi.post.mockRejectedValueOnce(new Error('Insufficient available balance'));

    await expect(
      payoutsApi.requestPayout({
        amountInCents: 50000,
        method: 'bank_transfer',
        destinationDetails: { account: '1000123456' },
      })
    ).rejects.toThrow('Insufficient available balance');
  });
});
