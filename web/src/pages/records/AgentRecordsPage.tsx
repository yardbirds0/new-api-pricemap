import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Badge,
  Button,
  Input,
  InputNumber,
  Popover,
  Segmented,
  Select,
  Space,
  Switch,
  Tabs,
  Tooltip,
  message,
} from 'antd';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useNavigate, useSearchParams } from 'react-router-dom';
import clsx from 'clsx';
import dayjs from 'dayjs';
import {
  ArrowRightOutlined,
  BulbOutlined,
  CaretDownOutlined,
  ClockCircleOutlined,
  CloseOutlined,
  CopyOutlined,
  DownOutlined,
  DownloadOutlined,
  ExternalLinkOutlined,
  FilterOutlined,
  FullscreenExitOutlined,
  FullscreenOutlined,
  LeftOutlined,
  RightOutlined,
  ToolOutlined,
  UpOutlined,
  VerticalAlignTopOutlined,
} from '../../components/icons';
import {
  AppDrawer,
  CopyButton,
  EmptyState,
  FactList,
  MarkdownContentViewer,
  SearchInput,
} from '../../components/common';
import { LobeIcon } from '../../components/LobeIcon';
import { useI18n } from '../../i18n';
import { api } from '../../services/api';
import { cacheScaleMix, formatCacheRate } from '../../theme/cacheScale';
import { displayEffortName, EFFORT_LEVELS, effortColor, effortStep } from '../../theme/effortScale';
import type {
  AgentCallRecord,
  ChannelData,
  InstanceData,
  ModelData,
  OfferingData,
  SourceData,
} from '../../types/api';
import {
  buildAgentLookupMaps,
  humanizeAssistantMarkdown,
  presentToolStep,
  presentTurnFailure,
} from '../../utils/agentPresentation';
import { AgentArtifactsSection } from '../agent/AgentArtifactCard';
import { AgentInteractiveProvider } from '../agent/AgentEntityLinks';
import './AgentRecordsPage.css';

type ResultVerdict = 'all' | 'success' | 'failed';
type TimePreset = '15m' | '1h' | '6h' | '24h' | '7d' | '30d' | '90d' | 'all' | 'custom';
type GroupingMode = 'time' | 'channel' | 'model' | 'session';
type RegexField = 'model' | 'channel' | 'id' | 'prompt';

type ColumnId =
  | 'time'
  | 'result'
  | 'provider'
  | 'model'
  | 'mode'
  | 'tps'
  | 'latency'
  | 'tokens'
  | 'cache';

interface ColumnDef {
  id: ColumnId;
  zhLabel: string;
  enLabel: string;
  align: 'left' | 'right';
  defaultWidth: number;
  minWidth: number;
  maxWidth: number;
  flex?: string;
}

const COLUMNS: readonly ColumnDef[] = [
  {
    id: 'time',
    zhLabel: '请求时间',
    enLabel: 'Time',
    align: 'left',
    defaultWidth: 112,
    minWidth: 96,
    maxWidth: 210,
  },
  {
    id: 'result',
    zhLabel: '结果',
    enLabel: 'Result',
    align: 'left',
    defaultWidth: 86,
    minWidth: 74,
    maxWidth: 140,
  },
  {
    id: 'provider',
    zhLabel: '渠道',
    enLabel: 'Channel',
    align: 'left',
    defaultWidth: 190,
    minWidth: 140,
    maxWidth: 360,
    flex: '1.5fr',
  },
  {
    id: 'model',
    zhLabel: '模型',
    enLabel: 'Model',
    align: 'left',
    defaultWidth: 210,
    minWidth: 150,
    maxWidth: 400,
    flex: '1.6fr',
  },
  {
    id: 'mode',
    zhLabel: '模式',
    enLabel: 'Mode',
    align: 'left',
    defaultWidth: 88,
    minWidth: 68,
    maxWidth: 170,
  },
  {
    id: 'tps',
    zhLabel: 'TPS',
    enLabel: 'TPS',
    align: 'right',
    defaultWidth: 90,
    minWidth: 72,
    maxWidth: 150,
  },
  {
    id: 'latency',
    zhLabel: '耗时',
    enLabel: 'Latency',
    align: 'right',
    defaultWidth: 92,
    minWidth: 76,
    maxWidth: 160,
  },
  {
    id: 'tokens',
    zhLabel: '消耗',
    enLabel: 'Tokens',
    align: 'right',
    defaultWidth: 156,
    minWidth: 128,
    maxWidth: 250,
  },
  {
    id: 'cache',
    zhLabel: '缓存率',
    enLabel: 'Cache',
    align: 'right',
    defaultWidth: 80,
    minWidth: 68,
    maxWidth: 140,
  },
];

const COL_WIDTHS_STORAGE_KEY = 'pricemap.records.colWidths.v1';

interface AdvancedFilterState {
  efforts: string[];
  endpoints: string[];
  sessionId: string;
  jobOrCallId: string;
  latencyMin: number | null;
  latencyMax: number | null;
  tokensMin: number | null;
  tokensMax: number | null;
  regexField: RegexField;
  regexPattern: string;
}

const EMPTY_ADVANCED_FILTERS: AdvancedFilterState = {
  efforts: [],
  endpoints: [],
  sessionId: '',
  jobOrCallId: '',
  latencyMin: null,
  latencyMax: null,
  tokensMin: null,
  tokensMax: null,
  regexField: 'model',
  regexPattern: '',
};

const PRESET_MS: Record<Exclude<TimePreset, 'all' | 'custom'>, number> = {
  '15m': 15 * 60 * 1000,
  '1h': 60 * 60 * 1000,
  '6h': 6 * 60 * 60 * 1000,
  '24h': 24 * 60 * 60 * 1000,
  '7d': 7 * 24 * 60 * 60 * 1000,
  '30d': 30 * 24 * 60 * 60 * 1000,
  '90d': 90 * 24 * 60 * 60 * 1000,
};

function formatDuration(ms?: number): string {
  if (ms === undefined || ms === null || ms <= 0) return '—';
  if (ms < 1000) return `${Math.round(ms)} ms`;
  return `${(ms / 1000).toFixed(2)} s`;
}

function formatCompactTokens(n?: number): string {
  if (!n || n <= 0) return '0';
  if (n >= 1_000_000) {
    const v = n / 1_000_000;
    return `${v >= 10 ? v.toFixed(1) : v.toFixed(2)}M`;
  }
  if (n >= 1_000) {
    const v = n / 1_000;
    return `${v >= 100 ? Math.round(v) : Number(v.toFixed(1))}K`;
  }
  return n.toLocaleString();
}

function formatTimestampPair(ms: number, isoFallback: string): { shortTime: string; fullTime: string } {
  const d = ms > 0 ? dayjs(ms) : dayjs(isoFallback);
  if (!d.isValid()) {
    return { shortTime: isoFallback.slice(0, 19) || '—', fullTime: isoFallback || '—' };
  }
  return {
    shortTime: d.format('MM-DD HH:mm:ss'),
    fullTime: d.format('YYYY-MM-DD HH:mm:ss.SSS'),
  };
}

function loadSavedColumnWidths(): Partial<Record<ColumnId, number>> {
  try {
    const raw = window.localStorage.getItem(COL_WIDTHS_STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw) as Record<string, unknown>;
    const out: Partial<Record<ColumnId, number>> = {};
    for (const col of COLUMNS) {
      const v = parsed[col.id];
      if (typeof v === 'number' && Number.isFinite(v)) {
        out[col.id] = Math.min(col.maxWidth, Math.max(col.minWidth, Math.round(v)));
      }
    }
    return out;
  } catch {
    return {};
  }
}

function downloadTextFile(filename: string, content: string, mimeType: string) {
  const blob = new Blob([content], { type: mimeType });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement('a');
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function toCsvCell(val: unknown): string {
  const s = val === null || val === undefined ? '' : String(val);
  if (/[",\r\n]/.test(s)) {
    return `"${s.replace(/"/g, '""')}"`;
  }
  return s;
}

export function AgentRecordsPage() {
  const { locale, tr } = useI18n();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [msgApi, contextHolder] = message.useMessage();

  const initialSession = searchParams.get('session') || '';
  const initialJob = searchParams.get('job') || '';
  const initialCall = searchParams.get('call') || '';

  // Primary toolbar filters
  const [searchText, setSearchText] = useState('');
  const [timePreset, setTimePreset] = useState<TimePreset>(
    initialSession || initialJob || initialCall ? 'all' : '30d',
  );
  const [customFromInput, setCustomFromInput] = useState('');
  const [customToInput, setCustomToInput] = useState('');
  const [timePopoverOpen, setTimePopoverOpen] = useState(false);

  const [resultVerdict, setResultVerdict] = useState<ResultVerdict>('all');
  const [selectedModels, setSelectedModels] = useState<string[]>([]);
  const [selectedChannels, setSelectedChannels] = useState<string[]>([]);
  const [grouping, setGrouping] = useState<GroupingMode>('time');

  // More Filters drawer state
  const [advancedFilters, setAdvancedFilters] = useState<AdvancedFilterState>(() => ({
    ...EMPTY_ADVANCED_FILTERS,
    sessionId: initialSession,
    jobOrCallId: initialJob,
  }));
  const [filterDrawerOpen, setFilterDrawerOpen] = useState(false);
  const [draftAdvanced, setDraftAdvanced] = useState<AdvancedFilterState>(EMPTY_ADVANCED_FILTERS);

  // Sync URL query params into filters when navigated from AgentPage
  useEffect(() => {
    const sess = searchParams.get('session') || '';
    const jb = searchParams.get('job') || '';
    const cl = searchParams.get('call') || '';
    if (sess || jb) {
      setAdvancedFilters((prev) => ({
        ...prev,
        sessionId: sess,
        jobOrCallId: jb,
      }));
      setTimePreset('all');
    }
    if (cl) {
      setActiveCallId(cl);
    }
  }, [searchParams]);

  // Header collapse, auto-refresh, scroll & pagination
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [headerCollapsed, setHeaderCollapsed] = useState(false);
  const [pageSize, setPageSize] = useState<number>(50);
  const [page, setPage] = useState<number>(1);
  const [scrolledDown, setScrolledDown] = useState(false);
  const listHostRef = useRef<HTMLDivElement | null>(null);

  // Column widths & resizer
  const [colWidths, setColWidths] = useState<Partial<Record<ColumnId, number>>>(loadSavedColumnWidths);
  useEffect(() => {
    try {
      if (Object.keys(colWidths).length === 0) {
        window.localStorage.removeItem(COL_WIDTHS_STORAGE_KEY);
      } else {
        window.localStorage.setItem(COL_WIDTHS_STORAGE_KEY, JSON.stringify(colWidths));
      }
    } catch {
      // Ignore storage quota issues
    }
  }, [colWidths]);

  const hasCustomWidths = Object.keys(colWidths).length > 0;

  const { gridTemplate, gridMinWidth } = useMemo(() => {
    const tracks: string[] = ['20px'];
    let minSum = 20 + 14 + 24; // checkbox + chevron + inline padding
    for (const col of COLUMNS) {
      const customW = colWidths[col.id];
      if (typeof customW === 'number') {
        tracks.push(`${customW}px`);
        minSum += customW + 16;
      } else if (col.flex) {
        tracks.push(`minmax(${col.minWidth}px, ${col.flex})`);
        minSum += col.defaultWidth + 16;
      } else {
        tracks.push(`${col.defaultWidth}px`);
        minSum += col.defaultWidth + 16;
      }
    }
    tracks.push('14px');
    return {
      gridTemplate: tracks.join(' '),
      gridMinWidth: Math.max(960, minSum),
    };
  }, [colWidths]);

  const handleResizeStart = useCallback(
    (colId: ColumnId, e: React.PointerEvent<HTMLSpanElement>) => {
      e.preventDefault();
      e.stopPropagation();
      const col = COLUMNS.find((c) => c.id === colId);
      if (!col) return;
      const startX = e.clientX;
      const thEl = (e.currentTarget as HTMLElement).parentElement;
      const startWidth = colWidths[colId] ?? (thEl ? thEl.getBoundingClientRect().width : col.defaultWidth);

      const onMove = (moveEvent: PointerEvent) => {
        const delta = moveEvent.clientX - startX;
        const nextWidth = Math.min(col.maxWidth, Math.max(col.minWidth, Math.round(startWidth + delta)));
        setColWidths((prev) => ({ ...prev, [colId]: nextWidth }));
      };
      const onUp = () => {
        window.removeEventListener('pointermove', onMove);
        window.removeEventListener('pointerup', onUp);
      };
      window.addEventListener('pointermove', onMove);
      window.addEventListener('pointerup', onUp);
    },
    [colWidths],
  );

  const handleResetColumn = useCallback((colId: ColumnId) => {
    setColWidths((prev) => {
      const next = { ...prev };
      delete next[colId];
      return next;
    });
  }, []);

  const handleResetAllColumns = useCallback(() => {
    setColWidths({});
  }, []);

  const handleResizeKeyDown = useCallback(
    (colId: ColumnId, e: React.KeyboardEvent) => {
      const col = COLUMNS.find((c) => c.id === colId);
      if (!col) return;
      if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
        e.preventDefault();
        const step = e.shiftKey ? 24 : 8;
        const cur = colWidths[colId] ?? col.defaultWidth;
        const next = Math.min(
          col.maxWidth,
          Math.max(col.minWidth, cur + (e.key === 'ArrowRight' ? step : -step)),
        );
        setColWidths((prev) => ({ ...prev, [colId]: next }));
      } else if (e.key === 'Enter' || e.key === '0') {
        e.preventDefault();
        handleResetColumn(colId);
      }
    },
    [colWidths, handleResetColumn],
  );

  // Active row detail drawer & row checkbox selection
  const [activeCallId, setActiveCallId] = useState<string | null>(initialCall || null);
  const [detailTab, setDetailTab] = useState<string>('overview');
  const [selection, setSelection] = useState<Map<string, AgentCallRecord>>(() => new Map());
  const selectionAnchorRef = useRef<string | null>(null);

  // Compute query time bounds
  const [nowTick, setNowTick] = useState(() => Date.now());
  const resolvedWindow = useMemo(() => {
    if (timePreset === 'custom') {
      const f = customFromInput ? dayjs(customFromInput).valueOf() : undefined;
      const t = customToInput ? dayjs(customToInput).valueOf() : undefined;
      return {
        from: f && Number.isFinite(f) ? f : undefined,
        to: t && Number.isFinite(t) ? t : undefined,
        displayFrom: f && Number.isFinite(f) ? f : nowTick - PRESET_MS['30d'],
        displayTo: t && Number.isFinite(t) ? t : nowTick,
      };
    }
    if (timePreset === 'all') {
      return {
        from: undefined,
        to: undefined,
        displayFrom: nowTick - PRESET_MS['90d'],
        displayTo: nowTick,
      };
    }
    const span = PRESET_MS[timePreset];
    return {
      from: undefined,
      to: undefined,
      displayFrom: nowTick - span,
      displayTo: nowTick,
    };
  }, [timePreset, customFromInput, customToInput, nowTick]);

  // Query backend records
  const singleModelParam = selectedModels.length === 1 ? selectedModels[0] : undefined;
  const singleChannelParam = selectedChannels.length === 1 ? selectedChannels[0] : undefined;
  const singleEffortParam =
    advancedFilters.efforts.length === 1 ? advancedFilters.efforts[0] : undefined;
  const singleEndpointParam =
    advancedFilters.endpoints.length === 1 ? advancedFilters.endpoints[0] : undefined;

  const listQuery = useQuery({
    queryKey: [
      'agent-records',
      {
        q: searchText.trim(),
        status: resultVerdict,
        window: timePreset !== 'all' && timePreset !== 'custom' ? timePreset : '',
        from: resolvedWindow.from,
        to: resolvedWindow.to,
        model: singleModelParam,
        channel_id: singleChannelParam,
        effort: singleEffortParam,
        endpoint: singleEndpointParam,
        session_id: advancedFilters.sessionId.trim(),
        job_id: advancedFilters.jobOrCallId.trim(),
      },
    ],
    queryFn: async () => {
      setNowTick(Date.now());
      return api.listAgentRecords({
        q: searchText.trim() || undefined,
        status: resultVerdict === 'all' ? undefined : resultVerdict,
        window:
          timePreset !== 'all' && timePreset !== 'custom' ? timePreset : undefined,
        from: resolvedWindow.from,
        to: resolvedWindow.to,
        model: singleModelParam,
        channel_id: singleChannelParam,
        effort: singleEffortParam,
        endpoint: singleEndpointParam,
        session_id: advancedFilters.sessionId.trim() || undefined,
        job_id:
          advancedFilters.jobOrCallId.trim() && !advancedFilters.jobOrCallId.includes(':')
            ? advancedFilters.jobOrCallId.trim()
            : undefined,
        limit: 500,
      });
    },
    placeholderData: keepPreviousData,
    refetchInterval: autoRefresh ? 3000 : false,
  });

  // Unfiltered window facet query so model/channel dropdowns remain populated while filtering
  const facetQuery = useQuery({
    queryKey: [
      'agent-records-facets',
      timePreset !== 'all' && timePreset !== 'custom' ? timePreset : 'all',
      resolvedWindow.from,
      resolvedWindow.to,
    ],
    queryFn: () =>
      api.listAgentRecords({
        window:
          timePreset !== 'all' && timePreset !== 'custom' ? timePreset : undefined,
        from: resolvedWindow.from,
        to: resolvedWindow.to,
        limit: 1,
      }),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });

  const facets = facetQuery.data?.facets ?? listQuery.data?.facets;

  // Compiled regex for client-side refinement
  const compiledRegex = useMemo(() => {
    const pat = advancedFilters.regexPattern.trim();
    if (!pat) return null;
    try {
      return new RegExp(pat, 'i');
    } catch {
      return null;
    }
  }, [advancedFilters.regexPattern]);

  // Apply multi-value & numeric range & regex filters cleanly on client
  const filteredItems = useMemo(() => {
    const raw = listQuery.data?.items ?? [];
    const modelSet = selectedModels.length > 1 ? new Set(selectedModels) : null;
    const chanSet = selectedChannels.length > 1 ? new Set(selectedChannels) : null;
    const effortSet =
      advancedFilters.efforts.length > 1
        ? new Set(advancedFilters.efforts.map((e) => e.toLowerCase()))
        : null;
    const endpointSet =
      advancedFilters.endpoints.length > 1
        ? new Set(advancedFilters.endpoints.map((e) => e.toLowerCase()))
        : null;
    const exactIdFilter = advancedFilters.jobOrCallId.trim().toLowerCase();

    return raw.filter((rec) => {
      if (rec.status === 'running') return false;
      if (resultVerdict === 'success' && rec.status !== 'success') return false;
      if (resultVerdict === 'failed' && rec.status !== 'failed') return false;
      if (modelSet && !modelSet.has(rec.model)) return false;
      if (chanSet && !chanSet.has(rec.channel_id)) return false;
      if (effortSet && !effortSet.has((rec.reasoning_effort || '').toLowerCase())) return false;
      if (endpointSet) {
        const ep = (rec.endpoint || 'chat').toLowerCase();
        if (!endpointSet.has(ep)) return false;
      }
      if (exactIdFilter && exactIdFilter.includes(':')) {
        if (!rec.id.toLowerCase().includes(exactIdFilter)) return false;
      }
      if (
        advancedFilters.latencyMin !== null &&
        rec.latency_ms < advancedFilters.latencyMin
      ) {
        return false;
      }
      if (
        advancedFilters.latencyMax !== null &&
        rec.latency_ms > advancedFilters.latencyMax
      ) {
        return false;
      }
      const totTokens = rec.tokens?.total ?? 0;
      if (advancedFilters.tokensMin !== null && totTokens < advancedFilters.tokensMin) {
        return false;
      }
      if (advancedFilters.tokensMax !== null && totTokens > advancedFilters.tokensMax) {
        return false;
      }
      if (compiledRegex) {
        let target = '';
        if (advancedFilters.regexField === 'model') target = rec.model || '';
        else if (advancedFilters.regexField === 'channel')
          target = `${rec.channel_name || ''} ${rec.channel_id || ''}`;
        else if (advancedFilters.regexField === 'id')
          target = `${rec.id} ${rec.job_id} ${rec.session_id}`;
        else if (advancedFilters.regexField === 'prompt') target = rec.user_prompt || '';
        if (!compiledRegex.test(target)) return false;
      }
      return true;
    });
  }, [
    listQuery.data?.items,
    resultVerdict,
    selectedModels,
    selectedChannels,
    advancedFilters,
    compiledRegex,
  ]);

  // Reset pagination & selection when filter signature changes
  const filterSignature = useMemo(
    () =>
      JSON.stringify({
        q: searchText.trim(),
        timePreset,
        customFromInput,
        customToInput,
        resultVerdict,
        selectedModels,
        selectedChannels,
        advancedFilters,
      }),
    [
      searchText,
      timePreset,
      customFromInput,
      customToInput,
      resultVerdict,
      selectedModels,
      selectedChannels,
      advancedFilters,
    ],
  );

  useEffect(() => {
    setPage(1);
    selectionAnchorRef.current = null;
    setSelection((prev) => (prev.size === 0 ? prev : new Map()));
  }, [filterSignature]);

  const totalFiltered = filteredItems.length;
  const maxPage = Math.max(1, Math.ceil(totalFiltered / pageSize));
  const safePage = Math.min(page, maxPage);
  const pagedItems = useMemo(() => {
    const start = (safePage - 1) * pageSize;
    return filteredItems.slice(start, start + pageSize);
  }, [filteredItems, safePage, pageSize]);

  // Group paged items when grouping != 'time'
  const groupedSections = useMemo(() => {
    if (grouping === 'time') {
      return [{ key: '__all__', title: '', count: pagedItems.length, rows: pagedItems }];
    }
    const map = new Map<string, { title: string; rows: AgentCallRecord[] }>();
    for (const row of pagedItems) {
      let key = '';
      let title = '';
      if (grouping === 'channel') {
        key = row.channel_id || '__unknown_channel__';
        title = row.channel_name
          ? `${row.channel_name}${row.channel_id ? ` · #${row.channel_id}` : ''}`
          : row.channel_id
            ? `#${row.channel_id}`
            : tr('未标记渠道', 'Unassigned Channel');
      } else if (grouping === 'model') {
        key = row.model || '__unknown_model__';
        title = row.model || tr('未知模型', 'Unknown Model');
      } else {
        key = row.session_id || row.job_id || '__unknown_session__';
        const shortSess = (row.session_id || row.job_id || '').slice(0, 12);
        const promptPreview = (row.user_prompt || '').replace(/\s+/g, ' ').trim().slice(0, 36);
        title = promptPreview
          ? `${promptPreview}${row.user_prompt.length > 36 ? '…' : ''} (${shortSess})`
          : shortSess || tr('未分组会话', 'Ungrouped Session');
      }
      const existing = map.get(key);
      if (existing) {
        existing.rows.push(row);
      } else {
        map.set(key, { title, rows: [row] });
      }
    }
    return Array.from(map.entries()).map(([key, v]) => ({
      key,
      title: v.title,
      count: v.rows.length,
      rows: v.rows,
    }));
  }, [grouping, pagedItems, tr]);

  // Count advanced filters for badge
  const advancedFilterCount = useMemo(() => {
    let n = 0;
    if (advancedFilters.efforts.length > 0) n++;
    if (advancedFilters.endpoints.length > 0) n++;
    if (advancedFilters.sessionId.trim()) n++;
    if (advancedFilters.jobOrCallId.trim()) n++;
    if (advancedFilters.latencyMin !== null || advancedFilters.latencyMax !== null) n++;
    if (advancedFilters.tokensMin !== null || advancedFilters.tokensMax !== null) n++;
    if (advancedFilters.regexPattern.trim()) n++;
    return n;
  }, [advancedFilters]);

  // Build active filter chips (matching omc RequestFilterChips)
  const activeChips = useMemo(() => {
    const chips: Array<{ id: string; label: string; onRemove: () => void }> = [];
    if (searchText.trim()) {
      chips.push({
        id: 'q',
        label: `${tr('搜索', 'Search')}: ${searchText.trim()}`,
        onRemove: () => setSearchText(''),
      });
    }
    for (const m of selectedModels) {
      chips.push({
        id: `model:${m}`,
        label: `${tr('模型', 'Model')}: ${m}`,
        onRemove: () => setSelectedModels((prev) => prev.filter((x) => x !== m)),
      });
    }
    for (const chId of selectedChannels) {
      const chObj = facets?.channels?.find((c) => c.channel_id === chId);
      const chLabel = chObj?.channel_name ? `${chObj.channel_name} (#${chId})` : `#${chId}`;
      chips.push({
        id: `channel:${chId}`,
        label: `${tr('渠道', 'Channel')}: ${chLabel}`,
        onRemove: () => setSelectedChannels((prev) => prev.filter((x) => x !== chId)),
      });
    }
    for (const ef of advancedFilters.efforts) {
      chips.push({
        id: `effort:${ef}`,
        label: `${tr('思考模式', 'Effort')}: ${displayEffortName(ef)}`,
        onRemove: () =>
          setAdvancedFilters((prev) => ({
            ...prev,
            efforts: prev.efforts.filter((x) => x !== ef),
          })),
      });
    }
    for (const ep of advancedFilters.endpoints) {
      chips.push({
        id: `endpoint:${ep}`,
        label: `${tr('协议', 'Endpoint')}: ${ep === 'responses' ? 'Responses' : 'Chat'}`,
        onRemove: () =>
          setAdvancedFilters((prev) => ({
            ...prev,
            endpoints: prev.endpoints.filter((x) => x !== ep),
          })),
      });
    }
    if (advancedFilters.sessionId.trim()) {
      chips.push({
        id: 'session',
        label: `${tr('会话', 'Session')}: ${advancedFilters.sessionId.trim()}`,
        onRemove: () => {
          setAdvancedFilters((prev) => ({ ...prev, sessionId: '' }));
          if (searchParams.has('session')) {
            const next = new URLSearchParams(searchParams);
            next.delete('session');
            setSearchParams(next, { replace: true });
          }
        },
      });
    }
    if (advancedFilters.jobOrCallId.trim()) {
      chips.push({
        id: 'job',
        label: `${tr('请求 ID', 'Request ID')}: ${advancedFilters.jobOrCallId.trim()}`,
        onRemove: () => {
          setAdvancedFilters((prev) => ({ ...prev, jobOrCallId: '' }));
          if (searchParams.has('job')) {
            const next = new URLSearchParams(searchParams);
            next.delete('job');
            setSearchParams(next, { replace: true });
          }
        },
      });
    }
    if (advancedFilters.latencyMin !== null || advancedFilters.latencyMax !== null) {
      const minS = advancedFilters.latencyMin !== null ? `${advancedFilters.latencyMin}ms` : '0';
      const maxS = advancedFilters.latencyMax !== null ? `${advancedFilters.latencyMax}ms` : '∞';
      chips.push({
        id: 'latency',
        label: `${tr('耗时', 'Latency')}: ${minS} – ${maxS}`,
        onRemove: () =>
          setAdvancedFilters((prev) => ({ ...prev, latencyMin: null, latencyMax: null })),
      });
    }
    if (advancedFilters.tokensMin !== null || advancedFilters.tokensMax !== null) {
      const minS = advancedFilters.tokensMin !== null ? String(advancedFilters.tokensMin) : '0';
      const maxS = advancedFilters.tokensMax !== null ? String(advancedFilters.tokensMax) : '∞';
      chips.push({
        id: 'tokens',
        label: `${tr('消耗', 'Tokens')}: ${minS} – ${maxS}`,
        onRemove: () =>
          setAdvancedFilters((prev) => ({ ...prev, tokensMin: null, tokensMax: null })),
      });
    }
    if (advancedFilters.regexPattern.trim()) {
      chips.push({
        id: 'regex',
        label: `${tr('正则', 'Regex')} (${advancedFilters.regexField}): /${advancedFilters.regexPattern.trim()}/`,
        onRemove: () => setAdvancedFilters((prev) => ({ ...prev, regexPattern: '' })),
      });
    }
    return chips;
  }, [
    searchText,
    selectedModels,
    selectedChannels,
    advancedFilters,
    facets?.channels,
    searchParams,
    setSearchParams,
    tr,
  ]);

  const hasActiveFilter = activeChips.length > 0 || resultVerdict !== 'all';

  const handleClearAllFilters = useCallback(() => {
    setSearchText('');
    setResultVerdict('all');
    setSelectedModels([]);
    setSelectedChannels([]);
    setAdvancedFilters(EMPTY_ADVANCED_FILTERS);
    if (searchParams.has('session') || searchParams.has('job')) {
      const next = new URLSearchParams(searchParams);
      next.delete('session');
      next.delete('job');
      setSearchParams(next, { replace: true });
    }
  }, [searchParams, setSearchParams]);

  // Selection helpers
  const loadedSelectionState = useMemo<'none' | 'some' | 'all'>(() => {
    if (pagedItems.length === 0) return 'none';
    let count = 0;
    for (const item of pagedItems) {
      if (selection.has(item.id)) count++;
    }
    if (count === 0) return 'none';
    if (count === pagedItems.length) return 'all';
    return 'some';
  }, [pagedItems, selection]);

  const selectAllRef = useRef<HTMLInputElement | null>(null);
  useEffect(() => {
    if (selectAllRef.current) {
      selectAllRef.current.indeterminate = loadedSelectionState === 'some';
    }
  }, [loadedSelectionState]);

  const handleToggleSelectAll = useCallback(
    (checked: boolean) => {
      setSelection((prev) => {
        const next = new Map(prev);
        if (checked) {
          for (const item of pagedItems) next.set(item.id, item);
        } else {
          for (const item of pagedItems) next.delete(item.id);
        }
        return next;
      });
    },
    [pagedItems],
  );

  const handleToggleRowSelect = useCallback(
    (record: AgentCallRecord, isRange: boolean) => {
      const anchorId = selectionAnchorRef.current;
      setSelection((prev) => {
        const next = new Map(prev);
        const shouldSelect = !next.has(record.id);
        if (isRange && anchorId) {
          const aIdx = pagedItems.findIndex((r) => r.id === anchorId);
          const bIdx = pagedItems.findIndex((r) => r.id === record.id);
          if (aIdx >= 0 && bIdx >= 0) {
            const [lo, hi] = aIdx <= bIdx ? [aIdx, bIdx] : [bIdx, aIdx];
            for (let i = lo; i <= hi; i++) {
              const target = pagedItems[i];
              if (shouldSelect) next.set(target.id, target);
              else next.delete(target.id);
            }
            return next;
          }
        }
        if (shouldSelect) next.set(record.id, record);
        else next.delete(record.id);
        return next;
      });
      if (!isRange || !anchorId) {
        selectionAnchorRef.current = record.id;
      }
    },
    [pagedItems],
  );

  const handleExportSelected = useCallback(
    (format: 'json' | 'csv') => {
      const rows = Array.from(selection.values());
      if (rows.length === 0) return;
      const stamp = dayjs().format('YYYYMMDD-HHmmss');
      if (format === 'json') {
        downloadTextFile(
          `pricemap-requests-${stamp}.json`,
          JSON.stringify(rows, null, 2),
          'application/json;charset=utf-8',
        );
        msgApi.success(tr(`已导出 ${rows.length} 条 JSON 记录`, `Exported ${rows.length} JSON records`));
        return;
      }
      const headers = [
        'id',
        'timestamp',
        'status',
        'instance_name',
        'channel_id',
        'channel_name',
        'model',
        'endpoint',
        'reasoning_effort',
        'tps',
        'latency_ms',
        'ttft_ms',
        'total_tokens',
        'input_tokens',
        'output_tokens',
        'reasoning_tokens',
        'cache_read_tokens',
        'cache_hit_rate',
        'session_id',
        'job_id',
      ];
      const lines = [
        headers.join(','),
        ...rows.map((r) =>
          [
            r.id,
            r.timestamp,
            r.status,
            r.instance_name || r.instance_id,
            r.channel_id,
            r.channel_name,
            r.model,
            r.endpoint || 'chat',
            r.reasoning_effort || '',
            r.tps > 0 ? r.tps.toFixed(2) : '',
            r.latency_ms,
            r.has_ttft ? r.ttft_ms : '',
            r.tokens?.total ?? 0,
            r.tokens?.input ?? 0,
            r.tokens?.output ?? 0,
            r.tokens?.reasoning ?? 0,
            r.tokens?.cache_read ?? 0,
            r.cache_hit_rate ?? 0,
            r.session_id,
            r.job_id,
          ]
            .map(toCsvCell)
            .join(','),
        ),
      ];
      downloadTextFile(
        `pricemap-requests-${stamp}.csv`,
        `\uFEFF${lines.join('\r\n')}`,
        'text/csv;charset=utf-8',
      );
      msgApi.success(tr(`已导出 ${rows.length} 条 CSV 记录`, `Exported ${rows.length} CSV records`));
    },
    [selection, msgApi, tr],
  );

  // Detail drawer query & keyboard navigation ([ and ])
  const detailQuery = useQuery({
    queryKey: ['agent-record-detail', activeCallId],
    queryFn: () => api.getAgentRecord(activeCallId!),
    enabled: Boolean(activeCallId),
  });

  const activeIndex = useMemo(
    () => (activeCallId ? filteredItems.findIndex((item) => item.id === activeCallId) : -1),
    [filteredItems, activeCallId],
  );
  const activeRecord: AgentCallRecord | undefined =
    detailQuery.data ?? (activeIndex >= 0 ? filteredItems[activeIndex] : undefined);

  const openDetail = useCallback(
    (callId: string) => {
      setActiveCallId(callId);
      setDetailTab('overview');
      const next = new URLSearchParams(searchParams);
      next.set('call', callId);
      setSearchParams(next, { replace: true });
    },
    [searchParams, setSearchParams],
  );

  const closeDetail = useCallback(() => {
    setActiveCallId(null);
    if (searchParams.has('call')) {
      const next = new URLSearchParams(searchParams);
      next.delete('call');
      setSearchParams(next, { replace: true });
    }
  }, [searchParams, setSearchParams]);

  const handlePrevRecord = useCallback(() => {
    if (activeIndex > 0) {
      openDetail(filteredItems[activeIndex - 1].id);
    }
  }, [activeIndex, filteredItems, openDetail]);

  const handleNextRecord = useCallback(() => {
    if (activeIndex >= 0 && activeIndex < filteredItems.length - 1) {
      openDetail(filteredItems[activeIndex + 1].id);
    }
  }, [activeIndex, filteredItems, openDetail]);

  useEffect(() => {
    if (!activeCallId) return;
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      if (target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)) return;
      if (e.key === '[' || (e.altKey && e.key === 'ArrowUp')) {
        e.preventDefault();
        handlePrevRecord();
      } else if (e.key === ']' || (e.altKey && e.key === 'ArrowDown')) {
        e.preventDefault();
        handleNextRecord();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [activeCallId, handlePrevRecord, handleNextRecord]);

  // Lookup maps for rich entity rendering inside Detail Drawer
  const instancesQuery = useQuery({
    queryKey: ['instances'],
    queryFn: () => api.listResources<InstanceData>('instances', { limit: 50 }),
    staleTime: 60_000,
  });
  const currentSite = useMemo(
    () => (instancesQuery.data?.items ?? [])[0] ?? null,
    [instancesQuery.data],
  );
  const channelsQuery = useQuery({
    queryKey: ['channels', currentSite?.id],
    queryFn: () =>
      api.listAllResources<ChannelData>('channels', {
        instance_id: currentSite?.id,
      }),
    enabled: Boolean(currentSite?.id),
    staleTime: 60_000,
  });
  const sourcesQuery = useQuery({
    queryKey: ['sources', 'records-lookup'],
    queryFn: () => api.listAllResources<SourceData>('sources'),
    enabled: Boolean(activeCallId),
    staleTime: 60_000,
  });
  const modelsQuery = useQuery({
    queryKey: ['models', 'records-lookup'],
    queryFn: () => api.listAllResources<ModelData>('models'),
    enabled: Boolean(activeCallId),
    staleTime: 60_000,
  });
  const offeringsQuery = useQuery({
    queryKey: ['offerings', 'records-lookup', currentSite?.id],
    queryFn: () =>
      api.listAllResources<OfferingData>('offerings', {
        instance_id: currentSite?.id,
      }),
    enabled: Boolean(activeCallId),
    staleTime: 60_000,
  });

  const lookupMaps = useMemo(
    () =>
      buildAgentLookupMaps(
        {
          sources: sourcesQuery.data?.items,
          models: modelsQuery.data?.items,
          offerings: offeringsQuery.data?.items,
          channels: channelsQuery.data?.items,
          instances: instancesQuery.data?.items,
        },
        locale,
      ),
    [
      sourcesQuery.data,
      modelsQuery.data,
      offeringsQuery.data,
      channelsQuery.data,
      instancesQuery.data,
      locale,
    ],
  );

  // Facet options with brand marks & counts
  const modelSelectOptions = useMemo(() => {
    const list = facets?.models ?? [];
    const seen = new Set<string>();
    const opts = list.map((entry) => {
      seen.add(entry.model);
      return {
        value: entry.model,
        label: `${entry.model} (${entry.count})`,
        rawModel: entry.model,
        count: entry.count,
      };
    });
    for (const sel of selectedModels) {
      if (!seen.has(sel)) {
        opts.push({ value: sel, label: sel, rawModel: sel, count: 0 });
      }
    }
    return opts;
  }, [facets?.models, selectedModels]);

  const channelSelectOptions = useMemo(() => {
    const list = facets?.channels ?? [];
    const seen = new Set<string>();
    const opts = list.map((entry) => {
      seen.add(entry.channel_id);
      const display = entry.channel_name
        ? `${entry.channel_name} (#${entry.channel_id})`
        : `#${entry.channel_id}`;
      return {
        value: entry.channel_id,
        label: `${display} (${entry.count})`,
        rawName: entry.channel_name || entry.channel_id,
        display,
        count: entry.count,
      };
    });
    for (const sel of selectedChannels) {
      if (!seen.has(sel)) {
        opts.push({
          value: sel,
          label: `#${sel}`,
          rawName: sel,
          display: `#${sel}`,
          count: 0,
        });
      }
    }
    return opts;
  }, [facets?.channels, selectedChannels]);

  // Time button label
  const timeButtonLabel = useMemo(() => {
    if (timePreset === 'all') return tr('全部时间', 'All time');
    if (timePreset === 'custom') {
      const f = customFromInput ? dayjs(customFromInput).format('MM-DD HH:mm') : '…';
      const t = customToInput ? dayjs(customToInput).format('MM-DD HH:mm') : '…';
      return `${f} — ${t}`;
    }
    return tr(`最近 ${timePreset}`, `Last ${timePreset}`);
  }, [timePreset, customFromInput, customToInput, tr]);

  // Regex draft validation in More Filters drawer
  const draftRegexError = useMemo(() => {
    const pat = draftAdvanced.regexPattern.trim();
    if (!pat) return '';
    try {
      new RegExp(pat);
      return '';
    } catch (err) {
      return err instanceof Error ? err.message : tr('无效正则表达式', 'Invalid regular expression');
    }
  }, [draftAdvanced.regexPattern, tr]);

  const openFilterDrawer = () => {
    setDraftAdvanced(advancedFilters);
    setFilterDrawerOpen(true);
  };

  // Detail waterfall percentages
  const detailLatency = activeRecord?.latency_ms ?? 0;
  const detailHasTTFT = Boolean(activeRecord?.has_ttft && (activeRecord?.ttft_ms ?? 0) > 0);
  const detailTTFT = detailHasTTFT ? activeRecord!.ttft_ms : 0;
  const detailStreamMs = Math.max(0, detailLatency - detailTTFT);
  const ttftPct =
    detailLatency > 0 && detailTTFT > 0
      ? Math.min(100, Math.max(2, (detailTTFT / detailLatency) * 100))
      : 0;
  const streamPct =
    detailLatency > 0 && detailStreamMs > 0
      ? Math.min(100 - ttftPct, Math.max(2, (detailStreamMs / detailLatency) * 100))
      : 0;

  const detailCacheRate = activeRecord?.cache_hit_rate ?? 0;

  return (
    <AgentInteractiveProvider lookups={lookupMaps}>
      {contextHolder}
      <div className="terminal-page usage-events-page request-events-page">
        <div className={clsx('request-collapsible-header', headerCollapsed && 'is-collapsed')}>
          <div className="request-header-content">
            <header className="terminal-page-head">
              <div>
                <h1 className="terminal-title">{tr('请求记录', 'Request Logs')}</h1>
                <p className="request-window">
                  {dayjs(resolvedWindow.displayFrom).format('MM-DD HH:mm')} —{' '}
                  {dayjs(resolvedWindow.displayTo).format('MM-DD HH:mm')}
                </p>
              </div>
              <div className="request-actions">
                <label className="req-auto-refresh-control" htmlFor="req-auto-refresh">
                  {autoRefresh && (
                    <Tooltip title={tr('每 3 秒自动同步最新请求记录', 'Polling every 3s')}>
                      <span
                        role="img"
                        aria-label={tr('自动刷新已开启', 'Auto refresh active')}
                        className="req-live-pulse-dot"
                      />
                    </Tooltip>
                  )}
                  <span className="req-auto-refresh-label">{tr('自动刷新', 'Auto refresh')}</span>
                  <Switch
                    id="req-auto-refresh"
                    size="small"
                    checked={autoRefresh}
                    onChange={setAutoRefresh}
                    aria-label={tr('自动刷新', 'Auto refresh')}
                  />
                </label>

                <Popover
                  trigger="click"
                  title={tr('记录采集状态', 'Telemetry Status')}
                  content={
                    <div className="request-ingest">
                      <FactList
                        emphasis="quiet"
                        facts={[
                          {
                            key: 'mode',
                            label: tr('采集模式', 'Collector'),
                            value: 'Pi Runtime Event Stream',
                          },
                          {
                            key: 'captured',
                            label: tr('窗口内请求', 'Captured calls'),
                            value: facets?.totals?.calls ?? listQuery.data?.total ?? 0,
                          },
                          {
                            key: 'sessions',
                            label: tr('关联会话数', 'Sessions'),
                            value: listQuery.data?.conversations?.length ?? 0,
                          },
                          {
                            key: 'channels',
                            label: tr('覆盖渠道数', 'Channels'),
                            value: facets?.channels?.length ?? 0,
                          },
                        ]}
                      />
                      <p>
                        {tr(
                          '仅收录已完成的真实模型请求（自动过滤执行中的中间态），完整保留首字延迟、TPS、缓存命中与工具链路。',
                          'Records completed model calls directly from execution events (in-flight rows excluded), preserving TTFT, TPS, cache hit rate, and tool traces.',
                        )}
                      </p>
                    </div>
                  }
                >
                  <Button type="text">
                    <Badge
                      status={listQuery.isError ? 'warning' : 'success'}
                      text={
                        listQuery.isError
                          ? tr('采集读取异常', 'Read warning')
                          : tr('记录采集正常', 'Telemetry active')
                      }
                    />
                  </Button>
                </Popover>

                {hasCustomWidths && (
                  <Button
                    size="small"
                    type="text"
                    className="req-reset-columns-btn"
                    onClick={handleResetAllColumns}
                  >
                    {tr('重置列宽', 'Reset columns')}
                  </Button>
                )}

                <Tooltip
                  title={
                    headerCollapsed
                      ? tr('展开筛选栏', 'Expand header')
                      : tr('收起顶栏扩大列表视野', 'Collapse header')
                  }
                >
                  <Button
                    type="text"
                    className="req-expand-toggle-btn"
                    icon={headerCollapsed ? <FullscreenExitOutlined /> : <FullscreenOutlined />}
                    onClick={() => setHeaderCollapsed((prev) => !prev)}
                    aria-label={tr('切换紧凑视野', 'Toggle compact view')}
                  />
                </Tooltip>
              </div>
            </header>

            <section className="request-toolbar" aria-label={tr('请求筛选栏', 'Request filters')}>
              <div className="request-filters">
                <SearchInput
                  className="request-search"
                  label={tr('搜索请求记录', 'Search request logs')}
                  placeholder={tr(
                    '搜索 ID / 模型 / 渠道 / 会话 / 提示词',
                    'Search ID / model / channel / session / prompt',
                  )}
                  value={searchText}
                  onChange={setSearchText}
                />

                <Popover
                  trigger="click"
                  placement="bottomLeft"
                  open={timePopoverOpen}
                  onOpenChange={setTimePopoverOpen}
                  content={
                    <div className="req-time-popover">
                      <div className="req-time-presets">
                        {(
                          [
                            ['15m', tr('最近 15m', 'Last 15m')],
                            ['1h', tr('最近 1h', 'Last 1h')],
                            ['6h', tr('最近 6h', 'Last 6h')],
                            ['24h', tr('最近 24h', 'Last 24h')],
                            ['7d', tr('最近 7d', 'Last 7d')],
                            ['30d', tr('最近 30d', 'Last 30d')],
                            ['90d', tr('最近 90d', 'Last 90d')],
                            ['all', tr('全部时间', 'All time')],
                          ] as const
                        ).map(([presetKey, label]) => (
                          <button
                            key={presetKey}
                            type="button"
                            className={clsx(
                              'req-time-preset-btn',
                              timePreset === presetKey && 'is-active',
                            )}
                            onClick={() => {
                              setTimePreset(presetKey);
                              setTimePopoverOpen(false);
                            }}
                          >
                            <span>{label}</span>
                          </button>
                        ))}
                      </div>
                      <div className="req-time-custom">
                        <span className="req-time-custom-label">
                          {tr('自定义时间段', 'Custom range')}
                        </span>
                        <label className="req-time-custom-field">
                          <span>{tr('起始时间', 'Start')}</span>
                          <input
                            type="datetime-local"
                            className="req-time-custom-input"
                            value={customFromInput}
                            onChange={(e) => {
                              setCustomFromInput(e.target.value);
                              setTimePreset('custom');
                            }}
                          />
                        </label>
                        <label className="req-time-custom-field">
                          <span>{tr('结束时间', 'End')}</span>
                          <input
                            type="datetime-local"
                            className="req-time-custom-input"
                            value={customToInput}
                            onChange={(e) => {
                              setCustomToInput(e.target.value);
                              setTimePreset('custom');
                            }}
                          />
                        </label>
                      </div>
                    </div>
                  }
                >
                  <Button className="req-time-button">
                    <ClockCircleOutlined />
                    <span className="req-time-button-label">{timeButtonLabel}</span>
                    <CaretDownOutlined className="req-time-button-caret" />
                  </Button>
                </Popover>

                <Segmented
                  className="req-result-segmented"
                  aria-label={tr('请求结果', 'Result')}
                  value={resultVerdict}
                  onChange={(v) => setResultVerdict(v as ResultVerdict)}
                  options={[
                    {
                      value: 'all',
                      label: <span className="req-result-option">{tr('全部', 'All')}</span>,
                    },
                    {
                      value: 'success',
                      label: (
                        <span className="req-result-option">
                          <span className="req-result-marker is-success" aria-hidden="true" />
                          {tr('成功', 'Success')}
                        </span>
                      ),
                    },
                    {
                      value: 'failed',
                      label: (
                        <span className="req-result-option">
                          <span className="req-result-marker is-failed" aria-hidden="true" />
                          {tr('失败', 'Failed')}
                        </span>
                      ),
                    },
                  ]}
                />

                <Select
                  className="req-facet-select"
                  mode="multiple"
                  allowClear
                  maxTagCount="responsive"
                  placeholder={tr('模型', 'Model')}
                  aria-label={tr('模型筛选', 'Filter by model')}
                  value={selectedModels}
                  onChange={(vals) => setSelectedModels(vals as string[])}
                  showSearch={{ optionFilterProp: 'label' }}
                  options={modelSelectOptions}
                  optionRender={(option) => {
                    const data = option.data as (typeof modelSelectOptions)[number];
                    return (
                      <div className="req-facet-option">
                        <span className="req-facet-option-mark">
                          <LobeIcon modelId={data.rawModel} name={data.rawModel} size={15} />
                        </span>
                        <span className="req-facet-option-label">{data.rawModel}</span>
                        <span className="req-facet-option-count">{data.count}</span>
                      </div>
                    );
                  }}
                />

                <Select
                  className="req-facet-select"
                  mode="multiple"
                  allowClear
                  maxTagCount="responsive"
                  placeholder={tr('渠道', 'Channel')}
                  aria-label={tr('渠道筛选', 'Filter by channel')}
                  value={selectedChannels}
                  onChange={(vals) => setSelectedChannels(vals as string[])}
                  showSearch={{ optionFilterProp: 'label' }}
                  options={channelSelectOptions}
                  optionRender={(option) => {
                    const data = option.data as (typeof channelSelectOptions)[number];
                    return (
                      <div className="req-facet-option">
                        <span className="req-facet-option-mark">
                          <LobeIcon name={data.rawName} size={15} />
                        </span>
                        <span className="req-facet-option-label">{data.display}</span>
                        <span className="req-facet-option-count">{data.count}</span>
                      </div>
                    );
                  }}
                />

                <Button
                  className="req-more-filters"
                  icon={<FilterOutlined />}
                  onClick={openFilterDrawer}
                >
                  {tr('更多筛选', 'More filters')}
                  {advancedFilterCount > 0 && (
                    <span className="req-more-filters-count">{advancedFilterCount}</span>
                  )}
                </Button>
              </div>

              <div className="request-toolbar-bottom">
                <div className="request-actions">
                  <Select
                    aria-label={tr('分组方式', 'Group by')}
                    value={grouping}
                    onChange={(v) => setGrouping(v as GroupingMode)}
                    options={[
                      { value: 'time', label: tr('按时间排列', 'Sort by time') },
                      { value: 'channel', label: tr('按渠道分组', 'Group by channel') },
                      { value: 'model', label: tr('按模型分组', 'Group by model') },
                      { value: 'session', label: tr('按会话分组', 'Group by session') },
                    ]}
                  />
                </div>
              </div>
            </section>

            {activeChips.length > 0 && (
              <div className="req-active-chips-bar" role="region" aria-label={tr('当前筛选条件', 'Active filters')}>
                <span className="req-active-chips-label">{tr('已启用筛选', 'Filters')}:</span>
                <div className="req-active-chips-list">
                  {activeChips.map((chip) => (
                    <span key={chip.id} className="req-filter-chip">
                      <span>{chip.label}</span>
                      <button
                        type="button"
                        className="req-filter-chip-remove"
                        aria-label={`${tr('移除筛选', 'Remove filter')}: ${chip.label}`}
                        onClick={chip.onRemove}
                      >
                        <CloseOutlined />
                      </button>
                    </span>
                  ))}
                </div>
                <Button
                  type="text"
                  size="small"
                  className="req-clear-all-chips"
                  onClick={handleClearAllFilters}
                >
                  {tr('清除全部', 'Clear all')}
                </Button>
              </div>
            )}
          </div>
        </div>

        {/* collapsed floating restore bar when header is collapsed */}
        {headerCollapsed && (
          <div className="request-actions" style={{ justifyContent: 'space-between' }}>
            <span className="request-window" style={{ margin: 0 }}>
              {tr('请求记录', 'Request Logs')} · {totalFiltered}{' '}
              {tr('条记录', 'records')}
            </span>
            <Button
              size="small"
              type="text"
              icon={<FullscreenExitOutlined />}
              onClick={() => setHeaderCollapsed(false)}
            >
              {tr('展开筛选栏', 'Show filters')}
            </Button>
          </div>
        )}

        {/* Main Resizable Stream Table */}
        <section
          className="request-stream"
          aria-label={tr('请求记录列表', 'Request logs stream')}
          aria-busy={listQuery.isFetching}
          style={
            {
              '--req-grid-columns': gridTemplate,
              '--req-min-width': `${gridMinWidth}px`,
            } as React.CSSProperties
          }
        >
          {selection.size > 0 && (
            <div className="request-selection-bar">
              <div className="request-selection-summary">
                <span>
                  {tr(
                    `已选择 ${selection.size} 条请求记录`,
                    `${selection.size} request${selection.size === 1 ? '' : 's'} selected`,
                  )}
                </span>
                {loadedSelectionState !== 'all' && pagedItems.length > 0 && (
                  <Button
                    size="small"
                    type="link"
                    onClick={() => handleToggleSelectAll(true)}
                  >
                    {tr('全选当前页', 'Select page')}
                  </Button>
                )}
                <Button
                  size="small"
                  type="link"
                  onClick={() => {
                    selectionAnchorRef.current = null;
                    setSelection(new Map());
                  }}
                >
                  {tr('清除选择', 'Clear')}
                </Button>
              </div>
              <Space size={8}>
                <Button
                  size="small"
                  icon={<DownloadOutlined />}
                  onClick={() => handleExportSelected('csv')}
                >
                  {tr('导出 CSV', 'Export CSV')}
                </Button>
                <Button
                  size="small"
                  type="primary"
                  icon={<DownloadOutlined />}
                  onClick={() => handleExportSelected('json')}
                >
                  {tr('导出 JSON', 'Export JSON')}
                </Button>
              </Space>
            </div>
          )}

          <div className="request-table-scroll-area">
            <div className="request-table-header">
              <label className="req-th req-select req-th-select">
                <input
                  ref={selectAllRef}
                  type="checkbox"
                  className="req-select-box"
                  checked={loadedSelectionState === 'all'}
                  aria-label={tr('全选当前页记录', 'Select all loaded rows')}
                  onChange={() => handleToggleSelectAll(loadedSelectionState !== 'all')}
                />
              </label>
              {COLUMNS.map((col) => (
                <div
                  key={col.id}
                  className={clsx(
                    'req-th',
                    `req-th-${col.id}`,
                    col.align === 'right' ? 'is-align-right' : 'is-align-left',
                  )}
                >
                  <span className="req-th-label">
                    {locale === 'en' ? col.enLabel : col.zhLabel}
                  </span>
                  <span
                    className="req-col-resizer"
                    role="separator"
                    aria-orientation="vertical"
                    aria-label={tr('拖拽调整列宽', 'Resize column')}
                    aria-valuenow={colWidths[col.id] ?? col.defaultWidth}
                    aria-valuemin={col.minWidth}
                    aria-valuemax={col.maxWidth}
                    tabIndex={0}
                    onPointerDown={(e) => handleResizeStart(col.id, e)}
                    onDoubleClick={() => handleResetColumn(col.id)}
                    onKeyDown={(e) => handleResizeKeyDown(col.id, e)}
                  />
                </div>
              ))}
              <span className="req-th req-th-chevron" />
            </div>

            <div
              ref={listHostRef}
              className="request-list-host"
              onScroll={(e) => {
                setScrolledDown(e.currentTarget.scrollTop > 180);
              }}
            >
              {pagedItems.length === 0 ? (
                <EmptyState
                  title={
                    listQuery.isLoading
                      ? tr('正在加载请求记录…', 'Loading request logs…')
                      : tr('暂无匹配的请求记录', 'No request logs found')
                  }
                  description={
                    listQuery.isLoading
                      ? undefined
                      : hasActiveFilter
                        ? tr(
                            '当前筛选条件下没有匹配记录，请尝试放宽时间范围或清除筛选项。',
                            'No requests matched the current filters. Try widening the time range or clearing filters.',
                          )
                        : tr(
                            '在智能体工作台中发起模型对话后，每一次模型请求都会实时记录在此。',
                            'Every model call made in the Agent workspace will appear here automatically.',
                          )
                  }
                />
              ) : (
                groupedSections.map((section) => (
                  <React.Fragment key={section.key}>
                    {grouping !== 'time' && (
                      <div className="request-group-title">
                        <strong>{section.title}</strong>
                        <span>
                          {tr(`${section.count} 条记录`, `${section.count} records`)}
                        </span>
                      </div>
                    )}
                    {section.rows.map((rec) => {
                      const isSelected = activeCallId === rec.id;
                      const isChecked = selection.has(rec.id);
                      const rowFail = presentTurnFailure(
                        {
                          status: rec.status,
                          errorCode: rec.error_code || rec.job_error_code,
                          errorText: rec.error_message || rec.job_error,
                          upstreamStatus: rec.upstream_status || rec.job_upstream_status,
                        },
                        locale,
                      );
                      const isCancelled =
                        rec.status === 'cancelled' ||
                        rec.error_code === 'cancelled' ||
                        Boolean(rowFail?.isStopped);
                      const isFailed = !isCancelled && rec.status === 'failed';
                      const { shortTime, fullTime } = formatTimestampPair(
                        rec.timestamp_ms,
                        rec.timestamp,
                      );

                      const channelTitle =
                        rec.channel_name ||
                        (rec.channel_id
                          ? `${tr('渠道', 'Channel')} #${rec.channel_id}`
                          : tr('默认渠道', 'Default Channel'));
                      const siteSubLabel =
                        rec.instance_name || rec.instance_id || tr('本地网关', 'Local Gateway');

                      const effortHue = effortColor(effortStep(rec.reasoning_effort));
                      const effortLabel = displayEffortName(rec.reasoning_effort);
                      const isResponsesEndpoint =
                        (rec.endpoint || '').toLowerCase() === 'responses';

                      const hasTokenMetrics = rec.tokens != null;
                      const cacheRateVal = rec.cache_hit_rate ?? 0;
                      const cacheMix = cacheScaleMix(cacheRateVal);
                      const cacheStyle = hasTokenMetrics
                        ? ({
                            '--cache-rate-from': cacheMix.from,
                            '--cache-rate-to': cacheMix.to,
                            '--cache-rate-from-share': cacheMix.fromShare,
                          } as React.CSSProperties)
                        : undefined;

                      return (
                        <div
                          key={rec.id}
                          role="button"
                          tabIndex={0}
                          className={clsx(
                            'request-row',
                            isSelected && 'is-selected',
                            isChecked && 'is-checked',
                          )}
                          onClick={() => openDetail(rec.id)}
                          onKeyDown={(e) => {
                            if (e.target !== e.currentTarget) return;
                            if (e.key === 'Enter' || e.key === ' ') {
                              e.preventDefault();
                              openDetail(rec.id);
                            }
                          }}
                          aria-label={`${rec.model} · ${rec.id}`}
                        >
                          {/* Checkbox */}
                          <label
                            className="req-select"
                            onClick={(e) => e.stopPropagation()}
                            onKeyDown={(e) => e.stopPropagation()}
                          >
                            <input
                              type="checkbox"
                              className="req-select-box"
                              checked={isChecked}
                              aria-label={`${tr('选择记录', 'Select record')} ${rec.id}`}
                              onChange={(e) => {
                                const click = e.nativeEvent as MouseEvent;
                                handleToggleRowSelect(
                                  rec,
                                  click.shiftKey === true && click.detail > 0,
                                );
                              }}
                            />
                          </label>

                          {/* Col 1: Time & Request ID */}
                          <div className="req-col req-col-time is-align-left">
                            <Tooltip title={fullTime}>
                              <time dateTime={rec.timestamp} className="req-time-text">
                                {shortTime}
                              </time>
                            </Tooltip>
                            <div className="req-time-sub" title={rec.id}>
                              <span className="req-time-sub-id">{rec.id}</span>
                              <button
                                type="button"
                                className="req-id-quick-copy"
                                title={tr('复制请求 ID', 'Copy ID')}
                                aria-label={`${tr('复制请求 ID', 'Copy ID')}: ${rec.id}`}
                                onClick={(e) => {
                                  e.stopPropagation();
                                  void navigator.clipboard.writeText(rec.id).then(() => {
                                    msgApi.success(tr('已复制请求 ID', 'Copied request ID'));
                                  });
                                }}
                                onKeyDown={(e) => e.stopPropagation()}
                              >
                                <CopyOutlined />
                              </button>
                            </div>
                          </div>

                          {/* Col 2: Result */}
                          <div className="req-col req-col-result is-align-left">
                            {isFailed && rowFail?.message ? (
                              <Tooltip
                                title={
                                  rowFail.upstreamStatus
                                    ? `${rowFail.message} (${tr('上游 HTTP 状态：', 'Upstream HTTP status: ')}${rowFail.upstreamStatus})`
                                    : rowFail.message
                                }
                              >
                                <span className="req-result-pill is-failed">
                                  <i className="req-result-bullet" />
                                  {tr('失败', 'Failed')}
                                </span>
                              </Tooltip>
                            ) : (
                              <span
                                className={clsx(
                                  'req-result-pill',
                                  isCancelled
                                    ? 'is-cancelled'
                                    : isFailed
                                      ? 'is-failed'
                                      : 'is-success',
                                )}
                              >
                                <i className="req-result-bullet" />
                                {isCancelled
                                  ? tr('已停止', 'Stopped')
                                  : isFailed
                                    ? tr('失败', 'Failed')
                                    : tr('成功', 'Success')}
                              </span>
                            )}
                          </div>

                          {/* Col 3: Channel */}
                          <div className="req-col req-col-provider is-align-left">
                            <div className="req-provider-icon-wrapper">
                              <LobeIcon
                                name={channelTitle}
                                modelId={rec.model}
                                size={18}
                              />
                            </div>
                            <div className="req-provider-content">
                              <div className="req-provider-title-row">
                                <strong className="req-provider-title" title={channelTitle}>
                                  {channelTitle}
                                </strong>
                                {rec.channel_id && (
                                  <span className="req-badge-channel">#{rec.channel_id}</span>
                                )}
                              </div>
                              <span className="req-provider-credential" title={siteSubLabel}>
                                {siteSubLabel}
                              </span>
                            </div>
                          </div>

                          {/* Col 4: Model */}
                          <div className="req-col req-col-model is-align-left">
                            <div className="req-model-primary">
                              <LobeIcon
                                modelId={rec.model}
                                name={rec.model}
                                size={16}
                                className="req-model-mark"
                              />
                              <strong className="req-model-name" title={rec.model}>
                                {rec.model || tr('未知模型', 'Unknown')}
                              </strong>
                            </div>
                          </div>

                          {/* Col 5: Mode (Reasoning effort + Responses protocol mark) */}
                          <div className="req-col req-col-mode is-align-left">
                            {effortLabel || isResponsesEndpoint ? (
                              <div className="req-mode-marks">
                                {effortLabel && (
                                  <Tooltip
                                    title={`${tr('思考强度', 'Reasoning effort')}: ${effortLabel}`}
                                  >
                                    <span
                                      className="req-effort-badge"
                                      style={
                                        effortHue
                                          ? ({ '--effort-hue': effortHue } as React.CSSProperties)
                                          : undefined
                                      }
                                    >
                                      {effortLabel}
                                    </span>
                                  </Tooltip>
                                )}
                                {isResponsesEndpoint && (
                                  <Tooltip title="OpenAI Responses API (/v1/responses)">
                                    <span className="req-endpoint-badge">Resp</span>
                                  </Tooltip>
                                )}
                              </div>
                            ) : (
                              <span className="req-mode-none">—</span>
                            )}
                          </div>

                          {/* Col 6: TPS */}
                          <div className="req-col req-col-tps is-align-right">
                            {rec.tps > 0 ? (
                              <Tooltip
                                title={tr(
                                  `输出速率 ${rec.tps.toFixed(2)} tokens/s`,
                                  `Output rate ${rec.tps.toFixed(2)} tokens/s`,
                                )}
                              >
                                <span className="req-tps-val">{rec.tps.toFixed(2)} t/s</span>
                              </Tooltip>
                            ) : (
                              <span className="req-tps-none">—</span>
                            )}
                          </div>

                          {/* Col 7: Latency & TTFT */}
                          <div className="req-col req-col-latency is-align-right">
                            <strong className="req-latency-val">
                              {formatDuration(rec.latency_ms)}
                            </strong>
                            {rec.has_ttft && rec.ttft_ms > 0 && (
                              <span className="req-ttft-val">
                                TTFT {formatDuration(rec.ttft_ms)}
                              </span>
                            )}
                          </div>

                          {/* Col 8: Tokens */}
                          <div className="req-col req-col-tokens is-align-right">
                            <div className="req-tokens-total">
                              <strong
                                title={`${(rec.tokens?.total ?? 0).toLocaleString()} tokens`}
                              >
                                {formatCompactTokens(rec.tokens?.total)}
                              </strong>
                              <small>tokens</small>
                            </div>
                            <div className="req-tokens-breakdown">
                              <span
                                title={`${tr('输入', 'Input')}: ${(rec.tokens?.input ?? 0).toLocaleString()}`}
                              >
                                ↑ {formatCompactTokens(rec.tokens?.input)}
                              </span>
                              <span
                                title={`${tr('输出', 'Output')}: ${(rec.tokens?.output ?? 0).toLocaleString()}`}
                              >
                                ↓ {formatCompactTokens(rec.tokens?.output)}
                              </span>
                              {(rec.tokens?.reasoning ?? 0) > 0 && (
                                <span
                                  className="req-tokens-reasoning"
                                  title={`${tr('推理思考', 'Reasoning')}: ${rec.tokens.reasoning.toLocaleString()}`}
                                >
                                  <BulbOutlined />
                                  {formatCompactTokens(rec.tokens.reasoning)}
                                </span>
                              )}
                            </div>
                          </div>

                          {/* Col 9: Cache Hit Rate */}
                          <div className="req-col req-col-cache is-align-right">
                            <Tooltip
                              title={
                                hasTokenMetrics
                                  ? tr(
                                      `缓存命中率 ${formatCacheRate(cacheRateVal)} · 缓存读取 ${(rec.tokens?.cache_read ?? 0).toLocaleString()} tokens`,
                                      `Cache hit ${formatCacheRate(cacheRateVal)} · Cache read ${(rec.tokens?.cache_read ?? 0).toLocaleString()} tokens`,
                                    )
                                  : tr('无缓存统计', 'No cache metrics')
                              }
                            >
                              <div className="req-cache-hit">
                                <span
                                  className={clsx(
                                    'req-cache-pill',
                                    !hasTokenMetrics && 'is-empty',
                                  )}
                                  style={cacheStyle}
                                >
                                  <i className="req-cache-bullet" />
                                  {hasTokenMetrics ? formatCacheRate(cacheRateVal) : '—'}
                                </span>
                              </div>
                            </Tooltip>
                          </div>

                          {/* Row Chevron */}
                          <RightOutlined className="request-chevron" />
                        </div>
                      );
                    })}
                  </React.Fragment>
                ))
              )}
            </div>
          </div>

          {scrolledDown && (
            <button
              type="button"
              className="req-back-to-top-btn"
              onClick={() => listHostRef.current?.scrollTo({ top: 0, behavior: 'smooth' })}
            >
              <VerticalAlignTopOutlined />
              <span>{tr('回到顶部', 'Top')}</span>
            </button>
          )}

          <footer className="request-pagination">
            <span>
              {tr(
                `第 ${safePage} / ${maxPage} 页 · 当前显示 ${pagedItems.length} 条（共匹配 ${totalFiltered} 条）`,
                `Page ${safePage} of ${maxPage} · Showing ${pagedItems.length} of ${totalFiltered}`,
              )}
            </span>
            <div className="request-actions">
              <Select
                size="small"
                aria-label={tr('每页条数', 'Rows per page')}
                value={pageSize}
                onChange={(v) => {
                  setPageSize(v);
                  setPage(1);
                }}
                options={[
                  { value: 50, label: tr('每页 50 条', '50 / page') },
                  { value: 100, label: tr('每页 100 条', '100 / page') },
                  { value: 250, label: tr('每页 250 条', '250 / page') },
                ]}
              />
              <Button
                size="small"
                icon={<LeftOutlined />}
                disabled={safePage <= 1}
                onClick={() => {
                  setPage((p) => Math.max(1, p - 1));
                  listHostRef.current?.scrollTo({ top: 0 });
                }}
                aria-label={tr('上一页', 'Previous page')}
              />
              <Button
                size="small"
                icon={<RightOutlined />}
                disabled={safePage >= maxPage}
                onClick={() => {
                  setPage((p) => Math.min(maxPage, p + 1));
                  listHostRef.current?.scrollTo({ top: 0 });
                }}
                aria-label={tr('下一页', 'Next page')}
              />
            </div>
          </footer>
        </section>

        {/* Advanced Filter Drawer (PriceMap-tailored) */}
        <AppDrawer
          title={tr('更多筛选', 'More Filters')}
          open={filterDrawerOpen}
          onClose={() => setFilterDrawerOpen(false)}
          className="request-filter-drawer"
          footer={
            <div style={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
              <Button
                onClick={() => {
                  setDraftAdvanced(EMPTY_ADVANCED_FILTERS);
                }}
              >
                {tr('清空条件', 'Clear')}
              </Button>
              <Space>
                <Button onClick={() => setFilterDrawerOpen(false)}>
                  {tr('取消', 'Cancel')}
                </Button>
                <Button
                  type="primary"
                  disabled={Boolean(draftRegexError)}
                  onClick={() => {
                    setAdvancedFilters(draftAdvanced);
                    setFilterDrawerOpen(false);
                  }}
                >
                  {tr('应用筛选', 'Apply')}
                </Button>
              </Space>
            </div>
          }
        >
          <div className="req-filter-group">
            <h4 className="req-filter-group-head">{tr('请求属性', 'Request Properties')}</h4>
            <div className="req-filter-group-body">
              <div className="req-filter-row">
                <span className="req-filter-label">{tr('思考模式', 'Reasoning')}</span>
                <div className="req-filter-control">
                  <Select
                    mode="multiple"
                    allowClear
                    placeholder={tr('选择思考强度 (Off / Low / Medium / High / xHigh / Max)', 'Select reasoning effort')}
                    value={draftAdvanced.efforts}
                    onChange={(vals) =>
                      setDraftAdvanced((prev) => ({ ...prev, efforts: vals as string[] }))
                    }
                    options={EFFORT_LEVELS.filter((lv) => lv !== 'minimal').map((lv) => ({
                      value: lv,
                      label: displayEffortName(lv),
                    }))}
                  />
                </div>
              </div>

              <div className="req-filter-row">
                <span className="req-filter-label">{tr('接口协议', 'Endpoint')}</span>
                <div className="req-filter-control">
                  <Select
                    mode="multiple"
                    allowClear
                    placeholder={tr('Chat (/v1/chat/completions) 或 Responses (/v1/responses)', 'Select API endpoint')}
                    value={draftAdvanced.endpoints}
                    onChange={(vals) =>
                      setDraftAdvanced((prev) => ({ ...prev, endpoints: vals as string[] }))
                    }
                    options={[
                      { value: 'chat', label: 'Chat (/v1/chat/completions)' },
                      { value: 'responses', label: 'Responses (/v1/responses)' },
                    ]}
                  />
                </div>
              </div>
            </div>
          </div>

          <div className="req-filter-group">
            <h4 className="req-filter-group-head">{tr('关联上下文', 'Trace & Context')}</h4>
            <div className="req-filter-group-body">
              <div className="req-filter-row">
                <span className="req-filter-label">{tr('会话 ID', 'Session ID')}</span>
                <div className="req-filter-control">
                  <Input
                    allowClear
                    placeholder={tr('按智能体会话 session_id 精确筛选', 'Exact session_id')}
                    value={draftAdvanced.sessionId}
                    onChange={(e) =>
                      setDraftAdvanced((prev) => ({ ...prev, sessionId: e.target.value }))
                    }
                  />
                </div>
              </div>

              <div className="req-filter-row">
                <span className="req-filter-label">{tr('请求 / 任务 ID', 'Request / Job ID')}</span>
                <div className="req-filter-control">
                  <Input
                    allowClear
                    placeholder={tr('输入请求 ID (如 job-xxx:1) 或任务 ID', 'Enter call ID or job ID')}
                    value={draftAdvanced.jobOrCallId}
                    onChange={(e) =>
                      setDraftAdvanced((prev) => ({ ...prev, jobOrCallId: e.target.value }))
                    }
                  />
                </div>
              </div>
            </div>
          </div>

          <div className="req-filter-group">
            <h4 className="req-filter-group-head">{tr('性能与用量范围', 'Latency & Token Bounds')}</h4>
            <div className="req-filter-group-body">
              <div className="req-filter-row">
                <span className="req-filter-label">{tr('耗时 (ms)', 'Latency (ms)')}</span>
                <div className="req-filter-control">
                  <div className="req-filter-range">
                    <InputNumber
                      min={0}
                      placeholder={tr('最小 ms', 'Min ms')}
                      value={draftAdvanced.latencyMin}
                      onChange={(v) =>
                        setDraftAdvanced((prev) => ({
                          ...prev,
                          latencyMin: typeof v === 'number' ? v : null,
                        }))
                      }
                    />
                    <span>—</span>
                    <InputNumber
                      min={0}
                      placeholder={tr('最大 ms', 'Max ms')}
                      value={draftAdvanced.latencyMax}
                      onChange={(v) =>
                        setDraftAdvanced((prev) => ({
                          ...prev,
                          latencyMax: typeof v === 'number' ? v : null,
                        }))
                      }
                    />
                  </div>
                </div>
              </div>

              <div className="req-filter-row">
                <span className="req-filter-label">{tr('总消耗 (tokens)', 'Total Tokens')}</span>
                <div className="req-filter-control">
                  <div className="req-filter-range">
                    <InputNumber
                      min={0}
                      placeholder={tr('最小 tokens', 'Min tokens')}
                      value={draftAdvanced.tokensMin}
                      onChange={(v) =>
                        setDraftAdvanced((prev) => ({
                          ...prev,
                          tokensMin: typeof v === 'number' ? v : null,
                        }))
                      }
                    />
                    <span>—</span>
                    <InputNumber
                      min={0}
                      placeholder={tr('最大 tokens', 'Max tokens')}
                      value={draftAdvanced.tokensMax}
                      onChange={(v) =>
                        setDraftAdvanced((prev) => ({
                          ...prev,
                          tokensMax: typeof v === 'number' ? v : null,
                        }))
                      }
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div className="req-filter-group">
            <h4 className="req-filter-group-head">{tr('高级正则匹配', 'Regular Expression')}</h4>
            <div className="req-filter-group-body">
              <div className="req-filter-row">
                <span className="req-filter-label">{tr('正则匹配', 'Regex')}</span>
                <div className="req-filter-control">
                  <div className="req-filter-regex">
                    <Select
                      value={draftAdvanced.regexField}
                      onChange={(v) =>
                        setDraftAdvanced((prev) => ({ ...prev, regexField: v as RegexField }))
                      }
                      options={[
                        { value: 'model', label: tr('模型名称', 'Model') },
                        { value: 'channel', label: tr('渠道名称', 'Channel') },
                        { value: 'id', label: tr('请求 / 会话 ID', 'ID') },
                        { value: 'prompt', label: tr('提示词内容', 'Prompt') },
                      ]}
                    />
                    <Input
                      allowClear
                      placeholder={tr('例如 ^deepseek-(v3|r1)', 'e.g. ^deepseek-(v3|r1)')}
                      value={draftAdvanced.regexPattern}
                      onChange={(e) =>
                        setDraftAdvanced((prev) => ({ ...prev, regexPattern: e.target.value }))
                      }
                    />
                  </div>
                  {draftRegexError && <p className="req-filter-error">{draftRegexError}</p>}
                </div>
              </div>
            </div>
          </div>
        </AppDrawer>

        {/* Row Detail Drawer (1:1 omc UsageEventDrawer layout) */}
        <AppDrawer
          width="wide"
          open={Boolean(activeCallId)}
          onClose={closeDetail}
          className="request-detail"
          title={
            <div className="req-drawer-title-wrapper">
              <span className="req-drawer-title-text">{tr('请求详情', 'Request Details')}</span>
              {filteredItems.length > 0 && activeIndex >= 0 && (
                <div className="req-drawer-nav">
                  <span className="req-drawer-nav-counter">
                    {activeIndex + 1} / {filteredItems.length}
                  </span>
                  <Button
                    size="small"
                    type="text"
                    icon={<UpOutlined />}
                    disabled={activeIndex <= 0}
                    onClick={handlePrevRecord}
                    title={`${tr('上一条记录', 'Previous record')} ([)`}
                    aria-label={tr('上一条记录', 'Previous record')}
                  />
                  <Button
                    size="small"
                    type="text"
                    icon={<DownOutlined />}
                    disabled={activeIndex >= filteredItems.length - 1}
                    onClick={handleNextRecord}
                    title={`${tr('下一条记录', 'Next record')} (])`}
                    aria-label={tr('下一条记录', 'Next record')}
                  />
                </div>
              )}
            </div>
          }
        >
          {!activeRecord ? (
            <EmptyState
              title={
                detailQuery.isLoading
                  ? tr('正在读取记录详情…', 'Loading details…')
                  : tr('未找到该请求记录', 'Record not found')
              }
            />
          ) : (
            <>
              <div className="request-detail-hero">
                <div className="request-detail-heading">
                  <div className="request-detail-model-row">
                    <LobeIcon
                      modelId={activeRecord.model}
                      name={activeRecord.model}
                      size={22}
                      className="req-model-mark"
                    />
                    <h2>{activeRecord.model || tr('未知模型', 'Unknown Model')}</h2>
                    {activeRecord.reasoning_effort && (
                      <span
                        className="req-effort-badge"
                        style={
                          effortColor(effortStep(activeRecord.reasoning_effort))
                            ? ({
                                '--effort-hue': effortColor(
                                  effortStep(activeRecord.reasoning_effort),
                                ),
                              } as React.CSSProperties)
                            : undefined
                        }
                      >
                        {displayEffortName(activeRecord.reasoning_effort)}
                      </span>
                    )}
                    {activeRecord.endpoint === 'responses' && (
                      <span className="req-endpoint-badge">Responses</span>
                    )}
                  </div>
                  {(() => {
                    const isRecCancelled =
                      activeRecord.status === 'cancelled' ||
                      activeRecord.error_code === 'cancelled';
                    const isRecFailed = !isRecCancelled && activeRecord.status === 'failed';
                    return (
                      <span
                        className={clsx(
                          'request-result',
                          isRecCancelled && 'is-cancelled',
                          isRecFailed && 'is-failed',
                        )}
                      >
                        <i />
                        {isRecCancelled
                          ? tr('已停止', 'Stopped')
                          : isRecFailed
                            ? tr('失败', 'Failed')
                            : tr('成功', 'Success')}
                      </span>
                    );
                  })()}
                </div>

                <div className="request-detail-id">
                  <span>{activeRecord.id}</span>
                  <CopyButton text={activeRecord.id} label={tr('复制 ID', 'Copy ID')} />
                  {activeRecord.session_id && (
                    <Button
                      size="small"
                      type="link"
                      icon={<ExternalLinkOutlined />}
                      onClick={() =>
                        navigate(
                          `/agent?session=${encodeURIComponent(activeRecord.session_id)}`,
                        )
                      }
                    >
                      {tr('跳转所属对话', 'Open conversation')}
                    </Button>
                  )}
                </div>

                <p className="request-window">
                  {formatTimestampPair(activeRecord.timestamp_ms, activeRecord.timestamp).fullTime}
                </p>
              </div>

              <div className="request-detail-metrics">
                <div>
                  <span>{tr('总耗时', 'Latency')}</span>
                  <strong>{formatDuration(activeRecord.latency_ms)}</strong>
                </div>
                <div>
                  <span>TTFT</span>
                  <strong>
                    {detailHasTTFT ? formatDuration(activeRecord.ttft_ms) : '—'}
                  </strong>
                </div>
                <div>
                  <span>{tr('总消耗', 'Total Tokens')}</span>
                  <strong title={`${(activeRecord.tokens?.total ?? 0).toLocaleString()} tokens`}>
                    {formatCompactTokens(activeRecord.tokens?.total)}
                  </strong>
                </div>
                <div>
                  <span>{tr('缓存命中率', 'Cache Hit')}</span>
                  <strong>{formatCacheRate(detailCacheRate)}</strong>
                </div>
              </div>

              <Tabs
                activeKey={detailTab}
                onChange={setDetailTab}
                items={[
                  {
                    key: 'overview',
                    label: tr('概览', 'Overview'),
                    children: (() => {
                      const recFail = presentTurnFailure(
                        {
                          status: activeRecord.status,
                          errorCode: activeRecord.error_code || activeRecord.job_error_code,
                          errorText: activeRecord.error_message || activeRecord.job_error,
                          upstreamStatus:
                            activeRecord.upstream_status || activeRecord.job_upstream_status,
                        },
                        locale,
                      );
                      const recErrorDisplay =
                        recFail && !recFail.isStopped
                          ? [
                              recFail.message,
                              recFail.upstreamStatus
                                ? tr(
                                    `上游 HTTP 状态：${recFail.upstreamStatus}`,
                                    `Upstream HTTP status: ${recFail.upstreamStatus}`,
                                  )
                                : '',
                            ]
                              .filter(Boolean)
                              .join('\n')
                          : '';
                      return (
                      <div>
                        {recFail && !recFail.isStopped && (
                          <div className="req-overview-error-card">
                            <div className="req-overview-error-top">
                              <span className="req-overview-error-status">
                                {recFail.code || activeRecord.stop_reason || 'error'}
                              </span>
                              <CopyButton
                                text={recErrorDisplay}
                                label={tr('复制错误', 'Copy error')}
                              />
                            </div>
                            <pre className="req-overview-error-body">{recErrorDisplay}</pre>
                          </div>
                        )}

                        <div className="request-source-chain">
                          <div>
                            <span>{tr('发起工作台', 'Caller')}</span>
                            <strong>PriceMap Agent (Pi)</strong>
                          </div>
                          <ArrowRightOutlined />
                          <div>
                            <span>{tr('接入站点', 'Gateway Site')}</span>
                            <strong>
                              {activeRecord.instance_name ||
                                activeRecord.instance_id ||
                                tr('默认站点', 'Default Site')}
                            </strong>
                          </div>
                          <ArrowRightOutlined />
                          <div>
                            <span>{tr('执行渠道', 'Channel')}</span>
                            <strong>
                              {activeRecord.channel_name
                                ? `${activeRecord.channel_name} (#${activeRecord.channel_id})`
                                : activeRecord.channel_id
                                  ? `#${activeRecord.channel_id}`
                                  : '—'}
                            </strong>
                          </div>
                        </div>

                        <section className="request-detail-section">
                          <h3>{tr('请求元数据', 'Request Metadata')}</h3>
                          <FactList
                            emphasis="quiet"
                            facts={[
                              {
                                key: 'session',
                                label: tr('会话 ID', 'Session ID'),
                                value: activeRecord.session_id || '—',
                              },
                              {
                                key: 'job',
                                label: tr('任务 ID', 'Job ID'),
                                value: activeRecord.job_id || '—',
                              },
                              {
                                key: 'turn',
                                label: tr('对话轮次 / 步序', 'Turn / Step'),
                                value: `#${activeRecord.turn_index} · Call #${activeRecord.call_index}`,
                              },
                              {
                                key: 'endpoint',
                                label: tr('接口协议', 'Endpoint'),
                                value:
                                  activeRecord.endpoint === 'responses'
                                    ? 'Responses (/v1/responses)'
                                    : 'Chat (/v1/chat/completions)',
                              },
                              {
                                key: 'effort',
                                label: tr('思考强度', 'Reasoning Effort'),
                                value: activeRecord.reasoning_effort
                                  ? displayEffortName(activeRecord.reasoning_effort)
                                  : tr('默认', 'Default'),
                              },
                              {
                                key: 'stop',
                                label: tr('结束原因', 'Stop Reason'),
                                value: activeRecord.stop_reason || 'stop',
                              },
                              {
                                key: 'tools',
                                label: tr('触发工具数', 'Tool Calls'),
                                value: activeRecord.tool_calls?.length ?? 0,
                              },
                            ]}
                          />
                        </section>

                        {activeRecord.artifacts && activeRecord.artifacts.length > 0 && (
                          <section className="request-detail-section">
                            <h3>{tr('关联产出物', 'Generated Artifacts')}</h3>
                            <AgentArtifactsSection
                              artifacts={activeRecord.artifacts}
                              lookups={lookupMaps}
                              siteName={activeRecord.instance_name}
                            />
                          </section>
                        )}
                      </div>
                      );
                    })(),
                  },
                  {
                    key: 'performance',
                    label: tr('性能与用量', 'Performance & Tokens'),
                    children: (
                      <div>
                        <div className="req-waterfall-box">
                          <div className="req-waterfall-header">
                            <h4>{tr('耗时瀑布流', 'Latency Waterfall')}</h4>
                            <span className="req-waterfall-total">
                              {formatDuration(activeRecord.latency_ms)}
                              {activeRecord.tps > 0 ? ` · ${activeRecord.tps.toFixed(2)} t/s` : ''}
                            </span>
                          </div>
                          <div className="req-waterfall-track">
                            {ttftPct > 0 && (
                              <div
                                className="req-waterfall-seg-ttft"
                                style={{ width: `${ttftPct}%` }}
                              />
                            )}
                            {streamPct > 0 && (
                              <div
                                className="req-waterfall-seg-stream"
                                style={{ width: `${streamPct}%` }}
                              />
                            )}
                          </div>
                          <div className="req-waterfall-legend">
                            <span className="req-waterfall-legend-item">
                              <span className="req-waterfall-pip req-waterfall-pip-ttft" />
                              <span>{tr('首字延迟 (TTFT)', 'Time to First Token')}</span>
                              <strong>
                                {detailHasTTFT ? formatDuration(activeRecord.ttft_ms) : '—'}
                              </strong>
                            </span>
                            <span className="req-waterfall-legend-item">
                              <span className="req-waterfall-pip req-waterfall-pip-stream" />
                              <span>{tr('流式生成耗时', 'Streaming')}</span>
                              <strong>{formatDuration(detailStreamMs)}</strong>
                            </span>
                          </div>
                        </div>

                        <section className="request-detail-section">
                          <h3>{tr('Token 用量明细', 'Token Breakdown')}</h3>
                          <div className="req-token-cards-grid">
                            <div className="req-token-card">
                              <span>{tr('输入 (Input)', 'Input')}</span>
                              <strong>{(activeRecord.tokens?.input ?? 0).toLocaleString()}</strong>
                            </div>
                            <div className="req-token-card">
                              <span>{tr('输出 (Output)', 'Output')}</span>
                              <strong>{(activeRecord.tokens?.output ?? 0).toLocaleString()}</strong>
                            </div>
                            <div className="req-token-card">
                              <span>{tr('缓存读取', 'Cache Read')}</span>
                              <strong>
                                {(activeRecord.tokens?.cache_read ?? 0).toLocaleString()}
                              </strong>
                            </div>
                            <div className="req-token-card">
                              <span>{tr('缓存写入', 'Cache Write')}</span>
                              <strong>
                                {(activeRecord.tokens?.cache_write ?? 0).toLocaleString()}
                              </strong>
                            </div>
                            <div className="req-token-card">
                              <span>{tr('推理思考', 'Reasoning')}</span>
                              <strong>
                                {(activeRecord.tokens?.reasoning ?? 0).toLocaleString()}
                              </strong>
                            </div>
                            <div className="req-token-card">
                              <span>{tr('总计 (Total)', 'Total')}</span>
                              <strong>{(activeRecord.tokens?.total ?? 0).toLocaleString()}</strong>
                            </div>
                          </div>
                        </section>
                      </div>
                    ),
                  },
                  {
                    key: 'conversation',
                    label: tr(
                      `对话与工具 (${activeRecord.tool_calls?.length ?? 0})`,
                      `Messages & Tools (${activeRecord.tool_calls?.length ?? 0})`,
                    ),
                    children: (
                      <div>
                        <section className="request-detail-section">
                          <h3 style={{ marginBottom: 8 }}>{tr('用户提示词', 'User Prompt')}</h3>
                          {activeRecord.user_prompt ? (
                            <MarkdownContentViewer
                              content={activeRecord.user_prompt}
                              defaultMode="rendered"
                              maxHeight={320}
                            />
                          ) : (
                            <span style={{ color: 'var(--muted)', fontSize: 'var(--text-xs)' }}>
                              —
                            </span>
                          )}
                        </section>

                        {activeRecord.thinking_text && (
                          <section className="request-detail-section">
                            <h3 style={{ marginBottom: 8 }}>{tr('思考过程', 'Reasoning Trace')}</h3>
                            <MarkdownContentViewer
                              content={activeRecord.thinking_text}
                              defaultMode="rendered"
                              maxHeight={320}
                            />
                          </section>
                        )}

                        <section className="request-detail-section">
                          <h3 style={{ marginBottom: 8 }}>{tr('模型回复', 'Assistant Response')}</h3>
                          {activeRecord.assistant_text ? (
                            <MarkdownContentViewer
                              content={humanizeAssistantMarkdown(activeRecord.assistant_text, {
                                hasChangeCard: Boolean(
                                  activeRecord.artifacts?.some((a) => a.kind === 'change'),
                                ),
                                locale,
                              })}
                              defaultMode="rendered"
                              maxHeight={420}
                            />
                          ) : (
                            <span style={{ color: 'var(--muted)', fontSize: 'var(--text-xs)' }}>
                              {activeRecord.tool_calls?.length
                                ? tr(
                                    '（本轮推理直接发起工具调用，详见下方工具步骤）',
                                    '(This call invoked tools directly — see tool steps below)',
                                  )
                                : '—'}
                            </span>
                          )}
                        </section>

                        <section className="request-detail-section">
                          <h3>
                            {tr(
                              `工具调用明细 (${activeRecord.tool_calls?.length ?? 0})`,
                              `Tool Calls (${activeRecord.tool_calls?.length ?? 0})`,
                            )}
                          </h3>
                          {!activeRecord.tool_calls || activeRecord.tool_calls.length === 0 ? (
                            <span style={{ color: 'var(--muted)', fontSize: 'var(--text-xs)' }}>
                              {tr('本轮请求未调用工具。', 'No tools called in this request.')}
                            </span>
                          ) : (
                            <div className="req-tool-list">
                              {activeRecord.tool_calls.map((tc) => {
                                const pres = presentToolStep(tc, lookupMaps, locale);
                                return (
                                  <div key={tc.id} className="req-tool-item">
                                    <div className="req-tool-head">
                                      <ToolOutlined />
                                      <span>{pres.title}</span>
                                      {pres.badge && (
                                        <span className="req-endpoint-badge">{pres.badge}</span>
                                      )}
                                      {pres.resultBadge && (
                                        <span className="req-endpoint-badge">
                                          {pres.resultBadge}
                                        </span>
                                      )}
                                      <span className="req-tool-meta">
                                        {formatDuration(tc.duration_ms)}
                                      </span>
                                    </div>
                                    <div className="req-tool-lines">
                                      {pres.summaryLines.map((line, idx) => (
                                        <div key={idx}>
                                          <span style={{ color: 'var(--muted)' }}>
                                            {line.label}
                                            {tr('：', ': ')}
                                          </span>
                                          <span>{line.value}</span>
                                        </div>
                                      ))}
                                      {pres.errorText &&
                                        !pres.summaryLines.some(
                                          (l) => l.value === pres.errorText,
                                        ) && (
                                          <div style={{ color: 'var(--danger)' }}>
                                            {pres.errorText}
                                          </div>
                                        )}
                                    </div>
                                  </div>
                                );
                              })}
                            </div>
                          )}
                        </section>
                      </div>
                    ),
                  },
                ]}
              />
            </>
          )}
        </AppDrawer>
      </div>
    </AgentInteractiveProvider>
  );
}
