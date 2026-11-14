import type { AgentArtifact, AgentTokenUsage, JobData, JobEvent, Resource } from '../types/api';

function isBrowserEn(): boolean {
  try {
    return typeof window !== 'undefined' && window.localStorage?.getItem('pricemap_locale') === 'en';
  } catch {
    return false;
  }
}

export const terminalJob = (status: string) =>
  ['completed', 'failed', 'cancelled', 'interrupted'].includes(status);

interface JobReader {
  getJob(id: string): Promise<Resource<JobData>>;
  getJobEventsJson(id: string, after: number): Promise<{ items: JobEvent[] }>;
}

/** The accepted POST is only a receipt. Persisted job state decides completion. */
export async function trackJob(
  initial: Resource<JobData>, reader: JobReader,
  options: { onEvent?: (event: JobEvent) => void; signal?: AbortSignal; intervalMs?: number } = {},
): Promise<Resource<JobData>> {
  let job = initial;
  let sequence = 0;
  let failures = 0;
  const drain = async () => {
    if (!options.onEvent) return;
    for (;;) {
      const { items } = await reader.getJobEventsJson(job.id, sequence);
      for (const event of items) {
        if (event.sequence <= sequence) continue;
        options.onEvent(event);
        sequence = event.sequence;
      }
      if (items.length < 1000) return;
    }
  };
  for (;;) {
    options.signal?.throwIfAborted();
    try {
      job = await reader.getJob(initial.id);
      await drain();
      failures = 0;
    } catch (error) {
      if (++failures >= 3) {
        const msg = error instanceof Error ? error.message : String(error);
        throw new Error(
          isBrowserEn()
            ? `Unable to read job ${initial.id}; please check Call Records: ${msg}`
            : `无法读取任务 ${initial.id} 的结果，请在任务记录中继续核对：${msg}`,
        );
      }
    }
    if (failures === 0 && terminalJob(job.data.status)) {
      if (job.data.status !== 'completed') {
        const en = isBrowserEn();
        const isCancelled = job.data.status === 'cancelled' || job.data.error_code === 'cancelled';
        const fallback = en
          ? isCancelled
            ? 'Stopped'
            : job.data.status === 'interrupted'
              ? 'Interrupted by service restart'
              : 'Request failed'
          : isCancelled
            ? '任务已取消'
            : job.data.status === 'interrupted'
              ? '服务重启导致任务中断，请检查状态后重试。'
              : '请求执行失败';
        const err = new Error(isCancelled ? fallback : job.data.error || job.data.reason || fallback) as Error & {
          code?: string;
          upstreamStatus?: number;
          isCancelled?: boolean;
        };
        err.code = isCancelled
          ? 'cancelled'
          : job.data.error_code || (job.data.status === 'interrupted' ? 'interrupted' : undefined);
        err.isCancelled = isCancelled;
        const upStatus = Number(job.data.error_details?.upstream_status || 0);
        if (upStatus > 0) {
          err.upstreamStatus = upStatus;
        }
        throw err;
      }
      return job;
    }
    await new Promise((resolve) => setTimeout(resolve, options.intervalMs ?? 600));
  }
}

export interface AgentToolStep {
  id: string;
  capability: string;
  title: string;
  argsSummary: string;
  requestPayload?: Record<string, unknown>;
  responsePayload?: unknown;
  status: 'running' | 'succeeded' | 'failed';
  startedAtMs?: number;
  durationMs?: number;
  errorMessage?: string;
}

export interface AgentTranscript {
  answer: string;
  currentMessage: string;
  finishedMessages: string[];
  calls: AgentToolStep[];
  artifacts: AgentArtifact[];
  tokens: AgentTokenUsage;
  callCount: number;
  startedAtMs?: number;
  latencyMs?: number;
  error?: string;
}

export const emptyTranscript = (): AgentTranscript => ({
  answer: '',
  currentMessage: '',
  finishedMessages: [],
  calls: [],
  artifacts: [],
  tokens: { input: 0, output: 0, cache_read: 0, cache_write: 0, reasoning: 0, total: 0 },
  callCount: 0,
});

function parseLiveArtifact(resultPayload: any): AgentArtifact | null {
  try {
    const en = isBrowserEn();
    const content = Array.isArray(resultPayload?.content) ? resultPayload.content : [];
    const rawText = content.map((c: any) => (typeof c?.text === 'string' ? c.text : '')).join('\n');
    if (!rawText) return null;
    const envelope = JSON.parse(rawText);
    const res = envelope?.result;
    if (!res || typeof res !== 'object' || !res.id) return null;
    const data = res.data ?? {};
    if (res.kind === 'reviews') {
      const pType = String(data.type || '');
      const label =
        pType === 'mapping'
          ? en
            ? `Mapping Proposal · ${String(data.offering_id || res.id).slice(0, 12)}`
            : `模型映射提案 · ${String(data.offering_id || res.id).slice(0, 12)}`
          : pType === 'remote_change'
            ? en
              ? `Remote Writeback Proposal · ${String(data.change_id || res.id).slice(0, 10)}`
              : `远端写回提案 · ${String(data.change_id || res.id).slice(0, 10)}`
            : en
              ? `Local Proposal (${pType || 'review'})`
              : `本地提案 (${pType || 'review'})`;
      return {
        kind: 'review',
        id: String(res.id),
        version: Number(res.version || 1),
        proposal_type: pType,
        status: String(data.status || 'pending'),
        offering_id: data.offering_id ? String(data.offering_id) : undefined,
        model_id: data.model_id ? String(data.model_id) : undefined,
        change_id: data.change_id ? String(data.change_id) : undefined,
        label,
      };
    }
    if (res.kind === 'changes') {
      const mappingRowsCount = Array.isArray(data.site_mapping?.rows)
        ? data.site_mapping.rows.length
        : 0;
      const rawOpsCount = Array.isArray(data.operations) ? data.operations.length : 0;
      const changeType = data.site_mapping
        ? 'site_mapping'
        : data.sales_plan
          ? 'sales_plan'
          : 'writeback';
      const opsCount = changeType === 'site_mapping' && mappingRowsCount > 0 ? mappingRowsCount : rawOpsCount;
      const label =
        changeType === 'site_mapping'
          ? en
            ? `Site Mapping Preview · ${opsCount} mappings`
            : `站点映射写回预览 · ${opsCount} 项名称映射`
          : changeType === 'sales_plan'
            ? en
              ? `Site Price Writeback Preview · ${opsCount} ops`
              : `站点价格写回预览 · ${opsCount} 项操作`
            : en
              ? `Writeback Preview · ${opsCount} changes`
              : `写回预览 · ${opsCount} 项变更`;
      return {
        kind: 'change',
        id: String(res.id),
        version: Number(res.version || 1),
        change_type: changeType,
        status: String(data.status || 'previewed'),
        operations_count: opsCount,
        label,
      };
    }
  } catch {
    return null;
  }
  return null;
}

const LIVE_SOURCE_LABELS: Record<string, { zh: string; en: string }> = {
  openai: { zh: 'OpenAI', en: 'OpenAI' },
  anthropic: { zh: 'Anthropic (Claude)', en: 'Anthropic (Claude)' },
  claude: { zh: 'Anthropic (Claude)', en: 'Anthropic (Claude)' },
  'google-gemini': { zh: 'Google Gemini', en: 'Google Gemini' },
  gemini: { zh: 'Google Gemini', en: 'Google Gemini' },
  google: { zh: 'Google Gemini', en: 'Google Gemini' },
  deepseek: { zh: 'DeepSeek', en: 'DeepSeek' },
  'minimax-cn': { zh: 'MiniMax', en: 'MiniMax' },
  minimax: { zh: 'MiniMax', en: 'MiniMax' },
  siliconflow: { zh: '硅基流动', en: 'SiliconFlow' },
  'alibaba-qwen': { zh: '阿里百炼', en: 'Alibaba Bailian' },
  qwen: { zh: '阿里百炼', en: 'Alibaba Bailian' },
  'bytedance-ark': { zh: '火山方舟', en: 'Volcengine Ark' },
  zhipu: { zh: '智谱 GLM', en: 'Zhipu GLM' },
  'moonshot-kimi': { zh: '月之暗面 Kimi', en: 'Moonshot Kimi' },
  'tencent-hunyuan': { zh: '腾讯混元', en: 'Tencent Hunyuan' },
  'baidu-qianfan': { zh: '百度千帆', en: 'Baidu Qianfan' },
  xai: { zh: 'xAI (Grok)', en: 'xAI (Grok)' },
  mistral: { zh: 'Mistral', en: 'Mistral' },
  openrouter: { zh: 'OpenRouter', en: 'OpenRouter' },
  'together-ai': { zh: 'Together AI', en: 'Together AI' },
};

function liveToolSummary(action: string, params: Record<string, any> = {}): { title: string; argsSummary: string } {
  const en = isBrowserEn();
  const kind = String(params.kind || '');
  const srcRaw = String(params.source_id || params.provider_id || '').trim();
  const srcHit = srcRaw ? LIVE_SOURCE_LABELS[srcRaw.toLowerCase()] : undefined;
  const srcName = srcHit ? (en ? srcHit.en : srcHit.zh) : srcRaw;
  const isHex = (s: string) => /^[0-9a-f]{20,}$/i.test(s);
  switch (action) {
    case 'pricing.exchange_rate':
      return {
        title: params.refresh
          ? (en ? 'Sync Exchange Rate' : '同步实时汇率')
          : (en ? 'Fetch Exchange Rate' : '获取实时汇率'),
        argsSummary: 'USD ⇄ CNY',
      };
    case 'site.pricing':
      return {
        title: en ? 'Read Site Pricing' : '读取站点当前定价',
        argsSummary: params.model ? String(params.model) : '',
      };
    case 'site.sync':
      return { title: en ? 'Sync Site Channels & Models' : '同步站点渠道与模型', argsSummary: '' };
    case 'site.probe':
      return { title: en ? 'Probe Site Connectivity' : '检测站点连接状态', argsSummary: '' };
    case 'source.refresh':
      return { title: en ? 'Fetch Official Pricing Source' : '抓取官方价格源', argsSummary: srcName };
    case 'source.discover':
      return { title: en ? 'Discover Pricing Web Pages' : '发现价格源网页', argsSummary: srcName };
    case 'source.fetch':
      return { title: en ? 'Read Official Pricing Page' : '读取官方价格网页', argsSummary: srcName };
    case 'evidence.read':
      return { title: en ? 'Verify Pricing Evidence' : '核验价格网页内容', argsSummary: '' };
    case 'web.search':
      return {
        title: en ? 'Search Public Web' : '搜索公开网页信息',
        argsSummary: params.query ? String(params.query).slice(0, 30) : '',
      };
    case 'catalog.list': {
      const parts: string[] = [];
      const rawPub = String(params.publisher_id || '').trim();
      const rawSrc = String(params.source_id || '').trim();
      const rawPrv = String(params.provider_id || '').trim();
      if (rawPub) {
        parts.push(en ? `Vendor: ${rawPub}` : `厂商：${rawPub}`);
      }
      if (rawSrc && rawSrc.toLowerCase() !== rawPub.toLowerCase()) {
        parts.push(en ? `Source: ${srcName || rawSrc}` : `来源：${srcName || rawSrc}`);
      } else if (!rawPub && srcName) {
        parts.push(srcName);
      }
      if (
        rawPrv &&
        rawPrv.toLowerCase() !== rawPub.toLowerCase() &&
        rawPrv.toLowerCase() !== rawSrc.toLowerCase()
      ) {
        parts.push(en ? `Provider: ${rawPrv}` : `提供方：${rawPrv}`);
      }
      if (params.channel_id !== undefined && params.channel_id !== null && String(params.channel_id) !== '') {
        parts.push(en ? `Channel #${params.channel_id}` : `渠道 #${params.channel_id}`);
      }
      const mid = String(params.model_id || params.official_id || '').trim();
      if (mid && !isHex(mid)) parts.push(mid);
      const rawSt = String(params.status || '').trim().toLowerCase();
      if (rawSt) {
        const stMap: Record<string, string> = en
          ? { active: 'Active', legacy: 'Legacy', mapped: 'Mapped', unmapped: 'Unmapped', pending: 'Pending' }
          : { active: '在售', legacy: '历史旧版', mapped: '已映射', unmapped: '未映射', pending: '待确认' };
        parts.push(stMap[rawSt] || rawSt);
      }
      if (params.basis === 'official') parts.push(en ? 'Official' : '官方价');
      else if (params.basis === 'channel') parts.push(en ? 'Channel' : '渠道价');
      else if (params.basis === 'retail') parts.push(en ? 'Retail' : '零售价');
      if (params.currency) parts.push(String(params.currency).toUpperCase());
      if (params.configured_only) parts.push(en ? 'Active only' : '仅在用模型');
      if (params.q) parts.push(en ? `Search: ${String(params.q).slice(0, 20)}` : `搜索：${String(params.q).slice(0, 20)}`);
      const offset = Number(params.offset || 0);
      const limit = Number(params.limit || 0);
      if (offset > 0 && limit > 0) {
        parts.push(en ? `Items ${offset + 1}–${offset + limit}` : `第 ${offset + 1}–${offset + limit} 条`);
      } else if (limit > 0 && limit !== 50 && parts.length > 0) {
        parts.push(en ? `Top ${limit}` : `前 ${limit} 条`);
      }
      if (parts.length === 0) {
        const scopeMap: Record<string, string> = en
          ? {
              channels: 'All channels',
              offerings: 'All offerings',
              models: 'All models',
              prices: 'All prices',
              sources: 'All sources',
              mappings: 'All mappings',
              'agent-configs': 'All agent configs',
              schedules: 'All schedules',
              reviews: 'All proposals',
              changes: 'All writebacks',
              instances: 'All sites',
            }
          : {
              channels: '全部渠道',
              offerings: '全部渠道模型',
              models: '全部标准模型',
              prices: '全部价目',
              sources: '全部价格源',
              mappings: '全部映射记录',
              'agent-configs': '全部智能体配置',
              schedules: '全部定时任务',
              reviews: '全部待确认单',
              changes: '全部写回记录',
              instances: '全部接入站点',
            };
        const sc = scopeMap[kind] || (en ? 'All records' : '全部记录');
        parts.push(limit > 0 && limit !== 50 ? (en ? `${sc} · Top ${limit}` : `${sc} · 前 ${limit} 条`) : sc);
      }
      const mapTitle: Record<string, string> = en
        ? {
            sources: 'Query Pricing Sources',
            models: 'Query Canonical Models',
            prices: 'Query Price Records',
            offerings: 'Query Channel Offerings',
            channels: 'Query Site Channels',
            mappings: 'Query Manual Mappings',
            'agent-configs': 'Query Agent Configs',
            schedules: 'Query Sync Schedules',
            calendars: 'Query Holiday Calendars',
            decisions: 'Query Manual Decisions',
            settings: 'Query Policy Settings',
            reviews: 'Query Pending Proposals',
            changes: 'Query Site Writebacks',
            instances: 'Query Connected Sites',
          }
        : {
            sources: '查询价格源目录',
            models: '查询标准模型列表',
            prices: '查询模型价格记录',
            offerings: '查询站点渠道模型',
            channels: '查询站点渠道列表',
            mappings: '查询手动模型映射',
            'agent-configs': '查询智能体配置',
            schedules: '查询定时同步任务',
            calendars: '查询节假日日历',
            decisions: '查询人工核定记录',
            settings: '查询系统策略设置',
            reviews: '查询待确认变更',
            changes: '查询站点写回记录',
            instances: '查询接入站点',
          };
      return { title: mapTitle[kind] || (en ? 'Query Local Catalog' : '查询本地目录'), argsSummary: parts.join(' · ') };
    }
    case 'catalog.read':
      return {
        title:
          kind === 'sources'
            ? (en ? 'Read Source Info' : '读取价格源信息')
            : kind === 'models'
              ? (en ? 'Read Model Details' : '读取模型详情')
              : kind === 'offerings'
                ? (en ? 'Read Channel Offering' : '读取渠道模型详情')
                : (en ? 'Read Catalog Record' : '读取目录记录'),
        argsSummary: kind === 'sources' ? srcName : '',
      };
    case 'catalog.match':
      return {
        title: params.apply_exact
          ? (en ? 'Auto-Align Exact Mappings' : '自动对齐精确模型映射')
          : (en ? 'Match Channel Models' : '匹配站点渠道模型'),
        argsSummary: '',
      };
    case 'catalog.propose':
      return {
        title:
          params.type === 'mapping'
            ? (en ? 'Create Mapping Proposal' : '生成模型关联确认单')
            : (en ? 'Create Change Proposal' : '生成变更确认单'),
        argsSummary: '',
      };
    case 'catalog.site_mapping_preview':
      return {
        title: en ? 'Preview Site Route Changes' : '生成站点路由变更预览',
        argsSummary: Array.isArray(params.routes)
          ? (en ? `${params.routes.length} routes` : `${params.routes.length} 项路由变更`)
          : '',
      };
    case 'pricing.compile':
      return {
        title: en ? 'Compile Site Billing Params' : '换算站点计费参数',
        argsSummary: params.model ? String(params.model) : '',
      };
    case 'pricing.quote':
      return { title: en ? 'Quote Call Cost' : '试算模型调用费用', argsSummary: '' };
    case 'pricing.sales_policy':
      return { title: en ? 'Read Site Pricing Policy' : '读取站点定价规则', argsSummary: '' };
    case 'pricing.sales_plan':
      return {
        title: en ? 'Calculate Target Pricing Plan' : '测算目标价格方案',
        argsSummary:
          Array.isArray(params.rules) && params.rules.length > 0
            ? (en ? `${params.rules.length} rules` : `${params.rules.length} 个模型规则`)
            : '',
      };
    case 'pricing.sales_preview':
      return {
        title: en ? 'Preview Site Price Writeback' : '生成站点价格变更预览',
        argsSummary:
          Array.isArray(params.rules) && params.rules.length > 0
            ? (en ? `${params.rules.length} models` : `${params.rules.length} 个模型`)
            : '',
      };
    case 'changes.preview':
      return {
        title: en ? 'Preview Site Config Changes' : '生成站点配置变更预览',
        argsSummary:
          Array.isArray(params.operations) && params.operations.length > 0
            ? (en ? `${params.operations.length} ops` : `${params.operations.length} 项变更`)
            : '',
      };
    default:
      return { title: en ? 'Internal Data Operation' : '执行内部操作', argsSummary: '' };
  }
}
export function agentEvent(state: AgentTranscript, event: JobEvent): AgentTranscript {
  const next: AgentTranscript = {
    ...state,
    calls: [...state.calls],
    finishedMessages: [...state.finishedMessages],
    artifacts: [...state.artifacts],
    tokens: { ...state.tokens },
  };
  const data = event.data ?? {};
  const evMs = event.time ? Date.parse(event.time) : NaN;
  if (!Number.isNaN(evMs) && next.startedAtMs === undefined) {
    next.startedAtMs = evMs;
  }
  if (!Number.isNaN(evMs) && next.startedAtMs !== undefined && evMs >= next.startedAtMs) {
    next.latencyMs = evMs - next.startedAtMs;
  }

  if (event.type === 'pi.message_start' && data.message?.role === 'assistant') {
    next.currentMessage = '';
  }
  if (event.type === 'pi.message_update' && data.assistantMessageEvent?.type === 'text_delta') {
    next.currentMessage += data.assistantMessageEvent.delta ?? '';
  }
  if (event.type === 'pi.auto_retry_start') next.error = undefined;
  if (event.type === 'pi.message_end' && data.message?.role === 'assistant') {
    next.callCount += 1;
    const content = (data.message.content ?? []).filter((part: { type: string }) => part.type === 'text');
    const text = content.map((part: { text: string }) => part.text).join('');
    if (text) next.finishedMessages.push(text);
    next.currentMessage = '';
    const usage = data.message.usage ?? {};
    const inTok = Number(usage.input || 0);
    const outTok = Number(usage.output || 0);
    const cRead = Number(usage.cacheRead || 0);
    const cWrite = Number(usage.cacheWrite || 0);
    const rTok = Number(usage.reasoning || usage.reasoningTokens || 0);
    const totTok = Number(usage.totalTokens || 0) || inTok + outTok + cRead + cWrite + rTok;
    next.tokens = {
      input: next.tokens.input + inTok,
      output: next.tokens.output + outTok,
      cache_read: next.tokens.cache_read + cRead,
      cache_write: next.tokens.cache_write + cWrite,
      reasoning: next.tokens.reasoning + rTok,
      total: next.tokens.total + totTok,
    };
    if (data.message.errorMessage) {
      next.error = data.message.errorMessage;
    } else if (
      data.message.stopReason &&
      data.message.stopReason !== 'error' &&
      data.message.stopReason !== 'aborted'
    ) {
      next.error = undefined;
    }
  }
  if (event.type === 'pi.tool_execution_start' || event.type === 'pi.tool_execution_end') {
    const id = data.toolCallId;
    const index = next.calls.findIndex((call) => call.id === id);
    if (event.type === 'pi.tool_execution_start' && index < 0) {
      const action = String(data.args?.action || '');
      const summary = liveToolSummary(action, data.args?.params ?? {});
      next.calls.push({
        id,
        capability: action || data.toolName,
        title: summary.title,
        argsSummary: summary.argsSummary,
        requestPayload: data.args,
        status: 'running',
        startedAtMs: !Number.isNaN(evMs) ? evMs : undefined,
      });
    } else if (event.type === 'pi.tool_execution_end' && index >= 0) {
      const prevCall = next.calls[index];
      const durationMs =
        prevCall.startedAtMs !== undefined && !Number.isNaN(evMs) && evMs >= prevCall.startedAtMs
          ? evMs - prevCall.startedAtMs
          : prevCall.durationMs;
      next.calls[index] = {
        ...prevCall,
        status: data.isError ? 'failed' : 'succeeded',
        durationMs,
        responsePayload: data.result,
        errorMessage: data.isError ? JSON.stringify(data.result) : undefined,
      };
      if (!data.isError) {
        const artifact = parseLiveArtifact(data.result);
        if (artifact && !next.artifacts.some((a) => a.kind === artifact.kind && a.id === artifact.id)) {
          next.artifacts.push(artifact);
        }
      }
    }
  }
  next.answer = [...next.finishedMessages, next.currentMessage].filter(Boolean).join('\n\n');
  return next;
}
