import React from 'react';
import type {
  AgentConfigData,
  AgentRecordsListResponse,
  AgentSessionDetail,
  CatalogGroup,
  ChangeData,
  ChannelData,
  ExchangeRateInfo,
  InstanceData,
  ModelData,
  OfferingData,
  PaginatedList,
  PriceData,
  Resource,
  RuntimeInfo,
  SitePricingSnapshot,
  SourceData,
} from '../types/api';

let onboardingDemoActive = false;
const listeners = new Set<() => void>();

export function isOnboardingDemoMode(): boolean {
  return onboardingDemoActive;
}

export function setOnboardingDemoMode(active: boolean): void {
  if (onboardingDemoActive === active) return;
  onboardingDemoActive = active;
  listeners.forEach((fn) => fn());
}

function subscribeDemoMode(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useOnboardingDemoMode(): boolean {
  return React.useSyncExternalStore(
    subscribeDemoMode,
    isOnboardingDemoMode,
    () => false,
  );
}

const DEMO_NOW = '2026-11-13T10:30:00Z';
const DEMO_INSTANCE_ID = 'demo-site';

const DEMO_INSTANCES: Resource<InstanceData>[] = [
  {
    id: DEMO_INSTANCE_ID,
    kind: 'instances',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: '演示网关 (New API)',
      base_url: 'https://gateway.example.internal',
      user_id: 1,
      admin_secret_ref: 'demo-vault-admin',
      inference_secret_ref: 'demo-vault-inference',
      allow_legacy_writes: true,
      locked: false,
    },
  },
];

const DEMO_CHANNELS: Resource<ChannelData>[] = [
  {
    id: 'demo-ch-1',
    kind: 'channels',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      id: 1,
      instance_id: DEMO_INSTANCE_ID,
      name: 'OpenAI 官方直连',
      type: 1,
      status: 1,
      group: 'default,vip',
      models: 'gpt-5,gpt-5-mini,gpt-4-turbo',
      model_mapping: '{}',
      present_remotely: true,
    },
  },
  {
    id: 'demo-ch-2',
    kind: 'channels',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      id: 2,
      instance_id: DEMO_INSTANCE_ID,
      name: 'Anthropic 官方直连',
      type: 14,
      status: 1,
      group: 'default,vip',
      models: 'claude-sonnet-4-5,claude-haiku-4-5',
      model_mapping: '{}',
      present_remotely: true,
    },
  },
  {
    id: 'demo-ch-3',
    kind: 'channels',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      id: 3,
      instance_id: DEMO_INSTANCE_ID,
      name: 'DeepSeek 官方',
      type: 1,
      status: 1,
      group: 'default',
      models: 'deepseek-v3.2,deepseek-r1',
      model_mapping: JSON.stringify({
        'deepseek-v3.2': 'deepseek-chat',
        'deepseek-r1': 'deepseek-reasoner',
      }),
      present_remotely: true,
    },
  },
  {
    id: 'demo-ch-4',
    kind: 'channels',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      id: 4,
      instance_id: DEMO_INSTANCE_ID,
      name: '硅基流动聚合',
      type: 1,
      status: 1,
      group: 'default',
      models: 'GLM-4.6,Qwen/Qwen3-Max,Pro/deepseek-ai/DeepSeek-V3',
      model_mapping: JSON.stringify({
        'GLM-4.6': 'zai-org/GLM-4.6',
      }),
      present_remotely: true,
    },
  },
];

const DEMO_SOURCES: Resource<SourceData>[] = [
  {
    id: 'openai',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'OpenAI',
      publisher_id: 'openai',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://developers.openai.com/api/docs/pricing.md'] },
      release_dates: { urls: ['https://developers.openai.com/api/docs/changelog.md'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 3,
    },
  },
  {
    id: 'anthropic',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'Anthropic / Claude',
      publisher_id: 'anthropic',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://platform.claude.com/docs/en/about-claude/pricing.md'] },
      release_dates: { urls: ['https://platform.claude.com/docs/en/release-notes/overview.md'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 2,
    },
  },
  {
    id: 'google-gemini',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'Google / Gemini',
      publisher_id: 'google',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://aistudio.google.com/docs/pricing.md'] },
      release_dates: { urls: ['https://aistudio.google.com/docs/changelog.md'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 1,
    },
  },
  {
    id: 'deepseek',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'DeepSeek',
      publisher_id: 'deepseek',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://api-docs.deepseek.com/zh-cn/quick_start/pricing.md'] },
      release_dates: { urls: ['https://api-docs.deepseek.com/updates'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 2,
    },
  },
  {
    id: 'alibaba-qwen',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: '阿里百炼 / Qwen',
      publisher_id: 'alibaba',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://help.aliyun.com/zh/model-studio/model-pricing'] },
      release_dates: { urls: ['https://help.aliyun.com/zh/model-studio/product-updates'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 1,
    },
  },
  {
    id: 'zhipu',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: '智谱 / GLM',
      publisher_id: 'zhipu',
      source_role: 'official',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://docs.bigmodel.cn/cn/guide/start/pricing.md'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 1,
    },
  },
  {
    id: 'openrouter',
    kind: 'sources',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'OpenRouter',
      source_role: 'aggregator',
      enabled: true,
      status: 'normalized',
      pricing: { urls: ['https://openrouter.ai/api/v1/models'] },
      last_checked_at: DEMO_NOW,
      last_success_at: DEMO_NOW,
      normalized_models: 1,
    },
  },
];

const DEMO_MODELS: Resource<ModelData>[] = [
  {
    id: 'model-gpt-5',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'gpt-5',
      publisher_id: 'openai',
      display_name: 'GPT-5',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'openai',
      origin: 'collector',
      status: 'active',
      released_at: '2025-08-07',
    },
  },
  {
    id: 'model-gpt-5-mini',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'gpt-5-mini',
      publisher_id: 'openai',
      display_name: 'GPT-5 Mini',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'openai',
      origin: 'collector',
      status: 'active',
      released_at: '2025-08-07',
    },
  },
  {
    id: 'model-gpt-4-turbo',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'gpt-4-turbo',
      publisher_id: 'openai',
      display_name: 'GPT-4 Turbo',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'openai',
      origin: 'bundled_baseline',
      status: 'legacy',
      released_at: '2024-04-09',
      legacy: true,
      legacy_note: '历史归档保留模型',
    },
  },
  {
    id: 'model-claude-sonnet-4-5',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'claude-sonnet-4-5',
      publisher_id: 'anthropic',
      display_name: 'Claude Sonnet 4.5',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'anthropic',
      origin: 'collector',
      status: 'active',
      released_at: '2025-09-29',
    },
  },
  {
    id: 'model-claude-haiku-4-5',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'claude-haiku-4-5',
      publisher_id: 'anthropic',
      display_name: 'Claude Haiku 4.5',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'anthropic',
      origin: 'collector',
      status: 'active',
      released_at: '2025-10-15',
    },
  },
  {
    id: 'model-gemini-2-5-pro',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'gemini-2.5-pro',
      publisher_id: 'google',
      display_name: 'Gemini 2.5 Pro',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'google-gemini',
      origin: 'collector',
      status: 'active',
      released_at: '2025-03-25',
    },
  },
  {
    id: 'model-deepseek-v3-2',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'deepseek-v3.2',
      publisher_id: 'deepseek',
      display_name: 'DeepSeek V3.2',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'deepseek',
      origin: 'collector',
      status: 'active',
      released_at: '2025-12-01',
    },
  },
  {
    id: 'model-deepseek-r1',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'deepseek-r1',
      publisher_id: 'deepseek',
      display_name: 'DeepSeek R1',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'deepseek',
      origin: 'collector',
      status: 'active',
      released_at: '2025-01-20',
    },
  },
  {
    id: 'model-qwen3-max',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'qwen3-max',
      publisher_id: 'alibaba',
      display_name: 'Qwen3 Max',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'alibaba-qwen',
      origin: 'collector',
      status: 'active',
      released_at: '2025-09',
    },
  },
  {
    id: 'model-glm-4-6',
    kind: 'models',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      official_id: 'GLM-4.6',
      publisher_id: 'zhipu',
      display_name: 'GLM-4.6',
      basis: 'official',
      identity_status: 'confirmed',
      source_id: 'zhipu',
      origin: 'collector',
      status: 'active',
      released_at: '2025-09-30',
    },
  },
];

function tokComp(dimension: string, amountPer1M: string) {
  return { dimension, amount: amountPer1M, unit: 'token', unit_size: '1000000' };
}

const DEMO_PRICES: Resource<PriceData>[] = [
  {
    id: 'price-gpt-5',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-gpt-5',
      provider_id: 'openai',
      source_id: 'openai',
      currency: 'USD',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '1.25'), tokComp('output', '10'), tokComp('cache_read', '0.125')],
    },
  },
  {
    id: 'price-gpt-5-mini',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-gpt-5-mini',
      provider_id: 'openai',
      source_id: 'openai',
      currency: 'USD',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '0.25'), tokComp('output', '2'), tokComp('cache_read', '0.025')],
    },
  },
  {
    id: 'price-gpt-4-turbo',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-gpt-4-turbo',
      provider_id: 'openai',
      source_id: 'openai',
      currency: 'USD',
      basis: 'official',
      origin: 'bundled_baseline',
      status: 'historical_reference',
      legacy: true,
      legacy_note: '历史归档保留模型',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '10'), tokComp('output', '30')],
    },
  },
  {
    id: 'price-claude-sonnet-4-5',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-claude-sonnet-4-5',
      provider_id: 'anthropic',
      source_id: 'anthropic',
      currency: 'USD',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [
        tokComp('input', '3'),
        tokComp('output', '15'),
        tokComp('cache_read', '0.3'),
        tokComp('cache_write', '3.75'),
      ],
    },
  },
  {
    id: 'price-claude-haiku-4-5',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-claude-haiku-4-5',
      provider_id: 'anthropic',
      source_id: 'anthropic',
      currency: 'USD',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [
        tokComp('input', '1'),
        tokComp('output', '5'),
        tokComp('cache_read', '0.1'),
        tokComp('cache_write', '1.25'),
      ],
    },
  },
  {
    id: 'price-gemini-2-5-pro',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-gemini-2-5-pro',
      provider_id: 'google',
      source_id: 'google-gemini',
      currency: 'USD',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '1.25'), tokComp('output', '10'), tokComp('cache_read', '0.31')],
    },
  },
  {
    id: 'price-deepseek-v3-2',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-deepseek-v3-2',
      provider_id: 'deepseek',
      source_id: 'deepseek',
      currency: 'CNY',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [
        tokComp('input', '2'),
        tokComp('input_offpeak', '1'),
        tokComp('output', '3'),
        tokComp('output_offpeak', '1.5'),
        tokComp('cache_read', '0.2'),
        tokComp('cache_read_offpeak', '0.1'),
      ],
    },
  },
  {
    id: 'price-deepseek-r1',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-deepseek-r1',
      provider_id: 'deepseek',
      source_id: 'deepseek',
      currency: 'CNY',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '4'), tokComp('output', '16'), tokComp('cache_read', '1')],
    },
  },
  {
    id: 'price-qwen3-max',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-qwen3-max',
      provider_id: 'alibaba',
      source_id: 'alibaba-qwen',
      currency: 'CNY',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '2.5'), tokComp('output', '10'), tokComp('cache_read', '0.5')],
    },
  },
  {
    id: 'price-glm-4-6',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-glm-4-6',
      provider_id: 'zhipu',
      source_id: 'zhipu',
      currency: 'CNY',
      basis: 'official',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '2'), tokComp('output', '8'), tokComp('cache_read', '0.4')],
    },
  },
  {
    id: 'price-or-gpt5',
    kind: 'prices',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      model_id: 'model-gpt-5',
      provider_id: 'openrouter',
      source_id: 'openrouter',
      currency: 'USD',
      basis: 'channel',
      origin: 'collector',
      observed_at: DEMO_NOW,
      components: [tokComp('input', '1.25'), tokComp('output', '10')],
    },
  },
];

const DEMO_OFFERINGS: Resource<OfferingData>[] = [
  {
    id: 'demo-off-1',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '1',
      downstream_model: 'gpt-5',
      upstream_model: 'gpt-5',
      model_id: 'model-gpt-5',
      status: 'mapped',
      enabled_in_channel: true,
    },
  },
  {
    id: 'demo-off-2',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '2',
      downstream_model: 'claude-sonnet-4-5',
      upstream_model: 'claude-sonnet-4-5',
      model_id: 'model-claude-sonnet-4-5',
      status: 'mapped',
      enabled_in_channel: true,
    },
  },
  {
    id: 'demo-off-3',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '3',
      downstream_model: 'deepseek-v3.2',
      upstream_model: 'deepseek-chat',
      model_id: 'model-deepseek-v3-2',
      status: 'mapped',
      enabled_in_channel: true,
    },
  },
  {
    id: 'demo-off-4',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '3',
      downstream_model: 'deepseek-r1',
      upstream_model: 'deepseek-reasoner',
      model_id: 'model-deepseek-r1',
      status: 'mapped',
      enabled_in_channel: true,
    },
  },
  {
    id: 'demo-off-5',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '4',
      downstream_model: 'GLM-4.6',
      upstream_model: 'zai-org/GLM-4.6',
      model_id: 'model-glm-4-6',
      status: 'mapped',
      enabled_in_channel: true,
    },
  },
  {
    id: 'demo-off-6',
    kind: 'offerings',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '4',
      downstream_model: 'Qwen/Qwen3-Max',
      upstream_model: 'Qwen/Qwen3-Max',
      status: 'unmapped',
      enabled_in_channel: true,
    },
  },
];

const DEMO_CATALOG_GROUPS: CatalogGroup[] = DEMO_MODELS.map((model) => ({
  model,
  offerings: DEMO_OFFERINGS.filter((o) => o.data.model_id === model.id),
  prices: DEMO_PRICES.filter((p) => p.data.model_id === model.id && p.data.basis === 'official'),
}));

const DEMO_SITE_PRICING: SitePricingSnapshot = {
  instance_id: DEMO_INSTANCE_ID,
  adapter: 'model_pricing',
  pricing_v2: true,
  allow_legacy_writes: true,
  models: {
    'gpt-5': {
      configured: { ModelRatio: 0.625, CompletionRatio: 8, CacheRatio: 0.1 },
      effective: { ModelRatio: 0.625, CompletionRatio: 8, CacheRatio: 0.1 },
    },
    'claude-sonnet-4-5': {
      configured: { ModelRatio: 2, CompletionRatio: 5 },
      effective: { ModelRatio: 2, CompletionRatio: 5 },
    },
    'deepseek-v3.2': {
      configured: { ModelRatio: 0.2, CompletionRatio: 2 },
      effective: { ModelRatio: 0.2, CompletionRatio: 2 },
    },
    'deepseek-r1': {
      configured: { ModelRatio: 0.2762, CompletionRatio: 4, CacheRatio: 0.25 },
      effective: { ModelRatio: 0.2762, CompletionRatio: 4, CacheRatio: 0.25 },
    },
  },
};

const DEMO_CHANGES: Resource<ChangeData>[] = [
  {
    id: 'demo-chg-1',
    kind: 'changes',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      instance_id: DEMO_INSTANCE_ID,
      status: 'applied',
      adapter: 'model_pricing',
      created_at: DEMO_NOW,
      completed_at: DEMO_NOW,
      operations: [
        {
          target: 'model_pricing',
          model: 'gpt-5',
          value: { ModelRatio: 0.625, CompletionRatio: 8, CacheRatio: 0.1 },
          before: { ModelRatio: 0.75, CompletionRatio: 8 },
          before_exists: true,
          status: 'applied',
        },
      ],
    },
  },
];

const DEMO_AGENT_CONFIGS: Resource<AgentConfigData>[] = [
  {
    id: 'demo-agent-cfg',
    kind: 'agent-configs',
    version: 1,
    updated_at: DEMO_NOW,
    data: {
      name: 'OpenAI 官方直连',
      instance_id: DEMO_INSTANCE_ID,
      channel_id: '1',
      model: 'gpt-5',
    },
  },
];

const DEMO_AGENT_RECORDS: AgentRecordsListResponse = {
  items: [],
  total: 0,
  conversations: [
    {
      session_id: 'demo-session-1',
      latest_job_id: 'demo-job-1',
      latest_completed_job_id: 'demo-job-1',
      config_id: 'demo-agent-cfg',
      instance_id: DEMO_INSTANCE_ID,
      instance_name: '演示网关 (New API)',
      channel_id: '1',
      channel_name: 'OpenAI 官方直连',
      model: 'gpt-5',
      title: '对齐硅基流动渠道模型名称为官方标准命名',
      status: 'completed',
      created_at: DEMO_NOW,
      updated_at: DEMO_NOW,
      turn_count: 1,
      call_count: 2,
      tool_count: 2,
      total_tokens: 3420,
    },
  ],
  facets: {
    models: [{ model: 'gpt-5', count: 2 }],
    channels: [{ channel_id: '1', channel_name: 'OpenAI 官方直连', count: 2 }],
    totals: {
      calls: 2,
      success: 2,
      failed: 0,
      running: 0,
      input_tokens: 2800,
      output_tokens: 620,
      cache_read_tokens: 1400,
      cache_write_tokens: 0,
      reasoning_tokens: 0,
      total_tokens: 3420,
      tool_calls: 2,
    },
  },
};

const DEMO_FX: ExchangeRateInfo = {
  base: 'USD',
  quote: 'CNY',
  rate: '7.24',
  source: '央行中间价参考',
  manual: false,
  is_default: false,
  updated_at: DEMO_NOW,
};

const DEMO_RUNTIME: RuntimeInfo = {
  pi_configured: true,
  pi_command: 'pi',
  extension: 'agent/manager-tools.ts',
  one_active_agent: true,
  protocol: 'v1',
  version: '1.0.0',
  capabilities: [],
};

function paginate<T>(items: Resource<T>[], url: URL): PaginatedList<T> {
  const offset = Math.max(0, Number(url.searchParams.get('offset') || '0') || 0);
  const limit = Math.max(1, Number(url.searchParams.get('limit') || '500') || 500);
  const sliced = items.slice(offset, offset + limit);
  return {
    items: sliced,
    total: items.length,
    offset,
    limit,
  };
}

export function resolveOnboardingDemoRequest<T>(
  method: string,
  rawPath: string,
  makeReadonlyError: () => Error,
): { handled: true; value: Promise<T> } | { handled: false } {
  if (!onboardingDemoActive) {
    return { handled: false };
  }

  const normalized = rawPath.startsWith('/') ? rawPath : `/${rawPath}`;
  const cleanPath = normalized.startsWith('/api/v1') ? normalized.slice('/api/v1'.length) || '/' : normalized;

  // Never intercept Web Admin Auth or Health checks
  if (cleanPath.startsWith('/auth/') || cleanPath === '/auth' || cleanPath.startsWith('/healthz')) {
    return { handled: false };
  }

  // Block any accidental mutating calls while onboarding tour demo mode is active
  const upperMethod = method.toUpperCase();
  if (upperMethod !== 'GET') {
    return {
      handled: true,
      value: Promise.reject(makeReadonlyError()),
    };
  }

  const parsedUrl = new URL(cleanPath, 'http://pricemap.demo');
  const pathname = parsedUrl.pathname.replace(/\/+$/, '') || '/';

  const ok = (val: unknown): { handled: true; value: Promise<T> } => ({
    handled: true,
    value: Promise.resolve(val as T),
  });

  if (pathname === '/runtime') return ok(DEMO_RUNTIME);
  if (pathname === '/pricing/exchange-rate') return ok(DEMO_FX);
  if (pathname === '/instances') return ok(paginate(DEMO_INSTANCES, parsedUrl));
  if (pathname === `/instances/${DEMO_INSTANCE_ID}`) return ok(DEMO_INSTANCES[0]);
  if (pathname.endsWith('/site-pricing')) return ok(DEMO_SITE_PRICING);
  if (pathname === '/channels') return ok(paginate(DEMO_CHANNELS, parsedUrl));
  if (pathname === '/sources') return ok(paginate(DEMO_SOURCES, parsedUrl));
  if (pathname === '/models') return ok(paginate(DEMO_MODELS, parsedUrl));
  if (pathname === '/prices') return ok(paginate(DEMO_PRICES, parsedUrl));
  if (pathname === '/offerings') return ok(paginate(DEMO_OFFERINGS, parsedUrl));
  if (pathname === '/catalog/groups') {
    return ok({ items: DEMO_CATALOG_GROUPS, total: DEMO_CATALOG_GROUPS.length });
  }
  if (pathname === '/changes') {
    if (parsedUrl.searchParams.has('limit') || parsedUrl.searchParams.has('offset')) {
      return ok(paginate(DEMO_CHANGES, parsedUrl));
    }
    return ok(DEMO_CHANGES);
  }
  if (pathname === '/reviews') return ok([]);
  if (pathname === '/jobs') return ok([]);
  if (pathname === '/agent-configs') return ok(paginate(DEMO_AGENT_CONFIGS, parsedUrl));
  if (pathname === '/agent-records') return ok(DEMO_AGENT_RECORDS);
  if (pathname.startsWith('/agent-records/session/')) {
    const emptySession: AgentSessionDetail = {
      session_id: 'demo-session-1',
      latest_job_id: 'demo-job-1',
      latest_completed_job_id: 'demo-job-1',
      config_id: 'demo-agent-cfg',
      instance_id: DEMO_INSTANCE_ID,
      instance_name: '演示网关 (New API)',
      channel_id: '1',
      channel_name: 'OpenAI 官方直连',
      model: 'gpt-5',
      status: 'completed',
      created_at: DEMO_NOW,
      updated_at: DEMO_NOW,
      turns: [],
    };
    return ok(emptySession);
  }
  if (pathname.endsWith('/fetch-history')) {
    return ok({ source_id: 'openai', items: [], total: 0 });
  }
  const targetsMatch = pathname.match(/^\/sources\/([^/]+)\/targets$/);
  if (targetsMatch) {
    const sourceId = decodeURIComponent(targetsMatch[1]);
    const matched = DEMO_SOURCES.find((s) => s.id === sourceId);
    const items = [];
    if (matched?.data.pricing?.urls?.[0]) {
      items.push({
        id: `legacy-pricing-demo`,
        role: 'pricing',
        url: matched.data.pricing.urls[0],
        enabled: true,
        legacy: true,
      });
    }
    if (matched?.data.release_dates?.urls?.[0]) {
      items.push({
        id: `legacy-release_dates-demo`,
        role: 'release_dates',
        url: matched.data.release_dates.urls[0],
        enabled: true,
        legacy: true,
      });
    }
    return ok({
      source_id: sourceId,
      version: matched?.version ?? 1,
      enabled: matched?.data.enabled ?? true,
      items,
    });
  }

  return ok({ items: [], total: 0, offset: 0, limit: 0 });
}
