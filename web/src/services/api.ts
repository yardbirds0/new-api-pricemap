import type {
  AgentCallRecord,
  AgentRecordsListResponse,
  AgentSessionDetail,
  ArtificialAnalysisConfig,
  ArtificialAnalysisSyncResult,
  AuthSessionInfo,
  CalendarRefreshResponse,
  CatalogGroup,
  ChangeData,
  CompiledPriceResult,
  EvidenceDetail,
  ExchangeRateInfo,
  InstanceData,
  JobData,
  JobEvent,
  OpenRouterConflictsResponse,
  OpenRouterCrossCheckResponse,
  OpenRouterFallbackResponse,
  PaginatedList,
  QuoteResult,
  Resource,
  ResourceKind,
  ReviewData,
  RuntimeInfo,
  SitePricingSnapshot,
  SourceFetchHistoryItem,
  SourceTargetsResponse,
} from '../types/api'
import { trackJob } from './jobProgress'
import { resolveOnboardingDemoRequest } from './onboardingDemoData'
import { trStatic } from '../i18n'

const STORAGE_BASE_URL_KEY = 'pricemap_api_base_url'
const STORAGE_TOKEN_KEY = 'pricemap_manager_token'

let activeCsrfToken = ''
let unauthorizedHandler: (() => void) | undefined

export function setCsrfToken(token?: string | null): void {
  activeCsrfToken = token ? token.trim() : ''
}

export function setUnauthorizedHandler(fn?: () => void): void {
  unauthorizedHandler = fn
}

export function getApiBaseUrl(): string {
  return localStorage.getItem(STORAGE_BASE_URL_KEY) ?? ''
}

export function setApiBaseUrl(url: string): void {
  const cleaned = url.trim().replace(/\/+$/, '')
  if (cleaned) {
    localStorage.setItem(STORAGE_BASE_URL_KEY, cleaned)
  } else {
    localStorage.removeItem(STORAGE_BASE_URL_KEY)
  }
}

export function getManagerToken(): string {
  return sessionStorage.getItem(STORAGE_TOKEN_KEY) ?? ''
}

export function setManagerToken(token: string): void {
  const cleaned = token.trim()
  if (cleaned) {
    sessionStorage.setItem(STORAGE_TOKEN_KEY, cleaned)
  } else {
    sessionStorage.removeItem(STORAGE_TOKEN_KEY)
  }
}

export class ApiClientError extends Error {
  status: number
  code: string
  details?: any
  remediation: string

  constructor(status: number, code: string, message: string, details?: any) {
    super(message)
    this.name = 'ApiClientError'
    this.status = status
    this.code = code
    this.details = details
    this.remediation = getRemediationHint(status, code)
  }
}

export function getRemediationHint(status: number, code: string): string {
  if (status === 409) {
    if (code === 'reconcile_required') {
      return trStatic(
        '上次远端写回结果不明或仍在进行，请先执行「回读核对 (Reconcile)」确认远端状态后再继续。',
        'Previous remote writeback status is uncertain or still in progress. Please run Reconcile to verify remote state first.',
      )
    }
    if (code === 'agent_busy') {
      return trStatic(
        '当前已有一个活动的 Agent 任务（单实例限制 1 个并发 Agent），请等待其结束或取消后再恢复/发起。',
        'An active Agent task is already running (limit: 1 concurrent Agent per instance). Wait for it to finish or cancel it first.',
      )
    }
    if (code === 'job_active') {
      return trStatic(
        '远端写入任务仍在运行中，请等待任务停止后再执行回读核对。',
        'Remote writeback job is still running. Wait for it to stop before reconciling.',
      )
    }
    return trStatic(
      '资源版本已发生变更 (409 Version Conflict)。您的输入已保留，请刷新最新资源版本并重新预览后再提交。',
      'Resource version changed (409 Version Conflict). Your draft is preserved; refresh the latest version and preview again before submitting.',
    )
  }
  if (status === 423 || code === 'locked') {
    return trStatic(
      '该记录处于人工锁定状态 (423 Locked)，受保护不可直接覆盖或删除。请先显式解锁后再操作。',
      'This record is manually locked (423 Locked) and protected from overwrite or deletion. Unlock it explicitly first.',
    )
  }
  if (status === 428 || code === 'version_required') {
    return trStatic(
      '缺少 If-Match 版本号校验头 (428 Precondition Required)，请先读取最新资源版本。',
      'Missing If-Match version header (428 Precondition Required). Fetch the latest resource version first.',
    )
  }
  if (status === 422) {
    if (code === 'schedule_not_representable') {
      return trStatic(
        '分时/节假日规则无法压平为传统旧倍率 (422)。本工具支持分时账单试算，但拒绝将复杂周期静默降级为错误固定单价。',
        'Time-of-use / holiday schedule cannot be flattened into legacy static ratios (422). Silent downgrade to an inaccurate flat rate is refused.',
      )
    }
    if (code === 'calendar_out_of_coverage') {
      return trStatic(
        '所选计费时刻超出本地假日日历覆盖区间 (422)，请更新日历有效年份覆盖范围或调整试算时间。',
        'Selected billing timestamp falls outside local holiday calendar coverage (422). Update calendar coverage or adjust quote time.',
      )
    }
    if (code === 'stale_price') {
      return trStatic(
        '该价格标记为待重新确认 (Stale)，请先刷新对应来源或人工审核后再编译写入。',
        'This price is marked Stale. Refresh its source or review it manually before compiling for writeback.',
      )
    }
    if (code === 'write_adapter_disabled') {
      return trStatic(
        '目标操作需要旧版 option 或渠道写入适配。请在实例配置中开启 allow_legacy_writes，或改用新版 model_pricing 接口。',
        'Operation requires legacy option/channel write adapter. Enable allow_legacy_writes on the instance or use model_pricing.',
      )
    }
    if (code === 'price_not_effective' || code === 'price_expired') {
      return trStatic(
        '所选计费时间不在该价目表的生效有效期 (effective_from / effective_to) 内。',
        'Selected billing time is outside this price entry’s effective window (effective_from / effective_to).',
      )
    }
    return trStatic(
      '当前计费条件或实例适配能力不支持该转换操作 (422 Unprocessable)。',
      'Current billing conditions or instance adapter capabilities do not support this conversion (422 Unprocessable).',
    )
  }
  if (status === 429) {
    return trStatic(
      '已触发 Agent 工具调用次数或费用/Token 预算阈值守卫 (429 Budget Exhausted)，后续轮次已自动停止。',
      'Agent tool-call count or token/cost budget guard triggered (429 Budget Exhausted); subsequent turns were stopped automatically.',
    )
  }
  if (status === 502) {
    if (code === 'remote_write_uncertain') {
      return trStatic(
        '远端写响应或回读未确认 (502 Uncertain)。请勿盲目重试，先点击「回读核对 (Reconcile)」核实远端实际值。',
        'Remote write response or readback is uncertain (502 Uncertain). Do not retry blindly; run Reconcile first.',
      )
    }
    if (code === 'readback_mismatch') {
      return trStatic(
        '写入后远端回读值与预期不一致 (502 Readback Mismatch)，已停止后续步骤并保留现场。',
        'Remote readback after write did not match expected values (502 Readback Mismatch). Execution stopped to preserve state.',
      )
    }
    return trStatic(
      '远端 New API 实例返回错误或无法连接 (502 Bad Gateway)，请检查实例地址、令牌权限与服务状态。',
      'Remote New API instance returned an error or is unreachable (502 Bad Gateway). Check base URL, token permissions, and server status.',
    )
  }
  if (status === 503) {
    if (code === 'pi_not_configured') {
      return trStatic(
        '后端启动时未指定 -pi 运行时路径 (503 Pi Not Configured)。常规目录、来源刷新、核价试算与变更管理均可正常使用。',
        'Backend started without -pi runtime path (503 Pi Not Configured). Catalog, source sync, pricing, and writeback remain available.',
      )
    }
    if (code === 'search_not_configured') {
      return trStatic(
        '尚未配置外部 HTTP 搜索接口 (settings/search)。仍可使用官方域名索引发现 (source.discover) 与原文采集。',
        'External HTTP search endpoint (settings/search) is not configured. Official domain discovery (source.discover) remains available.',
      )
    }
    return trStatic(
      '可选依赖服务未配置 (503 Service Unavailable)。',
      'Optional dependency service is not configured (503 Service Unavailable).',
    )
  }
  if (status === 401) {
    if (code === 'inference_token_invalid') {
      return trStatic(
        '当前站点的推理 Key 无效或已过期，请补充填入新的推理 Key 或自动创建 PriceMap 推理 Key。',
        'The current site Inference Key is invalid or expired. Enter a new Inference Key or auto-create a PriceMap Inference Key.',
      )
    }
    if (code === 'invalid_credentials') {
      return trStatic(
        '管理员账号或密码不正确，请核对后重新输入。',
        'Invalid administrator username or password.',
      )
    }
    if (code === 'web_auth_required') {
      return trStatic(
        '管理员登录状态已过期，请重新登录。',
        'Administrator session has expired. Please sign in again.',
      )
    }
    return trStatic(
      '本地管理鉴权未通过 (401 Unauthorized)，请登录管理员账号或配置有效的访问令牌。',
      'Authentication failed (401 Unauthorized). Please sign in as administrator.',
    )
  }
  if (code === 'inference_token_required' || code === 'inference_token_routing_suffix') {
    return trStatic(
      '智能体调用需要站点独立的推理 Key（非渠道上游 Key），请补充填入推理 Key 或一键自动创建 PriceMap 推理 Key。',
      'Agent inference requires a site-level Inference Key (separate from channel upstream keys). Enter an Inference Key or auto-create a PriceMap Inference Key.',
    )
  }
  return trStatic(
    '请检查输入参数格式（金额/倍率须为非负十进制字符串，禁止科学计数法或分数）。',
    'Check input format (amounts and ratios must be non-negative decimal strings; scientific notation and fractions are not allowed).',
  )
}

function buildUrl(path: string): string {
  const base = getApiBaseUrl()
  if (path.startsWith('/healthz')) {
    return `${base}${path}`
  }
  const normalized = path.startsWith('/') ? path : `/${path}`
  const apiPath = normalized.startsWith('/api/v1') ? normalized : `/api/v1${normalized}`
  return `${base}${apiPath}`
}

function buildHeaders(extra?: Record<string, string>, method = 'GET'): Record<string, string> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
    ...extra,
  }
  const token = getManagerToken()
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }
  const upper = method.toUpperCase()
  if (activeCsrfToken && (upper === 'POST' || upper === 'PUT' || upper === 'PATCH' || upper === 'DELETE')) {
    headers['X-CSRF-Token'] = activeCsrfToken
  }
  return headers
}

async function request<T>(
  method: string,
  path: string,
  body?: any,
  extraHeaders?: Record<string, string>
): Promise<T> {
  const demoIntercepted = resolveOnboardingDemoRequest<T>(
    method,
    path,
    () => new ApiClientError(403, 'onboarding_demo_readonly', '新手引导演示模式下不修改真实数据'),
  )
  if (demoIntercepted.handled) {
    return demoIntercepted.value
  }
  const headers = buildHeaders(extraHeaders, method)
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }
  const res = await fetch(buildUrl(path), {
    method,
    headers,
    credentials: 'include',
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  let parsed: any = null
  if (text) {
    try {
      parsed = JSON.parse(text)
    } catch {
      parsed = { raw: text }
    }
  }
  if (!res.ok) {
    const errObj = parsed?.error
    const code = errObj?.code || `http_${res.status}`
    const message = errObj?.message || `HTTP ${res.status} ${res.statusText}`
    const details = errObj?.details
    if (res.status === 401 && code === 'web_auth_required') {
      unauthorizedHandler?.()
    }
    throw new ApiClientError(res.status, code, message, details)
  }
  return parsed as T
}

async function waitForJob(initialJob: Resource<JobData>): Promise<Resource<JobData>> {
  return trackJob(initialJob, api)
}

export const api = {
  async listAllResources<T = Record<string, any>>(kind: ResourceKind | string, filters: Record<string, any> = {}): Promise<PaginatedList<T>> {
    const items: Resource<T>[] = []
    for (let offset = 0; ; ) {
      const page = await api.listResources<T>(kind, { ...filters, offset, limit: 500 })
      items.push(...page.items)
      if (items.length >= page.total || page.items.length === 0) return { items, total: page.total, offset: 0, limit: items.length }
      offset += page.items.length
    }
  },
  salesPlan(spec: Record<string, any>): Promise<any> { return request('POST', '/pricing/sales-plan', spec) },
  salesPreview(spec: Record<string, any>): Promise<Resource<ChangeData>> { return request('POST', '/pricing/sales-preview', spec) },
  getExchangeRate(): Promise<ExchangeRateInfo> {
    return request('GET', '/pricing/exchange-rate')
  },
  refreshExchangeRate(): Promise<ExchangeRateInfo> {
    return request('POST', '/pricing/exchange-rate/refresh', {})
  },
  saveExchangeRate(rate: string): Promise<ExchangeRateInfo> {
    return request('PUT', '/pricing/exchange-rate', { rate })
  },
  // Web Admin Auth
  getAuthMe(): Promise<AuthSessionInfo> {
    return request('GET', '/auth/me')
  },
  setupAdmin(payload: { username: string; password: string }): Promise<AuthSessionInfo> {
    return request('POST', '/auth/setup', payload)
  },
  loginAdmin(payload: { username: string; password: string; remember?: boolean }): Promise<AuthSessionInfo> {
    return request('POST', '/auth/login', payload)
  },
  logoutAdmin(): Promise<{ ok: boolean }> {
    return request('POST', '/auth/logout', {})
  },
  changeAdminPassword(payload: { current_password: string; new_password: string; username?: string }): Promise<AuthSessionInfo> {
    return request('POST', '/auth/password', payload)
  },

  // Health & Runtime
  checkHealth(): Promise<{ status: string; version: string }> {
    return request('GET', '/healthz')
  },
  getRuntime(): Promise<RuntimeInfo> {
    return request('GET', '/runtime')
  },

  // Generic CRUD
  listResources<T = Record<string, any>>(
    kind: ResourceKind | string,
    params?: {
      q?: string
      offset?: number
      limit?: number
      instance_id?: string
      source_id?: string
      model_id?: string
      channel_id?: string
      status?: string
      provider_id?: string
    }
  ): Promise<PaginatedList<T>> {
    const search = new URLSearchParams()
    if (params) {
      Object.entries(params).forEach(([k, v]) => {
        if (v !== undefined && v !== '') {
          search.set(k, String(v))
        }
      })
    }
    const qs = search.toString()
    return request('GET', `/${kind}${qs ? `?${qs}` : ''}`)
  },

  getResource<T = Record<string, any>>(kind: ResourceKind | string, id: string): Promise<Resource<T>> {
    return request('GET', `/${kind}/${encodeURIComponent(id)}`)
  },

  createResource<T = Record<string, any>>(
    kind: ResourceKind | string,
    data: Record<string, any>
  ): Promise<Resource<T>> {
    return request('POST', `/${kind}`, data)
  },

  updateResource<T = Record<string, any>>(
    kind: ResourceKind | string,
    id: string,
    data: Record<string, any>,
    version: number
  ): Promise<Resource<T>> {
    return request('PUT', `/${kind}/${encodeURIComponent(id)}`, data, {
      'If-Match': String(version),
    })
  },

  deleteResource(kind: ResourceKind | string, id: string, version: number): Promise<{ deleted: boolean }> {
    return request('DELETE', `/${kind}/${encodeURIComponent(id)}`, undefined, {
      'If-Match': String(version),
    })
  },

  getResourceHistory<T = Record<string, any>>(
    kind: ResourceKind | string,
    id: string
  ): Promise<Resource<T>[]> {
    return request('GET', `/${kind}/${encodeURIComponent(id)}/history`)
  },

  // Instances & Channels & Agent Configs
  probeInstance(id: string): Promise<{
    connected: boolean
    channels_sample_count: number
    channels_total: number
    capabilities: Record<string, any>
  }> {
    return request('POST', `/instances/${encodeURIComponent(id)}/probe`, {})
  },

  getSitePricing(id: string): Promise<SitePricingSnapshot> {
    return request('GET', `/instances/${encodeURIComponent(id)}/site-pricing`)
  },

  provisionInferenceToken(
    id: string,
    payload: { name?: string; force_new?: boolean } = {}
  ): Promise<{
    provisioned: boolean
    reused?: boolean
    token_name: string
    instance: Resource<InstanceData>
  }> {
    return request('POST', `/instances/${encodeURIComponent(id)}/inference-token`, payload)
  },

  async syncInstance(id: string): Promise<Resource<JobData>> {
    const job = await request<Resource<JobData>>('POST', `/instances/${encodeURIComponent(id)}/sync`, {})
    return waitForJob(job)
  },

  fetchChannelModels(instanceId: string, channelId: string): Promise<{ channel: Record<string, any> }> {
    return request(
      'POST',
      `/instances/${encodeURIComponent(instanceId)}/channels/${encodeURIComponent(channelId)}/models`,
      {}
    )
  },

  scanUpstreamModels(
    instanceId: string,
    channelId: string
  ): Promise<{
    instance_id: string
    channel_id: string
    models: string[]
    discovered: number
    enabled_remotely: boolean
  }> {
    return request(
      'POST',
      `/instances/${encodeURIComponent(instanceId)}/channels/${encodeURIComponent(channelId)}/upstream-models`,
      {}
    )
  },

  testAgentConfig(id: string): Promise<{
    success: boolean
    route: string
    pin_verified_by_log: boolean
    output: any
  }> {
    return request('POST', `/agent-configs/${encodeURIComponent(id)}/test`, {})
  },

  // Catalog & Baseline
  getCatalogGroups(includeChannel = false): Promise<{ items: CatalogGroup[]; total: number }> {
    return request('GET', includeChannel ? '/catalog/groups?include_channel=true' : '/catalog/groups')
  },

  matchCatalog(payload: { instance_id?: string; apply_exact?: boolean; configured_only?: boolean }): Promise<{
    items: Array<{
      offering_id: string
      upstream_model: string
      status: 'exact_unique' | 'ambiguous_publisher' | 'needs_agent' | string
      model_id?: string
      candidates: Array<{ model_id: string; official_id: string; reason: string; auto_apply: boolean }>
    }>
    matching: string
  }> {
    return request('POST', '/catalog/match', payload)
  },

  mergeCatalog(payload: {
    target_model_id: string
    offering_ids: string[]
    expected_versions: Record<string, number>
    apply: boolean
  }): Promise<any> {
    return request('POST', '/catalog/merge', payload)
  },

  splitCatalog(payload: {
    target_model_id: string
    offering_ids: string[]
    expected_versions: Record<string, number>
    apply: boolean
  }): Promise<any> {
    return request('POST', '/catalog/split', payload)
  },

  exportCatalog(): Promise<{
    schema_version: string
    product_name: string
    exported_at: string
    resources: Resource[]
  }> {
    return request('GET', '/catalog/export')
  },

  importCatalog(payload: { resources: any[]; overwrite: boolean }): Promise<{
    imported: number
    total: number
    atomic: boolean
  }> {
    return request('POST', '/catalog/import', payload)
  },

  getBaseline(): Promise<Resource> {
    return request('GET', '/catalog/baseline')
  },

  pullBaseline(payload: {
    owner: string
    repo: string
    commit: string
    path: string
  }): Promise<{
    baseline_id: string
    resources: number
    applied: boolean
    sha256: string
  }> {
    return request('POST', '/catalog/pull-baseline', payload)
  },

  resetCatalog(payload: {
    baseline_id?: string
    apply: boolean
    expected_versions?: Record<string, number>
  }): Promise<any> {
    return request('POST', '/catalog/reset', payload)
  },

  // Sources & Evidence
  async refreshSource(id: string): Promise<Resource<JobData>> {
    const job = await request<Resource<JobData>>('POST', `/sources/${encodeURIComponent(id)}/refresh`, {})
    return waitForJob(job)
  },

  getSourceTargets(id: string): Promise<SourceTargetsResponse> {
    return request('GET', `/sources/${encodeURIComponent(id)}/targets`)
  },

  startSourceTargetRefresh(sourceId: string, targetId: string): Promise<Resource<JobData>> {
    return request(
      'POST',
      `/sources/${encodeURIComponent(sourceId)}/targets/${encodeURIComponent(targetId)}/refresh`,
      {}
    )
  },

  saveSourceTargetCredential(
    sourceId: string,
    targetId: string,
    apiKey: string
  ): Promise<{ credential_configured: boolean }> {
    return request(
      'POST',
      `/sources/${encodeURIComponent(sourceId)}/targets/${encodeURIComponent(targetId)}/credential`,
      { api_key: apiKey }
    )
  },

  discoverSource(id: string): Promise<{
    source_id: string
    candidate_urls: string[]
    persisted: boolean
  }> {
    return request('POST', `/sources/${encodeURIComponent(id)}/discover`, {})
  },

  getEvidence(id: string): Promise<EvidenceDetail> {
    return request('GET', `/evidence/${encodeURIComponent(id)}`)
  },

  getSourceFetchHistory(id: string): Promise<{
    source_id: string
    items: SourceFetchHistoryItem[]
    total: number
  }> {
    return request('GET', `/sources/${encodeURIComponent(id)}/fetch-history`)
  },

  // Pricing & Quote
  quotePrice(payload: Record<string, any>): Promise<QuoteResult> {
    return request('POST', '/pricing/quote', payload)
  },

  compileNewApiConfig(payload: {
    price_id: string
    model?: string
    usd_per_currency?: string
  }): Promise<CompiledPriceResult> {
    return request('POST', '/pricing/new-api-config', payload)
  },

  // Changes
  listChanges(): Promise<Resource<ChangeData>[]> {
    return request('GET', '/changes')
  },

  getChange(id: string): Promise<Resource<ChangeData>> {
    return request('GET', `/changes/${encodeURIComponent(id)}`)
  },

  previewChange(payload: {
    instance_id: string
    price_id?: string
    price_version?: number
    operations: Array<Record<string, any>>
  }): Promise<Resource<ChangeData>> {
    return request('POST', '/changes/preview', payload)
  },

  previewSiteMapping(payload: {
    instance_id: string
    routes: Array<{ offering_id: string; downstream_model: string; upstream_model: string }>
    expected_versions: Record<string, number>
    keep_original: boolean
  }): Promise<Resource<ChangeData>> { return request('POST', '/catalog/site-mapping-preview', payload) },

  applyChange(id: string, version: number, idempotencyKey?: string): Promise<Resource<JobData>> {
    return request(
      'POST',
      `/changes/${encodeURIComponent(id)}/apply`,
      { idempotency_key: idempotencyKey || `apply-${id}-v${version}` },
      { 'If-Match': String(version) }
    )
  },

  rollbackChange(id: string, version: number, idempotencyKey?: string): Promise<Resource<JobData>> {
    return request(
      'POST',
      `/changes/${encodeURIComponent(id)}/rollback`,
      { idempotency_key: idempotencyKey || `rollback-${id}-v${version}` },
      { 'If-Match': String(version) }
    )
  },

  reconcileChange(id: string, version: number): Promise<Resource<ChangeData>> {
    return request(
      'POST',
      `/changes/${encodeURIComponent(id)}/reconcile`,
      {},
      { 'If-Match': String(version) }
    )
  },

  // Reviews
  listReviews(): Promise<Resource<ReviewData>[]> {
    return request('GET', '/reviews')
  },

  getReview(id: string): Promise<Resource<ReviewData>> {
    return request('GET', `/reviews/${encodeURIComponent(id)}`)
  },

  createReview(payload: Record<string, any>): Promise<Resource<ReviewData>> {
    return request('POST', '/reviews', payload)
  },

  approveReview(id: string, version: number): Promise<Resource<ReviewData>> {
    return request('POST', `/reviews/${encodeURIComponent(id)}/approve`, {}, {
      'If-Match': String(version),
    })
  },

  rejectReview(id: string, version: number, reason?: string): Promise<Resource<ReviewData>> {
    return request('POST', `/reviews/${encodeURIComponent(id)}/reject`, { reason: reason || '' }, {
      'If-Match': String(version),
    })
  },

  // Jobs & Events
  waitForJob(job: Resource<JobData>, onEvent?: (event: JobEvent) => void): Promise<Resource<JobData>> {
    return trackJob(job, api, { onEvent })
  },
  listJobs(): Promise<Resource<JobData>[]> {
    return request('GET', '/jobs')
  },

  getJob(id: string): Promise<Resource<JobData>> {
    return request('GET', `/jobs/${encodeURIComponent(id)}`)
  },

  createJob(type: string, input: Record<string, any>): Promise<Resource<JobData>> {
    return request('POST', '/jobs', { type, input })
  },

  cancelJob(id: string): Promise<{ status: string }> {
    return request('POST', `/jobs/${encodeURIComponent(id)}/cancel`, {})
  },

  resumeJob(id: string): Promise<Resource<JobData>> {
    return request('POST', `/jobs/${encodeURIComponent(id)}/resume`, {})
  },

  sendJobMessage(
    id: string,
    text: string,
    mode: 'steer' | 'follow_up' = 'follow_up'
  ): Promise<{ accepted: boolean }> {
    return request('POST', `/jobs/${encodeURIComponent(id)}/messages`, { text, mode })
  },

  getJobEventsJson(id: string, after = 0): Promise<{ items: JobEvent[] }> {
    return request('GET', `/jobs/${encodeURIComponent(id)}/events?format=json&after=${after}`)
  },

  // Agent AI Call Records & Conversation Sessions
  listAgentRecords(params?: {
    q?: string
    session_id?: string
    job_id?: string
    status?: string
    model?: string
    channel_id?: string
    effort?: string
    endpoint?: string
    window?: string
    from?: number
    to?: number
    limit?: number
  }): Promise<AgentRecordsListResponse> {
    const search = new URLSearchParams()
    if (params) {
      Object.entries(params).forEach(([k, v]) => {
        if (v !== undefined && v !== '') {
          search.set(k, String(v))
        }
      })
    }
    const qs = search.toString()
    return request('GET', `/agent-records${qs ? `?${qs}` : ''}`)
  },

  getAgentRecord(id: string): Promise<AgentCallRecord> {
    return request('GET', `/agent-records/${encodeURIComponent(id)}`)
  },

  getAgentSession(sessionOrJobId: string): Promise<AgentSessionDetail> {
    return request('GET', `/agent-records/session/${encodeURIComponent(sessionOrJobId)}`)
  },

  // OpenRouter cross-check & official-scrape fallback for global closed-source vendors
  getOpenRouterCrossCheck(params?: {
    source_id?: string
    include_legacy?: boolean
    include_stale?: boolean
  }): Promise<OpenRouterCrossCheckResponse> {
    const search = new URLSearchParams()
    if (params?.source_id) search.set('source_id', params.source_id)
    if (params?.include_legacy) search.set('include_legacy', 'true')
    if (params?.include_stale) search.set('include_stale', 'true')
    const qs = search.toString()
    return request('GET', `/pricing/openrouter-crosscheck${qs ? `?${qs}` : ''}`)
  },

  runOpenRouterFallback(
    sourceId: string,
    payload?: {
      refresh_openrouter?: boolean
      apply?: boolean
      include_stale_official?: boolean
      include_legacy?: boolean
    }
  ): Promise<OpenRouterFallbackResponse> {
    return request('POST', `/sources/${encodeURIComponent(sourceId)}/openrouter-fallback`, payload ?? {})
  },

  refreshCalendar(calendarId: string): Promise<CalendarRefreshResponse> {
    return request('POST', `/calendars/${encodeURIComponent(calendarId)}/refresh`, {})
  },

  getOpenRouterConflicts(params?: {
    source_id?: string
    include_resolved?: boolean
  }): Promise<OpenRouterConflictsResponse> {
    const search = new URLSearchParams()
    if (params?.source_id) search.set('source_id', params.source_id)
    if (params?.include_resolved) search.set('include_resolved', 'true')
    const qs = search.toString()
    return request('GET', `/pricing/openrouter-conflicts${qs ? `?${qs}` : ''}`)
  },

  resolveOpenRouterConflict(payload: {
    source_id: string
    action: 'keep_official' | 'use_openrouter' | 'adopt_new_model' | 'dismiss_new_model'
    official_id?: string
    openrouter_bare_id?: string
    openrouter_model_id?: string
  }): Promise<Record<string, any>> {
    return request('POST', '/pricing/openrouter-conflicts/resolve', payload)
  },

  getArtificialAnalysisConfig(): Promise<ArtificialAnalysisConfig> {
    return request('GET', '/extensions/artificial-analysis')
  },

  saveArtificialAnalysisConfig(payload: {
    api_key?: string
    url?: string
    clear_api_key?: boolean
  }): Promise<ArtificialAnalysisConfig> {
    return request('PUT', '/extensions/artificial-analysis', payload)
  },

  syncArtificialAnalysis(): Promise<ArtificialAnalysisSyncResult> {
    return request('POST', '/extensions/artificial-analysis/sync', {})
  },

  syncOpenRouterCapabilities(): Promise<Record<string, any>> {
    return request('POST', '/extensions/openrouter-capabilities/sync', {})
  },
}

/**
 * Fetch-based SSE Stream Reader supporting Authorization header, Last-Event-ID replay,
 * and strict sequence deduplication.
 */
export function connectJobEventStream(options: {
  jobId: string
  afterSequence?: number
  onEvent: (ev: JobEvent) => void
  onStatusChange?: (state: 'connecting' | 'connected' | 'disconnected' | 'error', detail?: string) => void
}): { abort: () => void; getLastSequence: () => number } {
  const controller = new AbortController()
  let lastSeq = options.afterSequence ?? 0
  const seenSequences = new Set<number>()

  const run = async () => {
    options.onStatusChange?.('connecting')
    try {
      const headers = buildHeaders({
        Accept: 'text/event-stream',
        'Cache-Control': 'no-cache',
      })
      if (lastSeq > 0) {
        headers['Last-Event-ID'] = String(lastSeq)
      }
      const url = buildUrl(`/jobs/${encodeURIComponent(options.jobId)}/events?after=${lastSeq}`)
      const res = await fetch(url, {
        method: 'GET',
        headers,
        credentials: 'include',
        signal: controller.signal,
      })
      if (!res.ok || !res.body) {
        throw new Error(`SSE HTTP ${res.status}`)
      }
      options.onStatusChange?.('connected')

      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { value, done } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        const blocks = buffer.split('\n\n')
        buffer = blocks.pop() ?? ''

        for (const block of blocks) {
          const lines = block.split('\n')
          let dataLine = ''
          for (const line of lines) {
            if (line.startsWith('data:')) {
              dataLine += line.slice(5).trim()
            }
          }
          if (!dataLine) continue
          try {
            const parsed = JSON.parse(dataLine) as JobEvent
            if (typeof parsed.sequence === 'number') {
              if (seenSequences.has(parsed.sequence) || parsed.sequence <= (options.afterSequence ?? 0)) {
                continue
              }
              seenSequences.add(parsed.sequence)
              if (parsed.sequence > lastSeq) {
                lastSeq = parsed.sequence
              }
              options.onEvent(parsed)
            }
          } catch {
            // ignore non-json comments or heartbeats
          }
        }
      }
      if (!controller.signal.aborted) {
        options.onStatusChange?.('disconnected')
      }
    } catch (err: any) {
      if (controller.signal.aborted) {
        options.onStatusChange?.('disconnected', trStatic('已手动断开流连接', 'Stream disconnected manually'))
        return
      }
      options.onStatusChange?.('error', err?.message || trStatic('SSE 连接中断', 'SSE connection interrupted'))
    }
  }

  void run()

  return {
    abort: () => controller.abort(),
    getLastSequence: () => lastSeq,
  }
}
