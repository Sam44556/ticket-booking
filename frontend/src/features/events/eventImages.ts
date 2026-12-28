export const DEFAULT_EVENT_IMAGES = [
  'https://images.unsplash.com/photo-1506157786151-b8491531f063?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1459749411175-04bf5292ceea?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1470229722913-7c0e2dbbafd3?auto=format&fit=crop&w=900&q=85',
  'https://images.unsplash.com/photo-1501386761578-eac5c94b800a?auto=format&fit=crop&w=900&q=85',
] as const;

export function getEventImage(imageUrl?: string, index = 0): string {
  return imageUrl || DEFAULT_EVENT_IMAGES[index % DEFAULT_EVENT_IMAGES.length];
}
