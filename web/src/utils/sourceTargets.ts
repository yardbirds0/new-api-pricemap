import type {
  SourceData,
  SourceTargetAuthType,
  SourceTargetConfig,
  SourceTargetItem,
  SourceTargetLatest,
  SourceTargetRole,
} from '../types/api';

export type TargetLocale = 'zh' | 'en';
export type TargetTone = 'neutral' | 'accent' | 'success' | 'warn' | 'danger';

export const SOURCE_TARGET_ROLES: SourceTargetRole[] = [
  'pricing',
  'release_dates',
  'capabilities',
  'performance',
];

export const SOURCE_TARGET_AUTH_TYPES: SourceTargetAuthType[] = [
  'bearer',
  'x-api-key',
  'x-goog-api-key',
];

export const CAPABILITY_PARSER_TYPES = [
  'json',
  'table',
  'document',
  'index',
  'id_list',
  'evidence',
] as const;

const TARGET_ID_REGEX = /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$/;

const FORBIDDEN_QUERY_KEYS = new Set([
  'key',
  'api_key',
  'apikey',
  'access_token',
  'token',
  'authorization',
  'signature',
  'x-amz-signature',
]);

const DERIVED_OR_FORBIDDEN_KEYS = new Set([
  'latest',
  'credential_configured',
  'legacy',
  'api_key',
  'token',
  'authorization',
  'headers',
  'secret_ref',
]);

export function getTargetRoleLabel(role: string, locale: TargetLocale = 'zh'): string {
  const en = locale === 'en';
  switch (role) {
    case 'pricing':
      return en ? 'Pricing' : '价格';
    case 'release_dates':
      return en ? 'Release Dates' : '发布日期';
    case 'capabilities':
      return en ? 'Specs & Capabilities' : '规格与能力';
    case 'performance':
      return en ? 'Performance' : '性能';
    default:
      return role || (en ? 'Other' : '其他');
  }
}

export function getTargetRoleShortLabel(role: string, locale: TargetLocale = 'zh'): string {
  const en = locale === 'en';
  switch (role) {
    case 'pricing':
      return en ? 'Price' : '价格';
    case 'release_dates':
      return en ? 'Release' : '发布日期';
    case 'capabilities':
      return en ? 'Specs' : '规格';
    case 'performance':
      return en ? 'Perf' : '性能';
    default:
      return role;
  }
}

export function getTargetRoleTone(role: string): TargetTone {
  switch (role) {
    case 'pricing':
      return 'accent';
    case 'release_dates':
      return 'neutral';
    case 'capabilities':
      return 'success';
    case 'performance':
      return 'warn';
    default:
      return 'neutral';
  }
}

export function getAuthTypeLabel(authType?: string): string {
  switch (authType) {
    case 'bearer':
      return 'Bearer';
    case 'x-api-key':
      return 'x-api-key';
    case 'x-goog-api-key':
      return 'x-goog-api-key';
    default:
      return authType || '';
  }
}

export function isTargetEnabled(target: Pick<SourceTargetConfig, 'enabled'>): boolean {
  return target.enabled !== false;
}

export function isLegacyRole(role: string): boolean {
  return role === 'pricing' || role === 'release_dates';
}

export function hasTargetAuth(target: Pick<SourceTargetConfig, 'auth'>): boolean {
  return Boolean(target.auth && typeof target.auth.type === 'string' && target.auth.type.trim() !== '');
}

/**
 * Strip server-derived fields (`latest`, `credential_configured`, `legacy`) and any forbidden
 * secret keys before writing back to `PUT /sources/{id}`, while preserving advanced preset
 * properties (`parser`, `profile`, `conditions`, `provider_id`, `origin`, `match_only`, etc.).
 */
export function stripDerivedTargetFields(
  target: SourceTargetItem | SourceTargetConfig,
): SourceTargetConfig {
  const cleaned: Record<string, any> = {};
  for (const [k, v] of Object.entries(target)) {
    if (DERIVED_OR_FORBIDDEN_KEYS.has(k.toLowerCase())) continue;
    if (v === undefined) continue;
    cleaned[k] = typeof v === 'object' && v !== null ? structuredClone(v) : v;
  }
  if (cleaned.auth && typeof cleaned.auth === 'object') {
    const authType = typeof cleaned.auth.type === 'string' ? cleaned.auth.type.trim() : '';
    if (authType) {
      cleaned.auth = { type: authType };
    } else {
      delete cleaned.auth;
    }
  }
  cleaned.url = typeof cleaned.url === 'string' ? cleaned.url.trim() : '';
  return cleaned as SourceTargetConfig;
}

export function urlHasCredentialParam(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    if (parsed.username || parsed.password) return true;
    for (const key of parsed.searchParams.keys()) {
      if (FORBIDDEN_QUERY_KEYS.has(key.toLowerCase())) {
        return true;
      }
    }
    return false;
  } catch {
    return false;
  }
}

export function isValidTargetUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return false;
    }
    if (!parsed.hostname) return false;
    return !urlHasCredentialParam(raw);
  } catch {
    return false;
  }
}

export function validateTargetDraft(
  draft: SourceTargetConfig,
  options: {
    existingIds: string[];
    editingOriginalId?: string | null;
    locale?: TargetLocale;
  },
): string | null {
  const en = options.locale === 'en';
  const id = (draft.id ?? '').trim();
  if (!id || !TARGET_ID_REGEX.test(id)) {
    return en
      ? 'Target ID must start with a letter or digit and contain only letters, digits, ".", "_", or "-" (max 64 chars).'
      : '入口 ID 须以字母或数字开头，仅允许字母、数字、点、下划线和连字符（最多 64 位）。';
  }
  if (id.startsWith('legacy-')) {
    return en
      ? 'Target ID cannot use the reserved prefix "legacy-".'
      : '入口 ID 不能使用保留前缀 legacy-。';
  }
  const conflict = options.existingIds.some(
    (other) => other === id && other !== options.editingOriginalId,
  );
  if (conflict) {
    return en ? `Target ID "${id}" already exists.` : `入口 ID「${id}」已存在。`;
  }

  if (!SOURCE_TARGET_ROLES.includes(draft.role)) {
    return en ? 'Unsupported collection role.' : '不支持的采集用途 role。';
  }

  const rawUrl = (draft.url ?? '').trim();
  if (rawUrl !== '' && !isValidTargetUrl(rawUrl)) {
    return en
      ? 'URL must be a valid HTTP(S) address and must not include API keys or credentials.'
      : '采集 URL 须为合法的 HTTP(S) 地址，且不得携带 API Key 或凭据参数。';
  }

  const authType = draft.auth?.type?.trim() || '';
  if (authType) {
    if (!SOURCE_TARGET_AUTH_TYPES.includes(authType as SourceTargetAuthType)) {
      return en ? 'Unsupported authentication type.' : '不支持的鉴权方式。';
    }
    if (isLegacyRole(draft.role)) {
      return en
        ? 'Authenticated targets are only supported for capabilities and performance roles.'
        : '仅「规格与能力」和「性能」入口支持配置鉴权方式。';
    }
    if (rawUrl !== '' && !rawUrl.startsWith('https://')) {
      return en
        ? 'Authenticated targets must use an HTTPS URL.'
        : '带鉴权的采集入口必须使用 HTTPS 地址。';
    }
  }

  const parser = draft.parser;
  const parserType = typeof parser?.type === 'string' ? parser.type.trim() : '';

  if (draft.role === 'pricing' && parser && Object.keys(parser).length > 0 && parserType !== 'json_models') {
    return en
      ? 'Custom pricing targets must use parser.type = "json_models" (or leave parser empty to use the vendor default).'
      : '自定义价格入口仅支持 json_models 解析规则，留空则沿用厂商默认规则。';
  }

  if (!isLegacyRole(draft.role) && rawUrl !== '') {
    if (!(CAPABILITY_PARSER_TYPES as readonly string[]).includes(parserType)) {
      return en
        ? 'Please select a parser type (json, table, document, index, id_list, or evidence) when URL is set.'
        : '配置 URL 后，请指定支持的解析类型（json / table / document / index / id_list / evidence）。';
    }
    if (parserType === 'json' || parserType === 'table') {
      const idField = typeof parser?.id_field === 'string' ? parser.id_field.trim() : '';
      const fields = parser?.fields;
      const hasFields = Boolean(fields && typeof fields === 'object' && Object.keys(fields).length > 0);
      if (!idField || !hasFields) {
        return en
          ? 'JSON and table parsers require both id_field and at least one field mapping.'
          : 'JSON 或表格解析规则需要填写模型标识字段 (id_field) 以及至少一条字段映射 (fields)。';
      }
    }
    if (typeof parser?.link_pattern === 'string' && parser.link_pattern.trim() !== '') {
      try {
        new RegExp(parser.link_pattern);
      } catch {
        return en ? 'link_pattern is not a valid regular expression.' : 'link_pattern 不是有效的正则表达式。';
      }
    }
  }

  return null;
}

export function buildSourceDataWithExplicitTargetUpsert(
  rawSourceData: SourceData,
  target: SourceTargetConfig,
  options: {
    editingOriginalId?: string | null;
    adoptLegacyUrlsForRole?: boolean;
  } = {},
): SourceData {
  const cleanedTarget = stripDerivedTargetFields(target);
  const existingTargets = Array.isArray(rawSourceData.targets)
    ? rawSourceData.targets.map(stripDerivedTargetFields)
    : [];

  let nextTargets = [...existingTargets];

  // If user adds the first explicit pricing/release_dates target and asks to preserve existing legacy URLs,
  // carry them over into explicit targets so taking over the role does not silently drop existing URLs.
  if (
    options.adoptLegacyUrlsForRole &&
    isLegacyRole(cleanedTarget.role) &&
    !existingTargets.some((t) => t.role === cleanedTarget.role)
  ) {
    const legacyUrls =
      cleanedTarget.role === 'pricing'
        ? (rawSourceData.pricing?.urls ?? (rawSourceData.parser?.url ? [rawSourceData.parser.url] : []))
        : (rawSourceData.release_dates?.urls ?? []);
    const usedIds = new Set(nextTargets.map((t) => t.id));
    usedIds.add(cleanedTarget.id);
    legacyUrls.forEach((u, idx) => {
      const trimmed = (u || '').trim();
      if (!trimmed || trimmed === cleanedTarget.url) return;
      let candidateId = `${cleanedTarget.role}-default${idx > 0 ? `-${idx + 1}` : ''}`;
      let suffix = 2;
      while (usedIds.has(candidateId)) {
        candidateId = `${cleanedTarget.role}-default-${suffix++}`;
      }
      usedIds.add(candidateId);
      nextTargets.push({
        id: candidateId,
        role: cleanedTarget.role,
        enabled: true,
        url: trimmed,
      });
    });
  }

  const editIdx = options.editingOriginalId
    ? nextTargets.findIndex((t) => t.id === options.editingOriginalId)
    : -1;
  if (editIdx >= 0) {
    nextTargets[editIdx] = cleanedTarget;
  } else {
    nextTargets.push(cleanedTarget);
  }

  return {
    ...rawSourceData,
    targets: nextTargets,
  };
}

export function buildSourceDataWithExplicitTargetRemove(
  rawSourceData: SourceData,
  targetId: string,
): SourceData {
  const existingTargets = Array.isArray(rawSourceData.targets)
    ? rawSourceData.targets.map(stripDerivedTargetFields)
    : [];
  const nextTargets = existingTargets.filter((t) => t.id !== targetId);
  // Explicitly pass [] when empty so backend clears explicit targets instead of retaining old ones.
  return {
    ...rawSourceData,
    targets: nextTargets,
  };
}

export function buildSourceDataWithLegacyUrlEdit(
  rawSourceData: SourceData,
  role: 'pricing' | 'release_dates',
  oldUrl: string,
  newUrl: string,
): SourceData {
  const trimmedNew = newUrl.trim();
  const next: SourceData = { ...rawSourceData };

  if (role === 'pricing') {
    const existingUrls = [...(rawSourceData.pricing?.urls ?? [])];
    const idx = existingUrls.indexOf(oldUrl);
    if (idx >= 0) {
      if (trimmedNew) {
        existingUrls[idx] = trimmedNew;
      } else {
        existingUrls.splice(idx, 1);
      }
    } else if (trimmedNew) {
      existingUrls.unshift(trimmedNew);
    }
    next.pricing = {
      ...(rawSourceData.pricing ?? {}),
      urls: existingUrls,
    };
    if (rawSourceData.parser && (!rawSourceData.parser.url || rawSourceData.parser.url === oldUrl)) {
      next.parser = {
        ...rawSourceData.parser,
        url: trimmedNew || existingUrls[0] || '',
      };
    }
  } else {
    const existingUrls = [...(rawSourceData.release_dates?.urls ?? [])];
    const idx = existingUrls.indexOf(oldUrl);
    if (idx >= 0) {
      if (trimmedNew) {
        existingUrls[idx] = trimmedNew;
      } else {
        existingUrls.splice(idx, 1);
      }
    } else if (trimmedNew) {
      existingUrls.unshift(trimmedNew);
    }
    next.release_dates = {
      ...(rawSourceData.release_dates ?? {}),
      urls: existingUrls,
      retrieval: rawSourceData.release_dates?.retrieval || 'http_get',
    };
  }

  return next;
}

export interface TargetLatestStatusSummary {
  label: string;
  tone: TargetTone;
  metricText?: string;
}

export function describeTargetLatestStatus(
  latest: SourceTargetLatest | undefined,
  locale: TargetLocale = 'zh',
): TargetLatestStatusSummary {
  const en = locale === 'en';
  if (!latest || !latest.status) {
    return {
      label: en ? 'Not refreshed yet' : '尚未刷新',
      tone: 'neutral',
    };
  }

  const metrics: string[] = [];
  if (typeof latest.records_matched === 'number') {
    metrics.push(
      en ? `${latest.records_matched} matched` : `匹配 ${latest.records_matched} 条`,
    );
  }
  if (typeof latest.models_updated === 'number') {
    metrics.push(
      en ? `${latest.models_updated} updated` : `更新 ${latest.models_updated} 模型`,
    );
  }
  if (typeof latest.normalized_models === 'number' && latest.normalized_models > 0 && metrics.length === 0) {
    metrics.push(
      en ? `${latest.normalized_models} models` : `提取 ${latest.normalized_models} 模型`,
    );
  }
  if (typeof latest.release_dates_updated === 'number' && latest.release_dates_updated > 0) {
    metrics.push(
      en ? `${latest.release_dates_updated} dates` : `更新 ${latest.release_dates_updated} 日期`,
    );
  }
  const metricText = metrics.length > 0 ? metrics.join(' · ') : undefined;

  switch (latest.status) {
    case 'normalized':
      return {
        label: en ? 'Synced' : '已同步',
        tone: 'success',
        metricText,
      };
    case 'fetched_requires_extraction':
      return {
        label: en
          ? 'Fetched (no new structured data)'
          : '已获取网页，未识别可入库的新数据',
        tone: 'accent',
        metricText,
      };
    case 'partial_failure':
      return {
        label: en ? 'Partial success' : '部分成功',
        tone: 'warn',
        metricText,
      };
    case 'failed':
      return {
        label: en ? 'Refresh failed' : '刷新失败',
        tone: 'danger',
      };
    default:
      return {
        label: latest.status,
        tone: 'neutral',
        metricText,
      };
  }
}

export interface SourceTargetsSummary {
  total: number;
  pricingConfigured: number;
  releaseConfigured: number;
  capabilitiesConfigured: number;
  capabilitiesEmpty: number;
  performanceConfigured: number;
  performanceEmpty: number;
  authRequired: number;
}

export function summarizeSourceTargets(data: SourceData): SourceTargetsSummary {
  const explicit = Array.isArray(data.targets) ? data.targets : [];
  const hasExplicitPricing = explicit.some((t) => t.role === 'pricing');
  const hasExplicitRelease = explicit.some((t) => t.role === 'release_dates');

  let pricingConfigured = 0;
  let releaseConfigured = 0;
  let capabilitiesConfigured = 0;
  let capabilitiesEmpty = 0;
  let performanceConfigured = 0;
  let performanceEmpty = 0;
  let authRequired = 0;

  for (const t of explicit) {
    const hasUrl = Boolean((t.url || '').trim());
    if (hasTargetAuth(t)) authRequired++;
    if (t.role === 'pricing' && hasUrl) pricingConfigured++;
    if (t.role === 'release_dates' && hasUrl) releaseConfigured++;
    if (t.role === 'capabilities') {
      if (hasUrl) capabilitiesConfigured++;
      else capabilitiesEmpty++;
    }
    if (t.role === 'performance') {
      if (hasUrl) performanceConfigured++;
      else performanceEmpty++;
    }
  }

  if (!hasExplicitPricing) {
    const urls = data.pricing?.urls?.filter((u) => u.trim()) ?? [];
    pricingConfigured = urls.length || (data.parser?.url ? 1 : 0);
  }
  if (!hasExplicitRelease) {
    const urls = data.release_dates?.urls?.filter((u) => u.trim()) ?? [];
    releaseConfigured = urls.length;
  }

  const total =
    explicit.length +
    (hasExplicitPricing ? 0 : pricingConfigured) +
    (hasExplicitRelease ? 0 : releaseConfigured);

  return {
    total,
    pricingConfigured,
    releaseConfigured,
    capabilitiesConfigured,
    capabilitiesEmpty,
    performanceConfigured,
    performanceEmpty,
    authRequired,
  };
}
