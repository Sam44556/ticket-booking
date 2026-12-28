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

  it('extracts the message from the backend structured error envelope', () => {
    const error = new axios.AxiosError(
      'Request failed',
      'ERR_BAD_REQUEST',
      undefined,
      undefined,
      {
        data: {
          success: false,
          error: { code: 'FORBIDDEN', message: 'Organizer approval is required.' },
        },
        status: 403,
      } as never
    );

    expect(getApiErrorMessage(error, 'Could not load your events.')).toBe(
      'Organizer approval is required.'
    );
  });

  it('falls back for non-Axios errors', () => {
    expect(getApiErrorMessage(new Error('network'), 'Request failed')).toBe('Request failed');
  });

  it('reports timeouts and unreachable servers clearly', () => {
    const timeoutError = new axios.AxiosError('timeout of 30000ms exceeded', 'ECONNABORTED');
    expect(getApiErrorMessage(timeoutError, 'Request failed')).toBe(
      'Request timed out. Please check your connection and try again.'
    );

    const networkError = new axios.AxiosError('Network Error', 'ERR_NETWORK');
    expect(getApiErrorMessage(networkError, 'Request failed')).toBe(
      'Unable to reach the server. Please make sure the backend API is running.'
    );
  });

  it('surfaces validation details when present', () => {
    const error = new axios.AxiosError(
      'Request failed',
      'ERR_BAD_REQUEST',
      undefined,
      undefined,
      {
        data: {
          success: false,
          error: {
            code: 'VALIDATION_ERROR',
            message: 'The submitted data is invalid.',
            details: 'A valid JPEG, PNG, or WebP verification photo (max 2 MB) is required',
          },
        },
        status: 400,
      } as never
    );

    expect(getApiErrorMessage(error, 'Request failed')).toBe(
      'A valid JPEG, PNG, or WebP verification photo (max 2 MB) is required'
    );
  });

  it('reports plain 404 route errors instead of hiding them behind the fallback', () => {
    const notFoundError = new axios.AxiosError(
      'Request failed',
      'ERR_BAD_REQUEST',
      undefined,
      undefined,
      { data: '404 page not found', status: 404 } as never
    );

    expect(getApiErrorMessage(notFoundError, 'Could not load your events.')).toContain('404');
  });
});
