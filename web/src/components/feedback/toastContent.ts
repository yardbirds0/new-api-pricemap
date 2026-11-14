import type React from 'react';
import { trStatic } from '../../i18n';

export type ToastTone = 'success' | 'info' | 'warning' | 'error';

export interface ToastItem {
  name: string;
  reason?: string;
  group?: string;
  isGroupSummarised?: boolean;
}

export interface ToastOptions {
  detail?: React.ReactNode;
  error?: unknown;
  items?: ToastItem[];
  actions?: React.ReactNode;
  key?: string;
  isPersistent?: boolean;
  durationSeconds?: number;
  testId?: string;
}

export const TOAST_DURATION_SECONDS: Record<ToastTone, number> = {
  success: 2,
  info: 3,
  warning: 4,
  error: 5,
};

export function describeError(err: unknown): string {
  if (!err) return trStatic('未知错误', 'Unknown error');
  if (err instanceof Error) return err.message;
  if (typeof err === 'string') return err;
  try {
    return JSON.stringify(err);
  } catch {
    return String(err);
  }
}

export function readableReason(reason: string): string {
  const match = /^(.*?HTTP \d{3})[:\s]*(\{[\s\S]*\})\s*$/.exec(reason.trim());
  if (!match) return reason;
  try {
    const body = JSON.parse(match[2]) as Record<string, unknown>;
    const nested = body.error && typeof body.error === 'object' ? (body.error as Record<string, unknown>).message : undefined;
    const sentence = [body.message, nested, body.error].find((value) => typeof value === 'string' && value.trim());
    return typeof sentence === 'string' ? `${match[1]} · ${sentence}` : match[1];
  } catch {
    return reason;
  }
}

export interface ToastItemGroup {
  group?: string;
  isSummarised: boolean;
  items: ToastItem[];
}

export function summariseToastItems(items: ToastItem[]): Array<{ reason?: string; names: string[] }> {
  const byReason: Array<{ reason?: string; names: string[] }> = [];
  for (const item of items) {
    const existing = byReason.find((entry) => entry.reason === item.reason);
    if (existing) existing.names.push(item.name);
    else byReason.push({ reason: item.reason, names: [item.name] });
  }
  return byReason;
}

export function groupToastItems(items: ToastItem[]): ToastItemGroup[] {
  const groups: ToastItemGroup[] = [];
  for (const item of items) {
    const existing = groups.find((entry) => entry.group === item.group);
    if (existing) existing.items.push(item);
    else groups.push({ group: item.group, isSummarised: Boolean(item.isGroupSummarised), items: [item] });
  }
  return groups;
}

export const TOAST_ACTION_DURATION_SECONDS = 6;
const TOAST_DETAIL_DURATION_SECONDS = 3;

export function toastDurationSeconds(tone: ToastTone, options: ToastOptions | undefined): number | false {
  if (options?.isPersistent || (options?.items?.length ?? 0) > 0) return false;
  if (options?.durationSeconds !== undefined) return options.durationSeconds;
  const hasDetail = Boolean(options?.detail) || options?.error !== undefined;
  return Math.max(
    TOAST_DURATION_SECONDS[tone],
    hasDetail ? TOAST_DETAIL_DURATION_SECONDS : 0,
    options?.actions ? TOAST_ACTION_DURATION_SECONDS : 0,
  );
}
