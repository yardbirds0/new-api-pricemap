/**
 * Reasoning-effort colour scale: cool sequential sweep (teal -> blue -> violet -> magenta -> pink).
 */

export const EFFORT_LEVELS = ['none', 'minimal', 'low', 'medium', 'high', 'xhigh', 'max'] as const;

export type EffortLevel = (typeof EFFORT_LEVELS)[number];

export const EFFORT_STEPS = EFFORT_LEVELS.length - 1;

export function displayEffortName(effort: string | undefined | null): string {
  const trimmed = (effort ?? '').trim();
  const lower = trimmed.toLowerCase();
  if (lower === 'none') return 'Off';
  if (lower === 'xhigh') return 'xHigh';
  if (!trimmed) return '';
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
}

export function effortStep(effort: string | undefined | null): number | null {
  const index = EFFORT_LEVELS.indexOf((effort ?? '').trim().toLowerCase() as EffortLevel);
  return index < 0 ? null : index;
}

export function effortColor(step: number | null): string | null {
  return step !== null && step >= 1 && step <= EFFORT_STEPS ? `var(--effort-${step})` : null;
}
