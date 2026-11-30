import React from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Input, Segmented, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  CheckOutlined,
  DeleteOutlined,
  HistoryOutlined,
  PlusOutlined,
  RollbackOutlined,
  SaveOutlined,
  SlidersOutlined,
  SyncOutlined,
  ThunderboltOutlined,
} from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import {
  AppDrawer,
  ConfirmAction,
  CopyButton,
  EmptyState,
  PageHeader,
  SearchInput,
  StatTiles,
  StatusLabel,
  Tag,
  type StatTile,
  type StatusTone,
} from '../../components/common';
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { api } from '../../services/api';
import type {
  CalendarData,
  ChangeData,
  ChangeOperation,
  ModelData,
  PriceData,
  Resource,
  SiteModelPricingEntry,
  SourceData,
} from '../../types/api';
import {
  areFieldRatesEqual,
  compareTargetAgainstSite,
  compareTargetFieldAgainstSite,
  compileTargetTiersToNewApiPayload,
  createAllDayTier,
  createDefaultSchedule,
  extractReferenceTiers,
  formatTimeConditionLabel,
  nextTierId,
  parseBillingExpr,
  scaleTiersByMultiplier,
  siteEntryToPresentation,
  type BillingTierRow,
  type RateFieldKey,
  type SitePricePresentation,
  type TargetVsSiteComparison,
  type TimeConditionSpec,
} from '../../utils/billingExpr';
import { formatCleanRate, parseDecimal, resolveVendorMeta } from '../../utils/decimalPricing';
import { isOfficialPriceRecord } from '../../utils/catalogScope';
import { formatTime } from '../../utils/format';
import { useI18n, type Locale } from '../../i18n';
import { localizeShortSourceName } from '../../i18n/catalogNames';
import {
  loadMappingReferencePrefs,
  saveMappingReferencePref,
} from '../models/mappingTargetPrefs';
import {
  buildOutboundModelSummary,
  computeModelSimilarity,
  type OutboundModelRow,
} from '../models/modelMatching';
import { useSiteModels } from '../models/useSiteModels';
import {
  ReferenceModelPicker,
  type CatalogPriceCandidate,
  type ReferenceSourceOption,
} from './ReferenceModelPicker';
import { TimeConditionPopover } from './TimeConditionPopover';
import styles from './ChangesPage.module.css';

type FilterMode = 'all' | 'diff' | 'same' | 'unpriced';
type SortMode = 'name' | 'vendor';

interface RowUserOverride {
  sourceKey: string; // 'official' | sourceId | 'custom'
  priceId?: string;
  multiplier: string;
  customTiers?: BillingTierRow[];
  requestRuleExpr?: string;
}

interface OutboundPricingRow {
  outbound: OutboundModelRow;
  siteEntry?: SiteModelPricingEntry;
  sitePres: SitePricePresentation;
  sourceKey: string;
  activeCandidate?: CatalogPriceCandidate;
  candidatesInSource: CatalogPriceCandidate[];
  multiplier: string;
  tiers: BillingTierRow[];
  requestRuleExpr?: string;
  comparison: TargetVsSiteComparison;
  compiled: ReturnType<typeof compileTargetTiersToNewApiPayload>;
}

function stripPrefixLower(raw: string): string {
  const clean = raw
    .trim()
    .toLowerCase()
    .replace(/^accounts\/fireworks\/models\//, '')
    .replace(/^pro\//, '')
    .replace(/^lora\//, '');
  const slash = clean.lastIndexOf('/');
  return slash >= 0 ? clean.slice(slash + 1) : clean;
}

function cloneTiers(tiers: BillingTierRow[]): BillingTierRow[] {
  return tiers.map((t) => ({
    ...t,
    id: nextTierId('tier'),
    schedule: {
      ...t.schedule,
      weekdays: [...t.schedule.weekdays],
      windows: t.schedule.windows.map((w) => ({ ...w })),
    },
    ...(t.extraTerms ? { extraTerms: t.extraTerms.map((x) => ({ ...x })) } : {}),
  }));
}

function buildPriceHint(price: PriceData): string {
  const comps = price.components ?? [];
  const inC = comps.find((c) => c.dimension === 'input' && (c.unit === 'token' || c.unit === 'tokens'));
  const outC = comps.find((c) => c.dimension === 'output' && (c.unit === 'token' || c.unit === 'tokens'));
  if (!inC?.amount || !outC?.amount) return '';
  const sym = (price.currency || 'USD').toUpperCase() === 'CNY' ? '¥' : '$';
  const scale = (amt: string, u?: string) => {
    const n = Number(amt);
    const unit = Number(u || '1000000') || 1_000_000;
    if (!Number.isFinite(n)) return amt;
    return formatCleanRate(String((n * 1_000_000) / unit), 4);
  };
  return `${sym}${scale(inC.amount, inC.unit_size)} / ${sym}${scale(outC.amount, outC.unit_size)}`;
}

function describeChangeStatus(status: string | undefined, locale: Locale): { label: string; tone: StatusTone } {
  const en = locale === 'en';
  switch (status) {
    case 'applied':
      return { label: en ? 'Applied' : '已生效', tone: 'success' };
    case 'previewed':
      return { label: en ? 'Pending' : '待执行', tone: 'accent' };
    case 'partial':
      return { label: en ? 'Partially Applied' : '部分生效', tone: 'warn' };
    case 'uncertain':
      return { label: en ? 'Needs Reconcile' : '待回读核对', tone: 'danger' };
    case 'conflict':
      return { label: en ? 'Remote Changed' : '远端已变更', tone: 'danger' };
    case 'rolled_back':
      return { label: en ? 'Rolled Back' : '已回退', tone: 'neutral' };
    case 'applying':
    case 'rolling_back':
      return { label: en ? 'Running' : '执行中', tone: 'accent' };
    default:
      return { label: status || (en ? 'Unknown' : '未知'), tone: 'neutral' };
  }
}

function summarizeChangeTitle(change: Resource<ChangeData>, locale: Locale): string {
  const en = locale === 'en';
  const ops = change.data.operations ?? [];
  if (ops.length === 0) return en ? 'Site configuration update' : '站点配置修改';
  const pricingModels = new Set<string>();
  const mappingModels = new Set<string>();
  for (const op of ops) {
    if (op.target === 'model_pricing' || op.target === 'option') {
      pricingModels.add(op.model);
    } else if (op.target === 'channel_mapping' || op.target === 'channel_models') {
      mappingModels.add(op.model);
    }
  }
  const sep = en ? ', ' : '、';
  if (pricingModels.size > 0 && mappingModels.size === 0) {
    const names = Array.from(pricingModels);
    const preview = names.slice(0, 2).join(sep);
    if (en) {
      return names.length > 2
        ? `Updated prices for ${names.length} outbound models (${preview}, etc.)`
        : `Updated model prices (${preview})`;
    }
    return names.length > 2
      ? `修改了 ${names.length} 个出站模型价格（${preview} 等）`
      : `修改了模型价格（${preview}）`;
  }
  if (mappingModels.size > 0 && pricingModels.size === 0) {
    const names = Array.from(mappingModels);
    const preview = names.slice(0, 2).join(sep);
    if (en) {
      return names.length > 2
        ? `Updated channel mappings (${preview}, etc. · ${names.length} items)`
        : `Updated channel mappings (${preview})`;
    }
    return names.length > 2
      ? `调整了渠道模型映射（${preview} 等 ${names.length} 项）`
      : `调整了渠道模型映射（${preview}）`;
  }
  return en
    ? `Updated model prices & channel mappings (${ops.length} ops)`
    : `同时修改了模型价格与渠道映射（共 ${ops.length} 项）`;
}

function formatOpValueBrief(
  op: ChangeOperation,
  val: unknown,
  exists: boolean | undefined,
  locale: Locale,
): string {
  const en = locale === 'en';
  if (exists === false || val === null || val === undefined) return en ? 'Unset' : '未设置';
  if (op.target === 'model_pricing' && typeof val === 'object') {
    const obj = val as Record<string, unknown>;
    const rawExpr =
      typeof obj['billing_setting.billing_expr'] === 'string'
        ? obj['billing_setting.billing_expr']
        : typeof (obj.billing_setting as Record<string, unknown> | undefined)?.billing_expr ===
            'string'
          ? String((obj.billing_setting as Record<string, unknown>).billing_expr)
          : '';
    if (rawExpr) {
      const parsed = parseBillingExpr(rawExpr);
      if (parsed.ok && parsed.tiers.length > 0) {
        return parsed.tiers
          .map((t) =>
            en
              ? `[${formatTimeConditionLabel(t, parsed.tiers.length, locale)}] In $${t.inputUsd} / Out $${t.outputUsd}`
              : `[${formatTimeConditionLabel(t, parsed.tiers.length, locale)}] 输入 $${t.inputUsd} / 输出 $${t.outputUsd}`,
          )
          .join(en ? '; ' : '；');
      }
      return en ? 'Time-tiered billing expr' : '分时计费表达式';
    }

    const mr = obj.ModelRatio ?? obj.model_ratio;
    const cr = obj.CompletionRatio ?? obj.completion_ratio;
    const cache = obj.CacheRatio ?? obj.cache_ratio;
    const createCache = obj.CreateCacheRatio ?? obj.create_cache_ratio;
    if (mr !== undefined) {
      const inUsd = formatCleanRate(String(Number(mr) * 2), 4);
      const outUsd =
        cr !== undefined ? formatCleanRate(String(Number(mr) * 2 * Number(cr)), 4) : inUsd;
      const parts = en
        ? [`In $${inUsd}`, `Out $${outUsd}`]
        : [`输入 $${inUsd}`, `输出 $${outUsd}`];
      if (cache !== undefined) {
        const crVal = formatCleanRate(String(Number(mr) * 2 * Number(cache)), 4);
        parts.push(en ? `CR $${crVal}` : `缓存读 $${crVal}`);
      }
      if (createCache !== undefined) {
        const cwVal = formatCleanRate(String(Number(mr) * 2 * Number(createCache)), 4);
        parts.push(en ? `CW $${cwVal}` : `缓存写 $${cwVal}`);
      }
      return parts.join(' / ');
    }
    if (Object.keys(obj).length === 0) return en ? 'Unset' : '未设置';
    return JSON.stringify(obj);
  }
  if (op.target === 'option') {
    return `${op.key || (en ? 'Ratio' : '倍率')} = ${String(val)}`;
  }
  if (op.target === 'channel_mapping') {
    return en
      ? `Expose ${op.model} → forward to upstream ${String(val)}`
      : `对外名 ${op.model} → 转发上游 ${String(val)}`;
  }
  if (op.target === 'channel_models') {
    return val
      ? en
        ? 'Add to channel models'
        : '加入渠道模型'
      : en
        ? 'Remove from channel models'
        : '移出渠道模型';
  }
  return String(val);
}

function summarizeDivergedSitePres(pres: SitePricePresentation, locale: Locale): string {
  const en = locale === 'en';
  if (pres.kind === 'fixed_price') {
    return en
      ? `Per-call fixed: $${pres.fixedPriceUsd} / call`
      : `当前按次 $${pres.fixedPriceUsd} / 次`;
  }
  if (pres.kind === 'unparsed_expr') {
    return en
      ? `Custom expr: ${pres.rawExpr || ''}`
      : `当前自定义表达式：${pres.rawExpr || ''}`;
  }
  if (pres.tiers.length === 0) {
    return en ? 'Unpriced on site' : '当前站点未设价';
  }
  return pres.tiers
    .map(
      (t) =>
        `${formatTimeConditionLabel(t, pres.tiers.length, locale)} $${t.inputUsd || '—'}/$${t.outputUsd || '—'}`,
    )
    .join(' · ');
}

export const ChangesPage: React.FC = () => {
  const { locale, isEn, tr } = useI18n();
  const site = useSiteModels();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const toast = useToast();
  const queryClient = useQueryClient();

  // Toolbar & Filters
  const [filterMode, setFilterMode] = React.useState<FilterMode>('all');
  const [sortMode, setSortMode] = React.useState<SortMode>('name');
  const [search, setSearch] = React.useState('');
  const [currentPage, setCurrentPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(20);
  const [cnyPerUsd, setCnyPerUsd] = React.useState('7.20');
  const [syncingFx, setSyncingFx] = React.useState(false);
  const fxInputFocusedRef = React.useRef(false);

  // Per-row interactive overrides
  const [rowOverrides, setRowOverrides] = React.useState<Record<string, RowUserOverride>>({});
  const [writingModel, setWritingModel] = React.useState<string | null>(null);
  const [writingBatch, setWritingBatch] = React.useState(false);

  // Drawers: New API Ratio Inspector & History Rollback
  const [inspectorModel, setInspectorModel] = React.useState<string | null>(null);
  const [historyOpen, setHistoryOpen] = React.useState<boolean>(() =>
    Boolean(searchParams.get('change')),
  );
  const [operatingChangeId, setOperatingChangeId] = React.useState<string | null>(null);

  // Saved preferences from 调整后映射
  const mappingPrefs = React.useMemo(() => loadMappingReferencePrefs(), [site.routes]);

  // Queries
  const exchangeRateQuery = useQuery({
    queryKey: ['exchange-rate'],
    queryFn: () => api.getExchangeRate(),
    staleTime: 60_000,
  });

  React.useEffect(() => {
    const serverRate = exchangeRateQuery.data?.rate;
    if (serverRate && !fxInputFocusedRef.current) {
      setCnyPerUsd(serverRate);
    }
  }, [exchangeRateQuery.data?.rate]);

  // Auto-pull live FX once if backend still had initial default (e.g. cold boot just started)
  const autoPulledFxRef = React.useRef(false);
  React.useEffect(() => {
    if (exchangeRateQuery.data?.is_default && !autoPulledFxRef.current) {
      autoPulledFxRef.current = true;
      void api
        .refreshExchangeRate()
        .then((fresh) => {
          queryClient.setQueryData(['exchange-rate'], fresh);
          if (!fxInputFocusedRef.current && fresh.rate) {
            setCnyPerUsd(fresh.rate);
          }
        })
        .catch(() => {
          // Keep fallback 7.20 silently if offline
        });
    }
  }, [exchangeRateQuery.data?.is_default, queryClient]);
  const sitePricingQuery = useQuery({
    queryKey: ['site-pricing', site.instance?.id],
    queryFn: () => api.getSitePricing(site.instance!.id),
    enabled: Boolean(site.instance?.id),
  });

  const modelsQuery = useQuery({
    queryKey: ['models'],
    queryFn: () => api.listAllResources<ModelData>('models'),
  });

  const pricesQuery = useQuery({
    queryKey: ['prices'],
    queryFn: () => api.listAllResources<PriceData>('prices'),
  });

  const sourcesQuery = useQuery({
    queryKey: ['sources'],
    queryFn: () => api.listResources<SourceData>('sources', { limit: 200 }),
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

  const changesQuery = useQuery({
    queryKey: ['changes'],
    queryFn: () => api.listChanges(),
  });

  const models = modelsQuery.data?.items ?? [];
  const prices = pricesQuery.data?.items ?? [];
  const sources = sourcesQuery.data?.items ?? [];

  const changes = React.useMemo(() => {
    const raw = changesQuery.data ?? [];
    return [...raw].sort((a, b) =>
      String(b.data.created_at ?? '').localeCompare(String(a.data.created_at ?? '')),
    );
  }, [changesQuery.data]);

  const uncertainChanges = React.useMemo(
    () =>
      changes.filter(
        (c) =>
          c.data.status === 'uncertain' ||
          c.data.status === 'partial' ||
          c.data.operations?.some((op) => op.status === 'uncertain'),
      ),
    [changes],
  );

  const sourceNameMap = React.useMemo(() => {
    const map = new Map<string, string>();
    for (const s of sources) {
      map.set(s.id, localizeShortSourceName(s.id, s.data.name || s.id, locale));
    }
    return map;
  }, [sources, locale]);

  const sourceById = React.useMemo(() => {
    const map = new Map<string, Resource<SourceData>>();
    for (const s of sources) {
      map.set(s.id, s);
    }
    return map;
  }, [sources]);

  const modelById = React.useMemo(() => {
    const map = new Map<string, Resource<ModelData>>();
    for (const m of models) map.set(m.id, m);
    return map;
  }, [models]);

  const priceById = React.useMemo(() => {
    const map = new Map<string, Resource<PriceData>>();
    for (const p of prices) map.set(p.id, p);
    return map;
  }, [prices]);

  // Build indexed catalog candidates
  const allCatalogCandidates = React.useMemo<CatalogPriceCandidate[]>(() => {
    const rawList: Array<{ cand: CatalogPriceCandidate; rank: number }> = [];
    for (const p of prices) {
      if (
        p.data.origin !== 'collector' &&
        p.data.origin !== 'bundled_baseline' &&
        p.data.origin !== 'local' &&
        p.data.origin !== 'openrouter_fallback'
      ) {
        continue;
      }
      if (
        !p.data.components?.some(
          (c) => c.dimension === 'input' && (c.unit === 'token' || c.unit === 'tokens'),
        )
      ) {
        continue;
      }
      const m = modelById.get(p.data.model_id);
      const officialId = (m?.data.official_id || p.data.model_id || '').trim();
      if (!officialId) continue;
      const srcId = p.data.source_id || p.data.provider_id || m?.data.source_id || '';
      if (!srcId) continue;
      const pubId = m?.data.publisher_id || srcId;
      const vendor = resolveVendorMeta(pubId, officialId, locale);
      const basis = isOfficialPriceRecord(p.data, m?.data, sourceById.get(srcId)?.data)
        ? 'official'
        : 'channel';
      const currency = (p.data.currency || 'USD').toUpperCase();
      const rank =
        (basis === 'official' ? 100 : basis === 'channel' ? 50 : 20) +
        (currency === 'USD' ? 6 : 3) +
        (!officialId.includes('/') ? 4 : 0) -
        (p.data.stale ? 20 : 0);

      rawList.push({
        rank,
        cand: {
          priceId: p.id,
          modelResourceId: p.data.model_id,
          officialId,
          publisherId: pubId,
          vendorName: vendor.name,
          sourceId: srcId,
          sourceName: localizeShortSourceName(srcId, sourceNameMap.get(srcId) || srcId, locale),
          basis,
          currency,
          priceHint: buildPriceHint(p.data),
        },
      });
    }
    rawList.sort((a, b) => b.rank - a.rank);
    return rawList.map((x) => x.cand);
  }, [prices, modelById, sourceById, sourceNameMap, locale]);

  // Group candidates by sourceKey ('official' or concrete sourceId)
  const candidatesBySourceKey = React.useMemo(() => {
    const map = new Map<string, CatalogPriceCandidate[]>();
    const officialSeen = new Set<string>();
    const officialList: CatalogPriceCandidate[] = [];

    for (const c of allCatalogCandidates) {
      if (c.basis === 'official') {
        const dedupKey = c.officialId.toLowerCase();
        if (!officialSeen.has(dedupKey)) {
          officialSeen.add(dedupKey);
          officialList.push(c);
        }
      }
      const existing = map.get(c.sourceId) ?? [];
      if (!existing.some((x) => x.officialId.toLowerCase() === c.officialId.toLowerCase())) {
        existing.push(c);
        map.set(c.sourceId, existing);
      }
    }
    map.set('official', officialList);
    return map;
  }, [allCatalogCandidates]);

  // Map site channel names to catalog sourceIds so site-connected channels appear right under 官方价格表
  const siteConnectedSourceIds = React.useMemo(() => {
    const ids = new Set<string>();
    for (const ch of site.channels) {
      const low = (ch.data.name || '').toLowerCase();
      if (low.includes('硅基') || low.includes('silicon')) ids.add('siliconflow');
      if (low.includes('火山') || low.includes('豆包') || low.includes('ark'))
        ids.add('bytedance-ark');
      if (low.includes('deepseek')) ids.add('deepseek');
      if (low.includes('百炼') || low.includes('阿里') || low.includes('qwen'))
        ids.add('alibaba-qwen');
      if (low.includes('腾讯') || low.includes('混元')) ids.add('tencent-hunyuan');
      if (low.includes('百度') || low.includes('千帆')) ids.add('baidu-qianfan');
      if (low.includes('openrouter')) ids.add('openrouter');
      if (low.includes('deepinfra')) ids.add('deepinfra');
    }
    return ids;
  }, [site.channels]);

  const sourceOptions = React.useMemo<ReferenceSourceOption[]>(() => {
    const channelSourceIds = new Set<string>();
    for (const c of allCatalogCandidates) {
      if (c.basis === 'channel' || siteConnectedSourceIds.has(c.sourceId)) {
        channelSourceIds.add(c.sourceId);
      }
    }

    const sortedChannelOpts = Array.from(channelSourceIds)
      .map((srcId) => ({
        value: srcId,
        label: localizeShortSourceName(srcId, sourceNameMap.get(srcId) || srcId, locale),
        isSiteChannel: siteConnectedSourceIds.has(srcId) ? 1 : 0,
        count: (candidatesBySourceKey.get(srcId) ?? []).length,
      }))
      .sort((a, b) => b.isSiteChannel - a.isSiteChannel || b.count - a.count);

    return [
      { value: 'official', label: tr('官方价格表', 'Official Prices') },
      ...sortedChannelOpts.map((o) => ({ value: o.value, label: o.label })),
      { value: 'custom', label: tr('自定义', 'Custom') },
    ];
  }, [allCatalogCandidates, siteConnectedSourceIds, sourceNameMap, candidatesBySourceKey, locale, tr]);

  // Site outbound models & route hints
  const outboundModels = React.useMemo(
    () => buildOutboundModelSummary(site.routes, {}, sortMode),
    [site.routes, sortMode, locale],
  );

  const routeHintsByOutbound = React.useMemo(() => {
    const map = new Map<
      string,
      { groupModelIds: Set<string>; upstreams: Set<string>; channelSourceIds: string[] }
    >();
    const inferSrc = (chName: string): string | null => {
      const low = chName.toLowerCase();
      if (low.includes('硅基') || low.includes('silicon')) return 'siliconflow';
      if (low.includes('火山') || low.includes('豆包') || low.includes('ark'))
        return 'bytedance-ark';
      if (low.includes('百炼') || low.includes('阿里') || low.includes('qwen'))
        return 'alibaba-qwen';
      if (low.includes('openrouter')) return 'openrouter';
      if (low.includes('deepinfra')) return 'deepinfra';
      if (low.includes('together')) return 'together-ai';
      if (low.includes('fireworks')) return 'fireworks-ai';
      if (low.includes('novita')) return 'novita';
      return null;
    };

    for (const r of site.routes) {
      const cur = map.get(r.name) ?? {
        groupModelIds: new Set<string>(),
        upstreams: new Set<string>(),
        channelSourceIds: [],
      };
      if (r.group?.model.id && r.offering.data.status !== 'needs_review') {
        cur.groupModelIds.add(r.group.model.id);
      }
      if (r.upstream) cur.upstreams.add(r.upstream.trim().toLowerCase());
      const src = inferSrc(r.channel.data.name || '');
      if (src && !cur.channelSourceIds.includes(src)) cur.channelSourceIds.push(src);
      map.set(r.name, cur);
    }
    return map;
  }, [site.routes]);

  // Default reference resolution per outbound model
  const resolveDefaultOverride = React.useCallback(
    (outboundName: string, sitePres: SitePricePresentation): RowUserOverride => {
      const outLower = outboundName.trim().toLowerCase();
      const hints = routeHintsByOutbound.get(outboundName);

      // 1. Saved official preference from 调整后映射
      const officialList = candidatesBySourceKey.get('official') ?? [];
      const savedPref = mappingPrefs[outLower];
      if (savedPref && savedPref.sourceKey === 'official') {
        const found =
          officialList.find((c) => c.modelResourceId === savedPref.modelResourceId) ??
          officialList.find(
            (c) =>
              c.officialId.toLowerCase() === savedPref.officialId.toLowerCase() ||
              c.officialId.toLowerCase() === stripPrefixLower(savedPref.officialId),
          );
        if (found) {
          return { sourceKey: 'official', priceId: found.priceId, multiplier: '1' };
        }
      }

      // 2. Exact match in 官方价格表 (never auto-fallback to aggregator/channel quotes)
      const exactOfficial = officialList.find((c) => {
        const cLow = c.officialId.toLowerCase();
        if (
          cLow === outLower ||
          stripPrefixLower(c.officialId) === outLower ||
          Boolean(hints?.groupModelIds.has(c.modelResourceId))
        ) {
          return true;
        }
        if (hints?.upstreams && hints.upstreams.size > 0) {
          const candKey = resolveVendorMeta(c.publisherId, c.officialId, locale).key;
          for (const u of hints.upstreams) {
            if (u === cLow) return true;
            if (u.includes('/') && stripPrefixLower(u) === cLow) {
              const upKey = resolveVendorMeta('', u, locale).key;
              if (upKey !== 'other' && upKey === candKey) {
                return true;
              }
            }
          }
        }
        return false;
      });
      if (exactOfficial) {
        return { sourceKey: 'official', priceId: exactOfficial.priceId, multiplier: '1' };
      }

      // 3. Fallback: if site already has configured price, keep site price in custom mode; else default 官方价格表 ready to pick
      if (sitePres.tiers.length > 0) {
        return {
          sourceKey: 'custom',
          multiplier: '1',
          customTiers: cloneTiers(sitePres.tiers),
          requestRuleExpr: sitePres.requestRuleExpr,
        };
      }

      return { sourceKey: 'official', priceId: undefined, multiplier: '1' };
    },
    [
      routeHintsByOutbound,
      mappingPrefs,
      candidatesBySourceKey,
      locale,
    ],
  );

  // Assemble full pricing rows
  const pricingRows = React.useMemo<OutboundPricingRow[]>(() => {
    const remoteItems = sitePricingQuery.data?.models ?? {};

    return outboundModels.map((outbound) => {
      const modelName = outbound.outboundModel;
      const siteEntry = remoteItems[modelName];
      const sitePres = siteEntryToPresentation(siteEntry);
      const eff = rowOverrides[modelName] ?? resolveDefaultOverride(modelName, sitePres);

      const candidatesInSource =
        eff.sourceKey === 'custom' ? [] : (candidatesBySourceKey.get(eff.sourceKey) ?? []);

      const activeCandidate =
        eff.sourceKey !== 'custom' && eff.priceId
          ? (candidatesInSource.find((c) => c.priceId === eff.priceId) ??
            allCatalogCandidates.find((c) => c.priceId === eff.priceId))
          : undefined;

      let tiers: BillingTierRow[];
      let requestRuleExpr: string | undefined = eff.requestRuleExpr;

      if (eff.sourceKey === 'custom') {
        tiers =
          eff.customTiers && eff.customTiers.length > 0
            ? eff.customTiers
            : sitePres.tiers.length > 0
              ? cloneTiers(sitePres.tiers)
              : [createAllDayTier()];
      } else if (activeCandidate) {
        const rawPrice = priceById.get(activeCandidate.priceId);
        tiers = rawPrice
          ? extractReferenceTiers(
              rawPrice.data,
              activeCandidate.sourceId,
              cnyPerUsd,
              eff.multiplier || '1',
            )
          : [createAllDayTier()];
        requestRuleExpr = undefined;
      } else {
        tiers = sitePres.tiers.length > 0 ? cloneTiers(sitePres.tiers) : [createAllDayTier()];
      }

      const comparison = compareTargetAgainstSite(sitePres, tiers, locale);
      const compiled = compileTargetTiersToNewApiPayload(
        tiers,
        requestRuleExpr,
        locale,
        calendarsById,
      );

      return {
        outbound,
        siteEntry,
        sitePres,
        sourceKey: eff.sourceKey,
        activeCandidate,
        candidatesInSource,
        multiplier: eff.multiplier || '1',
        tiers,
        requestRuleExpr,
        comparison,
        compiled,
      };
    });
  }, [
    outboundModels,
    sitePricingQuery.data,
    rowOverrides,
    resolveDefaultOverride,
    candidatesBySourceKey,
    allCatalogCandidates,
    priceById,
    cnyPerUsd,
    locale,
    calendarsById,
  ]);

  const diffRows = React.useMemo(
    () => pricingRows.filter((r) => r.comparison.hasDiffToWrite && !r.compiled.error),
    [pricingRows],
  );
  const sameCount = React.useMemo(
    () => pricingRows.filter((r) => r.comparison.kind === 'same').length,
    [pricingRows],
  );
  const unpricedCount = React.useMemo(
    () => pricingRows.filter((r) => r.sitePres.kind === 'unpriced').length,
    [pricingRows],
  );

  const filteredRows = React.useMemo(() => {
    const q = search.trim().toLowerCase();
    return pricingRows.filter((r) => {
      if (filterMode === 'diff' && !r.comparison.hasDiffToWrite) return false;
      if (filterMode === 'same' && r.comparison.kind !== 'same') return false;
      if (filterMode === 'unpriced' && r.sitePres.kind !== 'unpriced') return false;
      if (!q) return true;
      return [
        r.outbound.outboundModel,
        r.outbound.vendorName,
        r.activeCandidate?.officialId,
        r.activeCandidate?.sourceName,
        ...r.outbound.targets.map((t) => t.channelName),
      ]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
        .includes(q);
    });
  }, [pricingRows, filterMode, search]);

  React.useEffect(() => {
    setCurrentPage(1);
  }, [filterMode, search]);

  const maxPage = Math.max(1, Math.ceil(filteredRows.length / pageSize));
  const safePage = Math.min(currentPage, maxPage);

  const statTiles = React.useMemo<StatTile<FilterMode>[]>(
    () => [
      {
        key: 'all',
        label: tr('站点出站模型', 'Outbound Models'),
        count: pricingRows.length,
        tone: 'neutral',
        hint: tr(
          `当前按${sortMode === 'name' ? '模型名称' : '厂商'}排序`,
          `Sorted by ${sortMode === 'name' ? 'model name' : 'vendor'}`,
        ),
      },
      {
        key: 'diff',
        label: tr('待写回变动', 'Pending Writeback'),
        count: diffRows.length,
        tone: diffRows.length > 0 ? 'accent' : 'neutral',
        hint:
          diffRows.length > 0
            ? tr('目标价格与当前站点价格存在差异', 'Target prices differ from current site prices')
            : tr('目标价格均与当前站点一致', 'All target prices match current site prices'),
      },
      {
        key: 'same',
        label: tr('与现在一致', 'In Sync'),
        count: sameCount,
        tone: sameCount > 0 ? 'success' : 'neutral',
        hint: tr('目标价格等于当前站点价格', 'Target prices match current site prices'),
      },
      {
        key: 'unpriced',
        label: tr('当前站点未设价', 'Unpriced on Site'),
        count: unpricedCount,
        tone: unpricedCount > 0 ? 'warn' : 'neutral',
        hint:
          unpricedCount > 0
            ? tr('站点尚未配置该出站模型价格', 'No price configured on site yet')
            : tr('全部出站模型均已设价', 'All outbound models are priced'),
      },
    ],
    [pricingRows.length, sortMode, diffRows.length, sameCount, unpricedCount, tr],
  );

  // Row mutation helpers
  const handleRowSourceChange = (row: OutboundPricingRow, nextSourceKey: string) => {
    const modelName = row.outbound.outboundModel;
    if (nextSourceKey === 'custom') {
      setRowOverrides((prev) => ({
        ...prev,
        [modelName]: {
          sourceKey: 'custom',
          multiplier: row.multiplier,
          customTiers: cloneTiers(row.tiers),
          requestRuleExpr: row.requestRuleExpr,
        },
      }));
      return;
    }

    const list = candidatesBySourceKey.get(nextSourceKey) ?? [];
    let bestCand: CatalogPriceCandidate | undefined;
    let bestSim = 0;
    for (const c of list) {
      const sim = computeModelSimilarity(modelName, c.officialId, c.basis).similarity;
      if (sim > bestSim) {
        bestSim = sim;
        bestCand = c;
      }
    }
    const autoPicked = bestSim >= 88 ? bestCand : undefined;

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: nextSourceKey,
        priceId: autoPicked?.priceId,
        multiplier: row.multiplier || '1',
      },
    }));
  };

  const handleRowModelSelect = (row: OutboundPricingRow, cand: CatalogPriceCandidate) => {
    const modelName = row.outbound.outboundModel;
    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: row.sourceKey === 'custom' ? 'official' : row.sourceKey,
        priceId: cand.priceId,
        multiplier: row.multiplier || '1',
      },
    }));
    saveMappingReferencePref(modelName, {
      sourceKey: row.sourceKey === 'custom' ? 'official' : row.sourceKey,
      modelResourceId: cand.modelResourceId,
      officialId: cand.officialId,
    });
  };

  const handleRowMultiplierChange = (row: OutboundPricingRow, nextMult: string) => {
    const modelName = row.outbound.outboundModel;
    if (row.sourceKey === 'custom') {
      setRowOverrides((prev) => ({
        ...prev,
        [modelName]: {
          sourceKey: 'custom',
          multiplier: nextMult,
          customTiers: scaleTiersByMultiplier(row.tiers, row.multiplier || '1', nextMult),
          requestRuleExpr: row.requestRuleExpr,
        },
      }));
      return;
    }

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: row.sourceKey,
        priceId: row.activeCandidate?.priceId,
        multiplier: nextMult,
      },
    }));
  };

  const handleTierPriceEdit = (
    row: OutboundPricingRow,
    tierIdx: number,
    field: 'inputUsd' | 'outputUsd' | 'cacheReadUsd' | 'cacheWriteUsd',
    value: string,
  ) => {
    const modelName = row.outbound.outboundModel;
    const nextTiers = cloneTiers(row.tiers);
    if (!nextTiers[tierIdx]) return;
    nextTiers[tierIdx] = { ...nextTiers[tierIdx], [field]: value };

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: 'custom',
        multiplier: row.multiplier,
        customTiers: nextTiers,
        requestRuleExpr: row.requestRuleExpr,
      },
    }));
  };

  const handleTierScheduleEdit = (
    row: OutboundPricingRow,
    tierIdx: number,
    nextSchedule: TimeConditionSpec,
  ) => {
    const modelName = row.outbound.outboundModel;
    const nextTiers = cloneTiers(row.tiers);
    if (!nextTiers[tierIdx]) return;
    nextTiers[tierIdx] = {
      ...nextTiers[tierIdx],
      isFallback: false,
      schedule: nextSchedule,
    };

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: 'custom',
        multiplier: row.multiplier,
        customTiers: nextTiers,
        requestRuleExpr: row.requestRuleExpr,
      },
    }));
  };

  const handleAddTimeSegment = (row: OutboundPricingRow) => {
    const modelName = row.outbound.outboundModel;
    const current = cloneTiers(row.tiers);

    let nextTiers: BillingTierRow[];
    if (current.length <= 1) {
      const base = current[0] ?? createAllDayTier();
      nextTiers = [
        {
          ...base,
          id: nextTierId('peak'),
          tierName: 'peak',
          isFallback: false,
          schedule: createDefaultSchedule({
            timezone: 'Asia/Shanghai',
            dayMode: 'everyday',
            windows: [{ start: '08:00', end: '22:00' }],
            dirty: true,
          }),
        },
        {
          ...cloneTiers([base])[0],
          id: nextTierId('off_peak'),
          tierName: 'off_peak',
          isFallback: true,
          schedule: createDefaultSchedule({ windows: [] }),
        },
      ];
    } else {
      const fallback = current[current.length - 1];
      const newTier: BillingTierRow = {
        ...cloneTiers([fallback])[0],
        id: nextTierId('tier'),
        tierName: `tier_${current.length}`,
        isFallback: false,
        schedule: createDefaultSchedule({
          timezone: 'Asia/Shanghai',
          dayMode: 'weekends',
          weekdays: [0, 6],
          windows: [],
          dirty: true,
        }),
      };
      nextTiers = [...current.slice(0, -1), newTier, { ...fallback, isFallback: true }];
    }

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: 'custom',
        multiplier: row.multiplier,
        customTiers: nextTiers,
        requestRuleExpr: row.requestRuleExpr,
      },
    }));
  };

  const handleRemoveTimeSegment = (row: OutboundPricingRow, removeIdx: number) => {
    const modelName = row.outbound.outboundModel;
    const remaining = cloneTiers(row.tiers).filter((_, idx) => idx !== removeIdx);
    if (remaining.length === 0) return;

    let normalized: BillingTierRow[];
    if (remaining.length === 1) {
      normalized = [
        {
          ...remaining[0],
          tierName: 'base',
          isFallback: true,
          schedule: createDefaultSchedule({ windows: [] }),
        },
      ];
    } else {
      normalized = remaining.map((t, idx) =>
        idx === remaining.length - 1
          ? { ...t, isFallback: true, schedule: createDefaultSchedule({ windows: [] }) }
          : {
              ...t,
              isFallback: false,
              schedule:
                t.schedule.windows.length === 0 && t.schedule.dayMode === 'everyday'
                  ? createDefaultSchedule({
                      timezone: 'Asia/Shanghai',
                      dayMode: 'everyday',
                      windows: [{ start: '08:00', end: '22:00' }],
                      dirty: true,
                    })
                  : t.schedule,
            },
      );
    }

    setRowOverrides((prev) => ({
      ...prev,
      [modelName]: {
        sourceKey: 'custom',
        multiplier: row.multiplier,
        customTiers: normalized,
        requestRuleExpr: row.requestRuleExpr,
      },
    }));
  };

  const handleKeepAllSitePrices = () => {
    const next: Record<string, RowUserOverride> = {};
    for (const row of pricingRows) {
      if (row.sitePres.tiers.length > 0) {
        next[row.outbound.outboundModel] = {
          sourceKey: 'custom',
          multiplier: '1',
          customTiers: cloneTiers(row.sitePres.tiers),
          requestRuleExpr: row.sitePres.requestRuleExpr,
        };
      } else {
        next[row.outbound.outboundModel] = {
          sourceKey: 'custom',
          multiplier: '1',
          customTiers: [createAllDayTier()],
        };
      }
    }
    setRowOverrides(next);
    toast.info(
      tr(
        '已将所有模型目标恢复为当前站点现价，现在可单独修改需要调价的模型',
        'Reset all targets to current site prices; you can now adjust individual models',
      ),
    );
  };

  const handleResetAllToReference = () => {
    const fx = parseDecimal(cnyPerUsd);
    if (!fx || fx.num <= 0n) {
      toast.error(
        tr(
          '请先填写有效的人民币折算汇率（例如 7.20）',
          'Please enter a valid USD/CNY exchange rate first (e.g. 7.20)',
        ),
      );
      return;
    }
    setRowOverrides({});
    toast.success(
      tr(
        '已全部对齐默认官方 / 渠道参考价格',
        'Aligned all models to default official / channel reference prices',
      ),
    );
  };

  const handleSyncExchangeRate = async () => {
    setSyncingFx(true);
    try {
      const fresh = await api.refreshExchangeRate();
      queryClient.setQueryData(['exchange-rate'], fresh);
      setCnyPerUsd(fresh.rate);
      toast.success(
        tr(
          `已同步最新汇率：1 USD = ${fresh.rate} CNY${fresh.source ? `（来源：${fresh.source}）` : ''}`,
          `Synced live FX rate: 1 USD = ${fresh.rate} CNY${fresh.source ? ` (source: ${fresh.source})` : ''}`,
        ),
      );
    } catch (error) {
      toast.error(
        tr('同步实时汇率失败，已保留当前汇率', 'Failed to sync live FX rate; kept current rate'),
        { error },
      );
    } finally {
      setSyncingFx(false);
    }
  };

  const handleManualFxCommit = async (raw: string) => {
    fxInputFocusedRef.current = false;
    const cleaned = raw.trim();
    const parsed = parseDecimal(cleaned);
    if (!parsed || parsed.num <= 0n) return;
    if (cleaned === exchangeRateQuery.data?.rate) return;
    try {
      const saved = await api.saveExchangeRate(cleaned);
      queryClient.setQueryData(['exchange-rate'], saved);
      setCnyPerUsd(saved.rate);
    } catch {
      // Non-blocking if user typed out-of-bounds value temporarily
    }
  };

  const refreshAll = async () => {
    await Promise.all([
      site.refresh(),
      queryClient.invalidateQueries({ queryKey: ['site-pricing'] }),
      queryClient.invalidateQueries({ queryKey: ['changes'] }),
      queryClient.invalidateQueries({ queryKey: ['exchange-rate'] }),
    ]);
  };

  // Build ChangeOperation(s) for a list of rows and execute writeback
  const executeWritebackForRows = async (targetRows: OutboundPricingRow[], singleRowName?: string) => {
    if (!site.instance || targetRows.length === 0) return;

    const usePricingV2 = Boolean(sitePricingQuery.data?.pricing_v2);
    if (!usePricingV2 && !site.instance.data.allow_legacy_writes) {
      toast.error(
        tr(
          '当前站点未检测到新版 model_pricing 接口，请先在「站点与渠道」开启旧版配置写入',
          'Modern model_pricing API not detected on this site; enable legacy option writes in Sites & Channels first',
        ),
      );
      return;
    }

    const operations: ChangeOperation[] = [];
    for (const row of targetRows) {
      const comp = row.compiled;
      if (comp.error || !comp.payload) {
        toast.error(
          tr(
            `「${row.outbound.outboundModel}」价格配置无效：${comp.error || '请检查输入'}`,
            `Invalid price configuration for "${row.outbound.outboundModel}": ${comp.error || 'please check inputs'}`,
          ),
        );
        return;
      }
      if (usePricingV2) {
        operations.push({
          target: 'model_pricing',
          model: row.outbound.outboundModel,
          value: comp.payload,
        });
      } else {
        if (comp.mode === 'tiered_expr' || !comp.ratiosPreview) {
          toast.error(
            tr(
              `「${row.outbound.outboundModel}」启用了分时计费表达式，需新版 New API (model_pricing 接口) 支持`,
              `"${row.outbound.outboundModel}" uses time-segmented billing, which requires a newer New API with model_pricing support`,
            ),
          );
          return;
        }
        operations.push({
          target: 'option',
          key: 'ModelRatio',
          model: row.outbound.outboundModel,
          value: comp.ratiosPreview.ModelRatio,
        });
        operations.push({
          target: 'option',
          key: 'CompletionRatio',
          model: row.outbound.outboundModel,
          value: comp.ratiosPreview.CompletionRatio,
        });
        if (comp.ratiosPreview.CacheRatio !== undefined) {
          operations.push({
            target: 'option',
            key: 'CacheRatio',
            model: row.outbound.outboundModel,
            value: comp.ratiosPreview.CacheRatio,
          });
        }
        if (comp.ratiosPreview.CreateCacheRatio !== undefined) {
          operations.push({
            target: 'option',
            key: 'CreateCacheRatio',
            model: row.outbound.outboundModel,
            value: comp.ratiosPreview.CreateCacheRatio,
          });
        }
      }
    }

    if (singleRowName) {
      setWritingModel(singleRowName);
    } else {
      setWritingBatch(true);
    }

    try {
      const preview = await api.previewChange({
        instance_id: site.instance.id,
        operations,
      });
      await api.waitForJob(await api.applyChange(preview.id, preview.version));
      await refreshAll();
      toast.success(
        singleRowName
          ? tr(
              `已将「${singleRowName}」的价格写回站点并完成核对`,
              `Wrote back and verified price for "${singleRowName}"`,
            )
          : tr(
              `已成功将 ${targetRows.length} 个出站模型的价格写回站点并完成核对`,
              `Wrote back and verified prices for ${targetRows.length} outbound models`,
            ),
      );
    } catch (error) {
      toast.error(tr('写回站点价格失败', 'Failed to write prices back to site'), { error });
      await queryClient.invalidateQueries({ queryKey: ['changes'] });
      await queryClient.invalidateQueries({ queryKey: ['site-pricing'] });
    } finally {
      setWritingModel(null);
      setWritingBatch(false);
    }
  };

  // History operations
  const handleRollbackChange = async (change: Resource<ChangeData>) => {
    setOperatingChangeId(change.id);
    try {
      await api.waitForJob(await api.rollbackChange(change.id, change.version));
      try {
        await api.syncInstance(change.data.instance_id);
      } catch {
        // Non-blocking sync
      }
      await refreshAll();
      toast.success(
        tr('已回退该次修改并恢复原站点配置', 'Rolled back change and restored previous site configuration'),
      );
    } catch (error) {
      toast.error(tr('回退修改失败', 'Failed to roll back change'), { error });
      await queryClient.invalidateQueries({ queryKey: ['changes'] });
    } finally {
      setOperatingChangeId(null);
    }
  };

  const handleReconcileChange = async (change: Resource<ChangeData>) => {
    setOperatingChangeId(change.id);
    try {
      const updated = await api.reconcileChange(change.id, change.version);
      await refreshAll();
      const statusLabel = describeChangeStatus(updated.data.status, locale).label;
      toast.success(
        tr(
          `已完成远端回读核对（当前状态：${statusLabel}）`,
          `Completed remote reconciliation (status: ${statusLabel})`,
        ),
      );
    } catch (error) {
      toast.error(tr('回读核对失败', 'Reconciliation failed'), { error });
    } finally {
      setOperatingChangeId(null);
    }
  };

  const handleApplyPendingChange = async (change: Resource<ChangeData>) => {
    setOperatingChangeId(change.id);
    try {
      await api.waitForJob(await api.applyChange(change.id, change.version));
      try {
        await api.syncInstance(change.data.instance_id);
      } catch {
        // Non-blocking sync
      }
      await refreshAll();
      toast.success(tr('已完成该待执行记录的写回', 'Applied pending writeback record'));
    } catch (error) {
      toast.error(tr('执行写回失败', 'Failed to apply writeback'), { error });
      await queryClient.invalidateQueries({ queryKey: ['changes'] });
    } finally {
      setOperatingChangeId(null);
    }
  };

  const inspectedRow = React.useMemo(
    () => (inspectorModel ? pricingRows.find((r) => r.outbound.outboundModel === inspectorModel) : undefined),
    [inspectorModel, pricingRows],
  );

  const anyBusy = Boolean(writingModel) || writingBatch;

  const fxInfo = exchangeRateQuery.data;
  const fxTooltip = fxInfo?.manual
    ? tr(
        `当前为手动设置汇率${fxInfo.updated_at ? `（${formatTime(fxInfo.updated_at)}）` : ''} · 点击从公开汇率源重新同步实时汇率`,
        `Manual exchange rate${fxInfo.updated_at ? ` (${formatTime(fxInfo.updated_at)})` : ''} · Click to re-sync live rate`,
      )
    : fxInfo?.source && fxInfo.source !== 'default'
      ? tr(
          `汇率来源：${fxInfo.source}${fxInfo.updated_at ? ` · 同步时间：${formatTime(fxInfo.updated_at)}` : ''} · 点击立即刷新`,
          `FX source: ${fxInfo.source}${fxInfo.updated_at ? ` · Synced: ${formatTime(fxInfo.updated_at)}` : ''} · Click to refresh`,
        )
      : tr(
          '点击从公开汇率源同步最新 USD/CNY 实时汇率',
          'Click to sync live USD/CNY exchange rate',
        );

  const columns: ColumnsType<OutboundPricingRow> = [
    {
      title: tr('序号', '#'),
      key: 'serial',
      width: 58,
      align: 'center',
      render: (_val, _row, index) => {
        const serial = (safePage - 1) * pageSize + index + 1;
        return <span className={styles['serial-badge']}>{serial}</span>;
      },
    },
    {
      title: tr('站点出站模型', 'Outbound Model'),
      key: 'model',
      width: 216,
      align: 'center',
      render: (_, row) => (
        <div className={styles['model-cell']}>
          <div className={styles['model-name-row']}>
            <Tooltip title={row.outbound.outboundModel} placement="top">
              <span className={styles['model-name']}>{row.outbound.outboundModel}</span>
            </Tooltip>
            <CopyButton
              text={row.outbound.outboundModel}
              label={tr('复制出站模型名', 'Copy outbound model name')}
            />
          </div>
          <span className={styles['vendor-capsule']}>
            <LobeIcon
              name={row.outbound.vendorKey}
              modelId={row.outbound.outboundModel}
              size={13}
            />
            <span>
              {resolveVendorMeta(row.outbound.vendorKey, row.outbound.outboundModel, locale).name}
            </span>
          </span>
        </div>
      ),
    },
    {
      title: tr('价格设置与现价对比 ($ / 1M)', 'Target Price & Site Comparison ($ / 1M)'),
      key: 'targetEditor',
      align: 'center',
      render: (_, row) => {
        const pres = row.sitePres;
        const isMultiTier = row.tiers.length > 1;

        const hasValidNumbers = row.tiers.some(
          (t) => t.inputUsd.trim() !== '' || t.outputUsd.trim() !== '',
        );

        const schedulesMatchSite =
          pres.tiers.length > 0 &&
          pres.tiers.length === row.tiers.length &&
          row.tiers.every((tt, i) => {
            const st = pres.tiers[i];
            if (!st) return false;
            return (
              tt.isFallback === st.isFallback &&
              (tt.isFallback ||
                formatTimeConditionLabel(tt, row.tiers.length, locale) ===
                  formatTimeConditionLabel(st, pres.tiers.length, locale))
            );
          });

        const getPairedSiteTier = (idx: number): BillingTierRow | undefined => {
          if (pres.tiers.length === 0) return undefined;
          if (pres.tiers.length === 1) return pres.tiers[0];
          if (idx < pres.tiers.length) return pres.tiers[idx];
          return pres.tiers[pres.tiers.length - 1];
        };

        const showDivergedSiteSummary =
          pres.kind === 'fixed_price' ||
          pres.kind === 'unparsed_expr' ||
          (pres.tiers.length > 1 && !schedulesMatchSite);

        const divergedSummaryText = showDivergedSiteSummary
          ? summarizeDivergedSitePres(pres, locale)
          : '';

        const fields: Array<{
          key: RateFieldKey;
          label: string;
          placeholder: string;
        }> = [
          { key: 'inputUsd', label: tr('输入', 'In'), placeholder: tr('未设', 'Unset') },
          { key: 'outputUsd', label: tr('输出', 'Out'), placeholder: tr('未设', 'Unset') },
          { key: 'cacheReadUsd', label: tr('缓存读', 'CR'), placeholder: '—' },
          { key: 'cacheWriteUsd', label: tr('缓存写', 'CW'), placeholder: '—' },
        ];

        const renderFourDiffCapsules = (tier: BillingTierRow, idx: number, outer: boolean) => {
          const pairedSite = getPairedSiteTier(idx);
          return (
            <div
              className={`${styles['ledger-diff-grid']} ${
                outer ? styles['ledger-diff-grid-outer'] : ''
              }`}
            >
              {fields.map((f) => {
                const badge = compareTargetFieldAgainstSite(
                  pres,
                  pairedSite,
                  f.key,
                  tier[f.key],
                  locale,
                );
                const toneClass =
                  badge.tone === 'success'
                    ? styles['diff-capsule-success']
                    : badge.tone === 'warn'
                      ? styles['diff-capsule-warn']
                      : badge.tone === 'accent'
                        ? styles['diff-capsule-accent']
                        : styles['diff-capsule-neutral'];
                return (
                  <span
                    key={f.key}
                    className={`${styles['diff-capsule']} ${toneClass}`}
                    title={tr(
                      `${f.label}对比当前站点：${badge.label}`,
                      `${f.label} vs current site: ${badge.label}`,
                    )}
                  >
                    {badge.label}
                  </span>
                );
              })}
            </div>
          );
        };

        const renderFourLedgerFields = (tier: BillingTierRow, idx: number) => {
          const pairedSite = getPairedSiteTier(idx);
          return (
            <div className={styles['ledger-four-grid']}>
              {fields.map((f) => {
                const curRaw = pairedSite ? pairedSite[f.key].trim() : '';
                const tgtRaw = tier[f.key].trim();
                const curDisplay =
                  pres.kind === 'unpriced'
                    ? tr('现 未设', 'Site Unset')
                    : pairedSite
                      ? curRaw
                        ? tr(`现 $${curRaw}`, `Site $${curRaw}`)
                        : tr('现 —', 'Site —')
                      : tr('现 见上方', 'See above');
                const curTooltip =
                  pres.kind === 'unpriced'
                    ? tr(`当前站点尚未设置${f.label}单价`, `Current site has no ${f.label} price set`)
                    : pairedSite
                      ? tr(
                          `当前站点${f.label}单价：${curRaw ? `$${curRaw} / 1M Tokens` : '未设置'}`,
                          `Current site ${f.label}: ${curRaw ? `$${curRaw} / 1M Tokens` : 'Unset'}`,
                        )
                      : divergedSummaryText;
                const fieldChanged = Boolean(pairedSite) && !areFieldRatesEqual(tgtRaw, curRaw);

                return (
                  <div key={f.key} className={styles['ledger-field']}>
                    <div className={styles['ledger-field-meta']}>
                      <span className={styles['ledger-field-label']}>{f.label}</span>
                      <Tooltip title={curTooltip}>
                        <span
                          className={`${styles['ledger-field-cur']} ${
                            fieldChanged ? styles['ledger-field-cur-diff'] : ''
                          }`}
                        >
                          {curDisplay}
                        </span>
                      </Tooltip>
                    </div>
                    <Input
                      size="small"
                      className={styles['price-input']}
                      aria-label={tr(
                        `${row.outbound.outboundModel} 时段${idx + 1} ${f.label}价格`,
                        `${row.outbound.outboundModel} tier ${idx + 1} ${f.label} price`,
                      )}
                      title={tr(
                        `目标${f.label}单价 ($ / 1M Tokens)`,
                        `Target ${f.label} rate ($ / 1M Tokens)`,
                      )}
                      disabled={anyBusy}
                      placeholder={f.placeholder}
                      value={tier[f.key]}
                      onChange={(e) => handleTierPriceEdit(row, idx, f.key, e.target.value)}
                    />
                  </div>
                );
              })}
            </div>
          );
        };

        const hasTopNotice =
          showDivergedSiteSummary || Boolean(hasValidNumbers && row.compiled.error);

        return (
          <div className={styles['target-cell']}>
            {hasTopNotice && (
              <div className={styles['target-top-row']}>
                {showDivergedSiteSummary && (
                  <Tooltip
                    title={tr(
                      `当前站点配置：${divergedSummaryText}`,
                      `Current site config: ${divergedSummaryText}`,
                    )}
                  >
                    <span className={styles['site-summary-chip']}>{divergedSummaryText}</span>
                  </Tooltip>
                )}
                {hasValidNumbers && row.compiled.error && (
                  <span className={styles['editor-error']}>{row.compiled.error}</span>
                )}
              </div>
            )}

            {/* Layer 1 (Single-Tier): 4 Independent Comparison Capsules aligned over the 4 columns */}
            {!isMultiTier && row.tiers[0] && renderFourDiffCapsules(row.tiers[0], 0, true)}

            {/* Layer 2: Unified Plan-B 4-Column Ledger Card(s) */}
            <div className={styles['target-tiers-stack']}>
              {row.tiers.map((tier, idx) => (
                <div key={tier.id} className={styles['ledger-tray']}>
                  {isMultiTier && (
                    <div className={styles['ledger-tier-bar']}>
                      <div className={styles['tier-pad-title']}>
                        <span className={styles['tier-seq-label']}>
                          {tr(`时段 ${idx + 1}`, `Tier ${idx + 1}`)}
                        </span>
                        <TimeConditionPopover
                          tier={tier}
                          totalTiers={row.tiers.length}
                          disabled={anyBusy}
                          onChange={(sched) => handleTierScheduleEdit(row, idx, sched)}
                        />
                      </div>

                      <Tooltip title={tr('删除此计费时段', 'Remove this billing tier')}>
                        <button
                          type="button"
                          disabled={anyBusy}
                          aria-label={tr(
                            `删除第 ${idx + 1} 个计费时段`,
                            `Remove billing tier ${idx + 1}`,
                          )}
                          className={styles['tier-remove-btn']}
                          onClick={() => handleRemoveTimeSegment(row, idx)}
                        >
                          <DeleteOutlined style={{ fontSize: 12 }} />
                        </button>
                      </Tooltip>
                    </div>
                  )}

                  {isMultiTier && renderFourDiffCapsules(tier, idx, false)}

                  {renderFourLedgerFields(tier, idx)}
                </div>
              ))}
            </div>

            {/* Layer 3: Centered '+' Action to Add Time-Segmented Billing */}
            <div className={styles['add-tier-row']}>
              <button
                type="button"
                disabled={anyBusy}
                className={styles['add-tier-btn']}
                onClick={() => handleAddTimeSegment(row)}
              >
                <PlusOutlined style={{ fontSize: 11 }} />
                <span>
                  {isMultiTier
                    ? tr('添加计费时段', 'Add billing tier')
                    : tr('设置分时计费', 'Add time-tiered billing')}
                </span>
              </button>
            </div>

            {/* Layer 4: Centered Source Select + Searchable Model Picker + 1̲x Multiplier */}
            <ReferenceModelPicker
              outboundModel={row.outbound.outboundModel}
              sourceKey={row.sourceKey}
              selectedPriceId={row.activeCandidate?.priceId}
              multiplier={row.multiplier}
              sourceOptions={sourceOptions}
              candidatesInSource={row.candidatesInSource}
              activeCandidate={row.activeCandidate}
              disabled={anyBusy}
              onSourceChange={(src) => handleRowSourceChange(row, src)}
              onModelSelect={(cand) => handleRowModelSelect(row, cand)}
              onMultiplierChange={(mult) => handleRowMultiplierChange(row, mult)}
            />
          </div>
        );
      },
    },
    {
      title: tr('操作', 'Actions'),
      key: 'actions',
      width: 118,
      align: 'center',
      render: (_, row) => {
        const canWriteRow = row.comparison.hasDiffToWrite && !row.compiled.error;
        const rowBusy = writingModel === row.outbound.outboundModel;

        return (
          <div className={styles['row-actions']}>
            <Button
              size="small"
              className={`${styles['action-btn']} ${styles['confirm-write-btn']}`}
              icon={<CheckOutlined />}
              loading={rowBusy}
              disabled={!canWriteRow || (anyBusy && !rowBusy)}
              onClick={() => void executeWritebackForRows([row], row.outbound.outboundModel)}
            >
              {tr('确认写回', 'Write Back')}
            </Button>

            <Tooltip
              title={tr(
                '预览即将写回 New API 的底层倍率与计费表达式',
                'Preview underlying New API ratios and billing expression',
              )}
            >
              <Button
                size="small"
                className={styles['action-btn']}
                icon={<SlidersOutlined />}
                aria-label={tr(
                  `打开 ${row.outbound.outboundModel} 写回预览`,
                  `Open writeback preview for ${row.outbound.outboundModel}`,
                )}
                onClick={() => setInspectorModel(row.outbound.outboundModel)}
              >
                {tr('写回预览', 'Preview')}
              </Button>
            </Tooltip>
          </div>
        );
      },
    },
  ];

  const isLoading =
    site.loading || sitePricingQuery.isPending || modelsQuery.isPending || pricesQuery.isPending;

  return (
    <div className={`terminal-page ${styles['changes-page']}`}>
      <PageHeader
        headingLevel={1}
        title={tr('倍率写回', 'Price Writeback')}
        subtitle={
          site.instance
            ? tr(
                `${site.instance.data.name || '当前站点'} · 共 ${pricingRows.length} 个出站模型 · 单价、缓存读写与分时时段设置`,
                `${site.instance.data.name || 'Current site'} · ${pricingRows.length} outbound models · Token rates & time-segmented billing`,
              )
            : tr(
                '按站点出站模型设置输入、输出、缓存读、缓存写与分时价格，一键写回 New API',
                'Configure input, output, cache read/write, and time-tiered rates for outbound models and write back to New API',
              )
        }
        extra={
          <Button
            icon={<HistoryOutlined />}
            onClick={() => setHistoryOpen(true)}
            data-tour="changes-history-btn"
          >
            {tr('历史记录与回退', 'History & Rollback')}
            {changes.length > 0 ? ` (${changes.length})` : ''}
          </Button>
        }
      />

      {site.error || sitePricingQuery.error ? (
        <LoadFailure
          title={tr(
            '读取站点出站模型或远端价格失败',
            'Failed to load site outbound models or remote prices',
          )}
          error={site.error || sitePricingQuery.error}
          onRetry={() => void refreshAll()}
        />
      ) : !site.instance && !site.loading ? (
        <EmptyState
          title={tr('尚未连接 New API 站点', 'No New API Site Connected')}
          description={tr(
            '请先连接并同步你的 New API 站点，随后即可在此对比出站模型价格并一键写回。',
            'Connect and sync your New API site first to compare outbound model prices and write them back.',
          )}
        >
          <Button type="primary" onClick={() => navigate('/instances')}>
            {tr('前往连接站点', 'Connect Site')}
          </Button>
        </EmptyState>
      ) : (
        <div className={styles['workbench']}>
          {uncertainChanges.length > 0 && (
            <Notice
              tone="warning"
              title={tr(
                `有 ${uncertainChanges.length} 条历史写回记录处于「部分生效 / 待回读核对」状态，建议先核对远端实际值。`,
                `${uncertainChanges.length} writeback record(s) are partially applied or need reconciliation; please verify remote values first.`,
              )}
              action={
                <Button size="small" onClick={() => setHistoryOpen(true)}>
                  {tr('打开历史记录核对', 'Reconcile in History')}
                </Button>
              }
            />
          )}

          <StatTiles
            tiles={statTiles}
            selected={filterMode}
            onSelect={(k) => setFilterMode(k as FilterMode)}
            ariaLabel={tr('出站模型定价概览', 'Outbound model pricing overview')}
          />

          <section className={styles['control-panel']}>
            <div className={styles['toolbar-row']}>
              <div className={styles['toolbar-group']}>
                <SearchInput
                  className={styles['search']}
                  value={search}
                  onChange={setSearch}
                  label={tr('搜索出站模型', 'Search outbound models')}
                  placeholder={tr(
                    '搜索出站模型、厂商或渠道...',
                    'Search outbound model, vendor, or channel...',
                  )}
                />
                <Segmented<SortMode>
                  value={sortMode}
                  onChange={setSortMode}
                  options={[
                    { label: tr('按模型名称排序', 'By Name'), value: 'name' },
                    { label: tr('按厂商排序', 'By Vendor'), value: 'vendor' },
                  ]}
                />
              </div>

              <div className={styles['toolbar-group']}>
                <div className={styles['inline-param']}>
                  <span className={styles['inline-param-label']}>
                    {tr('汇率 1 USD =', 'FX 1 USD =')}
                  </span>
                  <Input
                    size="small"
                    aria-label={tr('人民币兑美元汇率', 'USD to CNY exchange rate')}
                    value={cnyPerUsd}
                    onFocus={() => {
                      fxInputFocusedRef.current = true;
                    }}
                    onBlur={(e) => void handleManualFxCommit(e.target.value)}
                    onPressEnter={(e) =>
                      void handleManualFxCommit((e.target as HTMLInputElement).value)
                    }
                    onChange={(e) => setCnyPerUsd(e.target.value)}
                    style={{ width: 72, fontFamily: 'var(--font-mono)', fontWeight: 600 }}
                  />
                  <span>CNY</span>
                  {fxInfo && !fxInfo.is_default && (
                    <Tooltip title={fxTooltip}>
                      <span className={styles['fx-source-badge']}>
                        {fxInfo.manual ? tr('手动', 'Manual') : tr('实时', 'Live')}
                      </span>
                    </Tooltip>
                  )}
                  <Tooltip title={fxTooltip}>
                    <Button
                      size="small"
                      type="text"
                      icon={<SyncOutlined spin={syncingFx} />}
                      loading={syncingFx}
                      aria-label={tr('从汇率源同步最新汇率', 'Sync live exchange rate')}
                      onClick={() => void handleSyncExchangeRate()}
                    />
                  </Tooltip>
                </div>

                <Button
                  size="small"
                  type="primary"
                  ghost
                  icon={<ThunderboltOutlined />}
                  disabled={pricingRows.length === 0 || anyBusy}
                  onClick={handleResetAllToReference}
                >
                  {tr('全部对齐参考价', 'Fill from Reference')}
                </Button>
              </div>
            </div>
          </section>

          {diffRows.length > 0 && (
            <div className={styles['dirty-banner']}>
              <div className={styles['dirty-banner-text']}>
                <CheckOutlined style={{ color: 'var(--success)' }} />
                <span>
                  {isEn ? (
                    <>
                      <strong>{diffRows.length}</strong> outbound model(s) differ from current site
                      prices; click &ldquo;Write Back&rdquo; per row or apply all changes at once
                    </>
                  ) : (
                    <>
                      共 <strong>{diffRows.length}</strong>{' '}
                      个出站模型的目标价格与当前站点不同；可点击单行「确认写回」逐个更新，或一键批量写回全部变动模型
                    </>
                  )}
                </span>
              </div>
              <div className={styles['dirty-banner-actions']}>
                <Button disabled={anyBusy} onClick={handleKeepAllSitePrices}>
                  {tr('全部保持现价', 'Keep Site Prices')}
                </Button>
                <Button
                  className={styles['confirm-write-btn']}
                  icon={<SaveOutlined />}
                  loading={writingBatch}
                  disabled={anyBusy}
                  onClick={() => void executeWritebackForRows(diffRows)}
                >
                  {tr(
                    `确认写回变动 (${diffRows.length})`,
                    `Write Back Changes (${diffRows.length})`,
                  )}
                </Button>
              </div>
            </div>
          )}

          <div data-tour="changes-table">
            <Table<OutboundPricingRow>
              className={`data-table ${styles['centered-table']}`}
              tableLayout="fixed"
              rowKey={(r) => r.outbound.outboundModel}
              columns={columns}
              dataSource={filteredRows}
              loading={isLoading}
              pagination={{
                current: safePage,
                pageSize,
                showSizeChanger: true,
                pageSizeOptions: ['15', '20', '50', '100'],
                onChange: (nextPage, nextSize) => {
                  if (nextSize && nextSize !== pageSize) {
                    setPageSize(nextSize);
                    setCurrentPage(1);
                  } else {
                    setCurrentPage(nextPage);
                  }
                },
                showTotal: (total, range) =>
                  tr(
                    `显示 ${range[0]}-${range[1]} / 共 ${total} 个出站模型`,
                    `${range[0]}–${range[1]} of ${total} outbound models`,
                  ),
              }}
              locale={{
                emptyText: (
                  <EmptyState
                    title={tr('没有符合条件的出站模型', 'No Matching Outbound Models')}
                    description={tr(
                      '可尝试清空筛选条件，或前往「站点模型与映射」检查渠道出站模型配置。',
                      'Try clearing filters, or check channel outbound model mappings in Site Models.',
                    )}
                  >
                    {pricingRows.length === 0 ? (
                      <Button onClick={() => navigate('/models')}>
                        {tr('前往站点模型与映射', 'Go to Site Models')}
                      </Button>
                    ) : (
                      <Button
                        onClick={() => {
                          setFilterMode('all');
                          setSearch('');
                        }}
                      >
                        {tr('显示全部模型', 'Show All Models')}
                      </Button>
                    )}
                  </EmptyState>
                ),
              }}
            />
          </div>
        </div>
      )}

      {/* Dedicated Writeback Preview Drawer */}
      <AppDrawer
        open={Boolean(inspectedRow)}
        title={
          inspectedRow
            ? tr(
                `写回预览 · ${inspectedRow.outbound.outboundModel}`,
                `Writeback Preview · ${inspectedRow.outbound.outboundModel}`,
              )
            : tr('写回预览', 'Writeback Preview')
        }
        onClose={() => setInspectorModel(null)}
        width={620}
        footerActions={<Button onClick={() => setInspectorModel(null)}>{tr('关闭', 'Close')}</Button>}
      >
        {inspectedRow && (
          <div className={styles['inspector-stack']}>
            <div className={styles['inspector-card']}>
              <div className={styles['inspector-card-head']}>
                <span className={styles['inspector-card-title']}>
                  {tr('目标写回 New API 参数预览', 'Target New API Payload Preview')}
                </span>
                <Tag tone="accent">
                  {tr('基准：$2.00 / 1M = ModelRatio 1.0', 'Base: $2.00 / 1M = ModelRatio 1.0')}
                </Tag>
              </div>

              {inspectedRow.compiled.error ? (
                <div className={styles['editor-error']}>{inspectedRow.compiled.error}</div>
              ) : inspectedRow.compiled.mode === 'ratio' && inspectedRow.compiled.ratiosPreview ? (
                <div className={styles['ratio-kv-grid']}>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>
                      {tr('模型输入倍率 (ModelRatio)', 'Input Ratio (ModelRatio)')}
                    </span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.compiled.ratiosPreview.ModelRatio}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>
                      {tr('补全输出倍率 (CompletionRatio)', 'Output Ratio (CompletionRatio)')}
                    </span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.compiled.ratiosPreview.CompletionRatio}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>
                      {tr('缓存读倍率 (CacheRatio)', 'Cache Read Ratio (CacheRatio)')}
                    </span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.compiled.ratiosPreview.CacheRatio ?? tr('未设置', 'Unset')}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>
                      {tr('缓存写倍率 (CreateCacheRatio)', 'Cache Write Ratio (CreateCacheRatio)')}
                    </span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.compiled.ratiosPreview.CreateCacheRatio ??
                        tr('未设置', 'Unset')}
                    </span>
                  </div>
                </div>
              ) : (
                <>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <span style={{ fontSize: 12, color: 'var(--muted)' }}>
                      {isEn ? (
                        <>
                          Billing mode: <code>tiered_expr</code> (Native New API time-tiered
                          expression)
                        </>
                      ) : (
                        <>
                          计费模式：<code>tiered_expr</code>（New API 原生分时计费表达式）
                        </>
                      )}
                    </span>
                    {inspectedRow.compiled.exprPreview && (
                      <CopyButton
                        text={inspectedRow.compiled.exprPreview}
                        label={tr('复制分时表达式', 'Copy tiered expression')}
                      />
                    )}
                  </div>
                  <pre className={styles['expr-code-box']}>
                    {inspectedRow.compiled.exprPreview}
                  </pre>
                </>
              )}
            </div>

            <div className={styles['inspector-card']}>
              <div className={styles['inspector-card-head']}>
                <span className={styles['inspector-card-title']}>
                  {tr('当前站点已配置底层参数', 'Current Site Configured Parameters')}
                </span>
                <StatusLabel
                  tone={inspectedRow.sitePres.kind === 'unpriced' ? 'warn' : 'success'}
                >
                  {inspectedRow.sitePres.kind === 'unpriced'
                    ? tr('未设价', 'Unpriced')
                    : inspectedRow.sitePres.kind === 'tiered'
                      ? tr('分时表达式模式', 'Time-tiered Expr')
                      : inspectedRow.sitePres.kind === 'fixed_price'
                        ? tr('固定按次', 'Per-call Fixed')
                        : inspectedRow.sitePres.kind === 'unparsed_expr'
                          ? tr('复杂表达式', 'Custom Expr')
                          : tr('标准倍率模式', 'Standard Ratios')}
                </StatusLabel>
              </div>

              {inspectedRow.sitePres.kind === 'unpriced' ? (
                <span style={{ fontSize: 13, color: 'var(--muted)' }}>
                  {tr(
                    '当前站点尚未对该模型配置任何倍率或分时表达式。',
                    'No ratios or time-tiered expression configured on the current site for this model.',
                  )}
                </span>
              ) : inspectedRow.sitePres.rawExpr ? (
                <>
                  <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
                    <CopyButton
                      text={inspectedRow.sitePres.rawExpr}
                      label={tr('复制当前站点表达式', 'Copy current site expression')}
                    />
                  </div>
                  <pre className={styles['expr-code-box']}>{inspectedRow.sitePres.rawExpr}</pre>
                </>
              ) : inspectedRow.sitePres.rawRatios ? (
                <div className={styles['ratio-kv-grid']}>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>ModelRatio</span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.sitePres.rawRatios.modelRatio ?? '—'}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>CompletionRatio</span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.sitePres.rawRatios.completionRatio ?? '1'}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>CacheRatio</span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.sitePres.rawRatios.cacheRatio ?? tr('未设置', 'Unset')}
                    </span>
                  </div>
                  <div className={styles['ratio-kv-box']}>
                    <span className={styles['ratio-kv-label']}>CreateCacheRatio</span>
                    <span className={styles['ratio-kv-val']}>
                      {inspectedRow.sitePres.rawRatios.createCacheRatio ?? tr('未设置', 'Unset')}
                    </span>
                  </div>
                </div>
              ) : (
                <pre className={styles['expr-code-box']}>
                  {JSON.stringify(inspectedRow.siteEntry?.configured ?? {}, null, 2)}
                </pre>
              )}
            </div>
          </div>
        )}
      </AppDrawer>

      {/* Clean History & Rollback Drawer */}
      <AppDrawer
        open={historyOpen}
        title={tr('写回历史记录与回退', 'Writeback History & Rollback')}
        onClose={() => {
          setHistoryOpen(false);
          if (searchParams.has('change')) setSearchParams({});
        }}
        width={760}
        footerActions={
          <Button
            onClick={() => {
              setHistoryOpen(false);
              if (searchParams.has('change')) setSearchParams({});
            }}
          >
            {tr('关闭', 'Close')}
          </Button>
        }
      >
        {changes.length === 0 ? (
          <EmptyState
            title={tr('暂无写回历史记录', 'No Writeback History Yet')}
            description={tr(
              '当你写回模型价格或渠道映射后，这里会保存每次修改前后的快照，方便随时一键回退。',
              'Snapshots before and after every model price or channel mapping writeback will appear here for one-click rollback.',
            )}
          />
        ) : (
          <div className={styles['history-stack']}>
            {changes.map((c) => {
              const st = describeChangeStatus(c.data.status, locale);
              const ops = c.data.operations ?? [];
              const busy = operatingChangeId === c.id;
              const canRollback =
                c.data.status === 'applied' || c.data.status === 'partial';
              const canReconcile =
                c.data.status === 'uncertain' || c.data.status === 'partial';
              const canApply = c.data.status === 'previewed';

              return (
                <div key={c.id} className={styles['history-card']}>
                  <div className={styles['history-card-head']}>
                    <div className={styles['history-card-title']}>
                      <StatusLabel tone={st.tone}>{st.label}</StatusLabel>
                      <span>{summarizeChangeTitle(c, locale)}</span>
                    </div>
                    <span className={styles['history-card-time']}>
                      {formatTime(c.data.created_at)}
                    </span>
                  </div>

                  {ops.length > 0 && (
                    <div className={styles['history-ops']}>
                      {ops.map((op, idx) => (
                        <div
                          key={`${op.target}-${op.model}-${idx}`}
                          className={styles['history-op-line']}
                        >
                          <span className={styles['history-op-model']}>
                            {op.model}
                            {op.channel_id
                              ? tr(` (渠道 #${op.channel_id})`, ` (Channel #${op.channel_id})`)
                              : ''}
                          </span>
                          <span>
                            {formatOpValueBrief(op, op.before, op.before_exists, locale)} →{' '}
                            <strong style={{ color: 'var(--fg)' }}>
                              {formatOpValueBrief(op, op.value, true, locale)}
                            </strong>
                          </span>
                        </div>
                      ))}
                    </div>
                  )}

                  <div className={styles['history-card-foot']}>
                    <span style={{ fontSize: 12, color: 'var(--muted)' }}>
                      {tr(`共 ${ops.length} 项配置变更`, `${ops.length} operation(s)`)}
                    </span>
                    <div className={styles['row-actions']}>
                      {canReconcile && (
                        <Button
                          size="small"
                          icon={<SyncOutlined spin={busy} />}
                          loading={busy}
                          onClick={() => void handleReconcileChange(c)}
                        >
                          {tr('回读核对', 'Reconcile')}
                        </Button>
                      )}
                      {canApply && (
                        <Button
                          size="small"
                          type="primary"
                          loading={busy}
                          onClick={() => void handleApplyPendingChange(c)}
                        >
                          {tr('立即写回', 'Apply Now')}
                        </Button>
                      )}
                      {canRollback && (
                        <ConfirmAction
                          title={tr('确认回退此次修改？', 'Roll back this change?')}
                          description={tr(
                            '将按此次修改前保存的远端快照，把对应模型价格或渠道映射恢复到修改前的状态。',
                            'Restores the affected model prices or channel mappings on the remote site to their pre-change snapshot.',
                          )}
                          confirmLabel={tr('确认回退', 'Roll Back')}
                          onConfirm={() => handleRollbackChange(c)}
                        >
                          <Button size="small" icon={<RollbackOutlined />} loading={busy}>
                            {tr('回退此次修改', 'Roll Back')}
                          </Button>
                        </ConfirmAction>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </AppDrawer>
    </div>
  );
};

export default ChangesPage;
