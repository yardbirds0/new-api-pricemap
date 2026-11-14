import type {
  ChannelData,
  InstanceData,
  ModelData,
  OfferingData,
  PriceData,
  Resource,
  SourceData,
} from '../types/api';
import { getCurrentLocale, type Locale } from '../i18n';
import { localizeShortSourceName, localizeSourceName } from '../i18n/catalogNames';
import { formatCleanRate } from './decimalPricing';

export interface ChannelModelMappingMeta {
  downstreamModel: string;
  upstreamModel?: string;
  modelId?: string;
  officialModelName?: string;
  vendor?: string;
}

export interface ChannelSummaryInfo {
  id: string;
  instanceId: string;
  name: string;
  status: number;
  enabled: boolean;
  models: string[];
  modelMetaByLower: Map<string, ChannelModelMappingMeta>;
}

export interface AgentLookupMaps {
  modelNameById: Map<string, string>;
  modelVendorById: Map<string, string>;
  offeringLabelById: Map<string, string>;
  offeringById: Map<string, Resource<OfferingData>>;
  modelById: Map<string, Resource<ModelData>>;
  modelBySlug: Map<string, Resource<ModelData>>;
  pricesByModelId: Map<string, Array<Resource<PriceData>>>;
  sourceNameById: Map<string, string>;
  channelNameById: Map<string, string>;
  siteNameById: Map<string, string>;
  channelsList: ChannelSummaryInfo[];
  channelByKey: Map<string, ChannelSummaryInfo>;
  channelsByModel: Map<string, ChannelSummaryInfo[]>;
  knownModelNames: Set<string>;
}

export const HUMAN_SOURCE_NAMES: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic (Claude)',
  claude: 'Anthropic (Claude)',
  'google-gemini': 'Google Gemini',
  gemini: 'Google Gemini',
  google: 'Google Gemini',
  deepseek: 'DeepSeek',
  'minimax-cn': 'MiniMax',
  minimax: 'MiniMax',
  hailuo: 'MiniMax',
  siliconflow: '硅基流动',
  'alibaba-qwen': '阿里百炼',
  qwen: '阿里百炼',
  dashscope: '阿里百炼',
  'bytedance-ark': '火山方舟',
  ark: '火山方舟',
  doubao: '火山方舟',
  zhipu: '智谱 GLM',
  glm: '智谱 GLM',
  'moonshot-kimi': '月之暗面 Kimi',
  kimi: '月之暗面 Kimi',
  'tencent-hunyuan': '腾讯混元',
  hunyuan: '腾讯混元',
  'baidu-qianfan': '百度千帆',
  qianfan: '百度千帆',
  baichuan: '百川智能',
  'iflytek-spark': '讯飞星火',
  spark: '讯飞星火',
  'ant-ling': '蚂蚁百灵',
  'xiaomi-mimo': '小米 MiMo',
  'meituan-longcat': '美团 LongCat',
  lingyiwanwu: '零一万物',
  '01-ai': '零一万物',
  yi: '零一万物',
  sensenova: '商汤日日新',
  stepfun: '阶跃星辰',
  baai: '智源 BAAI',
  internlm: '书生浦语',
  xai: 'xAI (Grok)',
  mistral: 'Mistral',
  cohere: 'Cohere',
  ai21: 'AI21 Labs',
  upstage: 'Upstage',
  'voyage-ai': 'Voyage AI',
  'jina-ai': 'Jina AI',
  arcee: 'Arcee AI',
  meta: 'Meta Llama',
  nvidia: 'NVIDIA',
  microsoft: 'Microsoft',
  amazon: 'Amazon Nova',
  perplexity: 'Perplexity',
  ibm: 'IBM Granite',
  openrouter: 'OpenRouter',
  'together-ai': 'Together AI',
  'fireworks-ai': 'Fireworks AI',
  deepinfra: 'DeepInfra',
  novita: 'Novita AI',
  sambanova: 'SambaNova',
  cerebras: 'Cerebras',
  groq: 'Groq',
  'nebius-token-factory': 'Nebius',
};

export const HUMAN_SOURCE_NAMES_EN: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic (Claude)',
  claude: 'Anthropic (Claude)',
  'google-gemini': 'Google Gemini',
  gemini: 'Google Gemini',
  google: 'Google Gemini',
  deepseek: 'DeepSeek',
  'minimax-cn': 'MiniMax',
  minimax: 'MiniMax',
  hailuo: 'MiniMax',
  siliconflow: 'SiliconFlow',
  'alibaba-qwen': 'Alibaba Bailian',
  qwen: 'Alibaba Bailian',
  dashscope: 'Alibaba Bailian',
  'bytedance-ark': 'Volcengine Ark',
  ark: 'Volcengine Ark',
  doubao: 'Volcengine Ark',
  zhipu: 'Zhipu GLM',
  glm: 'Zhipu GLM',
  'moonshot-kimi': 'Moonshot Kimi',
  kimi: 'Moonshot Kimi',
  'tencent-hunyuan': 'Tencent Hunyuan',
  hunyuan: 'Tencent Hunyuan',
  'baidu-qianfan': 'Baidu Qianfan',
  qianfan: 'Baidu Qianfan',
  baichuan: 'Baichuan',
  'iflytek-spark': 'iFlytek Spark',
  spark: 'iFlytek Spark',
  'ant-ling': 'Ant Ling',
  'xiaomi-mimo': 'Xiaomi MiMo',
  'meituan-longcat': 'Meituan LongCat',
  lingyiwanwu: '01.AI (Yi)',
  '01-ai': '01.AI (Yi)',
  yi: '01.AI (Yi)',
  sensenova: 'SenseNova',
  stepfun: 'StepFun',
  baai: 'BAAI',
  internlm: 'InternLM',
  xai: 'xAI (Grok)',
  mistral: 'Mistral',
  cohere: 'Cohere',
  ai21: 'AI21 Labs',
  upstage: 'Upstage',
  'voyage-ai': 'Voyage AI',
  'jina-ai': 'Jina AI',
  arcee: 'Arcee AI',
  meta: 'Meta Llama',
  nvidia: 'NVIDIA',
  microsoft: 'Microsoft',
  amazon: 'Amazon Nova',
  perplexity: 'Perplexity',
  ibm: 'IBM Granite',
  openrouter: 'OpenRouter',
  'together-ai': 'Together AI',
  'fireworks-ai': 'Fireworks AI',
  deepinfra: 'DeepInfra',
  novita: 'Novita AI',
  sambanova: 'SambaNova',
  cerebras: 'Cerebras',
  groq: 'Groq',
  'nebius-token-factory': 'Nebius',
  硅基流动: 'SiliconFlow',
  阿里百炼: 'Alibaba Bailian',
  火山方舟: 'Volcengine Ark',
  '智谱 glm': 'Zhipu GLM',
  智谱: 'Zhipu GLM',
  '月之暗面 kimi': 'Moonshot Kimi',
  月之暗面: 'Moonshot Kimi',
  腾讯混元: 'Tencent Hunyuan',
  百度千帆: 'Baidu Qianfan',
  百川智能: 'Baichuan',
  讯飞星火: 'iFlytek Spark',
  蚂蚁百灵: 'Ant Ling',
  '小米 mimo': 'Xiaomi MiMo',
  '美团 longcat': 'Meituan LongCat',
  零一万物: '01.AI (Yi)',
  商汤日日新: 'SenseNova',
  阶跃星辰: 'StepFun',
  '智源 baai': 'BAAI',
  书生浦语: 'InternLM',
};

function parseCsvModels(modelsField: unknown): string[] {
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

export function createEmptyLookups(): AgentLookupMaps {
  return {
    modelNameById: new Map(),
    modelVendorById: new Map(),
    offeringLabelById: new Map(),
    offeringById: new Map(),
    modelById: new Map(),
    modelBySlug: new Map(),
    pricesByModelId: new Map(),
    sourceNameById: new Map(),
    channelNameById: new Map(),
    siteNameById: new Map(),
    channelsList: [],
    channelByKey: new Map(),
    channelsByModel: new Map(),
    knownModelNames: new Set(),
  };
}

export function buildAgentLookupMaps(
  input: {
    models?: Array<Resource<ModelData>>;
    offerings?: Array<Resource<OfferingData>>;
    prices?: Array<Resource<PriceData>>;
    sources?: Array<Resource<SourceData>>;
    channels?: Array<Resource<ChannelData>>;
    instances?: Array<Resource<InstanceData>>;
  },
  locale: Locale = getCurrentLocale(),
): AgentLookupMaps {
  const maps = createEmptyLookups();
  const isEn = locale === 'en';

  for (const inst of input.instances ?? []) {
    if (inst.data?.name) {
      maps.siteNameById.set(inst.id, inst.data.name);
    }
  }

  for (const s of input.sources ?? []) {
    if (s.data?.name) {
      maps.sourceNameById.set(s.id, s.data.name);
      maps.sourceNameById.set(s.id.toLowerCase(), s.data.name);
    }
  }

  for (const m of input.models ?? []) {
    maps.modelById.set(m.id, m);
    const label = m.data?.display_name || m.data?.official_id || '';
    if (label) {
      maps.modelNameById.set(m.id, label);
      maps.modelBySlug.set(label.toLowerCase(), m);
      maps.knownModelNames.add(label.toLowerCase());
    }
    if (m.data?.official_id) {
      maps.modelBySlug.set(m.data.official_id.toLowerCase(), m);
      maps.knownModelNames.add(m.data.official_id.toLowerCase());
    }
    const vendor = m.data?.publisher_id || m.data?.source_id || '';
    if (vendor) {
      maps.modelVendorById.set(m.id, vendor);
    }
  }

  for (const p of input.prices ?? []) {
    const mid = p.data?.model_id;
    if (!mid) continue;
    const list = maps.pricesByModelId.get(mid) ?? [];
    list.push(p);
    maps.pricesByModelId.set(mid, list);
  }

  const channelSummaryById = new Map<string, ChannelSummaryInfo>();

  for (const ch of input.channels ?? []) {
    const cid = String(ch.data?.id ?? ch.id);
    const instId = ch.data?.instance_id || 'default';
    const name = (ch.data?.name || (isEn ? `Channel #${cid}` : `渠道 #${cid}`)).trim();
    const status = typeof ch.data?.status === 'number' ? ch.data.status : 1;
    const enabled = status === 1;

    maps.channelNameById.set(cid, name);
    maps.channelNameById.set(`${instId}:${cid}`, name);

    const parsedModels = parseCsvModels(ch.data?.models);
    const uniqueModels: string[] = [];
    const seenLower = new Set<string>();
    const modelMetaByLower = new Map<string, ChannelModelMappingMeta>();

    // Parse channel model_mapping JSON if available so modal/tooltip can show upstream targets too
    let mappingObj: Record<string, string> = {};
    if (typeof ch.data?.model_mapping === 'string' && ch.data.model_mapping.trim().startsWith('{')) {
      try {
        mappingObj = JSON.parse(ch.data.model_mapping) as Record<string, string>;
      } catch {
        mappingObj = {};
      }
    }

    for (const mdl of parsedModels) {
      const lw = mdl.toLowerCase();
      if (!seenLower.has(lw)) {
        seenLower.add(lw);
        uniqueModels.push(mdl);
      }
      maps.knownModelNames.add(lw);
      const up = mappingObj[mdl];
      modelMetaByLower.set(lw, {
        downstreamModel: mdl,
        upstreamModel: up && up !== mdl ? up : undefined,
      });
    }

    const summary: ChannelSummaryInfo = {
      id: cid,
      instanceId: instId,
      name,
      status,
      enabled,
      models: uniqueModels,
      modelMetaByLower,
    };
    channelSummaryById.set(`${instId}:${cid}`, summary);
    if (!channelSummaryById.has(cid)) {
      channelSummaryById.set(cid, summary);
    }
  }

  for (const o of input.offerings ?? []) {
    maps.offeringById.set(o.id, o);
    const dm = (o.data?.downstream_model || o.data?.upstream_model || '').trim();
    const cid = String(o.data?.channel_id ?? '');
    const instId = o.data?.instance_id || 'default';
    const chKey = `${instId}:${cid}`;
    const chName = maps.channelNameById.get(chKey) || maps.channelNameById.get(cid) || '';

    if (dm) {
      maps.knownModelNames.add(dm.toLowerCase());
    }
    if (o.data?.upstream_model) {
      maps.knownModelNames.add(o.data.upstream_model.toLowerCase());
    }

    if (chName && dm) {
      maps.offeringLabelById.set(o.id, `${chName} · ${dm}`);
    } else if (dm) {
      maps.offeringLabelById.set(o.id, dm);
    }

    const chSummary = channelSummaryById.get(chKey) || channelSummaryById.get(cid);
    if (chSummary && dm && !o.data?.remote_missing) {
      const lw = dm.toLowerCase();
      if (o.data?.enabled_in_channel !== false && !chSummary.modelMetaByLower.has(lw)) {
        chSummary.models.push(dm);
      }
      const existingMeta = chSummary.modelMetaByLower.get(lw);
      const linkedModel = o.data?.model_id ? maps.modelById.get(o.data.model_id) : undefined;
      const officialName =
        linkedModel?.data?.display_name || linkedModel?.data?.official_id || undefined;
      const vendor =
        linkedModel?.data?.publisher_id || linkedModel?.data?.source_id || undefined;
      chSummary.modelMetaByLower.set(lw, {
        downstreamModel: existingMeta?.downstreamModel || dm,
        upstreamModel:
          o.data?.upstream_model && o.data.upstream_model !== dm
            ? o.data.upstream_model
            : existingMeta?.upstreamModel,
        modelId: o.data?.model_id || existingMeta?.modelId,
        officialModelName: officialName || existingMeta?.officialModelName,
        vendor: vendor || existingMeta?.vendor,
      });
    }
  }

  // Deduplicate and sort channelsList: enabled first, then numeric ID
  const uniqueChannels = Array.from(
    new Map(
      Array.from(channelSummaryById.values()).map((c) => [`${c.instanceId}:${c.id}`, c]),
    ).values(),
  ).sort((a, b) => {
    if (a.enabled !== b.enabled) return a.enabled ? -1 : 1;
    const na = Number(a.id);
    const nb = Number(b.id);
    if (Number.isFinite(na) && Number.isFinite(nb) && na !== nb) return na - nb;
    return a.id.localeCompare(b.id);
  });

  maps.channelsList = uniqueChannels;

  for (const ch of uniqueChannels) {
    const keys = [
      ch.id,
      `#${ch.id}`,
      `${ch.instanceId}:${ch.id}`,
      `渠道 ${ch.id}`,
      `渠道${ch.id}`,
      `渠道 #${ch.id}`,
      `channel ${ch.id}`,
      `channel${ch.id}`,
      `channel #${ch.id}`,
      `${ch.id} ${ch.name}`,
      `#${ch.id} ${ch.name}`,
      `${ch.id} · ${ch.name}`,
      `#${ch.id} · ${ch.name}`,
      ch.name,
    ];
    for (const k of keys) {
      const norm = k.trim().toLowerCase();
      if (norm && !maps.channelByKey.has(norm)) {
        maps.channelByKey.set(norm, ch);
      }
    }

    for (const mdl of ch.models) {
      const lw = mdl.toLowerCase();
      const arr = maps.channelsByModel.get(lw) ?? [];
      if (!arr.some((x) => x.instanceId === ch.instanceId && x.id === ch.id)) {
        arr.push(ch);
      }
      maps.channelsByModel.set(lw, arr);
    }
  }

  return maps;
}

export function resolveChannelSummary(
  raw: string | undefined,
  lookups?: AgentLookupMaps,
): ChannelSummaryInfo | undefined {
  if (!raw || !lookups) return undefined;
  const cleaned = raw
    .replace(/`/g, '')
    .replace(/[（(][^）)]*[）)]/g, '')
    .trim();
  if (!cleaned) return undefined;
  const direct = lookups.channelByKey.get(cleaned.toLowerCase());
  if (direct) return direct;

  // Match explicit channel markers like "#2 硅基流动", "渠道 2", "Channel 2", "channel #2"
  const numPrefix = cleaned.match(/^(?:(?:渠道|channel)\s*#?|#)(\d+)(?:\s+|·|:|$)/i);
  if (numPrefix) {
    const byId = lookups.channelByKey.get(numPrefix[1]);
    if (byId) return byId;
  }
  const defaultPrefix = cleaned.match(/^([a-z0-9_-]+):(\d+)$/i);
  if (defaultPrefix) {
    const byComposite =
      lookups.channelByKey.get(`${defaultPrefix[1].toLowerCase()}:${defaultPrefix[2]}`) ||
      lookups.channelByKey.get(defaultPrefix[2]);
    if (byComposite) return byComposite;
  }
  // Substring match by exact channel name if unambiguous
  for (const ch of lookups.channelsList) {
    if (ch.name && cleaned.toLowerCase() === ch.name.toLowerCase()) {
      return ch;
    }
  }
  return undefined;
}

export function resolveSourceLabel(
  raw: string | undefined,
  lookups?: AgentLookupMaps,
  locale: Locale = getCurrentLocale(),
): string {
  const s = (raw || '').trim();
  if (!s) return '';
  const lower = s.toLowerCase();
  const shortByLower = localizeShortSourceName(lower, undefined, locale);
  if (shortByLower && shortByLower !== lower) return shortByLower;
  const shortExact = localizeShortSourceName(s, undefined, locale);
  if (shortExact && shortExact !== s) return shortExact;

  const builtin = locale === 'en' ? HUMAN_SOURCE_NAMES_EN[lower] : HUMAN_SOURCE_NAMES[lower];
  if (builtin) return builtin;

  const fromMap = lookups?.sourceNameById.get(s) || lookups?.sourceNameById.get(lower);
  if (fromMap) {
    const localized = localizeSourceName(lower, fromMap, locale);
    if (localized) return localized;
    return fromMap;
  }
  return shortExact || s;
}

function isHexHash(s: string): boolean {
  const cleaned = s.replace(/…|\.\.\.$/g, '').trim();
  return /^[0-9a-f]{18,}$/i.test(cleaned);
}

function resolveModelLabel(raw: string | undefined, lookups?: AgentLookupMaps): string {
  const s = (raw || '').trim();
  if (!s) return '';
  const exact = lookups?.modelNameById.get(s);
  if (exact) return exact;
  // Support prefix matching when old truncated summaries had "2ff19dffbcb94f39..."
  const prefix = s.replace(/…|\.\.\.$/g, '').trim();
  if (prefix.length >= 12 && lookups) {
    for (const [id, name] of lookups.modelNameById.entries()) {
      if (id.startsWith(prefix)) return name;
    }
  }
  if (isHexHash(s)) return '';
  return s;
}

function resolveOfferingLabel(raw: string | undefined, lookups?: AgentLookupMaps): string {
  const s = (raw || '').trim();
  if (!s) return '';
  const exact = lookups?.offeringLabelById.get(s);
  if (exact) return exact;
  const prefix = s.replace(/…|\.\.\.$/g, '').trim();
  if (prefix.length >= 10 && lookups) {
    for (const [id, name] of lookups.offeringLabelById.entries()) {
      if (id.startsWith(prefix)) return name;
    }
  }
  if (isHexHash(s)) return '';
  return s;
}

function cleanLegacyArgsString(
  raw: string,
  lookups?: AgentLookupMaps,
  locale: Locale = getCurrentLocale(),
): string {
  const isEn = locale === 'en';
  const trimmed = (raw || '').trim();
  if (!trimmed || trimmed === '{}' || trimmed === '[]') return '';
  // If raw looks like JSON, parse it
  if (trimmed.startsWith('{') && trimmed.endsWith('}')) {
    try {
      const parsed = JSON.parse(trimmed);
      return summarizeParamsHuman('', parsed, lookups, locale).badge;
    } catch {
      return '';
    }
  }
  // If raw contains key=value pairs from legacy summarizeToolParams, convert or strip internal keys
  if (trimmed.includes('=')) {
    const parts = trimmed
      .split(',')
      .map((p) => p.trim())
      .filter(Boolean);
    const out: string[] = [];
    for (const part of parts) {
      const eq = part.indexOf('=');
      if (eq < 0) {
        if (!isHexHash(part)) out.push(part);
        continue;
      }
      const k = part.slice(0, eq).trim();
      const v = part.slice(eq + 1).trim();
      if (
        k === 'instance_id' ||
        k === 'limit' ||
        k === 'offset' ||
        k === 'default' ||
        k === 'rules' ||
        k === 'operations' ||
        k === 'usd_per_currency' ||
        k === 'price_id' ||
        k === 'change_id'
      ) {
        continue;
      }
      if (k === 'kind') continue;
      if (k === 'configured_only') {
        if (v === 'true') out.push(isEn ? 'Configured only' : '仅在用模型');
        continue;
      }
      if (k === 'apply_exact') continue;
      if (k === 'basis') {
        if (v === 'official') out.push(isEn ? 'Official' : '官方价');
        else if (v === 'channel') out.push(isEn ? 'Channel' : '渠道价');
        continue;
      }
      if (k === 'source_id' || k === 'provider_id') {
        const sn = resolveSourceLabel(v, lookups, locale);
        if (sn) out.push(sn);
        continue;
      }
      if (k === 'model_id' || k === 'official_id' || k === 'model') {
        const mn = resolveModelLabel(v, lookups);
        if (mn) out.push(mn);
        continue;
      }
      if (k === 'offering_id') {
        const on = resolveOfferingLabel(v, lookups);
        if (on) out.push(on);
        continue;
      }
      if (k === 'q') {
        out.push(isEn ? `Search: ${v}` : `搜索：${v}`);
        continue;
      }
      if (!isHexHash(v) && v !== '…' && v !== '...') {
        out.push(v);
      }
    }
    return out.join(' · ');
  }
  if (isHexHash(trimmed)) return '';
  if (isEn && /[\u4e00-\u9fff]/.test(trimmed)) {
    return trimmed
      .split(/\s*·\s*/)
      .map((seg) => {
        const s = seg.trim();
        if (s === '仅在用模型' || s.startsWith('仅在用')) return 'Configured only';
        if (s === '官方价' || s === '官方直连价') return 'Official';
        if (s === '渠道价' || s === '渠道报价') return 'Channel';
        if (s === '自动应用唯一匹配') return 'Auto-apply exact';
        if (s.startsWith('搜索：')) return `Search: ${s.slice(3)}`;
        return resolveSourceLabel(s, lookups, locale) || s;
      })
      .join(' · ');
  }
  return trimmed;
}

function humanizeCatalogStatusLabel(raw: unknown, isEn: boolean): string {
  const st = String(raw ?? '')
    .trim()
    .toLowerCase();
  if (!st) return '';
  const map: Record<string, string> = isEn
    ? {
        active: 'Active',
        legacy: 'Legacy',
        mapped: 'Mapped',
        unmapped: 'Unmapped',
        needs_agent: 'Needs Review',
        pending: 'Pending',
        approved: 'Approved',
        rejected: 'Rejected',
        previewed: 'Previewed',
        applied: 'Applied',
        reconciled: 'Reconciled',
        verified: 'Verified',
        verified_structured: 'Verified',
      }
    : {
        active: '在售',
        legacy: '历史旧版',
        mapped: '已映射',
        unmapped: '未映射',
        needs_agent: '待识别',
        pending: '待确认',
        approved: '已确认',
        rejected: '已驳回',
        previewed: '待应用',
        applied: '已应用',
        reconciled: '已对账',
        verified: '已核验',
        verified_structured: '已核验',
      };
  return map[st] || String(raw).trim();
}

function defaultCatalogScopeBadge(kind: string, isEn: boolean): string {
  const map: Record<string, string> = isEn
    ? {
        channels: 'All channels',
        offerings: 'All channel offerings',
        models: 'All canonical models',
        prices: 'All price records',
        sources: 'All price sources',
        mappings: 'All manual mappings',
        'agent-configs': 'All agent configs',
        schedules: 'All schedules',
        calendars: 'All calendars',
        decisions: 'All decisions',
        settings: 'All settings',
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
        calendars: '全部节假日日历',
        decisions: '全部核定记录',
        settings: '全部系统设置',
        reviews: '全部待确认单',
        changes: '全部写回记录',
        instances: '全部接入站点',
      };
  return map[kind] || (isEn ? 'All records' : '全部记录');
}

function resolveChannelLabel(
  channelId: unknown,
  instanceId: unknown,
  lookups: AgentLookupMaps | undefined,
  isEn: boolean,
): string {
  if (channelId === undefined || channelId === null) return '';
  const cid = String(channelId).trim();
  if (!cid) return '';
  const inst = String(instanceId || 'default').trim();
  const byFull = lookups?.channelNameById.get(`${inst}:${cid}`);
  if (byFull) return byFull;
  const byId = lookups?.channelNameById.get(cid);
  if (byId) return byId;
  return isEn ? `#${cid}` : `#${cid}`;
}

export function summarizeParamsHuman(
  action: string,
  params: Record<string, any> | undefined,
  lookups?: AgentLookupMaps,
  locale: Locale = getCurrentLocale(),
): { title: string; badge: string } {
  const isEn = locale === 'en';
  const p = params ?? {};
  const kind = String(p.kind || '');
  const src = resolveSourceLabel(p.source_id || p.provider_id || p.publisher_id, lookups, locale);

  switch (action) {
    case 'pricing.exchange_rate':
      return {
        title: p.refresh
          ? isEn
            ? 'Sync live exchange rate'
            : '同步实时汇率'
          : isEn
            ? 'Fetch live exchange rate'
            : '获取实时汇率',
        badge: 'USD ⇄ CNY',
      };
    case 'site.pricing':
      return {
        title: isEn ? 'Read current site pricing' : '读取站点当前定价',
        badge: p.model
          ? String(p.model)
          : p.q
            ? isEn
              ? `Filter: ${String(p.q)}`
              : `筛选：${String(p.q)}`
            : isEn
              ? 'All site models'
              : '全部模型定价',
      };
    case 'site.sync':
      return {
        title: isEn ? 'Sync site channels & models' : '同步站点渠道与模型',
        badge:
          (p.instance_id && lookups?.siteNameById.get(String(p.instance_id))) ||
          (isEn ? 'Current site' : '当前站点'),
      };
    case 'site.probe':
      return {
        title:
          p.channel_id !== undefined && p.channel_id !== null
            ? isEn
              ? 'Probe site channel'
              : '检测站点渠道连通'
            : isEn
              ? 'Probe site connection'
              : '检测站点连接状态',
        badge:
          p.channel_id !== undefined && p.channel_id !== null
            ? `${isEn ? 'Channel: ' : '渠道：'}${resolveChannelLabel(p.channel_id, p.instance_id, lookups, isEn)}`
            : (p.instance_id && lookups?.siteNameById.get(String(p.instance_id))) ||
              (isEn ? 'Current site' : '当前站点'),
      };
    case 'source.refresh':
      return {
        title: isEn ? 'Fetch official price source' : '抓取官方价格源',
        badge: src,
      };
    case 'source.discover':
      return {
        title: isEn ? 'Discover pricing pages' : '发现价格源网页',
        badge: src,
      };
    case 'source.fetch':
      return {
        title: isEn ? 'Read official pricing page' : '读取官方价格网页',
        badge: src,
      };
    case 'evidence.read':
      return {
        title: isEn ? 'Verify pricing page evidence' : '核验价格网页内容',
        badge: p.id ? String(p.id).slice(0, 12) : '',
      };
    case 'web.search':
      return {
        title: isEn ? 'Search public web' : '搜索公开网页信息',
        badge: p.query ? String(p.query).slice(0, 32) : '',
      };
    case 'catalog.list': {
      const chips: string[] = [];
      const rawPub = String(p.publisher_id || '').trim();
      const rawSrc = String(p.source_id || '').trim();
      const rawPrv = String(p.provider_id || '').trim();
      if (rawPub) {
        const pubLabel = resolveSourceLabel(rawPub, lookups, locale) || rawPub;
        chips.push(isEn ? `Vendor: ${pubLabel}` : `厂商：${pubLabel}`);
      }
      if (rawSrc && rawSrc.toLowerCase() !== rawPub.toLowerCase()) {
        const srcLabel = resolveSourceLabel(rawSrc, lookups, locale) || rawSrc;
        chips.push(isEn ? `Source: ${srcLabel}` : `来源：${srcLabel}`);
      }
      if (
        rawPrv &&
        rawPrv.toLowerCase() !== rawPub.toLowerCase() &&
        rawPrv.toLowerCase() !== rawSrc.toLowerCase()
      ) {
        const prvLabel = resolveSourceLabel(rawPrv, lookups, locale) || rawPrv;
        chips.push(isEn ? `Provider: ${prvLabel}` : `提供方：${prvLabel}`);
      }
      if (p.channel_id !== undefined && p.channel_id !== null && String(p.channel_id) !== '') {
        const chLabel = resolveChannelLabel(p.channel_id, p.instance_id, lookups, isEn);
        if (chLabel) chips.push(isEn ? `Channel: ${chLabel}` : `渠道：${chLabel}`);
      }
      const mdl = resolveModelLabel(p.model_id || p.official_id, lookups);
      if (mdl) chips.push(mdl);
      const stLabel = humanizeCatalogStatusLabel(p.status, isEn);
      if (stLabel) chips.push(stLabel);
      if (p.basis === 'official') chips.push(isEn ? 'Official' : '官方价');
      else if (p.basis === 'channel') chips.push(isEn ? 'Channel' : '渠道价');
      else if (p.basis === 'retail') chips.push(isEn ? 'Retail' : '零售价');
      if (p.currency) chips.push(String(p.currency).trim().toUpperCase());
      if (p.configured_only) chips.push(isEn ? 'Active models only' : '仅在用模型');
      if (p.enabled_in_channel !== undefined && !p.configured_only) {
        chips.push(
          p.enabled_in_channel
            ? isEn
              ? 'Enabled'
              : '已启用'
            : isEn
              ? 'Disabled'
              : '未启用',
        );
      }
      if (p.include_stale) chips.push(isEn ? 'Incl. stale' : '含待刷新');
      if (p.include_missing) chips.push(isEn ? 'Incl. missing' : '含远端缺失');
      if (p.q) {
        chips.push(
          isEn ? `Search: ${String(p.q).slice(0, 22)}` : `搜索：${String(p.q).slice(0, 22)}`,
        );
      }
      const offset = Number(p.offset || 0);
      const limit = Number(p.limit || 0);
      if (offset > 0) {
        chips.push(
          limit > 0
            ? isEn
              ? `Items ${offset + 1}–${offset + limit}`
              : `第 ${offset + 1}–${offset + limit} 条`
            : isEn
              ? `Offset ${offset}`
              : `偏移 ${offset}`,
        );
      } else if (limit > 0 && limit !== 50 && chips.length > 0) {
        chips.push(isEn ? `Top ${limit}` : `前 ${limit} 条`);
      }
      if (chips.length === 0) {
        const scope = defaultCatalogScopeBadge(kind, isEn);
        chips.push(
          limit > 0 && limit !== 50
            ? isEn
              ? `${scope} · Top ${limit}`
              : `${scope} · 前 ${limit} 条`
            : scope,
        );
      }
      const kindTitles: Record<string, string> = isEn
        ? {
            sources: 'List price sources',
            models: 'List canonical models',
            prices: 'List model prices',
            offerings: 'List channel offerings',
            channels: 'List site channels',
            mappings: 'List manual mappings',
            'agent-configs': 'List agent configs',
            schedules: 'List sync schedules',
            calendars: 'List holiday calendars',
            decisions: 'List manual decisions',
            settings: 'List policy settings',
            reviews: 'List pending reviews',
            changes: 'List writeback changes',
            instances: 'List connected sites',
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
      return {
        title:
          kindTitles[kind] ||
          (kind
            ? isEn
              ? `Query catalog (${kind})`
              : `查询目录（${kind}）`
            : isEn
              ? 'Query local catalog'
              : '查询本地目录'),
        badge: chips.join(' · '),
      };
    }
    case 'catalog.read': {
      const id = String(p.id || '');
      if (kind === 'sources') {
        return {
          title: isEn ? 'Read price source' : '读取价格源信息',
          badge: resolveSourceLabel(id, lookups, locale),
        };
      }
      if (kind === 'models') {
        return {
          title: isEn ? 'Read model details' : '读取模型详情',
          badge: resolveModelLabel(id, lookups),
        };
      }
      if (kind === 'offerings') {
        return {
          title: isEn ? 'Read channel offering' : '读取渠道模型详情',
          badge: resolveOfferingLabel(id, lookups),
        };
      }
      if (kind === 'channels') {
        return {
          title: isEn ? 'Read site channel' : '读取站点渠道详情',
          badge: resolveChannelLabel(id, p.instance_id, lookups, isEn),
        };
      }
      if (kind === 'mappings') {
        return {
          title: isEn ? 'Read manual mapping' : '读取手动映射详情',
          badge: resolveOfferingLabel(id, lookups) || id.slice(0, 12),
        };
      }
      if (kind === 'agent-configs') {
        return {
          title: isEn ? 'Read agent config' : '读取智能体配置',
          badge: id,
        };
      }
      return { title: isEn ? 'Read catalog record' : '读取目录记录', badge: id.slice(0, 16) };
    }
    case 'catalog.match': {
      const ids = Array.isArray(p.offering_ids) ? p.offering_ids : [];
      return {
        title: p.apply_exact
          ? isEn
            ? 'Auto-align exact model mappings'
            : '自动对齐精确模型映射'
          : isEn
            ? 'Match site channel models'
            : '匹配站点渠道模型',
        badge:
          ids.length > 0
            ? isEn
              ? `${ids.length} offerings`
              : `${ids.length} 个渠道模型`
            : p.configured_only
              ? isEn
                ? 'Active models only'
                : '仅在用模型'
              : '',
      };
    }
    case 'catalog.propose': {
      if (p.type === 'mapping') {
        const off = resolveOfferingLabel(p.offering_id, lookups);
        const mdl = resolveModelLabel(p.model_id, lookups);
        return {
          title: isEn ? 'Propose model identity mapping' : '生成模型关联确认单',
          badge: off && mdl ? `${off} → ${mdl}` : off || mdl,
        };
      }
      if (p.type === 'catalog_upsert') {
        return {
          title: isEn ? 'Propose catalog price update' : '生成目录价格补充确认单',
          badge: p.kind ? String(p.kind) : '',
        };
      }
      return {
        title: isEn ? 'Propose catalog review' : '生成变更确认单',
        badge: '',
      };
    }
    case 'catalog.site_mapping_preview': {
      const routes = Array.isArray(p.routes) ? p.routes : [];
      if (routes.length > 0) {
        const mode = p.keep_original
          ? isEn
            ? 'keep original'
            : '保留原名'
          : isEn
            ? 'replace original'
            : '替换原名';
        const firstAlias = String(routes[0]?.downstream_model || '').trim();
        const badge =
          routes.length === 1 && firstAlias
            ? `→ ${firstAlias} · ${mode}`
            : firstAlias
              ? isEn
                ? `${routes.length} routes (${firstAlias.slice(0, 22)}${firstAlias.length > 22 ? '…' : ''} · ${mode})`
                : `${routes.length} 项路由变更（${firstAlias.slice(0, 22)}${firstAlias.length > 22 ? '…' : ''} 等 · ${mode}）`
              : isEn
                ? `${routes.length} routes · ${mode}`
                : `${routes.length} 项路由变更 · ${mode}`;
        return {
          title: isEn ? 'Preview site route changes' : '生成站点路由变更预览',
          badge,
        };
      }
      return {
        title: isEn ? 'Preview site route changes' : '生成站点路由变更预览',
        badge: '',
      };
    }
    case 'pricing.compile':
      return {
        title: isEn ? 'Compile site billing parameters' : '换算站点计费参数',
        badge: p.model ? String(p.model) : p.price_id ? String(p.price_id).slice(0, 12) : '',
      };
    case 'pricing.quote':
      return {
        title: isEn ? 'Quote model call cost' : '试算模型调用费用',
        badge: resolveModelLabel(p.model_id, lookups),
      };
    case 'pricing.sales_policy':
      return {
        title: isEn ? 'Read site pricing policy' : '读取站点定价规则',
        badge: '',
      };
    case 'pricing.sales_plan':
      return {
        title: isEn ? 'Calculate target pricing plan' : '测算目标价格方案',
        badge:
          Array.isArray(p.rules) && p.rules.length > 0
            ? isEn
              ? `${p.rules.length} pricing rules`
              : `${p.rules.length} 条定价规则`
            : isEn
              ? 'Default markup'
              : '默认加价方案',
      };
    case 'pricing.sales_preview':
      return {
        title: isEn ? 'Preview site price changes' : '生成站点价格变更预览',
        badge:
          Array.isArray(p.rules) && p.rules.length > 0
            ? isEn
              ? `${p.rules.length} pricing rules`
              : `${p.rules.length} 条定价规则`
            : isEn
              ? 'Default markup'
              : '默认加价方案',
      };
    case 'changes.preview':
      return {
        title: isEn ? 'Preview site config changes' : '生成站点配置变更预览',
        badge:
          Array.isArray(p.operations) && p.operations.length > 0
            ? isEn
              ? `${p.operations.length} changes`
              : `${p.operations.length} 项变更`
            : '',
      };
    default:
      return { title: '', badge: '' };
  }
}

function unwrapResultObject(raw: unknown): any {
  if (!raw) return null;
  if (typeof raw === 'string') {
    try {
      const parsed = JSON.parse(raw);
      return parsed?.result ?? parsed;
    } catch {
      return null;
    }
  }
  if (typeof raw === 'object') {
    const obj = raw as Record<string, any>;
    if (Array.isArray(obj.content)) {
      const txt = obj.content
        .map((c: any) => (typeof c?.text === 'string' ? c.text : ''))
        .join('\n');
      if (txt) return unwrapResultObject(txt);
    }
    return obj.result ?? obj;
  }
  return null;
}

export interface PackagedToolPresentation {
  title: string;
  badge: string;
  resultBadge?: string;
  summaryLines: Array<{ label: string; value: string }>;
  errorText?: string;
}

function extractRawToolErrorString(raw: unknown): string {
  if (!raw) return '';
  if (typeof raw === 'string') {
    const trimmed = raw.trim();
    if (!trimmed) return '';
    if (trimmed.startsWith('{')) {
      try {
        return extractRawToolErrorString(JSON.parse(trimmed));
      } catch {
        return trimmed;
      }
    }
    return trimmed;
  }
  if (typeof raw === 'object') {
    const obj = raw as Record<string, any>;
    if (Array.isArray(obj.content)) {
      const inner = obj.content
        .map((c: any) => (typeof c?.text === 'string' ? c.text : ''))
        .filter(Boolean)
        .join('\n');
      if (inner) return extractRawToolErrorString(inner);
    }
    if (obj.error && typeof obj.error === 'object' && typeof obj.error.message === 'string') {
      return obj.error.message.trim();
    }
    if (typeof obj.error === 'string' && obj.error.trim()) {
      return obj.error.trim();
    }
    if (typeof obj.message === 'string' && obj.message.trim()) {
      return obj.message.trim();
    }
  }
  return '';
}

export function normalizeToolErrorHuman(raw: unknown, locale: Locale = getCurrentLocale()): string {
  const isEn = locale === 'en';
  const s = extractRawToolErrorString(raw);
  if (!s) return '';
  const lower = s.toLowerCase();
  if (
    lower.includes('this alias is used by an agent configuration') ||
    s.includes('正被智能体配置') ||
    s.includes('包含当前智能体正在使用的模型')
  ) {
    if (!isEn && s.includes('正被智能体配置')) return s;
    return isEn
      ? 'This outbound model name is currently used by an Agent configuration; switch the Agent model (or keep the original name) before changing this route.'
      : '目标路由包含当前智能体正在使用的模型，请先切换智能体模型（或保留原模型名）后再修改该路由';
  }
  if (lower.includes('task bridge is not configured') || s.includes('桥接未初始化')) {
    return isEn ? 'Internal tool bridge is not initialized.' : '内部工具桥接未初始化';
  }
  if (lower.includes('route mapping did not change') || s === '映射没有变化') {
    return isEn ? 'Route mapping has no changes.' : '映射没有变化';
  }
  if (
    lower.includes('only configured models on this site can be changed') ||
    s === '只能修改当前站点已配置的模型'
  ) {
    return isEn
      ? 'Only enabled models configured on the current site can be modified.'
      : '只能修改当前站点已配置的模型';
  }
  if (
    lower.includes('site mapping changed; sync site models first') ||
    s === '站点映射已变化，请先同步站点模型'
  ) {
    return isEn
      ? 'Remote site mappings have changed; sync site models first.'
      : '站点映射已变化，请先同步站点模型';
  }
  if (lower.includes('resource modified; refresh and retry') || s.includes('数据版本已变更')) {
    return isEn
      ? 'Resource version changed; reload latest state and retry.'
      : '数据版本已变更，请重新读取最新状态后重试';
  }
  if (lower === 'resource not found' || s === '未找到目标记录' || s === '未找到目标资源') {
    return isEn ? 'Target record not found.' : '未找到目标记录';
  }
  return s;
}

function describeCatalogQueryDetail(
  params: Record<string, any> | undefined,
  lookups: AgentLookupMaps | undefined,
  locale: Locale,
): string {
  const isEn = locale === 'en';
  const p = params ?? {};
  const kind = String(p.kind || '');
  const kindLabelMap: Record<string, string> = isEn
    ? {
        sources: 'Official price sources',
        models: 'Canonical models',
        prices: 'Price records',
        offerings: 'Site channel offerings',
        channels: 'Site channels',
        mappings: 'Manual model mappings',
        'agent-configs': 'Agent configurations',
        schedules: 'Sync schedules',
        calendars: 'Holiday calendars',
        decisions: 'Manual decisions',
        settings: 'System settings',
        reviews: 'Pending proposals',
        changes: 'Site writeback records',
        instances: 'Connected sites',
      }
    : {
        sources: '官方价格源目录',
        models: '官方标准模型列表',
        prices: '模型价格记录',
        offerings: '站点渠道模型',
        channels: '站点渠道列表',
        mappings: '手动模型映射',
        'agent-configs': '智能体配置',
        schedules: '定时同步任务',
        calendars: '节假日日历',
        decisions: '人工核定记录',
        settings: '系统策略设置',
        reviews: '待确认变更单',
        changes: '站点写回记录',
        instances: '接入站点列表',
      };
  const parts: string[] = [kindLabelMap[kind] || (kind ? `${kind}` : isEn ? 'Local catalog' : '本地目录')];
  const filters: string[] = [];

  if (p.publisher_id) {
    const pub = resolveSourceLabel(p.publisher_id, lookups, locale) || String(p.publisher_id);
    filters.push(isEn ? `Vendor = ${pub}` : `所属厂商：${pub}`);
  }
  if (p.source_id && String(p.source_id).toLowerCase() !== String(p.publisher_id || '').toLowerCase()) {
    const src = resolveSourceLabel(p.source_id, lookups, locale) || String(p.source_id);
    filters.push(isEn ? `Source = ${src}` : `价格来源：${src}`);
  }
  if (
    p.provider_id &&
    String(p.provider_id).toLowerCase() !== String(p.publisher_id || '').toLowerCase() &&
    String(p.provider_id).toLowerCase() !== String(p.source_id || '').toLowerCase()
  ) {
    const prv = resolveSourceLabel(p.provider_id, lookups, locale) || String(p.provider_id);
    filters.push(isEn ? `Provider = ${prv}` : `提供方：${prv}`);
  }
  if (p.channel_id !== undefined && p.channel_id !== null && String(p.channel_id) !== '') {
    const ch = resolveChannelLabel(p.channel_id, p.instance_id, lookups, isEn);
    filters.push(isEn ? `Channel = ${ch}` : `渠道：${ch}`);
  }
  if (p.model_id || p.official_id) {
    const mdl = resolveModelLabel(p.model_id || p.official_id, lookups) || String(p.official_id || p.model_id);
    filters.push(isEn ? `Model = ${mdl}` : `模型：${mdl}`);
  }
  const st = humanizeCatalogStatusLabel(p.status, isEn);
  if (st) {
    filters.push(isEn ? `Status = ${st}` : `状态：${st}`);
  }
  if (p.basis === 'official') filters.push(isEn ? 'Basis = Official' : '价格基准：官方价');
  else if (p.basis === 'channel') filters.push(isEn ? 'Basis = Channel' : '价格基准：渠道价');
  else if (p.basis === 'retail') filters.push(isEn ? 'Basis = Retail' : '价格基准：零售价');
  if (p.currency) filters.push(isEn ? `Currency = ${String(p.currency).toUpperCase()}` : `币种：${String(p.currency).toUpperCase()}`);
  if (p.configured_only) filters.push(isEn ? 'Active channel models only' : '仅在用渠道模型');
  if (p.enabled_in_channel !== undefined && !p.configured_only) {
    filters.push(
      p.enabled_in_channel
        ? isEn
          ? 'Enabled in channel'
          : '渠道内已启用'
        : isEn
          ? 'Disabled in channel'
          : '渠道内未启用',
    );
  }
  if (p.include_stale) filters.push(isEn ? 'Include stale' : '包含待刷新项');
  if (p.include_missing) filters.push(isEn ? 'Include missing' : '包含远端缺失项');
  if (p.q) filters.push(isEn ? `Keyword "${String(p.q)}"` : `关键词「${String(p.q)}」`);

  const offset = Number(p.offset || 0);
  const limit = Number(p.limit || 0);
  if (filters.length === 0) {
    filters.push(defaultCatalogScopeBadge(kind, isEn));
  }
  if (offset > 0 && limit > 0) {
    filters.push(isEn ? `Range ${offset + 1}–${offset + limit}` : `范围：第 ${offset + 1}–${offset + limit} 条`);
  } else if (limit > 0) {
    filters.push(isEn ? `Limit ${limit}` : `单次上限：${limit} 条`);
  }

  return [...parts, ...filters].join(' · ');
}

function summarizeCatalogResultSamples(
  kind: string,
  items: any[],
  lookups: AgentLookupMaps | undefined,
  locale: Locale,
): string {
  const isEn = locale === 'en';
  if (!Array.isArray(items) || items.length === 0) return '';
  const labels: string[] = [];
  for (const raw of items) {
    if (!raw || typeof raw !== 'object') continue;
    const d = raw.data && typeof raw.data === 'object' ? raw.data : raw;
    let label = '';
    if (kind === 'channels') {
      const cid = d.id ?? raw.id;
      const name = String(d.name || `#${cid}`).trim();
      const disabled = typeof d.status === 'number' && d.status !== 1;
      label = disabled
        ? isEn
          ? `${name} (#${cid}, disabled)`
          : `${name} (#${cid}，未启用)`
        : `${name} (#${cid})`;
    } else if (kind === 'offerings') {
      const ch = resolveChannelLabel(d.channel_id, d.instance_id, lookups, isEn);
      const dm = String(d.downstream_model || d.upstream_model || '').trim();
      label = ch && dm ? `${ch} · ${dm}` : dm;
    } else if (kind === 'models') {
      label = String(d.official_id || d.display_name || raw.id || '').trim();
    } else if (kind === 'sources') {
      label = resolveSourceLabel(raw.id || d.name, lookups, locale) || String(d.name || raw.id || '');
    } else if (kind === 'prices') {
      const mdl = resolveModelLabel(d.model_id, lookups) || '';
      const cur = String(d.currency || '').toUpperCase();
      label = mdl && cur ? `${mdl} (${cur})` : mdl || cur;
    } else if (kind === 'mappings') {
      const off = resolveOfferingLabel(d.offering_id || raw.id, lookups);
      const mdl = resolveModelLabel(d.model_id, lookups);
      label = off && mdl ? `${off} → ${mdl}` : off || mdl;
    } else if (kind === 'agent-configs') {
      const name = String(d.name || raw.id || '').trim();
      const mdl = String(d.model || '').trim();
      label = name && mdl && !name.includes(mdl) ? `${name} (${mdl})` : name || mdl;
    } else if (kind === 'instances') {
      label = String(d.name || raw.id || '').trim();
    }
    if (label && !labels.includes(label)) {
      labels.push(label);
      if (labels.length >= 4) break;
    }
  }
  if (labels.length === 0) return '';
  const joined = labels.join(isEn ? ', ' : '、');
  return items.length > labels.length ? (isEn ? `${joined}, etc.` : `${joined} 等`) : joined;
}

export function presentToolStep(
  step: {
    title?: string;
    capability?: string;
    action?: string;
    display_title?: string;
    argsSummary?: string;
    args_summary?: string;
    resultSummary?: string;
    result_summary?: string;
    resultTotal?: number;
    result_total?: number;
    resultReturned?: number;
    result_returned?: number;
    resultSamples?: string[];
    result_samples?: string[];
    requestPayload?: Record<string, any>;
    params?: Record<string, any>;
    responsePayload?: unknown;
    result_preview?: string;
    status?: string;
    durationMs?: number;
    duration_ms?: number;
    errorMessage?: string;
    error?: string;
  },
  lookups?: AgentLookupMaps,
  locale: Locale = getCurrentLocale(),
): PackagedToolPresentation {
  const isEn = locale === 'en';
  const rawAction =
    step.action ||
    (typeof step.requestPayload?.action === 'string' ? step.requestPayload.action : '') ||
    (step.title && step.title.includes('.') ? step.title : '') ||
    (step.capability && step.capability.includes('.') ? step.capability : '');

  const rawParams =
    step.params ||
    (step.requestPayload?.params && typeof step.requestPayload.params === 'object'
      ? (step.requestPayload.params as Record<string, any>)
      : undefined);

  const computed = summarizeParamsHuman(rawAction, rawParams, lookups, locale);
  const rawDisplayTitle =
    step.display_title && (!isEn || !/[\u4e00-\u9fa5]/.test(step.display_title))
      ? step.display_title
      : '';
  const rawStepTitle =
    step.title &&
    !step.title.includes('.') &&
    step.title !== 'manager' &&
    (!isEn || !/[\u4e00-\u9fa5]/.test(step.title))
      ? step.title
      : '';
  const title =
    computed.title ||
    rawDisplayTitle ||
    rawStepTitle ||
    (isEn ? 'Internal data operation' : '内部数据操作');

  const fallbackBadge = cleanLegacyArgsString(
    step.argsSummary ?? step.args_summary ?? '',
    lookups,
    locale,
  );
  const badge = computed.badge || fallbackBadge;

  const summaryLines: Array<{ label: string; value: string }> = [];
  let resultBadge =
    !isEn && (step.resultSummary || step.result_summary)
      ? String(step.resultSummary || step.result_summary)
      : undefined;

  if (rawAction === 'catalog.list') {
    summaryLines.push({
      label: isEn ? 'Query' : '查询条件',
      value: describeCatalogQueryDetail(rawParams, lookups, locale),
    });
  } else if (rawAction === 'catalog.site_mapping_preview' && rawParams) {
    const routes = Array.isArray(rawParams.routes) ? rawParams.routes : [];
    const keepOrig = Boolean(rawParams.keep_original);
    summaryLines.push({
      label: isEn ? 'Mode' : '改名方式',
      value: keepOrig
        ? isEn
          ? 'Keep original outbound model names alongside new names'
          : '保留原模型名（新旧名称并存）'
        : isEn
          ? 'Replace original outbound model names with canonical names'
          : '替换原模型名（仅保留新名称）',
    });
    if (routes.length > 0) {
      const pairs = routes
        .slice(0, 5)
        .map((r: any) => {
          const fromLabel = resolveOfferingLabel(r?.offering_id, lookups) || String(r?.offering_id || '').slice(0, 10);
          const toAlias = String(r?.downstream_model || '').trim();
          return fromLabel && toAlias ? `${fromLabel} → ${toAlias}` : toAlias || fromLabel;
        })
        .filter(Boolean);
      if (pairs.length > 0) {
        const pairStr = pairs.join(isEn ? ', ' : '；');
        summaryLines.push({
          label: isEn ? 'Routes' : '请求路由',
          value:
            routes.length > pairs.length
              ? isEn
                ? `${pairStr}, etc. (${routes.length} total)`
                : `${pairStr} 等（共 ${routes.length} 条）`
              : pairStr,
        });
      }
    }
  } else if (badge) {
    summaryLines.push({ label: isEn ? 'Target' : '操作对象', value: badge });
  }

  const res = unwrapResultObject(step.responsePayload ?? step.result_preview);
  if (res && typeof res === 'object') {
    if (rawAction === 'source.refresh') {
      const src = resolveSourceLabel(res.source_id, lookups, locale);
      if (src && !badge) summaryLines.push({ label: isEn ? 'Price source' : '价格来源', value: src });
      if (typeof res.normalized_models === 'number') {
        resultBadge = isEn ? `${res.normalized_models} models` : `${res.normalized_models} 个模型`;
        summaryLines.push({
          label: isEn ? 'Fetched' : '抓取结果',
          value: isEn
            ? `Normalized ${res.normalized_models} official models & prices`
            : `已标准化更新 ${res.normalized_models} 个官方模型与价格`,
        });
      }
    } else if (rawAction === 'pricing.exchange_rate') {
      if (res.rate) {
        resultBadge = `1 USD = ${res.rate} CNY`;
        summaryLines.push({
          label: isEn ? 'Exchange rate' : '当前汇率',
          value: `1 ${res.base || 'USD'} = ${res.rate} ${res.quote || 'CNY'}`,
        });
      }
    } else if (rawAction === 'site.pricing') {
      const count =
        typeof res.total_models === 'number'
          ? res.total_models
          : res.models
            ? Object.keys(res.models).length
            : Array.isArray(res.items)
              ? res.items.length
              : 0;
      resultBadge = isEn ? `${count} models` : `共 ${count} 个模型`;
      summaryLines.push({
        label: isEn ? 'Result' : '读取结果',
        value: isEn
          ? `Loaded current pricing for ${count} site models`
          : `已读取站点 ${count} 个模型的当前定价`,
      });
    } else if (rawAction === 'site.sync') {
      if (typeof res.channels_synced === 'number') {
        resultBadge = isEn ? `${res.channels_synced} channels` : `${res.channels_synced} 个渠道`;
        summaryLines.push({
          label: isEn ? 'Synced' : '同步结果',
          value: isEn
            ? `Synced ${res.channels_synced} site channels`
            : `已同步 ${res.channels_synced} 个站点渠道`,
        });
      }
    } else if (rawAction === 'catalog.list') {
      const items = Array.isArray(res.items) ? res.items : [];
      const total = typeof res.total === 'number' ? res.total : items.length;
      if (items.length > 0 && items.length < total) {
        resultBadge = isEn
          ? `${total} matched (${items.length} shown)`
          : `匹配 ${total} 条（返回 ${items.length} 条）`;
      } else {
        resultBadge = isEn ? `${total} ${total === 1 ? 'item' : 'items'}` : `共 ${total} 条`;
      }
      const samples = summarizeCatalogResultSamples(
        String(rawParams?.kind || ''),
        items,
        lookups,
        locale,
      );
      let resultValue = '';
      if (total === 0) {
        resultValue = isEn
          ? '0 matching records under current filters'
          : '共 0 条匹配记录（当前筛选条件下无记录）';
      } else if (items.length > 0 && items.length < total) {
        resultValue = isEn
          ? `Matched ${total} records (returned ${items.length})${samples ? `: ${samples}` : ''}`
          : `共匹配 ${total} 条记录，本次返回 ${items.length} 条${samples ? `：${samples}` : ''}`;
      } else {
        resultValue = isEn
          ? `Found ${total} ${total === 1 ? 'record' : 'records'}${samples ? `: ${samples}` : ''}`
          : `共找到 ${total} 条记录${samples ? `：${samples}` : ''}`;
      }
      summaryLines.push({
        label: isEn ? 'Result' : '查询结果',
        value: resultValue,
      });
    } else if (rawAction === 'catalog.match') {
      const items = Array.isArray(res.items) ? res.items : [];
      const exact = items.filter((x: any) => x?.status === 'exact_unique').length;
      const needs = items.filter((x: any) => x?.status === 'needs_agent').length;
      resultBadge = isEn ? `${exact} exact` : `对齐 ${exact} 项`;
      summaryLines.push({
        label: isEn ? 'Alignment' : '对齐结果',
        value: isEn
          ? `Aligned ${exact} exact models${needs > 0 ? `, ${needs} pending review` : ''}`
          : `精确对齐 ${exact} 个模型${needs > 0 ? `，另有 ${needs} 个需确认关联` : ''}`,
      });
    } else if (rawAction === 'pricing.sales_plan') {
      if (typeof res.ready === 'number') {
        resultBadge = isEn ? `${res.ready} ready` : `就绪 ${res.ready} 项`;
        summaryLines.push({
          label: isEn ? 'Plan result' : '测算结果',
          value: isEn
            ? `Ready for ${res.ready} items${res.blocked ? ` · ${res.blocked} blocked` : ''}`
            : `可生成新价格 ${res.ready} 项${res.blocked ? ` · 待处理 ${res.blocked} 项` : ''}`,
        });
      }
    } else if (
      rawAction === 'pricing.sales_preview' ||
      rawAction === 'changes.preview' ||
      rawAction === 'catalog.site_mapping_preview'
    ) {
      const opsCount = Array.isArray(res?.data?.operations) ? res.data.operations.length : 0;
      if (opsCount > 0) {
        resultBadge = isEn ? `${opsCount} ops staged` : `已生成 ${opsCount} 项变更`;
        summaryLines.push({
          label: isEn ? 'Change preview' : '变更预览',
          value: isEn
            ? `Generated ${opsCount} pending changes — inspect and apply in the card below`
            : `已生成 ${opsCount} 项待确认变更，可在下方卡片查看对比并一键应用`,
        });
      }
    } else if (rawAction === 'catalog.propose') {
      resultBadge = isEn ? 'Proposal staged' : '已生成确认单';
      summaryLines.push({
        label: isEn ? 'Review status' : '确认单状态',
        value: isEn
          ? 'Generated pending review — inspect and apply in the card below'
          : '已生成待确认项，可在下方卡片查看对比并一键应用',
      });
    }
  } else {
    const statTotal = step.resultTotal ?? step.result_total;
    const statReturned = step.resultReturned ?? step.result_returned;
    const statSamples = step.resultSamples ?? step.result_samples ?? [];
    if (rawAction === 'catalog.list' && typeof statTotal === 'number') {
      const ret = typeof statReturned === 'number' ? statReturned : statTotal;
      if (ret > 0 && ret < statTotal) {
        resultBadge = isEn
          ? `${statTotal} matched (${ret} shown)`
          : `匹配 ${statTotal} 条（返回 ${ret} 条）`;
      } else {
        resultBadge = isEn
          ? `${statTotal} ${statTotal === 1 ? 'item' : 'items'}`
          : `共 ${statTotal} 条`;
      }
      const joinedSamples =
        statSamples.length > 0
          ? isEn
            ? statSamples.join(', ') + (ret > statSamples.length ? ', etc.' : '')
            : statSamples.join('、') + (ret > statSamples.length ? ' 等' : '')
          : '';
      let resultValue = '';
      if (statTotal === 0) {
        resultValue = isEn
          ? '0 matching records under current filters'
          : '共 0 条匹配记录（当前筛选条件下无记录）';
      } else if (ret > 0 && ret < statTotal) {
        resultValue = isEn
          ? `Matched ${statTotal} records (returned ${ret})${joinedSamples ? `: ${joinedSamples}` : ''}`
          : `共匹配 ${statTotal} 条记录，本次返回 ${ret} 条${joinedSamples ? `：${joinedSamples}` : ''}`;
      } else {
        resultValue = isEn
          ? `Found ${statTotal} ${statTotal === 1 ? 'record' : 'records'}${joinedSamples ? `: ${joinedSamples}` : ''}`
          : `共找到 ${statTotal} 条记录${joinedSamples ? `：${joinedSamples}` : ''}`;
      }
      summaryLines.push({
        label: isEn ? 'Result' : '查询结果',
        value: resultValue,
      });
    } else if (rawAction === 'site.pricing' && typeof statTotal === 'number') {
      resultBadge = isEn ? `${statTotal} models` : `共 ${statTotal} 个模型`;
      summaryLines.push({
        label: isEn ? 'Result' : '读取结果',
        value: isEn
          ? `Loaded current pricing for ${statTotal} site models`
          : `已读取站点 ${statTotal} 个模型的当前定价`,
      });
    } else if (
      (rawAction === 'pricing.sales_preview' ||
        rawAction === 'changes.preview' ||
        rawAction === 'catalog.site_mapping_preview') &&
      typeof statTotal === 'number' &&
      statTotal > 0
    ) {
      resultBadge = isEn ? `${statTotal} ops staged` : `已生成 ${statTotal} 项变更`;
      summaryLines.push({
        label: isEn ? 'Change preview' : '变更预览',
        value: isEn
          ? `Generated ${statTotal} pending changes — inspect and apply in the card below`
          : `已生成 ${statTotal} 项待确认变更，可在下方卡片查看对比并一键应用`,
      });
    }
  }

  const errorText = normalizeToolErrorHuman(step.errorMessage || step.error, locale);
  if (step.status === 'failed' && errorText) {
    summaryLines.push({
      label: isEn ? 'Reason' : '未通过原因',
      value: errorText,
    });
  }

  const dur = step.durationMs ?? step.duration_ms;
  const st = step.status;
  const statusText =
    st === 'running'
      ? isEn
        ? 'Running'
        : '正在执行'
      : st === 'failed'
        ? isEn
          ? 'Failed'
          : '执行未通过'
        : st === 'cancelled'
          ? isEn
            ? 'Stopped'
            : '已停止'
          : isEn
            ? 'Completed'
            : '执行完成';
  const durLabel =
    dur !== undefined && dur > 0
      ? dur >= 1000
        ? `${(dur / 1000).toFixed(2)}s`
        : `${dur}ms`
      : '';
  summaryLines.push({
    label: isEn ? 'Status' : '执行状态',
    value: durLabel
      ? isEn
        ? `${statusText} (${durLabel})`
        : `${statusText}（耗时 ${durLabel}）`
      : statusText,
  });

  return {
    title,
    badge,
    resultBadge: step.status === 'failed' ? undefined : resultBadge,
    summaryLines,
    errorText: errorText || undefined,
  };
}

export interface PresentedTurnFailure {
  isStopped: boolean;
  code: string;
  message: string;
  upstreamStatus?: number;
}

const TURN_FAILURE_COPY: Record<string, { zh: string; en: string }> = {
  inference_token_invalid: {
    zh: '上游身份验证失败，请补充填入新的推理 Key 或自动创建 PriceMap 推理 Key。',
    en: 'Upstream authentication failed; enter a valid Inference Key or auto-create a PriceMap Inference Key.',
  },
  inference_token_required: {
    zh: '站点尚未配置推理 Key，请先填入推理 Key 或自动创建 PriceMap 推理 Key。',
    en: 'No site Inference Key is configured; enter an Inference Key or auto-create a PriceMap Inference Key.',
  },
  inference_token_routing_suffix: {
    zh: '推理 Key 不应附带渠道后缀（-渠道ID），请使用原始 sk-... 令牌。',
    en: 'Inference Key must not include a -channelId routing suffix; provide the original sk-... token.',
  },
  agent_busy: {
    zh: '智能体正在处理其他请求，请稍后重试。',
    en: 'Another agent turn is already running; try again in a moment.',
  },
  agent_budget_exhausted: {
    zh: '本轮已达到用量预算上限，请新建对话或缩小操作范围。',
    en: 'Turn token or cost budget reached; start a new chat or narrow the request.',
  },
  tool_budget_exhausted: {
    zh: '本轮工具调用次数已达上限，请新建对话或缩小操作范围。',
    en: 'Turn tool-call limit reached; start a new chat or narrow the request.',
  },
  upstream_rate_limited: {
    zh: '上游模型触发限流或额度不足，请稍后重试或切换其他模型。',
    en: 'Upstream rate limit or quota exceeded; retry shortly or switch to another model.',
  },
  context_length_exceeded: {
    zh: '对话上下文超出当前模型上限，请新建对话或切换长上下文模型。',
    en: 'Conversation exceeds the model context window; start a new chat or choose a larger-context model.',
  },
  upstream_timeout: {
    zh: '等待上游模型响应超时，请稍后重试。',
    en: 'Timed out waiting for the upstream model; please try again.',
  },
  upstream_unavailable: {
    zh: '无法连接站点或上游模型通道不可用，请检查站点状态或切换模型。',
    en: 'Upstream site or model channel is unavailable; check site connectivity or switch models.',
  },
  stream_incomplete: {
    zh: '模型响应流意外中断，请重新发送。',
    en: 'The model stream ended before completion; please send again.',
  },
  interrupted: {
    zh: '服务重启导致本轮对话中断，请检查状态后重试。',
    en: 'Turn was interrupted by a service restart; check state before retrying.',
  },
  upstream_rejected: {
    zh: '上游模型拒绝了本次请求，请检查渠道模型配置或切换其他模型。',
    en: 'The upstream model rejected this request; check channel configuration or switch models.',
  },
};

function inferUpstreamHttpStatus(raw: string): number | undefined {
  if (!raw) return undefined;
  const m = raw.match(/(?:^|\b|\()(400|401|402|403|404|408|409|413|422|429|500|502|503|504)(?:\b|:|\))/);
  if (m) {
    const n = Number(m[1]);
    if (n >= 400 && n <= 599) return n;
  }
  return undefined;
}

export function presentTurnFailure(
  input: {
    status?: string;
    errorCode?: string;
    errorText?: string;
    upstreamStatus?: number;
  },
  locale: Locale = getCurrentLocale(),
): PresentedTurnFailure | null {
  const isEn = locale === 'en';
  const rawStatus = String(input.status || '').trim().toLowerCase();
  const rawCode = String(input.errorCode || '').trim();
  const rawText = String(input.errorText || '').trim();
  const lowText = rawText.toLowerCase();

  if (
    rawStatus === 'cancelled' ||
    rawStatus === 'stopped' ||
    rawCode === 'cancelled' ||
    lowText.includes('task cancelled') ||
    lowText === 'request was aborted' ||
    lowText === 'aborted' ||
    rawText === '已停止' ||
    rawText === '任务已取消'
  ) {
    return {
      isStopped: true,
      code: 'cancelled',
      message: isEn ? 'Stopped' : '已停止',
    };
  }

  if (rawStatus === 'completed' || rawStatus === 'done' || rawStatus === 'success' || rawStatus === 'running') {
    return null;
  }
  if (!rawCode && !rawText && rawStatus !== 'failed' && rawStatus !== 'interrupted') {
    return null;
  }

  const upstreamStatus = input.upstreamStatus || inferUpstreamHttpStatus(rawText);
  let code = rawCode;
  if (!code || code === 'upstream_rejected' || code === 'agent_failed') {
    if (
      lowText.includes('invalid token') ||
      lowText.includes('invalid_api_key') ||
      lowText.includes('incorrect api key') ||
      rawText.includes('推理 Key 无效或已过期') ||
      rawText.includes('无效的令牌') ||
      rawText.includes('令牌已过期') ||
      upstreamStatus === 401 ||
      upstreamStatus === 403
    ) {
      code = 'inference_token_invalid';
    } else if (rawText.includes('尚未配置推理 Key') || lowText.includes('inference_token_required')) {
      code = 'inference_token_required';
    } else if (
      upstreamStatus === 429 ||
      lowText.includes('rate limit') ||
      lowText.includes('too many requests') ||
      lowText.includes('quota') ||
      rawText.includes('限流') ||
      rawText.includes('额度')
    ) {
      code = 'upstream_rate_limited';
    } else if (
      lowText.includes('context_length') ||
      lowText.includes('maximum context') ||
      rawText.includes('上下文超出')
    ) {
      code = 'context_length_exceeded';
    } else if (upstreamStatus === 408 || upstreamStatus === 504 || lowText.includes('timeout')) {
      code = 'upstream_timeout';
    } else if (
      upstreamStatus === 502 ||
      upstreamStatus === 503 ||
      lowText.includes('econnrefused') ||
      lowText.includes('unavailable') ||
      lowText.includes('model_not_found') ||
      rawText.includes('无可用渠道')
    ) {
      code = 'upstream_unavailable';
    } else if (
      rawStatus === 'interrupted' ||
      lowText.includes('service restarted') ||
      rawText.includes('服务重启')
    ) {
      code = 'interrupted';
    } else if (
      lowText.includes('model run ended with an error') ||
      lowText.includes('pi exited before agent_settled') ||
      lowText.includes('stream ended')
    ) {
      code = 'stream_incomplete';
    } else if (!code) {
      code = 'upstream_rejected';
    }
  }

  const preset = TURN_FAILURE_COPY[code];
  if (preset) {
    return {
      isStopped: false,
      code,
      message: isEn ? preset.en : preset.zh,
      upstreamStatus,
    };
  }

  // Custom clean message if already human-readable without raw JSON dump
  const strippedPrefix = rawText.replace(/^(?:执行失败[:：]\s*|Execution failed:\s*|模型调用失败[:：]\s*)/i, '').trim();
  const hasRawJson = strippedPrefix.includes('{') && strippedPrefix.includes('}');
  const cleanCustom =
    !hasRawJson && strippedPrefix && (!isEn || !/[\u4e00-\u9fa5]/.test(strippedPrefix))
      ? strippedPrefix
      : isEn
        ? TURN_FAILURE_COPY.upstream_rejected.en
        : TURN_FAILURE_COPY.upstream_rejected.zh;

  return {
    isStopped: false,
    code: code || 'upstream_rejected',
    message: cleanCustom,
    upstreamStatus,
  };
}

function convertRatioCellToUsdText(cell: string): string {
  // Converts "0.149526002572 / 4 / 0.1" (ModelRatio / CompletionRatio / CacheRatio / CreateCacheRatio)
  // into 4 explicit USD columns: "$0.2991 / $1.1962 / $0.0299 / —" (preserving $0 when ratio is 0).
  const parts = cell
    .replace(/`/g, '')
    .split('/')
    .map((s) => s.trim())
    .filter(Boolean);
  if (parts.length < 2 || parts.length > 4) return cell;
  const parsePart = (p: string): number | null => {
    if (p === '—' || p === '-' || p === '未设' || /^(?:unset|none|n\/a)$/i.test(p)) return null;
    const n = Number(p);
    return Number.isFinite(n) && n >= 0 ? n : NaN;
  };
  const nums = parts.map(parsePart);
  if (nums.some((n) => Number.isNaN(n)) || nums[0] === null || nums[1] === null) return cell;

  const inputUsd = nums[0] * 2;
  const outputUsd = inputUsd * nums[1];
  const fmtVal = (usd: number | null): string => {
    if (usd === null) return '—';
    const cleaned = formatCleanRate(String(usd), 4);
    return cleaned === '—' ? '—' : `$${cleaned}`;
  };

  const cacheReadUsd = nums.length >= 3 && nums[2] !== null ? inputUsd * nums[2] : null;
  const cacheWriteUsd = nums.length >= 4 && nums[3] !== null ? inputUsd * nums[3] : null;

  return [
    fmtVal(inputUsd),
    fmtVal(outputUsd),
    fmtVal(cacheReadUsd),
    fmtVal(cacheWriteUsd),
  ].join(' / ');
}

function cleanInlineDeveloperJargon(line: string, locale: Locale = getCurrentLocale()): string {
  const isEn = locale === 'en';
  let s = line;
  // Strip reciprocal usd_per_cny / usd_per_currency technical fragments
  s = s.replace(/[，,\s]*`?usd_per_(?:cny|currency)\s*=\s*[0-9.]+`?/gi, '');
  s = s.replace(/\(\s*`?usd_per_(?:cny|currency)\s*=\s*[0-9.]+`?\s*\)/gi, '');
  // Strip raw exchange rate API source timestamps like （open.er-api.com，2026-11-11T18:45Z）
  s = s.replace(/[（(]\s*open\.er-api\.com[^）)]*[）)]/gi, '');
  // Humanize basis / provider codes in tables and prose
  s = s.replace(
    /`?channel\s*·\s*siliconflow`?/gi,
    isEn ? 'SiliconFlow channel price' : '硅基流动渠道价',
  );
  s = s.replace(
    /`?channel\s*·\s*alibaba-qwen`?/gi,
    isEn ? 'Alibaba Bailian channel price' : '阿里百炼渠道价',
  );
  s = s.replace(
    /`?channel\s*·\s*bytedance-ark`?/gi,
    isEn ? 'Volcengine Ark channel price' : '火山方舟渠道价',
  );
  s = s.replace(/`?official\s*·\s*([a-z0-9-]+)`?/gi, (_, v) =>
    isEn
      ? `${resolveSourceLabel(v, undefined, locale)} official price`
      : `${resolveSourceLabel(v, undefined, locale)} 官方价`,
  );
  s = s.replace(/`?basis\s*=\s*"?channel"?`?/gi, isEn ? 'Channel quote' : '渠道报价');
  s = s.replace(/`?basis\s*=\s*"?official"?`?/gi, isEn ? 'Official direct price' : '官方直连价');
  s = s.replace(/`?basis\s*=\s*"?retail"?`?/gi, isEn ? 'Site retail price' : '站点售价');
  s = s.replace(/`?tiered_expr`?/gi, isEn ? 'Tiered billing' : '分时计费');
  s = s.replace(/`?mode\s*=\s*"?keep"?`?/gi, isEn ? 'Keep current price' : '保持现价');
  s = s.replace(/\bset\s+`?keep`?/gi, isEn ? 'Keep current price' : '保持现价');
  s = s.replace(/改为\s*`?keep`?/gi, '改为保持现价');
  s = s.replace(/`?status\s*=\s*2`?\s*(?=[（(](?:未启用|已禁用|disabled|inactive))/gi, '');
  s = s.replace(/`?status\s*=\s*1`?\s*(?=[（(](?:已启用|启用|enabled|active))/gi, '');
  s = s.replace(/[，,]?\s*`?status\s*=\s*2`?/gi, isEn ? ' (Disabled)' : '（已禁用）');
  s = s.replace(/[，,]?\s*`?status\s*=\s*1`?/gi, isEn ? ' (Enabled)' : '（已启用）');
  s = s.replace(/`?default:(\d+)`?/gi, '#$1');
  s = s.replace(
    /`?catalog\.site_mapping_preview`?/gi,
    isEn ? 'Route change preview' : '路由变更预览',
  );
  s = s.replace(/`?pricing\.sales_preview`?/gi, isEn ? 'Price change preview' : '价格变更预览');
  s = s.replace(
    /`?pricing\.sales_plan`?/gi,
    isEn ? 'Pricing plan calculation' : '价格方案测算',
  );
  s = s.replace(/`?catalog\.propose`?/gi, isEn ? 'Submit review proposal' : '提交变更确认');
  s = s.replace(/`?catalog\.match`?/gi, isEn ? 'Auto-align model mappings' : '自动对齐模型映射');
  s = s.replace(/`?source\.refresh`?/gi, isEn ? 'Fetch official prices' : '抓取官方价格');
  s = s.replace(/`?channel\s+model_mapping`?/gi, isEn ? 'Channel model mapping' : '渠道模型映射');
  s = s.replace(/`?usd_per_(?:cny|currency)`?/gi, isEn ? 'live exchange rate' : '实时汇率');
  s = s.replace(/(不是|当成|当作)\s*`?official`?/gi, '$1官方直连价');
  s = s.replace(/`?legacy`?\s*比率/gi, '基础倍率模式');
  s = s.replace(/`?expression`?\s*适配器/gi, '表达式计费模式');
  s = s.replace(/`?model_pricing`?/gi, isEn ? 'model pricing' : '模型价格');
  s = s.replace(/`?channel_mapping`?/gi, isEn ? 'channel mapping' : '渠道映射');
  s = s.replace(/`?channel_models`?/gi, isEn ? 'channel model list' : '渠道模型列表');
  if (!isEn) {
    s = s.replace(/\boffering\b/gi, '渠道模型');
  }
  s = s.replace(/标记为\s*`?inactive`?/gi, '标记为未启用');
  // Strip raw change hex references like "按 change cfa8759e… 的"
  if (isEn) {
    s = s.replace(/\bchange\s+`?[0-9a-f]{6,}[….]*`?/gi, 'this change preview');
  } else {
    s = s.replace(/change\s+`?[0-9a-f]{6,}[….]*`?\s*的?/gi, '本次变更预览的');
  }
  // Humanize raw reciprocal multiplier notes like "× 0.149526" into "按实时汇率折算"
  s = s.replace(/[×*x]\s*0\.1[345]\d{3,}/g, isEn ? '÷ live FX rate' : '÷ 实时汇率');
  return s;
}

/**
 * Cleans developer plumbing, internal hashes, and raw ratio columns from assistant Markdown
 * so users always see concise, human-friendly business content.
 */
export function humanizeAssistantMarkdown(
  markdown: string,
  options?: { hasChangeCard?: boolean; locale?: Locale },
): string {
  if (!markdown) return '';
  const locale = options?.locale ?? getCurrentLocale();
  const isEn = locale === 'en';
  const rawLines = markdown.split('\n');
  const out: string[] = [];
  const hasCard = Boolean(options?.hasChangeCard);

  let i = 0;
  while (i < rawLines.length) {
    const trimmed = rawLines[i].trim();

    // Detect "一、预览单基本信息" or English equivalent heading followed by metadata table when we already render the visual Change Card
    if (
      hasCard &&
      (/^#{1,4}\s*(?:[一二三四1-9]+[、.\s]*)?预览单基本信息\s*$/.test(trimmed) ||
        /^#{1,4}\s*(?:\d+[.\s]*)?(?:Preview|Change)\s+(?:Summary|Metadata|Overview|Basic\s+Info)\s*$/i.test(
          trimmed,
        ))
    ) {
      i += 1;
      let rateLine = '';
      while (i < rawLines.length) {
        const nextTrim = rawLines[i].trim();
        if (/^#{1,4}\s+/.test(nextTrim)) break;
        if (
          nextTrim.startsWith('|') &&
          (nextTrim.includes('汇率') || /exchange\s*rate|\bfx\b/i.test(nextTrim))
        ) {
          const cells = nextTrim
            .replace(/^\|/, '')
            .replace(/\|$/, '')
            .split('|')
            .map((c) => c.trim());
          if (cells[1]) {
            rateLine = cleanInlineDeveloperJargon(cells[1], locale);
          }
        }
        i += 1;
      }
      if (rateLine) {
        out.push(isEn ? `**Exchange Rate**: ${rateLine}` : `**换算汇率**：${rateLine}`);
        out.push('');
      }
      continue;
    }

    // Detect pipe tables to clean internal metadata rows or raw ModelRatio columns
    if (trimmed.startsWith('|')) {
      const tableBlock: string[] = [];
      while (i < rawLines.length && rawLines[i].trim().startsWith('|')) {
        tableBlock.push(rawLines[i]);
        i += 1;
      }
      const parsedRows = tableBlock.map((row) =>
        row
          .trim()
          .replace(/^\|/, '')
          .replace(/\|$/, '')
          .split('|')
          .map((c) => c.trim()),
      );
      if (parsedRows.length >= 2) {
        const head = parsedRows[0];
        // Case 1: Key-Value metadata table (项目 | 值 or Item | Value)
        if (
          head.length === 2 &&
          /^(项目|字段|属性|参数|item|field|property|parameter)$/i.test(head[0])
        ) {
          const keptRows: string[][] = [];
          for (let r = 1; r < parsedRows.length; r++) {
            const cells = parsedRows[r];
            if (cells.every((c) => /^:?-{2,}:?$/.test(c))) {
              keptRows.push(cells);
              continue;
            }
            const key = (cells[0] || '').replace(/`/g, '').trim();
            if (
              /^(change\s*_?id|review\s*_?id|model\s*_?id|offering\s*_?id|price\s*_?id|instance\s*_?id|适配器|adapter|版本|version|instance_version)$/i.test(
                key,
              )
            ) {
              continue;
            }
            let val = cleanInlineDeveloperJargon(cells[1] || '', locale);
            if (key === '状态' || /^status$/i.test(key)) {
              val =
                val
                  .replace(/`?previewed`?\s*[（(]?`?pending`?[，,\s]*([^）)]*)[）)]?/gi, '$1')
                  .trim() || (isEn ? 'Pending confirmation' : '待确认');
            } else if (key === '实例' || key === '站点' || /^(instance|site)$/i.test(key)) {
              val = val
                .replace(/`?default`?\s*(?:→|->)\s*/gi, '')
                .replace(/[（(]\s*instance_version[^）)]*[）)]/gi, '')
                .trim();
            } else if (key === '倍率' || /^(markup|multiplier)$/i.test(key)) {
              val = val.replace(/[（(]\s*markup\s+multiplier=[^）)]*[）)]/gi, '').trim();
            }
            const nextKey =
              key === '实例'
                ? isEn
                  ? 'Target Site'
                  : '目标站点'
                : /^instance$/i.test(key)
                  ? 'Target Site'
                  : key;
            keptRows.push([nextKey, val]);
          }
          const dataRowCount = keptRows.filter((r) => !r.every((c) => /^:?-{2,}:?$/.test(c))).length;
          if (dataRowCount > 0) {
            out.push(`| ${head.join(' | ')} |`);
            for (const kr of keptRows) {
              out.push(`| ${kr.join(' | ')} |`);
            }
          }
          continue;
        }

        // Case 2: Detail table containing a "ModelRatio" column
        const ratioColIdx = head.findIndex((h) => /ModelRatio/i.test(h));
        const newHead = head.map((h, idx) =>
          idx === ratioColIdx
            ? isEn
              ? 'Target Site Price ($/1M In·Out·CR·CW)'
              : '变更后站点价 ($/1M 输入·输出·缓存读·缓存写)'
            : cleanInlineDeveloperJargon(h, locale),
        );
        out.push(`| ${newHead.join(' | ')} |`);
        for (let r = 1; r < parsedRows.length; r++) {
          const cells = parsedRows[r];
          if (cells.every((c) => /^:?-{2,}:?$/.test(c))) {
            out.push(`| ${cells.join(' | ')} |`);
            continue;
          }
          const cleanedCells = cells.map((c, idx) =>
            idx === ratioColIdx ? convertRatioCellToUsdText(c) : cleanInlineDeveloperJargon(c, locale),
          );
          out.push(`| ${cleanedCells.join(' | ')} |`);
        }
        continue;
      }
      for (const rawT of tableBlock) {
        out.push(cleanInlineDeveloperJargon(rawT, locale));
      }
      continue;
    }

    out.push(cleanInlineDeveloperJargon(rawLines[i], locale));
    i += 1;
  }

  return out.join('\n').replace(/\n{3,}/g, '\n\n').trim();
}
