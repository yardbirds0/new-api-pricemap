import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import ts from 'typescript';

async function loadTsModule(relPath) {
  const source = await fs.readFile(new URL(relPath, import.meta.url), 'utf8');
  const js = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  return import('data:text/javascript;base64,' + Buffer.from(js).toString('base64'));
}

const targetsMod = await loadTsModule('../src/utils/sourceTargets.ts');
const capMod = await loadTsModule('../src/utils/capabilities.ts');

// 1. stripDerivedTargetFields strips derived/forbidden fields and preserves advanced preset fields
const stripped = targetsMod.stripDerivedTargetFields({
  id: 'models-api',
  role: 'capabilities',
  url: 'https://api.anthropic.com/v1/models',
  enabled: true,
  legacy: false,
  credential_configured: true,
  latest: { status: 'normalized', records_matched: 10 },
  api_key: 'should-be-stripped',
  anthropic_version: '2026-10-21',
  auth: { type: 'x-api-key' },
  parser: { type: 'json', items_path: 'data', id_field: 'id', fields: { max_input_tokens: 'max_input_tokens' } },
  conditions: { effort: 'medium' },
  profile: 'official',
});
assert.equal(stripped.latest, undefined);
assert.equal(stripped.credential_configured, undefined);
assert.equal(stripped.legacy, undefined);
assert.equal(stripped.api_key, undefined);
assert.equal(stripped.anthropic_version, '2026-10-21');
assert.deepEqual(stripped.conditions, { effort: 'medium' });
assert.equal(stripped.parser.items_path, 'data');

// 2. validateTargetDraft checks
assert.ok(
  targetsMod.validateTargetDraft(
    { id: 'legacy-foo', role: 'capabilities', url: 'https://example.com/a.json', parser: { type: 'evidence' } },
    { existingIds: [] },
  ),
  'must reject legacy- prefix',
);
assert.ok(
  targetsMod.validateTargetDraft(
    { id: 'specs', role: 'capabilities', url: 'https://example.com/models?api_key=secret', parser: { type: 'evidence' } },
    { existingIds: [] },
  ),
  'must reject api_key in URL query',
);
assert.ok(
  targetsMod.validateTargetDraft(
    { id: 'specs', role: 'capabilities', url: 'http://example.com/models', auth: { type: 'bearer' }, parser: { type: 'evidence' } },
    { existingIds: [] },
  ),
  'must reject non-HTTPS URL with auth',
);
assert.ok(
  targetsMod.validateTargetDraft(
    { id: 'specs', role: 'capabilities', url: 'https://example.com/models.json', parser: { type: 'json', id_field: 'id', fields: {} } },
    { existingIds: [] },
  ),
  'must require non-empty fields for json parser',
);
assert.equal(
  targetsMod.validateTargetDraft(
    {
      id: 'model-specs',
      role: 'capabilities',
      url: 'https://vendor.example/models.json',
      parser: { type: 'json', items_path: 'models', id_field: 'id', fields: { context_window: 'limits.context' } },
    },
    { existingIds: [] },
  ),
  null,
  'valid json target passes',
);
assert.equal(
  targetsMod.validateTargetDraft(
    { id: 'perf', role: 'performance', url: '', parser: {} },
    { existingIds: [] },
  ),
  null,
  'empty url placeholder passes',
);

// 3. Removing last explicit target explicitly passes []
const afterRemove = targetsMod.buildSourceDataWithExplicitTargetRemove(
  { name: 'Test', targets: [{ id: 'specs', role: 'capabilities', url: '' }] },
  'specs',
);
assert.deepEqual(afterRemove.targets, []);

// 4. describeTargetLatestStatus covers all statuses from handoff
assert.equal(targetsMod.describeTargetLatestStatus(undefined, 'zh').label, '尚未刷新');
const normStatus = targetsMod.describeTargetLatestStatus(
  { status: 'normalized', records_matched: 12, models_updated: 5 },
  'zh',
);
assert.equal(normStatus.label, '已同步');
assert.match(normStatus.metricText, /12/);
assert.match(normStatus.metricText, /5/);
assert.equal(
  targetsMod.describeTargetLatestStatus({ status: 'fetched_requires_extraction' }, 'zh').label,
  '已获取网页，未识别可入库的新数据',
);
assert.equal(
  targetsMod.describeTargetLatestStatus({ status: 'partial_failure' }, 'zh').label,
  '部分成功',
);
assert.equal(
  targetsMod.describeTargetLatestStatus({ status: 'failed' }, 'zh').label,
  '刷新失败',
);

// 5. Capability summary strictly distinguishes missing vs false and unknown vs 0
const summary = capMod.extractModelCapabilitySummary({
  official: {
    scope: 'official',
    provider_id: 'anthropic',
    conditions: {},
    fields: {
      context_window: { value: 1000000, origin: 'official', url: 'https://docs.example/m', checked_at: '2026-11-19T00:00:00Z' },
      reasoning: { value: true, origin: 'official' },
      reasoning_effort: { value: ['low', 'medium', 'high', 'max'], origin: 'official' },
      reasoning_default: { value: 'high', origin: 'official' },
      audio_input: { value: false, origin: 'official' },
    },
  },
  'performance:official-fast': {
    scope: 'performance:official-fast',
    provider_id: 'anthropic',
    conditions: { mode: 'fast' },
    fields: {
      output_tps_multiplier_up_to: { value: 2.5, origin: 'official' },
    },
  },
});
assert.equal(summary.contextWindow, 1000000);
assert.equal(summary.maxOutputTokens, null); // missing is null, never 0
assert.equal(summary.reasoning, true);
assert.equal(summary.functionCalling, undefined); // missing is undefined, never false
assert.deepEqual(summary.reasoningEffort, ['low', 'medium', 'high', 'max']);
assert.equal(summary.reasoningDefault, 'high');
assert.equal(summary.performanceSnippet?.kind, 'multiplier');

// 6. Performance metric classification separates official peak, multiplier, benchmark, image latency
assert.equal(capMod.classifyPerformanceMetric('official_output_tps_up_to'), 'official_peak');
assert.equal(capMod.classifyPerformanceMetric('output_tps_multiplier_up_to'), 'multiplier');
assert.equal(capMod.classifyPerformanceMetric('output_tps'), 'benchmark');
assert.equal(capMod.classifyPerformanceMetric('first_answer_token_seconds'), 'benchmark');
assert.equal(capMod.classifyPerformanceMetric('image_generation_p50_seconds'), 'image_latency');

// 7. applyLocalCapabilityEdit preserves URL & sibling fields, sets origin: 'local'
const edited = capMod.applyLocalCapabilityEdit(
  {
    official_id: 'claude-opus-5',
    publisher_id: 'anthropic',
    capability_profiles: {
      official: {
        scope: 'official',
        provider_id: 'anthropic',
        conditions: {},
        fields: {
          context_window: {
            value: 200000,
            origin: 'official',
            url: 'https://platform.claude.com/docs/models',
            checked_at: '2026-11-18T00:00:00Z',
          },
          reasoning: { value: true, origin: 'official' },
        },
      },
    },
  },
  {
    scope: 'official',
    fieldKey: 'context_window',
    value: 1000000,
    checkedAt: '2026-11-19T12:00:00Z',
  },
);
assert.equal(edited.capability_profiles.official.fields.context_window.value, 1000000);
assert.equal(edited.capability_profiles.official.fields.context_window.origin, 'local');
assert.equal(
  edited.capability_profiles.official.fields.context_window.url,
  'https://platform.claude.com/docs/models',
);
assert.equal(edited.capability_profiles.official.fields.reasoning.value, true);

console.log('PASS: source targets validation/stripping, capability summary, performance separation, and local origin edits');
