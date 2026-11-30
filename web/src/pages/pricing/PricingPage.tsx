import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Segmented, Select, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useSearchParams } from 'react-router-dom';
import {
  ArrowDownOutlined,
  ArrowUpOutlined,
  EyeOutlined,
} from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import {
  AppDrawer,
  CopyButton,
  EmptyState,
  PageHeader,
  SearchInput,
  StatTiles,
  Tag,
  Toolbar,
  type StatTile,
} from '../../components/common';
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { ModelCapabilitiesSection } from '../../components/capabilities/ModelCapabilitiesSection';
import { api } from '../../services/api';
import { useI18n, type Locale } from '../../i18n';
import {
  localizeLegacyNote,
  localizePublisherName,
  localizeSourceName,
} from '../../i18n/catalogNames';
import type {
  CalendarData,
  CapabilityProfile,
  ModelData,
  PriceComponent,
  PriceData,
  PriceExtendedPricing,
  Resource,
  SourceData,
} from '../../types/api';
import {
  extractModelCapabilitySummary,
  formatTokenCount,
  type ModelCapabilitySummary,
} from '../../utils/capabilities';
import {
  compileBillingTiersToExpr,
  extractReferenceTiers,
  inferOfficialPeakSchedule,
} from '../../utils/billingExpr';
import {
  compareReleaseDateDesc,
  compareSourceOrder,
  isChannelPriceRecord,
  isOfficialPriceRecord,
  isPureAggregatorSource,
  normalizeReleaseSortKey,
  type CatalogViewScope,
} from '../../utils/catalogScope';
import { formatShortTime } from '../../utils/format';
import styles from './PricingPage.module.css';

type CurrencyFilter = 'all' | 'USD' | 'CNY';
type FeatureFilter = 'all' | 'active' | 'legacy' | 'specs' | 'performance' | 'offpeak' | 'cache';
type SortField =
  | 'default'
  | 'released_at'
  | 'name'
  | 'context_window'
  | 'max_output_tokens'
  | 'input'
  | 'output'
  | 'cache_read'
  | 'cache_write';
type SortDirection = 'asc' | 'desc';

function compareDefaultModelOrder(a: IdentifiedModelRow, b: IdentifiedModelRow): number {
  return (
    compareSourceOrder(a.sourceId, b.sourceId) ||
    (a.hasPrice ? 0 : 1) - (b.hasPrice ? 0 : 1) ||
    (a.rawPrice?.data.basis === 'official' ? 0 : 1) -
      (b.rawPrice?.data.basis === 'official' ? 0 : 1) ||
    compareReleaseDateDesc(a.releasedAt, b.releasedAt) ||
    (a.isLegacy ? 1 : 0) - (b.isLegacy ? 1 : 0) ||
    (a.officialId.includes('/') ? 1 : 0) - (b.officialId.includes('/') ? 1 : 0) ||
    a.officialId.localeCompare(b.officialId, undefined, { numeric: true, sensitivity: 'base' })
  );
}

interface IdentifiedModelRow {
  key: string;
  priceId?: string;
  hasPrice: boolean;
  modelId: string;
  officialId: string;
  displayName?: string;
  releasedAt?: string;
  publisherId: string;
  publisherKey: string;
  publisherName: string;
  publisherSearchText: string;
  sourceId: string;
  sourceName: string;
  sourceSearchText: string;
  currency: string;
  isLegacy: boolean;
  legacyNote?: string;
  legacySearchText: string;
  inputPer1M: number | null;
  outputPer1M: number | null;
  cacheReadPer1M: number | null;
  cacheReadOffpeakPer1M: number | null;
  cacheWritePer1M: number | null;
  cacheWriteOffpeakPer1M: number | null;
  inputOffpeakPer1M: number | null;
  outputOffpeakPer1M: number | null;
  hasOffpeak: boolean;
  hasCache: boolean;
  peakSummary?: string;
  offpeakSummary?: string;
  compiledTieredExpr?: string;
  holidayCalendarApplied?: boolean;
  excludeHolidays?: boolean;
  calendarId?: string;
  scheduleSourceNote?: string;
  extendedPricing?: PriceExtendedPricing;
  specialRuleDisplay?: string;
  modelRatio: string | null;
  offpeakModelRatio: string | null;
  completionRatio: string | null;
  cacheRatio: string | null;
  createCacheRatio: string | null;
  updatedAt?: string;
  evidenceIds: string[];
  rawPrice?: Resource<PriceData>;
  rawModel?: Resource<ModelData>;
  capabilityProfiles?: Record<string, CapabilityProfile>;
  capSummary: ModelCapabilitySummary;
  isOfficial: boolean;
  isChannelRef: boolean;
}

function toPerMillionNumber(comp?: PriceComponent): number | null {
  if (!comp || comp.amount === undefined || comp.amount === '') return null;
  const raw = Number(comp.amount);
  if (!Number.isFinite(raw) || raw < 0) return null;
  const unitSize = Number(comp.unit_size || '1000000');
  if (!Number.isFinite(unitSize) || unitSize <= 0) return raw;
  return (raw * 1_000_000) / unitSize;
}

function formatCleanDecimal(val: number): string {
  if (val === 0) return '0';
  if (val >= 1) {
    return val.toFixed(4).replace(/\.?0+$/, '');
  }
  return val.toFixed(6).replace(/\.?0+$/, '');
}

function formatPriceCell(per1M: number | null, currency: string, locale: Locale = 'zh'): string {
  if (per1M === null) return '—';
  const sym = currency.toUpperCase() === 'CNY' ? '¥' : '$';
  if (per1M === 0) return locale === 'en' ? 'Free (0)' : '免费 (0)';
  return `${sym}${formatCleanDecimal(per1M)} / 1M`;
}

function formatCompactPriceVal(per1M: number | null, currency: string): string {
  if (per1M === null) return '—';
  const sym = currency.toUpperCase() === 'CNY' ? '¥' : '$';
  if (per1M === 0) return '0';
  return `${sym}${formatCleanDecimal(per1M)}`;
}

const FourPriceRow: React.FC<{
  tierIndex?: number;
  timeLabel?: string;
  isOffpeak?: boolean;
  input: number | null;
  output: number | null;
  cacheRead: number | null;
  cacheWrite: number | null;
  currency: string;
  locale: Locale;
}> = ({
  tierIndex,
  timeLabel,
  isOffpeak,
  input,
  output,
  cacheRead,
  cacheWrite,
  currency,
  locale,
}) => {
  const isEn = locale === 'en';
  const slots: Array<{ k: string; label: string; val: number | null }> = [
    { k: isEn ? 'In' : '入', label: isEn ? 'Input' : '输入', val: input },
    { k: isEn ? 'Out' : '出', label: isEn ? 'Output' : '输出', val: output },
    { k: isEn ? 'CR' : '读', label: isEn ? 'Cache Read' : '缓存读', val: cacheRead },
    { k: isEn ? 'CW' : '写', label: isEn ? 'Cache Write' : '缓存写', val: cacheWrite },
  ];

  const grid = (
    <div className={styles['four-price-grid']}>
      {slots.map((s) => (
        <Tooltip
          key={s.label}
          title={`${s.label}${isEn ? ': ' : '：'}${formatPriceCell(s.val, currency, locale)}`}
        >
          <span
            className={`${styles['price-slot']} ${s.val === null ? styles['price-slot-empty'] : ''}`}
          >
            <span className={styles['price-slot-k']}>{s.k}</span>
            <span
              className={`${styles['price-slot-val']} ${isOffpeak && s.val !== null ? styles['price-slot-val-offpeak'] : ''}`}
            >
              {formatCompactPriceVal(s.val, currency)}
            </span>
          </span>
        </Tooltip>
      ))}
    </div>
  );

  if (!timeLabel) {
    return grid;
  }

  return (
    <div className={styles['tier-pad']}>
      <div className={styles['tier-pad-head']}>
        <span className={isOffpeak ? styles['tier-dot-offpeak'] : styles['tier-dot']} />
        {tierIndex !== undefined && (
          <span className={styles['tier-seq-label']}>
            {isEn ? `Tier ${tierIndex}` : `时段 ${tierIndex}`}
          </span>
        )}
        <Tooltip title={timeLabel}>
          <span className={styles['tier-time-text']}>{timeLabel}</span>
        </Tooltip>
      </div>
      {grid}
    </div>
  );
};

export const PricingPage: React.FC = () => {
  const { locale, isEn, tr } = useI18n();
  const toast = useToast();
  const [searchParams] = useSearchParams();
  const queryClient = useQueryClient();

  const initialSearch = searchParams.get('model_id') ?? searchParams.get('search') ?? '';
  const initialSource = searchParams.get('source_id') ?? 'all';
  const initialScope: CatalogViewScope =
    searchParams.get('scope') === 'channel' ||
    (initialSource !== 'all' && isPureAggregatorSource(initialSource))
      ? 'channel'
      : 'official';

  const [viewScope, setViewScope] = React.useState<CatalogViewScope>(initialScope);
  const [search, setSearch] = React.useState(initialSearch);
  const [sourceFilter, setSourceFilter] = React.useState<string>(initialSource);
  const [publisherFilter, setPublisherFilter] = React.useState<string>('all');
  const [currencyFilter, setCurrencyFilter] = React.useState<CurrencyFilter>('all');
  const [featureFilter, setFeatureFilter] = React.useState<FeatureFilter>('all');
  const [sortField, setSortField] = React.useState<SortField>('default');
  const [sortDirection, setSortDirection] = React.useState<SortDirection>('asc');

  const toggleHeaderSort = React.useCallback(
    (field: Exclude<SortField, 'default'>) => {
      const initialDir: SortDirection =
        field === 'released_at' || field === 'context_window' || field === 'max_output_tokens'
          ? 'desc'
          : 'asc';
      const oppositeDir: SortDirection = initialDir === 'desc' ? 'asc' : 'desc';
      if (sortField !== field) {
        setSortField(field);
        setSortDirection(initialDir);
      } else if (sortDirection === initialDir) {
        setSortDirection(oppositeDir);
      } else {
        setSortField('default');
        setSortDirection('asc');
      }
    },
    [sortField, sortDirection],
  );

  const handleSwitchScope = React.useCallback((nextScope: CatalogViewScope) => {
    setViewScope(nextScope);
    setSourceFilter('all');
    setPublisherFilter('all');
    setCurrencyFilter('all');
    setFeatureFilter('all');
    setSortField('default');
    setSortDirection('asc');
    setDetailRowKey(null);
  }, []);

  // Detail Drawer state (keyed so switching language live-updates the open drawer)
  const [detailRowKey, setDetailRowKey] = React.useState<string | null>(null);

  // Queries
  const sourcesQuery = useQuery({
    queryKey: ['sources'],
    queryFn: () => api.listResources<SourceData>('sources', { limit: 200 }),
  });

  const modelsQuery = useQuery({
    queryKey: ['models'],
    queryFn: () => api.listAllResources<ModelData>('models'),
  });

  const pricesQuery = useQuery({
    queryKey: ['prices'],
    queryFn: () => api.listAllResources<PriceData>('prices'),
  });

  const catalogGroupsQuery = useQuery({
    queryKey: ['catalog-groups'],
    queryFn: () => api.getCatalogGroups(),
  });

  const exchangeRateQuery = useQuery({
    queryKey: ['exchange-rate'],
    queryFn: () => api.getExchangeRate(),
    staleTime: 60_000,
  });

  const calendarsQuery = useQuery({
    queryKey: ['calendars'],
    queryFn: () => api.listResources<CalendarData>('calendars', { limit: 50 }),
    staleTime: 60_000,
  });

  const calendarsById = React.useMemo<Record<string, CalendarData>>(() => {
    const out: Record<string, CalendarData> = {};
    for (const cal of calendarsQuery.data?.items ?? []) {
      out[cal.id] = cal.data;
    }
    return out;
  }, [calendarsQuery.data?.items]);

  const fxRate = React.useMemo(() => {
    const parsed = Number(exchangeRateQuery.data?.rate);
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 7.2;
  }, [exchangeRateQuery.data?.rate]);
  const fxRateDisplay = React.useMemo(() => formatCleanDecimal(fxRate), [fxRate]);

  const sources = sourcesQuery.data?.items ?? [];
  const sourceMap = React.useMemo(() => {
    const map = new Map<string, Resource<SourceData>>();
    for (const s of sources) {
      map.set(s.id, s);
    }
    return map;
  }, [sources]);

  const models = modelsQuery.data?.items ?? [];
  const modelMap = React.useMemo(() => {
    const map = new Map<string, Resource<ModelData>>();
    for (const m of models) {
      map.set(m.id, m);
    }
    return map;
  }, [models]);

  // Aggregated capability_profiles from GET /catalog/groups (covers merged canonical models)
  const { aggregatedModelById, aggregatedModelByIdentity } = React.useMemo(() => {
    const byId = new Map<string, Resource<ModelData>>();
    const byIdentity = new Map<string, Resource<ModelData>>();
    for (const group of catalogGroupsQuery.data?.items ?? []) {
      const gm = group.model;
      if (!gm) continue;
      byId.set(gm.id, gm);
      const idKey = `${(gm.data.publisher_id || '').toLowerCase()}::${(gm.data.official_id || '').toLowerCase()}`;
      if (!byIdentity.has(idKey) || gm.data.capability_profiles) {
        byIdentity.set(idKey, gm);
      }
    }
    return { aggregatedModelById: byId, aggregatedModelByIdentity: byIdentity };
  }, [catalogGroupsQuery.data?.items]);

  const rawPrices = pricesQuery.data?.items ?? [];

  // Transform and aggregate recognized models, split cleanly into official vs channel reference pools
  const allParsedRows = React.useMemo<IdentifiedModelRow[]>(() => {
    const list: IdentifiedModelRow[] = [];
    const seenOfficialModelIds = new Set<string>();
    const seenOfficialIdentities = new Set<string>();

    for (const p of rawPrices) {
      // Keep only recognized collector-extracted models with valid components
      if (p.data.origin !== 'collector' && p.data.origin !== 'bundled_baseline' && p.data.origin !== 'local') {
        continue;
      }
      const comps = p.data.components ?? [];
      if (comps.length === 0) continue;

      const m = modelMap.get(p.data.model_id);
      const officialId = m?.data.official_id || p.data.model_id;
      if (!officialId) continue;

      const sourceId = p.data.source_id || p.data.provider_id || m?.data.source_id || '';
      const sourceObj = sourceMap.get(sourceId);
      const rawSourceName = sourceObj?.data.name || sourceId;
      const sourceName = localizeSourceName(sourceId, rawSourceName, locale);
      const sourceZh = localizeSourceName(sourceId, rawSourceName, 'zh');
      const sourceEn = localizeSourceName(sourceId, rawSourceName, 'en');
      const sourceSearchText = `${sourceId} ${rawSourceName} ${sourceZh} ${sourceEn}`.toLowerCase();

      const rawPub = m?.data.publisher_id || 'unknown';
      const pubZh = localizePublisherName(rawPub, 'zh');
      const pubEn = localizePublisherName(rawPub, 'en');
      const publisherKey = pubEn.toLowerCase();
      const publisherName = locale === 'en' ? pubEn : pubZh;
      const publisherSearchText = `${rawPub} ${pubZh} ${pubEn}`.toLowerCase();

      const currency = (p.data.currency || 'USD').toUpperCase();

      const inputComp = comps.find((c) => c.dimension === 'input');
      const inputOffpeakComp = comps.find((c) => c.dimension === 'input_offpeak');
      const outputComp = comps.find((c) => c.dimension === 'output');
      const outputOffpeakComp = comps.find((c) => c.dimension === 'output_offpeak');
      const cacheReadComp = comps.find((c) => c.dimension === 'cache_read');
      const cacheReadOffpeakComp = comps.find((c) => c.dimension === 'cache_read_offpeak');
      const cacheWriteComp = comps.find(
        (c) => c.dimension === 'cache_write' || c.dimension === 'cache_write_5m',
      );
      const cacheWriteOffpeakComp = comps.find((c) => c.dimension === 'cache_write_offpeak');

      const inputPer1M = toPerMillionNumber(inputComp);
      const inputOffpeakPer1M = toPerMillionNumber(inputOffpeakComp);
      const outputPer1M = toPerMillionNumber(outputComp);
      const outputOffpeakPer1M = toPerMillionNumber(outputOffpeakComp);
      const cacheReadPer1M = toPerMillionNumber(cacheReadComp);
      const cacheReadOffpeakPer1M = toPerMillionNumber(cacheReadOffpeakComp);
      const cacheWritePer1M = toPerMillionNumber(cacheWriteComp);
      const cacheWriteOffpeakPer1M = toPerMillionNumber(cacheWriteOffpeakComp);

      const hasOffpeak =
        (inputOffpeakPer1M !== null && inputOffpeakPer1M > 0) ||
        (outputOffpeakPer1M !== null && outputOffpeakPer1M > 0) ||
        (cacheReadOffpeakPer1M !== null && cacheReadOffpeakPer1M > 0) ||
        (cacheWriteOffpeakPer1M !== null && cacheWriteOffpeakPer1M > 0);
      const hasCache =
        (cacheReadPer1M !== null && cacheReadPer1M >= 0) ||
        (cacheWritePer1M !== null && cacheWritePer1M >= 0);

      let specialRuleDisplay: string | undefined = undefined;
      let peakSummary: string | undefined = undefined;
      let offpeakSummary: string | undefined = undefined;
      let compiledTieredExpr: string | undefined = undefined;
      let holidayCalendarApplied = false;
      const excludeHolidays = Boolean(p.data.schedule?.exclude_holidays);
      const calendarId = p.data.schedule?.calendar_id;
      const scheduleSourceNote = p.data.schedule?.source_note;
      const extendedPricing = p.data.extended_pricing;

      if (hasOffpeak) {
        const schedInfo = inferOfficialPeakSchedule(p.data, sourceId, locale);
        peakSummary = schedInfo.peakSummary;
        offpeakSummary = schedInfo.offpeakSummary;
        const refTiers = extractReferenceTiers(p.data, sourceId, fxRateDisplay, '1');
        const exprOut = compileBillingTiersToExpr(refTiers, undefined, locale, calendarsById);
        if (exprOut.expr) {
          compiledTieredExpr = exprOut.expr;
          holidayCalendarApplied = Boolean(exprOut.holidayCalendarApplied);
        }
        if (
          inputPer1M !== null &&
          inputPer1M > 0 &&
          inputOffpeakPer1M !== null &&
          inputOffpeakPer1M > 0
        ) {
          if (locale === 'en') {
            if (inputOffpeakPer1M < inputPer1M) {
              const pctOff = Number(((1 - inputOffpeakPer1M / inputPer1M) * 100).toFixed(1));
              specialRuleDisplay = `Time-of-use · ${pctOff}% off off-peak`;
            } else {
              specialRuleDisplay = 'Time-of-use pricing';
            }
          } else {
            const zhe = Number(((inputOffpeakPer1M / inputPer1M) * 10).toFixed(2));
            specialRuleDisplay = `分时计费 · 谷时 ${zhe} 折`;
          }
        } else {
          specialRuleDisplay = locale === 'en' ? 'Time-of-use pricing' : '分时计费';
        }
      }

      // New API model ratio calculations (baseline: 1 unit = $0.002 / 1K tokens = $2.00 / 1M tokens)
      // CNY prices are converted to USD via live FX rate (`fxRate`) so every official model has complete reference ratios.
      let modelRatio: string | null = null;
      let offpeakModelRatio: string | null = null;
      let completionRatio: string | null = null;
      let cacheRatio: string | null = null;
      let createCacheRatio: string | null = null;

      if (inputPer1M !== null) {
        if (inputPer1M === 0) {
          modelRatio = '0';
          if (inputOffpeakPer1M !== null && inputOffpeakPer1M === 0) {
            offpeakModelRatio = '0';
          }
          completionRatio = outputPer1M === null || outputPer1M === 0 ? '1' : null;
          cacheRatio = cacheReadPer1M !== null && cacheReadPer1M === 0 ? '1' : null;
          createCacheRatio = cacheWritePer1M !== null && cacheWritePer1M === 0 ? '1' : null;
        } else if (inputPer1M > 0) {
          const usdPer1M = currency === 'CNY' ? inputPer1M / fxRate : inputPer1M;
          modelRatio = formatCleanDecimal(usdPer1M / 2.0);

          if (inputOffpeakPer1M !== null && inputOffpeakPer1M >= 0) {
            const offpeakUsdPer1M =
              currency === 'CNY' ? inputOffpeakPer1M / fxRate : inputOffpeakPer1M;
            offpeakModelRatio = formatCleanDecimal(offpeakUsdPer1M / 2.0);
          }

          if (outputPer1M !== null && outputPer1M >= 0) {
            completionRatio = formatCleanDecimal(outputPer1M / inputPer1M);
          } else {
            completionRatio = '1';
          }

          if (cacheReadPer1M !== null && cacheReadPer1M >= 0) {
            cacheRatio = formatCleanDecimal(cacheReadPer1M / inputPer1M);
          }

          if (cacheWritePer1M !== null && cacheWritePer1M >= 0) {
            createCacheRatio = formatCleanDecimal(cacheWritePer1M / inputPer1M);
          }
        }
      }

      const isLegacy = Boolean(
        p.data.legacy ||
          m?.data.legacy ||
          m?.data.status === 'legacy' ||
          p.data.status === 'historical_reference',
      );
      const rawLegacyNote = p.data.legacy_note || m?.data.legacy_note;
      const legacyNote = rawLegacyNote ? localizeLegacyNote(rawLegacyNote, locale) : undefined;
      const legacySearchText = rawLegacyNote
        ? `${rawLegacyNote} ${localizeLegacyNote(rawLegacyNote, 'en')}`.toLowerCase()
        : '';

      const identityKey = `${rawPub.toLowerCase()}::${officialId.toLowerCase()}`;
      const aggModel =
        aggregatedModelById.get(p.data.model_id) ?? aggregatedModelByIdentity.get(identityKey);
      const capabilityProfiles =
        aggModel?.data.capability_profiles ?? m?.data.capability_profiles;
      const capSummary = extractModelCapabilitySummary(capabilityProfiles, locale);
      const isOfficial = isOfficialPriceRecord(p.data, m?.data, sourceObj?.data);
      const isChannelRef = isChannelPriceRecord(p.data, m?.data, sourceObj?.data);

      if (isOfficial) {
        seenOfficialModelIds.add(p.data.model_id);
        if (aggModel?.id) seenOfficialModelIds.add(aggModel.id);
        seenOfficialIdentities.add(identityKey);
      }

      list.push({
        key: p.id,
        priceId: p.id,
        hasPrice: true,
        modelId: aggModel?.id || p.data.model_id,
        officialId,
        displayName: m?.data.display_name,
        releasedAt: m?.data.released_at?.trim() || aggModel?.data.released_at?.trim() || undefined,
        publisherId: rawPub,
        publisherKey,
        publisherName,
        publisherSearchText,
        sourceId,
        sourceName,
        sourceSearchText,
        currency,
        isLegacy,
        legacyNote,
        legacySearchText,
        inputPer1M,
        outputPer1M,
        cacheReadPer1M,
        cacheReadOffpeakPer1M,
        cacheWritePer1M,
        cacheWriteOffpeakPer1M,
        inputOffpeakPer1M,
        outputOffpeakPer1M,
        hasOffpeak,
        hasCache,
        peakSummary,
        offpeakSummary,
        compiledTieredExpr,
        holidayCalendarApplied,
        excludeHolidays,
        calendarId,
        scheduleSourceNote,
        extendedPricing,
        specialRuleDisplay,
        modelRatio,
        offpeakModelRatio,
        completionRatio,
        cacheRatio,
        createCacheRatio,
        updatedAt: p.updated_at || p.data.observed_at,
        evidenceIds: p.data.evidence_ids || m?.data.evidence_ids || [],
        rawPrice: p,
        rawModel: m ?? aggModel,
        capabilityProfiles,
        capSummary,
        isOfficial,
        isChannelRef,
      });
    }

    // Also include official models that have verified capability_profiles even without price records yet
    const capabilityModelCandidates: Resource<ModelData>[] =
      (catalogGroupsQuery.data?.items?.length ?? 0) > 0
        ? (catalogGroupsQuery.data?.items ?? []).map((g) => g.model)
        : models;

    for (const m of capabilityModelCandidates) {
      if (!m?.data?.official_id) continue;
      if (m.data.identity_status === 'provider_id_only') continue;
      const capabilityProfiles = m.data.capability_profiles;
      const capSummary = extractModelCapabilitySummary(capabilityProfiles, locale);
      if (capSummary.fieldCount === 0) continue;

      const rawPub = m.data.publisher_id || 'unknown';
      const identityKey = `${rawPub.toLowerCase()}::${m.data.official_id.toLowerCase()}`;
      if (seenOfficialModelIds.has(m.id) || seenOfficialIdentities.has(identityKey)) {
        continue;
      }
      const sourceId = m.data.source_id || rawPub;
      const sourceObj = sourceMap.get(sourceId);
      if (isPureAggregatorSource(sourceId, sourceObj?.data)) continue;

      seenOfficialModelIds.add(m.id);
      seenOfficialIdentities.add(identityKey);

      const rawSourceName = sourceObj?.data.name || sourceId;
      const sourceName = localizeSourceName(sourceId, rawSourceName, locale);
      const sourceZh = localizeSourceName(sourceId, rawSourceName, 'zh');
      const sourceEn = localizeSourceName(sourceId, rawSourceName, 'en');
      const sourceSearchText = `${sourceId} ${rawSourceName} ${sourceZh} ${sourceEn}`.toLowerCase();

      const pubZh = localizePublisherName(rawPub, 'zh');
      const pubEn = localizePublisherName(rawPub, 'en');
      const publisherKey = pubEn.toLowerCase();
      const publisherName = locale === 'en' ? pubEn : pubZh;
      const publisherSearchText = `${rawPub} ${pubZh} ${pubEn}`.toLowerCase();

      const isLegacy = Boolean(m.data.legacy || m.data.status === 'legacy');
      const rawLegacyNote = m.data.legacy_note;
      const legacyNote = rawLegacyNote ? localizeLegacyNote(rawLegacyNote, locale) : undefined;
      const legacySearchText = rawLegacyNote
        ? `${rawLegacyNote} ${localizeLegacyNote(rawLegacyNote, 'en')}`.toLowerCase()
        : '';

      list.push({
        key: `model:${m.id}`,
        hasPrice: false,
        modelId: m.id,
        officialId: m.data.official_id,
        displayName: m.data.display_name,
        releasedAt: m.data.released_at?.trim() || undefined,
        publisherId: rawPub,
        publisherKey,
        publisherName,
        publisherSearchText,
        sourceId,
        sourceName,
        sourceSearchText,
        currency: '',
        isLegacy,
        legacyNote,
        legacySearchText,
        inputPer1M: null,
        outputPer1M: null,
        cacheReadPer1M: null,
        cacheReadOffpeakPer1M: null,
        cacheWritePer1M: null,
        cacheWriteOffpeakPer1M: null,
        inputOffpeakPer1M: null,
        outputOffpeakPer1M: null,
        hasOffpeak: false,
        hasCache: false,
        modelRatio: null,
        offpeakModelRatio: null,
        completionRatio: null,
        cacheRatio: null,
        createCacheRatio: null,
        updatedAt: m.updated_at,
        evidenceIds: m.data.evidence_ids || [],
        rawModel: m,
        capabilityProfiles,
        capSummary,
        isOfficial: true,
        isChannelRef: false,
      });
    }

    list.sort(compareDefaultModelOrder);

    return list;
  }, [
    rawPrices,
    modelMap,
    models,
    sourceMap,
    aggregatedModelById,
    aggregatedModelByIdentity,
    catalogGroupsQuery.data?.items,
    locale,
    fxRate,
    fxRateDisplay,
    calendarsById,
  ]);

  const officialRows = React.useMemo(
    () => allParsedRows.filter((r) => r.isOfficial),
    [allParsedRows],
  );
  const channelRows = React.useMemo(
    () => allParsedRows.filter((r) => r.isChannelRef),
    [allParsedRows],
  );
  const allRows = viewScope === 'channel' ? channelRows : officialRows;

  const detailRow = React.useMemo(
    () => (detailRowKey ? allRows.find((r) => r.key === detailRowKey) ?? null : null),
    [allRows, detailRowKey],
  );

  const searchQuery = search.trim().toLowerCase();

  const matchesRow = React.useCallback(
    (
      r: IdentifiedModelRow,
      omit?: 'source' | 'publisher' | 'currency' | 'feature',
    ): boolean => {
      if (omit !== 'source' && sourceFilter !== 'all' && r.sourceId !== sourceFilter) {
        return false;
      }
      if (omit !== 'publisher' && publisherFilter !== 'all' && r.publisherKey !== publisherFilter) {
        return false;
      }
      if (omit !== 'currency' && currencyFilter !== 'all' && r.currency !== currencyFilter) {
        return false;
      }
      if (omit !== 'feature') {
        if (featureFilter === 'active' && r.isLegacy) return false;
        if (featureFilter === 'legacy' && !r.isLegacy) return false;
        if (featureFilter === 'specs' && !r.capSummary.hasSpecs) return false;
        if (featureFilter === 'performance' && !r.capSummary.hasPerformance) return false;
        if (featureFilter === 'offpeak' && !r.hasOffpeak) return false;
        if (featureFilter === 'cache' && !r.hasCache) return false;
      }

      if (!searchQuery) return true;
      return (
        r.officialId.toLowerCase().includes(searchQuery) ||
        Boolean(r.displayName && r.displayName.toLowerCase().includes(searchQuery)) ||
        Boolean(r.legacySearchText && r.legacySearchText.includes(searchQuery)) ||
        ((searchQuery === '旧' || searchQuery === 'legacy') && r.isLegacy) ||
        r.publisherSearchText.includes(searchQuery) ||
        r.sourceSearchText.includes(searchQuery) ||
        r.currency.toLowerCase().includes(searchQuery)
      );
    },
    [sourceFilter, publisherFilter, currencyFilter, featureFilter, searchQuery],
  );

  // Cross-filtered Sources with counts
  const sourceOptions = React.useMemo(() => {
    const counts = new Map<string, number>();
    for (const row of allRows) {
      if (!matchesRow(row, 'source')) continue;
      counts.set(row.sourceId, (counts.get(row.sourceId) || 0) + 1);
    }
    if (sourceFilter !== 'all' && !counts.has(sourceFilter)) {
      counts.set(sourceFilter, 0);
    }
    const opts = Array.from(counts.entries()).map(([id, count]) => {
      const rawName = sourceMap.get(id)?.data.name || id;
      const name = localizeSourceName(id, rawName, locale);
      const zhName = localizeSourceName(id, rawName, 'zh');
      const enName = localizeSourceName(id, rawName, 'en');
      return {
        value: id,
        label: `${name} (${count})`,
        searchText: `${id} ${rawName} ${zhName} ${enName}`,
        count,
      };
    });
    opts.sort((a, b) => compareSourceOrder(a.value, b.value));
    return [
      {
        value: 'all',
        label:
          viewScope === 'channel'
            ? tr('全部参考源', 'All Reference Sources')
            : tr('全部价格源', 'All Official Sources'),
        searchText: 'all 全部价格源 全部参考源 all sources',
      },
      ...opts,
    ];
  }, [allRows, matchesRow, sourceFilter, sourceMap, locale, tr, viewScope]);

  // Cross-filtered Publishers with counts (keyed by language-invariant publisherKey)
  const publisherOptions = React.useMemo(() => {
    const counts = new Map<string, number>();
    const metaByKey = new Map<string, { label: string; searchText: string }>();
    for (const row of allRows) {
      if (!metaByKey.has(row.publisherKey)) {
        metaByKey.set(row.publisherKey, {
          label: row.publisherName,
          searchText: row.publisherSearchText,
        });
      }
      if (!matchesRow(row, 'publisher')) continue;
      counts.set(row.publisherKey, (counts.get(row.publisherKey) || 0) + 1);
    }
    if (publisherFilter !== 'all' && !counts.has(publisherFilter)) {
      counts.set(publisherFilter, 0);
    }
    const opts = Array.from(counts.entries()).map(([key, count]) => {
      const meta = metaByKey.get(key);
      const displayName = meta?.label || localizePublisherName(key, locale);
      return {
        value: key,
        label: `${displayName} (${count})`,
        searchText: meta?.searchText || `${key} ${displayName}`,
        count,
      };
    });
    opts.sort((a, b) => compareSourceOrder(a.value, b.value));
    return [
      { value: 'all', label: tr('全部厂商', 'All Vendors'), searchText: 'all 全部厂商 all vendors' },
      ...opts,
    ];
  }, [allRows, matchesRow, publisherFilter, locale, tr]);

  // Cross-filtered Currencies with counts
  const currencyOptions = React.useMemo(() => {
    let usd = 0;
    let cny = 0;
    for (const row of allRows) {
      if (!matchesRow(row, 'currency')) continue;
      if (row.currency === 'USD') usd += 1;
      else if (row.currency === 'CNY') cny += 1;
    }
    return [
      { value: 'all', label: tr('全部币种', 'All Currencies') },
      { value: 'USD', label: tr(`美元 USD (${usd})`, `USD (${usd})`) },
      { value: 'CNY', label: tr(`人民币 CNY (${cny})`, `CNY (${cny})`) },
    ];
  }, [allRows, matchesRow, tr]);

  const sortOptions = React.useMemo(
    () => [
      { value: 'default' as const, label: tr('默认排序', 'Default Sort') },
      { value: 'released_at' as const, label: tr('按发布时间排序', 'Sort by Release Date') },
      { value: 'name' as const, label: tr('按模型名称排序', 'Sort by Model Name') },
      { value: 'context_window' as const, label: tr('按上下文窗口排序', 'Sort by Context Window') },
      { value: 'max_output_tokens' as const, label: tr('按最大输出排序', 'Sort by Max Output') },
      { value: 'input' as const, label: tr('按输入价格排序', 'Sort by Input Price') },
      { value: 'output' as const, label: tr('按输出价格排序', 'Sort by Output Price') },
      { value: 'cache_read' as const, label: tr('按缓存读价格排序', 'Sort by Cache Read') },
      { value: 'cache_write' as const, label: tr('按缓存写价格排序', 'Sort by Cache Write') },
    ],
    [tr],
  );

  // Filtering & Sorting
  const filteredRows = React.useMemo(() => {
    const matched = allRows.filter((r) => matchesRow(r));

    if (sortField === 'released_at') {
      const dir = sortDirection === 'desc' ? -1 : 1;
      return [...matched].sort((a, b) => {
        const ka = normalizeReleaseSortKey(a.releasedAt);
        const kb = normalizeReleaseSortKey(b.releasedAt);
        // Unknown release dates stay at the bottom regardless of asc/desc.
        if (!ka && !kb) return compareDefaultModelOrder(a, b);
        if (!ka) return 1;
        if (!kb) return -1;
        const cmp = ka.localeCompare(kb);
        if (cmp !== 0) return cmp * dir;
        return compareDefaultModelOrder(a, b);
      });
    }

    if (sortField === 'name') {
      const dir = sortDirection === 'asc' ? 1 : -1;
      return [...matched].sort((a, b) => {
        const cmp = a.officialId.localeCompare(b.officialId, undefined, {
          numeric: true,
          sensitivity: 'base',
        });
        if (cmp !== 0) return cmp * dir;
        return compareDefaultModelOrder(a, b);
      });
    }

    if (sortField === 'context_window' || sortField === 'max_output_tokens') {
      const dir = sortDirection === 'asc' ? 1 : -1;
      const pickSpec = (row: IdentifiedModelRow): number | null =>
        sortField === 'context_window'
          ? row.capSummary.contextWindow
          : row.capSummary.maxOutputTokens;
      return [...matched].sort((a, b) => {
        const valA = pickSpec(a);
        const valB = pickSpec(b);
        // Unknown spec values stay at the bottom; never treated as zero.
        if (valA === null && valB === null) return compareDefaultModelOrder(a, b);
        if (valA === null) return 1;
        if (valB === null) return -1;
        if (valA !== valB) return (valA - valB) * dir;
        return compareDefaultModelOrder(a, b);
      });
    }

    if (
      sortField === 'input' ||
      sortField === 'output' ||
      sortField === 'cache_read' ||
      sortField === 'cache_write'
    ) {
      const dir = sortDirection === 'asc' ? 1 : -1;
      const pickRate = (row: IdentifiedModelRow): number | null => {
        if (sortField === 'input') return row.inputPer1M;
        if (sortField === 'output') return row.outputPer1M;
        if (sortField === 'cache_read') return row.cacheReadPer1M;
        return row.cacheWritePer1M;
      };
      const toUsdEquiv = (row: IdentifiedModelRow, raw: number): number =>
        row.currency === 'CNY' ? raw / fxRate : raw;

      return [...matched].sort((a, b) => {
        const valA = pickRate(a);
        const valB = pickRate(b);
        // Unset / unknown values are NEVER treated as zero; always place them after priced rows
        if (valA === null && valB === null) return compareDefaultModelOrder(a, b);
        if (valA === null) return 1;
        if (valB === null) return -1;
        const usdA = toUsdEquiv(a, valA);
        const usdB = toUsdEquiv(b, valB);
        if (usdA !== usdB) return (usdA - usdB) * dir;
        return compareDefaultModelOrder(a, b);
      });
    }

    if (!searchQuery || searchQuery === '旧' || searchQuery === 'legacy') {
      return matched;
    }

    const rankMatch = (r: IdentifiedModelRow): number => {
      const id = r.officialId.toLowerCase();
      if (id === searchQuery) return 0;
      if (id.startsWith(searchQuery)) return 1;
      const tail = id.includes('/') ? id.slice(id.lastIndexOf('/') + 1) : id;
      if (tail === searchQuery) return 2;
      if (tail.startsWith(searchQuery)) return 3;
      if (id.includes(searchQuery)) return 4;
      return 5;
    };

    return [...matched].sort(
      (a, b) => rankMatch(a) - rankMatch(b) || compareDefaultModelOrder(a, b),
    );
  }, [allRows, matchesRow, searchQuery, sortField, sortDirection, fxRate]);

  // Overview counts & single-source-of-truth feature tiles
  const sourceCount = new Set(allRows.map((r) => r.sourceId)).size;
  const publisherCount = new Set(allRows.map((r) => r.publisherKey)).size;

  const statTiles = React.useMemo<StatTile<FeatureFilter>[]>(() => {
    let total = 0;
    let active = 0;
    let legacy = 0;
    let specs = 0;
    let performance = 0;
    let offpeak = 0;
    let cache = 0;
    for (const row of allRows) {
      if (!matchesRow(row, 'feature')) continue;
      total += 1;
      if (row.isLegacy) legacy += 1;
      else active += 1;
      if (row.capSummary.hasSpecs) specs += 1;
      if (row.capSummary.hasPerformance) performance += 1;
      if (row.hasOffpeak) offpeak += 1;
      if (row.hasCache) cache += 1;
    }
    return [
      {
        key: 'all',
        label:
          viewScope === 'channel'
            ? tr('全部参考条目', 'All Reference Quotes')
            : tr('全部官方模型', 'All Official Models'),
        count: total,
        tone: 'neutral',
      },
      {
        key: 'active',
        label: tr('现行在售', 'Active Official'),
        count: active,
        tone: 'accent',
      },
      {
        key: 'specs',
        label: tr('含规格能力', 'With Specs'),
        count: specs,
        tone: 'success',
      },
      {
        key: 'performance',
        label: tr('含性能数据', 'With Performance'),
        count: performance,
        tone: 'neutral',
      },
      {
        key: 'legacy',
        label: tr('历史旧版模型', 'Legacy Models'),
        count: legacy,
        tone: 'neutral',
      },
      {
        key: 'offpeak',
        label: tr('含分时/谷时优惠', 'Off-Peak Discount'),
        count: offpeak,
        tone: 'success',
      },
      {
        key: 'cache',
        label: tr('含缓存优惠', 'Cache Discount'),
        count: cache,
        tone: 'neutral',
      },
    ];
  }, [allRows, matchesRow, tr, viewScope]);

  const priceSortDims: Array<{
    field: 'input' | 'output' | 'cache_read' | 'cache_write';
    label: string;
  }> = [
    { field: 'input', label: tr('输入', 'In') },
    { field: 'output', label: tr('输出', 'Out') },
    { field: 'cache_read', label: tr('缓存读', 'Read') },
    { field: 'cache_write', label: tr('缓存写', 'Write') },
  ];

  const columns: ColumnsType<IdentifiedModelRow> = [
    {
      title: (
        <button
          type="button"
          className={`${styles['th-sort-btn']} ${sortField === 'name' ? styles['th-sort-active'] : ''}`}
          onClick={() => toggleHeaderSort('name')}
          title={tr('点击按模型名称升序/降序切换', 'Click to sort by model name')}
        >
          <span>{tr('模型名称 / 标识', 'Model Name / ID')}</span>
          <span className={styles['th-sort-arrow']}>
            {sortField === 'name' ? (
              sortDirection === 'asc' ? (
                <ArrowUpOutlined />
              ) : (
                <ArrowDownOutlined />
              )
            ) : (
              '↕'
            )}
          </span>
        </button>
      ),
      key: 'model',
      width: '22%',
      render: (_, record) => (
        <div className={styles['model-cell']}>
          <div className={styles['model-cell-icon']}>
            <LobeIcon
              name={record.publisherId}
              modelId={record.officialId}
              size={20}
              hideIfUnknown
            />
          </div>
          <div className={styles['model-text']}>
            <span className={styles['model-name']}>
              <Tooltip title={record.officialId} placement="topLeft">
                <span
                  className={`${styles['model-name-text']} ${record.isLegacy ? styles['model-name-legacy'] : ''}`}
                >
                  {record.officialId}
                </span>
              </Tooltip>
              {record.isLegacy && (
                <Tooltip
                  title={
                    <div>
                      <div>
                        {tr(
                          '此模型官方现行价格表已不再提供，此处保留其历史参考定价',
                          'No longer listed on the current official pricing page; historical reference price retained',
                        )}
                      </div>
                      {record.legacyNote && (
                        <div style={{ opacity: 0.82, marginTop: 2, fontSize: 12 }}>
                          {record.legacyNote}
                        </div>
                      )}
                    </div>
                  }
                >
                  <span className={styles['legacy-badge']}>{tr('旧', 'Legacy')}</span>
                </Tooltip>
              )}
              <CopyButton text={record.officialId} label={tr('复制模型标识', 'Copy model ID')} />
              {record.specialRuleDisplay && (
                <Tag size="small" tone="success">
                  {record.specialRuleDisplay}
                </Tag>
              )}
            </span>
          </div>
        </div>
      ),
    },
    {
      title: (
        <button
          type="button"
          className={`${styles['th-sort-btn']} ${sortField === 'released_at' ? styles['th-sort-active'] : ''}`}
          onClick={() => toggleHeaderSort('released_at')}
          title={tr('点击按发布时间降序/升序切换', 'Click to sort by release date')}
        >
          <span>{tr('发布时间', 'Released')}</span>
          <span className={styles['th-sort-arrow']}>
            {sortField === 'released_at' ? (
              sortDirection === 'asc' ? (
                <ArrowUpOutlined />
              ) : (
                <ArrowDownOutlined />
              )
            ) : (
              '↕'
            )}
          </span>
        </button>
      ),
      key: 'releasedAt',
      width: '9%',
      render: (_, record) =>
        record.releasedAt ? (
          <code className={styles['release-date']}>{record.releasedAt}</code>
        ) : (
          <span className={styles['release-date-empty']}>—</span>
        ),
    },
    {
      title: tr('所属厂商', 'Vendor'),
      key: 'publisher',
      width: '10%',
      render: (_, record) => (
        <span className={styles['vendor-capsule']}>
          <LobeIcon
            name={record.publisherId}
            modelId={record.officialId}
            size={13}
            hideIfUnknown
          />
          <span>{record.publisherName}</span>
        </span>
      ),
    },
    {
      title: tr('来源', 'Source'),
      key: 'source',
      width: '10%',
      render: (_, record) => (
        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 13, color: 'var(--fg-2)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', maxWidth: '100%' }}>
          <LobeIcon name={record.sourceId} size={15} hideIfUnknown />
          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>{record.sourceName}</span>
        </span>
      ),
    },
    {
      title: (
        <div className={styles['price-th-wrap']}>
          <span>{tr('规格与能力', 'Specs & Speed')}</span>
          <div className={styles['price-th-pills']} role="group" aria-label={tr('按规格排序', 'Sort by specs')}>
            {(
              [
                { field: 'context_window' as const, label: tr('上下文', 'Ctx') },
                { field: 'max_output_tokens' as const, label: tr('输出', 'Out') },
              ]
            ).map(({ field, label }) => {
              const active = sortField === field;
              return (
                <button
                  key={field}
                  type="button"
                  className={`${styles['price-th-pill']} ${active ? styles['price-th-pill-active'] : ''}`}
                  onClick={() => toggleHeaderSort(field)}
                  title={tr(`点击按${label}上限排序`, `Click to sort by ${label}`)}
                >
                  <span>{label}</span>
                  {active && <span>{sortDirection === 'asc' ? '↑' : '↓'}</span>}
                </button>
              );
            })}
          </div>
        </div>
      ),
      key: 'specs',
      width: '15%',
      render: (_, record) => {
        const s = record.capSummary;
        if (s.fieldCount === 0) {
          return <span className={styles['release-date-empty']}>—</span>;
        }
        const ctxCompact =
          s.contextWindow !== null
            ? formatTokenCount(s.contextWindow, { compact: true })
            : s.contextWindowRaw || null;
        const outCompact =
          s.maxOutputTokens !== null
            ? formatTokenCount(s.maxOutputTokens, { compact: true })
            : s.maxOutputTokensRaw || null;
        const chips: React.ReactNode[] = [];
        if (s.reasoning === true || (s.reasoningEffort && s.reasoningEffort.length > 0)) {
          const effortTip = s.reasoningEffort?.length
            ? `${tr('思考档位', 'Efforts')}: ${s.reasoningEffort.join(', ')}${s.reasoningDefault ? ` (${tr('默认', 'default')}: ${s.reasoningDefault})` : ''}`
            : tr('支持推理 / 思考', 'Supports reasoning');
          chips.push(
            <Tooltip key="reasoning" title={effortTip}>
              <span className={styles['spec-chip']}>{tr('推理', 'Reasoning')}</span>
            </Tooltip>,
          );
        }
        if (s.functionCalling === true) {
          chips.push(
            <span key="tools" className={styles['spec-chip']}>
              {tr('工具', 'Tools')}
            </span>,
          );
        }
        if (s.imageInput === true) {
          chips.push(
            <span key="vision" className={styles['spec-chip']}>
              {tr('视觉', 'Vision')}
            </span>,
          );
        }
        if (s.structuredOutputs === true) {
          chips.push(
            <span key="struct" className={styles['spec-chip']}>
              {tr('结构化', 'JSON')}
            </span>,
          );
        }
        if (s.performanceSnippet) {
          const isOfficialPeak =
            s.performanceSnippet.kind === 'official_peak' ||
            s.performanceSnippet.kind === 'multiplier';
          chips.push(
            <Tooltip
              key="perf"
              title={`${isOfficialPeak ? tr('官方口径', 'Official') : tr('实测基准', 'Benchmark')}${s.performanceSnippet.providerId ? ` · ${s.performanceSnippet.providerId}` : ''}`}
            >
              <span
                className={`${styles['spec-chip']} ${isOfficialPeak ? styles['spec-chip-perf-official'] : styles['spec-chip-perf']}`}
              >
                {s.performanceSnippet.label}
              </span>
            </Tooltip>,
          );
        }
        return (
          <div className={styles['specs-cell']}>
            {(ctxCompact || outCompact) && (
              <div className={styles['specs-limits']}>
                {ctxCompact && (
                  <Tooltip
                    title={`${tr('上下文窗口', 'Context Window')}: ${s.contextWindow !== null ? formatTokenCount(s.contextWindow) : ctxCompact}`}
                  >
                    <span className={styles['specs-limit-pill']}>
                      <span className={styles['specs-limit-k']}>{tr('上', 'Ctx')}</span>
                      <span className={styles['specs-limit-v']}>{ctxCompact}</span>
                    </span>
                  </Tooltip>
                )}
                {outCompact && (
                  <Tooltip
                    title={`${tr('最大输出 Token', 'Max Output Tokens')}: ${s.maxOutputTokens !== null ? formatTokenCount(s.maxOutputTokens) : outCompact}`}
                  >
                    <span className={styles['specs-limit-pill']}>
                      <span className={styles['specs-limit-k']}>{tr('出', 'Out')}</span>
                      <span className={styles['specs-limit-v']}>{outCompact}</span>
                    </span>
                  </Tooltip>
                )}
              </div>
            )}
            {chips.length > 0 && <div className={styles['specs-badges']}>{chips}</div>}
          </div>
        );
      },
    },
    {
      title: (
        <div className={styles['price-th-wrap']}>
          <span>{tr('单价明细 (每 1M Tokens)', 'Unit Prices (per 1M Tokens)')}</span>
          <div
            className={styles['price-th-pills']}
            role="group"
            aria-label={tr('按四种价格排序', 'Sort by 4 price dimensions')}
          >
            {priceSortDims.map(({ field, label }) => {
              const active = sortField === field;
              return (
                <button
                  key={field}
                  type="button"
                  className={`${styles['price-th-pill']} ${active ? styles['price-th-pill-active'] : ''}`}
                  onClick={() => toggleHeaderSort(field)}
                  title={tr(
                    `点击按${label}价格升序/降序切换`,
                    `Click to sort by ${label} price`,
                  )}
                >
                  <span>{label}</span>
                  {active && (
                    <span>
                      {sortDirection === 'asc' ? '↑' : '↓'}
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        </div>
      ),
      key: 'prices',
      width: '27%',
      render: (_, record) => {
        if (!record.hasPrice) {
          return (
            <span className={styles['no-price-hint']}>
              {tr('暂无价格记录（点击详情查看规格）', 'No price yet (open details for specs)')}
            </span>
          );
        }
        if (!record.hasOffpeak) {
          return (
            <FourPriceRow
              input={record.inputPer1M}
              output={record.outputPer1M}
              cacheRead={record.cacheReadPer1M}
              cacheWrite={record.cacheWritePer1M}
              currency={record.currency}
              locale={locale}
            />
          );
        }
        return (
          <div className={styles['tier-rows']}>
            <FourPriceRow
              tierIndex={1}
              timeLabel={record.peakSummary || tr('高峰时段', 'Peak hours')}
              input={record.inputPer1M}
              output={record.outputPer1M}
              cacheRead={record.cacheReadPer1M}
              cacheWrite={record.cacheWritePer1M}
              currency={record.currency}
              locale={locale}
            />
            <FourPriceRow
              tierIndex={2}
              timeLabel={record.offpeakSummary || tr('其余时段', 'Off-peak hours')}
              isOffpeak
              input={record.inputOffpeakPer1M ?? record.inputPer1M}
              output={record.outputOffpeakPer1M ?? record.outputPer1M}
              cacheRead={record.cacheReadOffpeakPer1M ?? record.cacheReadPer1M}
              cacheWrite={record.cacheWriteOffpeakPer1M ?? record.cacheWritePer1M}
              currency={record.currency}
              locale={locale}
            />
          </div>
        );
      },
    },
    {
      title: tr('操作', 'Actions'),
      key: 'actions',
      align: 'right',
      width: '7%',
      render: (_, record) => (
        <Button
          size="small"
          type="text"
          style={{ whiteSpace: 'nowrap', paddingInline: 4 }}
          icon={<EyeOutlined />}
          onClick={() => setDetailRowKey(record.key)}
        >
          {tr('详情', 'Details')}
        </Button>
      ),
    },
  ];

  const handleRefresh = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['sources'] }),
      queryClient.invalidateQueries({ queryKey: ['models'] }),
      queryClient.invalidateQueries({ queryKey: ['prices'] }),
      queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
      queryClient.invalidateQueries({ queryKey: ['exchange-rate'] }),
    ]);
    toast.success(tr('模型与价格数据已刷新', 'Models and pricing data refreshed'));
  };

  const isFetching =
    sourcesQuery.isFetching ||
    modelsQuery.isFetching ||
    pricesQuery.isFetching ||
    catalogGroupsQuery.isFetching;

  if (sourcesQuery.isError || modelsQuery.isError || pricesQuery.isError) {
    return (
      <LoadFailure
        title={tr('读取官方模型列表失败', 'Failed to load official model pricing')}
        error={sourcesQuery.error || modelsQuery.error || pricesQuery.error}
        onRetry={handleRefresh}
      />
    );
  }

  return (
    <div className={`terminal-page ${styles['workbench']}`}>
      <PageHeader
        title={
          viewScope === 'channel'
            ? tr('集合商与渠道参考价', 'Aggregator & Channel Reference Prices')
            : tr('官方模型列表', 'Official Model Pricing')
        }
        subtitle={
          viewScope === 'channel'
            ? tr(
                `覆盖 ${sourceCount} 个参考来源、${publisherCount} 个模型品牌 · 仅供横向比价参考，不参与官方标准命名与官方基准定价`,
                `Covers ${sourceCount} reference sources across ${publisherCount} model brands · For cross-channel comparison only; excluded from official naming & baseline pricing`,
              )
            : tr(
                `覆盖 ${sourceCount} 个官方价格源、${publisherCount} 个原厂品牌 · 按行展示输入、输出与缓存读写单价，分时模型自动展开时段明细`,
                `Covers ${sourceCount} official sources across ${publisherCount} first-party brands · Input, output & cache read/write pricing with automatic time-of-use tier expansion`,
              )
        }
        extra={
          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            {viewScope === 'official' ? (
              <Button onClick={() => handleSwitchScope('channel')}>
                {tr(
                  `查看集合商参考价 (${channelRows.length})`,
                  `Aggregator Reference (${channelRows.length})`,
                )}
              </Button>
            ) : (
              <Button type="primary" ghost onClick={() => handleSwitchScope('official')}>
                {tr(
                  `返回官方模型列表 (${officialRows.length})`,
                  `Back to Official Models (${officialRows.length})`,
                )}
              </Button>
            )}
          </div>
        }
      />

      <StatTiles
        tiles={statTiles}
        selected={featureFilter}
        onSelect={setFeatureFilter}
        ariaLabel={tr('筛选模型状态与计费特性', 'Filter models by status and pricing features')}
      />

      <Toolbar className={styles['toolbar']}>
        <div className={styles['filters-row']}>
          <SearchInput
            label={tr('搜索模型', 'Search models')}
            placeholder={tr(
              '搜索模型名称 / 厂商 / 来源...',
              'Search model ID / vendor / source...',
            )}
            value={search}
            onChange={setSearch}
            className={styles['search']}
          />

          <Select
            value={sourceFilter}
            onChange={setSourceFilter}
            options={sourceOptions}
            className={styles['filter-select-lg']}
            placeholder={tr('筛选价格来源', 'Filter by source')}
            showSearch
            filterOption={(input, option) =>
              (option?.searchText ?? option?.label ?? '')
                .toLowerCase()
                .includes(input.toLowerCase())
            }
          />

          <Select
            value={publisherFilter}
            onChange={setPublisherFilter}
            options={publisherOptions}
            className={styles['filter-select']}
            placeholder={tr('筛选厂商', 'Filter by vendor')}
            showSearch
            filterOption={(input, option) =>
              (option?.searchText ?? option?.label ?? '')
                .toLowerCase()
                .includes(input.toLowerCase())
            }
          />

          <Select
            value={currencyFilter}
            onChange={setCurrencyFilter}
            className={styles['filter-select']}
            options={currencyOptions}
          />

          <Select
            value={sortField}
            onChange={(nextField) => {
              setSortField(nextField);
              if (
                nextField === 'released_at' ||
                nextField === 'context_window' ||
                nextField === 'max_output_tokens'
              ) {
                setSortDirection('desc');
              } else {
                setSortDirection('asc');
              }
            }}
            className={styles['sort-select']}
            options={sortOptions}
          />

          {sortField !== 'default' && (
            <Segmented
              size="middle"
              value={sortDirection}
              onChange={(val) => setSortDirection(val as SortDirection)}
              options={[
                { value: 'asc', label: tr('升序 ↑', 'Asc ↑') },
                { value: 'desc', label: tr('降序 ↓', 'Desc ↓') },
              ]}
            />
          )}
        </div>

        <div style={{ color: 'var(--meta)', fontSize: 13 }}>
          {isEn ? (
            <>
              Matched <strong>{filteredRows.length}</strong> / {allRows.length} models
            </>
          ) : (
            <>
              已匹配 <strong>{filteredRows.length}</strong> / {allRows.length} 个模型
            </>
          )}
        </div>
      </Toolbar>

      <div data-tour="pricing-table" className={styles['pricing-table']}>
        <Table<IdentifiedModelRow>
          className="data-table"
          tableLayout="fixed"
          columns={columns}
          dataSource={filteredRows}
          rowKey="key"
          loading={isFetching}
          pagination={{
            pageSize: 25,
            showSizeChanger: true,
            pageSizeOptions: ['15', '25', '50', '100', '200'],
            showTotal: (total, range) =>
              tr(
                `显示 ${range[0]} - ${range[1]} / 共 ${total} 个模型`,
                `Showing ${range[0]}–${range[1]} of ${total} models`,
              ),
          }}
          locale={{
            emptyText: (
              <EmptyState
                title={tr('暂无匹配的模型记录', 'No matching model records')}
                description={tr(
                  '请尝试调整搜索关键词或清空厂商/来源筛选条件',
                  'Try adjusting your search keywords or clearing vendor/source filters',
                )}
              >
                <Button
                  onClick={() => {
                    setSearch('');
                    setSourceFilter('all');
                    setPublisherFilter('all');
                    setCurrencyFilter('all');
                    setFeatureFilter('all');
                    setSortField('default');
                    setSortDirection('asc');
                  }}
                >
                  {tr('重置所有筛选', 'Reset All Filters')}
                </Button>
              </EmptyState>
            ),
          }}
        />
      </div>

      {/* Model Detail Drawer */}
      <AppDrawer
        open={Boolean(detailRow)}
        onClose={() => setDetailRowKey(null)}
        title={
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            {detailRow && (
              <LobeIcon
                name={detailRow.publisherId}
                modelId={detailRow.officialId}
                size={22}
                hideIfUnknown
              />
            )}
            <span style={{ fontFamily: 'var(--font-mono)', whiteSpace: 'nowrap' }}>
              {detailRow?.officialId}
            </span>
            {detailRow && (
              <CopyButton
                text={detailRow.officialId}
                label={tr('复制模型标识', 'Copy model ID')}
              />
            )}
            {detailRow?.isLegacy && (
              <Tooltip
                title={
                  <div>
                    <div>
                      {tr(
                        '此模型官方现行价格表已不再提供，此处保留其历史参考定价',
                        'No longer listed on the current official pricing page; historical reference price retained',
                      )}
                    </div>
                    {detailRow.legacyNote && (
                      <div style={{ opacity: 0.82, marginTop: 2, fontSize: 12 }}>
                        {detailRow.legacyNote}
                      </div>
                    )}
                  </div>
                }
              >
                <span className={styles['legacy-badge']}>{tr('旧', 'Legacy')}</span>
              </Tooltip>
            )}
          </div>
        }
        width={780}
      >
        {detailRow && (
          <div className={styles['detail-stack']}>
            <div className={styles['detail-card']}>
              <div className={styles['detail-card-head']}>
                <h4>{tr('基本信息', 'Basic Information')}</h4>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 10, fontSize: 13 }}>
                <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <span style={{ color: 'var(--meta)' }}>
                    {tr('模型作者: ', 'Model Author: ')}
                  </span>
                  <LobeIcon
                    name={detailRow.publisherId}
                    modelId={detailRow.officialId}
                    size={15}
                    hideIfUnknown
                  />
                  <Tag tone="neutral">{detailRow.publisherName}</Tag>
                </div>
                <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <span style={{ color: 'var(--meta)' }}>
                    {tr('数据来源: ', 'Source: ')}
                  </span>
                  <LobeIcon name={detailRow.sourceId} size={15} hideIfUnknown />
                  <span>{detailRow.sourceName}</span>
                </div>
                {detailRow.hasPrice && (
                  <>
                    <div>
                      <span style={{ color: 'var(--meta)' }}>
                        {tr('计费币种: ', 'Currency: ')}
                      </span>
                      <code>{detailRow.currency}</code>
                      {detailRow.currency === 'CNY' && (
                        <span style={{ marginLeft: 6, color: 'var(--muted)', fontSize: 12 }}>
                          {tr(`(汇率 1 USD = ${fxRateDisplay} CNY)`, `(FX 1 USD = ${fxRateDisplay} CNY)`)}
                        </span>
                      )}
                    </div>
                    <div>
                      <span style={{ color: 'var(--meta)' }}>
                        {tr('价格性质: ', 'Price Basis: ')}
                      </span>
                      <span>
                        {detailRow.rawPrice?.data.basis === 'official'
                          ? tr('官方直连标准价', 'Official Direct Price')
                          : tr('聚合渠道公布价', 'Aggregator Channel Price')}
                      </span>
                    </div>
                  </>
                )}
                <div>
                  <span style={{ color: 'var(--meta)' }}>
                    {tr('在售状态: ', 'Catalog Status: ')}
                  </span>
                  <span>
                    {detailRow.isLegacy
                      ? tr('历史归档参考', 'Historical Archive')
                      : tr('现行官方在售', 'Active Official')}
                  </span>
                </div>
                <div>
                  <span style={{ color: 'var(--meta)' }}>
                    {tr('发布时间: ', 'Release Date: ')}
                  </span>
                  <span>
                    {detailRow.releasedAt ? (
                      <code className={styles['release-date']}>{detailRow.releasedAt}</code>
                    ) : (
                      tr('未记录', 'Unknown')
                    )}
                  </span>
                </div>
                {detailRow.updatedAt && (
                  <div>
                    <span style={{ color: 'var(--meta)' }}>
                      {tr('更新时间: ', 'Last Updated: ')}
                    </span>
                    <span>{formatShortTime(detailRow.updatedAt)}</span>
                  </div>
                )}
                {detailRow.isLegacy && (
                  <div style={{ gridColumn: 'span 2', color: 'var(--muted)', fontSize: 12 }}>
                    <span style={{ color: 'var(--meta)' }}>
                      {tr('历史归档说明: ', 'Legacy Archive Note: ')}
                    </span>
                    <span>
                      {detailRow.legacyNote ||
                        tr(
                          '官方现行价格表已不再提供，此处保留其历史参考定价',
                          'No longer listed on the current official pricing page; historical reference price retained',
                        )}
                    </span>
                  </div>
                )}
              </div>
            </div>

            {!detailRow.hasPrice ? (
              <Notice
                tone="info"
                title={tr('该模型暂无官方价格记录', 'No Official Price Recorded Yet')}
                detail={tr(
                  '未知价格不会视为零；下方展示已核实的模型规格与性能参数。',
                  'Unknown price is never treated as zero; verified specs and performance metrics are shown below.',
                )}
              />
            ) : (
              <>
            <div className={styles['detail-card']}>
              <div className={styles['detail-card-head']}>
                <h4>{tr('官方定价详情 (每 1M Tokens)', 'Official Pricing (per 1M Tokens)')}</h4>
                {detailRow.specialRuleDisplay && (
                  <Tag tone="success">{detailRow.specialRuleDisplay}</Tag>
                )}
              </div>
              <div className={styles['price-grid']}>
                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('标准输入单价 (Input)', 'Input Price')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.inputOffpeakPer1M !== null
                      ? `${tr('峰', 'Peak')} ${formatPriceCell(detailRow.inputPer1M, detailRow.currency, locale)}`
                      : formatPriceCell(detailRow.inputPer1M, detailRow.currency, locale)}
                  </span>
                  {detailRow.inputOffpeakPer1M !== null ? (
                    <span className={styles['price-box-sub']} style={{ color: 'var(--success)', fontWeight: 600 }}>
                      {tr('谷', 'Off-peak')}{' '}
                      {formatPriceCell(detailRow.inputOffpeakPer1M, detailRow.currency, locale)}
                    </span>
                  ) : detailRow.currency === 'CNY' && detailRow.inputPer1M !== null && detailRow.inputPer1M > 0 ? (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      ≈ ${formatCleanDecimal(detailRow.inputPer1M / fxRate)} / 1M
                    </span>
                  ) : (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      {tr('提示词输入计费单价', 'Standard prompt input rate')}
                    </span>
                  )}
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('标准输出单价 (Output)', 'Output Price')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.outputPer1M === null
                      ? tr('无独立输出计费', 'Input-only model')
                      : detailRow.outputOffpeakPer1M !== null
                        ? `${tr('峰', 'Peak')} ${formatPriceCell(detailRow.outputPer1M, detailRow.currency, locale)}`
                        : formatPriceCell(detailRow.outputPer1M, detailRow.currency, locale)}
                  </span>
                  {detailRow.outputOffpeakPer1M !== null ? (
                    <span className={styles['price-box-sub']} style={{ color: 'var(--success)', fontWeight: 600 }}>
                      {tr('谷', 'Off-peak')}{' '}
                      {formatPriceCell(detailRow.outputOffpeakPer1M, detailRow.currency, locale)}
                    </span>
                  ) : detailRow.outputPer1M === null ? (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      {tr('向量/重排模型仅按输入计费', 'Embedding / rerank models bill input only')}
                    </span>
                  ) : detailRow.currency === 'CNY' && detailRow.outputPer1M > 0 ? (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      ≈ ${formatCleanDecimal(detailRow.outputPer1M / fxRate)} / 1M
                    </span>
                  ) : (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      {tr('补全与思考输出计费单价', 'Completion & reasoning output rate')}
                    </span>
                  )}
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('缓存读取单价 (Cache Read)', 'Cache Read Price')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.cacheReadPer1M === null
                      ? tr('未单独设价', 'Standard input rate')
                      : detailRow.cacheReadOffpeakPer1M !== null
                        ? `${tr('峰', 'Peak')} ${formatPriceCell(detailRow.cacheReadPer1M, detailRow.currency, locale)}`
                        : formatPriceCell(detailRow.cacheReadPer1M, detailRow.currency, locale)}
                  </span>
                  {detailRow.cacheReadOffpeakPer1M !== null ? (
                    <span className={styles['price-box-sub']} style={{ color: 'var(--success)', fontWeight: 600 }}>
                      {tr('谷', 'Off-peak')}{' '}
                      {formatPriceCell(detailRow.cacheReadOffpeakPer1M, detailRow.currency, locale)}
                    </span>
                  ) : (
                    <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                      {detailRow.cacheReadPer1M === null
                        ? tr('官方未单列缓存命中折扣，默认同输入价', 'No separate cache-hit discount published')
                        : tr('命中上下文缓存时收取', 'Charged on prompt cache hits')}
                    </span>
                  )}
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('缓存写入单价 (Cache Write)', 'Cache Write Price')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.cacheWritePer1M === null
                      ? tr('不额外加收', 'No extra fee')
                      : formatPriceCell(detailRow.cacheWritePer1M, detailRow.currency, locale)}
                  </span>
                  <span className={styles['price-box-label']} style={{ marginTop: 2 }}>
                    {detailRow.cacheWritePer1M === null
                      ? tr('官方未单列缓存创建费，按标准输入计', 'No separate cache creation surcharge')
                      : tr('写入上下文缓存时收取', 'Charged when creating prompt cache')}
                  </span>
                </div>
              </div>
            </div>

            <div className={styles['detail-card']}>
              <div className={styles['detail-card-head']}>
                <h4>{tr('New API 参考倍率', 'New API Reference Ratios')}</h4>
                <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                  <Tag tone="accent">
                    {tr('基准: $2.00 / 1M = 1.0x', 'Baseline: $2.00 / 1M = 1.0x')}
                  </Tag>
                  {detailRow.currency === 'CNY' && (
                    <Tag tone="neutral">
                      {tr(`按 1 USD = ${fxRateDisplay} CNY 折算`, `Converted @ 1 USD = ${fxRateDisplay} CNY`)}
                    </Tag>
                  )}
                  <CopyButton
                    text={JSON.stringify(
                      {
                        model: detailRow.officialId,
                        model_ratio: Number(detailRow.modelRatio ?? 0),
                        completion_ratio: Number(detailRow.completionRatio ?? 1),
                        ...(detailRow.cacheRatio !== null
                          ? { cache_ratio: Number(detailRow.cacheRatio) }
                          : {}),
                        ...(detailRow.createCacheRatio !== null
                          ? { create_cache_ratio: Number(detailRow.createCacheRatio) }
                          : {}),
                      },
                      null,
                      2,
                    )}
                    label={tr('复制 New API 倍率配置', 'Copy New API ratio JSON')}
                  />
                </div>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 12 }}>
                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('模型输入倍率 (Model Ratio)', 'Model Ratio (Input)')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.modelRatio ?? '0'}
                  </span>
                  {detailRow.offpeakModelRatio ? (
                    <span className={styles['price-box-sub']} style={{ color: 'var(--success)', fontWeight: 600 }}>
                      {tr(
                        `谷时优惠倍率: ${detailRow.offpeakModelRatio}`,
                        `Off-peak ratio: ${detailRow.offpeakModelRatio}`,
                      )}
                    </span>
                  ) : (
                    <span className={styles['price-box-label']}>
                      {detailRow.currency === 'CNY'
                        ? tr(
                            `人民币输入价折算美元后 ÷ $2.00`,
                            `CNY input converted to USD ÷ $2.00`,
                          )
                        : tr('输入美元单价 ÷ $2.00 基准', 'USD input price ÷ $2.00 baseline')}
                    </span>
                  )}
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('补全输出倍率 (Completion Ratio)', 'Completion Ratio (Output)')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.completionRatio ? `${detailRow.completionRatio}x` : '1x'}
                  </span>
                  <span className={styles['price-box-label']}>
                    {detailRow.outputPer1M === null
                      ? tr('仅输入计费模型默认补全倍率 1x', 'Default 1x for input-only models')
                      : tr('输出价格与输入价格之比', 'Output price divided by input price')}
                  </span>
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('缓存读取倍率 (Cache Ratio)', 'Cache Ratio (Read)')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.cacheRatio !== null
                      ? `${detailRow.cacheRatio}x`
                      : `1x (${tr('同输入', 'Standard')})`}
                  </span>
                  <span className={styles['price-box-label']}>
                    {detailRow.cacheRatio !== null
                      ? tr('命中缓存与输入价格之比', 'Cache read price divided by input price')
                      : tr('未单列缓存价时按 1x 输入计费', 'Defaults to 1x when no cache tier exists')}
                  </span>
                </div>

                <div className={styles['price-box']}>
                  <span className={styles['price-box-label']}>
                    {tr('缓存写入倍率 (Create Cache Ratio)', 'Create Cache Ratio (Write)')}
                  </span>
                  <span className={styles['price-box-val']}>
                    {detailRow.createCacheRatio !== null
                      ? `${detailRow.createCacheRatio}x`
                      : `1x (${tr('同输入', 'Standard')})`}
                  </span>
                  <span className={styles['price-box-label']}>
                    {detailRow.createCacheRatio !== null
                      ? tr('写入缓存与输入价格之比', 'Cache write price divided by input price')
                      : tr('未单列创建费时按 1x 输入计费', 'Defaults to 1x when no cache write fee exists')}
                  </span>
                </div>
              </div>
            </div>

            {detailRow.hasOffpeak && (
              <div className={styles['detail-card']} style={{ borderColor: 'var(--success)' }}>
                <div className={styles['detail-card-head']}>
                  <h4 style={{ color: 'var(--success)' }}>
                    {tr(
                      '分时计费时段与 New API 表达式',
                      'Time-of-Use Schedule & New API Expression',
                    )}
                  </h4>
                  <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                    {detailRow.holidayCalendarApplied && (
                      <Tag tone="success">
                        {tr(
                          `已编译 ${new Date().getFullYear()} 法定节假日排除`,
                          `${new Date().getFullYear()} Public Holidays Compiled`,
                        )}
                      </Tag>
                    )}
                    {detailRow.compiledTieredExpr && (
                      <CopyButton
                        text={detailRow.compiledTieredExpr}
                        label={tr('复制 New API 分时表达式', 'Copy New API tiered expression')}
                      />
                    )}
                  </div>
                </div>
                <div style={{ fontSize: 13, color: 'var(--fg-2)', lineHeight: 1.65 }}>
                  <div>
                    • <strong>{tr('高峰时段', 'Peak Hours')}</strong>
                    {tr('：', ': ')}
                    {detailRow.peakSummary || '08:00–22:00'}
                  </div>
                  <div>
                    • <strong>{tr('优惠时段', 'Off-Peak Hours')}</strong>
                    {tr('：', ': ')}
                    {detailRow.offpeakSummary || tr('其余时段', 'All other hours')}
                  </div>
                  {detailRow.calendarId && (
                    <div>
                      • <strong>{tr('关联节假日日历', 'Holiday Calendar')}</strong>
                      {tr('：', ': ')}
                      <code>{detailRow.calendarId}</code>
                      {calendarsById[detailRow.calendarId] && (
                        <span style={{ color: 'var(--muted)', marginLeft: 6 }}>
                          ({calendarsById[detailRow.calendarId].coverage_from} ~{' '}
                          {calendarsById[detailRow.calendarId].coverage_to})
                        </span>
                      )}
                    </div>
                  )}
                  {detailRow.scheduleSourceNote && (
                    <div style={{ fontSize: 12, color: 'var(--muted)', marginTop: 4 }}>
                      {tr('官方原文规则：', 'Source rule: ')}
                      {detailRow.scheduleSourceNote}
                    </div>
                  )}
                </div>
                {detailRow.compiledTieredExpr && (
                  <pre
                    style={{
                      fontSize: 11,
                      background: 'var(--surface-sunken)',
                      padding: 10,
                      borderRadius: 6,
                      margin: 0,
                      fontFamily: 'var(--font-mono)',
                      whiteSpace: 'pre-wrap',
                      wordBreak: 'break-all',
                    }}
                  >
                    {detailRow.compiledTieredExpr}
                  </pre>
                )}
              </div>
            )}

            {detailRow.extendedPricing &&
              (detailRow.extendedPricing.cache_write_1h?.amount ||
                (detailRow.extendedPricing.context_tiers?.length ?? 0) > 0) && (
                <div className={styles['detail-card']}>
                  <div className={styles['detail-card-head']}>
                    <h4>
                      {tr(
                        '扩展计价（1 小时缓存写 / 超长上下文阶梯）',
                        'Extended Pricing (1h Cache Write / Long-Context Tiers)',
                      )}
                    </h4>
                  </div>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 8, fontSize: 13 }}>
                    {detailRow.extendedPricing.cache_write_1h?.amount && (
                      <div>
                        <strong>{tr('1 小时缓存写入 (cache_write_1h)', '1h Cache Write')}</strong>
                        {tr('：', ': ')}
                        <code>
                          ${detailRow.extendedPricing.cache_write_1h.amount} / 1M tokens
                        </code>
                      </div>
                    )}
                    {(detailRow.extendedPricing.context_tiers?.length ?? 0) > 0 && (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                        <strong>{tr('超长上下文阶梯单价', 'Long-Context Tiered Rates')}</strong>
                        {detailRow.extendedPricing.context_tiers!.map((tier) => (
                          <div
                            key={tier.min_prompt_tokens}
                            style={{
                              fontSize: 12,
                              color: 'var(--fg-2)',
                              display: 'flex',
                              gap: 10,
                              flexWrap: 'wrap',
                            }}
                          >
                            <code>&gt;= {Math.round(tier.min_prompt_tokens / 1000)}K tokens</code>
                            {tier.input && <span>In: ${tier.input}/1M</span>}
                            {tier.output && <span>Out: ${tier.output}/1M</span>}
                            {tier.cache_read && <span>CR: ${tier.cache_read}/1M</span>}
                            {tier.cache_write && <span>CW: ${tier.cache_write}/1M</span>}
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              )}
              </>
            )}

            <ModelCapabilitiesSection
              modelId={detailRow.modelId}
              officialId={detailRow.officialId}
              publisherId={detailRow.publisherId}
              capabilityProfiles={detailRow.capabilityProfiles}
              locked={detailRow.rawModel?.data.locked}
              onUpdated={async () => {
                await Promise.all([
                  queryClient.invalidateQueries({ queryKey: ['models'] }),
                  queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
                ]);
              }}
            />
          </div>
        )}
      </AppDrawer>
    </div>
  );
};

export default PricingPage;
