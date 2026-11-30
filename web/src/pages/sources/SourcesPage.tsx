import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Input, Segmented, Spin, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  DownOutlined,
  EditOutlined,
  EyeOutlined,
  FileTextOutlined,
  KeyOutlined,
  PlusOutlined,
  ReloadOutlined,
  StopOutlined,
  SyncOutlined,
  ThunderboltOutlined,
  UpOutlined,
} from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import {
  AppDrawer,
  CopyButton,
  EmptyState,
  MarkdownContentViewer,
  PageHeader,
  SearchInput,
  StatTiles,
  StatusLabel,
  Tag,
  Toolbar,
  type StatTile,
  type StatusTone,
} from '../../components/common';
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { api } from '../../services/api';
import { useI18n, type Locale } from '../../i18n';
import { localizeLegacyNote, localizeSourceName } from '../../i18n/catalogNames';
import type {
  EvidenceDetail,
  ModelData,
  OpenRouterConflictItem,
  OpenRouterNewModelDiscovery,
  PriceComponent,
  PriceData,
  PriceExtendedPricing,
  Resource,
  SourceData,
  SourceFetchHistoryItem,
  SourceTargetItem,
} from '../../types/api';
import {
  compareReleaseDateDesc,
  compareSourceOrder,
  isChannelPriceRecord,
  isOfficialPriceRecord,
  isPureAggregatorSource,
  type CatalogViewScope,
} from '../../utils/catalogScope';
import { formatShortTime, formatTime } from '../../utils/format';
import { getTargetRoleShortLabel } from '../../utils/sourceTargets';
import { SourceTargetsPanel, type RunningTargetJob } from './SourceTargetsPanel';
import styles from './SourcesPage.module.css';

function formatByteSize(bytes?: number): string {
  if (!bytes || bytes <= 0) return '';
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function formatFetchRecordTime(raw?: string | null): string {
  if (!raw) return '—';
  const trimmed = raw.trim();
  if (/^\d{4}-\d{2}-\d{2}$/.test(trimmed)) return trimmed;
  return formatTime(trimmed);
}

function buildBundledBaselineMarkdown(
  sourceName: string,
  checkedAt: string,
  rows: VendorModelPriceRow[],
  locale: Locale,
): string {
  const isEn = locale === 'en';
  const legacyRows = rows.filter((r) => r.isLegacy);
  const displayRows = legacyRows.length > 0 ? legacyRows : rows;
  const header = isEn
    ? `# ${sourceName} Built-in Price List Baseline (${formatFetchRecordTime(checkedAt)})\n\nSeeded official baseline prices bundled with this release (${displayRows.length} models).`
    : `# ${sourceName} 内置价格清单基线 (${formatFetchRecordTime(checkedAt)})\n\n部署项目时随安装包预置的官方价格基线（共 ${displayRows.length} 个模型）。`;
  if (displayRows.length === 0) {
    return header;
  }
  const tableHeader = isEn
    ? '| Model ID | Currency | Input (/1M) | Output (/1M) | Cache Read (/1M) | Note |\n| --- | --- | --- | --- | --- | --- |'
    : '| 模型标识 | 币种 | 输入 (/1M) | 输出 (/1M) | 缓存读取 (/1M) | 说明 |\n| --- | --- | --- | --- | --- | --- |';
  const lines = displayRows.map((r) => {
    const note = r.legacyNote ? localizeLegacyNote(r.legacyNote, locale) ?? r.legacyNote : '';
    return `| ${r.officialId} | ${r.currency} | ${formatPriceCell(r.inputPer1M, r.currency, locale)} | ${formatPriceCell(r.outputPer1M, r.currency, locale)} | ${formatPriceCell(r.cacheReadPer1M, r.currency, locale)} | ${note || '—'} |`;
  });
  return `${header}\n\n${tableHeader}\n${lines.join('\n')}`;
}

type SourceFilter = 'all' | 'fetched' | 'not_refreshed' | 'failed';

function getPrimaryUrl(data: SourceData): string {
  if (data.parser?.url) return data.parser.url;
  if (data.pricing?.urls && data.pricing.urls.length > 0) return data.pricing.urls[0];
  if (data.identity?.urls && data.identity.urls.length > 0) return data.identity.urls[0];
  return '';
}

function getReleaseDateUrl(data: SourceData): string {
  if (data.release_dates?.urls && data.release_dates.urls.length > 0) {
    return data.release_dates.urls[0];
  }
  return '';
}

function describeSourceStatus(
  data: SourceData,
  totalCount: number,
  liveCount: number = totalCount,
  locale: Locale = 'zh',
): { label: string; tone: StatusTone; detail?: string } {
  const isEn = locale === 'en';
  const status = data.status;
  const legacyCount = Math.max(0, totalCount - liveCount);
  if (liveCount > 0 || status === 'normalized') {
    const count = totalCount > 0 ? totalCount : (data.normalized_models ?? 0);
    return {
      label:
        count > 0
          ? isEn
            ? `Fetched (${count} models)`
            : `已获取 (${count} 个模型)`
          : isEn
            ? 'Prices fetched'
            : '已获取价格',
      tone: 'success',
      detail:
        legacyCount > 0
          ? isEn
            ? `Active official: ${liveCount} · Legacy archive: ${legacyCount}`
            : `现行官方在售 ${liveCount} 个 · 历史归档参考 ${legacyCount} 个`
          : undefined,
    };
  }
  if (status === 'fetched_requires_extraction') {
    return {
      label:
        totalCount > 0
          ? isEn
            ? `Page fetched (${legacyCount} legacy)`
            : `已抓页面 (${legacyCount} 个旧版)`
          : isEn
            ? 'Page fetched (0 models)'
            : '已抓页面 (0 个模型)',
      tone: 'accent',
    };
  }
  if (status === 'partial_failure' || status === 'failed') {
    return {
      label:
        totalCount > 0
          ? isEn
            ? `Fetch failed (${legacyCount} legacy)`
            : `获取失败 (含 ${legacyCount} 旧版)`
          : isEn
            ? 'Fetch failed'
            : '获取失败',
      tone: 'danger',
    };
  }
  if (totalCount > 0) {
    return {
      label: isEn ? `Legacy archive (${totalCount} models)` : `历史归档 (${totalCount} 个模型)`,
      tone: 'neutral',
      detail: isEn
        ? 'Live prices not fetched yet; showing bundled historical official reference prices'
        : '尚未拉取实时价格，当前展示预置历史官方参考价',
    };
  }
  return { label: isEn ? 'Not fetched' : '未获取', tone: 'neutral' };
}

interface VendorModelPriceRow {
  key: string;
  officialId: string;
  displayName?: string;
  releasedAt?: string;
  publisherId: string;
  currency: string;
  isLegacy?: boolean;
  legacyNote?: string;
  inputPer1M: number | null;
  outputPer1M: number | null;
  cacheReadPer1M: number | null;
  cacheReadOffpeakPer1M: number | null;
  cacheWritePer1M: number | null;
  inputOffpeakPer1M: number | null;
  outputOffpeakPer1M: number | null;
  specialRuleDisplay?: string;
  scheduleSummary?: string;
  excludeHolidays?: boolean;
  extendedPricing?: PriceExtendedPricing;
  modelRatio: string | null;
  completionRatio: string | null;
  cacheRatio: string | null;
  createCacheRatio: string | null;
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

function formatOffpeakRuleLabel(
  inputPer1M: number | null,
  inputOffpeakPer1M: number | null,
  locale: Locale,
): string {
  if (inputPer1M !== null && inputPer1M > 0 && inputOffpeakPer1M !== null && inputOffpeakPer1M > 0) {
    if (locale === 'en') {
      if (inputOffpeakPer1M < inputPer1M) {
        const pctOff = Number(((1 - inputOffpeakPer1M / inputPer1M) * 100).toFixed(1));
        return `Off-peak ${pctOff}% off`;
      }
      return 'Off-peak pricing';
    }
    const zhe = Number(((inputOffpeakPer1M / inputPer1M) * 10).toFixed(2));
    return `谷时 ${zhe} 折`;
  }
  return locale === 'en' ? 'Off-peak discount' : '分时优惠';
}

const StackedPriceCell: React.FC<{
  peak: number | null;
  offpeak?: number | null;
  currency: string;
  locale: Locale;
}> = ({ peak, offpeak = null, currency, locale }) => {
  if (peak === null) {
    return <span className={styles['price-muted']}>—</span>;
  }
  if (offpeak !== null && offpeak >= 0 && offpeak !== peak) {
    const peakPrefix = locale === 'en' ? 'Peak' : '峰';
    const offpeakPrefix = locale === 'en' ? 'Off-peak' : '谷';
    return (
      <div className={styles['price-stack']}>
        <span className={styles['price-line-peak']}>
          {peakPrefix} {formatPriceCell(peak, currency, locale)}
        </span>
        <span className={styles['price-line-offpeak']}>
          {offpeakPrefix} {formatPriceCell(offpeak, currency, locale)}
        </span>
      </div>
    );
  }
  return <span className={styles['price-value']}>{formatPriceCell(peak, currency, locale)}</span>;
};

export const SourcesPage: React.FC = () => {
  const { locale, isEn, tr } = useI18n();
  const toast = useToast();
  const queryClient = useQueryClient();

  const [viewScope, setViewScope] = React.useState<CatalogViewScope>('official');
  const [filter, setFilter] = React.useState<SourceFilter>('all');
  const [search, setSearch] = React.useState('');
  const [refreshingId, setRefreshingId] = React.useState<string | null>(null);

  const handleSwitchScope = React.useCallback((nextScope: CatalogViewScope) => {
    setViewScope(nextScope);
    setFilter('all');
    setSearch('');
    setPriceSourceId(null);
    setPathSourceId(null);
  }, []);

  // Prices drawer state ("查看价格")
  const [priceSourceId, setPriceSourceId] = React.useState<string | null>(null);
  const [modelSearch, setModelSearch] = React.useState('');

  // Path, collection targets & fetch history drawer state ("采集配置")
  const [pathSourceId, setPathSourceId] = React.useState<string | null>(null);
  const [runningTargets, setRunningTargets] = React.useState<Record<string, RunningTargetJob>>({});
  const [expandedSeqs, setExpandedSeqs] = React.useState<Record<number, boolean>>({});
  const [pageIdxBySeq, setPageIdxBySeq] = React.useState<Record<number, number>>({});
  const [evidenceCache, setEvidenceCache] = React.useState<Record<string, EvidenceDetail>>({});
  const [loadingEvidenceId, setLoadingEvidenceId] = React.useState<string | null>(null);

  // Create source drawer state
  const [createDrawerOpen, setCreateDrawerOpen] = React.useState(false);
  const [newName, setNewName] = React.useState('');
  const [newUrl, setNewUrl] = React.useState('');
  const [newReleaseUrl, setNewReleaseUrl] = React.useState('');
  const [creatingSource, setCreatingSource] = React.useState(false);

  // Conflict & new-model resolution drawer state (only shown when real conflicts/discoveries exist)
  const [conflictDrawerOpen, setConflictDrawerOpen] = React.useState(false);
  const [conflictFilterSource, setConflictFilterSource] = React.useState<string>('all');
  const [conflictTab, setConflictTab] = React.useState<'conflicts' | 'new_models'>('conflicts');
  const [resolvingKey, setResolvingKey] = React.useState<string | null>(null);
  const [adoptAllProgress, setAdoptAllProgress] = React.useState<{ done: number; total: number } | null>(null);
  const [refreshingOpenRouterForCheck, setRefreshingOpenRouterForCheck] = React.useState(false);

  // Global Artificial Analysis API Key drawer state
  const [extensionsDrawerOpen, setExtensionsDrawerOpen] = React.useState(false);
  const [aaKeyInput, setAaKeyInput] = React.useState('');
  const [savingAaConfig, setSavingAaConfig] = React.useState(false);
  const [syncingAa, setSyncingAa] = React.useState(false);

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

  const conflictsQuery = useQuery({
    queryKey: ['openrouter-conflicts'],
    queryFn: () => api.getOpenRouterConflicts(),
    staleTime: 30_000,
  });

  const aaConfigQuery = useQuery({
    queryKey: ['ext-artificial-analysis'],
    queryFn: () => api.getArtificialAnalysisConfig(),
    enabled: extensionsDrawerOpen,
  });

  const conflictCountBySource = React.useMemo(() => {
    const map = new Map<string, number>();
    for (const c of conflictsQuery.data?.conflicts ?? []) {
      if (!c.resolved) {
        map.set(c.source_id, (map.get(c.source_id) ?? 0) + 1);
      }
    }
    return map;
  }, [conflictsQuery.data?.conflicts]);

  // Group extracted model prices by source_id into official vs channel reference pools
  const { officialPricesBySource, channelPricesBySource } = React.useMemo(() => {
    const sourceMap = new Map<string, Resource<SourceData>>();
    for (const s of sourcesQuery.data?.items ?? []) {
      sourceMap.set(s.id, s);
    }
    const modelMap = new Map<string, Resource<ModelData>>();
    for (const m of modelsQuery.data?.items ?? []) {
      modelMap.set(m.id, m);
    }

    const officialGrouped = new Map<string, VendorModelPriceRow[]>();
    const channelGrouped = new Map<string, VendorModelPriceRow[]>();
    for (const p of pricesQuery.data?.items ?? []) {
      const sourceId = p.data.source_id || p.data.provider_id || '';
      if (!sourceId) continue;

      const modelRes = modelMap.get(p.data.model_id);
      const sourceObj = sourceMap.get(sourceId);
      const isOfficial = isOfficialPriceRecord(p.data, modelRes?.data, sourceObj?.data);
      const isChannel = isChannelPriceRecord(p.data, modelRes?.data, sourceObj?.data);
      if (!isOfficial && !isChannel) continue;

      const officialId = modelRes?.data.official_id || p.data.model_id;
      const displayName = modelRes?.data.display_name;
      const publisherId = modelRes?.data.publisher_id || '';
      const currency = (p.data.currency || 'USD').toUpperCase();
      const comps = p.data.components ?? [];

      const inputComp = comps.find((c) => c.dimension === 'input');
      const inputOffpeakComp = comps.find((c) => c.dimension === 'input_offpeak');
      const outputComp = comps.find((c) => c.dimension === 'output');
      const outputOffpeakComp = comps.find((c) => c.dimension === 'output_offpeak');
      const cacheReadComp = comps.find((c) => c.dimension === 'cache_read');
      const cacheReadOffpeakComp = comps.find((c) => c.dimension === 'cache_read_offpeak');
      const cacheWriteComp = comps.find((c) => c.dimension === 'cache_write' || c.dimension === 'cache_write_5m');

      const inputPer1M = toPerMillionNumber(inputComp);
      const inputOffpeakPer1M = toPerMillionNumber(inputOffpeakComp);
      const outputPer1M = toPerMillionNumber(outputComp);
      const outputOffpeakPer1M = toPerMillionNumber(outputOffpeakComp);
      const cacheReadPer1M = toPerMillionNumber(cacheReadComp);
      const cacheReadOffpeakPer1M = toPerMillionNumber(cacheReadOffpeakComp);
      const cacheWritePer1M = toPerMillionNumber(cacheWriteComp);

      let specialRuleDisplay: string | undefined = undefined;
      if (inputOffpeakPer1M !== null || outputOffpeakPer1M !== null || cacheReadOffpeakPer1M !== null) {
        specialRuleDisplay = formatOffpeakRuleLabel(inputPer1M, inputOffpeakPer1M, locale);
      }

      let modelRatio: string | null = null;
      let completionRatio: string | null = null;
      let cacheRatio: string | null = null;
      let createCacheRatio: string | null = null;
      if (currency === 'USD' && inputPer1M !== null && inputPer1M > 0 && !specialRuleDisplay) {
        const usdPer1M = inputPer1M;
        modelRatio = formatCleanDecimal(usdPer1M / 2);
        if (outputPer1M !== null && outputPer1M >= 0) {
          completionRatio = formatCleanDecimal(outputPer1M / inputPer1M);
        }
        if (cacheReadPer1M !== null && cacheReadPer1M >= 0) {
          cacheRatio = formatCleanDecimal(cacheReadPer1M / inputPer1M);
        }
        if (cacheWritePer1M !== null && cacheWritePer1M >= 0) {
          createCacheRatio = formatCleanDecimal(cacheWritePer1M / inputPer1M);
        }
      }

      const isLegacy = Boolean(
        p.data.legacy ||
          modelRes?.data.legacy ||
          modelRes?.data.status === 'legacy' ||
          p.data.status === 'historical_reference',
      );
      const legacyNote = p.data.legacy_note || modelRes?.data.legacy_note;

      const row: VendorModelPriceRow = {
        key: p.id,
        officialId,
        displayName,
        releasedAt: modelRes?.data.released_at || undefined,
        publisherId,
        currency,
        isLegacy,
        legacyNote,
        inputPer1M,
        outputPer1M,
        cacheReadPer1M,
        cacheReadOffpeakPer1M,
        cacheWritePer1M,
        inputOffpeakPer1M,
        outputOffpeakPer1M,
        specialRuleDisplay,
        scheduleSummary: p.data.schedule?.peak_summary,
        excludeHolidays: Boolean(p.data.schedule?.exclude_holidays),
        extendedPricing: p.data.extended_pricing,
        modelRatio,
        completionRatio,
        cacheRatio,
        createCacheRatio,
      };

      const targetGroup = isOfficial ? officialGrouped : channelGrouped;
      const list = targetGroup.get(sourceId) ?? [];
      list.push(row);
      targetGroup.set(sourceId, list);
    }

    const sortList = (grouped: Map<string, VendorModelPriceRow[]>) => {
      for (const [, list] of grouped) {
        list.sort(
          (a, b) =>
            compareReleaseDateDesc(a.releasedAt, b.releasedAt) ||
            (a.isLegacy ? 1 : 0) - (b.isLegacy ? 1 : 0) ||
            a.officialId.localeCompare(b.officialId),
        );
      }
    };
    sortList(officialGrouped);
    sortList(channelGrouped);
    return { officialPricesBySource: officialGrouped, channelPricesBySource: channelGrouped };
  }, [sourcesQuery.data?.items, modelsQuery.data?.items, pricesQuery.data?.items, locale]);

  const pricesBySource = viewScope === 'channel' ? channelPricesBySource : officialPricesBySource;

  const { officialSortedSources, channelSortedSources } = React.useMemo(() => {
    const items = [...(sourcesQuery.data?.items ?? [])];
    items.sort((a, b) => compareSourceOrder(a.id, b.id));
    const officialList = items.filter((s) => !isPureAggregatorSource(s.id, s.data));
    const channelList = items
      .filter(
        (s) =>
          isPureAggregatorSource(s.id, s.data) ||
          (channelPricesBySource.get(s.id)?.length ?? 0) > 0,
      )
      .sort((a, b) => {
        const aggA = isPureAggregatorSource(a.id, a.data) ? 0 : 1;
        const aggB = isPureAggregatorSource(b.id, b.data) ? 0 : 1;
        if (aggA !== aggB) return aggA - aggB;
        return compareSourceOrder(a.id, b.id);
      });
    return { officialSortedSources: officialList, channelSortedSources: channelList };
  }, [sourcesQuery.data?.items, channelPricesBySource]);

  const sortedSources = viewScope === 'channel' ? channelSortedSources : officialSortedSources;

  const priceSource = React.useMemo(
    () => sortedSources.find((s) => s.id === priceSourceId) ?? null,
    [sortedSources, priceSourceId],
  );

  const pathSource = React.useMemo(
    () => sortedSources.find((s) => s.id === pathSourceId) ?? null,
    [sortedSources, pathSourceId],
  );

  const fetchHistoryQuery = useQuery({
    queryKey: ['source-fetch-history', pathSourceId],
    queryFn: () => api.getSourceFetchHistory(pathSourceId!),
    enabled: Boolean(pathSourceId),
  });

  const fetchHistoryItems: SourceFetchHistoryItem[] = React.useMemo(() => {
    const items = fetchHistoryQuery.data?.items;
    if (items && items.length > 0) return items;
    if (pathSource && (pathSource.data.latest_evidence?.length ?? 0) > 0) {
      return [
        {
          seq: 1,
          source_id: pathSource.id,
          checked_at:
            pathSource.data.latest_evidence![0]?.checked_at ||
            pathSource.data.last_checked_at ||
            '',
          origin: 'live_fetch',
          status: pathSource.data.status || 'normalized',
          url: getPrimaryUrl(pathSource.data),
          normalized_models: pathSource.data.normalized_models ?? 0,
          evidence: pathSource.data.latest_evidence,
          errors: pathSource.data.last_errors,
        },
      ];
    }
    return [];
  }, [fetchHistoryQuery.data?.items, pathSource]);

  const activeNeededEvidenceIds = React.useMemo(() => {
    const ids: string[] = [];
    for (const rec of fetchHistoryItems) {
      if (!expandedSeqs[rec.seq]) continue;
      const evList = rec.evidence ?? [];
      if (evList.length === 0) continue;
      const pageIdx = pageIdxBySeq[rec.seq] ?? 0;
      const targetEv = evList[pageIdx] ?? evList[0];
      if (targetEv?.id && !evidenceCache[targetEv.id]) {
        ids.push(targetEv.id);
      }
    }
    return ids;
  }, [fetchHistoryItems, expandedSeqs, pageIdxBySeq, evidenceCache]);

  React.useEffect(() => {
    const nextEvId = activeNeededEvidenceIds[0];
    if (!pathSourceId || !nextEvId) {
      return;
    }
    let cancelled = false;
    setLoadingEvidenceId(nextEvId);
    api
      .getEvidence(nextEvId)
      .then((detail) => {
        if (!cancelled) {
          setEvidenceCache((prev) => ({ ...prev, [nextEvId]: detail }));
        }
      })
      .catch((err) => {
        if (!cancelled) {
          toast.error(tr('读取原始页面失败', 'Failed to load raw page content'), { error: err });
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoadingEvidenceId((cur) => (cur === nextEvId ? null : cur));
        }
      });
    return () => {
      cancelled = true;
    };
  }, [pathSourceId, activeNeededEvidenceIds, toast, tr]);

  // Dedicated query for the currently opened prices drawer, guarantees 100% full model list
  const vendorPricesQuery = useQuery({
    queryKey: ['prices', priceSourceId],
    queryFn: () =>
      api.listAllResources<PriceData>('prices', { source_id: priceSourceId! }),
    enabled: Boolean(priceSourceId),
  });

  const vendorModelsQuery = useQuery({
    queryKey: ['models', priceSourceId],
    queryFn: () =>
      api.listAllResources<ModelData>('models', { source_id: priceSourceId! }),
    enabled: Boolean(priceSourceId),
  });

  const scopedActiveVendorPrices = React.useMemo(() => {
    if (!priceSource) return [];

    const sourcePrices = vendorPricesQuery.data?.items;
    let list: VendorModelPriceRow[] = [];

    if (sourcePrices && sourcePrices.length > 0) {
      const modelMap = new Map<string, Resource<ModelData>>();
      for (const m of vendorModelsQuery.data?.items ?? []) {
        modelMap.set(m.id, m);
      }
      for (const m of modelsQuery.data?.items ?? []) {
        if (!modelMap.has(m.id)) {
          modelMap.set(m.id, m);
        }
      }

      for (const p of sourcePrices) {
        const modelRes = modelMap.get(p.data.model_id);
        const matchesScope =
          viewScope === 'channel'
            ? isChannelPriceRecord(p.data, modelRes?.data, priceSource.data)
            : isOfficialPriceRecord(p.data, modelRes?.data, priceSource.data);
        if (!matchesScope) {
          continue;
        }

        const officialId = modelRes?.data.official_id || p.data.model_id;
        const displayName = modelRes?.data.display_name;
        const publisherId = modelRes?.data.publisher_id || priceSource.data.publisher_id || priceSource.id;
        const currency = (p.data.currency || 'USD').toUpperCase();
        const comps = p.data.components ?? [];

        const inputComp = comps.find((c) => c.dimension === 'input');
        const inputOffpeakComp = comps.find((c) => c.dimension === 'input_offpeak');
        const outputComp = comps.find((c) => c.dimension === 'output');
        const outputOffpeakComp = comps.find((c) => c.dimension === 'output_offpeak');
        const cacheReadComp = comps.find((c) => c.dimension === 'cache_read');
        const cacheReadOffpeakComp = comps.find((c) => c.dimension === 'cache_read_offpeak');
        const cacheWriteComp = comps.find((c) => c.dimension === 'cache_write' || c.dimension === 'cache_write_5m');

        const inputPer1M = toPerMillionNumber(inputComp);
        const inputOffpeakPer1M = toPerMillionNumber(inputOffpeakComp);
        const outputPer1M = toPerMillionNumber(outputComp);
        const outputOffpeakPer1M = toPerMillionNumber(outputOffpeakComp);
        const cacheReadPer1M = toPerMillionNumber(cacheReadComp);
        const cacheReadOffpeakPer1M = toPerMillionNumber(cacheReadOffpeakComp);
        const cacheWritePer1M = toPerMillionNumber(cacheWriteComp);

        let specialRuleDisplay: string | undefined = undefined;
        if (inputOffpeakPer1M !== null || outputOffpeakPer1M !== null || cacheReadOffpeakPer1M !== null) {
          specialRuleDisplay = formatOffpeakRuleLabel(inputPer1M, inputOffpeakPer1M, locale);
        }

        let modelRatio: string | null = null;
        let completionRatio: string | null = null;
        let cacheRatio: string | null = null;
        let createCacheRatio: string | null = null;
        if (inputPer1M !== null && inputPer1M > 0) {
          const usdPer1M = currency === 'CNY' ? inputPer1M / 7.2 : inputPer1M;
          modelRatio = formatCleanDecimal(usdPer1M / 2);
          if (outputPer1M !== null && outputPer1M >= 0) {
            completionRatio = formatCleanDecimal(outputPer1M / inputPer1M);
          }
          if (cacheReadPer1M !== null && cacheReadPer1M >= 0) {
            cacheRatio = formatCleanDecimal(cacheReadPer1M / inputPer1M);
          }
          if (cacheWritePer1M !== null && cacheWritePer1M >= 0) {
            createCacheRatio = formatCleanDecimal(cacheWritePer1M / inputPer1M);
          }
        }

        const isLegacy = Boolean(
          p.data.legacy ||
            modelRes?.data.legacy ||
            modelRes?.data.status === 'legacy' ||
            p.data.status === 'historical_reference',
        );
        const legacyNote = p.data.legacy_note || modelRes?.data.legacy_note;

        list.push({
          key: p.id,
          officialId,
          displayName,
          releasedAt: modelRes?.data.released_at || undefined,
          publisherId,
          currency,
          isLegacy,
          legacyNote,
          inputPer1M,
          outputPer1M,
          cacheReadPer1M,
          cacheReadOffpeakPer1M,
          cacheWritePer1M,
          inputOffpeakPer1M,
          outputOffpeakPer1M,
          specialRuleDisplay,
          scheduleSummary: p.data.schedule?.peak_summary,
          excludeHolidays: Boolean(p.data.schedule?.exclude_holidays),
          extendedPricing: p.data.extended_pricing,
          modelRatio,
          completionRatio,
          cacheRatio,
          createCacheRatio,
        });
      }
      list.sort(
        (a, b) =>
          compareReleaseDateDesc(a.releasedAt, b.releasedAt) ||
          (a.isLegacy ? 1 : 0) - (b.isLegacy ? 1 : 0) ||
          a.officialId.localeCompare(b.officialId),
      );
    } else {
      list = pricesBySource.get(priceSource.id) ?? [];
    }

    return list;
  }, [
    priceSource,
    vendorPricesQuery.data?.items,
    vendorModelsQuery.data?.items,
    modelsQuery.data?.items,
    pricesBySource,
    viewScope,
    locale,
  ]);

  const activeVendorPrices = React.useMemo(() => {
    const q = modelSearch.trim().toLowerCase();
    if (!q) return scopedActiveVendorPrices;
    return scopedActiveVendorPrices.filter((r) => {
      const localizedNote = r.legacyNote ? localizeLegacyNote(r.legacyNote, locale) ?? '' : '';
      return (
        r.officialId.toLowerCase().includes(q) ||
        (r.displayName ?? '').toLowerCase().includes(q) ||
        (r.legacyNote ?? '').toLowerCase().includes(q) ||
        localizedNote.toLowerCase().includes(q) ||
        ((q === '旧' || q === 'legacy') && Boolean(r.isLegacy))
      );
    });
  }, [scopedActiveVendorPrices, modelSearch, locale]);

  // Batch sync state
  const [batchState, setBatchState] = React.useState<{
    running: boolean;
    mode: 'all' | 'pending' | 'failed' | null;
    total: number;
    current: number;
    currentId: string;
    currentRawName: string;
  } | null>(null);

  const batchAbortRef = React.useRef(false);

  const handleRunBatch = async (mode: 'all' | 'pending' | 'failed') => {
    let targets: Resource<SourceData>[] = [];
    if (mode === 'all') {
      targets = sortedSources;
    } else if (mode === 'pending') {
      targets = sortedSources.filter((s) => {
        const rows = pricesBySource.get(s.id) ?? [];
        const liveCount = rows.filter((r) => !r.isLegacy).length;
        return liveCount === 0 && (!s.data.status || s.data.status === 'not_refreshed');
      });
    } else if (mode === 'failed') {
      targets = sortedSources.filter(
        (s) => s.data.status === 'failed' || s.data.status === 'partial_failure',
      );
    }

    if (targets.length === 0) {
      toast.info(
        tr('当前分类下没有需要同步的厂商价格源', 'No vendor price sources to sync in this category'),
      );
      return;
    }

    batchAbortRef.current = false;
    setBatchState({
      running: true,
      mode,
      total: targets.length,
      current: 1,
      currentId: targets[0].id,
      currentRawName: targets[0].data.name || targets[0].id,
    });

    let successCount = 0;
    for (let i = 0; i < targets.length; i++) {
      if (batchAbortRef.current) {
        toast.info(tr('批量同步已由用户中止', 'Batch sync aborted by user'));
        break;
      }
      const item = targets[i];
      setBatchState({
        running: true,
        mode,
        total: targets.length,
        current: i + 1,
        currentId: item.id,
        currentRawName: item.data.name || item.id,
      });

      try {
        const job = await api.waitForJob(await api.refreshSource(item.id));
        if (!['failed', 'partial_failure'].includes(job.data.result?.status)) successCount++;
      } catch (err) {
        console.warn(`[Batch] Failed to sync source ${item.id}:`, err);
      }
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['sources'] }),
        queryClient.invalidateQueries({ queryKey: ['source-targets', item.id] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
        queryClient.invalidateQueries({ queryKey: ['source-fetch-history'] }),
        queryClient.invalidateQueries({ queryKey: ['calendars'] }),
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
      ]);
    }

    setBatchState(null);
    const summary = tr(
      `批量操作已完成 (${successCount}/${targets.length} 成功)`,
      `Batch sync completed (${successCount}/${targets.length} succeeded)`,
    );
    if (successCount === targets.length) toast.success(summary);
    else
      toast.warning(summary, {
        detail: tr(
          '存在失败、部分失败或未执行的来源，请查看各来源状态。',
          'Some sources failed, partially failed, or were skipped. Check each source status for details.',
        ),
      });
  };

  const handleAbortBatch = () => {
    batchAbortRef.current = true;
  };

  const fetchedCount = sortedSources.filter((s) => {
    const rows = pricesBySource.get(s.id) ?? [];
    const liveCount = rows.filter((r) => !r.isLegacy).length;
    return (
      liveCount > 0 ||
      s.data.status === 'normalized' ||
      s.data.status === 'fetched_requires_extraction'
    );
  }).length;
  const failedCount = sortedSources.filter(
    (s) => s.data.status === 'failed' || s.data.status === 'partial_failure',
  ).length;
  const notRefreshedCount = sortedSources.filter((s) => {
    const rows = pricesBySource.get(s.id) ?? [];
    const liveCount = rows.filter((r) => !r.isLegacy).length;
    return liveCount === 0 && (!s.data.status || s.data.status === 'not_refreshed');
  }).length;

  const filteredSources = React.useMemo(() => {
    const q = search.trim().toLowerCase();
    return sortedSources.filter((s) => {
      const st = s.data.status || 'not_refreshed';
      const rows = pricesBySource.get(s.id) ?? [];
      const liveCount = rows.filter((r) => !r.isLegacy).length;
      const isFetched =
        liveCount > 0 || st === 'normalized' || st === 'fetched_requires_extraction';
      if (filter === 'fetched' && !isFetched) return false;
      if (filter === 'failed' && st !== 'failed' && st !== 'partial_failure') return false;
      if (filter === 'not_refreshed' && (isFetched || st !== 'not_refreshed')) return false;
      if (!q) return true;
      const url = getPrimaryUrl(s.data).toLowerCase();
      const releaseUrl = getReleaseDateUrl(s.data).toLowerCase();
      const rawName = s.data.name ?? '';
      const zhName = localizeSourceName(s.id, rawName || s.id, 'zh');
      const enName = localizeSourceName(s.id, rawName || s.id, 'en');
      return (
        s.id.toLowerCase().includes(q) ||
        rawName.toLowerCase().includes(q) ||
        zhName.toLowerCase().includes(q) ||
        enName.toLowerCase().includes(q) ||
        url.includes(q) ||
        releaseUrl.includes(q)
      );
    });
  }, [sortedSources, pricesBySource, filter, search]);

  const openPricesDrawer = (record: Resource<SourceData>) => {
    setPathSourceId(null);
    setPriceSourceId(record.id);
    setModelSearch('');
  };

  const openPathDrawer = (record: Resource<SourceData>) => {
    setPriceSourceId(null);
    setPathSourceId(record.id);
    setExpandedSeqs({});
    setPageIdxBySeq({});
  };

  const handleRefreshTarget = React.useCallback(
    async (sourceId: string, target: SourceTargetItem) => {
      const runKey = `${sourceId}:${target.id}`;
      const targetName = target.label || target.id;
      try {
        const startedJob = await api.startSourceTargetRefresh(sourceId, target.id);
        setRunningTargets((prev) => ({
          ...prev,
          [runKey]: {
            sourceId,
            targetId: target.id,
            jobId: startedJob.id,
            status: startedJob.data.status || 'queued',
            fetchedCount: 0,
            failedCount: 0,
          },
        }));

        const completedJob = await api.waitForJob(startedJob, (ev) => {
          if (ev.type === 'job.started') {
            setRunningTargets((prev) =>
              prev[runKey] ? { ...prev, [runKey]: { ...prev[runKey], status: 'running' } } : prev,
            );
          } else if (ev.type === 'source.fetched') {
            if (!ev.data?.target_id || ev.data.target_id === target.id) {
              setRunningTargets((prev) =>
                prev[runKey]
                  ? {
                      ...prev,
                      [runKey]: {
                        ...prev[runKey],
                        status: 'running',
                        fetchedCount: prev[runKey].fetchedCount + 1,
                      },
                    }
                  : prev,
              );
            }
          } else if (ev.type === 'source.fetch.failed') {
            if (!ev.data?.target_id || ev.data.target_id === target.id) {
              setRunningTargets((prev) =>
                prev[runKey]
                  ? {
                      ...prev,
                      [runKey]: {
                        ...prev[runKey],
                        status: 'running',
                        failedCount: prev[runKey].failedCount + 1,
                      },
                    }
                  : prev,
              );
            }
          }
        });

        const res = completedJob.data?.result ?? {};
        const status = String(res.status || '');
        if (status === 'partial_failure') {
          toast.warning(tr(`入口「${targetName}」部分成功`, `Target "${targetName}" partially succeeded`), {
            detail: tr('请展开该入口的错误详情查看失败项。', 'Expand error details on this target row for failures.'),
          });
        } else if (status === 'fetched_requires_extraction') {
          toast.info(tr(`入口「${targetName}」已获取网页`, `Target "${targetName}" fetched`), {
            detail: tr('已获取网页，未识别可入库的新数据。', 'Page fetched; no new structured data recognized.'),
          });
        } else {
          const matched = typeof res.records_matched === 'number' ? res.records_matched : undefined;
          const updated = typeof res.models_updated === 'number' ? res.models_updated : undefined;
          const norm = typeof res.normalized_models === 'number' ? res.normalized_models : undefined;
          let detail: string | undefined;
          if (matched !== undefined || updated !== undefined) {
            detail = tr(
              `匹配 ${matched ?? 0} 条记录，更新 ${updated ?? 0} 个模型`,
              `Matched ${matched ?? 0} records, updated ${updated ?? 0} models`,
            );
          } else if (norm !== undefined && norm > 0) {
            detail = tr(`提取 ${norm} 个模型价格`, `Extracted prices for ${norm} models`);
          }
          toast.success(tr(`入口「${targetName}」已同步`, `Target "${targetName}" synced`), { detail });
        }
      } catch (err: any) {
        if (err?.isCancelled || err?.code === 'cancelled') {
          toast.info(tr(`已取消刷新入口「${targetName}」`, `Cancelled refresh for "${targetName}"`));
        } else {
          toast.error(tr(`入口「${targetName}」刷新失败`, `Failed to refresh "${targetName}"`), { error: err });
        }
      } finally {
        setRunningTargets((prev) => {
          if (!prev[runKey]) return prev;
          const next = { ...prev };
          delete next[runKey];
          return next;
        });
        await Promise.all([
          queryClient.invalidateQueries({ queryKey: ['source-targets', sourceId] }),
          queryClient.invalidateQueries({ queryKey: ['sources'] }),
          queryClient.invalidateQueries({ queryKey: ['models'] }),
          queryClient.invalidateQueries({ queryKey: ['prices'] }),
          queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
          queryClient.invalidateQueries({ queryKey: ['source-fetch-history', sourceId] }),
        ]);
      }
    },
    [queryClient, toast, tr],
  );

  const handleCancelTargetJob = React.useCallback(
    async (jobId: string) => {
      try {
        await api.cancelJob(jobId);
      } catch (err) {
        toast.error(tr('取消任务失败', 'Failed to cancel job'), { error: err });
      }
    },
    [toast, tr],
  );

  const handleFetchSource = async (
    record: Resource<SourceData>,
    openAfterFetch = true,
  ) => {
    const sourceLabel = localizeSourceName(record.id, record.data.name || record.id, locale);
    setRefreshingId(record.id);
    try {
      const job = await api.waitForJob(await api.refreshSource(record.id));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['sources'] }),
        queryClient.invalidateQueries({ queryKey: ['source-targets', record.id] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
        queryClient.invalidateQueries({ queryKey: ['source-fetch-history'] }),
        queryClient.invalidateQueries({ queryKey: ['calendars'] }),
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
      ]);
      const modelsCount = job.data?.result?.normalized_models ?? 0;
      const newModelsAdded = job.data?.result?.new_models_added ?? 0;
      const fb = job.data?.result?.openrouter_fallback;
      const cc = job.data?.result?.openrouter_crosscheck;
      if (['failed', 'partial_failure'].includes(job.data.result?.status)) {
        toast.warning(
          fb?.active
            ? tr(
                `${sourceLabel} 官网抓取失败，已自动启用 OpenRouter 渠道兜底`,
                `${sourceLabel} official scrape failed; OpenRouter channel fallback auto-applied`,
              )
            : tr(`${sourceLabel} 未完整同步`, `${sourceLabel} synced with issues`),
          {
            detail: fb?.active
              ? tr(
                  `已自动写入 ${fb.applied_count ?? fb.matched_models ?? 0} 个模型的 OpenRouter 渠道兜底价（basis=channel，原官方数据保留）。`,
                  `Applied OpenRouter channel fallback (basis=channel) for ${fb.applied_count ?? fb.matched_models ?? 0} models while retaining official records.`,
                )
              : tr(
                  `提取 ${modelsCount} 个模型；失败部分保留旧数据，请查看来源错误。`,
                  `Extracted ${modelsCount} models; failed items kept previous data. Check source errors for details.`,
                ),
          },
        );
        if (openAfterFetch) {
          if (modelsCount > 0 || (pricesBySource.get(record.id)?.length ?? 0) > 0) {
            openPricesDrawer(record);
          } else {
            openPathDrawer(record);
          }
        }
        return;
      }
      const addedNote =
        newModelsAdded > 0
          ? tr(`（新增 ${newModelsAdded} 个新模型）`, ` (${newModelsAdded} new)`)
          : '';
      const driftNote =
        cc && cc.drift > 0
          ? tr(`；检测到 ${cc.drift} 项与 OpenRouter 价格冲突`, `; ${cc.drift} OpenRouter price conflict(s) detected`)
          : '';
      toast.success(tr(`${sourceLabel} 同步完成`, `${sourceLabel} synced`), {
        detail:
          modelsCount > 0
            ? tr(
                `已同步 ${modelsCount} 个模型与定价${addedNote}${driftNote}`,
                `Synced ${modelsCount} models & prices${addedNote}${driftNote}`,
              )
            : tr(
                '已完成已启用入口的刷新检查',
                'Completed refresh for all enabled targets',
              ),
      });
      if (openAfterFetch) {
        if (modelsCount > 0) {
          openPricesDrawer(record);
        } else {
          openPathDrawer(record);
        }
      }
    } catch (err) {
      toast.error(tr(`${sourceLabel} 同步失败`, `Failed to sync ${sourceLabel}`), { error: err });
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['sources'] }),
        queryClient.invalidateQueries({ queryKey: ['source-targets', record.id] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
      ]);
    } finally {
      setRefreshingId(null);
    }
  };

  const handleRefreshOpenRouterConflicts = async () => {
    setRefreshingOpenRouterForCheck(true);
    try {
      await api.waitForJob(await api.refreshSource('openrouter'));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['sources'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
      ]);
      toast.success(tr('已重新同步 OpenRouter 并刷新冲突列表', 'Refreshed OpenRouter and re-checked conflicts'));
    } catch (err) {
      toast.error(tr('刷新 OpenRouter 失败', 'Failed to refresh OpenRouter'), { error: err });
    } finally {
      setRefreshingOpenRouterForCheck(false);
    }
  };

  const handleResolveConflict = async (
    key: string,
    payload: {
      source_id: string
      action: 'keep_official' | 'use_openrouter' | 'adopt_new_model' | 'dismiss_new_model'
      official_id?: string
      openrouter_bare_id?: string
      openrouter_model_id?: string
    },
  ) => {
    setResolvingKey(key);
    try {
      await api.resolveOpenRouterConflict(payload);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
      ]);
      const msgMap: Record<string, [string, string]> = {
        keep_official: ['已保留官网价', 'Kept official price'],
        use_openrouter: ['已采用 OpenRouter 渠道参考价', 'Applied OpenRouter channel price'],
        adopt_new_model: ['已收入本地模型目录', 'Added model to local catalog'],
        dismiss_new_model: ['已忽略该发现项', 'Dismissed discovery'],
      };
      const [zh, en] = msgMap[payload.action] ?? ['已处理', 'Resolved'];
      toast.success(tr(zh, en));
    } catch (err) {
      toast.error(tr('处理冲突失败', 'Failed to resolve item'), { error: err });
    } finally {
      setResolvingKey(null);
    }
  };

  const handleAdoptAllNewModels = async (items: OpenRouterNewModelDiscovery[]) => {
    if (items.length === 0 || adoptAllProgress) return;
    setAdoptAllProgress({ done: 0, total: items.length });
    let added = 0;
    let failed = 0;
    try {
      for (let i = 0; i < items.length; i++) {
        const item = items[i];
        try {
          await api.resolveOpenRouterConflict({
            source_id: item.source_id,
            action: 'adopt_new_model',
            openrouter_bare_id: item.openrouter_bare_id,
            openrouter_model_id: item.openrouter_model_id,
          });
          added++;
        } catch {
          failed++;
        }
        setAdoptAllProgress({ done: i + 1, total: items.length });
      }
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['openrouter-conflicts'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
      ]);
      if (failed === 0) {
        toast.success(
          tr(`已全部收录 ${added} 个新模型到本地目录`, `Added all ${added} new models to local catalog`),
        );
      } else {
        toast.warning(
          tr(
            `已收录 ${added} 个新模型，${failed} 个失败`,
            `Added ${added} new models, ${failed} failed`,
          ),
        );
      }
    } finally {
      setAdoptAllProgress(null);
    }
  };

  const handleSaveAaConfig = async (clearKey = false) => {
    setSavingAaConfig(true);
    try {
      await api.saveArtificialAnalysisConfig(
        clearKey ? { clear_api_key: true } : { api_key: aaKeyInput.trim() },
      );
      setAaKeyInput('');
      await queryClient.invalidateQueries({ queryKey: ['ext-artificial-analysis'] });
      toast.success(
        clearKey
          ? tr('已清除 Artificial Analysis API Key', 'Cleared Artificial Analysis API Key')
          : tr('已加密保存 Artificial Analysis API Key', 'Saved Artificial Analysis API Key securely'),
      );
    } catch (err) {
      toast.error(tr('保存配置失败', 'Failed to save configuration'), { error: err });
    } finally {
      setSavingAaConfig(false);
    }
  };

  const handleSyncAaGlobal = async () => {
    setSyncingAa(true);
    try {
      const res = await api.syncArtificialAnalysis();
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['ext-artificial-analysis'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
      ]);
      toast.success(tr('全网性能指标同步完成', 'Global performance benchmark sync completed'), {
        detail: tr(
          `匹配 ${res.records_matched} 条记录，更新 ${res.models_updated} 个模型`,
          `Matched ${res.records_matched} records, updated ${res.models_updated} models`,
        ),
      });
    } catch (err) {
      toast.error(tr('同步 Artificial Analysis 失败', 'Failed to sync Artificial Analysis'), { error: err });
    } finally {
      setSyncingAa(false);
    }
  };

  const handleCreateSource = async () => {
    const trimmedName = newName.trim();
    const trimmedUrl = newUrl.trim();
    const trimmedReleaseUrl = newReleaseUrl.trim();
    if (!trimmedName || !trimmedUrl) {
      toast.warning(
        tr('请填写厂商名称与价格获取路径', 'Please enter both vendor name and pricing URL'),
      );
      return;
    }
    setCreatingSource(true);
    try {
      const slug =
        trimmedName
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, '-')
          .replace(/^-|-$/g, '') || `source-${Date.now().toString(36)}`;
      const isJsonApi = trimmedUrl.endsWith('.json') || trimmedUrl.includes('/api/v1/models');
      const payload: Record<string, any> = {
        id: slug,
        name: trimmedName,
        publisher_id: slug,
        enabled: true,
        status: 'not_refreshed',
        origin: 'local',
        pricing: { urls: [trimmedUrl], method: 'http_get' },
      };
      if (trimmedReleaseUrl) {
        payload.release_dates = { urls: [trimmedReleaseUrl], method: 'http_get' };
      }
      if (isJsonApi) {
        payload.parser = {
          type: 'json_models',
          url: trimmedUrl,
          items_path: 'data',
          id_field: 'id',
          currency: 'USD',
          basis: 'official',
          prices: {
            input: { path: 'pricing.prompt', unit_size: '1', unit: 'token' },
            output: { path: 'pricing.completion', unit_size: '1', unit: 'token' },
          },
        };
      }
      await api.createResource('sources', payload);
      toast.success(tr(`已添加 ${trimmedName}`, `Added ${trimmedName}`));
      setCreateDrawerOpen(false);
      setNewName('');
      setNewUrl('');
      setNewReleaseUrl('');
      await queryClient.invalidateQueries({ queryKey: ['sources'] });
    } catch (err) {
      toast.error(tr('添加价格源失败', 'Failed to add price source'), { error: err });
    } finally {
      setCreatingSource(false);
    }
  };

  const tiles: StatTile<SourceFilter>[] = [
    {
      key: 'all',
      label: viewScope === 'channel' ? tr('全部参考源', 'All Reference Sources') : tr('全部原厂', 'All Vendors'),
      count: sortedSources.length,
      tone: 'neutral',
    },
    { key: 'fetched', label: tr('已获取价格', 'Fetched'), count: fetchedCount, tone: 'success' },
    {
      key: 'not_refreshed',
      label: tr('未获取', 'Not Fetched'),
      count: notRefreshedCount,
      tone: 'neutral',
    },
    {
      key: 'failed',
      label: tr('获取失败', 'Failed'),
      count: failedCount,
      tone: failedCount > 0 ? 'danger' : 'neutral',
    },
  ];

  const priceSourceDisplayName = priceSource
    ? localizeSourceName(priceSource.id, priceSource.data.name || priceSource.id, locale)
    : '';

  const pathSourceDisplayName = pathSource
    ? localizeSourceName(pathSource.id, pathSource.data.name || pathSource.id, locale)
    : '';

  const columns: ColumnsType<Resource<SourceData>> = [
    {
      title: viewScope === 'channel' ? tr('集合商 / 托管平台', 'Aggregator / Platform') : tr('官方厂商', 'Official Vendor'),
      key: 'name',
      width: 215,
      render: (_, record) => (
        <div className={styles['source-cell']}>
          <LobeIcon name={record.data.publisher_id || record.id} size={20} />
          <span className={styles['source-title']}>
            {localizeSourceName(record.id, record.data.name || record.id, locale)}
          </span>
          {viewScope === 'channel' && (
            <Tag size="small" tone="neutral">
              {isPureAggregatorSource(record.id, record.data)
                ? tr('集合商', 'Aggregator')
                : tr('第三方托管', '3rd-Party')}
            </Tag>
          )}
        </div>
      ),
    },
    {
      title: tr('获取路径', 'Source URLs'),
      key: 'url',
      render: (_, record) => {
        const pricingUrl = getPrimaryUrl(record.data);
        const releaseUrl = getReleaseDateUrl(record.data);
        const activeTargetCount = Object.values(runningTargets).filter(
          (r) => r.sourceId === record.id,
        ).length;
        return (
          <div className={styles['url-stack']}>
            <div className={styles['url-cell']}>
              <span className={styles['url-role-label']}>{tr('价格', 'Price')}</span>
              {pricingUrl ? (
                <>
                  <code className={styles['url-code']} title={pricingUrl}>
                    {pricingUrl}
                  </code>
                  <CopyButton text={pricingUrl} label={tr('复制价格路径', 'Copy Pricing URL')} />
                </>
              ) : (
                <span className={styles['url-empty-hint']}>{tr('未配置', 'Not set')}</span>
              )}
            </div>
            {releaseUrl && (
              <div className={styles['url-cell']}>
                <span className={styles['url-role-label']}>{tr('发布日期', 'Release')}</span>
                <code className={styles['url-code']} title={releaseUrl}>
                  {releaseUrl}
                </code>
                <CopyButton
                  text={releaseUrl}
                  label={tr('复制发布日期路径', 'Copy Release Date URL')}
                />
              </div>
            )}
            {activeTargetCount > 0 && (
              <div className={styles['target-summary-row']}>
                <Tag size="small" tone="accent">
                  <SyncOutlined spin style={{ marginRight: 4 }} />
                  {tr(`${activeTargetCount} 条刷新中`, `${activeTargetCount} running`)}
                </Tag>
              </div>
            )}
          </div>
        );
      },
    },
    {
      title: tr('状态 / 模型数', 'Status / Models'),
      key: 'status',
      width: 185,
      render: (_, record) => {
        const rows = pricesBySource.get(record.id) ?? [];
        const liveCount = rows.filter((r) => !r.isLegacy).length;
        const info = describeSourceStatus(record.data, rows.length, liveCount, locale);
        const badge = <StatusLabel tone={info.tone}>{info.label}</StatusLabel>;
        const orFallback = record.data.openrouter_fallback;
        const rowConflicts = conflictCountBySource.get(record.id) ?? 0;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 4, alignItems: 'flex-start' }}>
            {info.detail ? <Tooltip title={info.detail}>{badge}</Tooltip> : badge}
            {orFallback?.active && (
              <button
                type="button"
                className={`${styles['target-pill-btn']} ${styles['target-pill-auth']}`}
                onClick={() => {
                  setConflictFilterSource(record.id);
                  setConflictTab('conflicts');
                  setConflictDrawerOpen(true);
                }}
                title={tr(
                  '官网抓取失败，已自动使用 OpenRouter 渠道兜底价（basis=channel），点击查看',
                  'Official scrape failed; OpenRouter channel fallback active. Click to inspect.',
                )}
              >
                {tr(
                  `OR 兜底中 (${orFallback.applied_count ?? orFallback.matched_models ?? 0})`,
                  `OR Fallback (${orFallback.applied_count ?? orFallback.matched_models ?? 0})`,
                )}
              </button>
            )}
            {!orFallback?.active && rowConflicts > 0 && (
              <button
                type="button"
                className={`${styles['target-pill-btn']} ${styles['target-pill-auth']}`}
                onClick={() => {
                  setConflictFilterSource(record.id);
                  setConflictTab('conflicts');
                  setConflictDrawerOpen(true);
                }}
                title={tr(
                  `检测到 ${rowConflicts} 项与 OpenRouter 的价格冲突，点击选择保留官网价或采用 OpenRouter 价`,
                  `${rowConflicts} OpenRouter price conflict(s) detected. Click to resolve.`,
                )}
              >
                {tr(`${rowConflicts} 项价格冲突`, `${rowConflicts} conflict(s)`)}
              </button>
            )}
          </div>
        );
      },
    },
    {
      title: tr('最近同步', 'Last Synced'),
      key: 'checked',
      width: 110,
      render: (_, record) => (
        <span style={{ color: 'var(--muted)', fontSize: 'var(--text-xs)', whiteSpace: 'nowrap' }}>
          {formatShortTime(record.data.last_checked_at)}
        </span>
      ),
    },
    {
      title: tr('操作', 'Actions'),
      key: 'actions',
      align: 'right',
      width: isEn ? 265 : 255,
      render: (_, record, rowIndex) => {
        const pCount = pricesBySource.get(record.id)?.length ?? 0;
        return (
          <div className={styles['row-actions']}>
            <Tooltip
              title={tr(
                '拉取该厂商最新发布的模型、官方定价、发布日期与规格',
                'Sync latest models, official prices, release dates, and specs',
              )}
            >
              <Button
                size="small"
                type="primary"
                icon={<SyncOutlined spin={refreshingId === record.id} />}
                loading={refreshingId === record.id}
                onClick={() => void handleFetchSource(record, true)}
                data-tour={rowIndex === 0 ? 'sources-sync-first' : undefined}
              >
                {tr('同步', 'Sync')}
              </Button>
            </Tooltip>
            {pCount > 0 && (
              <Button
                size="small"
                icon={<EyeOutlined />}
                onClick={() => openPricesDrawer(record)}
              >
                {tr(`查看价格 (${pCount})`, `Prices (${pCount})`)}
              </Button>
            )}
            <Button
              size="small"
              icon={<EditOutlined />}
              onClick={() => openPathDrawer(record)}
            >
              {tr('采集配置', 'Targets')}
            </Button>
          </div>
        );
      },
    },
  ];

  const priceColumns: ColumnsType<VendorModelPriceRow> = [
    {
      title: tr('模型名称 (Model ID)', 'Model ID'),
      key: 'officialId',
      render: (_, row) => (
        <div className={styles['model-id-cell']}>
          <LobeIcon name={row.publisherId} modelId={row.officialId} size={18} hideIfUnknown />
          <code
            className={`${styles['model-code']} ${row.isLegacy ? styles['model-code-legacy'] : ''}`}
          >
            {row.officialId}
          </code>
          {row.isLegacy && (
            <Tooltip
              title={
                <div>
                  <div>
                    {tr(
                      '此模型官方现行价格表已不再提供，此处保留其历史参考定价',
                      'No longer listed on the current official pricing page; historical reference price retained',
                    )}
                  </div>
                  {row.legacyNote && (
                    <div style={{ opacity: 0.82, marginTop: 2, fontSize: 12 }}>
                      {localizeLegacyNote(row.legacyNote, locale)}
                    </div>
                  )}
                </div>
              }
            >
              <span className={styles['legacy-badge']}>{tr('旧', 'Legacy')}</span>
            </Tooltip>
          )}
          <CopyButton text={row.officialId} label={tr('复制模型名', 'Copy model ID')} />
        </div>
      ),
    },
    {
      title: tr('发布时间', 'Released'),
      key: 'releasedAt',
      width: 106,
      render: (_, row) =>
        row.releasedAt ? (
          <code className={styles['release-date']}>{row.releasedAt}</code>
        ) : (
          <span className={styles['release-date-empty']}>—</span>
        ),
    },
    {
      title: tr('输入单价 (/ 1M)', 'Input (/ 1M)'),
      key: 'input',
      width: 124,
      render: (_, row) => (
        <StackedPriceCell
          peak={row.inputPer1M}
          offpeak={row.inputOffpeakPer1M}
          currency={row.currency}
          locale={locale}
        />
      ),
    },
    {
      title: tr('写缓存 (/ 1M)', 'Cache Write (/ 1M)'),
      key: 'cacheWrite',
      width: 112,
      render: (_, row) => (
        <StackedPriceCell peak={row.cacheWritePer1M} currency={row.currency} locale={locale} />
      ),
    },
    {
      title: tr('读缓存 (/ 1M)', 'Cache Read (/ 1M)'),
      key: 'cacheRead',
      width: 124,
      render: (_, row) => (
        <StackedPriceCell
          peak={row.cacheReadPer1M}
          offpeak={row.cacheReadOffpeakPer1M}
          currency={row.currency}
          locale={locale}
        />
      ),
    },
    {
      title: tr('输出单价 (/ 1M)', 'Output (/ 1M)'),
      key: 'output',
      width: 124,
      render: (_, row) => (
        <StackedPriceCell
          peak={row.outputPer1M}
          offpeak={row.outputOffpeakPer1M}
          currency={row.currency}
          locale={locale}
        />
      ),
    },
    {
      title: tr('New API 倍率与计费规则', 'New API Ratios & Rules'),
      key: 'ratio',
      width: 196,
      render: (_, row) => {
        if (!row.modelRatio) {
          return <span className={styles['price-muted']}>—</span>;
        }
        const pills: React.ReactNode[] = [
          <span
            key="model"
            className={styles['ratio-pill']}
            title={tr(
              'ModelRatio (以 $2/1M tokens 为 1 倍率基准)',
              'ModelRatio ($2 / 1M tokens = 1x baseline)',
            )}
          >
            {tr('倍率', 'Model')} {row.modelRatio}
          </span>,
        ];
        if (row.completionRatio) {
          pills.push(
            <span
              key="comp"
              className={styles['ratio-pill']}
              title={tr(
                'CompletionRatio (输出单价 / 输入单价)',
                'CompletionRatio (output / input price)',
              )}
            >
              {tr('补全', 'Comp')} {row.completionRatio}
            </span>,
          );
        }
        if (row.createCacheRatio) {
          pills.push(
            <span
              key="write"
              className={styles['ratio-pill']}
              style={{ borderColor: 'var(--brand)', color: 'var(--brand)' }}
              title={tr(
                'CreateCacheRatio (写缓存单价 / 输入单价)',
                'CreateCacheRatio (cache write / input price)',
              )}
            >
              {tr('写入', 'CW')} {row.createCacheRatio}
            </span>,
          );
        }
        if (row.cacheRatio) {
          pills.push(
            <span
              key="read"
              className={styles['ratio-pill']}
              style={{ borderColor: 'var(--accent)', color: 'var(--accent)' }}
              title={tr(
                'CacheRatio (读缓存单价 / 输入单价)',
                'CacheRatio (cache read / input price)',
              )}
            >
              {tr('命中', 'CR')} {row.cacheRatio}
            </span>,
          );
        }
        if (row.specialRuleDisplay) {
          pills.push(
            <span
              key="rule"
              className={styles['ratio-pill']}
              style={{ borderColor: 'var(--success)', color: 'var(--success)' }}
              title={
                row.scheduleSummary ||
                tr('峰谷时段规则', 'Peak / off-peak pricing rule')
              }
            >
              {row.specialRuleDisplay}
              {row.excludeHolidays ? tr(' · 含假日', ' · Holidays') : ''}
            </span>,
          );
        }
        if (row.extendedPricing?.cache_write_1h?.amount) {
          pills.push(
            <span
              key="cw1h"
              className={styles['ratio-pill']}
              style={{ borderColor: 'var(--brand)', color: 'var(--brand)' }}
              title={tr(
                `1 小时缓存写入单价：$${row.extendedPricing.cache_write_1h.amount} / 1M tokens`,
                `1h cache write rate: $${row.extendedPricing.cache_write_1h.amount} / 1M tokens`,
              )}
            >
              {tr(
                `1h写 $${row.extendedPricing.cache_write_1h.amount}`,
                `1h CW $${row.extendedPricing.cache_write_1h.amount}`,
              )}
            </span>,
          );
        }
        if ((row.extendedPricing?.context_tiers?.length ?? 0) > 0) {
          const tiers = row.extendedPricing!.context_tiers!;
          pills.push(
            <span
              key="ctiers"
              className={styles['ratio-pill']}
              style={{ borderColor: 'var(--accent)', color: 'var(--accent)' }}
              title={tiers
                .map(
                  (t) =>
                    `>=${Math.round(t.min_prompt_tokens / 1000)}K: In $${t.input ?? '—'} / Out $${t.output ?? '—'}`,
                )
                .join(' | ')}
            >
              {tr(`长上下文 ×${tiers.length}`, `Long-Ctx ×${tiers.length}`)}
            </span>,
          );
        }
        return (
          <div className={pills.length > 1 ? styles['ratio-badges'] : styles['ratio-badges-single']}>
            {pills}
          </div>
        );
      },
    },
  ];

  const totalActiveVendorModels = scopedActiveVendorPrices.length;

  const liveActiveVendorModels = React.useMemo(
    () => scopedActiveVendorPrices.filter((r) => !r.isLegacy).length,
    [scopedActiveVendorPrices],
  );

  return (
    <div className="terminal-page">
      <PageHeader
        title={
          viewScope === 'channel'
            ? tr('集合商与渠道参考源', 'Aggregator & Channel Sources')
            : tr('官方价格源', 'Official Sources')
        }
        subtitle={
          viewScope === 'channel'
            ? tr(
                '集合商与云平台托管的第三方模型渠道报价，用于在倍率写回中按渠道进货成本定价或跨渠道比价，不覆盖原厂官方标准定价',
                'Third-party aggregator & cloud channel quotes for cost-based writeback or cross-channel comparison; never overrides official pricing.',
              )
            : tr(
                '同步各原厂最新发布的模型、官方定价、分时规则与规格参数；海外闭源 4 家支持官网优先 + 失败自动 OpenRouter 兜底',
                'Sync latest models, official pricing, time-of-use schedules, and specs from first-party vendors (with automatic OpenRouter fallback & conflict checks).',
              )
        }
        actions={
          <div className={styles['header-actions-group']}>
            <Button
              type="primary"
              icon={<SyncOutlined spin={batchState?.mode === 'all'} />}
              disabled={Boolean(batchState?.running)}
              onClick={() => void handleRunBatch('all')}
              title={tr(
                '拉取并更新当前列表全部厂商的最新模型、价格、发布日期与规格',
                'Sync latest models, prices, release dates, and specs for all sources in the current view',
              )}
            >
              {tr('全量同步模型与价格', 'Sync Models & Prices')}
            </Button>
            {failedCount > 0 && (
              <Button
                icon={<ReloadOutlined />}
                danger
                disabled={Boolean(batchState?.running)}
                onClick={() => void handleRunBatch('failed')}
                title={tr(
                  '仅重试最近同步报错或失败的来源',
                  'Retry only sources whose latest sync failed',
                )}
              >
                {tr(`重试失败 (${failedCount})`, `Retry Failed (${failedCount})`)}
              </Button>
            )}
            {notRefreshedCount > 0 && (
              <Button
                icon={<ThunderboltOutlined />}
                disabled={Boolean(batchState?.running)}
                onClick={() => void handleRunBatch('pending')}
                title={tr(
                  '仅同步尚未拉取过数据的来源',
                  'Sync only sources that have not been fetched yet',
                )}
              >
                {tr(`补全待同步 (${notRefreshedCount})`, `Sync Pending (${notRefreshedCount})`)}
              </Button>
            )}
            {viewScope === 'official' && (
              <Button
                icon={<KeyOutlined />}
                onClick={() => setExtensionsDrawerOpen(true)}
                title={tr(
                  '可选：配置 Artificial Analysis API Key 以同步全网 TPS / TTFT 性能指标',
                  'Optional: set Artificial Analysis API Key to sync global TPS / TTFT benchmarks',
                )}
              >
                {tr('性能跑分 Key', 'Benchmark Key')}
              </Button>
            )}
            {viewScope === 'official' && (
              <Button
                icon={<PlusOutlined />}
                onClick={() => {
                  setNewName('');
                  setNewUrl('');
                  setCreateDrawerOpen(true);
                }}
              >
                {tr('添加价格源', 'Add Source')}
              </Button>
            )}
          </div>
        }
      />

      {batchState?.running && (
        <div className={styles['batch-progress-banner']} style={{ marginBottom: 16 }}>
          <div className={styles['batch-progress-info']}>
            <SyncOutlined spin style={{ color: 'var(--brand)', fontSize: 16 }} />
            <span className={styles['batch-progress-title']}>
              {tr(
                `正在全量同步模型与价格 (${batchState.current} / ${batchState.total})：`,
                `Syncing models & prices (${batchState.current} / ${batchState.total}):`,
              )}
            </span>
            <span className={styles['batch-progress-name']}>
              {localizeSourceName(batchState.currentId, batchState.currentRawName, locale)}
            </span>
          </div>
          <div className={styles['batch-progress-actions']}>
            <div className={styles['batch-progress-bar-track']}>
              <div
                className={styles['batch-progress-bar-fill']}
                style={{
                  width: `${Math.round((batchState.current / batchState.total) * 100)}%`,
                }}
              />
            </div>
            <Button size="small" danger icon={<StopOutlined />} onClick={handleAbortBatch}>
              {tr('中止同步', 'Stop Sync')}
            </Button>
          </div>
        </div>
      )}

      {viewScope === 'official' &&
        conflictsQuery.data &&
        (conflictsQuery.data.unresolved_conflicts > 0 ||
          conflictsQuery.data.active_fallbacks > 0 ||
          conflictsQuery.data.new_models_count > 0) && (
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 12,
              flexWrap: 'wrap',
              padding: '10px 14px',
              marginBottom: 14,
              borderRadius: 8,
              border:
                conflictsQuery.data.unresolved_conflicts > 0 ||
                conflictsQuery.data.active_fallbacks > 0
                  ? '1px solid var(--warn)'
                  : '1px solid var(--border)',
              background: 'var(--surface-elevated)',
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap', fontSize: 13 }}>
              {conflictsQuery.data.unresolved_conflicts > 0 && (
                <Tag tone="warn">
                  {tr(
                    `检测到 ${conflictsQuery.data.unresolved_conflicts} 项价格冲突`,
                    `${conflictsQuery.data.unresolved_conflicts} price conflict(s)`,
                  )}
                </Tag>
              )}
              {conflictsQuery.data.active_fallbacks > 0 && (
                <Tag tone="warn">
                  {tr(
                    `${conflictsQuery.data.active_fallbacks} 家官网抓取失败已启用 OpenRouter 兜底`,
                    `${conflictsQuery.data.active_fallbacks} source(s) using OpenRouter fallback`,
                  )}
                </Tag>
              )}
              {conflictsQuery.data.new_models_count > 0 && (
                <Tag tone="accent">
                  {tr(
                    `发现 ${conflictsQuery.data.new_models_count} 个 OpenRouter 新模型可收入`,
                    `${conflictsQuery.data.new_models_count} new OpenRouter model(s) discovered`,
                  )}
                </Tag>
              )}
              <span style={{ color: 'var(--muted)', fontSize: 12 }}>
                {tr(
                  '仅列出存在差异或官网尚未上架的新型号，处理后不再重复提醒',
                  'Shows only real price conflicts or newly released models; resolved items stay quiet until prices change',
                )}
              </span>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              {(conflictsQuery.data.unresolved_conflicts > 0 ||
                conflictsQuery.data.active_fallbacks > 0) && (
                <Button
                  size="small"
                  type="primary"
                  onClick={() => {
                    setConflictFilterSource('all');
                    setConflictTab('conflicts');
                    setConflictDrawerOpen(true);
                  }}
                >
                  {tr('处理冲突', 'Resolve Conflicts')}
                </Button>
              )}
              {conflictsQuery.data.new_models_count > 0 && (
                <Button
                  size="small"
                  onClick={() => {
                    setConflictFilterSource('all');
                    setConflictTab('new_models');
                    setConflictDrawerOpen(true);
                  }}
                >
                  {tr(
                    `查看新模型 (${conflictsQuery.data.new_models_count})`,
                    `View New (${conflictsQuery.data.new_models_count})`,
                  )}
                </Button>
              )}
            </div>
          </div>
        )}

      {sourcesQuery.isError && (
        <LoadFailure
          title={tr('读取官方价格源失败', 'Failed to load official price sources')}
          error={sourcesQuery.error}
          onRetry={() => void sourcesQuery.refetch()}
        />
      )}

      <div className={styles['workbench']}>
        <StatTiles
          tiles={tiles}
          selected={filter}
          onSelect={setFilter}
          ariaLabel={tr('筛选官方价格源状态', 'Filter official price sources by status')}
        />

        <Toolbar className={styles['toolbar']}>
          <Segmented
            value={viewScope}
            onChange={(val) => handleSwitchScope(val as CatalogViewScope)}
            options={[
              {
                label: tr(
                  `官方原厂 (${officialSortedSources.length})`,
                  `Official (${officialSortedSources.length})`,
                ),
                value: 'official',
              },
              {
                label: tr(
                  `渠道与聚合平台 (${channelSortedSources.length})`,
                  `Channels & Aggregators (${channelSortedSources.length})`,
                ),
                value: 'channel',
              },
            ]}
          />
          <SearchInput
            className={styles['search']}
            value={search}
            onChange={setSearch}
            label={tr('搜索厂商名称或获取路径', 'Search vendor name or source URL')}
          />
        </Toolbar>

        {filteredSources.length === 0 ? (
          <EmptyState
            title={tr('没有匹配的厂商价格源', 'No matching price sources')}
            description={tr(
              '请尝试更换搜索词或切换上方筛选状态。',
              'Try another search term or switch the status filter above.',
            )}
          />
        ) : (
          <div data-tour="sources-table">
            <Table
              className="data-table"
              rowKey="id"
              columns={columns}
              dataSource={filteredSources}
              pagination={{ pageSize: 20, showSizeChanger: false }}
            />
          </div>
        )}
      </div>

      {/* 查看价格抽屉：仅展示模型价格表 */}
      <AppDrawer
        open={Boolean(priceSource)}
        onClose={() => setPriceSourceId(null)}
        title={
          priceSource ? (
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
              <LobeIcon name={priceSource.data.publisher_id || priceSource.id} size={20} />
              <span>
                {tr(
                  `${priceSourceDisplayName} · 模型价格表 (${totalActiveVendorModels} 个模型)`,
                  `${priceSourceDisplayName} · Model Pricing (${totalActiveVendorModels} models)`,
                )}
              </span>
            </span>
          ) : (
            tr('模型价格表', 'Model Pricing')
          )
        }
        width={1120}
        footerActions={
          <Button onClick={() => setPriceSourceId(null)}>{tr('关闭', 'Close')}</Button>
        }
      >
        {priceSource && (
          <div className={styles['drawer-stack']}>
            {(priceSource.data.last_errors?.length ?? 0) > 0 && (
              <Notice
                tone="error"
                title={tr('最近一次获取错误', 'Latest Fetch Error')}
                detail={priceSource.data.last_errors!.join(' | ')}
              />
            )}

            <div className={styles['drawer-toolbar']}>
              <SearchInput
                className={styles['search']}
                value={modelSearch}
                onChange={setModelSearch}
                label={tr(
                  `搜索 ${priceSourceDisplayName} 下的模型名称...`,
                  `Search models in ${priceSourceDisplayName}...`,
                )}
              />
              <StatusLabel
                tone={
                  describeSourceStatus(
                    priceSource.data,
                    totalActiveVendorModels,
                    liveActiveVendorModels,
                    locale,
                  ).tone
                }
              >
                {
                  describeSourceStatus(
                    priceSource.data,
                    totalActiveVendorModels,
                    liveActiveVendorModels,
                    locale,
                  ).label
                }
              </StatusLabel>
            </div>

            {vendorPricesQuery.isLoading ? (
              <div style={{ padding: '60px 0', textAlign: 'center' }}>
                <Spin
                  tip={tr('正在载入该厂商模型价格...', 'Loading model prices...')}
                />
              </div>
            ) : totalActiveVendorModels === 0 ? (
              <EmptyState
                title={tr(
                  '暂未提取到该厂商的模型价格',
                  'No model prices extracted for this source yet',
                )}
                description={tr(
                  '可在列表操作栏点击「获取价格」提取单价，或点击「修改路径」检查获取地址与抓取原文。',
                  'Use "Sync" in the table row to fetch prices, or "Edit URL" to inspect the URL and raw content.',
                )}
              />
            ) : (
              <Table
                className="data-table"
                rowKey="key"
                size="small"
                columns={priceColumns}
                dataSource={activeVendorPrices}
                scroll={{ x: 'max-content' }}
                pagination={{ pageSize: 15, showSizeChanger: false }}
              />
            )}
          </div>
        )}
      </AppDrawer>

      {/* 采集配置与抓取历史抽屉：上方管理多用途采集入口与单条刷新，下方折叠展示抓取历史原文 */}
      <AppDrawer
        open={Boolean(pathSource)}
        onClose={() => setPathSourceId(null)}
        title={
          pathSource ? (
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
              <LobeIcon name={pathSource.data.publisher_id || pathSource.id} size={20} />
              <span>
                {tr(
                  `${pathSourceDisplayName} · 采集配置与记录`,
                  `${pathSourceDisplayName} · Collection Targets & History`,
                )}
              </span>
            </span>
          ) : (
            tr('采集配置与记录', 'Collection Targets & History')
          )
        }
        width={920}
        footerActions={
          pathSource ? (
            <Button onClick={() => setPathSourceId(null)}>{tr('关闭', 'Close')}</Button>
          ) : undefined
        }
      >
        {pathSource && (
          <div className={styles['drawer-stack']}>
            <SourceTargetsPanel
              sourceId={pathSource.id}
              sourceDisplayName={pathSourceDisplayName}
              runningTargets={runningTargets}
              refreshingWholeSource={refreshingId === pathSource.id}
              onRefreshTarget={handleRefreshTarget}
              onCancelTargetJob={handleCancelTargetJob}
              onRefreshWholeSource={() => handleFetchSource(pathSource, false)}
            />

            <div className={styles['drawer-section-divider']}>
              <h4 className={styles['drawer-section-title']}>
                {tr('整厂抓取历史记录', 'Source Fetch History')}
              </h4>
              <div className={styles['history-list']}>
                {fetchHistoryQuery.isLoading && fetchHistoryItems.length === 0 ? (
                  <div className={styles['raw-section']}>
                    <div className={styles['raw-toggle']}>
                      <div className={styles['raw-toggle-main']}>
                        <FileTextOutlined style={{ color: 'var(--brand)', fontSize: 15 }} />
                        <span className={styles['raw-toggle-title']}>
                          {tr('正在加载获取历史记录...', 'Loading fetch history...')}
                        </span>
                      </div>
                    </div>
                  </div>
                ) : fetchHistoryItems.length === 0 ? (
                  <div className={styles['raw-section']}>
                    <div className={styles['raw-toggle']}>
                      <div className={styles['raw-toggle-main']}>
                        <FileTextOutlined style={{ color: 'var(--brand)', fontSize: 15 }} />
                        <span className={styles['raw-toggle-title']}>
                          {tr('获取历史记录', 'Fetch History')}
                        </span>
                        <span className={styles['raw-toggle-time']}>
                          {tr(
                            '尚未执行整厂刷新（点击上方「整厂刷新」或各入口的「刷新」按钮即可采集）',
                            'No fetch history yet (click "Refresh All" or refresh any target above)',
                          )}
                        </span>
                      </div>
                    </div>
                  </div>
                ) : (
                  fetchHistoryItems.map((rec, idx) => {
                    const isLatest = idx === 0;
                    const isExpanded = Boolean(expandedSeqs[rec.seq]);
                    const evList = rec.evidence ?? [];
                    const pageIdx = pageIdxBySeq[rec.seq] ?? 0;
                    const currentEv = evList[pageIdx] ?? evList[0] ?? null;
                    const loadedEv = currentEv?.id ? evidenceCache[currentEv.id] ?? null : null;
                    const isBundled = rec.origin === 'bundled_baseline' && evList.length === 0;
                    const isFailed = rec.status === 'failed';
                    const isPartial = rec.status === 'partial_failure';
                    const bundledRows =
                      pricesBySource.get(pathSource.id) ??
                      channelPricesBySource.get(pathSource.id) ??
                      [];

                    return (
                      <div key={rec.seq} className={styles['raw-section']}>
                        <button
                          type="button"
                          className={styles['raw-toggle']}
                          aria-expanded={isExpanded}
                          onClick={() =>
                            setExpandedSeqs((prev) => ({
                              ...prev,
                              [rec.seq]: !prev[rec.seq],
                            }))
                          }
                        >
                          <div className={styles['raw-toggle-main']}>
                            <FileTextOutlined style={{ color: 'var(--brand)', fontSize: 15 }} />
                            {isLatest && (
                              <span className={styles['history-latest-badge']}>
                                {tr('(最新)', '(Latest)')}
                              </span>
                            )}
                            <span className={styles['raw-toggle-title']}>
                              {isBundled
                                ? tr('内置价格清单', 'Built-in Price List')
                                : tr('获取原文', 'Fetched Raw Content')}
                            </span>
                            <span className={styles['raw-toggle-time']}>
                              {isBundled
                                ? `${tr('清单日期：', 'Baseline Date: ')}${formatFetchRecordTime(rec.checked_at)}`
                                : `${tr('获取时间：', 'Fetched at: ')}${formatFetchRecordTime(rec.checked_at)}`}
                            </span>
                            {rec.normalized_models > 0 && (
                              <span className={styles['raw-toggle-size']}>
                                {tr(`${rec.normalized_models} 个模型`, `${rec.normalized_models} models`)}
                              </span>
                            )}
                            {currentEv?.bytes ? (
                              <span className={styles['raw-toggle-size']}>
                                {formatByteSize(currentEv.bytes)}
                              </span>
                            ) : null}
                            {isFailed && (
                              <Tag tone="danger" size="small">
                                {tr('获取失败', 'Failed')}
                              </Tag>
                            )}
                            {isPartial && (
                              <Tag tone="warn" size="small">
                                {tr('部分失败', 'Partial')}
                              </Tag>
                            )}
                          </div>
                          <span className={styles['raw-toggle-action']}>
                            <span>
                              {isExpanded
                                ? tr('收起原文', 'Collapse')
                                : isBundled
                                  ? tr('展开清单', 'Expand')
                                  : tr('展开原文', 'Expand')}
                            </span>
                            {isExpanded ? (
                              <UpOutlined style={{ fontSize: 11 }} />
                            ) : (
                              <DownOutlined style={{ fontSize: 11 }} />
                            )}
                          </span>
                        </button>

                        {isExpanded && (
                          <div className={styles['raw-expanded-body']}>
                            {(rec.errors?.length ?? 0) > 0 && (
                              <Notice
                                tone="error"
                                title={tr('本次获取异常信息', 'Fetch Error Details')}
                                detail={rec.errors!.join(' | ')}
                              />
                            )}

                            {evList.length > 1 && (
                              <div className={styles['raw-page-tabs']}>
                                {evList.map((ev, pIdx) => {
                                  const roleLabel = ev.role
                                    ? getTargetRoleShortLabel(ev.role, locale)
                                    : tr('页面', 'Page');
                                  return (
                                    <Button
                                      key={`${rec.seq}-${ev.id}-${pIdx}`}
                                      size="small"
                                      type={pageIdx === pIdx ? 'primary' : 'default'}
                                      onClick={() =>
                                        setPageIdxBySeq((prev) => ({ ...prev, [rec.seq]: pIdx }))
                                      }
                                    >
                                      {`${roleLabel}${ev.target_id ? ` · ${ev.target_id}` : ''} #${pIdx + 1}${ev.bytes ? ` (${formatByteSize(ev.bytes)})` : ''}`}
                                    </Button>
                                  );
                                })}
                              </div>
                            )}

                            {evList.length > 0 ? (
                              loadingEvidenceId === currentEv?.id && !loadedEv ? (
                                <div style={{ padding: '44px 0', textAlign: 'center' }}>
                                  <Spin tip={tr('正在读取原文内容...', 'Loading raw content...')} />
                                </div>
                              ) : (
                                <MarkdownContentViewer
                                  content={loadedEv?.text}
                                  contentType={loadedEv?.content_type || currentEv?.content_type}
                                  defaultMode="rendered"
                                  maxHeight={480}
                                  meta={loadedEv?.url || currentEv?.url}
                                />
                              )
                            ) : isBundled ? (
                              <MarkdownContentViewer
                                content={buildBundledBaselineMarkdown(
                                  pathSourceDisplayName,
                                  rec.checked_at,
                                  bundledRows,
                                  locale,
                                )}
                                contentType="text/markdown"
                                defaultMode="rendered"
                                maxHeight={480}
                                meta={rec.url || getPrimaryUrl(pathSource.data)}
                              />
                            ) : (
                              <Notice
                                tone="warning"
                                title={tr('该次获取未获取到页面正文', 'No raw page body recorded for this fetch')}
                                detail={
                                  rec.url
                                    ? `${tr('目标路径：', 'Target URL: ')}${rec.url}`
                                    : undefined
                                }
                              />
                            )}
                          </div>
                        )}
                      </div>
                    );
                  })
                )}
              </div>
            </div>
          </div>
        )}
      </AppDrawer>

      {/* 价格冲突与新模型处理抽屉（仅展示真实冲突、生效中兜底与排除历史旧版后的新发现模型） */}
      <AppDrawer
        open={conflictDrawerOpen}
        onClose={() => setConflictDrawerOpen(false)}
        title={tr('价格冲突与新模型处理', 'Price Conflicts & New Models')}
        width={980}
        footerActions={
          <div style={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
            <Button
              icon={<SyncOutlined spin={refreshingOpenRouterForCheck} />}
              loading={refreshingOpenRouterForCheck}
              onClick={() => void handleRefreshOpenRouterConflicts()}
            >
              {tr('重新同步 OpenRouter 核对', 'Refresh OpenRouter & Re-Check')}
            </Button>
            <Button onClick={() => setConflictDrawerOpen(false)}>{tr('关闭', 'Close')}</Button>
          </div>
        }
      >
        <div className={styles['drawer-stack']}>
          <div className={styles['drawer-toolbar']} style={{ flexWrap: 'wrap', gap: 8 }}>
            <Segmented
              value={conflictTab}
              onChange={(val) => setConflictTab(val as 'conflicts' | 'new_models')}
              options={[
                {
                  label: tr(
                    `价格冲突 (${(conflictsQuery.data?.unresolved_conflicts ?? 0) + (conflictsQuery.data?.active_fallbacks ?? 0)})`,
                    `Conflicts (${(conflictsQuery.data?.unresolved_conflicts ?? 0) + (conflictsQuery.data?.active_fallbacks ?? 0)})`,
                  ),
                  value: 'conflicts',
                },
                {
                  label: tr(
                    `新发现模型 (${conflictsQuery.data?.new_models_count ?? 0})`,
                    `New Models (${conflictsQuery.data?.new_models_count ?? 0})`,
                  ),
                  value: 'new_models',
                },
              ]}
            />
            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
              {(['all', 'openai', 'anthropic', 'google-gemini', 'xai'] as const).map((sid) => (
                <Button
                  key={sid}
                  size="small"
                  type={conflictFilterSource === sid ? 'primary' : 'default'}
                  onClick={() => setConflictFilterSource(sid)}
                >
                  {sid === 'all' ? tr('全部', 'All') : localizeSourceName(sid, sid, locale)}
                </Button>
              ))}
            </div>
          </div>

          {conflictsQuery.isLoading ? (
            <div style={{ padding: '48px 0', textAlign: 'center' }}>
              <Spin tip={tr('正在加载冲突明细...', 'Loading conflicts...')} />
            </div>
          ) : conflictsQuery.isError ? (
            <LoadFailure
              title={tr('加载冲突数据失败', 'Failed to load conflict data')}
              error={conflictsQuery.error}
              onRetry={() => void conflictsQuery.refetch()}
            />
          ) : conflictTab === 'conflicts' ? (
            (() => {
              const visibleFallbacks = (conflictsQuery.data?.fallbacks ?? []).filter(
                (f) => conflictFilterSource === 'all' || f.source_id === conflictFilterSource,
              );
              const visibleConflicts = (conflictsQuery.data?.conflicts ?? []).filter(
                (c) =>
                  !c.resolved &&
                  (conflictFilterSource === 'all' || c.source_id === conflictFilterSource),
              );
              if (visibleFallbacks.length === 0 && visibleConflicts.length === 0) {
                return (
                  <EmptyState
                    title={tr('当前没有待处理的价格冲突', 'No unresolved price conflicts')}
                    description={tr(
                      '所有在售模型官网价与 OpenRouter 均一致或已确认，后续若价格变动会自动重新提醒。',
                      'All active official prices match OpenRouter or have been resolved. Future price changes will resurface automatically.',
                    )}
                  />
                );
              }
              return (
                <>
                  {visibleFallbacks.map((fb) => (
                    <Notice
                      key={fb.source_id}
                      tone="warning"
                      title={tr(
                        `${localizeSourceName(fb.source_id, fb.source_id, locale)} 官网抓取失败 · 已自动启用 OpenRouter 渠道兜底`,
                        `${localizeSourceName(fb.source_id, fb.source_id, locale)} Official Scrape Failed · OpenRouter Fallback Active`,
                      )}
                      detail={tr(
                        `已自动写入 ${fb.applied_count || fb.matched_models} 个模型的渠道参考价（basis=channel，不覆盖官方价）；待官网恢复后重新点击该厂商「同步」即可自动解除兜底。`,
                        `Applied ${fb.applied_count || fb.matched_models} OpenRouter channel fallback prices (basis=channel). Re-sync the official source once recovered to clear.`,
                      )}
                    />
                  ))}
                  {visibleConflicts.length > 0 && (
                    <Table<OpenRouterConflictItem>
                      className="data-table"
                      size="small"
                      rowKey="conflict_id"
                      pagination={{ pageSize: 10, showSizeChanger: false }}
                      dataSource={visibleConflicts}
                      columns={[
                        {
                          title: tr('厂商 / 模型', 'Vendor / Model'),
                          key: 'model',
                          render: (_, r) => (
                            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                              <LobeIcon name={r.publisher_id} modelId={r.official_id} size={18} />
                              <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                                <code>{r.official_id}</code>
                                <span style={{ fontSize: 11, color: 'var(--muted)' }}>
                                  {localizeSourceName(r.source_id, r.source_id, locale)}
                                </span>
                              </div>
                            </div>
                          ),
                        },
                        {
                          title: tr('官网价 ($/1M)', 'Official ($/1M)'),
                          key: 'official',
                          width: 175,
                          render: (_, r) => (
                            <span style={{ fontSize: 12 }}>
                              In ${r.official_usd_per_1m.input ?? '—'} / Out $
                              {r.official_usd_per_1m.output ?? '—'}
                            </span>
                          ),
                        },
                        {
                          title: tr('OpenRouter ($/1M)', 'OpenRouter ($/1M)'),
                          key: 'or',
                          width: 175,
                          render: (_, r) => (
                            <span style={{ fontSize: 12 }}>
                              In ${r.openrouter_usd_per_1m.input ?? '—'} / Out $
                              {r.openrouter_usd_per_1m.output ?? '—'}
                            </span>
                          ),
                        },
                        {
                          title: tr('偏差', 'Delta'),
                          key: 'diffs',
                          width: 145,
                          render: (_, r) => (
                            <span style={{ fontSize: 12, color: 'var(--warn)' }}>
                              {(r.diffs ?? [])
                                .map((d) => `${d.dimension} ${d.delta_pct}%`)
                                .join(' · ')}
                            </span>
                          ),
                        },
                        {
                          title: tr('选择应用哪一个', 'Resolution'),
                          key: 'action',
                          align: 'right',
                          width: 235,
                          render: (_, r) => (
                            <div style={{ display: 'inline-flex', gap: 6 }}>
                              <Button
                                size="small"
                                loading={resolvingKey === `${r.conflict_id}:keep`}
                                onClick={() =>
                                  void handleResolveConflict(`${r.conflict_id}:keep`, {
                                    source_id: r.source_id,
                                    action: 'keep_official',
                                    official_id: r.official_id,
                                  })
                                }
                              >
                                {tr('保留官网价', 'Keep Official')}
                              </Button>
                              <Tooltip
                                title={tr(
                                  '写入 OpenRouter 渠道参考价（basis=channel），不覆盖官网价，可在倍率写回中选择使用',
                                  'Save OpenRouter channel reference price (basis=channel) without overwriting official price',
                                )}
                              >
                                <Button
                                  size="small"
                                  type="primary"
                                  loading={resolvingKey === `${r.conflict_id}:or`}
                                  onClick={() =>
                                    void handleResolveConflict(`${r.conflict_id}:or`, {
                                      source_id: r.source_id,
                                      action: 'use_openrouter',
                                      official_id: r.official_id,
                                    })
                                  }
                                >
                                  {tr('采用 OpenRouter', 'Use OpenRouter')}
                                </Button>
                              </Tooltip>
                            </div>
                          ),
                        },
                      ]}
                    />
                  )}
                </>
              );
            })()
          ) : (
            (() => {
              const visibleNew = (conflictsQuery.data?.new_models ?? []).filter(
                (n) =>
                  !n.resolved &&
                  (conflictFilterSource === 'all' || n.source_id === conflictFilterSource),
              );
              if (visibleNew.length === 0) {
                return (
                  <EmptyState
                    title={tr('暂无待处理的新发现模型', 'No new models to review')}
                    description={tr(
                      '已自动排除全部已知在售与历史归档旧模型；当 OpenRouter 抢先上架新发布型号时会出现在这里。',
                      'Retired legacy models are automatically excluded; newly released models appearing on OpenRouter before official docs will show here.',
                    )}
                  />
                );
              }
              return (
                <>
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 12,
                      flexWrap: 'wrap',
                      marginBottom: 8,
                    }}
                  >
                    <span style={{ fontSize: 12, color: 'var(--muted)' }}>
                      {tr(
                        `当前共 ${visibleNew.length} 个未收录模型（以渠道参考价 basis=channel 收入本地目录，不覆盖官网价）`,
                        `${visibleNew.length} undiscovered model(s) (added with basis=channel reference pricing without overwriting official records)`,
                      )}
                    </span>
                    <Button
                      size="small"
                      type="primary"
                      loading={Boolean(adoptAllProgress)}
                      disabled={Boolean(resolvingKey)}
                      onClick={() => void handleAdoptAllNewModels(visibleNew)}
                    >
                      {adoptAllProgress
                        ? tr(
                            `正在收录 (${adoptAllProgress.done}/${adoptAllProgress.total})...`,
                            `Adding (${adoptAllProgress.done}/${adoptAllProgress.total})...`,
                          )
                        : tr(`全部收录 (${visibleNew.length})`, `Add All (${visibleNew.length})`)}
                    </Button>
                  </div>
                  <Table<OpenRouterNewModelDiscovery>
                  className="data-table"
                  size="small"
                  rowKey="discovery_id"
                  pagination={{ pageSize: 10, showSizeChanger: false }}
                  dataSource={visibleNew}
                  columns={[
                    {
                      title: tr('新发现模型', 'Discovered Model'),
                      key: 'model',
                      render: (_, r) => (
                        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                          <LobeIcon name={r.publisher_id} modelId={r.openrouter_bare_id} size={18} />
                          <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                            <code>{r.openrouter_bare_id}</code>
                            <span style={{ fontSize: 11, color: 'var(--muted)' }}>
                              {localizeSourceName(r.source_id, r.source_id, locale)} · {r.openrouter_model_id}
                            </span>
                          </div>
                        </div>
                      ),
                    },
                    {
                      title: tr('上架日期', 'Released'),
                      key: 'released',
                      width: 110,
                      render: (_, r) => (
                        <code style={{ fontSize: 12, color: 'var(--muted)' }}>
                          {r.released_at || '—'}
                        </code>
                      ),
                    },
                    {
                      title: tr('OpenRouter 参考价 ($/1M)', 'OpenRouter Rate ($/1M)'),
                      key: 'price',
                      width: 195,
                      render: (_, r) => (
                        <span style={{ fontSize: 12 }}>
                          In ${r.openrouter_usd_per_1m.input ?? '—'} / Out $
                          {r.openrouter_usd_per_1m.output ?? '—'}
                        </span>
                      ),
                    },
                    {
                      title: tr('操作', 'Action'),
                      key: 'action',
                      align: 'right',
                      width: 185,
                      render: (_, r) => (
                        <div style={{ display: 'inline-flex', gap: 6 }}>
                          <Button
                            size="small"
                            type="primary"
                            loading={resolvingKey === `${r.discovery_id}:adopt`}
                            disabled={Boolean(adoptAllProgress)}
                            onClick={() =>
                              void handleResolveConflict(`${r.discovery_id}:adopt`, {
                                source_id: r.source_id,
                                action: 'adopt_new_model',
                                openrouter_bare_id: r.openrouter_bare_id,
                                openrouter_model_id: r.openrouter_model_id,
                              })
                            }
                          >
                            {tr('收入目录', 'Add Model')}
                          </Button>
                          <Button
                            size="small"
                            loading={resolvingKey === `${r.discovery_id}:dismiss`}
                            disabled={Boolean(adoptAllProgress)}
                            onClick={() =>
                              void handleResolveConflict(`${r.discovery_id}:dismiss`, {
                                source_id: r.source_id,
                                action: 'dismiss_new_model',
                                openrouter_bare_id: r.openrouter_bare_id,
                                openrouter_model_id: r.openrouter_model_id,
                              })
                            }
                          >
                            {tr('忽略', 'Dismiss')}
                          </Button>
                        </div>
                      ),
                    },
                  ]}
                />
                </>
              );
            })()
          )}
        </div>
      </AppDrawer>

      {/* Artificial Analysis 全局性能跑分 Key 抽屉（仅展示需要填写 API Key 的外部数据源） */}
      <AppDrawer
        open={extensionsDrawerOpen}
        onClose={() => setExtensionsDrawerOpen(false)}
        title={tr('Artificial Analysis 性能跑分 Key', 'Artificial Analysis Benchmark Key')}
        width={480}
        footerActions={
          <Button onClick={() => setExtensionsDrawerOpen(false)}>{tr('关闭', 'Close')}</Button>
        }
      >
        <div className={styles['form-stack']}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ fontSize: 13, fontWeight: 500 }}>
              {tr('全局凭证状态', 'Global Credential Status')}
            </span>
            <StatusLabel tone={aaConfigQuery.data?.api_key_configured ? 'success' : 'neutral'}>
              {aaConfigQuery.data?.api_key_configured
                ? tr('已配置', 'Configured')
                : tr('未配置（可选）', 'Not Configured (Optional)')}
            </StatusLabel>
          </div>
          <div style={{ fontSize: 12, color: 'var(--muted)' }}>
            {tr(
              '填写 1 次即可同步全网模型的实测输出速度（TPS）与首字延迟（TTFT），自动匹配到对应厂商模型。Key 加密保存在本地，不参与导出。',
              'Enter once to sync real-world TPS & TTFT benchmarks across all vendors. Stored encrypted locally and never exported.',
            )}
          </div>
          <div className={styles['form-field']}>
            <label className={styles['form-label']}>Artificial Analysis API Key</label>
            <Input.Password
              value={aaKeyInput}
              onChange={(e) => setAaKeyInput(e.target.value)}
              placeholder={
                aaConfigQuery.data?.api_key_configured
                  ? tr('已加密保存，输入新 Key 可覆盖', 'Saved (encrypted). Enter a new key to replace')
                  : tr('输入 x-api-key', 'Enter x-api-key')
              }
            />
          </div>
          {aaConfigQuery.data?.last_synced_at && (
            <div style={{ fontSize: 12, color: 'var(--muted)' }}>
              {tr(
                `最近同步：${formatShortTime(aaConfigQuery.data.last_synced_at)} · 匹配 ${aaConfigQuery.data.records_matched ?? 0} 条 · 更新 ${aaConfigQuery.data.models_updated ?? 0} 个模型`,
                `Last synced: ${formatShortTime(aaConfigQuery.data.last_synced_at)} · matched ${aaConfigQuery.data.records_matched ?? 0}, updated ${aaConfigQuery.data.models_updated ?? 0}`,
              )}
            </div>
          )}
          {aaConfigQuery.data?.last_error && (
            <Notice
              tone="error"
              title={tr('上次同步失败', 'Previous Sync Failed')}
              detail={aaConfigQuery.data.last_error}
            />
          )}
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', paddingTop: 4 }}>
            <Button
              type="primary"
              icon={<KeyOutlined />}
              loading={savingAaConfig}
              disabled={!aaKeyInput.trim()}
              onClick={() => void handleSaveAaConfig(false)}
            >
              {tr('保存 Key', 'Save Key')}
            </Button>
            <Button
              icon={<SyncOutlined spin={syncingAa} />}
              loading={syncingAa}
              disabled={!aaConfigQuery.data?.api_key_configured}
              onClick={() => void handleSyncAaGlobal()}
            >
              {tr('立即同步全网性能', 'Sync Global Benchmarks')}
            </Button>
            {aaConfigQuery.data?.api_key_configured && (
              <Button danger loading={savingAaConfig} onClick={() => void handleSaveAaConfig(true)}>
                {tr('清除 Key', 'Clear Key')}
              </Button>
            )}
          </div>
        </div>
      </AppDrawer>

      {/* 添加自定义价格源抽屉 */}
      <AppDrawer
        open={createDrawerOpen}
        onClose={() => setCreateDrawerOpen(false)}
        title={tr('添加价格源', 'Add Price Source')}
        width={480}
        footerActions={
          <>
            <Button onClick={() => setCreateDrawerOpen(false)}>{tr('取消', 'Cancel')}</Button>
            <Button
              type="primary"
              loading={creatingSource}
              onClick={() => void handleCreateSource()}
            >
              {tr('保存', 'Save')}
            </Button>
          </>
        }
      >
        <div className={styles['form-stack']}>
          <div className={styles['form-field']}>
            <label className={styles['form-label']}>{tr('厂商名称', 'Vendor Name')}</label>
            <Input
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              placeholder={tr('例如：OpenAI / Anthropic', 'e.g. OpenAI / Anthropic')}
            />
          </div>
          <div className={styles['form-field']}>
            <label className={styles['form-label']}>
              {tr('价格获取路径 (URL)', 'Pricing Source URL')}
            </label>
            <Input
              value={newUrl}
              onChange={(e) => setNewUrl(e.target.value)}
              placeholder="https://..."
            />
            <span className={styles['form-hint']}>
              {tr(
                '填写官方价格文档地址或 JSON 价格接口地址。',
                'Enter an official pricing documentation URL or JSON pricing API endpoint.',
              )}
            </span>
          </div>
          <div className={styles['form-field']}>
            <label className={styles['form-label']}>
              {tr('发布日期获取路径 (URL)', 'Release Date Source URL')}
            </label>
            <Input
              value={newReleaseUrl}
              onChange={(e) => setNewReleaseUrl(e.target.value)}
              placeholder="https://... (optional)"
            />
            <span className={styles['form-hint']}>
              {tr(
                '可选：填写官方更新日志或模型发布时间页面地址，将在获取时一并抓取解析。',
                'Optional: enter an official changelog or release notes URL to extract model release dates.',
              )}
            </span>
          </div>
        </div>
      </AppDrawer>
    </div>
  );
};
