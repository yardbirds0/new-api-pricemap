export type ResourceKind =
  | 'instances'
  | 'sources'
  | 'models'
  | 'offerings'
  | 'prices'
  | 'mappings'
  | 'agent-configs'
  | 'schedules'
  | 'calendars'
  | 'decisions'
  | 'settings'
  | 'channels'
  | 'jobs'
  | 'changes'
  | 'reviews'
  | 'baselines'

export interface Resource<T = Record<string, any>> {
  id: string
  kind: ResourceKind | string
  version: number
  updated_at: string
  data: T
}

export interface PaginatedList<T = Record<string, any>> {
  items: Resource<T>[]
  total: number
  offset: number
  limit: number
}

export interface CapabilityFieldEntry {
  value: any
  origin?: 'official' | 'local' | 'reference' | 'benchmark' | string
  url?: string
  checked_at?: string
  evidence_id?: string
}

export interface CapabilityProfile {
  scope: string
  provider_id?: string
  conditions?: Record<string, any>
  fields: Record<string, CapabilityFieldEntry>
}

export interface ModelData {
  official_id: string
  publisher_id: string
  display_name?: string
  basis?: 'official' | 'channel' | 'retail' | string
  identity_status?: 'confirmed' | 'provider_id_only' | string
  provider_model_id?: string
  source_id?: string
  evidence_ids?: string[]
  origin?: 'collector' | 'local' | 'bundled_baseline' | 'github_baseline' | string
  status?: string
  released_at?: string
  legacy?: boolean
  legacy_note?: string
  last_seen_at?: string
  notes?: string
  locked?: boolean
  capability_profiles?: Record<string, CapabilityProfile>
}

export interface OfferingData {
	remote_missing?: boolean
  downstream_model?: string
  instance_id: string
  channel_id: string
  upstream_model: string
  model_id?: string
  status?: 'mapped' | 'unmapped' | 'discovered' | string
  mapping_origin?: string
  enabled_in_channel?: boolean
  last_seen_at?: string
  upstream_seen_at?: string
  locked?: boolean
}

export interface PriceComponent {
  dimension: string
  amount: string
  unit: string
  unit_size: string
  schedule_exempt?: boolean
}

export interface PriceConditions {
  region?: string
  service_tier?: string
  mode?: string
  context_min?: number
  context_max?: number
}

export interface SchedulePeriod {
  name: string
  weekdays?: number[]
  exclude_holidays?: boolean
  ranges?: [string, string][]
  multiplier: string
}

export interface PriceSchedule {
  timezone: string
  calendar_id?: string
  exclude_holidays?: boolean
  peak_day_mode?: 'everyday' | 'workdays' | 'weekends' | string
  peak_windows?: Array<{ start: string; end: string }>
  peak_summary?: string
  offpeak_summary?: string
  default_multiplier?: string
  periods?: SchedulePeriod[]
  source_note?: string
}

export interface ExtendedContextTier {
  min_prompt_tokens: number
  input?: string
  output?: string
  cache_read?: string
  cache_write?: string
  unit?: string
  unit_size?: string
}

export interface PriceExtendedPricing {
  cache_write_1h?: {
    amount: string
    unit: string
    unit_size: string
  }
  context_tiers?: ExtendedContextTier[]
}

export interface PriceData {
  model_id: string
  provider_id: string
  source_id?: string
  currency: string
  basis: 'official' | 'channel' | 'retail'
  components: PriceComponent[]
  conditions?: PriceConditions
  schedule?: PriceSchedule
  extended_pricing?: PriceExtendedPricing
  fallback_for_source?: string
  openrouter_model_id?: string
  openrouter_price_id?: string
  effective_from?: string
  effective_to?: string
  stale?: boolean
  stale_reason?: string
  status?: string
  origin?: string
  legacy?: boolean
  legacy_note?: string
  observed_at?: string
  evidence_ids?: string[]
  locked?: boolean
}

export interface CatalogGroup {
  model: Resource<ModelData>
  offerings: Resource<OfferingData>[]
  prices: Resource<PriceData>[]
}

export interface InstanceData {
  name?: string
  base_url: string
  user_id?: number
  admin_token?: string
  inference_token?: string
  admin_secret_ref?: string
  inference_secret_ref?: string
  inference_token_name?: string
  inference_token_source?: string
  inference_token_updated_at?: string
  clear_inference_token?: boolean
  allow_legacy_writes?: boolean
  notes?: string
  locked?: boolean
}

export interface ChannelData {
	 present_remotely?: boolean
  id: number | string
  instance_id: string
  name?: string
  type?: number
  status?: number
  base_url?: string
  models?: string
  model_mapping?: string
  group?: string
  priority?: number
  weight?: number
  tag?: string
  created_time?: number
  test_time?: number
  response_time?: number
  used_quota?: number
}

export interface AgentConfigData {
  name?: string
  instance_id: string
  channel_id: string
  model: string
  api?: string
  context_window?: number
  max_tokens?: number
  cost_price_id?: string
  cost_region?: string
  cost_context_tokens?: number
  cost_usd_per_currency?: string
  locked?: boolean
}

export interface SourceParserPriceRule {
  path: string
  unit_size: string
  unit: string
}

export interface SourceParser {
  type: 'json_models' | 'kimi_static_tables' | string
  url?: string
  items_path?: string
  id_field?: string
  publisher_field?: string
  identity_basis?: string
  currency?: string
  basis?: 'official' | 'channel' | 'retail' | string
  next_path?: string
  prices?: Record<string, SourceParserPriceRule>
}

export type SourceTargetRole = 'pricing' | 'release_dates' | 'capabilities' | 'performance'

export type SourceTargetAuthType = 'bearer' | 'x-api-key' | 'x-goog-api-key'

export interface SourceTargetAuth {
  type: SourceTargetAuthType | string
}

export interface SourceTargetParser {
  type?: 'json' | 'table' | 'document' | 'index' | 'id_list' | 'evidence' | 'json_models' | string
  items_path?: string
  id_field?: string
  fields?: Record<string, string>
  link_pattern?: string
  detail?: Record<string, any>
  [key: string]: any
}

export interface SourceTargetLatest {
  status?: 'normalized' | 'fetched_requires_extraction' | 'partial_failure' | 'failed' | string
  target_id?: string
  url?: string
  role?: SourceTargetRole | string
  checked_at?: string
  source_id?: string
  normalized_models?: number
  release_dates_updated?: number
  records_matched?: number
  models_updated?: number
  retained_previous_data?: boolean
  evidence?: EvidenceSummary[]
  errors?: string[]
}

export interface SourceTargetConfig {
  id: string
  label?: string
  role: SourceTargetRole
  enabled?: boolean
  url: string
  parser?: SourceTargetParser
  auth?: SourceTargetAuth
  profile?: string
  provider_id?: string
  origin?: string
  match_only?: boolean
  conditions?: Record<string, any>
  anthropic_version?: string
  [key: string]: any
}

export interface SourceTargetItem extends SourceTargetConfig {
  legacy?: boolean
  credential_configured?: boolean
  latest?: SourceTargetLatest
}

export interface SourceTargetsResponse {
  source_id: string
  version: number
  enabled: boolean
  items: SourceTargetItem[]
}

export interface EvidenceSummary {
  id: string
  url: string
  sha256: string
  checked_at: string
  content_type?: string
  bytes?: number
  source_id?: string
  target_id?: string
  role?: SourceTargetRole | string
}

export interface EvidenceDetail extends EvidenceSummary {
  text: string
}

export interface SourceFetchHistoryItem {
  seq: number
  source_id: string
  checked_at: string
  origin: 'bundled_baseline' | 'live_fetch' | string
  status: string
  url?: string
  normalized_models: number
  evidence?: EvidenceSummary[]
  errors?: string[]
}

export interface OpenRouterCrossCheckDiff {
  dimension: string
  official_usd_per_1m: string
  openrouter_usd_per_1m: string
  delta_usd_per_1m: string
  delta_pct: string
}

export interface OpenRouterCrossCheckItem {
  status: 'matched' | 'drift' | 'official_only' | 'openrouter_only' | string
  match_mode?: string
  official_model_id?: string
  official_id?: string
  official_price_id?: string
  openrouter_model_id?: string
  openrouter_bare_id?: string
  openrouter_price_id?: string
  official_usd_per_1m?: Record<string, string>
  openrouter_usd_per_1m?: Record<string, string>
  diffs?: OpenRouterCrossCheckDiff[]
}

export interface OpenRouterCrossCheckSourceSummary {
  checked_at?: string
  openrouter_prices_loaded?: number
  openrouter_cache_reused?: boolean
  openrouter_refreshed?: boolean
  matched: number
  drift: number
  official_only: number
  openrouter_only: number
  drift_items?: OpenRouterCrossCheckItem[]
  openrouter_only_items?: OpenRouterCrossCheckItem[]
  openrouter_refresh_error?: string
  error?: string
}

export interface OpenRouterCrossCheckSourceReport {
  source_id: string
  publisher_id: string
  openrouter_prefix: string
  summary: {
    matched: number
    drift: number
    official_only: number
    openrouter_only: number
  }
  items: OpenRouterCrossCheckItem[]
}

export interface OpenRouterCrossCheckResponse {
  checked_at: string
  supported_sources: string[]
  openrouter_prices_loaded: number
  summary: {
    matched: number
    drift: number
    official_only: number
    openrouter_only: number
  }
  sources: OpenRouterCrossCheckSourceReport[]
}

export interface OpenRouterFallbackStatus {
  supported?: boolean
  available?: boolean
  active?: boolean
  auto_applied?: boolean
  applied_at?: string
  resolved_at?: string
  source_id?: string
  fallback_basis?: string
  provider_id?: string
  openrouter_prices_loaded?: number
  openrouter_cache_reused?: boolean
  openrouter_refreshed?: boolean
  matched_models?: number
  applied_count?: number
  skipped_locked_count?: number
  openrouter_only_models?: number
  sample_models?: string[]
  suggested_action?: string
  note?: string
  error?: string
  openrouter_refresh_error?: string
}

export interface OpenRouterFallbackResponse {
  source_id: string
  apply: boolean
  refreshed_openrouter: boolean
  basis: 'channel' | string
  provider_id: string
  openrouter_prices_loaded: number
  matched_count: number
  applied_count: number
  skipped_locked_count: number
  official_unmatched_count: number
  openrouter_only_count: number
  items: Array<{
    official_model_id: string
    official_id: string
    openrouter_model_id: string
    openrouter_price_id: string
    fallback_price_id: string
    match_mode: string
    basis: string
    provider_id: string
    action: string
    official_stale?: boolean
    official_usd_per_1m?: Record<string, string>
    openrouter_usd_per_1m?: Record<string, string>
    diffs?: OpenRouterCrossCheckDiff[]
  }>
  openrouter_only_models: Array<{
    openrouter_model_id: string
    openrouter_bare_id: string
    openrouter_price_id: string
    openrouter_usd_per_1m?: Record<string, string>
  }>
  note: string
}

export interface SourceCalendarStatus {
  calendar_id: string
  name?: string
  coverage_from?: string
  coverage_to?: string
  holiday_count?: number
  makeup_count?: number
  covered_today?: boolean
  auto_refreshed?: boolean
  refresh_error?: string
  error?: string
}

export interface SourceData {
  name: string
  publisher_id?: string
  source_role?: 'official' | 'aggregator' | string
  provider_type?: string
  region?: string
  enabled?: boolean
  status?: 'not_refreshed' | 'fetched_requires_extraction' | 'normalized' | 'partial_failure' | 'failed' | string
  origin?: string
  identity?: { urls?: string[]; method?: string; notes?: string }
  pricing?: { urls?: string[]; method?: string; notes?: string }
  release_dates?: { urls?: string[]; method?: string; retrieval?: string; format?: string; notes?: string }
  targets?: SourceTargetConfig[]
  parser?: SourceParser
  max_bytes?: number
  last_checked_at?: string
  last_success_at?: string
  last_errors?: string[]
  latest_evidence?: EvidenceSummary[]
  normalized_models?: number
  openrouter_crosscheck?: OpenRouterCrossCheckSourceSummary
  openrouter_fallback?: OpenRouterFallbackStatus
  calendar_status?: SourceCalendarStatus
  notes?: string
  locked?: boolean
}

export interface CalendarData {
  name?: string
  region?: string
  timezone: string
  coverage_from: string
  coverage_to: string
  holidays: string[]
  makeup_workdays?: string[]
  source_url?: string
  source_urls?: string[]
  papers?: string[]
  evidence_ids?: string[]
  checked_at?: string
  origin?: string
  notes?: string
  locked?: boolean
}

export interface CalendarRefreshResponse {
  status: string
  calendar: Resource<CalendarData>
  holiday_count: number
  makeup_count: number
  fetched_urls: string[]
  errors: string[]
}

export interface OpenRouterConflictItem {
  conflict_id: string
  source_id: string
  publisher_id: string
  official_model_id: string
  official_id: string
  official_price_id: string
  openrouter_model_id: string
  openrouter_price_id: string
  official_usd_per_1m: Record<string, string>
  openrouter_usd_per_1m: Record<string, string>
  diffs?: OpenRouterCrossCheckDiff[]
  fingerprint: string
  resolved: boolean
  choice?: string
  resolved_at?: string
}

export interface OpenRouterFallbackBannerItem {
  source_id: string
  publisher_id: string
  applied_at: string
  applied_count: number
  matched_models: number
  fallback_basis: string
  provider_id: string
  note?: string
}

export interface OpenRouterNewModelDiscovery {
  discovery_id: string
  source_id: string
  publisher_id: string
  openrouter_model_id: string
  openrouter_bare_id: string
  openrouter_price_id: string
  released_at?: string
  openrouter_usd_per_1m: Record<string, string>
  resolved: boolean
  choice?: string
}

export interface OpenRouterConflictsResponse {
  checked_at: string
  unresolved_conflicts: number
  active_fallbacks: number
  new_models_count: number
  conflicts: OpenRouterConflictItem[]
  fallbacks: OpenRouterFallbackBannerItem[]
  new_models: OpenRouterNewModelDiscovery[]
}

export interface ArtificialAnalysisConfig {
  url: string
  api_key_configured: boolean
  last_synced_at?: string
  records_matched?: number
  models_updated?: number
  last_error?: string
  evidence_id?: string
}

export interface ArtificialAnalysisSyncResult {
  status: string
  checked_at: string
  evidence_id: string
  total_records: number
  records_matched: number
  models_updated: number
}

export interface QuoteLine {
  dimension: string
  quantity: string
  unit: string
  rate: string
  unit_size: string
  multiplier: string
  subtotal: string
}

export interface QuoteResult {
  amount: string
  currency: string
  source_amount: string
  source_currency: string
  at: string
  period: string
  lines: QuoteLine[]
  kind: 'estimate' | string
  stale?: boolean
  observed_at?: string
  evidence_ids?: string[]
  rounding?: string
}

export interface CompiledPriceResult {
  model?: string
  values: {
    ModelRatio: string
    CompletionRatio: string
    CacheRatio?: string
    CreateCacheRatio?: string
    [key: string]: string | undefined
  }
  adapter: string
  price_version: number
  safe_to_write: boolean
  warning?: string
}

export interface ChangeOperation {
  target: 'model_pricing' | 'option' | 'channel_mapping' | 'channel_models'
  model: string
  key?: string
  channel_id?: string | number
  value: any
  ensure_listed?: boolean
  before?: any
  before_exists?: boolean
  before_hash?: string
  status?: 'pending' | 'in_flight' | 'applied' | 'rolled_back' | 'uncertain' | 'conflict' | string
  direction?: 'apply' | 'rollback'
  readback_at?: string
  error?: string
}

export interface SiteMappingRow {
  offering_id: string
  channel_id: string | number
  downstream_model: string
  alias: string
  upstream_model: string
  status?: string
}

export interface ChangeData {
  instance_id: string
  instance_version?: number
  instance_base_url?: string
  price_id?: string
  price_version?: number
  operations: ChangeOperation[]
  site_mapping?: {
    rows?: SiteMappingRow[]
  }
  sales_plan?: Record<string, any>
  status: 'previewed' | 'applying' | 'applied' | 'partial' | 'uncertain' | 'conflict' | 'rolling_back' | 'rolled_back' | string
  adapter?: string
  remote_field_cas?: boolean
  atomic_remote_cas?: boolean
  atomic_remote_transaction?: boolean
  warnings?: string[]
  created_at?: string
  completed_at?: string
}

export interface ReviewData {
  type: 'mapping' | 'catalog_upsert' | 'remote_change'
  status: 'pending' | 'applying' | 'approved' | 'rejected' | 'auto_applied' | 'auto_queued' | string
  confidence?: 'high' | 'medium' | 'low' | string
  from_agent?: boolean
  exact_match?: boolean
  offering_id?: string
  model_id?: string
  kind?: string
  resource_id?: string
  data?: Record<string, any>
  change_id?: string
  expected_version?: number
  evidence_ids?: string[]
  literal_claims?: string[]
  review_reasons?: string[]
  reason?: string
  last_error?: string
  result?: any
  created_at?: string
  decided_at?: string
}

export interface JobBudget {
  used_tokens?: number
  token_threshold?: number
  cost_status?: 'unavailable' | 'estimate_from_usage' | string
  cost_threshold_enforced?: boolean
  cost_threshold_usd?: string
  estimated_cost_usd?: string
  cost_reason?: string
  exhausted?: boolean
  reason?: string
  updated_at?: string
}

export interface JobData {
  type: 'agent' | 'refresh_source' | 'sync_channels' | 'apply_change' | 'rollback_change' | string
  status: 'queued' | 'running' | 'cancelling' | 'completed' | 'failed' | 'cancelled' | 'interrupted' | string
  input: Record<string, any>
  result?: any
  error?: string
  error_code?: string
  error_details?: any
  reason?: string
  tool_calls?: number
  agent_runs?: number
  budget?: JobBudget
  created_at?: string
  status_at?: string
}

export interface JobEvent {
  sequence: number
  job_id: string
  type: string
  time: string
  data: any
}

export interface RuntimeInfo {
  pi_configured: boolean
  pi_command: string
  extension: string
  one_active_agent: boolean
  protocol: string
  version: string
  capabilities: string[]
}

export interface PolicySettings {
  auto_apply: boolean
  allowed_instances: string[]
  max_price_change_percent: string
  require_evidence: boolean
  agent_budget_usd: string
  max_tool_calls: number
  max_agent_tokens?: number
}

export interface SiteModelPricingEntry {
  configured?: Record<string, any>
  effective?: Record<string, any>
}

export interface SitePricingSnapshot {
  instance_id: string
  adapter: 'model_pricing' | 'option' | string
  pricing_v2: boolean
  allow_legacy_writes: boolean
  models: Record<string, SiteModelPricingEntry>
}

export interface ExchangeRateInfo {
  base: string
  quote: string
  rate: string
  source?: string
  source_url?: string
  manual?: boolean
  is_default?: boolean
  updated_at?: string
}

export interface AgentArtifact {
  kind: 'review' | 'change'
  id: string
  version: number
  proposal_type?: 'mapping' | 'catalog_upsert' | 'remote_change' | string
  change_type?: 'writeback' | 'site_mapping' | 'sales_plan' | string
  status: string
  offering_id?: string
  model_id?: string
  change_id?: string
  operations_count?: number
  label: string
}

export interface AgentToolCallRecord {
  id: string
  name: string
  action: string
  display_title?: string
  args_summary: string
  result_summary?: string
  result_total?: number
  result_returned?: number
  result_samples?: string[]
  params?: Record<string, any>
  status: 'running' | 'completed' | 'failed' | 'cancelled' | string
  duration_ms: number
  error?: string
  result_preview?: string
  artifact?: AgentArtifact
}

export interface AgentTokenUsage {
  input: number
  output: number
  cache_read: number
  cache_write: number
  reasoning: number
  total: number
}

export interface AgentCallRecord {
  id: string
  job_id: string
  session_id: string
  turn_index: number
  call_index: number
  timestamp: string
  timestamp_ms: number
  status: 'success' | 'failed' | 'cancelled' | 'running' | string
  stop_reason: string
  error_code?: string
  error_message?: string
  upstream_status?: number
  instance_id: string
  instance_name: string
  channel_id: string
  channel_name: string
  config_id: string
  model: string
  endpoint?: 'chat' | 'responses' | string
  reasoning_effort?: string
  latency_ms: number
  has_ttft: boolean
  ttft_ms: number
  tps: number
  is_retry: boolean
  cache_hit_rate: number
  tokens: AgentTokenUsage
  user_prompt: string
  assistant_text: string
  thinking_text?: string
  tool_count: number
  tool_calls: AgentToolCallRecord[]
  job_status?: string
  job_error_code?: string
  job_error?: string
  job_upstream_status?: number
  artifacts?: AgentArtifact[]
}

export interface AgentConversationSummary {
  session_id: string
  latest_job_id: string
  latest_completed_job_id: string
  config_id: string
  instance_id: string
  instance_name: string
  channel_id: string
  channel_name: string
  model: string
  title: string
  status: string
  created_at: string
  updated_at: string
  turn_count: number
  call_count: number
  tool_count: number
  total_tokens: number
}

export interface AgentRecordsFacets {
  models: Array<{ model: string; count: number }>
  channels: Array<{ channel_id: string; channel_name: string; count: number }>
  efforts?: Array<{ effort: string; count: number }>
  totals: {
    calls: number
    success: number
    failed: number
    running: number
    input_tokens: number
    output_tokens: number
    cache_read_tokens: number
    cache_write_tokens: number
    reasoning_tokens: number
    total_tokens: number
    tool_calls: number
  }
}

export interface AgentRecordsListResponse {
  items: AgentCallRecord[]
  total: number
  conversations: AgentConversationSummary[]
  facets: AgentRecordsFacets
}

export interface AgentSessionTurn {
  job_id: string
  status: string
  error_code?: string
  error?: string
  upstream_status?: number
  created_at: string
  updated_at: string
  user_text: string
  assistant_text: string
  thinking_text?: string
  latency_ms: number
  call_count: number
  tokens: AgentTokenUsage
  tool_calls: AgentToolCallRecord[]
  calls: AgentCallRecord[]
  artifacts?: AgentArtifact[]
}

export interface AgentSessionDetail {
  session_id: string
  latest_job_id: string
  latest_completed_job_id: string
  config_id: string
  instance_id: string
  instance_name: string
  channel_id: string
  channel_name: string
  model: string
  status: string
  created_at: string
  updated_at: string
  turns: AgentSessionTurn[]
}

export interface AuthSessionInfo {
  authenticated: boolean
  auth_enabled: boolean
  needs_setup: boolean
  setup_locked?: boolean
  username?: string
  env_managed?: boolean
  csrf_token?: string
}



