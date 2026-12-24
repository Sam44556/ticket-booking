import { describe, expect, it } from 'vitest';
import { formatCurrency, formatDate, formatDateTime } from './format';

describe('format utilities', () => {
  it('formats stored cents as Ethiopian Birr', () => {
    expect(formatCurrency(12550)).toBe('125.50 ETB');
  });

  it('formats ISO dates and date-times', () => {
    expect(formatDate('2026-12-20T18:30:00Z')).not.toBe('');
    expect(formatDateTime('2026-12-20T18:30:00Z')).not.toBe('');
  });
});
