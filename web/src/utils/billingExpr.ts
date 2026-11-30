import type { CalendarData, PriceData, SiteModelPricingEntry } from '../types/api';
import {
  formatCleanRate,
  normalizeSitePricingEntry,
  parseDecimal,
  siteEntryToUsdRates,
  usdRatesToNewApiRatios,
} from './decimalPricing';

export type DayFilterMode = 'everyday' | 'workdays' | 'weekends' | 'weekdays' | 'month_day';

export interface TimeWindow {
  start: string; // HH:mm, e.g. "09:00"
  end: string; // HH:mm, e.g. "18:00" or "24:00" or across-midnight "08:00"
}

export interface TimeConditionSpec {
  timezone: string;
  dayMode: DayFilterMode;
  weekdays: number[]; // 0 = Sun, 1 = Mon .. 6 = Sat
  monthStart?: number; // 1..12
  monthEnd?: number; // 1..12
  dayStart?: number; // 1..31
  dayEnd?: number; // 1..31
  windows: TimeWindow[];
  /** Preserves original condition expression when unmodified or containing non-time predicates (e.g. len <= 128000). */
  rawCondition?: string;
  /** True if rawCondition includes non-time predicates like len / header / param. */
  isCustomPredicate?: boolean;
  /** True when statutory holidays from calendarId should be excluded from this peak period. */
  excludeHolidays?: boolean;
  /** Local calendar resource ID (e.g. "cn-public-holidays") used when excludeHolidays is enabled. */
  calendarId?: string;
  /** Set true once user edits time settings in UI so compiler regenerates condition from structured fields. */
  dirty?: boolean;
}

export interface BillingTierRow {
  id: string;
  tierName: string;
  isFallback: boolean;
  schedule: TimeConditionSpec;
  inputUsd: string;
  outputUsd: string;
  cacheReadUsd: string;
  cacheWriteUsd: string;
  fixedPriceUsd?: string;
  extraTerms?: Array<{ variable: string; amountUsd: string }>;
}

function isEnLocale(locale?: 'zh' | 'en'): boolean {
  if (locale) return locale === 'en';
  try {
    return typeof window !== 'undefined' && window.localStorage?.getItem('pricemap_locale') === 'en';
  } catch {
    return false;
  }
}

export const SUPPORTED_TIMEZONES: Array<{
  value: string;
  label: string;
  enLabel: string;
  short: string;
  enShort: string;
}> = [
  { value: 'Asia/Shanghai', label: '北京时间 (UTC+8 Asia/Shanghai)', enLabel: 'Beijing (UTC+8 Asia/Shanghai)', short: 'UTC+8', enShort: 'UTC+8' },
  { value: 'UTC', label: '协调世界时 (UTC)', enLabel: 'Coordinated Universal Time (UTC)', short: 'UTC', enShort: 'UTC' },
  { value: 'America/New_York', label: '美东时间 (America/New_York)', enLabel: 'US Eastern (America/New_York)', short: '美东', enShort: 'ET' },
  { value: 'America/Los_Angeles', label: '美西时间 (America/Los_Angeles)', enLabel: 'US Pacific (America/Los_Angeles)', short: '美西', enShort: 'PT' },
  { value: 'Europe/London', label: '伦敦时间 (Europe/London)', enLabel: 'London (Europe/London)', short: '伦敦', enShort: 'London' },
  { value: 'Europe/Berlin', label: '柏林时间 (Europe/Berlin)', enLabel: 'Berlin (Europe/Berlin)', short: '柏林', enShort: 'Berlin' },
  { value: 'Asia/Tokyo', label: '东京时间 (UTC+9 Asia/Tokyo)', enLabel: 'Tokyo (UTC+9 Asia/Tokyo)', short: '东京', enShort: 'JST' },
  { value: 'Asia/Singapore', label: '新加坡 (UTC+8 Asia/Singapore)', enLabel: 'Singapore (UTC+8 Asia/Singapore)', short: '新加坡', enShort: 'SGT' },
];

export const WEEKDAY_OPTIONS: Array<{
  value: number;
  label: string;
  enLabel: string;
  short: string;
  enShort: string;
}> = [
  { value: 1, label: '周一', enLabel: 'Mon', short: '一', enShort: 'Mon' },
  { value: 2, label: '周二', enLabel: 'Tue', short: '二', enShort: 'Tue' },
  { value: 3, label: '周三', enLabel: 'Wed', short: '三', enShort: 'Wed' },
  { value: 4, label: '周四', enLabel: 'Thu', short: '四', enShort: 'Thu' },
  { value: 5, label: '周五', enLabel: 'Fri', short: '五', enShort: 'Fri' },
  { value: 6, label: '周六', enLabel: 'Sat', short: '六', enShort: 'Sat' },
  { value: 0, label: '周日', enLabel: 'Sun', short: '日', enShort: 'Sun' },
];

let tierSeq = 1;
export function nextTierId(prefix = 'tier'): string {
  tierSeq += 1;
  return `${prefix}_${tierSeq}`;
}

export function createDefaultSchedule(overrides?: Partial<TimeConditionSpec>): TimeConditionSpec {
  return {
    timezone: 'Asia/Shanghai',
    dayMode: 'everyday',
    weekdays: [1, 2, 3, 4, 5],
    windows: [{ start: '09:00', end: '18:00' }],
    ...overrides,
  };
}

export function createAllDayTier(rates?: {
  inputUsd?: string;
  outputUsd?: string;
  cacheReadUsd?: string;
  cacheWriteUsd?: string;
}): BillingTierRow {
  return {
    id: nextTierId('base'),
    tierName: 'base',
    isFallback: true,
    schedule: createDefaultSchedule({ windows: [] }),
    inputUsd: rates?.inputUsd ?? '',
    outputUsd: rates?.outputUsd ?? '',
    cacheReadUsd: rates?.cacheReadUsd ?? '',
    cacheWriteUsd: rates?.cacheWriteUsd ?? '',
  };
}

function pad2(n: number): string {
  return String(Math.max(0, Math.trunc(n))).padStart(2, '0');
}

function minutesToHHMM(totalMin: number): string {
  if (totalMin >= 1440) return '24:00';
  const clamped = Math.max(0, totalMin);
  const h = Math.floor(clamped / 60);
  const m = clamped % 60;
  return `${pad2(h)}:${pad2(m)}`;
}

function parseHHMMToMinutes(hhmm: string): number | null {
  const m = hhmm.trim().match(/^(\d{1,2}):(\d{2})$/);
  if (!m) return null;
  const h = Number(m[1]);
  const min = Number(m[2]);
  if (h === 24 && min === 0) return 1440;
  if (h < 0 || h > 23 || min < 0 || min > 59) return null;
  return h * 60 + min;
}

function stripOuterParens(input: string): string {
  let s = input.trim();
  while (s.startsWith('(') && s.endsWith(')')) {
    let depth = 0;
    let quote = '';
    let wrapsEntire = true;
    for (let i = 0; i < s.length; i++) {
      const ch = s[i];
      if (quote) {
        if (ch === '\\') {
          i++;
          continue;
        }
        if (ch === quote) quote = '';
        continue;
      }
      if (ch === '"' || ch === "'") {
        quote = ch;
        continue;
      }
      if (ch === '(') depth++;
      else if (ch === ')') {
        depth--;
        if (depth === 0 && i < s.length - 1) {
          wrapsEntire = false;
          break;
        }
      }
    }
    if (!wrapsEntire || depth !== 0) break;
    s = s.slice(1, -1).trim();
  }
  return s;
}

function splitTopLevelOperator(input: string, op: string): string[] {
  const s = input.trim();
  const out: string[] = [];
  let start = 0;
  let depth = 0;
  let quote = '';
  for (let i = 0; i < s.length; i++) {
    const ch = s[i];
    if (quote) {
      if (ch === '\\') {
        i++;
        continue;
      }
      if (ch === quote) quote = '';
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      continue;
    }
    if (ch === '(' || ch === '[' || ch === '{') depth++;
    else if (ch === ')' || ch === ']' || ch === '}') depth--;
    else if (depth === 0 && s.startsWith(op, i)) {
      // Avoid confusing single '|' or '&' or '<=' etc.
      out.push(s.slice(start, i).trim());
      start = i + op.length;
      i += op.length - 1;
    }
  }
  out.push(s.slice(start).trim());
  return out.filter(Boolean);
}

function splitTopLevelTernary(input: string): {
  cond: string;
  whenTrue: string;
  whenFalse: string;
} | null {
  const s = stripOuterParens(input);
  let depth = 0;
  let quote = '';
  let qIdx = -1;
  let ternaryDepth = 0;

  for (let i = 0; i < s.length; i++) {
    const ch = s[i];
    if (quote) {
      if (ch === '\\') {
        i++;
        continue;
      }
      if (ch === quote) quote = '';
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      continue;
    }
    if (ch === '(' || ch === '[' || ch === '{') depth++;
    else if (ch === ')' || ch === ']' || ch === '}') depth--;
    else if (depth === 0) {
      if (ch === '?') {
        if (qIdx === -1) {
          qIdx = i;
        } else {
          ternaryDepth++;
        }
      } else if (ch === ':' && qIdx !== -1) {
        if (ternaryDepth === 0) {
          return {
            cond: s.slice(0, qIdx).trim(),
            whenTrue: s.slice(qIdx + 1, i).trim(),
            whenFalse: s.slice(i + 1).trim(),
          };
        }
        ternaryDepth--;
      }
    }
  }
  return null;
}

function parseCostExpression(costExpr: string): {
  inputUsd: string;
  outputUsd: string;
  cacheReadUsd: string;
  cacheWriteUsd: string;
  fixedPriceUsd?: string;
  extraTerms?: Array<{ variable: string; amountUsd: string }>;
} | null {
  const clean = stripOuterParens(costExpr);
  const fixedMatch = clean.match(/^fixed\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)$/i);
  if (fixedMatch) {
    return {
      inputUsd: '',
      outputUsd: '',
      cacheReadUsd: '',
      cacheWriteUsd: '',
      fixedPriceUsd: formatCleanRate(fixedMatch[1], 6),
    };
  }

  const terms = splitTopLevelOperator(clean, '+');
  if (terms.length === 0) return null;

  let inputUsd = '';
  let outputUsd = '';
  let cacheReadUsd = '';
  let cacheWriteUsd = '';
  const extraTerms: Array<{ variable: string; amountUsd: string }> = [];

  for (const rawTerm of terms) {
    const t = stripOuterParens(rawTerm);
    const m1 = t.match(/^([a-zA-Z_][a-zA-Z0-9_]*)\s*\*\s*([0-9]+(?:\.[0-9]+)?)$/);
    const m2 = !m1 ? t.match(/^([0-9]+(?:\.[0-9]+)?)\s*\*\s*([a-zA-Z_][a-zA-Z0-9_]*)$/) : null;
    const mBare = !m1 && !m2 ? t.match(/^([a-zA-Z_][a-zA-Z0-9_]*)$/) : null;

    let varName = '';
    let coeff = '';
    if (m1) {
      varName = m1[1];
      coeff = formatCleanRate(m1[2], 8);
    } else if (m2) {
      varName = m2[2];
      coeff = formatCleanRate(m2[1], 8);
    } else if (mBare) {
      varName = mBare[1];
      coeff = '1';
    } else {
      return null;
    }

    if (varName === 'p') inputUsd = coeff;
    else if (varName === 'c') outputUsd = coeff;
    else if (varName === 'cr') cacheReadUsd = coeff;
    else if (varName === 'cc') cacheWriteUsd = coeff;
    else extraTerms.push({ variable: varName, amountUsd: coeff });
  }

  return {
    inputUsd,
    outputUsd,
    cacheReadUsd,
    cacheWriteUsd,
    ...(extraTerms.length > 0 ? { extraTerms } : {}),
  };
}

function parseTierLeaf(expr: string): {
  tierName: string;
  rates: NonNullable<ReturnType<typeof parseCostExpression>>;
} | null {
  const s = stripOuterParens(expr);
  const m = s.match(/^tier\(\s*(?:"([^"]+)"|'([^']+)')\s*,\s*([\s\S]+)\)$/);
  if (!m) return null;
  const tierName = (m[1] || m[2] || 'base').trim();
  const rates = parseCostExpression(m[3]);
  if (!rates) return null;
  return { tierName, rates };
}

function parseSingleTimeWindowClause(clause: string): {
  timezone: string;
  window: TimeWindow;
} | null {
  const s = stripOuterParens(clause);

  // Minute arithmetic form: (hour("tz") * 60 + minute("tz")) >= M1 &&/|| (hour("tz") * 60 + minute("tz")) < M2
  const minRange = s.match(
    /^\(?hour\("([^"]+)"\)\s*\*\s*60\s*\+\s*minute\("\1"\)\)?\s*>=\s*(\d+)\s*(&&|\|\|)\s*\(?hour\("\1"\)\s*\*\s*60\s*\+\s*minute\("\1"\)\)?\s*(<|<=)\s*(\d+)$/,
  );
  if (minRange) {
    const tz = minRange[1];
    const startMin = Number(minRange[2]);
    const op = minRange[4];
    const endMin = Number(minRange[5]) + (op === '<=' ? 1 : 0);
    return {
      timezone: tz,
      window: { start: minutesToHHMM(startMin), end: minutesToHHMM(endMin) },
    };
  }

  // Hour range form: hour("tz") >= H1 &&/|| hour("tz") < H2 (or <= H2)
  const hrRange = s.match(
    /^hour\("([^"]+)"\)\s*(>=|>)\s*(\d+)\s*(&&|\|\|)\s*hour\("\1"\)\s*(<|<=)\s*(\d+)$/,
  );
  if (hrRange) {
    const tz = hrRange[1];
    const startH = Number(hrRange[3]) + (hrRange[2] === '>' ? 1 : 0);
    const endH = Number(hrRange[6]) + (hrRange[5] === '<=' ? 1 : 0);
    return {
      timezone: tz,
      window: { start: `${pad2(startH)}:00`, end: endH >= 24 ? '24:00' : `${pad2(endH)}:00` },
    };
  }

  // Single-sided hour: hour("tz") >= H1 (until 24:00) or hour("tz") < H2 (from 00:00)
  const hrSingle = s.match(/^hour\("([^"]+)"\)\s*(>=|>|<|<=|==)\s*(\d+)$/);
  if (hrSingle) {
    const tz = hrSingle[1];
    const op = hrSingle[2];
    const val = Number(hrSingle[3]);
    if (op === '>=' || op === '>') {
      const st = val + (op === '>' ? 1 : 0);
      return { timezone: tz, window: { start: `${pad2(st)}:00`, end: '24:00' } };
    }
    if (op === '<' || op === '<=') {
      const ed = val + (op === '<=' ? 1 : 0);
      return { timezone: tz, window: { start: '00:00', end: ed >= 24 ? '24:00' : `${pad2(ed)}:00` } };
    }
    if (op === '==') {
      return {
        timezone: tz,
        window: { start: `${pad2(val)}:00`, end: val + 1 >= 24 ? '24:00' : `${pad2(val + 1)}:00` },
      };
    }
  }

  return null;
}

export function parseConditionToSchedule(rawCond: string): TimeConditionSpec {
  const trimmed = rawCond.trim();
  const base: TimeConditionSpec = {
    timezone: 'Asia/Shanghai',
    dayMode: 'everyday',
    weekdays: [1, 2, 3, 4, 5],
    windows: [],
    rawCondition: trimmed,
    dirty: false,
  };
  if (!trimmed) return base;

  const unwrapped = stripOuterParens(trimmed);

  // Check if entire condition is a union of time windows: (win1 || win2)
  const tryParseWindowUnion = (expr: string): { tz: string; windows: TimeWindow[] } | null => {
    const single = parseSingleTimeWindowClause(expr);
    if (single) return { tz: single.timezone, windows: [single.window] };
    const orParts = splitTopLevelOperator(stripOuterParens(expr), '||');
    if (orParts.length < 2) return null;
    const wins: TimeWindow[] = [];
    let tz = '';
    for (const p of orParts) {
      const parsed = parseSingleTimeWindowClause(p);
      if (!parsed) return null;
      tz = tz || parsed.timezone;
      wins.push(parsed.window);
    }
    return { tz, windows: wins };
  };

  const andClauses = splitTopLevelOperator(unwrapped, '&&');
  let timezone = '';
  let dayMode: DayFilterMode = 'everyday';
  let weekdays: number[] = [1, 2, 3, 4, 5];
  let monthStart: number | undefined;
  let monthEnd: number | undefined;
  let dayStart: number | undefined;
  let dayEnd: number | undefined;
  const windows: TimeWindow[] = [];

  for (let i = 0; i < andClauses.length; i++) {
    const c = stripOuterParens(andClauses[i]);
    const next = i + 1 < andClauses.length ? stripOuterParens(andClauses[i + 1]) : '';

    // Pair of weekday >= A && weekday <= B (or < B)
    if (next) {
      const pairStr = `${c} && ${next}`;
      const wdRange = pairStr.match(
        /^weekday\("([^"]+)"\)\s*>=\s*(\d+)\s*&&\s*weekday\("\1"\)\s*(<=|<)\s*(\d+)$/,
      );
      if (wdRange) {
        timezone = timezone || wdRange[1];
        const sDay = Number(wdRange[2]);
        const eDay = Number(wdRange[4]) - (wdRange[3] === '<' ? 1 : 0);
        if (sDay === 1 && eDay === 5) {
          dayMode = 'workdays';
          weekdays = [1, 2, 3, 4, 5];
        } else {
          dayMode = 'weekdays';
          weekdays = [];
          for (let d = sDay; d <= eDay; d++) weekdays.push(d);
        }
        i++;
        continue;
      }

      // Pair of hour("tz") >= H1 && hour("tz") < H2 at top-level &&
      const hrPair = parseSingleTimeWindowClause(pairStr);
      if (hrPair) {
        timezone = timezone || hrPair.timezone;
        windows.push(hrPair.window);
        i++;
        continue;
      }

      // Pair of month("tz") >= M1 && month("tz") <= M2
      const moRange = pairStr.match(
        /^month\("([^"]+)"\)\s*>=\s*(\d+)\s*&&\s*month\("\1"\)\s*(<=|<)\s*(\d+)$/,
      );
      if (moRange) {
        timezone = timezone || moRange[1];
        dayMode = 'month_day';
        monthStart = Number(moRange[2]);
        monthEnd = Number(moRange[4]) - (moRange[3] === '<' ? 1 : 0);
        i++;
        continue;
      }

      // Pair of day("tz") >= D1 && day("tz") <= D2
      const dyRange = pairStr.match(
        /^day\("([^"]+)"\)\s*>=\s*(\d+)\s*&&\s*day\("\1"\)\s*(<=|<)\s*(\d+)$/,
      );
      if (dyRange) {
        timezone = timezone || dyRange[1];
        dayMode = 'month_day';
        dayStart = Number(dyRange[2]);
        dayEnd = Number(dyRange[4]) - (dyRange[3] === '<' ? 1 : 0);
        i++;
        continue;
      }
    }

    // Weekday equality or OR union: weekday("tz") == 0 || weekday("tz") == 6
    const wdOrParts = splitTopLevelOperator(c, '||');
    const wdMatches = wdOrParts.map((p) =>
      stripOuterParens(p).match(/^weekday\("([^"]+)"\)\s*==\s*(\d+)$/),
    );
    if (wdMatches.every(Boolean) && wdMatches.length > 0) {
      timezone = timezone || wdMatches[0]![1];
      const days = wdMatches.map((m) => Number(m![2]));
      const sorted = [...new Set(days)].sort((a, b) => a - b);
      if (sorted.length === 2 && sorted[0] === 0 && sorted[1] === 6) {
        dayMode = 'weekends';
        weekdays = [0, 6];
      } else {
        dayMode = 'weekdays';
        weekdays = sorted;
      }
      continue;
    }

    // Time window or union of time windows
    const winUnion = tryParseWindowUnion(c);
    if (winUnion) {
      timezone = timezone || winUnion.tz;
      windows.push(...winUnion.windows);
      continue;
    }

    // Unrecognized / non-time predicate (e.g. len <= 128000, header, param)
    return {
      ...base,
      timezone: timezone || 'Asia/Shanghai',
      isCustomPredicate: true,
    };
  }

  return {
    timezone: timezone || 'Asia/Shanghai',
    dayMode,
    weekdays,
    monthStart,
    monthEnd,
    dayStart,
    dayEnd,
    windows,
    rawCondition: trimmed,
    isCustomPredicate: false,
    dirty: false,
  };
}

export function parseBillingExpr(rawExpr: string): {
  ok: boolean;
  tiers: BillingTierRow[];
  requestRuleExpr?: string;
  rawExpr: string;
} {
  const trimmed = (rawExpr || '').trim();
  if (!trimmed) {
    return { ok: false, tiers: [], rawExpr: '' };
  }

  // Separate optional request-rule multiplier suffix: (baseExpr) * ((cond ? mult : 1))
  let coreExpr = trimmed;
  let requestRuleExpr: string | undefined;
  const multParts = splitTopLevelOperator(trimmed, '*');
  if (multParts.length > 1) {
    const first = stripOuterParens(multParts[0]);
    if (first.includes('tier(')) {
      coreExpr = first;
      requestRuleExpr = multParts.slice(1).join(' * ');
    }
  }

  const tiers: BillingTierRow[] = [];

  const walk = (node: string): boolean => {
    const split = splitTopLevelTernary(node);
    if (split) {
      const trueLeaf = parseTierLeaf(split.whenTrue);
      if (!trueLeaf) return false;
      tiers.push({
        id: nextTierId('tier'),
        tierName: trueLeaf.tierName,
        isFallback: false,
        schedule: parseConditionToSchedule(split.cond),
        ...trueLeaf.rates,
      });
      return walk(split.whenFalse);
    }

    const leaf = parseTierLeaf(node);
    if (!leaf) return false;
    tiers.push({
      id: nextTierId('tier'),
      tierName: leaf.tierName,
      isFallback: true,
      schedule: createDefaultSchedule({ windows: [] }),
      ...leaf.rates,
    });
    return true;
  };

  const ok = walk(coreExpr);
  if (!ok || tiers.length === 0) {
    return { ok: false, tiers: [], rawExpr: trimmed };
  }
  return { ok: true, tiers, requestRuleExpr, rawExpr: trimmed };
}

function decorateCustomPredicate(raw?: string, en = false): string {
  if (!raw) return en ? 'Custom condition' : '自定义条件';
  const lenMatch = raw.match(/^len\s*(<=|<|>=|>)\s*(\d+)$/);
  if (lenMatch) {
    const n = Number(lenMatch[2]);
    const kLabel = n >= 1_000_000 ? `${n / 1_000_000}M` : n >= 1000 ? `${Math.round(n / 1000)}K` : String(n);
    return en ? `Context ${lenMatch[1]} ${kLabel}` : `上下文 ${lenMatch[1]} ${kLabel}`;
  }
  return raw.length > 28 ? `${raw.slice(0, 26)}…` : raw;
}

export function formatTimeConditionLabel(
  tier: BillingTierRow,
  totalTiers = 2,
  locale?: 'zh' | 'en',
): string {
  const en = isEnLocale(locale);
  if (totalTiers <= 1 && tier.isFallback && tier.schedule.windows.length === 0 && tier.schedule.dayMode === 'everyday') {
    return en ? 'All day' : '全天';
  }
  if (tier.isFallback) {
    return en ? 'Other hours' : '其余时段';
  }
  const s = tier.schedule;
  if (s.isCustomPredicate) {
    return decorateCustomPredicate(s.rawCondition, en);
  }

  const tzEntry = SUPPORTED_TIMEZONES.find((z) => z.value === s.timezone);
  const tzNote =
    s.timezone && s.timezone !== 'Asia/Shanghai'
      ? ` (${(en ? tzEntry?.enShort : tzEntry?.short) || s.timezone})`
      : '';

  let dayPart = '';
  if (s.dayMode === 'workdays') {
    dayPart = en ? 'Workdays' : '工作日';
  } else if (s.dayMode === 'weekends') {
    dayPart = en ? 'Weekends' : '周末';
  } else if (s.dayMode === 'weekdays') {
    const names = WEEKDAY_OPTIONS.filter((w) => s.weekdays.includes(w.value)).map((w) =>
      en ? w.enShort : w.short,
    );
    dayPart = names.length > 0 ? (en ? names.join(', ') : `周${names.join('、')}`) : (en ? 'Selected days' : '指定星期');
  } else if (s.dayMode === 'month_day') {
    if (en) {
      const mPart = s.monthStart && s.monthEnd ? `Mo ${s.monthStart}-${s.monthEnd}` : '';
      const dPart = s.dayStart && s.dayEnd ? `Day ${s.dayStart}-${s.dayEnd}` : '';
      dayPart = [mPart, dPart].filter(Boolean).join(' ') || 'Custom dates';
    } else {
      const mPart = s.monthStart && s.monthEnd ? `${s.monthStart}-${s.monthEnd}月` : '';
      const dPart = s.dayStart && s.dayEnd ? `${s.dayStart}-${s.dayEnd}日` : '';
      dayPart = `${mPart}${dPart}` || '指定日期';
    }
  } else {
    dayPart = s.windows.length > 0 ? (en ? 'Daily' : '每天') : (en ? 'All day' : '全天');
  }

  const winPart =
    s.windows.length > 0
      ? s.windows.map((w) => `${w.start}–${w.end}`).join(', ')
      : s.dayMode !== 'everyday'
        ? (en ? 'all day' : '全天')
        : '';

  const holidayNote = s.excludeHolidays
    ? en
      ? ' (excl. holidays)'
      : '（不含法定节假日）'
    : '';

  return [dayPart, winPart].filter(Boolean).join(' ') + tzNote + holidayNote;
}

export function compileHolidayExclusionClause(
  calendar: CalendarData | undefined,
  tz: string,
  year: number,
  dayMode: DayFilterMode,
): { clause?: string; applied: boolean } {
  if (!calendar || !Array.isArray(calendar.holidays) || !year) {
    return { applied: false };
  }
  const from = (calendar.coverage_from || '').trim();
  const to = (calendar.coverage_to || '').trim();
  const yPrefix = `${year}-`;
  if (!from || !to || `${year}-01-01` < from || `${year}-12-31` > to) {
    return { applied: false };
  }

  const byMonth = new Map<number, number[]>();
  for (const rawDate of calendar.holidays) {
    const s = String(rawDate || '').trim();
    if (!s.startsWith(yPrefix)) continue;
    const m = s.match(/^(\d{4})-(\d{2})-(\d{2})$/);
    if (!m) continue;
    const y = Number(m[1]);
    const mo = Number(m[2]);
    const d = Number(m[3]);
    const wd = new Date(Date.UTC(y, mo - 1, d)).getUTCDay(); // 0=Sun..6=Sat
    if (dayMode === 'workdays' && (wd === 0 || wd === 6)) continue;
    if (dayMode === 'weekends' && wd !== 0 && wd !== 6) continue;
    const list = byMonth.get(mo) ?? [];
    list.push(d);
    byMonth.set(mo, list);
  }

  if (byMonth.size === 0) {
    return { applied: true };
  }

  const months = [...byMonth.keys()].sort((a, b) => a - b);
  const monthClauses: string[] = [];
  for (const mo of months) {
    const days = [...new Set(byMonth.get(mo) ?? [])].sort((a, b) => a - b);
    const ranges: Array<{ start: number; end: number }> = [];
    for (const d of days) {
      const last = ranges[ranges.length - 1];
      if (!last || d > last.end + 1) {
        ranges.push({ start: d, end: d });
      } else {
        last.end = d;
      }
    }
    const dayParts: string[] = [];
    for (const r of ranges) {
      if (r.start === r.end) {
        dayParts.push(`day("${tz}") == ${r.start}`);
      } else if (r.end === r.start + 1) {
        dayParts.push(`day("${tz}") == ${r.start}`, `day("${tz}") == ${r.end}`);
      } else {
        dayParts.push(`(day("${tz}") >= ${r.start} && day("${tz}") <= ${r.end})`);
      }
    }
    const dayExpr = dayParts.length === 1 ? dayParts[0] : `(${dayParts.join(' || ')})`;
    monthClauses.push(`(month("${tz}") == ${mo} && ${dayExpr})`);
  }

  const clause =
    monthClauses.length === 1 ? `!${monthClauses[0]}` : `!(${monthClauses.join(' || ')})`;
  return { clause, applied: true };
}

function compileSingleWindowExpr(tz: string, win: TimeWindow): string | null {
  const sMin = parseHHMMToMinutes(win.start);
  const eMin = parseHHMMToMinutes(win.end);
  if (sMin === null || eMin === null || sMin === eMin) return null;
  if (sMin === 0 && eMin === 1440) return null; // all day

  const sM = sMin % 60;
  const eM = eMin % 60;
  if (sM === 0 && eM === 0) {
    const sH = Math.floor(sMin / 60);
    const eH = Math.floor(eMin / 60);
    if (sH < eH) {
      if (sH === 0) return `hour("${tz}") < ${eH}`;
      if (eH >= 24) return `hour("${tz}") >= ${sH}`;
      return `(hour("${tz}") >= ${sH} && hour("${tz}") < ${eH})`;
    }
    return `(hour("${tz}") >= ${sH} || hour("${tz}") < ${eH})`;
  }

  const mExpr = `(hour("${tz}") * 60 + minute("${tz}"))`;
  if (sMin < eMin) {
    return `(${mExpr} >= ${sMin} && ${mExpr} < ${eMin})`;
  }
  return `(${mExpr} >= ${sMin} || ${mExpr} < ${eMin})`;
}

export function compileScheduleCondition(
  schedule: TimeConditionSpec,
  locale?: 'zh' | 'en',
  calendarsById?: Record<string, CalendarData>,
  targetYear?: number,
): {
  cond?: string;
  holidayCalendarApplied?: boolean;
  error?: string;
} {
  const en = isEnLocale(locale);
  if (!schedule.dirty && schedule.rawCondition) {
    return { cond: schedule.rawCondition };
  }
  if (schedule.isCustomPredicate && schedule.rawCondition) {
    return { cond: schedule.rawCondition };
  }

  const tz = schedule.timezone || 'Asia/Shanghai';
  const clauses: string[] = [];

  if (schedule.dayMode === 'workdays') {
    clauses.push(`weekday("${tz}") >= 1 && weekday("${tz}") <= 5`);
  } else if (schedule.dayMode === 'weekends') {
    clauses.push(`(weekday("${tz}") == 0 || weekday("${tz}") == 6)`);
  } else if (schedule.dayMode === 'weekdays') {
    const uniq = [...new Set(schedule.weekdays)].filter((d) => d >= 0 && d <= 6);
    if (uniq.length === 0) {
      return { error: en ? 'Select at least one active weekday' : '请至少选择一个生效星期' };
    }
    if (uniq.length === 1) {
      clauses.push(`weekday("${tz}") == ${uniq[0]}`);
    } else {
      clauses.push(`(${uniq.map((d) => `weekday("${tz}") == ${d}`).join(' || ')})`);
    }
  } else if (schedule.dayMode === 'month_day') {
    if (schedule.monthStart && schedule.monthEnd) {
      clauses.push(
        `month("${tz}") >= ${schedule.monthStart} && month("${tz}") <= ${schedule.monthEnd}`,
      );
    }
    if (schedule.dayStart && schedule.dayEnd) {
      clauses.push(
        `day("${tz}") >= ${schedule.dayStart} && day("${tz}") <= ${schedule.dayEnd}`,
      );
    }
  }

  const winExprs: string[] = [];
  for (const w of schedule.windows) {
    const sMin = parseHHMMToMinutes(w.start);
    const eMin = parseHHMMToMinutes(w.end);
    if (sMin === null || eMin === null) {
      return {
        error: en
          ? `Invalid time format: ${w.start}–${w.end} (use HH:mm)`
          : `无效的时间格式：${w.start}–${w.end}（请使用 HH:mm）`,
      };
    }
    if (sMin === eMin) {
      return {
        error: en
          ? `Start time and end time cannot be identical (${w.start})`
          : `开始时间与结束时间不能相同（${w.start}）`,
      };
    }
    const expr = compileSingleWindowExpr(tz, w);
    if (expr) winExprs.push(expr);
  }

  if (winExprs.length === 1) {
    // Strip outer parens if there are no other clauses or if safe
    clauses.push(clauses.length === 0 ? stripOuterParens(winExprs[0]) : winExprs[0]);
  } else if (winExprs.length > 1) {
    clauses.push(`(${winExprs.join(' || ')})`);
  }

  let holidayCalendarApplied = false;
  if (schedule.excludeHolidays && schedule.calendarId && calendarsById?.[schedule.calendarId]) {
    const year = targetYear ?? new Date().getFullYear();
    const hol = compileHolidayExclusionClause(
      calendarsById[schedule.calendarId],
      tz,
      year,
      schedule.dayMode,
    );
    if (hol.applied) {
      holidayCalendarApplied = true;
      if (hol.clause) {
        clauses.push(hol.clause);
      }
    }
  }

  if (clauses.length === 0) {
    return {
      error: en
        ? 'Time-of-use tier requires a time window or weekday condition (the last tier acts as fallback)'
        : '分时行需要设置生效时段或星期条件（最后一行自动作为「其余时段」兜底）',
    };
  }

  return { cond: clauses.join(' && '), holidayCalendarApplied };
}

function normalizeDecimalField(raw: string, label: string, enLabel: string, required: boolean, en = false): {
  val?: string;
  error?: string;
} {
  const trimmed = (raw ?? '').trim();
  if (!trimmed) {
    return required
      ? { error: en ? `Enter ${enLabel} price` : `请填写${label}价格` }
      : {};
  }
  const rat = parseDecimal(trimmed);
  if (!rat || rat.num < 0n) {
    return {
      error: en
        ? `${enLabel} price must be a non-negative decimal`
        : `${label}价格需为非负十进制数字`,
    };
  }
  return { val: formatCleanRate(trimmed, 8) };
}

function compileTierLeafExpr(tier: BillingTierRow, index: number, en = false): {
  leaf?: string;
  error?: string;
} {
  const safeName =
    (tier.tierName || '').replace(/[^a-zA-Z0-9_-]/g, '') ||
    (tier.isFallback ? 'off_peak' : index === 0 ? 'peak' : `tier_${index + 1}`);

  if (tier.fixedPriceUsd !== undefined && tier.fixedPriceUsd.trim() !== '') {
    const fx = normalizeDecimalField(tier.fixedPriceUsd, '按次固定', 'Per-call fixed', true, en);
    if (fx.error) return { error: fx.error };
    return { leaf: `tier("${safeName}", fixed(${fx.val}))` };
  }

  const inCheck = normalizeDecimalField(tier.inputUsd, '输入', 'Input', true, en);
  if (inCheck.error) return { error: inCheck.error };
  const outCheck = normalizeDecimalField(tier.outputUsd, '输出', 'Output', true, en);
  if (outCheck.error) return { error: outCheck.error };
  const crCheck = normalizeDecimalField(tier.cacheReadUsd, '缓存读', 'Cache Read', false, en);
  if (crCheck.error) return { error: crCheck.error };
  const ccCheck = normalizeDecimalField(tier.cacheWriteUsd, '缓存写', 'Cache Write', false, en);
  if (ccCheck.error) return { error: ccCheck.error };

  const parts: string[] = [`p * ${inCheck.val}`, `c * ${outCheck.val}`];
  if (crCheck.val !== undefined) parts.push(`cr * ${crCheck.val}`);
  if (ccCheck.val !== undefined) parts.push(`cc * ${ccCheck.val}`);
  if (tier.extraTerms) {
    for (const extra of tier.extraTerms) {
      parts.push(`${extra.variable} * ${extra.amountUsd}`);
    }
  }

  return { leaf: `tier("${safeName}", ${parts.join(' + ')})` };
}

export function compileBillingTiersToExpr(
  tiers: BillingTierRow[],
  requestRuleExpr?: string,
  locale?: 'zh' | 'en',
  calendarsById?: Record<string, CalendarData>,
  targetYear?: number,
): { expr?: string; holidayCalendarApplied?: boolean; error?: string } {
  const en = isEnLocale(locale);
  if (tiers.length === 0) {
    return { error: en ? 'At least one billing tier is required' : '至少需要一行计费设置' };
  }

  if (tiers.length === 1) {
    const single = compileTierLeafExpr(tiers[0], 0, en);
    if (single.error) return { error: single.error };
    const expr = requestRuleExpr ? `(${single.leaf}) * ${requestRuleExpr}` : single.leaf!;
    return { expr };
  }

  // Last row must act as fallback else branch in New API ternary grammar
  const lastIdx = tiers.length - 1;
  const fallbackLeaf = compileTierLeafExpr({ ...tiers[lastIdx], isFallback: true }, lastIdx, en);
  if (fallbackLeaf.error) return { error: fallbackLeaf.error };

  let acc = fallbackLeaf.leaf!;
  let holidayCalendarApplied = false;
  for (let i = lastIdx - 1; i >= 0; i--) {
    const row = tiers[i];
    const condRes = compileScheduleCondition(row.schedule, locale, calendarsById, targetYear);
    if (condRes.error || !condRes.cond) {
      return {
        error: en
          ? `Tier ${i + 1} schedule invalid: ${condRes.error || 'missing schedule condition'}`
          : `第 ${i + 1} 行时段设置无效：${condRes.error || '缺少时段条件'}`,
      };
    }
    if (condRes.holidayCalendarApplied) {
      holidayCalendarApplied = true;
    }
    const leafRes = compileTierLeafExpr({ ...row, isFallback: false }, i, en);
    if (leafRes.error) return { error: en ? `Tier ${i + 1}: ${leafRes.error}` : `第 ${i + 1} 行：${leafRes.error}` };

    if (i === lastIdx - 1) {
      acc = `${condRes.cond} ? ${leafRes.leaf} : ${acc}`;
    } else {
      acc = `${condRes.cond} ? ${leafRes.leaf} : (${acc})`;
    }
  }

  const finalExpr = requestRuleExpr ? `(${acc}) * ${requestRuleExpr}` : acc;
  return { expr: finalExpr, holidayCalendarApplied };
}

export function compileTargetTiersToNewApiPayload(
  tiers: BillingTierRow[],
  requestRuleExpr?: string,
  locale?: 'zh' | 'en',
  calendarsById?: Record<string, CalendarData>,
  targetYear?: number,
): {
  mode: 'ratio' | 'tiered_expr';
  payload?: Record<string, string>;
  ratiosPreview?: {
    ModelRatio: string;
    CompletionRatio: string;
    CacheRatio?: string;
    CreateCacheRatio?: string;
  };
  exprPreview?: string;
  holidayCalendarApplied?: boolean;
  error?: string;
} {
  const en = isEnLocale(locale);
  if (tiers.length === 0) {
    return { mode: 'ratio', error: en ? 'Enter target pricing' : '请填写目标价格' };
  }

  const isMultiOrScheduled =
    tiers.length > 1 ||
    (!tiers[0].isFallback &&
      (tiers[0].schedule.windows.length > 0 || tiers[0].schedule.dayMode !== 'everyday')) ||
    Boolean(requestRuleExpr);

  if (!isMultiOrScheduled) {
    const t0 = tiers[0];
    const compiled = usdRatesToNewApiRatios({
      inputUsd: t0.inputUsd,
      outputUsd: t0.outputUsd,
      cacheReadUsd: t0.cacheReadUsd,
      cacheWriteUsd: t0.cacheWriteUsd,
      locale,
    });
    if (compiled.error || !compiled.values) {
      return { mode: 'ratio', error: compiled.error || (en ? 'Ratio conversion failed' : '价格换算失败') };
    }
    return {
      mode: 'ratio',
      payload: { ...compiled.values },
      ratiosPreview: compiled.values,
    };
  }

  const exprRes = compileBillingTiersToExpr(tiers, requestRuleExpr, locale, calendarsById, targetYear);
  if (exprRes.error || !exprRes.expr) {
    return {
      mode: 'tiered_expr',
      error: exprRes.error || (en ? 'Failed to compile tiered expression' : '分时表达式生成失败'),
    };
  }
  return {
    mode: 'tiered_expr',
    payload: {
      'billing_setting.billing_mode': 'tiered_expr',
      'billing_setting.billing_expr': exprRes.expr,
    },
    exprPreview: exprRes.expr,
    holidayCalendarApplied: exprRes.holidayCalendarApplied,
  };
}

export interface SitePricePresentation {
  kind: 'unpriced' | 'fixed_price' | 'standard' | 'tiered' | 'unparsed_expr';
  tiers: BillingTierRow[];
  fixedPriceUsd?: string;
  rawExpr?: string;
  requestRuleExpr?: string;
  rawRatios?: {
    modelRatio?: string;
    completionRatio?: string;
    cacheRatio?: string;
    createCacheRatio?: string;
  };
}

export function siteEntryToPresentation(entry?: SiteModelPricingEntry): SitePricePresentation {
  const norm = normalizeSitePricingEntry(entry);
  const rates = siteEntryToUsdRates(entry);

  if (norm.billingMode === 'tiered_expr' || norm.billingExpr) {
    if (norm.billingExpr) {
      const parsed = parseBillingExpr(norm.billingExpr);
      if (parsed.ok && parsed.tiers.length > 0) {
        return {
          kind: parsed.tiers.length > 1 ? 'tiered' : 'standard',
          tiers: parsed.tiers,
          rawExpr: norm.billingExpr,
          requestRuleExpr: parsed.requestRuleExpr,
        };
      }
    }
    return {
      kind: 'unparsed_expr',
      tiers: [],
      rawExpr: norm.billingExpr,
    };
  }

  if (rates.inputUsd === null && rates.fixedCallUsd !== null) {
    return {
      kind: 'fixed_price',
      tiers: [],
      fixedPriceUsd: rates.fixedCallUsd,
    };
  }

  if (!norm.hasConfiguredPricing || rates.inputUsd === null || rates.outputUsd === null) {
    return {
      kind: 'unpriced',
      tiers: [],
    };
  }

  return {
    kind: 'standard',
    tiers: [
      createAllDayTier({
        inputUsd: formatCleanRate(rates.inputUsd, 6),
        outputUsd: formatCleanRate(rates.outputUsd, 6),
        cacheReadUsd: rates.cacheReadUsd ? formatCleanRate(rates.cacheReadUsd, 6) : '',
        cacheWriteUsd: rates.cacheWriteUsd ? formatCleanRate(rates.cacheWriteUsd, 6) : '',
      }),
    ],
    rawRatios: {
      modelRatio: norm.modelRatio !== undefined ? String(norm.modelRatio) : undefined,
      completionRatio:
        norm.completionRatio !== undefined ? String(norm.completionRatio) : undefined,
      cacheRatio: norm.cacheRatio !== undefined ? String(norm.cacheRatio) : undefined,
      createCacheRatio:
        norm.createCacheRatio !== undefined ? String(norm.createCacheRatio) : undefined,
    },
  };
}

export function inferOfficialPeakSchedule(
  price: PriceData,
  sourceId?: string,
  locale?: 'zh' | 'en',
): { peak: TimeConditionSpec; peakSummary: string; offpeakSummary: string } {
  const en = isEnLocale(locale);
  const sched = price.schedule as Record<string, unknown> | undefined;
  const tz = typeof sched?.timezone === 'string' ? sched.timezone : 'Asia/Shanghai';

  if (sched && Array.isArray(sched.peak_windows)) {
    const wins = (sched.peak_windows as Array<Record<string, string>>)
      .filter((w) => w && w.start && w.end)
      .map((w) => ({ start: w.start, end: w.end }));
    const dayMode =
      sched.peak_day_mode === 'workdays'
        ? 'workdays'
        : sched.peak_day_mode === 'weekends'
          ? 'weekends'
          : 'everyday';
    if (wins.length > 0) {
      const excludeHolidays = Boolean(sched.exclude_holidays);
      const calendarId = typeof sched.calendar_id === 'string' && sched.calendar_id.trim() ? sched.calendar_id.trim() : undefined;
      const peakSpec = createDefaultSchedule({
        timezone: tz,
        dayMode,
        windows: wins,
        excludeHolidays,
        calendarId,
        dirty: true,
      });
      const autoPeakSummary = formatTimeConditionLabel(
        {
          id: 'p',
          tierName: 'peak',
          isFallback: false,
          schedule: peakSpec,
          inputUsd: '1',
          outputUsd: '1',
          cacheReadUsd: '',
          cacheWriteUsd: '',
        },
        2,
        locale,
      );
      return {
        peak: peakSpec,
        peakSummary:
          !en && typeof sched.peak_summary === 'string'
            ? sched.peak_summary
            : autoPeakSummary,
        offpeakSummary:
          !en && typeof sched.offpeak_summary === 'string'
            ? sched.offpeak_summary
            : (en ? 'Other hours' : '其余时段'),
      };
    }
  }

  const src = (sourceId || price.source_id || price.provider_id || '').toLowerCase();
  if (src.includes('deepseek')) {
    return {
      peak: createDefaultSchedule({
        timezone: 'Asia/Shanghai',
        dayMode: 'workdays',
        weekdays: [1, 2, 3, 4, 5],
        windows: [
          { start: '09:00', end: '12:00' },
          { start: '14:00', end: '18:00' },
        ],
        excludeHolidays: true,
        calendarId: 'cn-public-holidays',
        dirty: true,
      }),
      peakSummary: en
        ? 'Workdays 09:00–12:00, 14:00–18:00 (UTC+8, excl. CN holidays)'
        : '工作日 09:00–12:00, 14:00–18:00（不含法定节假日）',
      offpeakSummary: en ? 'Other hours (incl. weekends & holidays)' : '其余时段（含周末及法定节假日全天）',
    };
  }

  if (src.includes('baidu') || src.includes('qianfan')) {
    return {
      peak: createDefaultSchedule({
        timezone: 'Asia/Shanghai',
        dayMode: 'everyday',
        windows: [{ start: '08:00', end: '22:00' }],
        dirty: true,
      }),
      peakSummary: en ? 'Daily 08:00–22:00 (UTC+8)' : '每天 08:00–22:00',
      offpeakSummary: en ? 'Off-peak 22:00–08:00' : '其余时段 22:00–08:00',
    };
  }

  return {
    peak: createDefaultSchedule({
      timezone: 'Asia/Shanghai',
      dayMode: 'everyday',
      windows: [{ start: '08:00', end: '22:00' }],
      dirty: true,
    }),
    peakSummary: en ? 'Peak 08:00–22:00 (UTC+8)' : '高峰时段 08:00–22:00',
    offpeakSummary: en ? 'Off-peak hours' : '其余空闲时段',
  };
}

function scaleAmountToUsdString(
  amountStr: string | undefined,
  unitSizeStr: string | undefined,
  currency: string,
  cnyPerUsdStr: string,
  multiplierStr: string,
): string {
  if (!amountStr) return '';
  const amt = parseDecimal(amountStr);
  const unit = parseDecimal(unitSizeStr || '1000000');
  const mult = parseDecimal(multiplierStr) ?? { num: 1n, den: 1n };
  if (!amt || amt.num < 0n || !unit || unit.num <= 0n || mult.num < 0n) return '';

  // per 1M = amt * 1_000_000 / unit * mult (/ cnyPerUsd if CNY)
  let num = amt.num * 1_000_000n * unit.den * mult.num;
  let den = amt.den * unit.num * mult.den;

  const curr = (currency || 'USD').toUpperCase();
  if (curr === 'CNY') {
    const fx = parseDecimal(cnyPerUsdStr);
    if (!fx || fx.num <= 0n) return '';
    num *= fx.den;
    den *= fx.num;
  } else if (curr !== 'USD') {
    return '';
  }

  if (num === 0n) return '0';
  const scale = 1_000_000n;
  const scaled = (num * scale + den / 2n) / den;
  const intPart = scaled / scale;
  const fracPart = scaled % scale;
  if (fracPart === 0n) return intPart.toString();
  const fracStr = fracPart.toString().padStart(6, '0').replace(/0+$/, '');
  return `${intPart.toString()}.${fracStr}`;
}

export function extractReferenceTiers(
  price: PriceData,
  sourceId: string,
  cnyPerUsdStr = '7.20',
  multiplierStr = '1',
): BillingTierRow[] {
  const comps = price.components ?? [];
  const currency = (price.currency || 'USD').toUpperCase();

  const getDim = (...dims: string[]) => {
    for (const d of dims) {
      const c = comps.find(
        (item) => item.dimension === d && (item.unit === 'token' || item.unit === 'tokens'),
      );
      if (c && c.amount !== undefined && c.amount !== '') {
        return scaleAmountToUsdString(c.amount, c.unit_size, currency, cnyPerUsdStr, multiplierStr);
      }
    }
    return '';
  };

  const inPeak = getDim('input');
  const outPeak = getDim('output');
  const crPeak = getDim('cache_read');
  const ccPeak = getDim('cache_write', 'cache_write_5m');

  const inOff = getDim('input_offpeak');
  const outOff = getDim('output_offpeak');
  const crOff = getDim('cache_read_offpeak');
  const ccOff = getDim('cache_write_offpeak');

  const hasOffpeak = Boolean(inOff || outOff || crOff || ccOff);
  if (!hasOffpeak) {
    return [
      createAllDayTier({
        inputUsd: inPeak,
        outputUsd: outPeak,
        cacheReadUsd: crPeak,
        cacheWriteUsd: ccPeak,
      }),
    ];
  }

  const schedInfo = inferOfficialPeakSchedule(price, sourceId);
  return [
    {
      id: nextTierId('peak'),
      tierName: 'peak',
      isFallback: false,
      schedule: schedInfo.peak,
      inputUsd: inPeak,
      outputUsd: outPeak,
      cacheReadUsd: crPeak,
      cacheWriteUsd: ccPeak,
    },
    {
      id: nextTierId('off_peak'),
      tierName: 'off_peak',
      isFallback: true,
      schedule: createDefaultSchedule({ windows: [] }),
      inputUsd: inOff || inPeak,
      outputUsd: outOff || outPeak,
      cacheReadUsd: crOff || crPeak,
      cacheWriteUsd: ccOff || ccPeak,
    },
  ];
}

export function scaleTiersByMultiplier(
  tiers: BillingTierRow[],
  fromMultStr: string,
  toMultStr: string,
): BillingTierRow[] {
  const fromM = parseDecimal(fromMultStr);
  const toM = parseDecimal(toMultStr);
  if (!fromM || fromM.num <= 0n || !toM || toM.num < 0n) return tiers;

  const scaleOne = (val: string): string => {
    const trimmed = (val ?? '').trim();
    if (!trimmed) return '';
    const r = parseDecimal(trimmed);
    if (!r) return val;
    const num = r.num * toM.num * fromM.den;
    const den = r.den * toM.den * fromM.num;
    if (num === 0n) return '0';
    const scale = 1_000_000n;
    const scaled = (num * scale + den / 2n) / den;
    const intPart = scaled / scale;
    const fracPart = scaled % scale;
    if (fracPart === 0n) return intPart.toString();
    return `${intPart.toString()}.${fracPart.toString().padStart(6, '0').replace(/0+$/, '')}`;
  };

  return tiers.map((t) => ({
    ...t,
    inputUsd: scaleOne(t.inputUsd),
    outputUsd: scaleOne(t.outputUsd),
    cacheReadUsd: scaleOne(t.cacheReadUsd),
    cacheWriteUsd: scaleOne(t.cacheWriteUsd),
  }));
}

export type RateFieldKey = 'inputUsd' | 'outputUsd' | 'cacheReadUsd' | 'cacheWriteUsd';

export interface FieldComparisonBadge {
  label: string;
  tone: 'success' | 'warn' | 'accent' | 'neutral';
}

export function areFieldRatesEqual(aRaw: string, bRaw: string): boolean {
  const a = (aRaw ?? '').trim();
  const b = (bRaw ?? '').trim();
  if (!a && !b) return true;
  if (!a || !b) return false;
  const na = Number(a);
  const nb = Number(b);
  if (!Number.isFinite(na) || !Number.isFinite(nb)) return a === b;
  return Math.abs(na - nb) <= Math.max(1e-6, Math.abs(nb) * 0.005);
}

export function compareTargetFieldAgainstSite(
  sitePres: SitePricePresentation,
  pairedSiteTier: BillingTierRow | undefined,
  fieldKey: RateFieldKey,
  targetValRaw: string,
  locale?: 'zh' | 'en',
): FieldComparisonBadge {
  const en = isEnLocale(locale);
  const tgt = (targetValRaw ?? '').trim();
  const isRequired = fieldKey === 'inputUsd' || fieldKey === 'outputUsd';

  if (tgt !== '') {
    const parsedTgt = parseDecimal(tgt);
    if (!parsedTgt || parsedTgt.num < 0n) {
      return { label: en ? 'Invalid format' : '格式有误', tone: 'warn' };
    }
  }

  if (sitePres.kind === 'unpriced') {
    if (tgt === '') {
      return { label: en ? 'Unset' : '未设置', tone: 'neutral' };
    }
    return { label: en ? 'New rate' : '新增设价', tone: 'accent' };
  }

  if (
    sitePres.kind === 'fixed_price' ||
    sitePres.kind === 'unparsed_expr' ||
    !pairedSiteTier
  ) {
    if (tgt === '') {
      return { label: en ? 'Unset' : '未设置', tone: 'neutral' };
    }
    return { label: en ? 'Per-token' : '改按用量', tone: 'accent' };
  }

  const cur = (pairedSiteTier[fieldKey] ?? '').trim();
  if (cur === '' && tgt === '') {
    return { label: en ? 'Unset' : '未设置', tone: 'neutral' };
  }
  if (cur === '' && tgt !== '') {
    return { label: en ? 'New rate' : '新增设价', tone: 'accent' };
  }
  if (cur !== '' && tgt === '') {
    return {
      label: isRequired ? (en ? 'Required' : '待填写') : (en ? 'Clear rate' : '清除设价'),
      tone: 'warn',
    };
  }

  if (areFieldRatesEqual(tgt, cur)) {
    return { label: en ? 'Unchanged' : '与现在一致', tone: 'success' };
  }

  const tv = Number(tgt);
  const sv = Number(cur);
  if (!Number.isFinite(tv) || !Number.isFinite(sv)) {
    return { label: en ? 'Modified' : '已调整', tone: 'accent' };
  }
  if (sv === 0) {
    return tv === 0
      ? { label: en ? 'Unchanged' : '与现在一致', tone: 'success' }
      : { label: en ? 'New rate' : '新增设价', tone: 'accent' };
  }

  const pct = ((tv - sv) / sv) * 100;
  const rounded = Math.round(pct);
  if (pct > 0) {
    const sign = rounded === 0 ? '+<1' : `+${rounded}`;
    return { label: en ? `${sign}% vs site` : `高于现在 ${sign}%`, tone: 'warn' };
  }
  const neg = rounded === 0 ? '-<1' : `${rounded}`;
  return { label: en ? `${neg}% vs site` : `低于现在 ${neg}%`, tone: 'accent' };
}

export interface TargetVsSiteComparison {
  kind: 'same' | 'higher' | 'lower' | 'new_price' | 'empty';
  label: string;
  tone: 'success' | 'warn' | 'accent' | 'neutral';
  hasDiffToWrite: boolean;
}

export function compareTargetAgainstSite(
  sitePres: SitePricePresentation,
  targetTiers: BillingTierRow[],
  locale?: 'zh' | 'en',
): TargetVsSiteComparison {
  const en = isEnLocale(locale);
  const hasValidTarget =
    targetTiers.length > 0 &&
    targetTiers.every((t) => t.inputUsd.trim() !== '' && t.outputUsd.trim() !== '');

  if (!hasValidTarget) {
    return { kind: 'empty', label: '', tone: 'neutral', hasDiffToWrite: false };
  }

  if (sitePres.kind === 'unpriced') {
    return {
      kind: 'new_price',
      label: en ? 'New pricing' : '新增设价',
      tone: 'accent',
      hasDiffToWrite: true,
    };
  }

  if (sitePres.kind === 'fixed_price' || sitePres.kind === 'unparsed_expr' || sitePres.tiers.length === 0) {
    return {
      kind: 'new_price',
      label: en ? 'Switch to token billing' : '改按用量计费',
      tone: 'accent',
      hasDiffToWrite: true,
    };
  }

  // Compare primary tier (tier[0], which is all-day or peak tier) against site's primary tier
  const s0 = sitePres.tiers[0];
  const t0 = targetTiers[0];

  const pctDiff = (targetStr: string, siteStr: string): number | null => {
    const tv = Number(targetStr);
    const sv = Number(siteStr);
    if (!Number.isFinite(tv) || !Number.isFinite(sv)) return null;
    if (sv === 0) return tv === 0 ? 0 : 100;
    return ((tv - sv) / sv) * 100;
  };

  // Check structural equality across all tiers and cache fields
  const tiersExactMatch =
    sitePres.tiers.length === targetTiers.length &&
    targetTiers.every((tt, idx) => {
      const st = sitePres.tiers[idx];
      if (!st) return false;
      const fieldsMatch = (
        ['inputUsd', 'outputUsd', 'cacheReadUsd', 'cacheWriteUsd'] as const
      ).every((f) => areFieldRatesEqual(tt[f], st[f]));
      const condMatch =
        tt.isFallback === st.isFallback &&
        (tt.isFallback ||
          formatTimeConditionLabel(tt, targetTiers.length, 'zh') ===
            formatTimeConditionLabel(st, sitePres.tiers.length, 'zh'));
      return fieldsMatch && condMatch;
    });

  if (tiersExactMatch) {
    return {
      kind: 'same',
      label: en ? 'Matches site' : '与现在一致',
      tone: 'success',
      hasDiffToWrite: false,
    };
  }

  const inPct = pctDiff(t0.inputUsd, s0.inputUsd) ?? 0;
  const outPct = pctDiff(t0.outputUsd, s0.outputUsd) ?? 0;
  // Pick the larger magnitude percentage between input and output for clear headline signal
  const primaryPct = Math.abs(inPct) >= Math.abs(outPct) ? inPct : outPct;
  const rounded = Math.round(primaryPct);

  if (Math.abs(primaryPct) < 0.5) {
    return {
      kind: 'higher',
      label:
        sitePres.tiers.length !== targetTiers.length
          ? (en ? 'Update tier schedule' : '调整分时结构')
          : (en ? 'Update cache rates' : '调整缓存单价'),
      tone: 'accent',
      hasDiffToWrite: true,
    };
  }

  if (primaryPct > 0) {
    const sign = rounded === 0 ? '<1' : `+${rounded}`;
    return {
      kind: 'higher',
      label: en ? `${sign}% vs site` : `高于现在 ${sign}%`,
      tone: 'warn',
      hasDiffToWrite: true,
    };
  }

  const neg = rounded === 0 ? '-<1' : `${rounded}`;
  return {
    kind: 'lower',
    label: en ? `${neg}% vs site` : `低于现在 ${neg}%`,
    tone: 'accent',
    hasDiffToWrite: true,
  };
}
