import dayjs from 'dayjs';

export function formatTime(iso?: string | null): string {
  if (!iso) return '—';
  const parsed = dayjs(iso);
  if (!parsed.isValid()) return iso;
  return parsed.format('YYYY-MM-DD HH:mm:ss');
}

export function formatShortTime(iso?: string | null): string {
  if (!iso) return '—';
  const parsed = dayjs(iso);
  if (!parsed.isValid()) return iso;
  return parsed.format('MM-DD HH:mm');
}

export function formatDecimalPrice(amount?: string | null, currency?: string): string {
  if (amount === undefined || amount === null || amount === '') return '—';
  const sym = currency?.toUpperCase() === 'CNY' || currency === 'RMB' ? '¥' : '$';
  return `${sym}${amount}`;
}
