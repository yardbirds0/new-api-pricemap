import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import ts from 'typescript';

async function loadTsModule(relPath, importMap = {}) {
  let source = await fs.readFile(new URL(relPath, import.meta.url), 'utf8');
  for (const [specifier, dataUrl] of Object.entries(importMap)) {
    source = source.replaceAll(`'${specifier}'`, `'${dataUrl}'`);
  }
  const js = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  const url = 'data:text/javascript;base64,' + Buffer.from(js).toString('base64');
  const mod = await import(url);
  return { mod, url };
}

const { mod: siteModelsMod } = await loadTsModule('../src/pages/models/siteModels.ts');
const { configuredSiteRoutes } = siteModelsMod;

const channel = (id, extra = {}) => ({
  id: `channel-${id}`,
  data: { id, instance_id: 'site', models: 'public-model', status: 1, ...extra },
});
const offer = (id, channelId, extra = {}) => ({
  id,
  data: {
    instance_id: 'site',
    channel_id: channelId,
    downstream_model: 'public-model',
    upstream_model: 'upstream-model',
    enabled_in_channel: true,
    ...extra,
  },
});

const channels = [
  channel(1, { model_mapping: JSON.stringify({ 'public-model': 'upstream-model' }) }),
  channel(2, { status: 2, models: 'public-model,pass-model', model_mapping: null }),
  channel(3, { present_remotely: false }),
  channel(4, { instance_id: 'other' }),
];
const offerings = [
  offer('active', 1),
  offer('disabled', 2),
  offer('passthrough', 2, { downstream_model: 'pass-model', upstream_model: 'pass-model' }),
  offer('deleted-channel', 3),
  offer('other-site', 4, { instance_id: 'other' }),
  offer('discovered', 1, { enabled_in_channel: false }),
  offer('removed', 1, { remote_missing: true }),
  offer('unlisted', 1, { downstream_model: 'unlisted' }),
];
const groups = [
  { key: 'official-match', offerings: [{ id: 'active' }] },
  { key: 'official-only', offerings: [] },
];

const routes = configuredSiteRoutes('site', channels, offerings, groups);
assert.deepEqual(routes.map((r) => r.offering.id), ['passthrough', 'active', 'disabled']);
const activeRoute = routes.find((r) => r.offering.id === 'active');
const passRoute = routes.find((r) => r.offering.id === 'passthrough');
assert.equal(activeRoute.name, 'public-model');
assert.equal(activeRoute.upstream, 'upstream-model');
assert.equal(activeRoute.hasExplicitMapping, true);
assert.equal(activeRoute.existingMapping, 'public-model');
assert.equal(activeRoute.group.key, 'official-match');

// Pass-through without model_mapping JSON must report hasExplicitMapping = false ("未设置")
assert.equal(passRoute.hasExplicitMapping, false);
assert.equal(passRoute.existingMapping, undefined);
assert.deepEqual(configuredSiteRoutes('empty-site', channels, offerings, groups), []);

// Decimal pricing & ratio conversion tests
const { mod: pricingMod, url: pricingUrl } = await loadTsModule('../src/utils/decimalPricing.ts');
const {
  siteEntryToUsdRates,
  usdRatesToNewApiRatios,
  extractReferencePrice,
  compareSiteAndReferencePrice,
} = pricingMod;

const siteRates = siteEntryToUsdRates({
  configured: {
    ModelRatio: 0.07,
    CompletionRatio: 2,
  },
});
assert.equal(siteRates.inputUsd, '0.14');
assert.equal(siteRates.outputUsd, '0.28');
assert.equal(siteRates.cacheReadUsd, null); // Unknown is NOT zero
assert.equal(
  compareSiteAndReferencePrice(
    { configured: { billing_setting: { billing_mode: 'tiered_expr' } } },
    siteEntryToUsdRates({ configured: { billing_setting: { billing_mode: 'tiered_expr' } } }),
    null,
  ).kind,
  'custom_expr',
);

const compiled = usdRatesToNewApiRatios({
  inputUsd: '0.14',
  outputUsd: '0.28',
  cacheReadUsd: '',
});
assert.deepEqual(compiled.values, { ModelRatio: '0.07', CompletionRatio: '2' });
assert.equal('CacheRatio' in compiled.values, false);

const cnyRef = extractReferencePrice(
  {
    model_id: 'm1',
    provider_id: 'deepseek',
    currency: 'CNY',
    basis: 'official',
    components: [
      { dimension: 'input', amount: '1.44', unit: 'token', unit_size: '1000000' },
      { dimension: 'output', amount: '2.88', unit: 'token', unit_size: '1000000' },
    ],
  },
  '7.20',
  '1',
);
assert.equal(cnyRef.inputUsd, '0.2');
assert.equal(cnyRef.outputUsd, '0.4');
assert.equal(compareSiteAndReferencePrice({ model_ratio: '0.1', completion_ratio: '2' }, siteEntryToUsdRates({ model_ratio: '0.1', completion_ratio: '2' }), cnyRef).kind, 'matched');

// Fuzzy similarity ranking & Outbound summary tests
const { mod: scopeMod, url: scopeUrl } = await loadTsModule('../src/utils/catalogScope.ts');
const { isOfficialPriceRecord, isChannelPriceRecord, isChannelReferenceModel } = scopeMod;
const { mod: matchingMod } = await loadTsModule('../src/pages/models/modelMatching.ts', {
  '../../utils/decimalPricing': pricingUrl,
  '../../utils/catalogScope': scopeUrl,
});
const {
  buildOfficialModelCatalog,
  rankOfficialModelsForUpstream,
  buildOutboundModelSummary,
} = matchingMod;

const catalog = buildOfficialModelCatalog(
  [
    { id: 'm-v4-flash', version: 1, data: { publisher_id: 'deepseek', source_id: 'deepseek', official_id: 'deepseek-v4-flash' } },
    { id: 'm-sf-v4', version: 1, data: { publisher_id: 'deepseek', source_id: 'siliconflow', basis: 'channel', official_id: 'deepseek-ai/deepseek-v4-flash' } },
    { id: 'm-bailian-glm', version: 1, data: { publisher_id: 'zhipu', source_id: 'alibaba-qwen', basis: 'channel', official_id: 'glm-4.5' } },
    { id: 'm-v3', version: 1, data: { publisher_id: 'deepseek', source_id: 'deepseek', official_id: 'deepseek-v3', legacy: true, legacy_note: 'DeepSeek-V3 官方历史定价' } },
    { id: 'm-gpt4o', version: 1, data: { publisher_id: 'openai', source_id: 'openai', official_id: 'gpt-4o' } },
  ],
  [
    {
      id: 'p1',
      version: 1,
      data: {
        origin: 'collector',
        model_id: 'm-v4-flash',
        provider_id: 'deepseek',
        currency: 'USD',
        basis: 'official',
        components: [{ dimension: 'input', amount: '0.14', unit: 'token', unit_size: '1000000' }],
      },
    },
    {
      id: 'p-v3-legacy',
      version: 1,
      data: {
        origin: 'bundled_baseline',
        status: 'historical_reference',
        legacy: true,
        legacy_note: 'DeepSeek-V3 官方历史定价',
        model_id: 'm-v3',
        provider_id: 'deepseek',
        source_id: 'deepseek',
        currency: 'CNY',
        basis: 'official',
        components: [
          { dimension: 'input', amount: '2', unit: 'token', unit_size: '1000000' },
          { dimension: 'output', amount: '8', unit: 'token', unit_size: '1000000' },
        ],
      },
    },
  ],
  [],
);

const v3Entry = catalog.find((c) => c.officialId === 'deepseek-v3');
assert.equal(v3Entry.isLegacy, true);
assert.equal(v3Entry.legacyNote, 'DeepSeek-V3 官方历史定价');
assert.equal(v3Entry.priceHint, '¥2 / ¥8');
assert.equal(catalog.some((c) => c.modelResourceId === 'm-sf-v4'), false);
assert.equal(catalog.some((c) => c.modelResourceId === 'm-bailian-glm'), false);
assert.equal(isOfficialPriceRecord({ source_id: 'siliconflow', basis: 'channel' }, { official_id: 'zai-org/GLM-5.2' }), false);
assert.equal(isChannelPriceRecord({ source_id: 'siliconflow', basis: 'channel' }, { official_id: 'zai-org/GLM-5.2' }), true);
assert.equal(isChannelReferenceModel({ id: 'm-sf-v4', version: 1, data: { source_id: 'siliconflow', official_id: 'deepseek-ai/DeepSeek-V3' } }), true);

const ranked1 = rankOfficialModelsForUpstream('deepseek-ai/DeepSeek-V4-Flash', catalog, '');
assert.equal(ranked1[0].officialId, 'deepseek-v4-flash');
const rankedVolc = rankOfficialModelsForUpstream('deepseek-v4-flash-ga-260731', catalog, '');
assert.equal(rankedVolc[0].officialId, 'deepseek-v4-flash');
const searched = rankOfficialModelsForUpstream('deepseek-ai/DeepSeek-V4-Flash', catalog, 'gpt-4o');
assert.equal(searched.length, 1);
assert.equal(searched[0].officialId, 'gpt-4o');

const outbound = buildOutboundModelSummary(
  [
    { ...activeRoute, name: 'deepseek-v4-flash', upstream: 'deepseek-ai/DeepSeek-V4-Flash' },
    { ...passRoute, name: 'deepseek-flash', upstream: 'deepseek-flash' },
    { ...activeRoute, offering: { ...activeRoute.offering, id: 'o-gpt' }, name: 'gpt-4o', upstream: 'gpt-4o' },
  ],
  {},
  'name',
);
assert.deepEqual(
  outbound.map((o) => o.outboundModel),
  ['deepseek-flash', 'deepseek-v4-flash', 'gpt-4o'],
);
const outboundByVendor = buildOutboundModelSummary(
  [
    { ...passRoute, name: 'deepseek-flash', upstream: 'deepseek-flash' },
    { ...activeRoute, offering: { ...activeRoute.offering, id: 'o-gpt' }, name: 'gpt-4o', upstream: 'gpt-4o' },
  ],
  {},
  'vendor',
);
assert.deepEqual(
  outboundByVendor.map((o) => o.outboundModel),
  ['gpt-4o', 'deepseek-flash'],
);

// New API tiered_expr parser, decorator, compiler & 4-dimension pricing tests
const { mod: billingExprMod } = await loadTsModule('../src/utils/billingExpr.ts', {
  './decimalPricing': pricingUrl,
});
const {
  parseBillingExpr,
  formatTimeConditionLabel,
  compileBillingTiersToExpr,
  compileTargetTiersToNewApiPayload,
  siteEntryToPresentation,
  extractReferenceTiers,
  compareTargetAgainstSite,
  compareTargetFieldAgainstSite,
  createAllDayTier,
  createDefaultSchedule,
} = billingExprMod;

const realDeepseekFlashExpr =
  'weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && ((hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12) || (hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18)) ? tier("peak", p * 0.3 + cr * 0.006 + c * 1.2) : tier("off_peak", p * 0.15 + cr * 0.003 + c * 0.6)';

const parsedDs = parseBillingExpr(realDeepseekFlashExpr);
assert.equal(parsedDs.ok, true);
assert.equal(parsedDs.tiers.length, 2);
assert.equal(parsedDs.tiers[0].inputUsd, '0.3');
assert.equal(parsedDs.tiers[0].outputUsd, '1.2');
assert.equal(parsedDs.tiers[0].cacheReadUsd, '0.006');
assert.equal(parsedDs.tiers[0].cacheWriteUsd, '');
assert.equal(
  formatTimeConditionLabel(parsedDs.tiers[0], 2),
  '工作日 09:00–12:00, 14:00–18:00',
);
assert.equal(formatTimeConditionLabel(parsedDs.tiers[1], 2), '其余时段');

// Dotted New API configured key extraction
const sitePres = siteEntryToPresentation({
  configured: {
    'billing_setting.billing_mode': 'tiered_expr',
    'billing_setting.billing_expr': realDeepseekFlashExpr,
  },
});
assert.equal(sitePres.kind, 'tiered');
assert.equal(sitePres.tiers.length, 2);

// Extract DeepSeek official off-peak reference tiers & compile to New API payload
const dsOfficialTiers = extractReferenceTiers(
  {
    model_id: 'm-ds-flash',
    source_id: 'deepseek',
    currency: 'CNY',
    basis: 'official',
    components: [
      { dimension: 'input', amount: '2', unit: 'token', unit_size: '1000000' },
      { dimension: 'input_offpeak', amount: '1', unit: 'token', unit_size: '1000000' },
      { dimension: 'cache_read', amount: '0.04', unit: 'token', unit_size: '1000000' },
      { dimension: 'cache_read_offpeak', amount: '0.02', unit: 'token', unit_size: '1000000' },
      { dimension: 'output', amount: '8', unit: 'token', unit_size: '1000000' },
      { dimension: 'output_offpeak', amount: '4', unit: 'token', unit_size: '1000000' },
    ],
  },
  'deepseek',
  '7.20',
  '1',
);
assert.equal(dsOfficialTiers.length, 2);
assert.equal(dsOfficialTiers[0].inputUsd, '0.277778');
assert.equal(dsOfficialTiers[1].inputUsd, '0.138889');

const compiledTiered = compileTargetTiersToNewApiPayload(dsOfficialTiers);
assert.equal(compiledTiered.mode, 'tiered_expr');
assert.equal(compiledTiered.payload['billing_setting.billing_mode'], 'tiered_expr');
const reparsed = parseBillingExpr(compiledTiered.payload['billing_setting.billing_expr']);
assert.equal(reparsed.ok, true);
assert.equal(reparsed.tiers.length, 2);
assert.equal(reparsed.tiers[0].inputUsd, '0.277778');
assert.equal(reparsed.tiers[1].outputUsd, '0.555556');

// Across-midnight window + cacheWrite (cc) compilation
const nightExpr = compileBillingTiersToExpr([
  {
    id: 't1',
    tierName: 'night',
    isFallback: false,
    schedule: createDefaultSchedule({
      timezone: 'Asia/Shanghai',
      dayMode: 'everyday',
      windows: [{ start: '22:00', end: '08:00' }],
      dirty: true,
    }),
    inputUsd: '0.1',
    outputUsd: '0.4',
    cacheReadUsd: '0.02',
    cacheWriteUsd: '0.125',
  },
  {
    id: 't2',
    tierName: 'day',
    isFallback: true,
    schedule: createDefaultSchedule({ windows: [] }),
    inputUsd: '0.2',
    outputUsd: '0.8',
    cacheReadUsd: '0.04',
    cacheWriteUsd: '0.25',
  },
]);
assert.equal(Boolean(nightExpr.error), false);
assert.equal(nightExpr.expr.includes('hour("Asia/Shanghai") >= 22 || hour("Asia/Shanghai") < 8'), true);
assert.equal(nightExpr.expr.includes('cc * 0.125'), true);

// 4-dimension standard ratio compilation (with CreateCacheRatio)
const fourDimRatio = compileTargetTiersToNewApiPayload([
  {
    id: 'b1',
    tierName: 'base',
    isFallback: true,
    schedule: createDefaultSchedule({ windows: [] }),
    inputUsd: '1',
    outputUsd: '5',
    cacheReadUsd: '0.1',
    cacheWriteUsd: '1.25',
  },
]);
assert.equal(fourDimRatio.mode, 'ratio');
assert.deepEqual(fourDimRatio.payload, {
  ModelRatio: '0.5',
  CompletionRatio: '5',
  CacheRatio: '0.1',
  CreateCacheRatio: '1.25',
});

// Target vs Current Site comparison capsule tests
const unpricedCmp = compareTargetAgainstSite({ kind: 'unpriced', tiers: [] }, dsOfficialTiers);
assert.equal(unpricedCmp.label, '新增设价'); // Never repeats 站点未设价
assert.equal(unpricedCmp.hasDiffToWrite, true);

const lowerCmp = compareTargetAgainstSite(sitePres, dsOfficialTiers);
assert.equal(lowerCmp.kind, 'lower');
assert.equal(lowerCmp.label, '低于现在 -7%');

// Per-field independent comparison capsule tests (all 4 fields separately)
const r1SiteTier = createAllDayTier({
  inputUsd: '0.574',
  outputUsd: '2.293991',
  cacheReadUsd: '0.287',
  cacheWriteUsd: '',
});
const r1SitePres = { kind: 'standard', tiers: [r1SiteTier] };
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'inputUsd', '0.598104'),
  { label: '高于现在 +4%', tone: 'warn' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'outputUsd', '2.392416'),
  { label: '高于现在 +4%', tone: 'warn' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'cacheReadUsd', '0.05981'),
  { label: '低于现在 -79%', tone: 'accent' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'cacheWriteUsd', ''),
  { label: '未设置', tone: 'neutral' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'cacheWriteUsd', '0.75'),
  { label: '新增设价', tone: 'accent' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'cacheReadUsd', ''),
  { label: '清除设价', tone: 'warn' },
);
assert.deepEqual(
  compareTargetFieldAgainstSite(r1SitePres, r1SiteTier, 'inputUsd', '0.574'),
  { label: '与现在一致', tone: 'success' },
);

console.log(
  'PASS: site routes, explicit mappings, decimal pricing, similarity ranking, outbound summary, and tiered_expr engine',
);
