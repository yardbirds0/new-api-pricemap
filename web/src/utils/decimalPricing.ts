import type { PriceComponent, PriceData, SiteModelPricingEntry } from '../types/api';

export interface Rational {
  num: bigint;
  den: bigint;
}

function gcd(a: bigint, b: bigint): bigint {
  let x = a < 0n ? -a : a;
  let y = b < 0n ? -b : b;
  while (y !== 0n) {
    const t = x % y;
    x = y;
    y = t;
  }
  return x === 0n ? 1n : x;
}

function normalizeRat(num: bigint, den: bigint): Rational {
  if (den === 0n) throw new Error('Division by zero');
  if (num === 0n) return { num: 0n, den: 1n };
  const sign = den < 0n ? -1n : 1n;
  const n = num * sign;
  const d = den * sign;
  const g = gcd(n, d);
  return { num: n / g, den: d / g };
}

export function parseDecimal(raw?: string | number | null): Rational | null {
  if (raw === undefined || raw === null) return null;
  const text = String(raw).trim();
  if (!text || /[eE/]/.test(text)) return null;
  const match = /^([+-])?(\d+)(?:\.(\d+))?$/.exec(text);
  if (!match) return null;
  const sign = match[1] === '-' ? -1n : 1n;
  const intPart = match[2];
  const fracPart = match[3] ?? '';
  const digits = `${intPart}${fracPart}`;
  const scale = 10n ** BigInt(fracPart.length);
  return normalizeRat(sign * BigInt(digits), scale);
}

export function addRat(a: Rational, b: Rational): Rational {
  return normalizeRat(a.num * b.den + b.num * a.den, a.den * b.den);
}

export function subRat(a: Rational, b: Rational): Rational {
  return normalizeRat(a.num * b.den - b.num * a.den, a.den * b.den);
}

export function mulRat(a: Rational, b: Rational): Rational {
  return normalizeRat(a.num * b.num, a.den * b.den);
}

export function divRat(a: Rational, b: Rational): Rational {
  if (b.num === 0n) throw new Error('Division by zero');
  return normalizeRat(a.num * b.den, a.den * b.num);
}

export function ratToDecimalString(r: Rational, maxDecimals = 8): string {
  if (r.num === 0n) return '0';
  const negative = r.num < 0n;
  const absNum = negative ? -r.num : r.num;
  const scale = 10n ** BigInt(maxDecimals);
  // Half-up rounding
  const scaled = (absNum * scale + r.den / 2n) / r.den;
  if (scaled === 0n) return '0';
  const raw = scaled.toString().padStart(maxDecimals + 1, '0');
  const intStr = maxDecimals > 0 ? raw.slice(0, raw.length - maxDecimals) : raw;
  const fracStr = maxDecimals > 0 ? raw.slice(raw.length - maxDecimals).replace(/0+$/, '') : '';
  const body = fracStr ? `${intStr}.${fracStr}` : intStr;
  return negative ? `-${body}` : body;
}

export function formatCleanRate(raw?: string | null, maxDecimals = 6): string {
  const parsed = parseDecimal(raw);
  if (!parsed) return '—';
  if (parsed.num === 0n) return '0';
  // Use up to maxDecimals, or up to 8 if very small
  const str6 = ratToDecimalString(parsed, maxDecimals);
  if (str6 !== '0') return str6;
  return ratToDecimalString(parsed, 8);
}

export interface UsdTokenRates {
  inputUsd: string | null;
  outputUsd: string | null;
  cacheReadUsd: string | null;
  cacheWriteUsd: string | null;
  fixedCallUsd: string | null;
}

const TWO: Rational = { num: 2n, den: 1n };
const ONE: Rational = { num: 1n, den: 1n };
const MILLION: Rational = { num: 1_000_000n, den: 1n };

export interface NormalizedSitePricingFields {
  modelRatio?: string;
  completionRatio?: string;
  cacheRatio?: string;
  createCacheRatio?: string;
  modelPrice?: string;
  billingMode?: string;
  billingExpr?: string;
  hasConfiguredPricing: boolean;
}

export function normalizeSitePricingEntry(
  entry?: SiteModelPricingEntry | Record<string, any> | null,
): NormalizedSitePricingFields {
  if (!entry || typeof entry !== 'object') {
    return { hasConfiguredPricing: false };
  }
  const rawObj = entry as Record<string, any>;
  const cfg: Record<string, any> =
    rawObj.configured && typeof rawObj.configured === 'object' ? rawObj.configured : rawObj;
  const eff: Record<string, any> =
    rawObj.effective && typeof rawObj.effective === 'object' ? rawObj.effective : {};

  const pickStr = (...keys: string[]): string | undefined => {
    for (const k of keys) {
      const v = cfg[k];
      if (v !== undefined && v !== null && String(v).trim() !== '') {
        return String(v).trim();
      }
    }
    return undefined;
  };

  const modelRatio = pickStr('ModelRatio', 'model_ratio');
  const completionRatio = pickStr('CompletionRatio', 'completion_ratio');
  const cacheRatio = pickStr('CacheRatio', 'cache_ratio');
  const createCacheRatio = pickStr('CreateCacheRatio', 'create_cache_ratio');
  const modelPrice = pickStr('ModelPrice', 'model_price');

  const bs = cfg.billing_setting;
  const effBs = eff.billing_setting;
  const billingMode =
    (bs && typeof bs === 'object' && bs.billing_mode ? String(bs.billing_mode) : undefined) ??
    pickStr('billing_mode', 'billing_setting.billing_mode');

  const billingExpr =
    (bs && typeof bs === 'object' && bs.billing_expr ? String(bs.billing_expr).trim() : undefined) ??
    pickStr('billing_expr', 'billing_setting.billing_expr') ??
    (effBs && typeof effBs === 'object' && effBs.billing_expr
      ? String(effBs.billing_expr).trim()
      : typeof eff['billing_setting.billing_expr'] === 'string'
        ? eff['billing_setting.billing_expr'].trim()
        : undefined);

  const hasConfiguredPricing = Boolean(
    modelRatio !== undefined ||
      modelPrice !== undefined ||
      billingMode !== undefined ||
      billingExpr !== undefined,
  );

  return {
    modelRatio,
    completionRatio,
    cacheRatio,
    createCacheRatio,
    modelPrice,
    billingMode,
    billingExpr,
    hasConfiguredPricing,
  };
}

export function siteEntryToUsdRates(
  entry?: SiteModelPricingEntry | Record<string, any> | null,
): UsdTokenRates {
  const norm = normalizeSitePricingEntry(entry);
  if (!norm.hasConfiguredPricing) {
    return { inputUsd: null, outputUsd: null, cacheReadUsd: null, cacheWriteUsd: null, fixedCallUsd: null };
  }
  const fixedRat = parseDecimal(norm.modelPrice);
  const fixedCallUsd = fixedRat && fixedRat.num >= 0n ? ratToDecimalString(fixedRat, 6) : null;

  const modelRatio = parseDecimal(norm.modelRatio);
  if (!modelRatio || modelRatio.num < 0n) {
    return { inputUsd: null, outputUsd: null, cacheReadUsd: null, cacheWriteUsd: null, fixedCallUsd };
  }
  const inputRat = mulRat(modelRatio, TWO);
  const compRatio = parseDecimal(norm.completionRatio) ?? ONE;
  const outputRat = mulRat(inputRat, compRatio);

  const cacheRat = parseDecimal(norm.cacheRatio);
  const createCacheRat = parseDecimal(norm.createCacheRatio);

  return {
    inputUsd: ratToDecimalString(inputRat, 6),
    outputUsd: ratToDecimalString(outputRat, 6),
    cacheReadUsd: cacheRat && cacheRat.num >= 0n ? ratToDecimalString(mulRat(inputRat, cacheRat), 6) : null,
    cacheWriteUsd: createCacheRat && createCacheRat.num >= 0n ? ratToDecimalString(mulRat(inputRat, createCacheRat), 6) : null,
    fixedCallUsd,
  };
}

export interface CompiledNewApiRatios {
  ModelRatio: string;
  CompletionRatio: string;
  CacheRatio?: string;
  CreateCacheRatio?: string;
}

function isEnLocale(locale?: 'zh' | 'en'): boolean {
  if (locale) return locale === 'en';
  try {
    return typeof window !== 'undefined' && window.localStorage?.getItem('pricemap_locale') === 'en';
  } catch {
    return false;
  }
}

export function usdRatesToNewApiRatios(input: {
  inputUsd: string;
  outputUsd: string;
  cacheReadUsd?: string | null;
  cacheWriteUsd?: string | null;
  locale?: 'zh' | 'en';
}): { values?: CompiledNewApiRatios; error?: string } {
  const en = isEnLocale(input.locale);
  const inRat = parseDecimal(input.inputUsd);
  if (!inRat || inRat.num < 0n) {
    return { error: en ? 'Enter a valid non-negative decimal input price' : '请输入有效的非负十进制输入价格' };
  }
  const outRat = parseDecimal(input.outputUsd);
  if (!outRat || outRat.num < 0n) {
    return { error: en ? 'Enter a valid non-negative decimal output price' : '请输入有效的非负十进制输出价格' };
  }
  if (inRat.num === 0n) {
    if (outRat.num > 0n) {
      return {
        error: en
          ? 'Standard ratio mode cannot represent a non-zero output price when input price is 0'
          : '输入价为 0 时无法用标准倍率表示非零输出价',
      };
    }
    return {
      values: {
        ModelRatio: '0',
        CompletionRatio: '1',
      },
    };
  }

  const values: CompiledNewApiRatios = {
    ModelRatio: ratToDecimalString(divRat(inRat, TWO), 8),
    CompletionRatio: ratToDecimalString(divRat(outRat, inRat), 8),
  };

  const cacheTrimmed = (input.cacheReadUsd ?? '').trim();
  if (cacheTrimmed !== '') {
    const cacheRat = parseDecimal(cacheTrimmed);
    if (!cacheRat || cacheRat.num < 0n) {
      return {
        error: en
          ? 'Enter a valid non-negative decimal cache read price, or leave blank'
          : '请输入有效的非负十进制缓存读取价格，或留空表示不设置',
      };
    }
    values.CacheRatio = ratToDecimalString(divRat(cacheRat, inRat), 8);
  }

  const createCacheTrimmed = (input.cacheWriteUsd ?? '').trim();
  if (createCacheTrimmed !== '') {
    const createRat = parseDecimal(createCacheTrimmed);
    if (!createRat || createRat.num < 0n) {
      return {
        error: en
          ? 'Enter a valid non-negative decimal cache write price, or leave blank'
          : '请输入有效的非负十进制缓存创建价格，或留空表示不设置',
      };
    }
    values.CreateCacheRatio = ratToDecimalString(divRat(createRat, inRat), 8);
  }

  return { values };
}

function componentPer1MRat(comp?: PriceComponent): Rational | null {
  if (!comp || comp.unit !== 'token') return null;
  const amount = parseDecimal(comp.amount);
  const unitSize = parseDecimal(comp.unit_size || '1000000');
  if (!amount || amount.num < 0n || !unitSize || unitSize.num <= 0n) return null;
  return divRat(mulRat(amount, MILLION), unitSize);
}

export interface ExtractedReferencePrice {
  currency: string;
  basis: 'official' | 'channel' | 'retail' | string;
  inputNative: string | null;
  outputNative: string | null;
  cacheReadNative: string | null;
  cacheWriteNative: string | null;
  inputUsd: string | null;
  outputUsd: string | null;
  cacheReadUsd: string | null;
  cacheWriteUsd: string | null;
  hasSchedule: boolean;
  hasConditions: boolean;
}

export function extractReferencePrice(
  price: PriceData,
  cnyPerUsdStr = '7.20',
  multiplierStr = '1',
): ExtractedReferencePrice {
  const currency = (price.currency || 'USD').toUpperCase();
  const cnyPerUsd = parseDecimal(cnyPerUsdStr);
  const multiplier = parseDecimal(multiplierStr) ?? ONE;
  const validMultiplier = multiplier.num >= 0n ? multiplier : ONE;

  const findDim = (...dims: string[]) => {
    for (const d of dims) {
      const comp = price.components?.find((c) => c.dimension === d);
      const r = componentPer1MRat(comp);
      if (r) return r;
    }
    return null;
  };

  const inNat = findDim('input');
  const outNat = findDim('output');
  const cacheReadNat = findDim('cache_read');
  const cacheWriteNat = findDim('cache_write', 'cache_write_5m');

  const toUsd = (nat: Rational | null): string | null => {
    if (!nat) return null;
    let usd = nat;
    if (currency === 'CNY') {
      if (!cnyPerUsd || cnyPerUsd.num <= 0n) return null;
      usd = divRat(nat, cnyPerUsd);
    } else if (currency !== 'USD') {
      return null;
    }
    return ratToDecimalString(mulRat(usd, validMultiplier), 6);
  };

  const hasSchedule = Boolean(price.schedule && Object.keys(price.schedule).length > 0);
  const hasConditions = Boolean(price.conditions && Object.keys(price.conditions).length > 0);

  return {
    currency,
    basis: price.basis || 'official',
    inputNative: inNat ? ratToDecimalString(inNat, 6) : null,
    outputNative: outNat ? ratToDecimalString(outNat, 6) : null,
    cacheReadNative: cacheReadNat ? ratToDecimalString(cacheReadNat, 6) : null,
    cacheWriteNative: cacheWriteNat ? ratToDecimalString(cacheWriteNat, 6) : null,
    inputUsd: toUsd(inNat),
    outputUsd: toUsd(outNat),
    cacheReadUsd: toUsd(cacheReadNat),
    cacheWriteUsd: toUsd(cacheWriteNat),
    hasSchedule,
    hasConditions,
  };
}

export type PriceDiffKind =
  | 'matched'
  | 'higher'
  | 'lower'
  | 'unpriced'
  | 'custom_expr'
  | 'fixed_price'
  | 'no_reference';

export interface PriceDiffSummary {
  kind: PriceDiffKind;
  label: string;
  inputDiffPct: number | null;
  outputDiffPct: number | null;
}

export function compareSiteAndReferencePrice(
  siteEntry: SiteModelPricingEntry | Record<string, any> | undefined,
  siteRates: UsdTokenRates,
  refRates: { inputUsd: string | null; outputUsd: string | null; cacheReadUsd?: string | null } | null,
  locale?: 'zh' | 'en',
): PriceDiffSummary {
  const en = isEnLocale(locale);
  const norm = normalizeSitePricingEntry(siteEntry);
  if (norm.billingMode === 'tiered_expr') {
    return {
      kind: 'custom_expr',
      label: en ? 'Tiered Expr Billing' : '分时表达式计费',
      inputDiffPct: null,
      outputDiffPct: null,
    };
  }
  if (!siteEntry || (siteRates.inputUsd === null && siteRates.fixedCallUsd !== null)) {
    if (siteRates.fixedCallUsd !== null) {
      return {
        kind: 'fixed_price',
        label: en ? `Per call $${siteRates.fixedCallUsd}` : `按次 $${siteRates.fixedCallUsd}`,
        inputDiffPct: null,
        outputDiffPct: null,
      };
    }
  }
  if (!siteEntry || siteRates.inputUsd === null || siteRates.outputUsd === null) {
    return {
      kind: 'unpriced',
      label: en ? 'Unpriced on site' : '站点未设价',
      inputDiffPct: null,
      outputDiffPct: null,
    };
  }
  if (!refRates || refRates.inputUsd === null || refRates.outputUsd === null) {
    return {
      kind: 'no_reference',
      label: en ? 'No reference price' : '暂无官方参考价',
      inputDiffPct: null,
      outputDiffPct: null,
    };
  }

  const sIn = Number(siteRates.inputUsd);
  const sOut = Number(siteRates.outputUsd);
  const rIn = Number(refRates.inputUsd);
  const rOut = Number(refRates.outputUsd);

  const pct = (siteVal: number, refVal: number): number => {
    if (refVal === 0) return siteVal === 0 ? 0 : 100;
    return ((siteVal - refVal) / refVal) * 100;
  };

  const inPct = pct(sIn, rIn);
  const outPct = pct(sOut, rOut);
  const inAbsDiff = Math.abs(sIn - rIn);
  const outAbsDiff = Math.abs(sOut - rOut);

  let cacheMatches = true;
  if (refRates.cacheReadUsd !== null && refRates.cacheReadUsd !== undefined) {
    if (siteRates.cacheReadUsd === null) {
      cacheMatches = false;
    } else {
      const sCache = Number(siteRates.cacheReadUsd);
      const rCache = Number(refRates.cacheReadUsd);
      const cachePct = Math.abs(pct(sCache, rCache));
      if (cachePct > 1 && Math.abs(sCache - rCache) > 0.0005) {
        cacheMatches = false;
      }
    }
  }

  const inClose = Math.abs(inPct) <= 0.8 || inAbsDiff <= 0.0005;
  const outClose = Math.abs(outPct) <= 0.8 || outAbsDiff <= 0.0005;

  if (inClose && outClose && cacheMatches) {
    return {
      kind: 'matched',
      label: en ? 'Matches reference' : '与参考价一致',
      inputDiffPct: 0,
      outputDiffPct: 0,
    };
  }

  // Pick the primary visible deviation
  const primaryPct = Math.abs(inPct) >= Math.abs(outPct) ? inPct : outPct;
  const rounded = Math.round(primaryPct);
  if (!inClose || !outClose) {
    if (primaryPct > 0) {
      return {
        kind: 'higher',
        label: en ? `+${Math.max(1, rounded)}% vs ref` : `高于参考 +${Math.max(1, rounded)}%`,
        inputDiffPct: inPct,
        outputDiffPct: outPct,
      };
    }
    return {
      kind: 'lower',
      label: en ? `${Math.min(-1, rounded)}% vs ref` : `低于参考 ${Math.min(-1, rounded)}%`,
      inputDiffPct: inPct,
      outputDiffPct: outPct,
    };
  }

  return {
    kind: 'lower',
    label: en ? 'Cache rate unsynced' : '缓存价未同步',
    inputDiffPct: inPct,
    outputDiffPct: outPct,
  };
}

export interface VendorMeta {
  key: string;
  name: string;
  order: number;
}

const VENDOR_CATALOG: readonly { key: string; name: string; enName: string; aliases: string[]; prefixes: string[] }[] = [
  { key: 'openai', name: 'OpenAI', enName: 'OpenAI', aliases: ['openai'], prefixes: ['gpt-', 'chatgpt', 'o1', 'o3', 'o4', 'text-embedding-3', 'omni-moderation'] },
  { key: 'anthropic', name: 'Anthropic', enName: 'Anthropic', aliases: ['anthropic', 'claude'], prefixes: ['claude'] },
  { key: 'google-gemini', name: 'Google', enName: 'Google', aliases: ['google-gemini', 'google', 'gemini', 'gemma'], prefixes: ['gemini', 'gemma'] },
  { key: 'deepseek', name: 'DeepSeek', enName: 'DeepSeek', aliases: ['deepseek', 'deepseek-ai'], prefixes: ['deepseek'] },
  { key: 'xai', name: 'xAI', enName: 'xAI', aliases: ['xai', 'x-ai', 'grok'], prefixes: ['grok'] },
  { key: 'alibaba-qwen', name: '阿里千问', enName: 'Alibaba Qwen', aliases: ['alibaba-qwen', 'alibaba', 'qwen'], prefixes: ['qwen', 'qwq', 'qvq', 'tongyi'] },
  { key: 'zhipu', name: '智谱 AI', enName: 'Zhipu AI', aliases: ['zhipu', 'zhipu-glm', 'z-ai', 'zai-org', 'thudm', 'glm'], prefixes: ['glm', 'chatglm', 'cogview', 'codegeex'] },
  { key: 'moonshot-kimi', name: '月之暗面', enName: 'Moonshot Kimi', aliases: ['moonshot-kimi', 'moonshot', 'moonshotai', 'kimi'], prefixes: ['kimi', 'moonshot'] },
  { key: 'minimax-cn', name: 'MiniMax', enName: 'MiniMax', aliases: ['minimax-cn', 'minimax', 'minimaxai'], prefixes: ['minimax', 'abab'] },
  { key: 'bytedance-ark', name: '字节豆包', enName: 'Volcengine Doubao', aliases: ['bytedance-ark', 'bytedance-seed', 'bytedance', 'doubao'], prefixes: ['doubao', 'seed-', 'skylark'] },
  { key: 'tencent-hunyuan', name: '腾讯混元', enName: 'Tencent Hunyuan', aliases: ['tencent-hunyuan', 'tencent', 'hunyuan'], prefixes: ['hunyuan', 'hy-'] },
  { key: 'mistral', name: 'Mistral', enName: 'Mistral', aliases: ['mistral', 'mistralai'], prefixes: ['mistral', 'ministral', 'codestral', 'pixtral', 'devstral', 'magistral'] },
  { key: 'meta', name: 'Meta', enName: 'Meta', aliases: ['meta', 'meta-llama'], prefixes: ['llama', 'meta-llama'] },
  { key: 'stepfun', name: '阶跃星辰', enName: 'StepFun', aliases: ['stepfun', 'stepfun-ai'], prefixes: ['step-', 'stepfun'] },
  { key: 'baidu-qianfan', name: '百度文心', enName: 'Baidu ERNIE', aliases: ['baidu-qianfan', 'baidu', 'paddlepaddle', 'wenxin'], prefixes: ['ernie', 'qianfan'] },
  { key: 'iflytek-spark', name: '讯飞星火', enName: 'iFlytek Spark', aliases: ['iflytek-spark', 'spark'], prefixes: ['spark'] },
  { key: 'baichuan', name: '百川智能', enName: 'Baichuan', aliases: ['baichuan'], prefixes: ['baichuan'] },
  { key: 'xiaomi-mimo', name: '小米 MiMo', enName: 'Xiaomi MiMo', aliases: ['xiaomi-mimo', 'xiaomi', 'mimo'], prefixes: ['mimo'] },
  { key: 'meituan-longcat', name: '美团 LongCat', enName: 'Meituan LongCat', aliases: ['meituan-longcat', 'meituan', 'longcat'], prefixes: ['longcat'] },
  { key: 'ant-ling', name: '蚂蚁百灵', enName: 'Ant Ling', aliases: ['ant-ling', 'inclusionai', 'ling'], prefixes: ['ling-', 'ring-', 'ming-'] },
  { key: 'cohere', name: 'Cohere', enName: 'Cohere', aliases: ['cohere'], prefixes: ['command', 'aya-', 'rerank-'] },
  { key: 'nvidia', name: 'NVIDIA', enName: 'NVIDIA', aliases: ['nvidia'], prefixes: ['nemotron', 'nvidia'] },
  { key: 'microsoft', name: 'Microsoft', enName: 'Microsoft', aliases: ['microsoft'], prefixes: ['phi-', 'wizardlm'] },
  { key: 'amazon-nova', name: 'Amazon', enName: 'Amazon', aliases: ['amazon', 'amazon-nova', 'aws-bedrock'], prefixes: ['nova-'] },
  { key: 'perplexity', name: 'Perplexity', enName: 'Perplexity', aliases: ['perplexity'], prefixes: ['sonar'] },
  { key: 'baai', name: '智源 BAAI', enName: 'BAAI', aliases: ['baai'], prefixes: ['bge-'] },
];

export function resolveVendorMeta(publisherId?: string, modelId?: string, locale?: 'zh' | 'en'): VendorMeta {
  const en = isEnLocale(locale);
  const pickName = (item: (typeof VENDOR_CATALOG)[number]) => (en ? item.enName : item.name);
  const pub = (publisherId ?? '').trim().toLowerCase();
  if (pub && pub !== 'unknown') {
    const byAlias = VENDOR_CATALOG.findIndex((v) => v.aliases.includes(pub));
    if (byAlias >= 0) {
      return { key: VENDOR_CATALOG[byAlias].key, name: pickName(VENDOR_CATALOG[byAlias]), order: byAlias };
    }
  }

  const rawModel = (modelId ?? '').trim().toLowerCase();
  if (rawModel) {
    const cleaned = rawModel.replace(/^accounts\/fireworks\/models\//, '').replace(/^pro\//, '').replace(/^lora\//, '');
    const slashIdx = cleaned.indexOf('/');
    if (slashIdx > 0) {
      const org = cleaned.slice(0, slashIdx);
      const byOrg = VENDOR_CATALOG.findIndex((v) => v.aliases.includes(org));
      if (byOrg >= 0) {
        return { key: VENDOR_CATALOG[byOrg].key, name: pickName(VENDOR_CATALOG[byOrg]), order: byOrg };
      }
    }
    const slug = slashIdx >= 0 ? cleaned.slice(slashIdx + 1) : cleaned;
    const byPrefix = VENDOR_CATALOG.findIndex((v) =>
      v.prefixes.some((p) => {
        if (p === 'o1' || p === 'o3' || p === 'o4') {
          return slug === p || slug.startsWith(`${p}-`);
        }
        return slug.startsWith(p);
      }),
    );
    if (byPrefix >= 0) {
      return { key: VENDOR_CATALOG[byPrefix].key, name: pickName(VENDOR_CATALOG[byPrefix]), order: byPrefix };
    }
  }

  if (pub && pub !== 'unknown') {
    return { key: pub, name: publisherId!.trim(), order: 500 };
  }
  return { key: 'other', name: en ? 'Other Vendors' : '其他厂商', order: 999 };
}
