import { format, parseISO } from 'date-fns';

export function formatCurrency(amountInCents: number): string {
  return `${(amountInCents / 100).toFixed(2)} ETB`;
}

export function formatDate(date: string): string {
  return format(parseISO(date), 'MMM dd, yyyy');
}

export function formatDateTime(date: string): string {
  return format(parseISO(date), 'MMM dd, yyyy HH:mm');
}

export function formatTime(date: string): string {
  return format(parseISO(date), 'HH:mm');
}
