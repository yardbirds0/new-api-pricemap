import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  CaretRightOutlined,
  CheckCircleFilled,
  CloseCircleFilled,
  ExclamationCircleFilled,
  HistoryOutlined,
  KeyOutlined,
  LoadingOutlined,
  SearchOutlined,
  SendOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { Alert, App, Button, Input, Modal, Popover, Space, Tag, Tooltip } from 'antd';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  AppstoreOutlined,
  ArrowUpOutlined,
  BarChartOutlined,
  CloseOutlined,
  DatabaseOutlined,
  MessageOutlined,
  PlusOutlined,
  SwapOutlined,
  ToolOutlined,
} from '../../components/icons';
import { api } from '../../services/api';
import { useOnboardingDemoMode } from '../../services/onboardingDemoData';
import type {
  AgentArtifact,
  AgentConfigData,
  AgentSessionDetail,
  AgentTokenUsage,
  ChannelData,
  InstanceData,
  ModelData,
  OfferingData,
  PriceData,
  Resource,
  SourceData,
} from '../../types/api';
import { openGlobalSiteSettings } from '../../components/common';
import { AppDrawer } from '../../components/common/AppDrawer';
import { BrandArtwork } from '../../components/common/BrandArtwork';
import { LobeIcon } from '../../components/LobeIcon';
import {
  DEFAULT_INFERENCE_ENDPOINT,
  EndpointPicker,
  parseInferenceEndpoint,
  type InferenceEndpoint,
} from '../../components/workspace/EndpointPicker';
import { ReasoningEffortPicker } from '../../components/workspace/ReasoningEffortPicker';
import { SiteModelChip, type SiteModelOption } from '../../components/workspace/SiteModelChip';
import { useI18n, type Locale } from '../../i18n';
import { agentEvent, emptyTranscript } from '../../services/jobProgress';
import {
  buildAgentLookupMaps,
  humanizeAssistantMarkdown,
  presentToolStep,
  presentTurnFailure,
} from '../../utils/agentPresentation';
import { AgentArtifactsSection } from './AgentArtifactCard';
import {
  AgentInteractiveProvider,
  AgentMarkdownTable,
  renderRichInlineMarkdown,
} from './AgentEntityLinks';
import workspace from '../../components/workspace/Workspace.module.css';
import styles from './AgentPage.module.css';

interface ToolCallStep {
  id: string;
  capability: string;
  action?: string;
  display_title?: string;
  title: string;
  argsSummary: string;
  resultSummary?: string;
  resultTotal?: number;
  resultReturned?: number;
  resultSamples?: string[];
  requestPayload?: Record<string, unknown>;
  responsePayload?: unknown;
  status: 'running' | 'succeeded' | 'failed' | 'cancelled';
  durationMs?: number;
  errorMessage?: string;
}

interface TurnStat {
  label: string;
  value: string;
  delta?: string;
  tone?: 'success' | 'warning' | 'danger';
}

interface TurnLink {
  label: string;
  route: string;
}

interface ConversationTurn {
  id: string;
  jobId?: string;
  userText: string;
  createdAt: string;
  modelName: string;
  channelName?: string;
  status: 'running' | 'done' | 'stopped' | 'failed';
  errorCode?: string;
  errorText?: string;
  upstreamStatus?: number;
  calls: ToolCallStep[];
  answerMarkdown: string;
  callCount?: number;
  latencyMs?: number;
  tokens?: AgentTokenUsage;
  artifacts?: AgentArtifact[];
  stats?: TurnStat[];
  links?: TurnLink[];
  followUps?: string[];
}

interface InternalCapability {
  name: string;
  command: string;
  title: string;
  group: string;
  permission: string;
  description: string;
  promptTemplate: string;
}

interface SyncedModelOption {
  key: string;
  modelName: string;
  channelId: string;
  channelName: string;
  instanceId: string;
  sourceType: 'newapi' | 'config';
  configId?: string;
}

interface StarterExample {
  id: string;
  icon: React.ReactNode;
  label: string;
  prompt: string;
}

interface PendingAttachment {
  id: string;
  name: string;
  kind: 'file' | 'image';
  previewUrl?: string;
  textContent?: string;
}

interface TriggerSuggestion {
  id: string;
  kind: 'command' | 'mention';
  label: string;
  insertText: string;
  description: string;
  icon?: React.ReactNode;
  commandTemplate?: string;
  action?: () => void;
}

function getInternalCapabilities(isEn: boolean): InternalCapability[] {
  if (isEn) {
    return [
      {
        name: 'catalog.canonical_names',
        command: '/canonical-names',
        title: 'Standardize Outbound Model Names',
        group: 'Batch Mapping & Renaming',
        permission: 'Preview First',
        description:
          'Batch-align all channel models to official canonical model names (replacing non-standard upstream aliases) and generate an interactive mapping preview.',
        promptTemplate:
          'Rename all channel models to their official canonical names and generate a mapping preview',
      },
      {
        name: 'catalog.vendor_prefix',
        command: '/vendor-prefix',
        title: 'Add Vendor Prefix to All Models',
        group: 'Batch Mapping & Renaming',
        permission: 'Preview First',
        description:
          'Batch-prepend canonical vendor prefixes (e.g. deepseek/, openai/, anthropic/) to outbound site models and generate a mapping preview.',
        promptTemplate:
          'Prepend vendor prefixes (e.g. deepseek/, openai/) to all outbound models and generate a mapping preview',
      },
      {
        name: 'pricing.audit_anomalies',
        command: '/audit-prices',
        title: 'Audit Price Inversions & Unpriced Models',
        group: 'Pricing Audit & Writeback',
        permission: 'Read-only',
        description:
          'Compare current New API site rates strictly against first-party official vendor prices to flag inversions, abnormal markups, or unpriced models.',
        promptTemplate:
          'Audit current site rates against official vendor prices to flag inversions, abnormal ratios, or unpriced models',
      },
      {
        name: 'pricing.preview_writeback',
        command: '/preview-writeback',
        title: 'Recalculate Site Ratios & Preview Writeback',
        group: 'Pricing Audit & Writeback',
        permission: 'Preview First',
        description:
          'Compile target New API ratios strictly from first-party official vendor prices (preserving time-of-day rules) and generate a visual writeback preview card.',
        promptTemplate:
          'Recalculate site-wide model ratios from official vendor prices (preserving time-tiered rules) and generate a writeback preview',
      },
      {
        name: 'catalog.inspect_unmapped',
        command: '/check-mapping',
        title: 'Inspect Unmapped & Ambiguous Offerings',
        group: 'Batch Mapping & Renaming',
        permission: 'Read-only',
        description:
          'Scan all synced channel offerings, explain ambiguous vendor variants, and propose canonical model alignments.',
        promptTemplate: 'Check all unmapped channel models and suggest canonical alignments',
      },
      {
        name: 'catalog.auto_match',
        command: '/auto-match',
        title: 'Auto-Align Exact Channel Models',
        group: 'Batch Mapping & Renaming',
        permission: 'State Change',
        description:
          'Run the catalog matching engine (/catalog/match) to confirm unique exact-match model mappings and list remaining edge cases.',
        promptTemplate: 'Automatically match unmapped channel models and review pending items',
      },
      {
        name: 'sources.fetch_vendor',
        command: '/fetch-source',
        title: 'Refresh Vendor Official Prices',
        group: 'Official Price Discovery',
        permission: 'Data Sync',
        description:
          'Fetch and normalize latest official pricing by vendor ID (e.g. openai, anthropic, deepseek, google-gemini, alibaba-qwen).',
        promptTemplate: 'Fetch the latest official prices for OpenAI, Anthropic, Gemini, and DeepSeek',
      },
      {
        name: 'site.inspect_status',
        command: '/status',
        title: 'Inspect Workspace & Site Overview',
        group: 'Workspace Inspection',
        permission: 'Read-only',
        description:
          'Summarize connected New API sites, channel offerings, official price coverage, unmapped models, and pending writeback changes.',
        promptTemplate:
          'Inspect the current workspace status and summarize sites, channel models, official prices, and mapping progress',
      },
    ];
  }

  return [
    {
      name: 'catalog.canonical_names',
      command: '/canonical-names',
      title: '统一改为官方标准命名',
      group: '批量模型映射与改名',
      permission: '生成预览',
      description: '将所有渠道模型的出站名称统一规范为官方标准模型名（清理上游非标前缀或后缀），生成可视化映射预览卡片。',
      promptTemplate: '把所有渠道模型的出站名称统一改为官方标准命名方式，并生成映射预览。',
    },
    {
      name: 'catalog.vendor_prefix',
      command: '/vendor-prefix',
      title: '批量添加厂商命名前缀',
      group: '批量模型映射与改名',
      permission: '生成预览',
      description: '按模型所属厂商为全站出站模型统一添加前缀（如 deepseek/、openai/、anthropic/），生成映射重写预览。',
      promptTemplate: '为所有出站模型按所属厂商批量加上前缀（如 deepseek/、openai/）并生成预览。',
    },
    {
      name: 'pricing.audit_anomalies',
      command: '/audit-prices',
      title: '排查价格倒挂与异常倍率',
      group: '定价审计与倍率写回',
      permission: '只读审计',
      description: '对比站点现行倍率与原厂官方基准价，逐项指出价格倒挂、免费项漏配、跨币种偏差或未定价模型。',
      promptTemplate: '对比站点现价与原厂官方基准价，排查价格倒挂、异常倍率或未定价模型。',
    },
    {
      name: 'pricing.preview_writeback',
      command: '/preview-writeback',
      title: '批量重算倍率并生成写回预览',
      group: '定价审计与倍率写回',
      permission: '生成预览',
      description: '基于原厂官方基准价批量换算 New API 模型倍率、补全倍率与缓存倍率（提示分时计费项），生成一键确认卡片。',
      promptTemplate: '按原厂官方基准价重算全站模型倍率（保留已有分时计费）并生成写回预览。',
    },
    {
      name: 'catalog.inspect_unmapped',
      command: '/check-mapping',
      title: '诊断未映射与同名异构模型',
      group: '批量模型映射与改名',
      permission: '只读审计',
      description: '扫描所有从 New API 拉取的渠道模型，辨析同名不同版本或渠道自命名模型，给出标准模型对齐方案。',
      promptTemplate: '检查当前所有未映射或命名不规范的渠道模型并给出对齐方案',
    },
    {
      name: 'catalog.auto_match',
      command: '/auto-match',
      title: '自动对齐精确匹配模型',
      group: '批量模型映射与改名',
      permission: '内部变更',
      description: '调用目录匹配引擎（/catalog/match），自动确认唯一精确匹配的渠道模型映射并汇报待人工裁决项。',
      promptTemplate: '自动匹配未映射的渠道模型并汇报仍需确认的异构模型',
    },
    {
      name: 'sources.fetch_vendor',
      command: '/fetch-source',
      title: '抓取指定厂商最新官方价',
      group: '官方价格源联动',
      permission: '数据同步',
      description: '按厂商标识（如 openai、anthropic、deepseek、google-gemini、alibaba-qwen）抓取最新官方价目并入库。',
      promptTemplate: '抓取 OpenAI、Anthropic、Gemini 与 DeepSeek 的最新官方价格',
    },
    {
      name: 'site.inspect_status',
      command: '/status',
      title: '巡检全站映射与定价全貌',
      group: '工作台巡检',
      permission: '只读查询',
      description: '汇总当前连接的 New API 站点、渠道模型覆盖率、未映射模型数与待确认变更单。',
      promptTemplate: '巡检当前站点渠道模型、映射覆盖率与待确认的价格变更单',
    },
  ];
}

function getStarterExamples(isEn: boolean): StarterExample[] {
  if (isEn) {
    return [
      {
        id: 'canonical-names',
        icon: <SwapOutlined aria-hidden="true" />,
        label: 'Standardize all channel models to official canonical names.',
        prompt: 'Rename all channel models to their official canonical names and generate a mapping preview.',
      },
      {
        id: 'vendor-prefix',
        icon: <AppstoreOutlined aria-hidden="true" />,
        label: 'Prepend vendor prefixes (e.g. deepseek/) to all models.',
        prompt: 'Prepend vendor prefixes (e.g. deepseek/, openai/) to all outbound models and preview changes.',
      },
      {
        id: 'audit-prices',
        icon: <BarChartOutlined aria-hidden="true" />,
        label: 'Audit site rates against official vendor prices.',
        prompt: 'Audit current site rates against official vendor prices to flag inversions or unpriced models.',
      },
      {
        id: 'recalc-writeback',
        icon: <DatabaseOutlined aria-hidden="true" />,
        label: 'Recalculate site-wide model ratios from official prices.',
        prompt: 'Recalculate site-wide model ratios from official vendor prices (preserving time-tiered rules) and preview.',
      },
    ];
  }
  return [
    {
      id: 'canonical-names',
      icon: <SwapOutlined aria-hidden="true" />,
      label: '把所有渠道模型统一改为官方标准命名方式。',
      prompt: '把所有渠道模型的出站名称统一改为官方标准命名方式，并生成映射预览。',
    },
    {
      id: 'vendor-prefix',
      icon: <AppstoreOutlined aria-hidden="true" />,
      label: '为所有模型前面统一加上所属厂商前缀（如 deepseek/）。',
      prompt: '为所有出站模型按所属厂商批量加上前缀（如 deepseek/、openai/）并生成预览。',
    },
    {
      id: 'audit-prices',
      icon: <BarChartOutlined aria-hidden="true" />,
      label: '对比原厂官方价排查价格倒挂、异常倍率或未定价模型。',
      prompt: '对比站点现价与原厂官方基准价，排查价格倒挂、异常倍率或未定价模型。',
    },
    {
      id: 'recalc-writeback',
      icon: <DatabaseOutlined aria-hidden="true" />,
      label: '按原厂官方价重算全站模型倍率并生成预览。',
      prompt: '按原厂官方基准价重算全站模型倍率（保留已有分时计费）并生成写回预览。',
    },
  ];
}

function parseChannelModels(modelsField: unknown): string[] {
  if (Array.isArray(modelsField)) {
    return modelsField.map((m) => String(m).trim()).filter(Boolean);
  }
  if (typeof modelsField === 'string') {
    return modelsField
      .split(',')
      .map((m) => m.trim())
      .filter(Boolean);
  }
  return [];
}

function ArrowUpRightIcon() {
  return (
    <span role="img" aria-hidden="true" className="anticon">
      <svg viewBox="0 0 16 16" width="1em" height="1em" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
        <path d="M4.5 11.5 11.5 4.5M6 4.5h5.5V10" />
      </svg>
    </span>
  );
}

function GenerationLoader({ size }: { size?: 'mark' }) {
  return (
    <span className={workspace['generation-loader']} data-size={size} aria-hidden="true">
      {Array.from({ length: 9 }).map((_, idx) => (
        <span
          key={idx}
          className={workspace['generation-loader-cell']}
          style={{ '--loader-phase': idx } as React.CSSProperties}
        />
      ))}
    </span>
  );
}

const SESSION_STORAGE_KEY = 'pricemap_active_agent_session';
const MODEL_STORAGE_KEY = 'pricemap_selected_agent_model';
const ENDPOINT_STORAGE_KEY = 'pricemap_agent_endpoint';
const EFFORT_STORAGE_KEY = 'pricemap_agent_effort';

function mapSessionToTurns(detail: AgentSessionDetail, locale: Locale): ConversationTurn[] {
  const isEn = locale === 'en';
  return (detail.turns ?? []).map((t) => {
    const parsedFail = presentTurnFailure(
      {
        status: t.status,
        errorCode: t.error_code,
        errorText: t.error,
        upstreamStatus: t.upstream_status,
      },
      locale,
    );
    const status: ConversationTurn['status'] =
      t.status === 'running' || t.status === 'queued'
        ? 'running'
        : parsedFail?.isStopped || t.status === 'cancelled'
          ? 'stopped'
          : t.status === 'completed'
            ? 'done'
            : 'failed';
    const calls: ToolCallStep[] = (t.tool_calls ?? []).map((tc) => ({
      id: tc.id,
      capability: tc.name || 'manager',
      action: tc.action,
      display_title: tc.display_title,
      title:
        tc.display_title ||
        tc.action ||
        tc.name ||
        (isEn ? 'Internal data operation' : '内部数据操作'),
      argsSummary: tc.args_summary || '',
      resultSummary: tc.result_summary || undefined,
      resultTotal: tc.result_total,
      resultReturned: tc.result_returned,
      resultSamples: tc.result_samples,
      requestPayload: tc.params
        ? { action: tc.action, params: tc.params }
        : tc.action
          ? { action: tc.action }
          : undefined,
      responsePayload: tc.result_preview || undefined,
      status:
        tc.status === 'running'
          ? 'running'
          : tc.status === 'failed'
            ? 'failed'
            : tc.status === 'cancelled'
              ? 'cancelled'
              : 'succeeded',
      durationMs: tc.duration_ms || undefined,
      errorMessage: tc.error || undefined,
    }));
    const answerMarkdown =
      t.assistant_text ||
      (status === 'done' && (t.artifacts?.length ?? 0) === 0
        ? isEn
          ? 'Task finished without text output. Check the tool execution steps above.'
          : '任务已结束，模型未返回文本。请查看工具执行记录。'
        : '');
    return {
      id: t.job_id,
      jobId: t.job_id,
      userText: t.user_text,
      createdAt: t.created_at,
      modelName: detail.model,
      channelName: detail.channel_name,
      status,
      errorCode: parsedFail?.code || t.error_code,
      errorText: t.error,
      upstreamStatus: parsedFail?.upstreamStatus ?? t.upstream_status,
      calls,
      answerMarkdown,
      callCount: t.call_count,
      latencyMs: t.latency_ms,
      tokens: t.tokens,
      artifacts: t.artifacts,
    };
  });
}

export function AgentPage() {
  const { locale, isEn, tr } = useI18n();
  const { message } = App.useApp();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const queryClient = useQueryClient();

  const urlSessionId = searchParams.get('session') || '';

  const [activeSessionId, setActiveSessionId] = useState<string>(
    () => urlSessionId || sessionStorage.getItem(SESSION_STORAGE_KEY) || '',
  );
  const [turns, setTurns] = useState<ConversationTurn[]>([]);
  const [inputText, setInputText] = useState('');
  const [isRunning, setIsRunning] = useState(false);
  const [selectedModelKey, setSelectedModelKey] = useState<string>(
    () => sessionStorage.getItem(MODEL_STORAGE_KEY) || '',
  );
  const [endpoint, setEndpoint] = useState<InferenceEndpoint>(() =>
    parseInferenceEndpoint(localStorage.getItem(ENDPOINT_STORAGE_KEY) ?? undefined),
  );
  const [reasoningEffort, setReasoningEffort] = useState<string>(
    () => localStorage.getItem(EFFORT_STORAGE_KEY) || '',
  );
  const [attachments, setAttachments] = useState<PendingAttachment[]>([]);
  const [isDragging, setIsDragging] = useState(false);
  const [highlightedTriggerIdx, setHighlightedTriggerIdx] = useState(0);
  const [triggerDismissed, setTriggerDismissed] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [directoryOpen, setDirectoryOpen] = useState(false);
  const [directorySearch, setDirectorySearch] = useState('');
  const [expandedCapability, setExpandedCapability] = useState<string | null>(null);
  const [inferenceKeyModalOpen, setInferenceKeyModalOpen] = useState(false);
  const [inferenceKeyReason, setInferenceKeyReason] = useState<'missing' | 'invalid' | 'manual'>('missing');
  const [inferenceKeyErrorDetail, setInferenceKeyErrorDetail] = useState('');
  const [manualInferenceKey, setManualInferenceKey] = useState('');
  const [manualKeySaving, setManualKeySaving] = useState(false);
  const [autoKeyProvisioning, setAutoKeyProvisioning] = useState(false);
  const [openChains, setOpenChains] = useState<Record<string, boolean>>({});
  const [openCalls, setOpenCalls] = useState<Record<string, boolean>>({});

  const activeJobRef = useRef<string | null>(null);
  const previousJobRef = useRef<{ id: string; configId: string; sessionId: string } | null>(null);
  const pendingSendRef = useRef<{
    rawPrompt?: string;
    resumeAutoSend: boolean;
    failedTurnId?: string;
  } | null>(null);
  const sendingRef = useRef(false);
  const transcriptRef = useRef<HTMLDivElement | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const attachmentsRef = useRef<PendingAttachment[]>([]);
  attachmentsRef.current = attachments;

  useEffect(() => {
    return () => {
      for (const att of attachmentsRef.current) {
        if (att.previewUrl) URL.revokeObjectURL(att.previewUrl);
      }
    };
  }, []);

  const handleEndpointChange = useCallback((next: InferenceEndpoint) => {
    setEndpoint(next);
    if (next === DEFAULT_INFERENCE_ENDPOINT) {
      localStorage.removeItem(ENDPOINT_STORAGE_KEY);
    } else {
      localStorage.setItem(ENDPOINT_STORAGE_KEY, next);
    }
  }, []);

  const handleEffortChange = useCallback((next: string) => {
    setReasoningEffort(next);
    if (!next) {
      localStorage.removeItem(EFFORT_STORAGE_KEY);
    } else {
      localStorage.setItem(EFFORT_STORAGE_KEY, next);
    }
  }, []);

  const addFiles = useCallback(
    async (fileList: FileList | File[]) => {
      const files = Array.from(fileList);
      if (files.length === 0) return;
      const added: PendingAttachment[] = [];
      for (const file of files) {
        const isImage = file.type.startsWith('image/');
        if (isImage) {
          added.push({
            id: crypto.randomUUID(),
            name: file.name,
            kind: 'image',
            previewUrl: URL.createObjectURL(file),
          });
          continue;
        }
        if (file.size > 512 * 1024) {
          message.warning(
            tr(
              `文件 ${file.name} 超过 512KB，请精简后再附加`,
              `File ${file.name} exceeds 512KB; please trim it before attaching`,
            ),
          );
          continue;
        }
        try {
          const textContent = await file.text();
          added.push({
            id: crypto.randomUUID(),
            name: file.name,
            kind: 'file',
            textContent,
          });
        } catch {
          message.warning(tr(`无法读取文件 ${file.name}`, `Could not read file ${file.name}`));
        }
      }
      if (added.length > 0) {
        setAttachments((prev) => [...prev, ...added]);
      }
    },
    [message, tr],
  );

  const removeAttachment = useCallback((id: string) => {
    setAttachments((prev) => {
      const target = prev.find((item) => item.id === id);
      if (target?.previewUrl) URL.revokeObjectURL(target.previewUrl);
      return prev.filter((item) => item.id !== id);
    });
  }, []);

  // Sync URL ?session= parameter into activeSessionId
  useEffect(() => {
    if (urlSessionId && urlSessionId !== activeSessionId) {
      setActiveSessionId(urlSessionId);
      sessionStorage.setItem(SESSION_STORAGE_KEY, urlSessionId);
    }
  }, [urlSessionId, activeSessionId]);

  // Queries for internal state & New API synced models
  const instancesQuery = useQuery({
    queryKey: ['instances'],
    queryFn: () => api.listResources<InstanceData>('instances', { limit: 50 }),
  });

  const currentSite: Resource<InstanceData> | null = useMemo(
    () => (instancesQuery.data?.items ?? [])[0] ?? null,
    [instancesQuery.data],
  );

  const channelsQuery = useQuery({
    queryKey: ['channels', currentSite?.id],
    queryFn: () =>
      api.listAllResources<ChannelData>('channels', {
        instance_id: currentSite?.id,
      }),
  });

  const modelsQuery = useQuery({
    queryKey: ['models', 'agent-lookup'],
    queryFn: () => api.listAllResources<ModelData>('models'),
    staleTime: 30_000,
  });

  const offeringsQuery = useQuery({
    queryKey: ['offerings', 'agent-lookup', currentSite?.id],
    queryFn: () =>
      api.listAllResources<OfferingData>('offerings', {
        instance_id: currentSite?.id,
      }),
    staleTime: 30_000,
  });

  const sourcesQuery = useQuery({
    queryKey: ['sources', 'agent-lookup'],
    queryFn: () => api.listAllResources<SourceData>('sources'),
    staleTime: 60_000,
  });

  const pricesQuery = useQuery({
    queryKey: ['prices', 'agent-lookup'],
    queryFn: () => api.listAllResources<PriceData>('prices'),
    staleTime: 30_000,
  });

  const sitePricingQuery = useQuery({
    queryKey: ['site-pricing', currentSite?.id],
    queryFn: () => api.getSitePricing(currentSite!.id),
    enabled: Boolean(currentSite?.id),
    staleTime: 15_000,
  });

  const internalCapabilities = useMemo(() => getInternalCapabilities(isEn), [isEn]);
  const starterExamples = useMemo(() => getStarterExamples(isEn), [isEn]);

  const lookupMaps = useMemo(
    () =>
      buildAgentLookupMaps(
        {
          models: modelsQuery.data?.items,
          offerings: offeringsQuery.data?.items,
          prices: pricesQuery.data?.items,
          sources: sourcesQuery.data?.items,
          channels: channelsQuery.data?.items,
          instances: instancesQuery.data?.items,
        },
        locale,
      ),
    [
      modelsQuery.data?.items,
      offeringsQuery.data?.items,
      pricesQuery.data?.items,
      sourcesQuery.data?.items,
      channelsQuery.data?.items,
      instancesQuery.data?.items,
      locale,
    ],
  );

  const configsQuery = useQuery({
    queryKey: ['agent-configs'],
    queryFn: () => api.listResources<AgentConfigData>('agent-configs', { limit: 100 }),
  });

  const recordsOverviewQuery = useQuery({
    queryKey: ['agent-records', 'overview'],
    queryFn: () => api.listAgentRecords({ limit: 30 }),
  });

  const demoMode = useOnboardingDemoMode();

  const sessionQuery = useQuery({
    queryKey: ['agent-session', activeSessionId],
    queryFn: () => api.getAgentSession(activeSessionId),
    enabled: Boolean(activeSessionId) && !demoMode,
    retry: false,
  });

  // Hydrate conversation turns from persisted session when not actively streaming
  useEffect(() => {
    if (demoMode || !activeSessionId || sendingRef.current) return;
    if (sessionQuery.data && sessionQuery.data.session_id) {
      const detail = sessionQuery.data;
      setTurns(mapSessionToTurns(detail, locale));
      const anchorJob = detail.latest_completed_job_id || detail.latest_job_id;
      if (anchorJob) {
        previousJobRef.current = {
          id: anchorJob,
          configId: detail.config_id,
          sessionId: detail.session_id,
        };
      }
    } else if (sessionQuery.isError) {
      sessionStorage.removeItem(SESSION_STORAGE_KEY);
      setActiveSessionId('');
    }
  }, [activeSessionId, sessionQuery.data, sessionQuery.isError, locale]);

  // Build unified model options synced from New API channels + existing AgentConfigs
  const syncedModelOptions = useMemo<SyncedModelOption[]>(() => {
    const options: SyncedModelOption[] = [];
    const seen = new Set<string>();

    const channels = (channelsQuery.data?.items ?? []).filter((channel) => channel.data.present_remotely !== false);
    for (const ch of channels) {
      if (currentSite && ch.data.instance_id && ch.data.instance_id !== currentSite.id) continue;
      if (ch.data.status !== 1) continue;
      const channelId = String(ch.data.id ?? ch.id);
      const channelName = ch.data.name || tr(`渠道 #${channelId}`, `Channel #${channelId}`);
      const models = parseChannelModels(ch.data.models);
      for (const m of models) {
        if (!m || seen.has(`${channelId}:${m}`)) continue;
        seen.add(`${channelId}:${m}`);
        options.push({
          key: `newapi:${channelId}:${m}`,
          modelName: m,
          channelId,
          channelName,
          instanceId: ch.data.instance_id || currentSite?.id || 'default',
          sourceType: 'newapi',
        });
      }
    }

    const configs = configsQuery.data?.items ?? [];
    for (const cfg of configs) {
      const m = cfg.data.model?.trim();
      if (!m || seen.has(`${cfg.data.channel_id}:${m}`)) continue;
      const channel = channels.find((ch) => String(ch.data.id) === String(cfg.data.channel_id));
      if (!channel || channel.data.status !== 1 || !parseChannelModels(channel.data.models).includes(m)) continue;
      seen.add(`${cfg.data.channel_id}:${m}`);
      options.push({
        key: `config:${cfg.id}`,
        modelName: m,
        channelId: String(cfg.data.channel_id || '1'),
        channelName: cfg.data.name || tr('智能体配置', 'Agent Config'),
        instanceId: cfg.data.instance_id || currentSite?.id || 'default',
        sourceType: 'config',
        configId: cfg.id,
      });
    }

    return options;
  }, [channelsQuery.data, configsQuery.data, currentSite, tr]);

  // Prefer most recently updated saved configuration when choosing an initial model.
  useEffect(() => {
    if (demoMode) return;
    if (!selectedModelKey && syncedModelOptions.length > 0) {
      const sortedCfgs = [...(configsQuery.data?.items ?? [])].sort((a, b) =>
        String(b.updated_at || '').localeCompare(String(a.updated_at || '')),
      );
      const saved = sortedCfgs[0]?.data;
      const preferred = syncedModelOptions.find(
        (option) =>
          option.instanceId === saved?.instance_id &&
          option.channelId === String(saved?.channel_id) &&
          option.modelName === saved?.model,
      );
      const chosenKey = (preferred ?? syncedModelOptions[0]).key;
      setSelectedModelKey(chosenKey);
      sessionStorage.setItem(MODEL_STORAGE_KEY, chosenKey);
    } else if (
      selectedModelKey &&
      syncedModelOptions.length > 0 &&
      !syncedModelOptions.some((item) => item.key === selectedModelKey)
    ) {
      const cfgs = configsQuery.data?.items ?? [];
      const activeCfgId = previousJobRef.current?.configId;
      const activeCfg = activeCfgId ? cfgs.find((c) => c.id === activeCfgId)?.data : undefined;
      const prevChMatch = /^newapi:([^:]+):/.exec(selectedModelKey);
      const prevChannelId = prevChMatch ? prevChMatch[1] : '';
      const sortedSameChannelCfg = prevChannelId
        ? [...cfgs]
            .filter((c) => String(c.data.channel_id) === prevChannelId)
            .sort((a, b) => String(b.updated_at || '').localeCompare(String(a.updated_at || '')))[0]
            ?.data
        : undefined;
      const targetCfg = activeCfg || sortedSameChannelCfg;
      const migratedOption = targetCfg
        ? syncedModelOptions.find(
            (opt) =>
              opt.instanceId === targetCfg.instance_id &&
              opt.channelId === String(targetCfg.channel_id) &&
              opt.modelName === targetCfg.model,
          )
        : undefined;
      const fallbackKey = (migratedOption ?? syncedModelOptions[0]).key;
      setSelectedModelKey(fallbackKey);
      sessionStorage.setItem(MODEL_STORAGE_KEY, fallbackKey);
    }
  }, [demoMode, selectedModelKey, syncedModelOptions, configsQuery.data]);

  const effectiveSelectedModelKey = demoMode
    ? (syncedModelOptions[0]?.key ?? '')
    : selectedModelKey;

  const activeModelOption = useMemo<SiteModelOption | null>(
    () => syncedModelOptions.find((item) => item.key === effectiveSelectedModelKey) ?? null,
    [effectiveSelectedModelKey, syncedModelOptions],
  );

  const displayedTurns = demoMode ? [] : turns;
  const isHero = displayedTurns.length === 0 && !isRunning;

  // Detect active `/` command or `@` mention token at the end of inputText
  const activeTrigger = useMemo<{ kind: 'command' | 'mention'; query: string; tokenStart: number } | null>(() => {
    if (triggerDismissed || !inputText) return null;
    if (inputText.startsWith('/') && !/\s/.test(inputText)) {
      return { kind: 'command', query: inputText.slice(1).toLowerCase(), tokenStart: 0 };
    }
    const atMatch = /(?:^|\s)@([^\s@]*)$/.exec(inputText);
    if (atMatch) {
      const tokenStart = inputText.lastIndexOf('@');
      return { kind: 'mention', query: (atMatch[1] || '').toLowerCase(), tokenStart };
    }
    return null;
  }, [inputText, triggerDismissed]);

  const handleNewConversation = useCallback(() => {
    if (isRunning) return;
    previousJobRef.current = null;
    setActiveSessionId('');
    sessionStorage.removeItem(SESSION_STORAGE_KEY);
    const next = new URLSearchParams(searchParams);
    next.delete('session');
    setSearchParams(next, { replace: true });
    setTurns([]);
    setOpenChains({});
    setOpenCalls({});
  }, [isRunning, searchParams, setSearchParams]);

  const siteLabel = currentSite ? currentSite.data.name || currentSite.id : '';

  const openManualInferenceKeyModal = useCallback(() => {
    if (!currentSite) {
      openGlobalSiteSettings();
      return;
    }
    pendingSendRef.current = { resumeAutoSend: false };
    setInferenceKeyReason('manual');
    setInferenceKeyErrorDetail('');
    setManualInferenceKey('');
    setInferenceKeyModalOpen(true);
  }, [currentSite]);

  const triggerSuggestions = useMemo<TriggerSuggestion[]>(() => {
    if (!activeTrigger) return [];
    const { kind, query } = activeTrigger;
    if (kind === 'command') {
      const items: TriggerSuggestion[] = [];
      for (const cap of internalCapabilities) {
        const bare = cap.command.replace(/^\//, '');
        if (
          !query ||
          bare.toLowerCase().includes(query) ||
          cap.title.toLowerCase().includes(query) ||
          cap.name.toLowerCase().includes(query)
        ) {
          items.push({
            id: `cmd:${cap.command}`,
            kind: 'command',
            label: cap.command,
            insertText: cap.promptTemplate,
            description: `${cap.title} — ${cap.description}`,
            icon: <ToolOutlined />,
            commandTemplate: cap.promptTemplate,
          });
        }
      }
      if (!isHero && (!query || 'new'.includes(query))) {
        items.push({
          id: 'cmd:/new',
          kind: 'command',
          label: '/new',
          insertText: '',
          description: tr('开启新对话', 'Start a new conversation'),
          icon: <MessageOutlined />,
          action: handleNewConversation,
        });
      }
      if (!query || 'capabilities'.includes(query)) {
        items.push({
          id: 'cmd:/capabilities',
          kind: 'command',
          label: '/capabilities',
          insertText: '',
          description: tr('打开内部操控能力目录', 'Open capabilities directory'),
          icon: <ToolOutlined />,
          action: () => setDirectoryOpen(true),
        });
      }
      if (!query || 'connect'.includes(query) || 'key'.includes(query) || 'settings'.includes(query)) {
        items.push({
          id: 'cmd:/connect',
          kind: 'command',
          label: '/connect',
          insertText: '',
          description: tr('配置站点推理 Key / 连接设置', 'Configure site Inference Key / connection'),
          icon: <KeyOutlined />,
          action: openManualInferenceKeyModal,
        });
      }
      return items.slice(0, 12);
    }

    // '@' mentions: channel models, channels, and official price sources
    const mentions: TriggerSuggestion[] = [];
    const seenModels = new Set<string>();
    for (const opt of syncedModelOptions) {
      if (seenModels.has(opt.modelName)) continue;
      seenModels.add(opt.modelName);
      if (!query || opt.modelName.toLowerCase().includes(query)) {
        mentions.push({
          id: `model:${opt.modelName}`,
          kind: 'mention',
          label: opt.modelName,
          insertText: opt.modelName,
          description: tr('站点模型', 'Site model'),
        });
      }
    }
    for (const ch of (channelsQuery.data?.items ?? []).filter((item) => item.data.present_remotely !== false)) {
      const chName = ch.data.name || `#${ch.data.id ?? ch.id}`;
      if (!query || chName.toLowerCase().includes(query) || String(ch.data.id ?? ch.id).includes(query)) {
        mentions.push({
          id: `channel:${ch.id}`,
          kind: 'mention',
          label: chName,
          insertText: chName,
          description: tr(`渠道 #${ch.data.id ?? ch.id}`, `Channel #${ch.data.id ?? ch.id}`),
        });
      }
    }
    for (const src of (sourcesQuery.data?.items ?? []).slice(0, 40)) {
      const srcId = src.id;
      const srcName = src.data.name || srcId;
      if (!query || srcId.toLowerCase().includes(query) || srcName.toLowerCase().includes(query)) {
        mentions.push({
          id: `source:${srcId}`,
          kind: 'mention',
          label: srcId,
          insertText: srcId,
          description: tr(`价格源 · ${srcName}`, `Price source · ${srcName}`),
        });
      }
    }
    return mentions.slice(0, 20);
  }, [
    activeTrigger,
    internalCapabilities,
    isHero,
    tr,
    handleNewConversation,
    openManualInferenceKeyModal,
    syncedModelOptions,
    channelsQuery.data?.items,
    sourcesQuery.data?.items,
  ]);

  useEffect(() => {
    setHighlightedTriggerIdx(0);
  }, [activeTrigger?.kind, activeTrigger?.query]);

  // Filtered capabilities in the drawer
  const groupedCapabilities = useMemo(() => {
    const q = directorySearch.trim().toLowerCase();
    const filtered = !q
      ? internalCapabilities
      : internalCapabilities.filter(
          (cap) =>
            cap.title.toLowerCase().includes(q) ||
            cap.name.toLowerCase().includes(q) ||
            cap.description.toLowerCase().includes(q) ||
            cap.group.toLowerCase().includes(q),
        );
    const groups = new Map<string, InternalCapability[]>();
    for (const cap of filtered) {
      const list = groups.get(cap.group) ?? [];
      list.push(cap);
      groups.set(cap.group, list);
    }
    return Array.from(groups.entries());
  }, [directorySearch, internalCapabilities]);

  // Resolve the selected channel/model without overwriting unrelated configurations.
  const syncModelToAgentConfig = useCallback(async (option: SiteModelOption) => {
    const configs = await api.listAllResources<AgentConfigData>('agent-configs');
    const existing = configs.items.find((cfg) => cfg.data.instance_id === option.instanceId &&
      String(cfg.data.channel_id) === option.channelId && cfg.data.model === option.modelName);
    if (existing) return existing;
    const created = await api.createResource<AgentConfigData>('agent-configs', {
      name: option.channelName + ' · ' + option.modelName,
      instance_id: option.instanceId, channel_id: option.channelId, model: option.modelName,
      context_window: 128000, max_tokens: 8192,
    });
    await queryClient.invalidateQueries({ queryKey: ['agent-configs'] });
    return created;
  }, [queryClient]);

  // Auto-scroll transcript when turns update
  useEffect(() => {
    const el = transcriptRef.current;
    if (!el) return;
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' });
  }, [turns]);

  // Auto-resize textarea height
  const adjustTextareaHeight = useCallback(() => {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.min(el.scrollHeight, 180)}px`;
  }, []);

  useEffect(() => {
    adjustTextareaHeight();
  }, [inputText, adjustTextareaHeight]);

  // Helper to update a turn and its tool calls in state
  const updateTurn = useCallback(
    (turnId: string, updater: (prev: ConversationTurn) => ConversationTurn) => {
      setTurns((prev) => prev.map((t) => (t.id === turnId ? updater(t) : t)));
    },
    [],
  );

  const handleSelectSession = useCallback(
    (sessionId: string) => {
      if (isRunning) return;
      setHistoryOpen(false);
      setActiveSessionId(sessionId);
      sessionStorage.setItem(SESSION_STORAGE_KEY, sessionId);
      const next = new URLSearchParams(searchParams);
      next.set('session', sessionId);
      setSearchParams(next, { replace: true });
    },
    [isRunning, searchParams, setSearchParams],
  );

  const handleSend = useCallback(async (rawPrompt?: string, opts?: { skipInferenceKeyCheck?: boolean }) => {
    const baseText = (rawPrompt ?? inputText).trim();
    const pendingFiles = rawPrompt ? [] : attachmentsRef.current;
    if ((!baseText && pendingFiles.length === 0) || sendingRef.current) return;
    if (!activeModelOption) {
      message.error(tr('请先选择模型后再发送', 'Select a model before sending'));
      return;
    }
    const targetSite =
      (instancesQuery.data?.items ?? []).find((item) => item.id === activeModelOption.instanceId) ??
      currentSite;
    if (!opts?.skipInferenceKeyCheck && targetSite && !targetSite.data.inference_secret_ref) {
      pendingSendRef.current = { rawPrompt, resumeAutoSend: true };
      setInferenceKeyReason('missing');
      setInferenceKeyErrorDetail('');
      setManualInferenceKey('');
      setInferenceKeyModalOpen(true);
      return;
    }

    sendingRef.current = true;
    setIsRunning(true);
    if (!rawPrompt) {
      setInputText('');
      setAttachments((prev) => {
        for (const item of prev) {
          if (item.previewUrl) URL.revokeObjectURL(item.previewUrl);
        }
        return [];
      });
    }

    const attachmentBadges = pendingFiles.map((f) => `[${f.name}]`).join(' ');
    const displayUserText = [baseText, attachmentBadges].filter(Boolean).join('\n');

    const command = internalCapabilities.find((cap) => baseText === cap.command);
    let backendMessage = command?.promptTemplate ?? baseText;
    if (pendingFiles.length > 0) {
      const blocks = pendingFiles.map((f) =>
        f.textContent
          ? `<attached_file name="${f.name}">\n${f.textContent}\n</attached_file>`
          : `[Attached image: ${f.name}]`,
      );
      backendMessage = [backendMessage, ...blocks].filter(Boolean).join('\n\n');
    }

    const turnId = crypto.randomUUID();
    setTurns((prev) => [...prev, { id: turnId, userText: displayUserText, createdAt: new Date().toISOString(),
      modelName: activeModelOption.modelName, channelName: activeModelOption.channelName,
      status: 'running', calls: [], answerMarkdown: '' }]);
    setOpenChains((prev) => ({ ...prev, [turnId]: true }));
    let transcript = emptyTranscript();
    let createdJobId = '';
    let resolvedSessionId = activeSessionId;
    const priorBeforeSend = previousJobRef.current;
    try {
      const cfg = await syncModelToAgentConfig(activeModelOption);
      const previous = priorBeforeSend;
      const canContinue = Boolean(previous && previous.configId === cfg.id);
      const job = await api.createJob('agent', {
        config_id: cfg.id,
        message: backendMessage,
        idempotency_key: turnId,
        endpoint,
        ...(reasoningEffort ? { reasoning_effort: reasoningEffort } : {}),
        ...(canContinue && previous ? { previous_job_id: previous.id } : {}),
      });
      createdJobId = job.id;
      activeJobRef.current = job.id;
      resolvedSessionId = String(job.data?.input?.session_id || (canContinue && previous?.sessionId) || job.id);
      previousJobRef.current = { id: job.id, configId: cfg.id, sessionId: resolvedSessionId };
      setActiveSessionId(resolvedSessionId);
      sessionStorage.setItem(SESSION_STORAGE_KEY, resolvedSessionId);
      const nextParams = new URLSearchParams(searchParams);
      nextParams.set('session', resolvedSessionId);
      setSearchParams(nextParams, { replace: true });

      updateTurn(turnId, (prev) => ({ ...prev, jobId: job.id }));

      await api.waitForJob(job, (event) => {
        transcript = agentEvent(transcript, event);
        updateTurn(turnId, (prev) => ({
          ...prev,
          jobId: job.id,
          calls: transcript.calls,
          answerMarkdown: transcript.answer,
          callCount: transcript.callCount,
          latencyMs: transcript.latencyMs,
          tokens: transcript.tokens,
          artifacts: transcript.artifacts,
        }));
      });
      updateTurn(turnId, (prev) => ({
        ...prev,
        jobId: job.id,
        status: 'done',
        callCount: transcript.callCount,
        latencyMs: transcript.latencyMs,
        tokens: transcript.tokens,
        artifacts: transcript.artifacts,
        answerMarkdown:
          transcript.answer ||
          tr(
            '任务已结束，模型未返回文本。请查看工具执行记录。',
            'Task finished without text output. Check the tool execution steps above.',
          ),
      }));
      // Enrich turn with live artifacts/versions from backend session store
      try {
        const refreshed = await api.getAgentSession(resolvedSessionId);
        const latestTurn = refreshed.turns?.find((t) => t.job_id === job.id);
        if (latestTurn) {
          updateTurn(turnId, (prev) => ({
            ...prev,
            callCount: latestTurn.call_count,
            latencyMs: latestTurn.latency_ms,
            tokens: latestTurn.tokens,
            artifacts: latestTurn.artifacts,
          }));
        }
      } catch {
        // Ignore non-fatal enrichment failure
      }
    } catch (error) {
      const detail = transcript.error || (error instanceof Error ? error.message : String(error));
      const errObj = error as { code?: string; upstreamStatus?: number; isCancelled?: boolean } | null;
      const errCode = String(errObj?.code || '');
      const parsedFail = presentTurnFailure(
        {
          status: errObj?.isCancelled ? 'cancelled' : 'failed',
          errorCode: errCode,
          errorText: detail,
          upstreamStatus: errObj?.upstreamStatus,
        },
        locale,
      );
      const isStopped = Boolean(errObj?.isCancelled || parsedFail?.isStopped);
      const lowDetail = detail.toLowerCase();
      const isInferenceKeyAuthError =
        !isStopped &&
        (parsedFail?.code === 'inference_token_required' ||
          parsedFail?.code === 'inference_token_invalid' ||
          parsedFail?.code === 'inference_token_routing_suffix' ||
          errCode === 'inference_token_required' ||
          errCode === 'inference_token_invalid' ||
          errCode === 'inference_token_routing_suffix' ||
          lowDetail.includes('invalid token') ||
          lowDetail.includes('invalid_api_key') ||
          lowDetail.includes('incorrect api key') ||
          lowDetail.includes('inference_token_required') ||
          detail.includes('尚未配置推理 Key') ||
          detail.includes('推理 Key 无效或已过期') ||
          detail.includes('上游身份验证失败') ||
          detail.includes('无效的令牌') ||
          detail.includes('令牌已过期') ||
          detail.includes('未提供令牌'));

      if (!transcript.answer && transcript.calls.length === 0) {
        previousJobRef.current = priorBeforeSend;
      }

      updateTurn(turnId, (prev) => ({
        ...prev,
        jobId: createdJobId || prev.jobId,
        status: isStopped ? 'stopped' : 'failed',
        errorCode: isStopped ? 'cancelled' : parsedFail?.code || errCode,
        errorText: isStopped ? '' : detail,
        upstreamStatus: isStopped ? undefined : parsedFail?.upstreamStatus ?? errObj?.upstreamStatus,
        callCount: transcript.callCount,
        latencyMs: transcript.latencyMs,
        tokens: transcript.tokens,
        artifacts: transcript.artifacts,
        answerMarkdown: transcript.answer,
      }));

      if (isInferenceKeyAuthError && targetSite) {
        pendingSendRef.current = {
          rawPrompt: rawPrompt ?? baseText,
          resumeAutoSend: true,
          failedTurnId: turnId,
        };
        setInferenceKeyReason(targetSite.data.inference_secret_ref ? 'invalid' : 'missing');
        setInferenceKeyErrorDetail(parsedFail?.message || detail);
        setManualInferenceKey('');
        setInferenceKeyModalOpen(true);
      }
    } finally {
      activeJobRef.current = null;
      sendingRef.current = false;
      setIsRunning(false);
      await queryClient.invalidateQueries();
    }
  }, [
    inputText,
    activeModelOption,
    instancesQuery.data?.items,
    currentSite,
    activeSessionId,
    endpoint,
    reasoningEffort,
    searchParams,
    setSearchParams,
    syncModelToAgentConfig,
    internalCapabilities,
    updateTurn,
    queryClient,
    message,
    tr,
  ]);

  const targetInferenceSite = useMemo(
    () =>
      (instancesQuery.data?.items ?? []).find(
        (item) => item.id === activeModelOption?.instanceId,
      ) ?? currentSite,
    [instancesQuery.data?.items, activeModelOption?.instanceId, currentSite],
  );

  const handleAutoCreateInferenceKey = useCallback(async () => {
    if (!targetInferenceSite) return;
    setAutoKeyProvisioning(true);
    try {
      const res = await api.provisionInferenceToken(targetInferenceSite.id, {
        name: 'PriceMap',
        force_new: inferenceKeyReason === 'invalid',
      });
      await queryClient.invalidateQueries({ queryKey: ['instances'] });
      await instancesQuery.refetch();
      message.success(
        res.reused
          ? tr('已自动绑定站点现有的 PriceMap 推理 Key', 'Bound existing PriceMap Inference Key')
          : tr('已自动创建并绑定 PriceMap 推理 Key', 'Auto-created and bound PriceMap Inference Key'),
      );
      setInferenceKeyModalOpen(false);
      const pending = pendingSendRef.current;
      pendingSendRef.current = null;
      if (pending?.failedTurnId) {
        setTurns((prev) => prev.filter((t) => t.id !== pending.failedTurnId));
      }
      if (pending?.resumeAutoSend) {
        setTimeout(() => {
          void handleSend(pending.rawPrompt, { skipInferenceKeyCheck: true });
        }, 0);
      }
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    } finally {
      setAutoKeyProvisioning(false);
    }
  }, [targetInferenceSite, inferenceKeyReason, queryClient, instancesQuery, message, tr, handleSend]);

  const handleSaveManualInferenceKey = useCallback(async () => {
    if (!targetInferenceSite) return;
    const trimmed = manualInferenceKey.trim();
    if (!trimmed) {
      message.warning(tr('请先填入 sk-... 推理 Key', 'Please enter an sk-... Inference Key'));
      return;
    }
    const rawBody = trimmed.startsWith('sk-') ? trimmed.slice(3) : trimmed;
    if (rawBody.length < 6 || rawBody.includes('-')) {
      message.error(
        tr(
          '请填入原始 sk-... 令牌（不要附带 -渠道ID 路由后缀）',
          'Provide the original sk-... token (without a -channelId routing suffix)',
        ),
      );
      return;
    }
    const normalizedKey = trimmed.startsWith('sk-') ? trimmed : `sk-${trimmed}`;
    setManualKeySaving(true);
    try {
      const freshInst = await api.getResource<InstanceData>('instances', targetInferenceSite.id);
      await api.updateResource<InstanceData>(
        'instances',
        freshInst.id,
        {
          ...freshInst.data,
          inference_token: normalizedKey,
          inference_token_name: tr('手动配置', 'Manual'),
        },
        freshInst.version,
      );
      await queryClient.invalidateQueries({ queryKey: ['instances'] });
      await instancesQuery.refetch();
      message.success(tr('推理 Key 已加密保存', 'Inference Key encrypted and saved'));
      setManualInferenceKey('');
      setInferenceKeyModalOpen(false);
      const pending = pendingSendRef.current;
      pendingSendRef.current = null;
      if (pending?.failedTurnId) {
        setTurns((prev) => prev.filter((t) => t.id !== pending.failedTurnId));
      }
      if (pending?.resumeAutoSend) {
        setTimeout(() => {
          void handleSend(pending.rawPrompt, { skipInferenceKeyCheck: true });
        }, 0);
      }
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    } finally {
      setManualKeySaving(false);
    }
  }, [
    targetInferenceSite,
    manualInferenceKey,
    queryClient,
    instancesQuery,
    message,
    tr,
    handleSend,
  ]);

  const applyTriggerSuggestion = useCallback(
    (suggestion: TriggerSuggestion) => {
      if (suggestion.action) {
        setInputText('');
        setTriggerDismissed(false);
        suggestion.action();
        return;
      }
      if (suggestion.kind === 'command') {
        setInputText(suggestion.insertText);
        setTriggerDismissed(false);
        requestAnimationFrame(() => {
          const el = textareaRef.current;
          if (!el) return;
          el.focus();
          el.setSelectionRange(suggestion.insertText.length, suggestion.insertText.length);
        });
        return;
      }
      if (activeTrigger) {
        const prefix = inputText.slice(0, activeTrigger.tokenStart);
        const nextText = `${prefix}${suggestion.insertText} `;
        setInputText(nextText);
        setTriggerDismissed(false);
        requestAnimationFrame(() => {
          const el = textareaRef.current;
          if (!el) return;
          el.focus();
          el.setSelectionRange(nextText.length, nextText.length);
        });
      }
    },
    [activeTrigger, inputText],
  );

  const formatInlineMarkdown = (text: string): React.ReactNode =>
    renderRichInlineMarkdown(text, lookupMaps);

  // Render markdown blocks (lists, tables, code blocks, headings, dividers) cleanly inside workspace['markdown']
  const renderMarkdownBlock = (markdownText: string) => {
    const lines = markdownText.split('\n');
    const elements: React.ReactNode[] = [];
    let listItems: string[] = [];
    let tableRows: string[][] = [];
    let codeLines: string[] | null = null;

    const flushList = (keyPrefix: string) => {
      if (listItems.length === 0) return;
      elements.push(
        <ul key={`${keyPrefix}-ul`}>
          {listItems.map((item, idx) => (
            <li key={idx}>{formatInlineMarkdown(item)}</li>
          ))}
        </ul>,
      );
      listItems = [];
    };

    const parsePipeCells = (raw: string): string[] =>
      raw
        .trim()
        .replace(/^\|/, '')
        .replace(/\|$/, '')
        .split('|')
        .map((c) => c.trim());

    const isSeparatorRow = (cells: string[]): boolean =>
      cells.length > 0 && cells.every((c) => /^:?-{2,}:?$/.test(c));

    const flushTable = (keyPrefix: string) => {
      if (tableRows.length === 0) return;
      const [head, ...rest] = tableRows;
      const bodyRows = rest.filter((r) => !isSeparatorRow(r));
      elements.push(
        <AgentMarkdownTable
          key={`${keyPrefix}-tbl-wrap`}
          head={head}
          bodyRows={bodyRows}
          renderInline={formatInlineMarkdown}
        />,
      );
      tableRows = [];
    };

    lines.forEach((line, idx) => {
      const trimmed = line.trim();

      if (trimmed.startsWith('```')) {
        flushList(`code-${idx}`);
        flushTable(`code-${idx}`);
        if (codeLines === null) {
          codeLines = [];
        } else {
          elements.push(
            <pre key={`pre-${idx}`} className="mono">
              <code>{codeLines.join('\n')}</code>
            </pre>,
          );
          codeLines = null;
        }
        return;
      }

      if (codeLines !== null) {
        codeLines.push(line);
        return;
      }

      if (!trimmed) {
        flushList(`line-${idx}`);
        flushTable(`line-${idx}`);
        return;
      }

      if (trimmed.startsWith('|') && trimmed.endsWith('|') && trimmed.includes('|', 1)) {
        flushList(`tbl-${idx}`);
        tableRows.push(parsePipeCells(trimmed));
        return;
      }
      flushTable(`line-${idx}`);

      if (trimmed.startsWith('- ') || trimmed.startsWith('* ')) {
        listItems.push(trimmed.slice(2));
        return;
      }
      flushList(`line-${idx}`);

      if (/^-{3,}$/.test(trimmed)) {
        elements.push(
          <hr
            key={`hr-${idx}`}
            style={{ border: 0, borderTop: '1px solid var(--border-soft)', margin: '8px 0' }}
          />,
        );
        return;
      }

      const headingMatch = trimmed.match(/^(#{1,4})\s+(.+)$/);
      if (headingMatch) {
        elements.push(
          <p key={`h-${idx}`} style={{ fontWeight: 700, marginTop: 8, marginBottom: 4 }}>
            {formatInlineMarkdown(headingMatch[2])}
          </p>,
        );
        return;
      }

      if (trimmed.startsWith('> ')) {
        elements.push(
          <blockquote key={`bq-${idx}`}>{formatInlineMarkdown(trimmed.slice(2))}</blockquote>,
        );
      } else {
        elements.push(<p key={`p-${idx}`}>{formatInlineMarkdown(trimmed)}</p>);
      }
    });
    if (codeLines !== null && (codeLines as string[]).length > 0) {
      elements.push(
        <pre key="pre-end" className="mono">
          <code>{(codeLines as string[]).join('\n')}</code>
        </pre>,
      );
    }
    flushList('end');
    flushTable('end');
    return elements;
  };

  const hasDraft = inputText.trim().length > 0 || attachments.length > 0;
  const canSend = hasDraft && Boolean(activeModelOption) && !isRunning;

  return (
    <AgentInteractiveProvider
      lookups={lookupMaps}
      sitePricing={sitePricingQuery.data}
      siteName={siteLabel}
    >
      <div className={styles['shell']} data-testid="agent-page" data-hero={isHero ? '' : undefined}>
      {/* Floating Top Toolbar */}
      <div
        className={styles['shell-bar']}
        role="toolbar"
        aria-label={tr('智能体操作', 'Agent actions')}
      >
        {!isHero && (
          <Button
            type="text"
            icon={<MessageOutlined />}
            className={styles['shell-new']}
            data-testid="agent-new"
            aria-label={tr('新对话', 'New Chat')}
            onClick={handleNewConversation}
            disabled={isRunning}
          >
            <span>{tr('新对话', 'New Chat')}</span>
          </Button>
        )}
        {!isHero && <span className={styles['shell-bar-rule']} aria-hidden="true" />}

        {(recordsOverviewQuery.data?.conversations?.length ?? 0) > 0 && (
          <Popover
            open={historyOpen}
            onOpenChange={setHistoryOpen}
            trigger="click"
            placement="bottomRight"
            content={
              <div className={styles['history-popover']}>
                <div className={styles['history-head']}>
                  <span>
                    {tr(
                      `历史对话 (${recordsOverviewQuery.data?.conversations?.length ?? 0})`,
                      `Chat History (${recordsOverviewQuery.data?.conversations?.length ?? 0})`,
                    )}
                  </span>
                  <Button
                    type="link"
                    size="small"
                    style={{ padding: 0, height: 'auto' }}
                    onClick={() => {
                      setHistoryOpen(false);
                      navigate('/records');
                    }}
                  >
                    {tr('全部请求记录 ↗', 'All Request Logs ↗')}
                  </Button>
                </div>
                <div className={styles['history-list']}>
                  {(recordsOverviewQuery.data?.conversations ?? []).slice(0, 12).map((conv) => {
                    const isCurrent = conv.session_id === activeSessionId;
                    return (
                      <button
                        key={conv.session_id}
                        type="button"
                        className={`${styles['history-item']} ${isCurrent ? styles['history-item-active'] : ''}`}
                        onClick={() => handleSelectSession(conv.session_id)}
                      >
                        <div className={styles['history-item-title']}>{conv.title}</div>
                        <div className={styles['history-item-meta']}>
                          <span>{conv.model || tr('模型', 'Model')}</span>
                          <span>
                            ·{' '}
                            {tr(
                              `${conv.turn_count} 轮`,
                              `${conv.turn_count} ${conv.turn_count === 1 ? 'turn' : 'turns'}`,
                            )}
                          </span>
                          <span>
                            ·{' '}
                            {tr(
                              `${conv.call_count} 次请求`,
                              `${conv.call_count} ${conv.call_count === 1 ? 'request' : 'requests'}`,
                            )}
                          </span>
                          <span>· {conv.total_tokens.toLocaleString()} tok</span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>
            }
          >
            <Tooltip title={tr('历史对话与请求记录', 'Chat history & request logs')}>
              <Button
                type="text"
                icon={<HistoryOutlined />}
                aria-label={tr('历史对话', 'History')}
                disabled={isRunning}
              />
            </Tooltip>
          </Popover>
        )}

        <Tooltip title={tr('内部数据操控能力目录', 'Internal capabilities directory')}>
          <Button
            type="text"
            data-testid="agent-directory-open"
            icon={<ToolOutlined />}
            aria-label={tr('内部能力目录', 'Capabilities Directory')}
            onClick={() => setDirectoryOpen(true)}
          />
        </Tooltip>
        <Tooltip title={tr('配置站点推理 Key', 'Configure site Inference Key')}>
          <Button
            type="text"
            icon={<KeyOutlined />}
            aria-label={tr('配置站点推理 Key', 'Configure site Inference Key')}
            onClick={openManualInferenceKeyModal}
            data-tour="agent-key-btn"
          />
        </Tooltip>
      </div>

      {/* Main Conversation & Composer Area */}
      <main className={styles['shell-main']}>
        <div className={`${workspace['conversation']} ${isHero ? workspace['is-compact'] : ''}`}>
          <div className={workspace['transcript']} ref={transcriptRef}>
            {isHero ? (
              <div className={styles['hero']} data-testid="agent-empty">
                <BrandArtwork shape="wordmark" height={30} className={styles['hero-mark']} label="PriceMap" />
                <p className={styles['hero-text']}>
                  {tr(
                    '智能体可读取站点渠道、模型映射与官方价格状态，并可执行批量映射与倍率写回操作。',
                    'The agent reads site channels, model mappings, and official prices, and executes batch mapping and ratio writebacks.',
                  )}
                </p>
              </div>
            ) : (
              <div className={workspace['transcript-column']}>
                {displayedTurns.map((turn) => {
                  const isChainOpen = openChains[turn.id] ?? true;
                  const failedCalls = turn.calls.filter((c) => c.status === 'failed').length;
                  return (
                    <div key={turn.id} style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                      {/* User message */}
                      <article className={workspace['message']} data-role="user">
                        <div className={workspace['user-bubble']}>
                          <div className={workspace['user-text']}>{turn.userText}</div>
                        </div>
                      </article>

                      {/* Assistant turn */}
                      <article className={workspace['message']} data-role="assistant">
                        <div className={workspace['message-head']}>
                          <span
                            className={workspace['pip']}
                            data-tone={
                              turn.status === 'running'
                                ? 'processing'
                                : turn.status === 'failed'
                                  ? 'error'
                                  : turn.status === 'stopped'
                                    ? 'default'
                                    : 'success'
                            }
                          />
                          <LobeIcon modelId={turn.modelName} size={14} hideIfUnknown />
                          <span className={workspace['message-model']}>
                            {turn.modelName}
                            {turn.channelName ? ` · ${turn.channelName}` : ''}
                          </span>
                          <span className={workspace['status']}>
                            {turn.status === 'running'
                              ? tr('正在操控内部数据...', 'Working...')
                              : turn.status === 'stopped'
                                ? tr('已停止', 'Stopped')
                                : turn.status === 'failed'
                                  ? tr('执行异常', 'Failed')
                                  : tr('已完成', 'Completed')}
                          </span>
                        </div>

                        {/* Tool calls work chain */}
                        {turn.calls.length > 0 && (
                          <div
                            className={styles['chain']}
                            data-active={turn.status === 'running' ? '' : undefined}
                          >
                            <button
                              type="button"
                              className={styles['chain-toggle']}
                              aria-expanded={isChainOpen}
                              onClick={() =>
                                setOpenChains((prev) => ({
                                  ...prev,
                                  [turn.id]: !isChainOpen,
                                }))
                              }
                            >
                              <span className={styles['chain-icon']}>
                                {turn.status === 'running' ? (
                                  <GenerationLoader size="mark" />
                                ) : failedCalls > 0 ? (
                                  <CloseCircleFilled style={{ color: 'var(--danger)' }} />
                                ) : (
                                  <CheckCircleFilled style={{ color: 'var(--success)' }} />
                                )}
                              </span>
                              <span
                                className={
                                  turn.status === 'running' ? workspace['live-text'] : undefined
                                }
                              >
                                {turn.status === 'running'
                                  ? tr(
                                      `正在执行操作 (${turn.calls.length})`,
                                      `Running operations (${turn.calls.length})`,
                                    )
                                  : tr(
                                      `已完成 ${turn.calls.length} 步数据操作`,
                                      `Completed ${turn.calls.length} data ${turn.calls.length === 1 ? 'operation' : 'operations'}`,
                                    )}
                              </span>
                              {failedCalls > 0 && (
                                <span className={styles['chain-failed']}>
                                  {tr(`${failedCalls} 项异常`, `${failedCalls} failed`)}
                                </span>
                              )}
                              <CaretRightOutlined className={styles['chain-caret']} />
                            </button>

                            <div className={styles['fold']} data-open={isChainOpen ? '' : undefined}>
                              <div className={styles['fold-inner']}>
                                <div className={styles['chain-body']}>
                                  {turn.calls.map((call) => {
                                    const isCallOpen = Boolean(openCalls[call.id]);
                                    const pres = presentToolStep(call, lookupMaps, locale);
                                    return (
                                      <div
                                        key={call.id}
                                        className={styles['call']}
                                        data-open={isCallOpen ? '' : undefined}
                                      >
                                        <button
                                          type="button"
                                          className={styles['call-row']}
                                          aria-expanded={isCallOpen}
                                          onClick={() =>
                                            setOpenCalls((prev) => ({
                                              ...prev,
                                              [call.id]: !isCallOpen,
                                            }))
                                          }
                                        >
                                          <span
                                            className={styles['call-mark']}
                                            data-step-mark=""
                                            data-tone={
                                              call.status === 'running'
                                                ? 'processing'
                                                : call.status === 'failed'
                                                  ? 'error'
                                                  : call.status === 'cancelled'
                                                    ? 'default'
                                                    : 'success'
                                            }
                                          >
                                            {call.status === 'running' ? (
                                              <LoadingOutlined />
                                            ) : call.status === 'failed' ? (
                                              <CloseCircleFilled />
                                            ) : call.status === 'cancelled' ? (
                                              <ExclamationCircleFilled />
                                            ) : (
                                              <CheckCircleFilled />
                                            )}
                                          </span>
                                          <span className={styles['call-title']}>{pres.title}</span>
                                          {pres.badge && (
                                            <span className={styles['call-args']} title={pres.badge}>
                                              {pres.badge}
                                            </span>
                                          )}
                                          <span className={styles['call-spacer']} />
                                          {pres.resultBadge && (
                                            <span className={styles['call-status']}>
                                              {pres.resultBadge}
                                            </span>
                                          )}
                                          {call.durationMs !== undefined && (
                                            <span className={styles['call-duration']}>
                                              {call.durationMs >= 1000
                                                ? `${(call.durationMs / 1000).toFixed(2)}s`
                                                : `${call.durationMs}ms`}
                                            </span>
                                          )}
                                          <CaretRightOutlined className={styles['call-caret']} />
                                        </button>

                                        {pres.errorText && (
                                          <div className={styles['call-failure']}>
                                            <span>{pres.errorText}</span>
                                          </div>
                                        )}

                                        <div
                                          className={styles['fold']}
                                          data-open={isCallOpen ? '' : undefined}
                                        >
                                          <div className={styles['fold-inner']}>
                                            <div className={styles['call-detail']}>
                                              <div className={styles['call-summary-list']}>
                                                {pres.summaryLines.map((line, lIdx) => (
                                                  <div
                                                    key={lIdx}
                                                    className={styles['call-summary-item']}
                                                  >
                                                    <span className={styles['call-summary-label']}>
                                                      {line.label}
                                                    </span>
                                                    <span className={styles['call-summary-value']}>
                                                      {line.value}
                                                    </span>
                                                  </div>
                                                ))}
                                              </div>
                                            </div>
                                          </div>
                                        </div>
                                      </div>
                                    );
                                  })}
                                </div>
                              </div>
                            </div>
                          </div>
                        )}

                        {/* Answer content */}
                        <div className={workspace['answer']}>
                          {(() => {
                            const cleanedMarkdown = humanizeAssistantMarkdown(
                              turn.answerMarkdown,
                              {
                                hasChangeCard: Boolean(
                                  turn.artifacts?.some((a) => a.kind === 'change'),
                                ),
                                locale,
                              },
                            );
                            return cleanedMarkdown ? (
                              <div className={`${workspace['markdown']} ${styles['agent-markdown']}`}>
                                {renderMarkdownBlock(cleanedMarkdown)}
                              </div>
                            ) : null;
                          })()}

                          {/* OMC-aligned structured turn failure alert (stopped/cancelled turns show no error box) */}
                          {(() => {
                            if (turn.status !== 'failed') return null;
                            const turnFail = presentTurnFailure(
                              {
                                status: turn.status,
                                errorCode: turn.errorCode,
                                errorText: turn.errorText,
                                upstreamStatus: turn.upstreamStatus,
                              },
                              locale,
                            );
                            if (!turnFail || turnFail.isStopped) return null;
                            return (
                              <div className={styles['failure']} role="alert">
                                <span>{turnFail.message}</span>
                                {turnFail.upstreamStatus ? (
                                  <span>
                                    {tr(
                                      `上游 HTTP 状态：${turnFail.upstreamStatus}`,
                                      `Upstream HTTP status: ${turnFail.upstreamStatus}`,
                                    )}
                                  </span>
                                ) : null}
                                <code>{turnFail.code}</code>
                              </div>
                            );
                          })()}

                          {/* Structured stats panel if present */}
                          {turn.stats && turn.stats.length > 0 && (
                            <div className={`${styles['view']} ${styles['panel']}`}>
                              <div className={styles['stats']}>
                                {turn.stats.map((st, idx) => (
                                  <div key={idx} className={styles['stat']} data-tone={st.tone}>
                                    <div className={styles['stat-label']}>
                                      <span>{st.label}</span>
                                    </div>
                                    <div className={styles['stat-value']}>
                                      <span>{st.value}</span>
                                      {st.delta && (
                                        <span className={styles['stat-delta']}>{st.delta}</span>
                                      )}
                                    </div>
                                  </div>
                                ))}
                              </div>
                              {turn.links && turn.links.length > 0 && (
                                <div className={styles['links']}>
                                  {turn.links.map((lnk, idx) => (
                                    <button
                                      key={idx}
                                      type="button"
                                      className={styles['link']}
                                      onClick={() => navigate(lnk.route)}
                                    >
                                      <span>{lnk.label}</span>
                                      <ArrowUpRightIcon />
                                    </button>
                                  ))}
                                </div>
                              )}
                            </div>
                          )}

                          {/* Inline Visual Diff & One-Click Apply Cards */}
                          <AgentArtifactsSection
                            artifacts={turn.artifacts}
                            lookups={lookupMaps}
                            siteName={currentSite?.data?.name}
                          />

                          {/* Per-turn AI Call Record & Telemetry Footer */}
                          {turn.jobId && turn.status !== 'running' && (
                            <div className={styles['turn-foot']}>
                              <div className={styles['turn-foot-metrics']}>
                                {turn.callCount !== undefined && turn.callCount > 0 && (
                                  <span>
                                    {tr(
                                      `推理 ${turn.callCount} 次`,
                                      `${turn.callCount} LLM ${turn.callCount === 1 ? 'call' : 'calls'}`,
                                    )}
                                  </span>
                                )}
                                {turn.latencyMs !== undefined && turn.latencyMs > 0 && (
                                  <span>
                                    {tr('耗时', 'Latency')}{' '}
                                    {turn.latencyMs >= 1000
                                      ? `${(turn.latencyMs / 1000).toFixed(2)}s`
                                      : `${turn.latencyMs}ms`}
                                  </span>
                                )}
                                {turn.tokens && turn.tokens.total > 0 && (
                                  <span>
                                    Tokens {turn.tokens.total.toLocaleString()} ({tr('入', 'In')}{' '}
                                    {turn.tokens.input.toLocaleString()} / {tr('出', 'Out')}{' '}
                                    {turn.tokens.output.toLocaleString()}
                                    {turn.tokens.cache_read > 0
                                      ? ` / ${tr('缓存', 'Cache')} ${turn.tokens.cache_read.toLocaleString()}`
                                      : ''}
                                    )
                                  </span>
                                )}
                              </div>
                              <button
                                type="button"
                                className={styles['turn-record-link']}
                                onClick={() =>
                                  navigate(`/records?job=${encodeURIComponent(turn.jobId!)}`)
                                }
                              >
                                <HistoryOutlined />
                                <span>{tr('查看请求记录 ↗', 'View Request Logs ↗')}</span>
                              </button>
                            </div>
                          )}

                          {/* Follow-up prompt chips */}
                          {turn.followUps && turn.followUps.length > 0 && (
                            <div className={workspace['follow-ups']}>
                              {turn.followUps.map((q, idx) => (
                                <button
                                  key={idx}
                                  type="button"
                                  className={workspace['follow-up']}
                                  style={{ '--follow-up-row': idx } as React.CSSProperties}
                                  onClick={() => void handleSend(q)}
                                  disabled={isRunning}
                                >
                                  {q}
                                </button>
                              ))}
                            </div>
                          )}
                        </div>
                      </article>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        {/* Bottom Composer */}
        <div className={workspace['composer']}>
          {/* `/` command and `@` mention trigger menu */}
          {activeTrigger && (
            <div className={workspace['trigger-anchor']}>
              <div
                className={workspace['trigger-popover']}
                role="listbox"
                aria-label={
                  activeTrigger.kind === 'command'
                    ? tr('快捷命令', 'Slash commands')
                    : tr('引用名称', 'Mentions')
                }
              >
                <div className={workspace['trigger-rows']}>
                  {triggerSuggestions.length === 0 ? (
                    <span className={workspace['trigger-empty']}>
                      {tr('没有匹配项', 'No matching items')}
                    </span>
                  ) : (
                    triggerSuggestions.map((item, idx) => {
                      const highlighted = idx === highlightedTriggerIdx;
                      return (
                        <button
                          key={item.id}
                          type="button"
                          role="option"
                          aria-selected={highlighted}
                          data-highlighted={highlighted ? '' : undefined}
                          className={workspace['trigger-row']}
                          onMouseEnter={() => setHighlightedTriggerIdx(idx)}
                          onMouseDown={(e) => {
                            e.preventDefault();
                            applyTriggerSuggestion(item);
                          }}
                        >
                          {item.icon && (
                            <span className={workspace['trigger-icon']} aria-hidden="true">
                              {item.icon}
                            </span>
                          )}
                          <span className={workspace['trigger-name']}>{item.label}</span>
                          <span className={workspace['trigger-description']}>
                            {item.description}
                          </span>
                        </button>
                      );
                    })
                  )}
                </div>
              </div>
            </div>
          )}

          <input
            ref={fileInputRef}
            type="file"
            multiple
            accept="image/*,.json,.csv,.txt,.md,.yaml,.yml"
            style={{ display: 'none' }}
            onChange={(e) => {
              if (e.target.files) {
                void addFiles(e.target.files);
              }
              e.target.value = '';
            }}
          />

          <div
            className={workspace['composer-frame']}
            data-tour="agent-composer"
            onDragOver={(e) => {
              e.preventDefault();
              if (!isDragging) setIsDragging(true);
            }}
            onDragLeave={(e) => {
              if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                setIsDragging(false);
              }
            }}
            onDrop={(e) => {
              e.preventDefault();
              setIsDragging(false);
              if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
                void addFiles(e.dataTransfer.files);
              }
            }}
          >
            <div
              className={workspace['dropzone']}
              data-dragging={isDragging ? '' : undefined}
            >
              {attachments.map((att) => (
                <div
                  key={att.id}
                  className={workspace['attachment']}
                  data-kind={att.kind}
                >
                  {att.kind === 'image' && att.previewUrl ? (
                    <img src={att.previewUrl} alt={att.name} />
                  ) : (
                    <span className={workspace['attachment-name']}>{att.name}</span>
                  )}
                  <Button
                    type="text"
                    size="small"
                    className={workspace['attachment-remove']}
                    aria-label={tr(`移除 ${att.name}`, `Remove ${att.name}`)}
                    icon={<CloseOutlined />}
                    onClick={() => removeAttachment(att.id)}
                  />
                </div>
              ))}
            </div>

            <div className={workspace['composer-body']}>
              <textarea
                ref={textareaRef}
                name="input"
                rows={1}
                aria-label={tr('输入消息', 'Message')}
                className={workspace['composer-input']}
                placeholder={tr(
                  '询问或操作当前站点，/ 使用命令，@ 引用模型或渠道',
                  'Ask or operate this site, / for commands, @ to mention models or channels',
                )}
                value={inputText}
                disabled={isRunning}
                onChange={(e) => {
                  setInputText(e.target.value);
                  if (triggerDismissed) setTriggerDismissed(false);
                }}
                onKeyDown={(e) => {
                  if (activeTrigger && triggerSuggestions.length > 0) {
                    if (e.key === 'ArrowDown') {
                      e.preventDefault();
                      setHighlightedTriggerIdx((prev) => (prev + 1) % triggerSuggestions.length);
                      return;
                    }
                    if (e.key === 'ArrowUp') {
                      e.preventDefault();
                      setHighlightedTriggerIdx(
                        (prev) => (prev - 1 + triggerSuggestions.length) % triggerSuggestions.length,
                      );
                      return;
                    }
                    if (e.key === 'Enter' || e.key === 'Tab') {
                      if (e.nativeEvent.isComposing || e.keyCode === 229) return;
                      e.preventDefault();
                      const chosen = triggerSuggestions[highlightedTriggerIdx] ?? triggerSuggestions[0];
                      if (chosen) applyTriggerSuggestion(chosen);
                      return;
                    }
                    if (e.key === 'Escape') {
                      e.preventDefault();
                      setTriggerDismissed(true);
                      return;
                    }
                  }
                  if (e.key === 'Enter' && !e.shiftKey) {
                    if (e.nativeEvent.isComposing || e.keyCode === 229) return;
                    e.preventDefault();
                    void handleSend();
                  }
                }}
              />
            </div>

            <div className={workspace['composer-foot']}>
              <div className={workspace['composer-foot-start']}>
                <Tooltip title={tr('添加附件', 'Add attachment')}>
                  <Button
                    type="text"
                    shape="circle"
                    className={workspace['attach-button']}
                    aria-label={tr('添加附件', 'Add attachment')}
                    icon={<PlusOutlined />}
                    disabled={isRunning}
                    onClick={() => fileInputRef.current?.click()}
                  />
                </Tooltip>
                <EndpointPicker
                  value={endpoint}
                  isDisabled={isRunning}
                  onChange={handleEndpointChange}
                />
              </div>

              <ReasoningEffortPicker
                value={reasoningEffort}
                isDisabled={isRunning}
                onChange={handleEffortChange}
              />

              <SiteModelChip
                options={syncedModelOptions}
                selectedKey={effectiveSelectedModelKey}
                siteLabel={siteLabel}
                isLoading={channelsQuery.isLoading || instancesQuery.isLoading}
                isDisabled={isRunning}
                onSelect={(option) => {
                  setSelectedModelKey(option.key);
                  sessionStorage.setItem(MODEL_STORAGE_KEY, option.key);
                  void syncModelToAgentConfig(option).catch((error) =>
                    message.error(error.message),
                  );
                }}
                onRefresh={() => {
                  if (!currentSite) return;
                  void (async () => {
                    try {
                      await api.waitForJob(await api.syncInstance(currentSite.id));
                      await Promise.all([
                        queryClient.invalidateQueries({ queryKey: ['channels'] }),
                        queryClient.invalidateQueries({ queryKey: ['instances'] }),
                      ]);
                      message.success(tr('已同步最新站点模型', 'Synced latest site models'));
                    } catch (err) {
                      message.error(
                        err instanceof Error ? err.message : tr('同步失败', 'Sync failed'),
                      );
                    }
                  })();
                }}
                onOpenSiteConfig={openGlobalSiteSettings}
              />

              <span className={workspace['composer-controls']}>
                {isRunning ? (
                  <Tooltip title={tr('停止运行', 'Stop run')}>
                    <button
                      type="button"
                      className={workspace['send-button']}
                      data-action="stop"
                      aria-label={tr('停止运行', 'Stop run')}
                      onClick={() => {
                        if (activeJobRef.current) {
                          void api
                            .cancelJob(activeJobRef.current)
                            .catch((error) => message.error(error.message));
                        }
                      }}
                    >
                      <span className={workspace['stop-glyph']} aria-hidden="true" />
                    </button>
                  </Tooltip>
                ) : (
                  <Tooltip
                    title={
                      canSend
                        ? tr('发送消息', 'Send message')
                        : !activeModelOption
                          ? tr('请先选择模型', 'Choose a model first')
                          : tr('发送消息', 'Send message')
                    }
                  >
                    <button
                      type="button"
                      className={workspace['send-button']}
                      aria-label={tr('发送消息', 'Send message')}
                      aria-disabled={!canSend || undefined}
                      onClick={() => void handleSend()}
                    >
                      <ArrowUpOutlined aria-hidden="true" />
                    </button>
                  </Tooltip>
                )}
              </span>
            </div>
          </div>

          <div className={workspace['composer-under']}>
            <p className={workspace['composer-note']}>
              {tr(
                '消息与智能体读取的站点映射及价格数据会发送到所选模型及其上游渠道，请勿在对话中输入密钥。',
                'Messages and site mapping or pricing data read by the agent are sent to the selected model and its upstream channel. Do not enter secrets in chat.',
              )}
            </p>
          </div>
        </div>

        {/* Starter examples when conversation is empty */}
        {isHero && (
          <div
            className={styles['examples']}
            role="group"
            aria-label={tr('快捷示例问题', 'Starter examples')}
          >
            {starterExamples.map((example) => (
              <button
                key={example.id}
                type="button"
                className={workspace['example']}
                disabled={isRunning}
                onClick={() => {
                  setInputText(example.prompt);
                  setTriggerDismissed(true);
                  requestAnimationFrame(() => {
                    const el = textareaRef.current;
                    if (!el) return;
                    el.focus();
                    el.setSelectionRange(example.prompt.length, example.prompt.length);
                  });
                }}
              >
                {example.icon}
                <span>{example.label}</span>
              </button>
            ))}
          </div>
        )}
      </main>

      {/* Capability Directory Drawer */}
      <AppDrawer
        title={tr('内部数据操控能力', 'Internal Data Capabilities')}
        open={directoryOpen}
        onClose={() => setDirectoryOpen(false)}
        width="narrow"
        className={workspace['drawer']}
      >
        <div className={styles['directory-head']}>
          <Input
            prefix={<SearchOutlined />}
            placeholder={tr('搜索内部能力名称或命令...', 'Search capability name or command...')}
            value={directorySearch}
            onChange={(e) => setDirectorySearch(e.target.value)}
            allowClear
          />
          <span className={styles['count']}>
            {isEn ? (
              <>
                {internalCapabilities.length} built-in capabilities · Type <code>/</code> in the
                composer to trigger
              </>
            ) : (
              <>
                共 {internalCapabilities.length} 项内部联动能力 · 支持在输入框键入 <code>/</code>{' '}
                快速触发
              </>
            )}
          </span>
        </div>

        {groupedCapabilities.map(([groupName, caps]) => (
          <section key={groupName} className={styles['group']}>
            <h3 className={styles['group-head']}>
              <span>{groupName}</span>
              <span className={styles['count']}>{caps.length}</span>
            </h3>
            <ul className={styles['capabilities']}>
              {caps.map((cap) => {
                const expanded = expandedCapability === cap.name;
                return (
                  <li key={cap.name} className={styles['capability']}>
                    <button
                      type="button"
                      className={styles['capability-body']}
                      aria-expanded={expanded}
                      onClick={() =>
                        setExpandedCapability((prev) => (prev === cap.name ? null : cap.name))
                      }
                    >
                      <span className={styles['capability-title']}>
                        <span className={styles['capability-label']}>{cap.title}</span>
                        <span className={`${styles['capability-name']} mono`}>{cap.command}</span>
                        <Tag style={{ marginInlineStart: 'auto', marginInlineEnd: 0 }}>
                          {cap.permission}
                        </Tag>
                      </span>
                      <span
                        className={`${styles['capability-description']} ${
                          expanded ? styles['is-expanded'] : ''
                        }`}
                      >
                        {cap.description}
                      </span>
                      {expanded && (
                        <span className={styles['capability-model']}>
                          <span className={styles['capability-model-label']}>
                            {tr('内部能力标识', 'Capability ID')}
                          </span>
                          <span className="mono">{cap.name}</span>
                        </span>
                      )}
                    </button>
                    <Tooltip title={tr('立即执行此项内部操控', 'Run this capability now')}>
                      <Button
                        type="text"
                        size="small"
                        icon={<SendOutlined />}
                        aria-label={tr(`执行 ${cap.title}`, `Run ${cap.title}`)}
                        onClick={() => {
                          setDirectoryOpen(false);
                          void handleSend(cap.promptTemplate);
                        }}
                      />
                    </Tooltip>
                  </li>
                );
              })}
            </ul>
          </section>
        ))}
      </AppDrawer>

      {/* Inference Key Setup / Auto-Provision Modal */}
      <Modal
        open={inferenceKeyModalOpen}
        onCancel={() => {
          setInferenceKeyModalOpen(false);
          pendingSendRef.current = null;
        }}
        width={520}
        footer={null}
        destroyOnHidden
        title={
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
            {inferenceKeyReason === 'invalid' ? (
              <ExclamationCircleFilled style={{ color: 'var(--warning, #faad14)' }} />
            ) : (
              <KeyOutlined style={{ color: 'var(--accent)' }} />
            )}
            <span>
              {inferenceKeyReason === 'invalid'
                ? tr('站点推理 Key 已失效，请更新推理 Key', 'Inference Key Invalid or Expired')
                : inferenceKeyReason === 'manual'
                  ? tr('配置站点推理 Key', 'Configure Site Inference Key')
                  : tr('发送前请配置站点推理 Key', 'Configure Inference Key Before Sending')}
            </span>
          </span>
        }
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14, paddingTop: 6 }}>
          {inferenceKeyReason === 'invalid' ? (
            <Alert
              type="warning"
              showIcon
              message={tr(
                '当前站点的推理 Key 被远端拒绝（可能已过期或被删除）',
                'The current site Inference Key was rejected by New API (expired or revoked)',
              )}
              description={
                <div style={{ fontSize: 'var(--text-xs)', lineHeight: 1.55 }}>
                  <div>
                    {tr(
                      '智能体不会使用渠道上游 Key，而是通过站点自身的 sk-... 推理令牌访问 /v1。您可以一键自动创建新的 PriceMap 推理 Key，或手动填入有效密钥后自动重发消息。',
                      'PriceMap never uses channel upstream keys; it calls /v1 with a site sk-... Inference Key. Auto-create a fresh PriceMap Inference Key or enter one manually to resend automatically.',
                    )}
                  </div>
                  {inferenceKeyErrorDetail && (
                    <div
                      className="mono"
                      style={{
                        marginTop: 6,
                        padding: '4px 8px',
                        background: 'rgba(0,0,0,0.04)',
                        borderRadius: 4,
                        wordBreak: 'break-all',
                      }}
                    >
                      {inferenceKeyErrorDetail}
                    </div>
                  )}
                </div>
              }
            />
          ) : (
            <div style={{ fontSize: 'var(--text-sm)', color: 'var(--fg-2)', lineHeight: 1.6 }}>
              {tr(
                `当前站点「${targetInferenceSite?.data.name || siteLabel}」尚未配置推理 Key。智能体通过 New API 网关 /v1 调用所选渠道模型，使用的是站点「令牌管理」中的 sk-... 推理 Key（不会读取或混用渠道上游 Key）。`,
                `Site "${targetInferenceSite?.data.name || siteLabel}" does not have an Inference Key yet. The Agent calls models via New API /v1 using a site sk-... Inference Key from Token Management (never channel upstream keys).`,
              )}
            </div>
          )}

          {/* Option 1: Auto-create PriceMap Inference Key using Admin Authorization Key */}
          <div
            style={{
              padding: '14px 16px',
              borderRadius: 'var(--radius)',
              border: '1px solid var(--accent)',
              background: 'var(--surface)',
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <span style={{ fontWeight: 600, fontSize: 'var(--text-sm)', color: 'var(--fg-1)' }}>
                {tr('方式一：自动创建 PriceMap 推理 Key', 'Option 1: Auto-Create PriceMap Inference Key')}
              </span>
              <Tag color="blue" style={{ margin: 0 }}>
                {tr('推荐', 'Recommended')}
              </Tag>
            </div>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--fg-2)', lineHeight: 1.55 }}>
              {tr(
                '调用当前站点的管理员授权 Key，在 New API 自动创建一枚名为 PriceMap 的推理令牌（无限额度 · 永不过期），加密保存后立即继续。',
                'Uses your configured Admin Access Token to automatically create a dedicated "PriceMap" token on New API (unlimited quota, never expires), encrypts it locally, and continues immediately.',
              )}
            </div>
            <div>
              <Button
                type="primary"
                icon={<ThunderboltOutlined />}
                loading={autoKeyProvisioning}
                disabled={!targetInferenceSite?.data.admin_secret_ref || manualKeySaving}
                onClick={() => void handleAutoCreateInferenceKey()}
                data-testid="auto-create-pricemap-key-btn"
              >
                {pendingSendRef.current?.resumeAutoSend
                  ? tr('自动创建 PriceMap 推理 Key 并发送', 'Auto-Create PriceMap Key & Send')
                  : tr('自动创建 PriceMap 推理 Key', 'Auto-Create PriceMap Key')}
              </Button>
              {!targetInferenceSite?.data.admin_secret_ref && (
                <div style={{ marginTop: 6, fontSize: 'var(--text-xs)', color: 'var(--fg-3)' }}>
                  {tr(
                    '当前站点尚未配置管理员授权令牌，请先在右上角「站点设置」填写管理员令牌，或使用下方方式手动填入推理 Key。',
                    'Admin Access Token is not configured on this site. Set it in Site Settings first, or enter an Inference Key manually below.',
                  )}
                </div>
              )}
            </div>
          </div>

          {/* Option 2: Manually enter an existing sk-... Inference Key */}
          <div
            style={{
              padding: '14px 16px',
              borderRadius: 'var(--radius)',
              border: '1px solid var(--border)',
              background: 'var(--surface)',
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
            }}
          >
            <div style={{ fontWeight: 600, fontSize: 'var(--text-sm)', color: 'var(--fg-1)' }}>
              {tr('方式二：手动补充填入推理 Key', 'Option 2: Manually Enter Inference Key')}
            </div>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--fg-2)', lineHeight: 1.55 }}>
              {tr(
                '粘贴 New API「令牌管理」中已有的 sk-... 密钥（请勿带 -渠道ID 后缀，系统会自动按所选渠道路由）。',
                'Paste an existing sk-... key from New API Token Management (do not append a -channelId suffix; channel pinning is handled automatically).',
              )}
            </div>
            <Space.Compact style={{ width: '100%' }}>
              <Input.Password
                placeholder={tr('输入站点推理 Key，例如 sk-...', 'Enter site Inference Key, e.g. sk-...')}
                value={manualInferenceKey}
                onChange={(e) => setManualInferenceKey(e.target.value)}
                onPressEnter={() => void handleSaveManualInferenceKey()}
                disabled={autoKeyProvisioning}
                data-testid="manual-inference-key-input"
              />
              <Button
                type="primary"
                ghost
                loading={manualKeySaving}
                disabled={autoKeyProvisioning}
                onClick={() => void handleSaveManualInferenceKey()}
                data-testid="save-manual-inference-key-btn"
              >
                {pendingSendRef.current?.resumeAutoSend
                  ? tr('保存并发送', 'Save & Send')
                  : tr('保存推理 Key', 'Save Key')}
              </Button>
            </Space.Compact>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 'var(--text-xs)', color: 'var(--fg-3)' }}>
            <span>
              {tr('如需修改服务器地址或管理员授权令牌，请前往站点设置。', 'Need to update server URL or Admin Token?')}
            </span>
            <Button
              type="link"
              size="small"
              style={{ padding: 0 }}
              onClick={() => {
                setInferenceKeyModalOpen(false);
                pendingSendRef.current = null;
                openGlobalSiteSettings();
              }}
            >
              {tr('打开站点设置', 'Open Site Settings')}
            </Button>
          </div>
        </div>
      </Modal>
      </div>
    </AgentInteractiveProvider>
  );
}
