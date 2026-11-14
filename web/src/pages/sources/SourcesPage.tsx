import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Input, Spin, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  DownOutlined,
  EditOutlined,
  EyeOutlined,
  FileTextOutlined,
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
  PriceComponent,
  PriceData,
  Resource,
  SourceData,
  SourceFetchHistoryItem,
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

  // Path & fetch history drawer state ("修改路径")
  const [pathSourceId, setPathSourceId] = React.useState<string | null>(null);
  const [editUrl, setEditUrl] = React.useState('');
  const [editReleaseUrl, setEditReleaseUrl] = React.useState('');
  const [editName, setEditName] = React.useState('');
  const [savingSource, setSavingSource] = React.useState(false);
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
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['source-fetch-history'] }),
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
    setEditName(record.data.name || record.id);
    setEditUrl(getPrimaryUrl(record.data));
    setEditReleaseUrl(getReleaseDateUrl(record.data));
    setExpandedSeqs({});
    setPageIdxBySeq({});
  };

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
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
        queryClient.invalidateQueries({ queryKey: ['source-fetch-history'] }),
      ]);
      const modelsCount = job.data?.result?.normalized_models ?? 0;
      if (['failed', 'partial_failure'].includes(job.data.result?.status)) {
        toast.warning(tr(`${sourceLabel} 未完整获取`, `${sourceLabel} fetched with issues`), {
          detail: tr(
            `提取 ${modelsCount} 个模型；失败部分保留旧数据，请查看来源错误。`,
            `Extracted ${modelsCount} models; failed items kept previous data. Check source errors for details.`,
          ),
        });
        if (openAfterFetch) {
          if (modelsCount > 0 || (pricesBySource.get(record.id)?.length ?? 0) > 0) {
            openPricesDrawer(record);
          } else {
            openPathDrawer(record);
          }
        }
        return;
      }
      toast.success(tr(`${sourceLabel} 价格获取完成`, `${sourceLabel} prices fetched`), {
        detail:
          modelsCount > 0
            ? tr(
                `已成功提取 ${modelsCount} 个模型的官方价格`,
                `Extracted official prices for ${modelsCount} models`,
              )
            : tr(
                '页面已获取，但未识别到结构化模型价格表',
                'Page fetched, but no structured model pricing table was recognized',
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
      toast.error(tr(`${sourceLabel} 获取失败`, `Failed to fetch ${sourceLabel}`), { error: err });
      await queryClient.invalidateQueries({ queryKey: ['sources'] });
    } finally {
      setRefreshingId(null);
    }
  };

  const handleSaveAndFetch = async (fetchAfterSave: boolean) => {
    if (!pathSource) return;
    const trimmedUrl = editUrl.trim();
    const trimmedReleaseUrl = editReleaseUrl.trim();
    if (!trimmedUrl) {
      toast.warning(tr('请填写价格获取路径 (URL)', 'Please enter a pricing source URL'));
      return;
    }
    setSavingSource(true);
    try {
      const updatedData: SourceData = {
        ...pathSource.data,
        name: editName.trim() || pathSource.data.name || pathSource.id,
        pricing: {
          ...(pathSource.data.pricing ?? {}),
          urls: [trimmedUrl],
        },
        release_dates: {
          ...(pathSource.data.release_dates ?? {}),
          urls: trimmedReleaseUrl ? [trimmedReleaseUrl] : [],
          retrieval: pathSource.data.release_dates?.retrieval || 'http_get',
        },
      };
      if (updatedData.parser) {
        updatedData.parser = {
          ...updatedData.parser,
          url: trimmedUrl,
        };
      }
      const saved = await api.updateResource<SourceData>(
        'sources',
        pathSource.id,
        updatedData,
        pathSource.version,
      );
      toast.success(tr('获取路径已保存', 'Source URL saved'));
      await queryClient.invalidateQueries({ queryKey: ['sources'] });
      if (fetchAfterSave) {
        await handleFetchSource(saved, false);
        setExpandedSeqs({});
        setPageIdxBySeq({});
      } else {
        setPathSourceId(null);
      }
    } catch (err) {
      toast.error(tr('保存路径失败', 'Failed to save source URL'), { error: err });
    } finally {
      setSavingSource(false);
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
            <div className={styles['url-cell']}>
              <span className={styles['url-role-label']}>{tr('发布日期', 'Release')}</span>
              {releaseUrl ? (
                <>
                  <code className={styles['url-code']} title={releaseUrl}>
                    {releaseUrl}
                  </code>
                  <CopyButton
                    text={releaseUrl}
                    label={tr('复制发布日期路径', 'Copy Release Date URL')}
                  />
                </>
              ) : (
                <span className={styles['url-empty-hint']}>{tr('未配置', 'Not set')}</span>
              )}
            </div>
          </div>
        );
      },
    },
    {
      title: tr('状态 / 模型数', 'Status / Models'),
      key: 'status',
      width: 170,
      render: (_, record) => {
        const rows = pricesBySource.get(record.id) ?? [];
        const liveCount = rows.filter((r) => !r.isLegacy).length;
        const info = describeSourceStatus(record.data, rows.length, liveCount, locale);
        const badge = <StatusLabel tone={info.tone}>{info.label}</StatusLabel>;
        return info.detail ? <Tooltip title={info.detail}>{badge}</Tooltip> : badge;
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
      width: isEn ? 285 : 275,
      render: (_, record, rowIndex) => {
        const pCount = pricesBySource.get(record.id)?.length ?? 0;
        return (
          <div className={styles['row-actions']}>
            <Button
              size="small"
              type="primary"
              icon={<SyncOutlined spin={refreshingId === record.id} />}
              loading={refreshingId === record.id}
              onClick={() => void handleFetchSource(record, true)}
              data-tour={rowIndex === 0 ? 'sources-sync-first' : undefined}
            >
              {tr('获取价格', 'Sync')}
            </Button>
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
              {tr('修改路径', 'Edit URL')}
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
              title={tr('峰谷时段规则', 'Peak / off-peak pricing rule')}
            >
              {row.specialRuleDisplay}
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
                '汇总集合商平台与云平台托管第三方模型的渠道报价，仅供跨渠道比价参考，不参与官方标准命名、默认定价与智能体基准对齐',
                'Aggregated third-party channel quotes for cross-channel price comparison only; excluded from official canonical naming, default pricing, and agent alignment.',
              )
            : tr(
                '仅展示拥有原厂模型定价权的官方厂商价格源，点击「获取价格」即可提取原厂模型的输入/输出官方单价与 New API 倍率',
                'First-party model vendors only. Sync any source to extract official input/output model prices and New API ratios.',
              )
        }
        actions={
          <div className={styles['header-actions-group']}>
            {viewScope === 'official' ? (
              <Button onClick={() => handleSwitchScope('channel')}>
                {tr(
                  `查看集合商参考源 (${channelSortedSources.length})`,
                  `Aggregator Sources (${channelSortedSources.length})`,
                )}
              </Button>
            ) : (
              <Button type="primary" ghost onClick={() => handleSwitchScope('official')}>
                {tr(
                  `返回官方价格源 (${officialSortedSources.length})`,
                  `Back to Official Sources (${officialSortedSources.length})`,
                )}
              </Button>
            )}
            <Button
              icon={<SyncOutlined spin={batchState?.mode === 'all'} />}
              disabled={Boolean(batchState?.running)}
              onClick={() => void handleRunBatch('all')}
              title={tr(
                '重新获取并更新当前列表全部来源的最新价格',
                'Re-fetch and update prices for all sources in the current view',
              )}
            >
              {tr('全量同步价格', 'Sync All')}
            </Button>
            <Button
              icon={<ThunderboltOutlined />}
              disabled={Boolean(batchState?.running) || notRefreshedCount === 0}
              onClick={() => void handleRunBatch('pending')}
              title={tr(
                '仅针对尚未获取价格的来源执行获取',
                'Fetch only sources whose prices have not been fetched yet',
              )}
            >
              {tr(`补全待获取 (${notRefreshedCount})`, `Sync Pending (${notRefreshedCount})`)}
            </Button>
            <Button
              icon={<ReloadOutlined />}
              danger={failedCount > 0}
              disabled={Boolean(batchState?.running) || failedCount === 0}
              onClick={() => void handleRunBatch('failed')}
              title={tr(
                '仅重试最近获取报错或失败的来源',
                'Retry only sources whose latest fetch failed',
              )}
            >
              {tr(`重试失败 (${failedCount})`, `Retry Failed (${failedCount})`)}
            </Button>
            {viewScope === 'official' && (
              <Button
                type="primary"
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
                `正在批量同步官方价格 (${batchState.current} / ${batchState.total})：`,
                `Syncing official prices (${batchState.current} / ${batchState.total}):`,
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

      {/* 修改路径抽屉：上方修改获取路径，下方直接折叠展示抓取原文（含获取时间与渲染切换） */}
      <AppDrawer
        open={Boolean(pathSource)}
        onClose={() => setPathSourceId(null)}
        title={
          pathSource ? (
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
              <LobeIcon name={pathSource.data.publisher_id || pathSource.id} size={20} />
              <span>
                {tr(
                  `${pathSourceDisplayName} · 修改价格获取路径`,
                  `${pathSourceDisplayName} · Edit Pricing URL`,
                )}
              </span>
            </span>
          ) : (
            tr('修改价格获取路径', 'Edit Pricing URL')
          )
        }
        width={820}
        footerActions={
          pathSource ? (
            <>
              <Button onClick={() => setPathSourceId(null)}>{tr('取消', 'Cancel')}</Button>
              <Button
                loading={savingSource && refreshingId !== pathSource.id}
                disabled={refreshingId === pathSource.id}
                onClick={() => void handleSaveAndFetch(false)}
              >
                {tr('保存路径', 'Save URL')}
              </Button>
              <Button
                type="primary"
                icon={<SyncOutlined spin={refreshingId === pathSource.id} />}
                loading={savingSource || refreshingId === pathSource.id}
                onClick={() => void handleSaveAndFetch(true)}
              >
                {tr('保存并获取价格', 'Save & Fetch')}
              </Button>
            </>
          ) : undefined
        }
      >
        {pathSource && (
          <div className={styles['drawer-stack']}>
            <div className={styles['path-editor-card']}>
              <div className={styles['form-field']}>
                <label className={styles['form-label']}>
                  {tr('价格获取路径 (URL)', 'Pricing Source URL')}
                </label>
                <Input
                  value={editUrl}
                  onChange={(e) => setEditUrl(e.target.value)}
                  placeholder="https://..."
                />
                <span className={styles['form-hint']}>
                  {tr('当前生效价格路径：', 'Active pricing URL: ')}
                  {getPrimaryUrl(pathSource.data) || tr('未配置', 'Not configured')}
                </span>
              </div>
              <div className={styles['form-field']}>
                <label className={styles['form-label']}>
                  {tr('发布日期获取路径 (URL)', 'Release Date Source URL')}
                </label>
                <Input
                  value={editReleaseUrl}
                  onChange={(e) => setEditReleaseUrl(e.target.value)}
                  placeholder="https://..."
                />
                <span className={styles['form-hint']}>
                  {tr('当前生效发布日期路径：', 'Active release date URL: ')}
                  {getReleaseDateUrl(pathSource.data) ||
                    tr(
                      '未配置（同步时将自动跳过或按模型 ID 中的年份日期解析）',
                      'Not configured (optional changelog / release notes URL)',
                    )}
                </span>
              </div>
            </div>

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
                          '尚未获取原文（点击「获取价格」或下方「保存并获取价格」后即可查看）',
                          'No fetch history yet (click "Sync" or "Save & Fetch" to create one)',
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
                                const roleLabel =
                                  ev.role === 'release_dates'
                                    ? tr('发布日期', 'Release')
                                    : ev.role === 'pricing'
                                      ? tr('价格', 'Pricing')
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
                                    {`${roleLabel} #${pIdx + 1}${ev.bytes ? ` (${formatByteSize(ev.bytes)})` : ''}`}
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
        )}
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
