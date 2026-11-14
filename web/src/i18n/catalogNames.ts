import type { Locale } from './index';

const SOURCE_EN_NAMES: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic / Claude',
  claude: 'Anthropic / Claude',
  'google-gemini': 'Google / Gemini',
  gemini: 'Google / Gemini',
  google: 'Google / Gemini',
  deepseek: 'DeepSeek',
  xai: 'xAI / Grok',
  'alibaba-qwen': 'Alibaba Bailian / Qwen',
  qwen: 'Alibaba Bailian / Qwen',
  dashscope: 'Alibaba Bailian / Qwen',
  zhipu: 'Zhipu AI / GLM',
  glm: 'Zhipu AI / GLM',
  'moonshot-kimi': 'Moonshot / Kimi',
  kimi: 'Moonshot / Kimi',
  'minimax-cn': 'MiniMax (China)',
  minimax: 'MiniMax',
  'bytedance-ark': 'Volcengine Ark / Doubao Seed',
  ark: 'Volcengine Ark',
  doubao: 'Volcengine Ark / Doubao',
  openrouter: 'OpenRouter',
  siliconflow: 'SiliconFlow',
  mistral: 'Mistral AI',
  'tencent-hunyuan': 'Tencent Hunyuan / TokenHub',
  hunyuan: 'Tencent Hunyuan',
  stepfun: 'StepFun',
  'baidu-qianfan': 'Baidu Qianfan / ERNIE',
  qianfan: 'Baidu Qianfan',
  cohere: 'Cohere / Command / Aya / Embed / Rerank',
  'together-ai': 'Together AI',
  'fireworks-ai': 'Fireworks AI',
  'iflytek-spark': 'iFlytek Spark / MaaS',
  spark: 'iFlytek Spark',
  baichuan: 'Baichuan',
  'xiaomi-mimo': 'Xiaomi / MiMo',
  'meituan-longcat': 'Meituan / LongCat',
  'ant-ling': 'Ant Ling / inclusionAI',
  ai21: 'AI21 Labs / Jamba',
  upstage: 'Upstage / Solar',
  arcee: 'Arcee AI',
  'voyage-ai': 'Voyage AI',
  meta: 'Meta / Muse',
  'amazon-nova': 'Amazon / Nova',
  writer: 'Writer / Palmyra',
  inception: 'Inception / Mercury',
  perplexity: 'Perplexity',
  deepinfra: 'DeepInfra',
  novita: 'Novita AI',
  'nebius-token-factory': 'Nebius / Token Factory',
  sambanova: 'SambaNova / SambaCloud',
};

const SOURCE_ZH_SHORT_NAMES: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic (Claude)',
  claude: 'Anthropic (Claude)',
  'google-gemini': 'Google Gemini',
  gemini: 'Google Gemini',
  google: 'Google Gemini',
  deepseek: 'DeepSeek',
  'minimax-cn': 'MiniMax',
  minimax: 'MiniMax',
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
  xai: 'xAI (Grok)',
  mistral: 'Mistral',
  openrouter: 'OpenRouter',
  'together-ai': 'Together AI',
  'fireworks-ai': 'Fireworks AI',
  deepinfra: 'DeepInfra',
  stepfun: '阶跃星辰',
  'nebius-token-factory': 'Nebius',
  meta: 'Meta / Muse',
  'amazon-nova': 'Amazon Nova',
  writer: 'Writer / Palmyra',
  inception: 'Inception / Mercury',
  perplexity: 'Perplexity',
};

const SOURCE_EN_SHORT_NAMES: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic (Claude)',
  claude: 'Anthropic (Claude)',
  'google-gemini': 'Google Gemini',
  gemini: 'Google Gemini',
  google: 'Google Gemini',
  deepseek: 'DeepSeek',
  'minimax-cn': 'MiniMax',
  minimax: 'MiniMax',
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
  xai: 'xAI (Grok)',
  mistral: 'Mistral',
  openrouter: 'OpenRouter',
  'together-ai': 'Together AI',
  'fireworks-ai': 'Fireworks AI',
  deepinfra: 'DeepInfra',
  stepfun: 'StepFun',
  'nebius-token-factory': 'Nebius',
  baichuan: 'Baichuan',
  'iflytek-spark': 'iFlytek Spark',
  'ant-ling': 'Ant Ling',
  'xiaomi-mimo': 'Xiaomi MiMo',
  'meituan-longcat': 'Meituan LongCat',
  meta: 'Meta / Muse',
  'amazon-nova': 'Amazon Nova',
  writer: 'Writer / Palmyra',
  inception: 'Inception / Mercury',
  perplexity: 'Perplexity',
};

const PUBLISHER_NAMES: Record<string, { zh: string; en: string }> = {
  openai: { zh: 'OpenAI', en: 'OpenAI' },
  anthropic: { zh: 'Anthropic', en: 'Anthropic' },
  'google-gemini': { zh: 'Google', en: 'Google' },
  gemini: { zh: 'Google', en: 'Google' },
  deepseek: { zh: 'DeepSeek', en: 'DeepSeek' },
  xai: { zh: 'xAI', en: 'xAI' },
  'alibaba-qwen': { zh: '阿里百炼', en: 'Alibaba Qwen' },
  qwen: { zh: '通义千问', en: 'Qwen' },
  zhipu: { zh: '智谱 AI', en: 'Zhipu AI' },
  'moonshot-kimi': { zh: 'Moonshot', en: 'Moonshot' },
  kimi: { zh: 'Kimi', en: 'Kimi' },
  'minimax-cn': { zh: 'MiniMax', en: 'MiniMax' },
  minimax: { zh: 'MiniMax', en: 'MiniMax' },
  'bytedance-ark': { zh: '火山引擎', en: 'Volcengine' },
  bytedance: { zh: '火山引擎', en: 'ByteDance' },
  doubao: { zh: '豆包', en: 'Doubao' },
  'tencent-hunyuan': { zh: '腾讯混元', en: 'Tencent Hunyuan' },
  hunyuan: { zh: '腾讯混元', en: 'Tencent Hunyuan' },
  stepfun: { zh: '阶跃星辰', en: 'StepFun' },
  'baidu-qianfan': { zh: '百度文心', en: 'Baidu ERNIE' },
  paddlepaddle: { zh: '百度飞桨', en: 'PaddlePaddle' },
  wenxin: { zh: '百度文心', en: 'Baidu ERNIE' },
  'iflytek-spark': { zh: '讯飞星火', en: 'iFlytek Spark' },
  spark: { zh: '讯飞星火', en: 'iFlytek Spark' },
  baichuan: { zh: '百川智能', en: 'Baichuan' },
  'ant-ling': { zh: '蚂蚁百灵', en: 'Ant Ling' },
  'xiaomi-mimo': { zh: '小米 MiMo', en: 'Xiaomi MiMo' },
  'meituan-longcat': { zh: '美团 LongCat', en: 'Meituan LongCat' },
  mistral: { zh: 'Mistral AI', en: 'Mistral AI' },
  cohere: { zh: 'Cohere', en: 'Cohere' },
  ai21: { zh: 'AI21 Labs', en: 'AI21 Labs' },
  upstage: { zh: 'Upstage', en: 'Upstage' },
  arcee: { zh: 'Arcee AI', en: 'Arcee AI' },
  'voyage-ai': { zh: 'Voyage AI', en: 'Voyage AI' },
  'together-ai': { zh: 'Together AI', en: 'Together AI' },
  'fireworks-ai': { zh: 'Fireworks AI', en: 'Fireworks AI' },
  fireworks: { zh: 'Fireworks AI', en: 'Fireworks AI' },
  siliconflow: { zh: '硅基流动', en: 'SiliconFlow' },
  deepinfra: { zh: 'DeepInfra', en: 'DeepInfra' },
  novita: { zh: 'Novita AI', en: 'Novita AI' },
  openrouter: { zh: 'OpenRouter', en: 'OpenRouter' },
  'nebius-token-factory': { zh: 'Nebius', en: 'Nebius' },
  sambanova: { zh: 'SambaNova', en: 'SambaNova' },
  meta: { zh: 'Meta', en: 'Meta' },
  nvidia: { zh: 'NVIDIA', en: 'NVIDIA' },
  microsoft: { zh: 'Microsoft', en: 'Microsoft' },
  amazon: { zh: 'Amazon', en: 'Amazon' },
  'amazon-nova': { zh: 'Amazon Nova', en: 'Amazon Nova' },
  writer: { zh: 'Writer', en: 'Writer' },
  inception: { zh: 'Inception', en: 'Inception' },
  perplexity: { zh: 'Perplexity', en: 'Perplexity' },
  baai: { zh: '智源 BAAI', en: 'BAAI' },
  ibm: { zh: 'IBM', en: 'IBM' },
  internlm: { zh: '书生浦语', en: 'InternLM' },
  '01-ai': { zh: '零一万物', en: '01.AI' },
  'aion-labs': { zh: 'Aion Labs', en: 'Aion Labs' },
  liquid: { zh: 'Liquid AI', en: 'Liquid AI' },
  morph: { zh: 'Morph', en: 'Morph' },
  nousresearch: { zh: 'Nous Research', en: 'Nous Research' },
  perceptron: { zh: 'Perceptron', en: 'Perceptron' },
  rekaai: { zh: 'Reka AI', en: 'Reka AI' },
  relace: { zh: 'Relace', en: 'Relace' },
  sakana: { zh: 'Sakana AI', en: 'Sakana AI' },
  unisound: { zh: '云知声', en: 'Unisound' },
  unknown: { zh: '未识别', en: 'Unknown' },
  other: { zh: '其他厂商', en: 'Other Vendors' },
};

export function localizeSourceName(
  sourceId: string | undefined,
  rawName: string | undefined,
  locale: Locale,
): string {
  const id = (sourceId || '').trim().toLowerCase();
  if (locale === 'en') {
    if (id && SOURCE_EN_NAMES[id]) return SOURCE_EN_NAMES[id];
    if (rawName) {
      for (const [k, enName] of Object.entries(SOURCE_EN_NAMES)) {
        if (rawName.toLowerCase() === k) return enName;
      }
      if (rawName.includes('硅基流动')) return 'SiliconFlow';
      if (rawName.includes('阿里百炼')) return 'Alibaba Bailian / Qwen';
      if (rawName.includes('火山方舟') || rawName.includes('火山引擎')) return 'Volcengine Ark';
      if (rawName.includes('百川智能')) return 'Baichuan';
      if (rawName.includes('智谱')) return 'Zhipu AI / GLM';
      if (rawName.includes('腾讯混元')) return 'Tencent Hunyuan';
      if (rawName.includes('百度') || rawName.includes('千帆')) return 'Baidu Qianfan / ERNIE';
      if (rawName.includes('阶跃星辰')) return 'StepFun';
      if (rawName.includes('科大讯飞') || rawName.includes('星火')) return 'iFlytek Spark';
      if (rawName.includes('蚂蚁百灵')) return 'Ant Ling / inclusionAI';
      if (rawName.includes('美团')) return 'Meituan / LongCat';
      if (rawName.includes('小米')) return 'Xiaomi / MiMo';
      if (rawName.includes('国内入口')) return rawName.replace(/（国内入口）|\(国内入口\)/g, ' (China)');
    }
    return rawName || sourceId || '';
  }
  return rawName || (id ? SOURCE_ZH_SHORT_NAMES[id] : '') || sourceId || '';
}

export function localizeShortSourceName(
  sourceId: string | undefined,
  fallbackName: string | undefined,
  locale: Locale,
): string {
  const id = (sourceId || '').trim().toLowerCase();
  if (locale === 'en') {
    if (id && SOURCE_EN_SHORT_NAMES[id]) return SOURCE_EN_SHORT_NAMES[id];
    return localizeSourceName(sourceId, fallbackName, 'en');
  }
  if (fallbackName) return fallbackName;
  if (id && SOURCE_ZH_SHORT_NAMES[id]) return SOURCE_ZH_SHORT_NAMES[id];
  return sourceId || '';
}

export function localizePublisherName(raw: string | undefined, locale: Locale): string {
  const key = (raw || '').trim().toLowerCase();
  if (!key) return locale === 'en' ? 'Unknown' : '未识别';
  const hit = PUBLISHER_NAMES[key];
  if (hit) return locale === 'en' ? hit.en : hit.zh;
  return raw!.trim();
}

export function localizeLegacyNote(
  note: string | undefined,
  locale: Locale,
): string | undefined {
  if (!note) return undefined;
  if (locale !== 'en') return note;
  // Convert common Chinese historical note templates into crisp English while keeping dates/prices/model IDs
  let out = note
    .replace(/官方现行价格表已移除，保留历史官方参考价/g, 'Removed from active official pricing; retained as historical reference')
    .replace(/官方历史归档定价/g, 'Official archived historical pricing')
    .replace(/官方历史参考定价/g, 'Official historical reference pricing')
    .replace(/官方历史定价/g, 'Official historical pricing')
    .replace(/历史官方参考定价/g, 'Historical official reference pricing')
    .replace(/历史官方定价/g, 'Historical official pricing')
    .replace(/历史归档定价/g, 'Archived historical pricing')
    .replace(/历史参考定价/g, 'Historical reference pricing')
    .replace(/历史参考价/g, 'Historical reference price')
    .replace(/官方旧模型名/g, 'Official legacy model ID')
    .replace(/（已下线）/g, ' (retired)')
    .replace(/（已退役）/g, ' (retired)')
    .replace(/（已弃用）/g, ' (deprecated)')
    .replace(/（旧版）/g, ' (legacy)');
  if (/[\u4e00-\u9fff]/.test(out)) {
    return 'Archived historical official reference pricing';
  }
  return out;
}
