import axios from 'axios';
import { describe, expect, it } from 'vitest';
import { getApiErrorMessage } from './axios';

describe('getApiErrorMessage', () => {
  it('returns a backend error message for Axios responses', () => {
    const error = new axios.AxiosError(
      'Request failed',
      'ERR_BAD_REQUEST',
      undefined,
      undefined,
      { data: { error: 'Not enough tickets' }, status: 400 } as never
    );

    expect(getApiErrorMessage(error, 'Booking failed')).toBe('Not enough tickets');
  });

  it('falls back for non-Axios errors', () => {
    expect(getApiErrorMessage(new Error('network'), 'Request failed')).toBe('Request failed');
  });
});
