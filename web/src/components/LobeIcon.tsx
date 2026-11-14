import React from 'react';

// Direct imports of authentic brand SVG components from @lobehub/icons
import OpenAI from '@lobehub/icons/es/OpenAI/components/Mono.mjs';
import Claude from '@lobehub/icons/es/Claude/components/Color.mjs';
import Gemini from '@lobehub/icons/es/Gemini/components/Color.mjs';
import Gemma from '@lobehub/icons/es/Gemma/components/Color.mjs';
import DeepSeek from '@lobehub/icons/es/DeepSeek/components/Color.mjs';
import Grok from '@lobehub/icons/es/Grok/components/Mono.mjs';
import Qwen from '@lobehub/icons/es/Qwen/components/Color.mjs';
import Zhipu from '@lobehub/icons/es/Zhipu/components/Color.mjs';
import Kimi from '@lobehub/icons/es/Kimi/components/Color.mjs';
import Minimax from '@lobehub/icons/es/Minimax/components/Color.mjs';
import Doubao from '@lobehub/icons/es/Doubao/components/Color.mjs';
import Hunyuan from '@lobehub/icons/es/Hunyuan/components/Color.mjs';
import Stepfun from '@lobehub/icons/es/Stepfun/components/Mono.mjs';
import Wenxin from '@lobehub/icons/es/Wenxin/components/Color.mjs';
import Spark from '@lobehub/icons/es/Spark/components/Color.mjs';
import Baichuan from '@lobehub/icons/es/Baichuan/components/Color.mjs';
import AntGroup from '@lobehub/icons/es/AntGroup/components/Color.mjs';
import XiaomiMiMo from '@lobehub/icons/es/XiaomiMiMo/components/Mono.mjs';
import LongCat from '@lobehub/icons/es/LongCat/components/Color.mjs';
import Mistral from '@lobehub/icons/es/Mistral/components/Color.mjs';
import Cohere from '@lobehub/icons/es/Cohere/components/Color.mjs';
import Ai21 from '@lobehub/icons/es/Ai21/components/BrandColor.mjs';
import Upstage from '@lobehub/icons/es/Upstage/components/Color.mjs';
import Together from '@lobehub/icons/es/Together/components/Color.mjs';
import Fireworks from '@lobehub/icons/es/Fireworks/components/Color.mjs';
import SiliconCloud from '@lobehub/icons/es/SiliconCloud/components/Color.mjs';
import DeepInfra from '@lobehub/icons/es/DeepInfra/components/Color.mjs';
import Novita from '@lobehub/icons/es/Novita/components/Color.mjs';
import OpenRouter from '@lobehub/icons/es/OpenRouter/components/Color.mjs';
import Nebius from '@lobehub/icons/es/Nebius/components/Mono.mjs';
import SambaNova from '@lobehub/icons/es/SambaNova/components/Color.mjs';
import Voyage from '@lobehub/icons/es/Voyage/components/Color.mjs';
import Arcee from '@lobehub/icons/es/Arcee/components/Color.mjs';
import Meta from '@lobehub/icons/es/Meta/components/Color.mjs';
import Nvidia from '@lobehub/icons/es/Nvidia/components/Color.mjs';
import Microsoft from '@lobehub/icons/es/Microsoft/components/Color.mjs';
import Aws from '@lobehub/icons/es/Aws/components/Color.mjs';
import Bedrock from '@lobehub/icons/es/Bedrock/components/Color.mjs';
import Perplexity from '@lobehub/icons/es/Perplexity/components/Color.mjs';
import Inception from '@lobehub/icons/es/Inception/components/Mono.mjs';
import BAAI from '@lobehub/icons/es/BAAI/components/Mono.mjs';
import IBM from '@lobehub/icons/es/IBM/components/Mono.mjs';
import InternLM from '@lobehub/icons/es/InternLM/components/Color.mjs';
import AionLabs from '@lobehub/icons/es/AionLabs/components/Color.mjs';
import Liquid from '@lobehub/icons/es/Liquid/components/Mono.mjs';
import Morph from '@lobehub/icons/es/Morph/components/Color.mjs';
import NousResearch from '@lobehub/icons/es/NousResearch/components/Mono.mjs';
import Perceptron from '@lobehub/icons/es/Perceptron/components/Mono.mjs';
import Reka from '@lobehub/icons/es/Reka/components/Mono.mjs';
import Relace from '@lobehub/icons/es/Relace/components/Mono.mjs';
import Sakana from '@lobehub/icons/es/Sakana/components/Color.mjs';

export interface LobeIconProps {
  name?: string;
  modelId?: string;
  size?: number;
  hideIfUnknown?: boolean;
  className?: string;
  style?: React.CSSProperties;
}

type SvgComponent = React.ComponentType<{ size?: number | string; style?: React.CSSProperties; className?: string }>;

interface BrandEntry {
  comp: SvgComponent;
  color?: string;
}

const BRAND_ENTRIES: Record<string, BrandEntry> = {
  openai: { comp: OpenAI, color: '#10a37f' },
  anthropic: { comp: Claude },
  claude: { comp: Claude },
  'google-gemini': { comp: Gemini },
  gemini: { comp: Gemini },
  google: { comp: Gemini },
  gemma: { comp: Gemma },
  deepseek: { comp: DeepSeek },
  'deepseek-ai': { comp: DeepSeek },
  xai: { comp: Grok, color: 'var(--fg)' },
  'x-ai': { comp: Grok, color: 'var(--fg)' },
  grok: { comp: Grok, color: 'var(--fg)' },
  'alibaba-qwen': { comp: Qwen },
  alibaba: { comp: Qwen },
  qwen: { comp: Qwen },
  zhipu: { comp: Zhipu },
  'z-ai': { comp: Zhipu },
  'zai-org': { comp: Zhipu },
  thudm: { comp: Zhipu },
  glm: { comp: Zhipu },
  'moonshot-kimi': { comp: Kimi },
  moonshotai: { comp: Kimi },
  moonshot: { comp: Kimi },
  kimi: { comp: Kimi },
  'minimax-cn': { comp: Minimax },
  minimax: { comp: Minimax },
  'bytedance-ark': { comp: Doubao },
  'bytedance-seed': { comp: Doubao },
  bytedance: { comp: Doubao },
  doubao: { comp: Doubao },
  'tencent-hunyuan': { comp: Hunyuan },
  tencent: { comp: Hunyuan },
  hunyuan: { comp: Hunyuan },
  stepfun: { comp: Stepfun, color: '#0052d9' },
  'stepfun-ai': { comp: Stepfun, color: '#0052d9' },
  'baidu-qianfan': { comp: Wenxin },
  baidu: { comp: Wenxin },
  paddlepaddle: { comp: Wenxin },
  wenxin: { comp: Wenxin },
  qianfan: { comp: Wenxin },
  'iflytek-spark': { comp: Spark },
  spark: { comp: Spark },
  baichuan: { comp: Baichuan },
  'ant-ling': { comp: AntGroup },
  inclusionai: { comp: AntGroup },
  ling: { comp: AntGroup },
  'xiaomi-mimo': { comp: XiaomiMiMo, color: '#ff6900' },
  xiaomi: { comp: XiaomiMiMo, color: '#ff6900' },
  mimo: { comp: XiaomiMiMo, color: '#ff6900' },
  'meituan-longcat': { comp: LongCat },
  meituan: { comp: LongCat },
  longcat: { comp: LongCat },
  mistral: { comp: Mistral },
  mistralai: { comp: Mistral },
  cohere: { comp: Cohere },
  ai21: { comp: Ai21 },
  upstage: { comp: Upstage },
  'together-ai': { comp: Together },
  together: { comp: Together },
  'fireworks-ai': { comp: Fireworks },
  fireworks: { comp: Fireworks },
  siliconflow: { comp: SiliconCloud },
  silicon: { comp: SiliconCloud },
  deepinfra: { comp: DeepInfra },
  novita: { comp: Novita },
  openrouter: { comp: OpenRouter },
  'nebius-token-factory': { comp: Nebius, color: '#2563eb' },
  nebius: { comp: Nebius, color: '#2563eb' },
  sambanova: { comp: SambaNova },
  'voyage-ai': { comp: Voyage },
  voyageai: { comp: Voyage },
  voyage: { comp: Voyage },
  arcee: { comp: Arcee },
  'arcee-ai': { comp: Arcee },
  meta: { comp: Meta },
  'meta-llama': { comp: Meta },
  nvidia: { comp: Nvidia },
  microsoft: { comp: Microsoft },
  amazon: { comp: Aws },
  'amazon-nova': { comp: Aws },
  'aws-bedrock': { comp: Bedrock },
  perplexity: { comp: Perplexity },
  inception: { comp: Inception, color: 'var(--fg)' },
  baai: { comp: BAAI, color: 'var(--fg)' },
  ibm: { comp: IBM, color: '#3b82f6' },
  'ibm-granite': { comp: IBM, color: '#3b82f6' },
  internlm: { comp: InternLM },
  'aion-labs': { comp: AionLabs },
  aionlabs: { comp: AionLabs },
  liquid: { comp: Liquid, color: 'var(--fg)' },
  'liquid-ai': { comp: Liquid, color: 'var(--fg)' },
  morph: { comp: Morph },
  nousresearch: { comp: NousResearch, color: 'var(--fg)' },
  'nous-research': { comp: NousResearch, color: 'var(--fg)' },
  perceptron: { comp: Perceptron, color: 'var(--fg)' },
  rekaai: { comp: Reka, color: 'var(--fg)' },
  reka: { comp: Reka, color: 'var(--fg)' },
  relace: { comp: Relace, color: 'var(--fg)' },
  sakana: { comp: Sakana },
};

function inferFromModelSlug(rawModel?: string): string | null {
  if (!rawModel) return null;
  let clean = rawModel.trim().toLowerCase();
  if (!clean || clean === 'unknown') return null;

  clean = clean.replace(/^accounts\/fireworks\/models\//, '').replace(/^pro\//, '').replace(/^lora\//, '');
  const slashIdx = clean.indexOf('/');
  if (slashIdx > 0) {
    const org = clean.slice(0, slashIdx);
    if (BRAND_ENTRIES[org]) return org;
  }

  const slug = clean.includes('/') ? clean.slice(clean.lastIndexOf('/') + 1) : clean;
  if (slug.startsWith('deepseek')) return 'deepseek';
  if (slug.startsWith('qwen') || slug.startsWith('qwq') || slug.startsWith('qvq') || slug.startsWith('tongyi')) return 'alibaba-qwen';
  if (slug.startsWith('glm') || slug.startsWith('zai-glm') || slug.startsWith('z-ai-') || slug.startsWith('chatglm') || slug.startsWith('codegeex') || slug.startsWith('cogview')) return 'zhipu';
  if (slug.startsWith('kimi') || slug.startsWith('moonshot')) return 'moonshot-kimi';
  if (slug.startsWith('claude')) return 'anthropic';
  if (
    slug.startsWith('gpt-') ||
    slug.startsWith('chatgpt') ||
    slug === 'chat-latest' ||
    /^o[134](-|$)/.test(slug) ||
    slug.startsWith('text-embedding-3-') ||
    slug.startsWith('text-embedding-ada') ||
    slug.startsWith('omni-moderation') ||
    slug.startsWith('computer-use')
  ) {
    return 'openai';
  }
  if (slug.startsWith('gemma')) return 'gemma';
  if (slug.startsWith('gemini')) return 'google-gemini';
  if (
    slug.startsWith('mistral') ||
    slug.startsWith('ministral') ||
    slug.startsWith('codestral') ||
    slug.startsWith('pixtral') ||
    slug.startsWith('voxtral') ||
    slug.startsWith('devstral') ||
    slug.startsWith('magistral')
  ) {
    return 'mistral';
  }
  if (slug.startsWith('minimax') || slug.startsWith('abab') || slug.startsWith('xminimax') || slug.startsWith('embo-')) return 'minimax-cn';
  if (slug.startsWith('doubao') || slug.startsWith('seed-') || slug.startsWith('skylark')) return 'bytedance-ark';
  if (slug.startsWith('hunyuan') || slug.startsWith('hy-') || slug.startsWith('hy3') || slug.startsWith('hy4')) return 'tencent-hunyuan';
  if (slug.startsWith('step-') || slug.startsWith('stepaudio') || slug.startsWith('stepfun')) return 'stepfun';
  if (slug.startsWith('ernie') || slug.startsWith('qianfan') || slug.startsWith('tao-') || slug.startsWith('paddle')) return 'baidu-qianfan';
  if (slug.startsWith('spark')) return 'iflytek-spark';
  if (slug.startsWith('baichuan')) return 'baichuan';
  if (slug.startsWith('ling-') || slug.startsWith('ring-') || slug.startsWith('ming-')) return 'ant-ling';
  if (slug.startsWith('mimo')) return 'xiaomi-mimo';
  if (slug.startsWith('longcat')) return 'meituan-longcat';
  if (slug.startsWith('command') || slug.startsWith('c4ai-aya') || slug.startsWith('aya-') || slug.startsWith('rerank-v')) return 'cohere';
  if (slug.startsWith('jamba')) return 'ai21';
  if (slug.startsWith('solar')) return 'upstage';
  if (slug.startsWith('grok')) return 'xai';
  if (slug.startsWith('voyage')) return 'voyage-ai';
  if (slug.startsWith('trinity') || slug.startsWith('arcee') || slug.startsWith('virtuoso') || slug.startsWith('maestro')) return 'arcee';
  if (slug.startsWith('llama') || slug.startsWith('meta-llama') || slug.startsWith('muse-')) return 'meta';
  if (slug.startsWith('nemotron') || slug.startsWith('nvidia')) return 'nvidia';
  if (slug.startsWith('phi-') || slug.startsWith('wizardlm')) return 'microsoft';
  if (slug.startsWith('nova-') || slug.startsWith('amazon.nova') || slug.startsWith('amazon-nova')) return 'amazon-nova';
  if (slug.startsWith('sonar') || slug.startsWith('pplx-')) return 'perplexity';
  if (slug.startsWith('mercury-')) return 'inception';
  if (slug.startsWith('palmyra-')) return 'writer';
  if (slug.startsWith('bge-')) return 'baai';
  if (slug.startsWith('granite')) return 'ibm';
  if (slug.startsWith('internlm')) return 'internlm';
  if (slug.startsWith('lfm')) return 'liquid';
  if (slug.startsWith('hermes')) return 'nousresearch';
  if (slug.startsWith('reka')) return 'rekaai';
  if (slug.startsWith('aion')) return 'aion-labs';
  if (slug.startsWith('morph')) return 'morph';
  if (slug.startsWith('relace')) return 'relace';
  if (slug.startsWith('isaac')) return 'perceptron';
  if (slug === 'ember-1') return 'fireworks-ai';
  return null;
}

const CHINESE_BRAND_KEYWORDS: readonly [string, string][] = [
  ['硅基', 'siliconflow'],
  ['火山', 'bytedance-ark'],
  ['豆包', 'bytedance-ark'],
  ['方舟', 'bytedance-ark'],
  ['字节', 'bytedance-ark'],
  ['深度求索', 'deepseek'],
  ['阿里', 'alibaba-qwen'],
  ['百炼', 'alibaba-qwen'],
  ['通义', 'alibaba-qwen'],
  ['千问', 'alibaba-qwen'],
  ['智谱', 'zhipu'],
  ['月之暗面', 'moonshot-kimi'],
  ['暗面', 'moonshot-kimi'],
  ['混元', 'tencent-hunyuan'],
  ['腾讯', 'tencent-hunyuan'],
  ['阶跃', 'stepfun'],
  ['百度', 'baidu-qianfan'],
  ['千帆', 'baidu-qianfan'],
  ['文心', 'baidu-qianfan'],
  ['讯飞', 'iflytek-spark'],
  ['星火', 'iflytek-spark'],
  ['百川', 'baichuan'],
  ['小米', 'xiaomi-mimo'],
  ['美团', 'meituan-longcat'],
  ['百灵', 'ant-ling'],
  ['蚂蚁', 'ant-ling'],
  ['智源', 'baai'],
];

const FALLBACK_SERIES_VARS = [
  'var(--series-1)',
  'var(--series-2)',
  'var(--series-3)',
  'var(--series-4)',
  'var(--series-5)',
  'var(--series-6)',
];

export function resolveVendorKey(name?: string, modelId?: string): string | null {
  // Prefer specific model-level inference first when modelId is gemma etc., or when name is missing/unknown
  const rawName = (name ?? '').trim().toLowerCase();
  if (modelId && modelId.trim().toLowerCase().startsWith('gemma')) {
    return 'gemma';
  }
  if (rawName && rawName !== 'unknown') {
    if (BRAND_ENTRIES[rawName]) return rawName;
    for (const [kw, targetKey] of CHINESE_BRAND_KEYWORDS) {
      if (rawName.includes(kw)) return targetKey;
    }
    const fromNameSlug = inferFromModelSlug(rawName);
    if (fromNameSlug && BRAND_ENTRIES[fromNameSlug]) return fromNameSlug;
    for (const k of Object.keys(BRAND_ENTRIES)) {
      if (k.length >= 4 && rawName.includes(k)) return k;
    }
  }
  const fromModel = inferFromModelSlug(modelId);
  if (fromModel && BRAND_ENTRIES[fromModel]) return fromModel;
  return null;
}

export const LobeIcon: React.FC<LobeIconProps> = ({
  name,
  modelId,
  size = 20,
  hideIfUnknown = false,
  className,
  style,
}) => {
  const key = resolveVendorKey(name, modelId);
  const entry = key ? BRAND_ENTRIES[key] : undefined;

  if (entry) {
    const Comp = entry.comp;
    return (
      <span
        className={className}
        style={{
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          width: size,
          height: size,
          flexShrink: 0,
          borderRadius: 4,
          overflow: 'hidden',
          color: entry.color,
          ...style,
        }}
      >
        <Comp size={size} style={{ width: size, height: size, color: entry.color }} />
      </span>
    );
  }

  if (hideIfUnknown || !name || name.trim().toLowerCase() === 'unknown') {
    return null;
  }

  const trimmed = name.trim();
  const initial = trimmed.slice(0, 1).toUpperCase();
  let hash = 0;
  for (let i = 0; i < trimmed.length; i++) {
    hash = (hash * 31 + trimmed.charCodeAt(i)) >>> 0;
  }
  const toneVar = FALLBACK_SERIES_VARS[hash % FALLBACK_SERIES_VARS.length];
  return (
    <span
      className={className}
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        width: size,
        height: size,
        borderRadius: 5,
        background: `color-mix(in srgb, ${toneVar} 16%, var(--surface))`,
        border: `1px solid color-mix(in srgb, ${toneVar} 38%, transparent)`,
        color: toneVar,
        fontSize: Math.max(10, Math.floor(size * 0.56)),
        fontWeight: 700,
        flexShrink: 0,
        ...style,
      }}
    >
      {initial}
    </span>
  );
};
