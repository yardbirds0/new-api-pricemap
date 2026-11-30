import React from 'react';
import { Button, Input, Modal, Select, Spin, Tooltip } from 'antd';
import {
  EditOutlined,
  ExternalLinkOutlined,
  FileTextOutlined,
  PlusOutlined,
} from '../icons';
import { EmptyState, MarkdownContentViewer, Tag } from '../common';
import { Notice, useToast } from '../feedback';
import { useI18n, type Locale } from '../../i18n';
import { localizePublisherName, localizeSourceName } from '../../i18n/catalogNames';
import { api, ApiClientError } from '../../services/api';
import type {
  CapabilityFieldEntry,
  CapabilityProfile,
  EvidenceDetail,
  ModelData,
} from '../../types/api';
import {
  applyLocalCapabilityEdit,
  CAPABILITY_FIELD_META,
  classifyPerformanceMetric,
  classifyProfileScope,
  formatCheckedAtDate,
  formatPerformanceValue,
  formatTokenCount,
  getCategoryLabel,
  getFieldCategory,
  getFieldLabel,
  getOriginLabel,
  getPerformanceGroupLabel,
  getProfileScopeLabel,
  parseCapabilityInputValue,
  PERFORMANCE_GROUP_ORDER,
  sortCapabilityProfiles,
  SPEC_CATEGORY_ORDER,
  type CapabilityCategoryKey,
  type PerformanceGroupKey,
} from '../../utils/capabilities';
import styles from './ModelCapabilitiesSection.module.css';

interface ModelCapabilitiesSectionProps {
  modelId?: string;
  officialId: string;
  publisherId: string;
  capabilityProfiles?: Record<string, CapabilityProfile>;
  locked?: boolean;
  onUpdated?: () => Promise<void> | void;
}

interface LocalFieldEditorState {
  isNew: boolean;
  scope: string;
  providerId: string;
  conditions?: Record<string, any>;
  fieldKey: string;
  valueType: 'string' | 'number' | 'boolean' | 'json';
  rawValue: string;
  url: string;
}

function inferValueType(val: unknown): {
  type: 'string' | 'number' | 'boolean' | 'json';
  raw: string;
} {
  if (typeof val === 'boolean') return { type: 'boolean', raw: String(val) };
  if (typeof val === 'number') return { type: 'number', raw: String(val) };
  if (typeof val === 'string') return { type: 'string', raw: val };
  if (val !== null && val !== undefined) {
    return { type: 'json', raw: JSON.stringify(val, null, 2) };
  }
  return { type: 'string', raw: '' };
}

function getOriginTone(origin?: string): 'success' | 'accent' | 'warn' | 'neutral' {
  switch (origin) {
    case 'official':
      return 'success';
    case 'local':
      return 'accent';
    case 'benchmark':
      return 'warn';
    default:
      return 'neutral';
  }
}

function getPerformanceGroupTone(group: PerformanceGroupKey): 'success' | 'accent' | 'warn' | 'neutral' {
  switch (group) {
    case 'official_peak':
      return 'success';
    case 'multiplier':
      return 'accent';
    case 'benchmark':
      return 'warn';
    default:
      return 'neutral';
  }
}

function renderObjectInline(obj: Record<string, any>): React.ReactNode {
  const entries = Object.entries(obj).filter(([, v]) => v !== undefined && v !== null);
  if (entries.length === 0) return '—';
  return (
    <div className={styles['object-kv-list']}>
      {entries.map(([k, v]) => (
        <span key={k} className={styles['object-kv-item']}>
          <span className={styles['object-kv-k']}>{k}:</span>
          <span className={styles['object-kv-v']}>
            {typeof v === 'object' ? JSON.stringify(v) : String(v)}
          </span>
        </span>
      ))}
    </div>
  );
}

function renderFieldValue(
  fieldKey: string,
  value: unknown,
  locale: Locale,
): React.ReactNode {
  const en = locale === 'en';
  if (value === undefined || value === null) {
    return <span style={{ color: 'var(--muted)' }}>{en ? 'Unknown' : '未知'}</span>;
  }

  if (typeof value === 'boolean') {
    return value ? (
      <Tag size="small" tone="success">
        {en ? 'Supported' : '支持'}
      </Tag>
    ) : (
      <Tag size="small" tone="danger">
        {en ? 'Not supported' : '不支持'}
      </Tag>
    );
  }

  const meta = CAPABILITY_FIELD_META[fieldKey];
  if (meta?.format === 'tokens') {
    return (
      <span style={{ fontFamily: 'var(--font-mono)', fontWeight: 600 }}>
        {formatTokenCount(value)}
      </span>
    );
  }

  if (meta?.category === 'performance') {
    return (
      <span style={{ fontFamily: 'var(--font-mono)', fontWeight: 600 }}>
        {formatPerformanceValue(fieldKey, value, locale)}
      </span>
    );
  }

  if (meta?.format === 'date' && typeof value === 'string') {
    return <code style={{ fontFamily: 'var(--font-mono)' }}>{formatCheckedAtDate(value)}</code>;
  }

  if (Array.isArray(value)) {
    if (value.length === 0) return <span style={{ color: 'var(--muted)' }}>—</span>;
    return (
      <div className={styles['value-chips']}>
        {value.map((item, idx) => (
          <span key={idx} className={styles['value-chip']}>
            {typeof item === 'object' && item !== null
              ? Object.entries(item)
                  .map(([k, v]) => `${k}=${typeof v === 'object' ? JSON.stringify(v) : String(v)}`)
                  .join(', ')
              : String(item)}
          </span>
        ))}
      </div>
    );
  }

  if (typeof value === 'object') {
    return renderObjectInline(value as Record<string, any>);
  }

  return <span>{String(value)}</span>;
}

export const ModelCapabilitiesSection: React.FC<ModelCapabilitiesSectionProps> = ({
  modelId,
  officialId,
  publisherId,
  capabilityProfiles,
  locked,
  onUpdated,
}) => {
  const { locale, tr } = useI18n();
  const toast = useToast();

  const sortedProfiles = React.useMemo(
    () => sortCapabilityProfiles(capabilityProfiles),
    [capabilityProfiles],
  );

  const specProfiles = React.useMemo(
    () => sortedProfiles.filter((p) => classifyProfileScope(p.scope).kind !== 'performance'),
    [sortedProfiles],
  );
  const perfProfiles = React.useMemo(
    () => sortedProfiles.filter((p) => classifyProfileScope(p.scope).kind === 'performance'),
    [sortedProfiles],
  );

  const [selectedScope, setSelectedScope] = React.useState<string>('all');
  const [editor, setEditor] = React.useState<LocalFieldEditorState | null>(null);
  const [savingEdit, setSavingEdit] = React.useState(false);

  const [evidenceId, setEvidenceId] = React.useState<string | null>(null);
  const [evidenceDetail, setEvidenceDetail] = React.useState<EvidenceDetail | null>(null);
  const [loadingEvidence, setLoadingEvidence] = React.useState(false);

  // Reset scope selection when switching models
  React.useEffect(() => {
    setSelectedScope('all');
  }, [modelId, officialId]);

  React.useEffect(() => {
    if (!evidenceId) {
      setEvidenceDetail(null);
      return;
    }
    let cancelled = false;
    setLoadingEvidence(true);
    api
      .getEvidence(evidenceId)
      .then((detail) => {
        if (!cancelled) setEvidenceDetail(detail);
      })
      .catch((err) => {
        if (!cancelled) {
          toast.error(tr('读取证据原文失败', 'Failed to load evidence'), { error: err });
          setEvidenceId(null);
        }
      })
      .finally(() => {
        if (!cancelled) setLoadingEvidence(false);
      });
    return () => {
      cancelled = true;
    };
  }, [evidenceId, toast, tr]);

  const visibleSpecProfiles = React.useMemo(() => {
    if (selectedScope === 'all') return specProfiles;
    return specProfiles.filter((p) => p.scope === selectedScope);
  }, [specProfiles, selectedScope]);

  const groupedPerformance = React.useMemo(() => {
    const groups: Record<
      PerformanceGroupKey,
      Array<{
        profile: CapabilityProfile;
        fieldKey: string;
        entry: CapabilityFieldEntry;
      }>
    > = {
      official_peak: [],
      multiplier: [],
      benchmark: [],
      image_latency: [],
      other: [],
    };
    for (const profile of perfProfiles) {
      for (const [fieldKey, entry] of Object.entries(profile.fields || {})) {
        if (!entry || entry.value === undefined || entry.value === null) continue;
        const g = classifyPerformanceMetric(fieldKey);
        groups[g].push({ profile, fieldKey, entry });
      }
    }
    return groups;
  }, [perfProfiles]);

  const openEditField = (
    profile: CapabilityProfile,
    fieldKey: string,
    entry: CapabilityFieldEntry,
  ) => {
    const inferred = inferValueType(entry.value);
    setEditor({
      isNew: false,
      scope: profile.scope,
      providerId: profile.provider_id || publisherId,
      conditions: profile.conditions,
      fieldKey,
      valueType: inferred.type,
      rawValue: inferred.raw,
      url: entry.url || '',
    });
  };

  const openAddField = (scope = 'official', providerId?: string) => {
    setEditor({
      isNew: true,
      scope,
      providerId: providerId || publisherId,
      fieldKey: 'context_window',
      valueType: 'number',
      rawValue: '',
      url: '',
    });
  };

  const handleSaveLocalEdit = async () => {
    if (!editor || !modelId) return;
    const fieldKey = editor.fieldKey.trim();
    if (!fieldKey) {
      toast.warning(tr('请填写字段名', 'Please enter a field key'));
      return;
    }
    const parsed = parseCapabilityInputValue(editor.rawValue, editor.valueType);
    if (!parsed.ok) {
      toast.warning(
        tr(`字段值格式无效：${parsed.error}`, `Invalid field value: ${parsed.error}`),
      );
      return;
    }
    setSavingEdit(true);
    try {
      const freshModel = await api.getResource<ModelData>('models', modelId);
      if (freshModel.data.locked) {
        toast.warning(
          tr('该模型处于锁定状态 (locked)，请先解锁后再修改', 'This model is locked; unlock it before editing'),
        );
        setSavingEdit(false);
        return;
      }
      const nextData = applyLocalCapabilityEdit(freshModel.data, {
        scope: editor.scope.trim() || 'official',
        providerId: editor.providerId.trim() || freshModel.data.publisher_id,
        conditions: editor.conditions,
        fieldKey,
        value: parsed.value,
        url: editor.url.trim(),
      });
      await api.updateResource<ModelData>('models', modelId, nextData, freshModel.version);
      toast.success(
        tr('本地规格字段已保存', 'Local capability field saved'),
        {
          detail: tr(
            '该字段已标记为 origin: local，后续自动刷新将保留您的维护值。',
            'Marked as origin: local; future automatic refreshes will preserve this value.',
          ),
        },
      );
      setEditor(null);
      await onUpdated?.();
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 409) {
        toast.warning(
          tr('模型版本已变化 (409)，请重新保存以应用最新改动', 'Model version changed (409); please retry saving'),
        );
        await onUpdated?.();
      } else {
        toast.error(tr('保存本地规格字段失败', 'Failed to save local field'), { error: err });
      }
    } finally {
      setSavingEdit(false);
    }
  };

  const renderProvenance = (
    profile: CapabilityProfile,
    fieldKey: string,
    entry: CapabilityFieldEntry,
  ) => (
    <div className={styles['provenance']}>
      {entry.origin && (
        <Tag size="small" tone={getOriginTone(entry.origin)}>
          {getOriginLabel(entry.origin, locale)}
        </Tag>
      )}
      {entry.checked_at && (
        <Tooltip title={entry.checked_at}>
          <span className={styles['checked-date']}>{formatCheckedAtDate(entry.checked_at)}</span>
        </Tooltip>
      )}
      {entry.url && (
        <Tooltip title={entry.url}>
          <a
            href={entry.url}
            target="_blank"
            rel="noopener noreferrer"
            className={styles['icon-link']}
            aria-label={tr('查看出处链接', 'Open source URL')}
          >
            <ExternalLinkOutlined />
          </a>
        </Tooltip>
      )}
      {entry.evidence_id && (
        <Tooltip title={tr('查看抓取原文证据', 'Inspect captured evidence')}>
          <button
            type="button"
            className={styles['icon-link']}
            onClick={() => setEvidenceId(entry.evidence_id!)}
            aria-label={tr('查看原文证据', 'Inspect evidence')}
          >
            <FileTextOutlined />
          </button>
        </Tooltip>
      )}
      {modelId && !locked && (
        <Tooltip title={tr('本地维护此字段 (origin: local)', 'Maintain field locally (origin: local)')}>
          <button
            type="button"
            className={styles['icon-link']}
            onClick={() => openEditField(profile, fieldKey, entry)}
            aria-label={tr('编辑字段', 'Edit field')}
          >
            <EditOutlined />
          </button>
        </Tooltip>
      )}
    </div>
  );

  const renderSpecProfile = (profile: CapabilityProfile) => {
    const providerDisplay = profile.provider_id
      ? localizeSourceName(profile.provider_id, profile.provider_id, locale)
      : '—';
    const publisherDisplay = localizePublisherName(publisherId, locale);
    const conditions = Object.entries(profile.conditions || {}).filter(
      ([, v]) => v !== undefined && v !== null && String(v) !== '',
    );

    const byCategory: Record<CapabilityCategoryKey, Array<[string, CapabilityFieldEntry]>> = {
      token_limits: [],
      modalities: [],
      reasoning: [],
      tools: [],
      api_lifecycle: [],
      performance: [],
      additional: [],
    };
    for (const [k, entry] of Object.entries(profile.fields || {})) {
      if (!entry || entry.value === undefined || entry.value === null) continue;
      const cat = getFieldCategory(k);
      byCategory[cat].push([k, entry]);
    }

    // Reasoning highlight data (preserving vendor spelling, default tier, disable tiers)
    const reasoningEffortVal = profile.fields?.reasoning_effort?.value;
    const reasoningDefaultVal = profile.fields?.reasoning_default?.value;
    const reasoningParamVal = profile.fields?.reasoning_parameter?.value;
    const reasoningCanDisableVal = profile.fields?.reasoning_can_disable?.value;
    const reasoningDisableEffortsVal = profile.fields?.reasoning_disable_efforts?.value;
    const hasReasoningHighlight =
      Array.isArray(reasoningEffortVal) ||
      reasoningParamVal !== undefined ||
      reasoningDefaultVal !== undefined ||
      reasoningCanDisableVal !== undefined;

    return (
      <div key={profile.scope} className={styles['profile-block']}>
        <div className={styles['profile-header']}>
          <div className={styles['profile-meta']}>
            <Tag
              size="small"
              tone={
                classifyProfileScope(profile.scope).kind === 'official'
                  ? 'success'
                  : classifyProfileScope(profile.scope).kind === 'service'
                    ? 'accent'
                    : 'neutral'
              }
            >
              {getProfileScopeLabel(profile.scope, locale)}
            </Tag>
            <span className={styles['meta-pair']}>
              <span className={styles['meta-label']}>{tr('模型作者:', 'Author:')}</span>
              <span>{publisherDisplay}</span>
            </span>
            <span className={styles['meta-pair']}>
              <span className={styles['meta-label']}>{tr('数据提供方:', 'Provider:')}</span>
              <span>{providerDisplay}</span>
            </span>
          </div>
          {modelId && !locked && (
            <Button
              size="small"
              type="text"
              icon={<PlusOutlined />}
              onClick={() => openAddField(profile.scope, profile.provider_id)}
            >
              {tr('本地维护字段', 'Add Local Field')}
            </Button>
          )}
        </div>

        {conditions.length > 0 && (
          <div className={styles['conditions-strip']}>
            {conditions.map(([ck, cv]) => (
              <span key={ck} className={styles['condition-chip']}>
                <span className={styles['condition-key']}>{ck}</span>
                <span className={styles['condition-val']}>
                  {typeof cv === 'object' ? JSON.stringify(cv) : String(cv)}
                </span>
              </span>
            ))}
          </div>
        )}

        {/* Token Limits Grid */}
        {byCategory.token_limits.length > 0 && (
          <div className={styles['category-block']}>
            <span className={styles['category-title']}>
              {getCategoryLabel('token_limits', locale)}
            </span>
            <div className={styles['token-grid']}>
              {byCategory.token_limits.map(([fieldKey, entry]) => (
                <div key={fieldKey} className={styles['token-box']}>
                  <div className={styles['token-box-label']}>
                    <Tooltip title={fieldKey}>
                      <span>{getFieldLabel(fieldKey, locale)}</span>
                    </Tooltip>
                  </div>
                  <div className={styles['token-box-val']}>
                    {CAPABILITY_FIELD_META[fieldKey]?.format === 'tokens'
                      ? formatTokenCount(entry.value)
                      : renderFieldValue(fieldKey, entry.value, locale)}
                  </div>
                  {renderProvenance(profile, fieldKey, entry)}
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Remaining Spec Categories */}
        {SPEC_CATEGORY_ORDER.filter((c) => c !== 'token_limits').map((cat) => {
          const rows = byCategory[cat];
          if (rows.length === 0) return null;
          return (
            <div key={cat} className={styles['category-block']}>
              <span className={styles['category-title']}>{getCategoryLabel(cat, locale)}</span>

              {cat === 'reasoning' && hasReasoningHighlight && (
                <div className={styles['reasoning-banner']}>
                  {reasoningParamVal && (
                    <div className={styles['reasoning-row']}>
                      <span className={styles['meta-label']}>
                        {tr('思考参数：', 'Parameter:')}
                      </span>
                      <code style={{ fontFamily: 'var(--font-mono)', fontWeight: 600 }}>
                        {String(reasoningParamVal)}
                      </code>
                    </div>
                  )}
                  {Array.isArray(reasoningEffortVal) && reasoningEffortVal.length > 0 && (
                    <div className={styles['reasoning-row']}>
                      <span className={styles['meta-label']}>
                        {tr('档位（保留原厂拼写）：', 'Efforts (exact vendor spelling):')}
                      </span>
                      {reasoningEffortVal.map((lvl) => {
                        const lvlStr = String(lvl);
                        const isDefault =
                          reasoningDefaultVal !== undefined && String(reasoningDefaultVal) === lvlStr;
                        const isDisable =
                          Array.isArray(reasoningDisableEffortsVal) &&
                          reasoningDisableEffortsVal.map(String).includes(lvlStr);
                        return (
                          <span
                            key={lvlStr}
                            className={`${styles['effort-pill']} ${isDefault ? styles['effort-pill-default'] : ''} ${isDisable ? styles['effort-pill-disable'] : ''}`}
                          >
                            <span>{lvlStr}</span>
                            {isDefault && (
                              <span style={{ fontSize: 10 }}>
                                {tr('(默认)', '(default)')}
                              </span>
                            )}
                            {isDisable && (
                              <span style={{ fontSize: 10 }}>
                                {tr('(禁用)', '(disable)')}
                              </span>
                            )}
                          </span>
                        );
                      })}
                    </div>
                  )}
                  {(reasoningCanDisableVal !== undefined || reasoningDefaultVal !== undefined) &&
                    !Array.isArray(reasoningEffortVal) && (
                      <div className={styles['reasoning-row']}>
                        {reasoningDefaultVal !== undefined && (
                          <span>
                            <span className={styles['meta-label']}>
                              {tr('默认档：', 'Default: ')}
                            </span>
                            <code style={{ fontFamily: 'var(--font-mono)' }}>
                              {String(reasoningDefaultVal)}
                            </code>
                          </span>
                        )}
                        {reasoningCanDisableVal !== undefined && (
                          <Tag size="small" tone={reasoningCanDisableVal ? 'success' : 'danger'}>
                            {reasoningCanDisableVal
                              ? tr('支持关闭思考', 'Can disable')
                              : tr('不可关闭思考', 'Cannot disable')}
                          </Tag>
                        )}
                      </div>
                    )}
                </div>
              )}

              <div className={styles['field-table']}>
                {rows.map(([fieldKey, entry]) => {
                  const hasKnownMeta = Boolean(CAPABILITY_FIELD_META[fieldKey]);
                  return (
                    <div key={fieldKey} className={styles['field-row']}>
                      <div className={styles['field-name']}>
                        <span className={styles['field-name-label']}>
                          {getFieldLabel(fieldKey, locale)}
                        </span>
                        {(!hasKnownMeta || cat === 'additional') && (
                          <span className={styles['field-name-key']}>{fieldKey}</span>
                        )}
                      </div>
                      <div className={styles['field-value']}>
                        {renderFieldValue(fieldKey, entry.value, locale)}
                      </div>
                      {renderProvenance(profile, fieldKey, entry)}
                    </div>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    );
  };

  return (
    <div className={styles['section']}>
      {/* Model Specs & Capabilities Card */}
      <div className={styles['card']}>
        <div className={styles['card-head']}>
          <div className={styles['card-head-left']}>
            <h4 className={styles['card-title']}>
              {tr('模型规格与能力', 'Model Specs & Capabilities')}
            </h4>
            {specProfiles.length > 0 && (
              <Tag size="small" tone="neutral">
                {tr(`${specProfiles.length} 组来源`, `${specProfiles.length} profile(s)`)}
              </Tag>
            )}
          </div>
          {modelId && !locked && (
            <Button
              size="small"
              icon={<PlusOutlined />}
              onClick={() => openAddField('official', publisherId)}
            >
              {tr('本地补录规格', 'Add Local Spec')}
            </Button>
          )}
        </div>

        {specProfiles.length > 1 && (
          <div className={styles['scope-pills']}>
            <button
              type="button"
              className={`${styles['scope-pill']} ${selectedScope === 'all' ? styles['scope-pill-active'] : ''}`}
              onClick={() => setSelectedScope('all')}
            >
              {tr(`全部 (${specProfiles.length})`, `All (${specProfiles.length})`)}
            </button>
            {specProfiles.map((p) => (
              <button
                key={p.scope}
                type="button"
                className={`${styles['scope-pill']} ${selectedScope === p.scope ? styles['scope-pill-active'] : ''}`}
                onClick={() => setSelectedScope(p.scope)}
              >
                {getProfileScopeLabel(p.scope, locale)}
              </button>
            ))}
          </div>
        )}

        {visibleSpecProfiles.length === 0 ? (
          <EmptyState
            title={tr('暂无规格与能力记录', 'No capability specs recorded yet')}
            description={tr(
              '缺失字段代表未知（不会视为不支持或 0）。可在「官方价格源」刷新规格入口，或点击右上角本地补录。',
              'Missing fields mean unknown (never treated as unsupported or 0). Refresh capability targets in Official Sources or add a local field.',
            )}
          />
        ) : (
          visibleSpecProfiles.map(renderSpecProfile)
        )}
      </div>

      {/* Dedicated Performance Card */}
      {perfProfiles.length > 0 && (
        <div className={styles['card']}>
          <div className={styles['card-head']}>
            <div className={styles['card-head-left']}>
              <h4 className={styles['card-title']}>
                {tr('性能指标', 'Performance Metrics')}
              </h4>
              <Tag size="small" tone="warn">
                {tr('官方峰值 / 相对倍率 / 第三方实测分开展示', 'Official Peak · Multiplier · Benchmark Separated')}
              </Tag>
            </div>
          </div>

          <div className={styles['perf-group-list']}>
            {PERFORMANCE_GROUP_ORDER.map((groupKey) => {
              const rows = groupedPerformance[groupKey];
              if (rows.length === 0) return null;
              return (
                <div key={groupKey} className={styles['perf-group']}>
                  <span className={styles['category-title']}>
                    {getPerformanceGroupLabel(groupKey, locale)}
                  </span>
                  <div className={styles['perf-cards']}>
                    {rows.map(({ profile, fieldKey, entry }) => {
                      const conditions = Object.entries(profile.conditions || {}).filter(
                        ([, v]) => v !== undefined && v !== null && String(v) !== '',
                      );
                      const providerLabel = profile.provider_id
                        ? localizeSourceName(profile.provider_id, profile.provider_id, locale)
                        : profile.scope;
                      return (
                        <div key={`${profile.scope}:${fieldKey}`} className={styles['perf-card']}>
                          <div className={styles['perf-card-head']}>
                            <span className={styles['perf-metric-label']}>
                              {getFieldLabel(fieldKey, locale)}
                            </span>
                            <Tag size="small" tone={getPerformanceGroupTone(groupKey)}>
                              {providerLabel}
                            </Tag>
                          </div>

                          <div className={styles['perf-metric-val']}>
                            {formatPerformanceValue(fieldKey, entry.value, locale)}
                          </div>

                          {conditions.length > 0 && (
                            <div className={styles['conditions-strip']}>
                              {conditions.map(([ck, cv]) => (
                                <span key={ck} className={styles['condition-chip']}>
                                  <span className={styles['condition-key']}>{ck}:</span>
                                  <span className={styles['condition-val']}>
                                    {typeof cv === 'object' ? JSON.stringify(cv) : String(cv)}
                                  </span>
                                </span>
                              ))}
                            </div>
                          )}

                          <div className={styles['perf-meta-line']}>
                            <span>{getProfileScopeLabel(profile.scope, locale)}</span>
                            {renderProvenance(profile, fieldKey, entry)}
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Local Field Edit Modal */}
      <Modal
        open={Boolean(editor)}
        title={
          editor?.isNew
            ? tr(`本地维护规格字段 · ${officialId}`, `Add Local Capability Field · ${officialId}`)
            : tr(`编辑本地规格 · ${editor?.fieldKey ?? ''}`, `Edit Local Field · ${editor?.fieldKey ?? ''}`)
        }
        okText={tr('保存为本地维护 (local)', 'Save as Local')}
        cancelText={tr('取消', 'Cancel')}
        confirmLoading={savingEdit}
        onOk={() => void handleSaveLocalEdit()}
        onCancel={() => setEditor(null)}
        destroyOnClose
      >
        {editor && (
          <div className={styles['edit-form']}>
            <Notice
              tone="info"
              title={tr('本地覆盖保护说明', 'Local Override Protection')}
              detail={tr(
                '保存后该字段的 origin 将设为 local，并保留出处链接。后续自动刷新该厂商时将保留此项，不会被自动覆盖。',
                'Saved with origin: local while retaining its source URL. Future automatic refreshes will preserve this field.',
              )}
            />

            <div className={styles['edit-row-2']}>
              <div className={styles['edit-field']}>
                <label className={styles['edit-label']}>{tr('分组 (scope)', 'Profile Scope')}</label>
                <Input
                  value={editor.scope}
                  disabled={!editor.isNew}
                  onChange={(e) => setEditor({ ...editor, scope: e.target.value })}
                  placeholder="official / service:... / performance:..."
                />
              </div>
              <div className={styles['edit-field']}>
                <label className={styles['edit-label']}>{tr('字段名 (key)', 'Field Key')}</label>
                <Input
                  value={editor.fieldKey}
                  disabled={!editor.isNew}
                  onChange={(e) => setEditor({ ...editor, fieldKey: e.target.value })}
                  placeholder="context_window / reasoning_effort"
                />
              </div>
            </div>

            <div className={styles['edit-row-2']}>
              <div className={styles['edit-field']}>
                <label className={styles['edit-label']}>{tr('值类型', 'Value Type')}</label>
                <Select
                  value={editor.valueType}
                  onChange={(val: 'string' | 'number' | 'boolean' | 'json') =>
                    setEditor({
                      ...editor,
                      valueType: val,
                      rawValue: val === 'boolean' ? 'true' : editor.rawValue,
                    })
                  }
                  options={[
                    { value: 'number', label: tr('数值 (Number)', 'Number') },
                    { value: 'boolean', label: tr('布尔 (true / false)', 'Boolean') },
                    { value: 'string', label: tr('文本 (String)', 'String') },
                    { value: 'json', label: tr('数组或对象 (JSON)', 'Array / Object (JSON)') },
                  ]}
                />
              </div>
              <div className={styles['edit-field']}>
                <label className={styles['edit-label']}>{tr('数据提供方 (provider_id)', 'Provider ID')}</label>
                <Input
                  value={editor.providerId}
                  disabled={!editor.isNew}
                  onChange={(e) => setEditor({ ...editor, providerId: e.target.value })}
                  placeholder={publisherId}
                />
              </div>
            </div>

            <div className={styles['edit-field']}>
              <label className={styles['edit-label']}>{tr('字段值 (value)', 'Field Value')}</label>
              {editor.valueType === 'boolean' ? (
                <Select
                  value={editor.rawValue === 'false' ? 'false' : 'true'}
                  onChange={(val) => setEditor({ ...editor, rawValue: val })}
                  options={[
                    { value: 'true', label: tr('true（支持）', 'true (Supported)') },
                    { value: 'false', label: tr('false（显式不支持）', 'false (Not supported)') },
                  ]}
                />
              ) : editor.valueType === 'json' ? (
                <Input.TextArea
                  rows={4}
                  style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}
                  value={editor.rawValue}
                  onChange={(e) => setEditor({ ...editor, rawValue: e.target.value })}
                  placeholder='["low", "medium", "high"]'
                />
              ) : (
                <Input
                  value={editor.rawValue}
                  onChange={(e) => setEditor({ ...editor, rawValue: e.target.value })}
                  placeholder={editor.valueType === 'number' ? '1000000' : '...'}
                />
              )}
            </div>

            <div className={styles['edit-field']}>
              <label className={styles['edit-label']}>
                {tr('出处链接 (url，建议保留官方文档出处)', 'Source URL (keep official reference)')}
              </label>
              <Input
                value={editor.url}
                onChange={(e) => setEditor({ ...editor, url: e.target.value })}
                placeholder="https://..."
              />
            </div>
          </div>
        )}
      </Modal>

      {/* Evidence Snapshot Modal */}
      <Modal
        open={Boolean(evidenceId)}
        width={820}
        title={tr('字段原文证据快照', 'Field Evidence Snapshot')}
        footer={<Button onClick={() => setEvidenceId(null)}>{tr('关闭', 'Close')}</Button>}
        onCancel={() => setEvidenceId(null)}
      >
        {loadingEvidence ? (
          <div style={{ padding: '44px 0', textAlign: 'center' }}>
            <Spin tip={tr('正在读取证据原文...', 'Loading evidence content...')} />
          </div>
        ) : (
          <MarkdownContentViewer
            content={evidenceDetail?.text}
            contentType={evidenceDetail?.content_type}
            defaultMode="rendered"
            maxHeight={480}
            meta={evidenceDetail?.url}
          />
        )}
      </Modal>
    </div>
  );
};
