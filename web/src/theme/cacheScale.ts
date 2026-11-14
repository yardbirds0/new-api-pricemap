/**
 * Cache-rate colour scale: yellow at 0% -> green at 100%, interpolated in OKLCH via CSS.
 */

export interface CacheScaleMix {
  from: string;
  to: string;
  fromShare: string;
}

export const MAX_CACHE_RATE = 99.9;

const YELLOW = 'var(--cache-rate-yellow)';
const GREEN = 'var(--cache-rate-green)';

export function cacheScaleMix(rate: number): CacheScaleMix {
  const clamped = Number.isNaN(rate) ? 0 : Math.min(100, Math.max(0, rate));
  return { from: YELLOW, to: GREEN, fromShare: share(1 - clamped / 100) };
}

function share(weight: number): string {
  return `${Number((weight * 100).toFixed(2))}%`;
}

export function cacheRateTenths(rate: number | null | undefined): number | undefined {
  if (rate === null || rate === undefined) return undefined;
  if (!Number.isFinite(rate)) return 0;
  return Math.round(Math.min(MAX_CACHE_RATE, Math.max(0, rate)) * 10);
}

export function formatCacheRate(rate: number | null | undefined): string {
  const tenths = cacheRateTenths(rate);
  if (tenths === undefined) return '—';
  return tenths === 0 ? '0%' : `${(tenths / 10).toFixed(1)}%`;
}
