import type { ModelData, PriceData, Resource, SourceData } from '../../types/api';
import {
  buildChannelOnlyModelSet,
  isChannelReferenceModel,
  isOfficialPriceRecord,
} from '../../utils/catalogScope';
import { formatCleanRate, resolveVendorMeta } from '../../utils/decimalPricing';
import type { SiteRoute } from './siteModels';

export interface OfficialCatalogOption {
  modelResourceId: string;
  officialId: string;
  displayName?: string;
  publisherId: string;
  vendorKey: string;
  vendorName: string;
  vendorOrder: number;
  basis: 'official' | 'channel' | 'retail' | string;
  sourceId: string;
  sourceName: string;
  priceHint: string | null;
  isUnprefixed: boolean;
  isLegacy?: boolean;
  legacyNote?: string;
}

export interface RankedOfficialOption extends OfficialCatalogOption {
  similarity: number;
  matchReason: 'exact' | 'core' | 'similar' | 'search';
}

export interface OutboundChannelTarget {
  offeringId: string;
  channelId: number;
  channelName: string;
  channelEnabled: boolean;
  upstreamModel: string;
  hasExplicitMapping: boolean;
  isDraftChange: boolean;
  previousOutbound?: string;
}

export interface OutboundModelRow {
  outboundModel: string;
  initialLetter: string;
  vendorKey: string;
  vendorName: string;
  vendorOrder: number;
  targets: OutboundChannelTarget[];
  enabledChannelCount: number;
  hasDraftChanges: boolean;
}

function stripOrgPrefix(raw: string): string {
  let clean = raw.trim().toLowerCase();
  clean = clean
    .replace(/^accounts\/fireworks\/models\//, '')
    .replace(/^pro\//, '')
    .replace(/^lora\//, '');
  const idx = clean.lastIndexOf('/');
  return idx >= 0 ? clean.slice(idx + 1) : clean;
}

const NOISE_SUFFIX_RE =
  /-(?:ga|beta|alpha|latest|preview|exp|experimental|instruct|it|20\d{6}|\d{6}|\d{4}-\d{2}-\d{2})(?=-|$)/g;

function essentialSlug(raw: string): string {
  const core = stripOrgPrefix(raw);
  const stripped = core.replace(NOISE_SUFFIX_RE, '').replace(/-+/g, '-').replace(/^-|-$/g, '');
  return stripped || core;
}

function splitSlugTokens(slug: string): string[] {
  return slug
    .toLowerCase()
    .split(/[-_/\s:]+/)
    .map((t) => t.trim())
    .filter(Boolean);
}

function extractVersionTokens(tokens: string[]): string[] {
  const versions: string[] = [];
  for (const t of tokens) {
    // Match v3, v3.2, v4.1, r1, m2.5, 3.5, 4o, 5.2, a13b, 7b, 70b, etc.
    if (/^[vrm]?\d+(?:\.\d+)?[a-z]?$/.test(t) && !/^(?:20\d{6}|\d{6})$/.test(t)) {
      versions.push(t.replace(/^v(?=\d)/, ''));
    }
  }
  return versions;
}

function bigrams(str: string): Set<string> {
  const s = str.replace(/[-_/\s.]/g, '').toLowerCase();
  const out = new Set<string>();
  if (s.length < 2) {
    if (s) out.add(s);
    return out;
  }
  for (let i = 0; i < s.length - 1; i++) {
    out.add(s.slice(i, i + 2));
  }
  return out;
}

function diceSimilarity(a: string, b: string): number {
  const ba = bigrams(a);
  const bb = bigrams(b);
  if (ba.size === 0 || bb.size === 0) return 0;
  let overlap = 0;
  for (const gram of ba) {
    if (bb.has(gram)) overlap++;
  }
  return (2 * overlap) / (ba.size + bb.size);
}

export function computeModelSimilarity(
  upstreamModel: string,
  candidateOfficialId: string,
  candidateBasis = 'official',
): { similarity: number; reason: 'exact' | 'core' | 'similar' } {
  const upRaw = upstreamModel.trim().toLowerCase();
  const candRaw = candidateOfficialId.trim().toLowerCase();
  if (!upRaw || !candRaw) return { similarity: 0, reason: 'similar' };

  const isUnprefixedClean = !candRaw.includes('/') && !candRaw.includes(':');
  const isOfficialClean = candidateBasis === 'official' && isUnprefixedClean;
  const cleanBonus = isOfficialClean ? 2 : isUnprefixedClean ? 2 : 0;
  const prefixPenalty = candRaw.includes('/') || candRaw.includes(':') ? 2 : 0;

  if (upRaw === candRaw) {
    return {
      similarity: Math.max(90, Math.min(100, 98 + cleanBonus - prefixPenalty)),
      reason: 'exact',
    };
  }

  const upCore = stripOrgPrefix(upRaw);
  const candCore = stripOrgPrefix(candRaw);
  if (upCore === candCore) {
    return {
      similarity: Math.max(90, Math.min(99, 97 + cleanBonus - prefixPenalty)),
      reason: 'core',
    };
  }

  const upEss = essentialSlug(upRaw);
  const candEss = essentialSlug(candRaw);
  if (upEss === candEss) {
    return { similarity: Math.min(98, 94 + cleanBonus), reason: 'core' };
  }

  const upTokens = splitSlugTokens(upEss);
  const candTokens = splitSlugTokens(candEss);
  const upFamily = upTokens[0] ?? '';
  const candFamily = candTokens[0] ?? '';

  const dice = diceSimilarity(upEss, candEss);

  // Token Jaccard
  const upSet = new Set(upTokens);
  const candSet = new Set(candTokens);
  let sharedTokens = 0;
  for (const t of upSet) {
    if (candSet.has(t)) sharedTokens++;
  }
  const unionSize = new Set([...upTokens, ...candTokens]).size || 1;
  const tokenJaccard = sharedTokens / unionSize;

  let score = dice * 42 + tokenJaccard * 34;

  // Family alignment
  if (upFamily && candFamily) {
    if (upFamily === candFamily) {
      score += 16;
    } else if (upFamily.startsWith(candFamily) || candFamily.startsWith(upFamily)) {
      score += 8;
    } else {
      score -= 18;
    }
  }

  // Version sensitivity (e.g. v3 vs v3.2 vs v4 vs v4.1)
  const upVers = extractVersionTokens(upTokens);
  const candVers = extractVersionTokens(candTokens);
  if (upVers.length > 0 && candVers.length > 0) {
    const u0 = upVers[0];
    const c0 = candVers[0];
    if (u0 === c0) {
      score += 10;
    } else if (u0.split('.')[0] === c0.split('.')[0]) {
      // Same major version (e.g., 4.1 vs 4, or 3.2 vs 3)
      score -= 3;
    } else {
      // Different major version (e.g., 3 vs 4)
      score -= 14;
    }
  }

  score += cleanBonus * 1.5;

  const clamped = Math.max(0, Math.min(93, Math.round(score)));
  return { similarity: clamped, reason: 'similar' };
}

function buildPriceHint(price?: PriceData): string | null {
  if (!price || !price.components?.length) return null;
  const sym = (price.currency || 'USD').toUpperCase() === 'CNY' ? '¥' : '$';
  const toPer1M = (dim: string): string | null => {
    const c = price.components?.find((item) => item.dimension === dim && item.unit === 'token');
    if (!c) return null;
    const amt = Number(c.amount);
    const unit = Number(c.unit_size || '1000000');
    if (!Number.isFinite(amt) || !Number.isFinite(unit) || unit <= 0) return null;
    return formatCleanRate(String((amt * 1_000_000) / unit), 4);
  };
  const inStr = toPer1M('input');
  const outStr = toPer1M('output');
  if (!inStr && !outStr) return null;
  return `${sym}${inStr ?? '—'} / ${sym}${outStr ?? '—'}`;
}

export function buildOfficialModelCatalog(
  models: Resource<ModelData>[],
  prices: Resource<PriceData>[],
  sources: Resource<SourceData>[],
): OfficialCatalogOption[] {
  const sourceMap = new Map<string, Resource<SourceData>>();
  for (const s of sources) sourceMap.set(s.id, s);

  const modelMap = new Map<string, Resource<ModelData>>();
  for (const m of models) modelMap.set(m.id, m);

  const channelOnlyModelIds = buildChannelOnlyModelSet(prices);

  // Best OFFICIAL price per model_id: strictly exclude aggregator / channel reference prices
  const bestPriceByModel = new Map<string, PriceData>();
  const rankPrice = (p: PriceData): number => {
    const currScore = (p.currency || '').toUpperCase() === 'USD' ? 5 : 2;
    const hasToken = p.components?.some((c) => c.dimension === 'input' && c.unit === 'token') ? 3 : 0;
    return 30 + currScore + hasToken;
  };

  for (const p of prices) {
    if (
      p.data.origin !== 'collector' &&
      p.data.origin !== 'bundled_baseline' &&
      p.data.origin !== 'local'
    ) {
      continue;
    }
    if (!p.data.components?.length) continue;
    const m = modelMap.get(p.data.model_id);
    const srcId = p.data.source_id || p.data.provider_id || m?.data.source_id || '';
    if (!isOfficialPriceRecord(p.data, m?.data, sourceMap.get(srcId)?.data)) {
      continue;
    }
    const existing = bestPriceByModel.get(p.data.model_id);
    if (!existing || rankPrice(p.data) > rankPrice(existing)) {
      bestPriceByModel.set(p.data.model_id, p.data);
    }
  }

  // Deduplicate by lowercase officialId, preferring official basis & clean casing
  const byOfficialKey = new Map<string, OfficialCatalogOption>();

  const considerEntry = (opt: OfficialCatalogOption) => {
    const key = opt.officialId.trim().toLowerCase();
    if (!key) return;
    const prev = byOfficialKey.get(key);
    if (!prev) {
      byOfficialKey.set(key, opt);
      return;
    }
    const prevScore =
      (prev.basis === 'official' ? 10 : 0) +
      (prev.priceHint ? 5 : 0) +
      (!prev.isLegacy ? 2 : 0);
    const nextScore =
      (opt.basis === 'official' ? 10 : 0) +
      (opt.priceHint ? 5 : 0) +
      (!opt.isLegacy ? 2 : 0);
    if (nextScore > prevScore) {
      byOfficialKey.set(key, opt);
    }
  };

  // First include all official models referenced in official prices (exact match with 官方模型列表)
  for (const [modelId, priceData] of bestPriceByModel.entries()) {
    const m = modelMap.get(modelId);
    if (m && isChannelReferenceModel(m, channelOnlyModelIds)) continue;
    const officialId = (m?.data.official_id || modelId).trim();
    if (!officialId) continue;
    const publisherId = m?.data.publisher_id || 'unknown';
    const vendor = resolveVendorMeta(publisherId, officialId);
    const sourceId = priceData.source_id || priceData.provider_id || m?.data.source_id || '';
    const sourceName = sourceMap.get(sourceId)?.data.name || sourceId || vendor.name;
    const isLegacy = Boolean(
      priceData.legacy ||
        m?.data.legacy ||
        m?.data.status === 'legacy' ||
        priceData.status === 'historical_reference',
    );
    const legacyNote = priceData.legacy_note || m?.data.legacy_note;
    considerEntry({
      modelResourceId: m?.id || modelId,
      officialId,
      displayName: m?.data.display_name,
      publisherId,
      vendorKey: vendor.key,
      vendorName: vendor.name,
      vendorOrder: vendor.order,
      basis: 'official',
      sourceId,
      sourceName,
      priceHint: buildPriceHint(priceData),
      isUnprefixed: !officialId.includes('/'),
      isLegacy,
      legacyNote,
    });
  }

  // Also include any remaining local first-party catalog models (strictly excluding aggregators / channel models)
  for (const m of models) {
    if (isChannelReferenceModel(m, channelOnlyModelIds)) continue;
    const officialId = (m.data.official_id || '').trim();
    if (!officialId) continue;
    const priceData = bestPriceByModel.get(m.id);
    const publisherId = m.data.publisher_id || 'unknown';
    const vendor = resolveVendorMeta(publisherId, officialId);
    const sourceId = m.data.source_id || '';
    const sourceName = sourceMap.get(sourceId)?.data.name || sourceId || vendor.name;
    const isLegacy = Boolean(
      priceData?.legacy ||
        m.data.legacy ||
        m.data.status === 'legacy' ||
        priceData?.status === 'historical_reference',
    );
    const legacyNote = priceData?.legacy_note || m.data.legacy_note;
    considerEntry({
      modelResourceId: m.id,
      officialId,
      displayName: m.data.display_name,
      publisherId,
      vendorKey: vendor.key,
      vendorName: vendor.name,
      vendorOrder: vendor.order,
      basis: 'official',
      sourceId,
      sourceName,
      priceHint: buildPriceHint(priceData),
      isUnprefixed: !officialId.includes('/'),
      isLegacy,
      legacyNote,
    });
  }

  return Array.from(byOfficialKey.values()).sort(
    (a, b) => a.vendorOrder - b.vendorOrder || a.officialId.localeCompare(b.officialId),
  );
}

export function rankOfficialModelsForUpstream(
  upstreamModel: string,
  catalog: OfficialCatalogOption[],
  searchQuery = '',
  limit = 60,
): RankedOfficialOption[] {
  const q = searchQuery.trim().toLowerCase();

  if (!q) {
    const scored: RankedOfficialOption[] = catalog
      .filter((item) => !/:(?:batch|free|extended)$/i.test(item.officialId))
      .map((item) => {
        const { similarity, reason } = computeModelSimilarity(
          upstreamModel,
          item.officialId,
          item.basis,
        );
        return { ...item, similarity, matchReason: reason };
      });
    scored.sort(
      (a, b) =>
        b.similarity - a.similarity ||
        (a.basis === 'official' ? -1 : 0) - (b.basis === 'official' ? -1 : 0) ||
        (a.isUnprefixed === b.isUnprefixed ? 0 : a.isUnprefixed ? -1 : 1) ||
        a.officialId.length - b.officialId.length ||
        a.vendorOrder - b.vendorOrder ||
        a.officialId.localeCompare(b.officialId),
    );

    // Deduplicate channel-prefixed copies of the same stripped slug so top suggestions stay distinct
    const deduped: RankedOfficialOption[] = [];
    const seenCanonical = new Set<string>();
    for (const item of scored) {
      const canonicalKey = stripOrgPrefix(item.officialId).toLowerCase();
      if (seenCanonical.has(canonicalKey) && item.basis !== 'official') {
        continue;
      }
      seenCanonical.add(canonicalKey);
      deduped.push(item);
      if (deduped.length >= limit) break;
    }
    return deduped;
  }

  const terms = q.split(/\s+/).filter(Boolean);
  const matched: { option: RankedOfficialOption; searchRank: number }[] = [];

  for (const item of catalog) {
    const idLower = item.officialId.toLowerCase();
    const haystack = `${idLower} ${(item.displayName ?? '').toLowerCase()} ${item.vendorName.toLowerCase()} ${item.publisherId.toLowerCase()} ${item.sourceName.toLowerCase()}`;
    if (!terms.every((t) => haystack.includes(t))) continue;

    const { similarity } = computeModelSimilarity(upstreamModel, item.officialId, item.basis);
    let searchRank = 50;
    if (idLower === q) searchRank = 100;
    else if (stripOrgPrefix(idLower) === q) searchRank = 95;
    else if (idLower.startsWith(q)) searchRank = 88;
    else if (stripOrgPrefix(idLower).startsWith(q)) searchRank = 84;
    else if (idLower.includes(q)) searchRank = 75;

    matched.push({
      option: { ...item, similarity, matchReason: 'search' },
      searchRank,
    });
  }

  matched.sort(
    (a, b) =>
      b.searchRank - a.searchRank ||
      b.option.similarity - a.option.similarity ||
      (a.option.isUnprefixed === b.option.isUnprefixed ? 0 : a.option.isUnprefixed ? -1 : 1) ||
      a.option.vendorOrder - b.option.vendorOrder ||
      a.option.officialId.localeCompare(b.option.officialId),
  );

  return matched.slice(0, limit).map((m) => m.option);
}

export function getInitialLetter(modelName: string): string {
  const clean = stripOrgPrefix(modelName).trim();
  const first = clean.charAt(0).toUpperCase();
  return /^[A-Z]$/.test(first) ? first : '#';
}

export function buildOutboundModelSummary(
  routes: SiteRoute[],
  drafts: Record<string, string> = {},
  sortBy: 'name' | 'vendor' = 'name',
): OutboundModelRow[] {
  const map = new Map<string, OutboundChannelTarget[]>();

  for (const r of routes) {
    const rawDraft = drafts[r.offering.id];
    const trimmedDraft = rawDraft !== undefined ? rawDraft.trim() : '';
    const effectiveOutbound = trimmedDraft || r.name;
    const isDraftChange = Boolean(trimmedDraft && trimmedDraft !== r.name);

    const list = map.get(effectiveOutbound) ?? [];
    list.push({
      offeringId: r.offering.id,
      channelId: Number(r.channel.data.id),
      channelName:
        r.channel.data.name ||
        (typeof window !== 'undefined' && window.localStorage?.getItem('pricemap_locale') === 'en'
          ? `Channel #${r.channel.data.id}`
          : `渠道 #${r.channel.data.id}`),
      channelEnabled: Number(r.channel.data.status) === 1,
      upstreamModel: r.upstream,
      hasExplicitMapping: r.hasExplicitMapping || isDraftChange,
      isDraftChange,
      previousOutbound: isDraftChange ? r.name : undefined,
    });
    map.set(effectiveOutbound, list);
  }

  const rows: OutboundModelRow[] = [];
  for (const [outboundModel, targets] of map.entries()) {
    // Sort targets: enabled channels first, then by channel ID, then upstream model
    targets.sort(
      (a, b) =>
        (a.channelEnabled === b.channelEnabled ? 0 : a.channelEnabled ? -1 : 1) ||
        a.channelId - b.channelId ||
        a.upstreamModel.localeCompare(b.upstreamModel),
    );
    const vendor = resolveVendorMeta(undefined, outboundModel);
    rows.push({
      outboundModel,
      initialLetter: getInitialLetter(outboundModel),
      vendorKey: vendor.key,
      vendorName: vendor.name,
      vendorOrder: vendor.order,
      targets,
      enabledChannelCount: targets.filter((t) => t.channelEnabled).length,
      hasDraftChanges: targets.some((t) => t.isDraftChange),
    });
  }

  if (sortBy === 'vendor') {
    rows.sort(
      (a, b) =>
        a.vendorOrder - b.vendorOrder ||
        a.outboundModel.localeCompare(b.outboundModel, undefined, { sensitivity: 'base' }),
    );
  } else {
    rows.sort((a, b) =>
      a.outboundModel.localeCompare(b.outboundModel, undefined, { sensitivity: 'base' }),
    );
  }

  return rows;
}
