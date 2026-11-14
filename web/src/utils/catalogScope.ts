import type { ModelData, PriceData, Resource, SourceData } from '../types/api';

export type CatalogViewScope = 'official' | 'channel';

/**
 * Canonical display order of price sources (matching Official Price Sources page:
 * OpenAI -> Anthropic -> Google -> DeepSeek -> xAI -> Qwen -> Zhipu -> Kimi -> ...).
 */
export const SOURCE_POPULARITY_ORDER: readonly string[] = [
  'openai',
  'anthropic',
  'google-gemini',
  'deepseek',
  'xai',
  'alibaba-qwen',
  'zhipu',
  'moonshot-kimi',
  'minimax-cn',
  'bytedance-ark',
  'openrouter',
  'siliconflow',
  'mistral',
  'meta',
  'microsoft',
  'nvidia',
  'amazon-nova',
  'aws-bedrock',
  'microsoft-foundry',
  'google-cloud-model-garden',
  'tencent-hunyuan',
  'stepfun',
  'baidu-qianfan',
  'cohere',
  'groq',
  'together-ai',
  'fireworks-ai',
  'perplexity',
  'black-forest-labs',
  'elevenlabs',
  'kling',
  'runway',
  'luma',
  'stability-ai',
  'iflytek-spark',
  'sensetime-sensenova',
  'baichuan',
  '01-ai',
  'xiaomi-mimo',
  'meituan-longcat',
  'huawei-pangu',
  'ant-ling',
  'shanghai-ai-lab-internlm',
  'modelbest-openbmb',
  'china-telecom-teleai',
  'baai',
  'kunlun-skywork',
  'qihoo360',
  'netease-youdao',
  'nex-agi',
  'ai21',
  'writer',
  'inception',
  'ibm',
  'allenai',
  'lg-exaone',
  'naver-clova',
  'upstage',
  'arcee',
  'liquid-ai',
  'nous-research',
  'tii-falcon',
  'thinkingmachines',
  'reflection',
  'essential-ai',
  'recraft',
  'ideogram',
  'vidu',
  'pixverse',
  'pika',
  'cartesia',
  'deepgram',
  'assemblyai',
  'jina-ai',
  'voyage-ai',
  'cerebras',
  'deepinfra',
  'novita',
  'hugging-face-inference',
  'replicate',
  'fal-ai',
  'nebius-token-factory',
  'sambanova',
  'mixedbread',
  'nomic',
];

const SOURCE_POPULARITY_RANK = new Map<string, number>(
  SOURCE_POPULARITY_ORDER.map((id, idx) => [id, idx]),
);

export function getSourceOrderRank(sourceId?: string | null): number {
  if (!sourceId) return 9999;
  return SOURCE_POPULARITY_RANK.get(sourceId.trim()) ?? 9999;
}

export function compareSourceOrder(aId: string, bId: string): number {
  const rankA = getSourceOrderRank(aId);
  const rankB = getSourceOrderRank(bId);
  if (rankA !== rankB) return rankA - rankB;
  return aId.localeCompare(bId);
}

export function normalizeReleaseSortKey(raw?: string | null): string {
  const s = (raw || '').trim();
  if (!s) return '';
  if (/^\d{4}-\d{2}-\d{2}$/.test(s)) return s;
  if (/^\d{4}-\d{2}$/.test(s)) return `${s}-00`;
  return '';
}

export function compareReleaseDateDesc(a?: string | null, b?: string | null): number {
  const ka = normalizeReleaseSortKey(a);
  const kb = normalizeReleaseSortKey(b);
  if (!ka && !kb) return 0;
  if (!ka) return 1;
  if (!kb) return -1;
  return kb.localeCompare(ka);
}

export const PURE_AGGREGATOR_SOURCE_IDS = new Set<string>([
  'openrouter',
  'siliconflow',
  'deepinfra',
  'novita',
  'nebius-token-factory',
  'together-ai',
  'fireworks-ai',
  'sambanova',
  'groq',
  'cerebras',
]);

export function isPureAggregatorSource(
  sourceId?: string | null,
  sourceData?: SourceData | null,
): boolean {
  if (sourceData?.source_role === 'aggregator') return true;
  if (sourceData?.source_role === 'official') {
    return PURE_AGGREGATOR_SOURCE_IDS.has((sourceId || '').trim().toLowerCase());
  }
  const normalized = (sourceId || '').trim().toLowerCase();
  return Boolean(normalized && PURE_AGGREGATOR_SOURCE_IDS.has(normalized));
}

export function isOfficialPriceRecord(
  price: PriceData,
  model?: ModelData | null,
  sourceData?: SourceData | null,
): boolean {
  const srcId = price.source_id || price.provider_id || model?.source_id || '';
  if (isPureAggregatorSource(srcId, sourceData)) return false;
  return (price.basis || 'official') === 'official';
}

export function isChannelPriceRecord(
  price: PriceData,
  model?: ModelData | null,
  sourceData?: SourceData | null,
): boolean {
  const srcId = price.source_id || price.provider_id || model?.source_id || '';
  if (isPureAggregatorSource(srcId, sourceData)) return true;
  return price.basis === 'channel';
}

export function buildChannelOnlyModelSet(prices: Resource<PriceData>[]): Set<string> {
  const hasOfficial = new Set<string>();
  const hasChannel = new Set<string>();
  for (const p of prices) {
    const mid = (p.data.model_id || '').trim();
    if (!mid) continue;
    if (isOfficialPriceRecord(p.data)) {
      hasOfficial.add(mid);
    } else if (isChannelPriceRecord(p.data)) {
      hasChannel.add(mid);
    }
  }
  const out = new Set<string>();
  for (const mid of hasChannel) {
    if (!hasOfficial.has(mid)) {
      out.add(mid);
    }
  }
  return out;
}

export function isChannelReferenceModel(
  model: Resource<ModelData>,
  channelOnlyModelIds?: Set<string>,
): boolean {
  const src = (model.data.source_id || '').trim();
  if (isPureAggregatorSource(src)) return true;
  if (model.data.identity_status === 'provider_id_only') return true;
  if (model.data.basis === 'channel') return true;
  if (model.data.basis === 'official') return false;
  if (channelOnlyModelIds?.has(model.id)) return true;
  const origin = model.data.origin || '';
  if (origin === 'collector' || origin === 'bundled_baseline') {
    const pub = (model.data.publisher_id || '').trim();
    if (src && pub && src !== pub && !(src === 'arcee' && pub === 'arcee')) {
      return true;
    }
  }
  return false;
}
