import type {
  CapabilityFieldEntry,
  CapabilityProfile,
  ModelData,
} from '../types/api';

export type CapabilityLocale = 'zh' | 'en';

export type CapabilityCategoryKey =
  | 'token_limits'
  | 'modalities'
  | 'reasoning'
  | 'tools'
  | 'api_lifecycle'
  | 'performance'
  | 'additional';

export type ProfileScopeKind = 'official' | 'service' | 'reference' | 'performance' | 'other';

export type PerformanceGroupKey =
  | 'official_peak'
  | 'multiplier'
  | 'benchmark'
  | 'image_latency'
  | 'other';

export interface CapabilityFieldMeta {
  key: string;
  category: CapabilityCategoryKey;
  zh: string;
  en: string;
  format?: 'tokens' | 'boolean' | 'tps' | 'seconds' | 'multiplier' | 'date' | 'default';
  perfGroup?: PerformanceGroupKey;
}

export const CAPABILITY_FIELD_META: Record<string, CapabilityFieldMeta> = {
  // Token Limits
  context_window: { key: 'context_window', category: 'token_limits', zh: '上下文窗口', en: 'Context Window', format: 'tokens' },
  max_input_tokens: { key: 'max_input_tokens', category: 'token_limits', zh: '最大输入 Token', en: 'Max Input Tokens', format: 'tokens' },
  max_output_tokens: { key: 'max_output_tokens', category: 'token_limits', zh: '最大输出 Token', en: 'Max Output Tokens', format: 'tokens' },
  max_reasoning_tokens: { key: 'max_reasoning_tokens', category: 'token_limits', zh: '最大推理 Token', en: 'Max Reasoning Tokens', format: 'tokens' },
  max_batch_output_tokens: { key: 'max_batch_output_tokens', category: 'token_limits', zh: '批处理最大输出', en: 'Max Batch Output', format: 'tokens' },
  max_combined_output_tokens: { key: 'max_combined_output_tokens', category: 'token_limits', zh: '最大综合输出', en: 'Max Combined Output', format: 'tokens' },
  default_output_tokens: { key: 'default_output_tokens', category: 'token_limits', zh: '默认输出上限', en: 'Default Output Tokens', format: 'tokens' },
  output_limits_by_mode_label: { key: 'output_limits_by_mode_label', category: 'token_limits', zh: '分模式输出上限', en: 'Output Limits by Mode' },
  max_output_parameter_required: { key: 'max_output_parameter_required', category: 'token_limits', zh: '必须指定输出上限参数', en: 'Max Output Param Required', format: 'boolean' },

  // Modalities & Files
  input_modalities: { key: 'input_modalities', category: 'modalities', zh: '输入模态', en: 'Input Modalities' },
  input_modalities_label: { key: 'input_modalities_label', category: 'modalities', zh: '输入模态说明', en: 'Input Modalities (Label)' },
  output_modalities: { key: 'output_modalities', category: 'modalities', zh: '输出模态', en: 'Output Modalities' },
  output_modalities_label: { key: 'output_modalities_label', category: 'modalities', zh: '输出模态说明', en: 'Output Modalities (Label)' },
  unsupported_modalities: { key: 'unsupported_modalities', category: 'modalities', zh: '不支持的模态', en: 'Unsupported Modalities' },
  image_input: { key: 'image_input', category: 'modalities', zh: '图片输入', en: 'Image Input', format: 'boolean' },
  vision: { key: 'vision', category: 'modalities', zh: '视觉输入', en: 'Vision Input', format: 'boolean' },
  audio_input: { key: 'audio_input', category: 'modalities', zh: '音频输入', en: 'Audio Input', format: 'boolean' },
  pdf_input: { key: 'pdf_input', category: 'modalities', zh: 'PDF 输入', en: 'PDF Input', format: 'boolean' },
  file_uploads: { key: 'file_uploads', category: 'modalities', zh: '文件上传', en: 'File Uploads', format: 'boolean' },
  document_formats: { key: 'document_formats', category: 'modalities', zh: '支持文档格式', en: 'Document Formats' },
  image_formats: { key: 'image_formats', category: 'modalities', zh: '支持图片格式', en: 'Image Formats' },
  image_limits: { key: 'image_limits', category: 'modalities', zh: '图片限制', en: 'Image Limits' },
  pdf_limits: { key: 'pdf_limits', category: 'modalities', zh: 'PDF 限制', en: 'PDF Limits' },
  max_image_pixels_label: { key: 'max_image_pixels_label', category: 'modalities', zh: '最大图片像素', en: 'Max Image Pixels' },
  max_video_duration_label: { key: 'max_video_duration_label', category: 'modalities', zh: '最大视频时长', en: 'Max Video Duration' },
  image_generation: { key: 'image_generation', category: 'modalities', zh: '图像生成', en: 'Image Generation', format: 'boolean' },
  image_quality: { key: 'image_quality', category: 'modalities', zh: '图像质量档位', en: 'Image Quality Tiers' },
  image_quality_default: { key: 'image_quality_default', category: 'modalities', zh: '默认图像质量', en: 'Default Image Quality' },
  image_complexity: { key: 'image_complexity', category: 'modalities', zh: '图像复杂度档位', en: 'Image Complexity Tiers' },
  image_complexity_default: { key: 'image_complexity_default', category: 'modalities', zh: '默认图像复杂度', en: 'Default Image Complexity' },
  inpainting: { key: 'inpainting', category: 'modalities', zh: '局部重绘 (Inpainting)', en: 'Inpainting', format: 'boolean' },

  // Reasoning
  reasoning: { key: 'reasoning', category: 'reasoning', zh: '推理 / 思考能力', en: 'Reasoning', format: 'boolean' },
  reasoning_mode: { key: 'reasoning_mode', category: 'reasoning', zh: '思考模式', en: 'Reasoning Mode' },
  reasoning_parameter: { key: 'reasoning_parameter', category: 'reasoning', zh: '思考参数名', en: 'Reasoning Parameter' },
  reasoning_effort: { key: 'reasoning_effort', category: 'reasoning', zh: '思考档位', en: 'Reasoning Effort' },
  reasoning_default: { key: 'reasoning_default', category: 'reasoning', zh: '默认思考档位', en: 'Default Effort' },
  reasoning_can_disable: { key: 'reasoning_can_disable', category: 'reasoning', zh: '支持关闭思考', en: 'Can Disable Reasoning', format: 'boolean' },
  reasoning_disable_efforts: { key: 'reasoning_disable_efforts', category: 'reasoning', zh: '禁用思考档位', en: 'Disable Effort Values' },
  reasoning_budget_tokens: { key: 'reasoning_budget_tokens', category: 'reasoning', zh: '思考预算 Token', en: 'Reasoning Budget Tokens', format: 'tokens' },
  reasoning_effort_aliases: { key: 'reasoning_effort_aliases', category: 'reasoning', zh: '档位别名映射', en: 'Effort Aliases' },
  reasoning_options: { key: 'reasoning_options', category: 'reasoning', zh: '思考配置选项', en: 'Reasoning Options' },
  reasoning_tokens_count_in_output: { key: 'reasoning_tokens_count_in_output', category: 'reasoning', zh: '思考计入输出额度', en: 'Reasoning Counts in Output', format: 'boolean' },
  between_tools_efforts: { key: 'between_tools_efforts', category: 'reasoning', zh: '工具间思考档位', en: 'Between-Tools Efforts' },
  reasoning_controls: { key: 'reasoning_controls', category: 'reasoning', zh: '思考控制参数', en: 'Reasoning Controls' },
  thinking_modes: { key: 'thinking_modes', category: 'reasoning', zh: '思考模式列表', en: 'Thinking Modes' },

  // Tools & Outputs
  function_calling: { key: 'function_calling', category: 'tools', zh: '函数 / 工具调用', en: 'Function Calling', format: 'boolean' },
  tool_choice: { key: 'tool_choice', category: 'tools', zh: '工具选择策略', en: 'Tool Choice' },
  parallel_tool_calls: { key: 'parallel_tool_calls', category: 'tools', zh: '并行工具调用', en: 'Parallel Tool Calls', format: 'boolean' },
  built_in_tools: { key: 'built_in_tools', category: 'tools', zh: '内置工具', en: 'Built-in Tools', format: 'boolean' },
  web_search: { key: 'web_search', category: 'tools', zh: '联网搜索', en: 'Web Search', format: 'boolean' },
  file_search: { key: 'file_search', category: 'tools', zh: '文件检索', en: 'File Search', format: 'boolean' },
  structured_outputs: { key: 'structured_outputs', category: 'tools', zh: '结构化输出', en: 'Structured Outputs', format: 'boolean' },
  structured_output_parameter: { key: 'structured_output_parameter', category: 'tools', zh: '结构化输出参数', en: 'Structured Output Param' },
  json_mode: { key: 'json_mode', category: 'tools', zh: 'JSON 模式', en: 'JSON Mode', format: 'boolean' },
  streaming: { key: 'streaming', category: 'tools', zh: '流式输出', en: 'Streaming', format: 'boolean' },
  stream_usage: { key: 'stream_usage', category: 'tools', zh: '流式用量统计', en: 'Stream Usage', format: 'boolean' },
  tools_protocol: { key: 'tools_protocol', category: 'tools', zh: '工具协议', en: 'Tools Protocol' },
  tool_arguments_json_schema: { key: 'tool_arguments_json_schema', category: 'tools', zh: '工具参数 JSON Schema', en: 'Tool Args JSON Schema', format: 'boolean' },
  strict_tool_arguments: { key: 'strict_tool_arguments', category: 'tools', zh: '严格工具参数校验', en: 'Strict Tool Arguments', format: 'boolean' },
  mcp: { key: 'mcp', category: 'tools', zh: 'MCP 支持', en: 'MCP Support', format: 'boolean' },
  predicted_outputs: { key: 'predicted_outputs', category: 'tools', zh: '预测输出', en: 'Predicted Outputs', format: 'boolean' },
  system_messages: { key: 'system_messages', category: 'tools', zh: 'System 消息', en: 'System Messages', format: 'boolean' },

  // API & Lifecycle
  endpoints: { key: 'endpoints', category: 'api_lifecycle', zh: '支持端点', en: 'Endpoints' },
  endpoints_label: { key: 'endpoints_label', category: 'api_lifecycle', zh: '端点说明', en: 'Endpoints (Label)' },
  api_methods: { key: 'api_methods', category: 'api_lifecycle', zh: 'API 方法', en: 'API Methods' },
  api_capabilities: { key: 'api_capabilities', category: 'api_lifecycle', zh: 'API 能力', en: 'API Capabilities' },
  batch: { key: 'batch', category: 'api_lifecycle', zh: '批处理 (Batch API)', en: 'Batch API', format: 'boolean' },
  prompt_caching: { key: 'prompt_caching', category: 'api_lifecycle', zh: '上下文缓存', en: 'Prompt Caching', format: 'boolean' },
  cache_retention: { key: 'cache_retention', category: 'api_lifecycle', zh: '缓存保留时长', en: 'Cache Retention' },
  cache_min_tokens: { key: 'cache_min_tokens', category: 'api_lifecycle', zh: '缓存最小 Token', en: 'Cache Min Tokens', format: 'tokens' },
  fine_tuning: { key: 'fine_tuning', category: 'api_lifecycle', zh: '模型微调', en: 'Fine-Tuning', format: 'boolean' },
  lifecycle: { key: 'lifecycle', category: 'api_lifecycle', zh: '生命周期状态', en: 'Lifecycle' },
  lifecycle_end_at: { key: 'lifecycle_end_at', category: 'api_lifecycle', zh: '停服 / 生命周期截止', en: 'Lifecycle End Date', format: 'date' },
  deprecation_scheduled_at: { key: 'deprecation_scheduled_at', category: 'api_lifecycle', zh: '计划弃用日期', en: 'Deprecation Scheduled', format: 'date' },
  retired_at: { key: 'retired_at', category: 'api_lifecycle', zh: '退役日期', en: 'Retired At', format: 'date' },
  knowledge_cutoff: { key: 'knowledge_cutoff', category: 'api_lifecycle', zh: '知识截止日期', en: 'Knowledge Cutoff' },
  training_data_cutoff: { key: 'training_data_cutoff', category: 'api_lifecycle', zh: '训练数据截止', en: 'Training Data Cutoff' },
  open_weights: { key: 'open_weights', category: 'api_lifecycle', zh: '开源权重', en: 'Open Weights', format: 'boolean' },
  version: { key: 'version', category: 'api_lifecycle', zh: '版本号', en: 'Version' },
  snapshot_label: { key: 'snapshot_label', category: 'api_lifecycle', zh: '快照版本', en: 'Snapshot' },
  task_types: { key: 'task_types', category: 'api_lifecycle', zh: '任务类型', en: 'Task Types' },
  rate_limits: { key: 'rate_limits', category: 'api_lifecycle', zh: '速率限制', en: 'Rate Limits' },
  rate_limits_label: { key: 'rate_limits_label', category: 'api_lifecycle', zh: '速率限制说明', en: 'Rate Limits (Label)' },
  stored_completions: { key: 'stored_completions', category: 'api_lifecycle', zh: '存储补全', en: 'Stored Completions', format: 'boolean' },
  evals: { key: 'evals', category: 'api_lifecycle', zh: '评测支持 (Evals)', en: 'Evals', format: 'boolean' },
  realtime: { key: 'realtime', category: 'api_lifecycle', zh: '实时流 (Realtime / Live)', en: 'Realtime / Live API', format: 'boolean' },
  unsupported_sampling_parameters: { key: 'unsupported_sampling_parameters', category: 'api_lifecycle', zh: '不支持的采样参数', en: 'Unsupported Sampling Params' },
  sampling_api_version: { key: 'sampling_api_version', category: 'api_lifecycle', zh: '采样 API 版本', en: 'Sampling API Version' },
  embedding_dimensions_label: { key: 'embedding_dimensions_label', category: 'api_lifecycle', zh: '向量维度', en: 'Embedding Dimensions' },
  model_updated_at: { key: 'model_updated_at', category: 'api_lifecycle', zh: '模型更新时间', en: 'Model Updated At', format: 'date' },
  capability_summary: { key: 'capability_summary', category: 'api_lifecycle', zh: '能力简介', en: 'Capability Summary' },
  features_label: { key: 'features_label', category: 'api_lifecycle', zh: '特性说明', en: 'Features' },
  not_applicable_fields: { key: 'not_applicable_fields', category: 'api_lifecycle', zh: '不适用字段', en: 'Not Applicable Fields' },
  aliases: { key: 'aliases', category: 'api_lifecycle', zh: '官方别名', en: 'Aliases' },

  // Performance: Benchmark
  output_tps: { key: 'output_tps', category: 'performance', zh: '实测输出速度', en: 'Output Speed', format: 'tps', perfGroup: 'benchmark' },
  first_answer_token_seconds: { key: 'first_answer_token_seconds', category: 'performance', zh: '首答 Token 延迟', en: 'First Answer Token', format: 'seconds', perfGroup: 'benchmark' },
  first_token_seconds: { key: 'first_token_seconds', category: 'performance', zh: '首字延迟 (TTFT)', en: 'Time to First Token', format: 'seconds', perfGroup: 'benchmark' },
  median_generation_seconds: { key: 'median_generation_seconds', category: 'performance', zh: '中位生成耗时', en: 'Median Generation Time', format: 'seconds', perfGroup: 'benchmark' },
  median_e2e_seconds: { key: 'median_e2e_seconds', category: 'performance', zh: '中位端到端耗时', en: 'Median End-to-End Time', format: 'seconds', perfGroup: 'benchmark' },

  // Performance: Official Peak
  official_output_tps_up_to: { key: 'official_output_tps_up_to', category: 'performance', zh: '官方峰值输出速度 (最高)', en: 'Official Peak Speed (up to)', format: 'tps', perfGroup: 'official_peak' },
  official_output_tps_over: { key: 'official_output_tps_over', category: 'performance', zh: '官方输出速度 (超过)', en: 'Official Speed (over)', format: 'tps', perfGroup: 'official_peak' },
  official_output_tps: { key: 'official_output_tps', category: 'performance', zh: '官方宣称输出速度', en: 'Official Output Speed', format: 'tps', perfGroup: 'official_peak' },
  official_first_token_seconds_under: { key: 'official_first_token_seconds_under', category: 'performance', zh: '官方首字延迟 (低于)', en: 'Official TTFT (under)', format: 'seconds', perfGroup: 'official_peak' },

  // Performance: Relative Multiplier
  output_tps_multiplier_up_to: { key: 'output_tps_multiplier_up_to', category: 'performance', zh: '相对速度倍率 (最高)', en: 'Speed Multiplier (up to)', format: 'multiplier', perfGroup: 'multiplier' },
  output_tps_multiplier_range: { key: 'output_tps_multiplier_range', category: 'performance', zh: '相对速度倍率区间', en: 'Speed Multiplier Range', format: 'multiplier', perfGroup: 'multiplier' },

  // Performance: Image Generation Latency
  image_generation_p50_seconds: { key: 'image_generation_p50_seconds', category: 'performance', zh: '图片生成中位耗时 (P50)', en: 'Image Gen P50 Latency', format: 'seconds', perfGroup: 'image_latency' },
  image_generation_best_seconds: { key: 'image_generation_best_seconds', category: 'performance', zh: '图片生成最快耗时', en: 'Image Gen Best Latency', format: 'seconds', perfGroup: 'image_latency' },
};

export const SPEC_CATEGORY_ORDER: CapabilityCategoryKey[] = [
  'token_limits',
  'modalities',
  'reasoning',
  'tools',
  'api_lifecycle',
  'additional',
];

export const PERFORMANCE_GROUP_ORDER: PerformanceGroupKey[] = [
  'official_peak',
  'multiplier',
  'benchmark',
  'image_latency',
  'other',
];

export function getCategoryLabel(cat: CapabilityCategoryKey, locale: CapabilityLocale = 'zh'): string {
  const en = locale === 'en';
  switch (cat) {
    case 'token_limits':
      return en ? 'Token Limits' : 'Token 限额';
    case 'modalities':
      return en ? 'Modalities & Files' : '模态与文件';
    case 'reasoning':
      return en ? 'Reasoning & Thinking' : '推理与思考';
    case 'tools':
      return en ? 'Tools & Outputs' : '工具与输出';
    case 'api_lifecycle':
      return en ? 'API & Lifecycle' : 'API 与生命周期';
    case 'performance':
      return en ? 'Performance' : '性能指标';
    case 'additional':
      return en ? 'Additional Fields' : '附加字段';
  }
}

export function getPerformanceGroupLabel(
  group: PerformanceGroupKey,
  locale: CapabilityLocale = 'zh',
): string {
  const en = locale === 'en';
  switch (group) {
    case 'official_peak':
      return en ? 'Official Peak Speed' : '官方峰值速度';
    case 'multiplier':
      return en ? 'Relative Speed Multiplier' : '相对速度倍率';
    case 'benchmark':
      return en ? 'Third-Party / Measured Benchmark' : '第三方实测速度';
    case 'image_latency':
      return en ? 'Image Generation Latency' : '图片生成耗时';
    default:
      return en ? 'Other Performance Metrics' : '其他性能指标';
  }
}

export function classifyPerformanceMetric(fieldKey: string): PerformanceGroupKey {
  const meta = CAPABILITY_FIELD_META[fieldKey];
  if (meta?.perfGroup) return meta.perfGroup;
  const k = fieldKey.toLowerCase();
  if (k.includes('multiplier')) return 'multiplier';
  if (k.includes('image_generation')) return 'image_latency';
  if (k.startsWith('official_')) return 'official_peak';
  if (k.includes('tps') || k.includes('seconds') || k.includes('latency') || k.includes('ttft')) {
    return 'benchmark';
  }
  return 'other';
}

export function getFieldLabel(fieldKey: string, locale: CapabilityLocale = 'zh'): string {
  const meta = CAPABILITY_FIELD_META[fieldKey];
  if (meta) return locale === 'en' ? meta.en : meta.zh;
  return fieldKey;
}

export function getFieldCategory(fieldKey: string): CapabilityCategoryKey {
  const meta = CAPABILITY_FIELD_META[fieldKey];
  if (meta) return meta.category;
  const k = fieldKey.toLowerCase();
  if (k.includes('tps') || k.includes('latency') || k.includes('_seconds')) {
    return 'performance';
  }
  return 'additional';
}

export function classifyProfileScope(scope: string): {
  kind: ProfileScopeKind;
  subName: string;
  order: number;
} {
  if (scope === 'official') {
    return { kind: 'official', subName: '', order: 0 };
  }
  if (scope.startsWith('service:')) {
    return { kind: 'service', subName: scope.slice('service:'.length), order: 1 };
  }
  if (scope === 'openrouter') {
    return { kind: 'reference', subName: 'OpenRouter', order: 2 };
  }
  if (scope.startsWith('reference:')) {
    return { kind: 'reference', subName: scope.slice('reference:'.length), order: 2 };
  }
  if (scope.startsWith('performance:')) {
    return { kind: 'performance', subName: scope.slice('performance:'.length), order: 3 };
  }
  return { kind: 'other', subName: scope, order: 4 };
}

export function getProfileScopeLabel(
  scope: string,
  locale: CapabilityLocale = 'zh',
): string {
  const en = locale === 'en';
  const { kind, subName } = classifyProfileScope(scope);
  switch (kind) {
    case 'official':
      return en ? 'Official Specs' : '官方规格';
    case 'service':
      return en ? `Service · ${subName}` : `服务限制 · ${subName}`;
    case 'reference':
      return en ? `Reference · ${subName}` : `第三方目录 · ${subName}`;
    case 'performance':
      return en ? `Performance · ${subName}` : `性能 · ${subName}`;
    default:
      return scope;
  }
}

export function getOriginLabel(origin?: string, locale: CapabilityLocale = 'zh'): string {
  const en = locale === 'en';
  switch (origin) {
    case 'official':
      return en ? 'Official' : '官方';
    case 'local':
      return en ? 'Local' : '本地维护';
    case 'reference':
      return en ? 'Reference' : '第三方目录';
    case 'benchmark':
      return en ? 'Benchmark' : '实测基准';
    default:
      return origin || (en ? 'Unknown' : '未知');
  }
}

export function sortCapabilityProfiles(
  profiles?: Record<string, CapabilityProfile>,
): CapabilityProfile[] {
  if (!profiles) return [];
  return Object.entries(profiles)
    .map(([scopeKey, profile]) => ({
      ...profile,
      scope: profile.scope || scopeKey,
      fields: profile.fields || {},
    }))
    .filter((p) => Object.keys(p.fields).length > 0)
    .sort((a, b) => {
      const ca = classifyProfileScope(a.scope);
      const cb = classifyProfileScope(b.scope);
      if (ca.order !== cb.order) return ca.order - cb.order;
      return a.scope.localeCompare(b.scope);
    });
}

export function formatTokenCount(
  value: unknown,
  options: { compact?: boolean } = {},
): string {
  if (value === null || value === undefined || value === '') return '—';
  const num = typeof value === 'number' ? value : Number(value);
  if (!Number.isFinite(num) || num <= 0) {
    return typeof value === 'string' ? value : String(value);
  }
  const exact = num.toLocaleString('en-US');
  let short = exact;
  if (num >= 1_000_000) {
    // Handle binary MiB-style (1,048,576 -> 1M) and decimal M-style (1,000,000 -> 1M)
    if (num % 1_048_576 === 0) {
      short = `${num / 1_048_576}M`;
    } else {
      const m = num / 1_000_000;
      short = `${Number(m.toFixed(2))}M`;
    }
  } else if (num >= 1_000) {
    if (num % 1024 === 0 && num >= 4096) {
      short = `${num / 1024}K`;
    } else if (num % 1000 === 0) {
      short = `${num / 1000}K`;
    } else {
      short = `${Number((num / 1000).toFixed(1))}K`;
    }
  }
  if (options.compact || short === exact) return short;
  return `${short} (${exact})`;
}

export function formatCheckedAtDate(raw?: string | null): string {
  if (!raw) return '';
  const trimmed = raw.trim();
  const match = trimmed.match(/^(\d{4}-\d{2}-\d{2})/);
  return match ? match[1] : trimmed;
}

export function formatPerformanceValue(
  fieldKey: string,
  value: unknown,
  locale: CapabilityLocale = 'zh',
): string {
  if (value === null || value === undefined) return '—';
  const en = locale === 'en';
  const meta = CAPABILITY_FIELD_META[fieldKey];
  const format = meta?.format;

  if (Array.isArray(value)) {
    if (format === 'multiplier' && value.length === 2) {
      return `${value[0]}x – ${value[1]}x`;
    }
    if (format === 'seconds') {
      return value.map((v) => `${v} s`).join(' / ');
    }
    return value.map((v) => String(v)).join(', ');
  }

  if (typeof value === 'number') {
    if (fieldKey === 'official_output_tps_up_to') {
      return en ? `Up to ${value} tok/s` : `最高 ${value} tok/s`;
    }
    if (fieldKey === 'official_output_tps_over') {
      return en ? `> ${value} tok/s` : `超过 ${value} tok/s`;
    }
    if (fieldKey === 'official_first_token_seconds_under') {
      return en ? `< ${value} s` : `< ${value} s`;
    }
    if (fieldKey === 'output_tps_multiplier_up_to') {
      return en ? `Up to ${value}x` : `最高 ${value}x`;
    }
    if (format === 'tps') return `${value} tok/s`;
    if (format === 'seconds') return `${value} s`;
    if (format === 'multiplier') return `${value}x`;
    return String(value);
  }

  return String(value);
}

export function formatCapabilityFieldCompactValue(
  fieldKey: string,
  value: unknown,
  locale: CapabilityLocale = 'zh',
): string {
  if (value === null || value === undefined) return '—';
  const en = locale === 'en';
  const meta = CAPABILITY_FIELD_META[fieldKey];
  if (typeof value === 'boolean') {
    return value ? (en ? 'Supported' : '支持') : (en ? 'Not supported' : '不支持');
  }
  if (meta?.category === 'performance') {
    return formatPerformanceValue(fieldKey, value, locale);
  }
  if (meta?.format === 'tokens') {
    return formatTokenCount(value);
  }
  if (meta?.format === 'date' && typeof value === 'string') {
    return formatCheckedAtDate(value);
  }
  if (Array.isArray(value)) {
    return value
      .map((item) => (typeof item === 'object' && item !== null ? JSON.stringify(item) : String(item)))
      .join(', ');
  }
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  return String(value);
}

export interface ModelCapabilitySummary {
  contextWindow: number | null;
  contextWindowRaw?: string;
  maxOutputTokens: number | null;
  maxOutputTokensRaw?: string;
  maxInputTokens: number | null;
  /** Strictly true / false / undefined (missing = unknown, never coerced to false) */
  reasoning?: boolean;
  reasoningEffort?: string[];
  reasoningDefault?: string;
  reasoningCanDisable?: boolean;
  functionCalling?: boolean;
  imageInput?: boolean;
  structuredOutputs?: boolean;
  promptCaching?: boolean;
  inputModalities?: string[];
  /** Best performance snippet, preserving distinction between official peak / multiplier / benchmark */
  performanceSnippet?: {
    kind: PerformanceGroupKey;
    label: string;
    providerId?: string;
  };
  profileCount: number;
  fieldCount: number;
  hasSpecs: boolean;
  hasPerformance: boolean;
}

function toPositiveNumber(val: unknown): number | null {
  if (typeof val === 'number' && Number.isFinite(val) && val > 0) return val;
  if (typeof val === 'string' && val.trim() !== '') {
    const n = Number(val);
    if (Number.isFinite(n) && n > 0) return n;
  }
  return null;
}

function pickPreferredField(
  sortedProfiles: CapabilityProfile[],
  fieldKey: string,
): CapabilityFieldEntry | undefined {
  for (const profile of sortedProfiles) {
    if (classifyProfileScope(profile.scope).kind === 'performance') continue;
    const entry = profile.fields?.[fieldKey];
    if (entry && entry.value !== undefined && entry.value !== null) {
      return entry;
    }
  }
  return undefined;
}

export function extractModelCapabilitySummary(
  profiles?: Record<string, CapabilityProfile>,
  locale: CapabilityLocale = 'zh',
): ModelCapabilitySummary {
  const sorted = sortCapabilityProfiles(profiles);
  if (sorted.length === 0) {
    return {
      contextWindow: null,
      maxOutputTokens: null,
      maxInputTokens: null,
      profileCount: 0,
      fieldCount: 0,
      hasSpecs: false,
      hasPerformance: false,
    };
  }

  let fieldCount = 0;
  let hasSpecs = false;
  let hasPerformance = false;
  for (const p of sorted) {
    const count = Object.keys(p.fields || {}).length;
    fieldCount += count;
    const scopeKind = classifyProfileScope(p.scope).kind;
    if (scopeKind === 'performance') {
      if (count > 0) hasPerformance = true;
    } else if (count > 0) {
      hasSpecs = true;
    }
  }

  const ctxEntry = pickPreferredField(sorted, 'context_window');
  const maxInEntry = pickPreferredField(sorted, 'max_input_tokens');
  const maxOutEntry = pickPreferredField(sorted, 'max_output_tokens');

  const contextWindow = toPositiveNumber(ctxEntry?.value);
  const maxInputTokens = toPositiveNumber(maxInEntry?.value);
  const maxOutputTokens = toPositiveNumber(maxOutEntry?.value);

  const reasoningEntry = pickPreferredField(sorted, 'reasoning');
  const effortEntry = pickPreferredField(sorted, 'reasoning_effort');
  const defaultEffortEntry = pickPreferredField(sorted, 'reasoning_default');
  const disableEntry = pickPreferredField(sorted, 'reasoning_can_disable');
  const fnEntry = pickPreferredField(sorted, 'function_calling');
  const imgEntry = pickPreferredField(sorted, 'image_input') ?? pickPreferredField(sorted, 'vision');
  const structEntry = pickPreferredField(sorted, 'structured_outputs');
  const cacheEntry = pickPreferredField(sorted, 'prompt_caching');
  const inModEntry = pickPreferredField(sorted, 'input_modalities');

  const inputModalities = Array.isArray(inModEntry?.value)
    ? inModEntry!.value.map((x) => String(x))
    : undefined;

  let imageInput: boolean | undefined =
    typeof imgEntry?.value === 'boolean' ? imgEntry.value : undefined;
  if (imageInput === undefined && inputModalities) {
    if (inputModalities.some((m) => m.toLowerCase().includes('image') || m.toLowerCase().includes('vision'))) {
      imageInput = true;
    }
  }

  // Pick a representative performance snippet without mixing official peak / multiplier / benchmark
  let performanceSnippet: ModelCapabilitySummary['performanceSnippet'];
  const perfProfiles = sorted.filter((p) => classifyProfileScope(p.scope).kind === 'performance');
  const preferredPerfKeys = [
    'output_tps',
    'official_output_tps_up_to',
    'official_output_tps_over',
    'official_output_tps',
    'output_tps_multiplier_up_to',
    'output_tps_multiplier_range',
    'image_generation_p50_seconds',
  ];
  for (const key of preferredPerfKeys) {
    for (const p of perfProfiles) {
      const entry = p.fields?.[key];
      if (entry && entry.value !== undefined && entry.value !== null) {
        performanceSnippet = {
          kind: classifyPerformanceMetric(key),
          label: formatPerformanceValue(key, entry.value, locale),
          providerId: p.provider_id,
        };
        break;
      }
    }
    if (performanceSnippet) break;
  }

  return {
    contextWindow,
    contextWindowRaw:
      contextWindow === null && typeof ctxEntry?.value === 'string' ? ctxEntry.value : undefined,
    maxOutputTokens,
    maxOutputTokensRaw:
      maxOutputTokens === null && typeof maxOutEntry?.value === 'string'
        ? maxOutEntry.value
        : undefined,
    maxInputTokens,
    reasoning: typeof reasoningEntry?.value === 'boolean' ? reasoningEntry.value : undefined,
    reasoningEffort: Array.isArray(effortEntry?.value)
      ? effortEntry!.value.map((v) => String(v))
      : undefined,
    reasoningDefault:
      typeof defaultEffortEntry?.value === 'string' ? defaultEffortEntry.value : undefined,
    reasoningCanDisable:
      typeof disableEntry?.value === 'boolean' ? disableEntry.value : undefined,
    functionCalling: typeof fnEntry?.value === 'boolean' ? fnEntry.value : undefined,
    imageInput,
    structuredOutputs: typeof structEntry?.value === 'boolean' ? structEntry.value : undefined,
    promptCaching: typeof cacheEntry?.value === 'boolean' ? cacheEntry.value : undefined,
    inputModalities,
    performanceSnippet,
    profileCount: sorted.length,
    fieldCount,
    hasSpecs,
    hasPerformance,
  };
}

export interface LocalCapabilityEditInput {
  scope: string;
  providerId?: string;
  conditions?: Record<string, any>;
  fieldKey: string;
  value: any;
  url?: string;
  checkedAt?: string;
}

/**
 * Returns a new ModelData with the specified capability field updated locally (`origin: 'local'`),
 * preserving its source URL (or using the supplied one) and all sibling profiles/fields.
 */
export function applyLocalCapabilityEdit(
  modelData: ModelData,
  edit: LocalCapabilityEditInput,
): ModelData {
  const existingProfiles = modelData.capability_profiles
    ? structuredClone(modelData.capability_profiles)
    : {};
  const existingProfile = existingProfiles[edit.scope];
  const existingField = existingProfile?.fields?.[edit.fieldKey];

  const preservedUrl =
    edit.url !== undefined ? edit.url.trim() : (existingField?.url || '');

  const nextField: CapabilityFieldEntry = {
    value: edit.value,
    origin: 'local',
    checked_at: edit.checkedAt || new Date().toISOString(),
  };
  if (preservedUrl) {
    nextField.url = preservedUrl;
  }

  const nextProfile: CapabilityProfile = existingProfile
    ? {
        ...existingProfile,
        scope: existingProfile.scope || edit.scope,
        fields: {
          ...(existingProfile.fields || {}),
          [edit.fieldKey]: nextField,
        },
      }
    : {
        scope: edit.scope,
        provider_id: edit.providerId || modelData.publisher_id || modelData.source_id || '',
        conditions: edit.conditions ? structuredClone(edit.conditions) : {},
        fields: {
          [edit.fieldKey]: nextField,
        },
      };

  existingProfiles[edit.scope] = nextProfile;

  return {
    ...modelData,
    capability_profiles: existingProfiles,
  };
}

/**
 * Parse a user-entered local field value according to the selected value type.
 */
export function parseCapabilityInputValue(
  rawText: string,
  valueType: 'string' | 'number' | 'boolean' | 'json',
): { ok: true; value: any } | { ok: false; error: string } {
  if (valueType === 'boolean') {
    const lower = rawText.trim().toLowerCase();
    if (lower === 'true' || lower === '1' || lower === 'yes') return { ok: true, value: true };
    if (lower === 'false' || lower === '0' || lower === 'no') return { ok: true, value: false };
    return { ok: false, error: 'Invalid boolean value' };
  }
  if (valueType === 'number') {
    const n = Number(rawText.trim());
    if (!rawText.trim() || !Number.isFinite(n)) {
      return { ok: false, error: 'Invalid number' };
    }
    return { ok: true, value: n };
  }
  if (valueType === 'json') {
    try {
      return { ok: true, value: JSON.parse(rawText) };
    } catch {
      return { ok: false, error: 'Invalid JSON' };
    }
  }
  const trimmed = rawText.trim();
  if (!trimmed) {
    return { ok: false, error: 'Value cannot be empty' };
  }
  return { ok: true, value: trimmed };
}
