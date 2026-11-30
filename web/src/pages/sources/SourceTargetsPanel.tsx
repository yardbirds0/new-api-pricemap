import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Checkbox, Input, Modal, Popconfirm, Select, Spin, Switch, Tooltip } from 'antd';
import {
  DeleteOutlined,
  DownOutlined,
  EditOutlined,
  ExternalLinkOutlined,
  FileTextOutlined,
  KeyOutlined,
  PlusOutlined,
  StopOutlined,
  SyncOutlined,
  UpOutlined,
} from '../../components/icons';
import { CopyButton, EmptyState, MarkdownContentViewer, StatusLabel, Tag } from '../../components/common';
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { useI18n } from '../../i18n';
import { api, ApiClientError } from '../../services/api';
import type {
  EvidenceDetail,
  EvidenceSummary,
  SourceData,
  SourceTargetConfig,
  SourceTargetItem,
  SourceTargetRole,
} from '../../types/api';
import { formatShortTime } from '../../utils/format';
import {
  buildSourceDataWithExplicitTargetRemove,
  buildSourceDataWithExplicitTargetUpsert,
  buildSourceDataWithLegacyUrlEdit,
  CAPABILITY_PARSER_TYPES,
  describeTargetLatestStatus,
  getAuthTypeLabel,
  getTargetRoleLabel,
  getTargetRoleTone,
  hasTargetAuth,
  isLegacyRole,
  isTargetEnabled,
  SOURCE_TARGET_AUTH_TYPES,
  SOURCE_TARGET_ROLES,
  stripDerivedTargetFields,
  validateTargetDraft,
} from '../../utils/sourceTargets';
import styles from './SourceTargetsPanel.module.css';

export interface RunningTargetJob {
  sourceId: string;
  targetId: string;
  jobId: string;
  status: string;
  fetchedCount: number;
  failedCount: number;
}

interface SourceTargetsPanelProps {
  sourceId: string;
  sourceDisplayName: string;
  runningTargets: Record<string, RunningTargetJob>;
  refreshingWholeSource: boolean;
  onRefreshTarget: (sourceId: string, target: SourceTargetItem) => Promise<void>;
  onCancelTargetJob: (jobId: string) => Promise<void>;
  onRefreshWholeSource: () => Promise<void>;
}

interface TargetEditorState {
  mode: 'create' | 'edit' | 'edit_legacy';
  originalId?: string;
  originalUrl?: string;
  originalAuthType?: string;
  preservedBase?: SourceTargetConfig;
  id: string;
  label: string;
  role: SourceTargetRole;
  enabled: boolean;
  url: string;
  authType: string;
  parserType: string;
  itemsPath: string;
  idField: string;
  fieldsJson: string;
  advancedParserJson: string;
  conditionsJson: string;
  profile: string;
  providerId: string;
  adoptLegacyUrls: boolean;
  showAdvanced: boolean;
}

function defaultEditorState(): TargetEditorState {
  return {
    mode: 'create',
    id: '',
    label: '',
    role: 'capabilities',
    enabled: true,
    url: '',
    authType: '',
    parserType: 'json',
    itemsPath: 'data',
    idField: 'id',
    fieldsJson: JSON.stringify(
      {
        context_window: 'context_length',
        max_output_tokens: 'max_output_tokens',
      },
      null,
      2,
    ),
    advancedParserJson: '',
    conditionsJson: '',
    profile: '',
    providerId: '',
    adoptLegacyUrls: true,
    showAdvanced: false,
  };
}

function editorStateFromTarget(item: SourceTargetItem): TargetEditorState {
  if (item.legacy) {
    return {
      ...defaultEditorState(),
      mode: 'edit_legacy',
      originalId: item.id,
      originalUrl: item.url,
      id: item.id,
      label: item.label || '',
      role: item.role,
      enabled: isTargetEnabled(item),
      url: item.url || '',
    };
  }
  const base = stripDerivedTargetFields(item);
  const parser = base.parser ?? {};
  const parserType = typeof parser.type === 'string' ? parser.type : '';
  const isSimpleParser = parserType === 'json' || parserType === 'table';
  const hasExtraParserKeys = Object.keys(parser).some(
    (k) => !['type', 'items_path', 'id_field', 'fields'].includes(k),
  );
  return {
    mode: 'edit',
    originalId: base.id,
    originalUrl: base.url,
    originalAuthType: base.auth?.type || '',
    preservedBase: base,
    id: base.id,
    label: base.label || '',
    role: base.role,
    enabled: isTargetEnabled(base),
    url: base.url || '',
    authType: base.auth?.type || '',
    parserType,
    itemsPath: typeof parser.items_path === 'string' ? parser.items_path : '',
    idField: typeof parser.id_field === 'string' ? parser.id_field : '',
    fieldsJson:
      parser.fields && typeof parser.fields === 'object'
        ? JSON.stringify(parser.fields, null, 2)
        : '',
    advancedParserJson:
      Object.keys(parser).length > 0 ? JSON.stringify(parser, null, 2) : '',
    conditionsJson:
      base.conditions && Object.keys(base.conditions).length > 0
        ? JSON.stringify(base.conditions, null, 2)
        : '',
    profile: base.profile || '',
    providerId: base.provider_id || '',
    adoptLegacyUrls: false,
    showAdvanced: !isSimpleParser && Object.keys(parser).length > 0 ? true : hasExtraParserKeys,
  };
}

export const SourceTargetsPanel: React.FC<SourceTargetsPanelProps> = ({
  sourceId,
  sourceDisplayName,
  runningTargets,
  refreshingWholeSource,
  onRefreshTarget,
  onCancelTargetJob,
  onRefreshWholeSource,
}) => {
  const { locale, tr } = useI18n();
  const toast = useToast();
  const queryClient = useQueryClient();

  const targetsQuery = useQuery({
    queryKey: ['source-targets', sourceId],
    queryFn: () => api.getSourceTargets(sourceId),
    enabled: Boolean(sourceId),
  });

  const [expandedErrors, setExpandedErrors] = React.useState<Record<string, boolean>>({});
  const [showAdvancedTargets, setShowAdvancedTargets] = React.useState(false);
  const [showExtraReleaseUrls, setShowExtraReleaseUrls] = React.useState(false);
  const [togglingId, setTogglingId] = React.useState<string | null>(null);
  const [deletingId, setDeletingId] = React.useState<string | null>(null);

  // Credential modal state
  const [credTarget, setCredTarget] = React.useState<SourceTargetItem | null>(null);
  const [credInput, setCredInput] = React.useState('');
  const [savingCred, setSavingCred] = React.useState(false);

  // Add / Edit target modal state
  const [editor, setEditor] = React.useState<TargetEditorState | null>(null);
  const [savingEditor, setSavingEditor] = React.useState(false);
  const [conflictNotice, setConflictNotice] = React.useState<string | null>(null);

  // Evidence preview modal state
  const [evidenceModal, setEvidenceModal] = React.useState<{
    title: string;
    items: EvidenceSummary[];
    activeIdx: number;
  } | null>(null);
  const [evidenceCache, setEvidenceCache] = React.useState<Record<string, EvidenceDetail>>({});
  const [loadingEvId, setLoadingEvId] = React.useState<string | null>(null);

  const items = targetsQuery.data?.items ?? [];
  const sourceEnabled = targetsQuery.data?.enabled ?? true;

  const { pricingTargets, releaseTargets, advancedTargets } = React.useMemo(() => {
    const pricing: SourceTargetItem[] = [];
    const release: SourceTargetItem[] = [];
    const advanced: SourceTargetItem[] = [];
    for (const item of items) {
      if (item.role === 'pricing') {
        pricing.push(item);
      } else if (item.role === 'release_dates') {
        release.push(item);
      } else {
        const hasUrl = Boolean((item.url || '').trim());
        if (hasUrl) {
          advanced.push(item);
        }
      }
    }
    return { pricingTargets: pricing, releaseTargets: release, advancedTargets: advanced };
  }, [items]);

  const getFriendlyTargetTitle = React.useCallback(
    (target: SourceTargetItem, idx: number, totalInRole: number): string => {
      if (target.label && target.label.trim()) return target.label.trim();
      if (target.legacy || target.id.startsWith('legacy-')) {
        if (target.role === 'pricing') {
          return totalInRole > 1
            ? tr(`官方价格页 #${idx + 1}`, `Official Pricing #${idx + 1}`)
            : tr('官方价格页', 'Official Pricing Page');
        }
        if (target.role === 'release_dates') {
          return totalInRole > 1
            ? tr(`发布日期页 #${idx + 1}`, `Release Notes #${idx + 1}`)
            : tr('发布日期页', 'Release Notes Page');
        }
      }
      if (target.id === 'model-specs') return tr('官方规格文档', 'Official Model Specs');
      if (target.id === 'models-api') return tr('官方 Models API', 'Official Models API');
      return target.id;
    },
    [tr],
  );

  const activeEvidenceId = evidenceModal
    ? evidenceModal.items[evidenceModal.activeIdx]?.id ?? null
    : null;

  React.useEffect(() => {
    if (!activeEvidenceId || evidenceCache[activeEvidenceId]) return;
    let cancelled = false;
    setLoadingEvId(activeEvidenceId);
    api
      .getEvidence(activeEvidenceId)
      .then((detail) => {
        if (!cancelled) {
          setEvidenceCache((prev) => ({ ...prev, [activeEvidenceId]: detail }));
        }
      })
      .catch((err) => {
        if (!cancelled) {
          toast.error(tr('读取抓拍原文失败', 'Failed to load evidence snapshot'), { error: err });
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoadingEvId((cur) => (cur === activeEvidenceId ? null : cur));
        }
      });
    return () => {
      cancelled = true;
    };
  }, [activeEvidenceId, evidenceCache, toast, tr]);

  const invalidateAll = React.useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['source-targets', sourceId] }),
      queryClient.invalidateQueries({ queryKey: ['sources'] }),
    ]);
  }, [queryClient, sourceId]);

  const handleSaveCredential = async () => {
    if (!credTarget) return;
    const key = credInput.trim();
    if (key.length < 4) {
      toast.warning(tr('请输入有效的 API Key（至少 4 个字符）', 'Please enter a valid API Key (at least 4 characters)'));
      return;
    }
    setSavingCred(true);
    try {
      await api.saveSourceTargetCredential(sourceId, credTarget.id, key);
      setCredInput('');
      setCredTarget(null);
      toast.success(
        tr('API Key 已加密保存', 'API Key saved securely'),
        {
          detail: tr(
            '凭据仅保存在本地加密库，不会出现在配置或日志中。',
            'Credentials are stored encrypted locally and never exposed in configs or logs.',
          ),
        },
      );
      await queryClient.invalidateQueries({ queryKey: ['source-targets', sourceId] });
    } catch (err) {
      toast.error(tr('保存 API Key 失败', 'Failed to save API Key'), { error: err });
    } finally {
      setSavingCred(false);
    }
  };

  const handleToggleTargetEnabled = async (target: SourceTargetItem, nextEnabled: boolean) => {
    if (target.legacy) return;
    setTogglingId(target.id);
    try {
      const freshSource = await api.getResource<SourceData>('sources', sourceId);
      const rawTargets = Array.isArray(freshSource.data.targets)
        ? freshSource.data.targets.map(stripDerivedTargetFields)
        : [];
      const existing = rawTargets.find((t) => t.id === target.id);
      if (!existing) {
        toast.warning(tr('未找到该采集入口，已刷新列表', 'Target not found; refreshed list'));
        await invalidateAll();
        return;
      }
      const nextData = buildSourceDataWithExplicitTargetUpsert(
        freshSource.data,
        { ...existing, enabled: nextEnabled },
        { editingOriginalId: target.id },
      );
      await api.updateResource<SourceData>('sources', sourceId, nextData, freshSource.version);
      toast.success(
        nextEnabled
          ? tr(`已启用入口「${target.label || target.id}」`, `Enabled "${target.label || target.id}"`)
          : tr(`已停用入口「${target.label || target.id}」`, `Disabled "${target.label || target.id}"`),
      );
      await invalidateAll();
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 409) {
        toast.warning(tr('来源版本已变化 (409)，已重新读取最新配置', 'Source version changed (409); reloaded latest config'));
        await invalidateAll();
      } else {
        toast.error(tr('更新入口状态失败', 'Failed to update target status'), { error: err });
      }
    } finally {
      setTogglingId(null);
    }
  };

  const handleDeleteTarget = async (target: SourceTargetItem) => {
    if (target.legacy) return;
    setDeletingId(target.id);
    try {
      const freshSource = await api.getResource<SourceData>('sources', sourceId);
      const nextData = buildSourceDataWithExplicitTargetRemove(freshSource.data, target.id);
      await api.updateResource<SourceData>('sources', sourceId, nextData, freshSource.version);
      toast.success(tr(`已移除入口「${target.label || target.id}」`, `Removed "${target.label || target.id}"`));
      await invalidateAll();
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 409) {
        toast.warning(tr('来源版本已变化 (409)，已重新读取最新配置', 'Source version changed (409); reloaded latest config'));
        await invalidateAll();
      } else {
        toast.error(tr('移除采集入口失败', 'Failed to remove target'), { error: err });
      }
    } finally {
      setDeletingId(null);
    }
  };

  const handleSaveEditor = async () => {
    if (!editor) return;
    setConflictNotice(null);

    setSavingEditor(true);
    try {
      const freshSource = await api.getResource<SourceData>('sources', sourceId);

      if (editor.mode === 'edit_legacy') {
        const legacyRole = editor.role === 'release_dates' ? 'release_dates' : 'pricing';
        const trimmedUrl = editor.url.trim();
        if (trimmedUrl && !/^https?:\/\//i.test(trimmedUrl)) {
          toast.warning(tr('URL 必须以 http:// 或 https:// 开头', 'URL must start with http:// or https://'));
          setSavingEditor(false);
          return;
        }
        const nextData = buildSourceDataWithLegacyUrlEdit(
          freshSource.data,
          legacyRole,
          editor.originalUrl || '',
          trimmedUrl,
        );
        await api.updateResource<SourceData>('sources', sourceId, nextData, freshSource.version);
        toast.success(tr('采集路径已保存', 'Source URL saved'));
        setEditor(null);
        await invalidateAll();
        return;
      }

      // Build explicit target preserving advanced preset properties
      const base: SourceTargetConfig = editor.preservedBase
        ? stripDerivedTargetFields(editor.preservedBase)
        : { id: editor.id.trim(), role: editor.role, url: editor.url.trim() };

      base.id = editor.id.trim();
      base.role = editor.role;
      base.enabled = editor.enabled;
      base.url = editor.url.trim();
      if (editor.label.trim()) {
        base.label = editor.label.trim();
      } else {
        delete base.label;
      }

      if (editor.authType && !isLegacyRole(editor.role)) {
        base.auth = { type: editor.authType };
      } else {
        delete base.auth;
      }

      if (editor.profile.trim()) {
        base.profile = editor.profile.trim();
      } else {
        delete base.profile;
      }

      if (editor.providerId.trim()) {
        base.provider_id = editor.providerId.trim();
      } else {
        delete base.provider_id;
      }

      if (editor.conditionsJson.trim()) {
        try {
          const parsedCond = JSON.parse(editor.conditionsJson);
          if (!parsedCond || typeof parsedCond !== 'object' || Array.isArray(parsedCond)) {
            toast.warning(tr('conditions 必须为 JSON 对象', 'conditions must be a JSON object'));
            setSavingEditor(false);
            return;
          }
          base.conditions = parsedCond;
        } catch {
          toast.warning(tr('conditions 不是有效的 JSON 格式', 'conditions is not valid JSON'));
          setSavingEditor(false);
          return;
        }
      } else if (editor.mode === 'create' || editor.showAdvanced) {
        delete base.conditions;
      }

      // Build parser object
      if (editor.showAdvanced && editor.advancedParserJson.trim()) {
        try {
          const parsedParser = JSON.parse(editor.advancedParserJson);
          if (!parsedParser || typeof parsedParser !== 'object' || Array.isArray(parsedParser)) {
            toast.warning(tr('parser 必须为 JSON 对象', 'parser must be a JSON object'));
            setSavingEditor(false);
            return;
          }
          base.parser = parsedParser;
        } catch {
          toast.warning(tr('parser 高级配置不是有效的 JSON', 'Advanced parser JSON is invalid'));
          setSavingEditor(false);
          return;
        }
      } else if (isLegacyRole(editor.role)) {
        if (editor.role === 'pricing' && editor.parserType === 'json_models') {
          base.parser = { ...(base.parser ?? {}), type: 'json_models' };
        } else if (!editor.parserType) {
          delete base.parser;
        }
      } else if (editor.url.trim() === '') {
        // Empty URL placeholder may have empty parser
        if (!base.parser) base.parser = {};
      } else {
        const nextParser: Record<string, any> = {
          ...(base.parser ?? {}),
          type: editor.parserType || 'json',
        };
        if (editor.parserType === 'json' || editor.parserType === 'table') {
          if (editor.parserType === 'json') {
            if (editor.itemsPath.trim()) nextParser.items_path = editor.itemsPath.trim();
            else delete nextParser.items_path;
          }
          if (editor.idField.trim()) nextParser.id_field = editor.idField.trim();
          else delete nextParser.id_field;

          if (editor.fieldsJson.trim()) {
            try {
              const parsedFields = JSON.parse(editor.fieldsJson);
              if (!parsedFields || typeof parsedFields !== 'object' || Array.isArray(parsedFields)) {
                toast.warning(tr('fields 必须为 JSON 键值对象', 'fields must be a JSON key-value object'));
                setSavingEditor(false);
                return;
              }
              nextParser.fields = parsedFields;
            } catch {
              toast.warning(tr('fields 字段映射不是有效的 JSON', 'fields mapping is not valid JSON'));
              setSavingEditor(false);
              return;
            }
          } else {
            delete nextParser.fields;
          }
        }
        base.parser = nextParser;
      }

      const existingExplicitIds = Array.isArray(freshSource.data.targets)
        ? freshSource.data.targets.map((t) => t.id)
        : [];
      const validationErr = validateTargetDraft(base, {
        existingIds: existingExplicitIds,
        editingOriginalId: editor.mode === 'edit' ? editor.originalId : null,
        locale,
      });
      if (validationErr) {
        toast.warning(validationErr);
        setSavingEditor(false);
        return;
      }

      const nextData = buildSourceDataWithExplicitTargetUpsert(freshSource.data, base, {
        editingOriginalId: editor.mode === 'edit' ? editor.originalId : null,
        adoptLegacyUrlsForRole: editor.mode === 'create' && editor.adoptLegacyUrls,
      });

      await api.updateResource<SourceData>('sources', sourceId, nextData, freshSource.version);

      const authOrUrlChanged =
        editor.mode === 'edit' &&
        hasTargetAuth(base) &&
        (base.url !== (editor.originalUrl || '') || (base.auth?.type || '') !== (editor.originalAuthType || ''));

      toast.success(
        editor.mode === 'create'
          ? tr('已添加采集入口', 'Collection target added')
          : tr('采集入口已保存', 'Collection target saved'),
        authOrUrlChanged
          ? {
              detail: tr(
                '您修改了带鉴权入口的 URL 或鉴权方式，请重新保存该入口的 API Key。',
                'URL or auth type changed on an authenticated target — please re-save its API Key.',
              ),
            }
          : undefined,
      );
      setEditor(null);
      await invalidateAll();
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 409) {
        setConflictNotice(
          tr(
            '来源配置版本已变更 (409 Conflict)。已为您重新拉取最新配置，请确认后再次保存。',
            'Source version changed (409 Conflict). Reloaded latest configuration — review and save again.',
          ),
        );
        await invalidateAll();
      } else {
        toast.error(tr('保存采集入口失败', 'Failed to save collection target'), { error: err });
      }
    } finally {
      setSavingEditor(false);
    }
  };

  const hasLegacyForEditorRole = React.useMemo(() => {
    if (!editor || editor.mode !== 'create' || !isLegacyRole(editor.role)) return false;
    return items.some((t) => t.legacy && t.role === editor.role);
  }, [editor, items]);

  const unconfiguredAuthCount = items.filter(
    (t) => isTargetEnabled(t) && Boolean(t.url) && hasTargetAuth(t) && !t.credential_configured,
  ).length;

  return (
    <div className={styles['panel']}>
      <div className={styles['panel-header']}>
        <div className={styles['panel-title-wrap']}>
          <h4 className={styles['panel-title']}>
            {tr('采集入口配置', 'Collection Targets')}
          </h4>
          <Tag size="small" tone="neutral">
            {tr(`${items.length} 条入口`, `${items.length} targets`)}
          </Tag>
          {!sourceEnabled && (
            <Tag size="small" tone="danger">
              {tr('来源已停用', 'Source Disabled')}
            </Tag>
          )}
        </div>
        <div className={styles['panel-actions']}>
          <Button
            size="small"
            icon={<PlusOutlined />}
            onClick={() => {
              setConflictNotice(null);
              setEditor(defaultEditorState());
            }}
          >
            {tr('新增入口', 'Add Target')}
          </Button>
          <Tooltip
            title={
              unconfiguredAuthCount > 0
                ? tr(
                    `将刷新全部已启用且可请求的入口（${unconfiguredAuthCount} 条未配置 API Key 的鉴权入口将被自动跳过）`,
                    `Refreshes all enabled, reachable targets (${unconfiguredAuthCount} authenticated target(s) without saved keys will be skipped)`,
                  )
                : tr('按顺序刷新该厂商下全部已启用且已配置 URL 的入口', 'Refresh all enabled targets with configured URLs')
            }
          >
            <Button
              size="small"
              type="primary"
              icon={<SyncOutlined spin={refreshingWholeSource} />}
              loading={refreshingWholeSource}
              disabled={!sourceEnabled}
              onClick={() => void onRefreshWholeSource()}
            >
              {tr('整厂刷新', 'Refresh All')}
            </Button>
          </Tooltip>
        </div>
      </div>

      {targetsQuery.isError && (
        <LoadFailure
          title={tr('读取采集入口失败', 'Failed to load collection targets')}
          error={targetsQuery.error}
          onRetry={() => void targetsQuery.refetch()}
        />
      )}

      {targetsQuery.isLoading ? (
        <div style={{ padding: '28px 0', textAlign: 'center' }}>
          <Spin tip={tr('正在读取厂商采集入口...', 'Loading collection targets...')} />
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          title={tr('暂未配置采集入口', 'No collection targets configured')}
          description={tr(
            '点击右上角「新增入口」可为该厂商配置价格、发布日期、模型规格或性能数据来源。',
            'Click "Add Target" to configure pricing, release dates, specs, or performance endpoints.',
          )}
        />
      ) : (
        <div className={styles['target-list']}>
          {(() => {
            const renderTargetCard = (target: SourceTargetItem, idx: number, totalInRole: number) => {
              const enabled = isTargetEnabled(target);
              const hasUrl = Boolean((target.url || '').trim());
              const needsAuth = hasTargetAuth(target);
              const credReady = !needsAuth || Boolean(target.credential_configured);
              const runKey = `${sourceId}:${target.id}`;
              const runningJob = runningTargets[runKey];
              const isRunning = Boolean(runningJob);
              const statusInfo = describeTargetLatestStatus(target.latest, locale);
              const errorList = target.latest?.errors ?? [];
              const evidenceList = target.latest?.evidence ?? [];
              const isErrorsOpen = Boolean(expandedErrors[target.id]);
              const displayTitle = getFriendlyTargetTitle(target, idx, totalInRole);
              const showTechnicalId = !target.legacy && !target.id.startsWith('legacy-') && displayTitle !== target.id;

              let refreshDisabledReason = '';
              if (!sourceEnabled) {
                refreshDisabledReason = tr('该厂商来源当前已停用', 'This source is disabled');
              } else if (!enabled) {
                refreshDisabledReason = tr('该采集入口已停用', 'This target is disabled');
              } else if (!hasUrl) {
                refreshDisabledReason = tr('URL 未配置，无法刷新', 'URL not configured');
              } else if (needsAuth && !credReady) {
                refreshDisabledReason = tr('请先保存该入口的 API Key', 'Save an API Key before refreshing');
              }

              return (
                <div
                  key={target.id}
                  className={`${styles['target-card']} ${!enabled ? styles['target-card-disabled'] : ''}`}
                >
                  <div className={styles['target-head']}>
                    <div className={styles['target-meta']}>
                      <Tag size="small" tone={getTargetRoleTone(target.role)}>
                        {getTargetRoleLabel(target.role, locale)}
                      </Tag>
                      <span className={styles['target-label']}>{displayTitle}</span>
                      {showTechnicalId && (
                        <span className={styles['target-id']}>{target.id}</span>
                      )}
                      {target.parser?.type && (
                        <Tag size="small" tone="neutral">
                          {target.parser.type}
                        </Tag>
                      )}
                      {!enabled && (
                        <Tag size="small" tone="neutral">
                          {tr('已停用', 'Disabled')}
                        </Tag>
                      )}
                    </div>

                    <div className={styles['target-actions']}>
                      {!target.legacy && (
                        <Tooltip title={enabled ? tr('停用此入口', 'Disable target') : tr('启用此入口', 'Enable target')}>
                          <Switch
                            size="small"
                            checked={enabled}
                            loading={togglingId === target.id}
                            onChange={(checked) => void handleToggleTargetEnabled(target, checked)}
                          />
                        </Tooltip>
                      )}

                      {isRunning ? (
                        <Button
                          size="small"
                          danger
                          icon={<StopOutlined />}
                          onClick={() => void onCancelTargetJob(runningJob.jobId)}
                        >
                          {tr('取消', 'Cancel')}
                        </Button>
                      ) : (
                        <Tooltip title={refreshDisabledReason || tr('仅刷新此条采集入口', 'Refresh this target only')}>
                          <Button
                            size="small"
                            type="primary"
                            ghost
                            icon={<SyncOutlined />}
                            disabled={Boolean(refreshDisabledReason)}
                            onClick={() => void onRefreshTarget(sourceId, target)}
                          >
                            {tr('刷新', 'Refresh')}
                          </Button>
                        </Tooltip>
                      )}

                      <Button
                        size="small"
                        icon={<EditOutlined />}
                        onClick={() => {
                          setConflictNotice(null);
                          setEditor(editorStateFromTarget(target));
                        }}
                      >
                        {tr('编辑', 'Edit')}
                      </Button>

                      {!target.legacy && (
                        <Popconfirm
                          title={tr('移除此采集入口？', 'Remove this target?')}
                          description={tr(
                            '仅移除本地采集配置，不会删除已入库的模型规格数据。',
                            'Removes only this collection entry; already ingested model specs are kept.',
                          )}
                          okText={tr('移除', 'Remove')}
                          cancelText={tr('取消', 'Cancel')}
                          okButtonProps={{ danger: true }}
                          onConfirm={() => void handleDeleteTarget(target)}
                        >
                          <Button
                            size="small"
                            danger
                            type="text"
                            icon={<DeleteOutlined />}
                            loading={deletingId === target.id}
                          />
                        </Popconfirm>
                      )}
                    </div>
                  </div>

                  {/* URL Row */}
                  <div className={styles['target-url-row']}>
                    {hasUrl ? (
                      <>
                        <code className={styles['target-url-code']} title={target.url}>
                          {target.url}
                        </code>
                        <CopyButton text={target.url} label={tr('复制 URL', 'Copy URL')} />
                        <Tooltip title={tr('在新标签页打开', 'Open in new tab')}>
                          <Button
                            size="small"
                            type="text"
                            icon={<ExternalLinkOutlined />}
                            href={target.url}
                            target="_blank"
                            rel="noopener noreferrer"
                          />
                        </Tooltip>
                      </>
                    ) : (
                      <span className={styles['target-url-empty']}>
                        {tr('未配置 URL（点击「编辑」填写地址）', 'URL not configured (click Edit to add an endpoint)')}
                      </span>
                    )}
                  </div>

                  {/* Auth / Credential Row */}
                  {needsAuth && (
                    <div
                      className={`${styles['target-auth-row']} ${!credReady ? styles['target-auth-warn'] : ''}`}
                    >
                      <div className={styles['target-auth-left']}>
                        <KeyOutlined />
                        <Tag size="small" tone="neutral">
                          {getAuthTypeLabel(target.auth?.type)}
                        </Tag>
                        {credReady ? (
                          <StatusLabel tone="success">
                            {tr('已保存 API Key', 'API Key configured')}
                          </StatusLabel>
                        ) : (
                          <StatusLabel tone="warn">
                            {tr('未填 API Key（可选，整厂同步将跳过）', 'API Key optional (skipped during full sync)')}
                          </StatusLabel>
                        )}
                      </div>
                      <Tooltip
                        title={
                          !hasUrl || !enabled || !sourceEnabled
                            ? tr('请先启用该入口并保存有效 HTTPS URL 后再保存 API Key', 'Enable this target and save a valid HTTPS URL before saving an API Key')
                            : tr('加密保存该入口专用的 API Key（更改 URL 或鉴权方式后需重新保存）', 'Store an encrypted API Key for this target (re-save if URL or auth type changes)')
                        }
                      >
                        <Button
                          size="small"
                          type={credReady ? 'default' : 'primary'}
                          icon={<KeyOutlined />}
                          disabled={!hasUrl || !enabled || !sourceEnabled}
                          onClick={() => {
                            setCredInput('');
                            setCredTarget(target);
                          }}
                        >
                          {credReady ? tr('更新 Key', 'Update Key') : tr('保存 API Key', 'Save API Key')}
                        </Button>
                      </Tooltip>
                    </div>
                  )}

                  {/* Latest Status & Metrics Footer */}
                  <div className={styles['target-footer']}>
                    <div className={styles['target-status-group']}>
                      {isRunning ? (
                        <>
                          <SyncOutlined spin style={{ color: 'var(--brand)' }} />
                          <span>
                            {runningJob.status === 'queued'
                              ? tr('任务排队中...', 'Queued...')
                              : tr('正在刷新抓取...', 'Refreshing...')}
                          </span>
                          {runningJob.fetchedCount > 0 && (
                            <span className={styles['target-metrics']}>
                              {tr(`已抓取 ${runningJob.fetchedCount} 页`, `${runningJob.fetchedCount} fetched`)}
                            </span>
                          )}
                        </>
                      ) : (
                        <>
                          <StatusLabel tone={statusInfo.tone}>{statusInfo.label}</StatusLabel>
                          {statusInfo.metricText && (
                            <span className={styles['target-metrics']}>{statusInfo.metricText}</span>
                          )}
                          {target.latest?.checked_at && (
                            <span className={styles['target-time']}>
                              {formatShortTime(target.latest.checked_at)}
                            </span>
                          )}
                        </>
                      )}
                    </div>

                    <div className={styles['target-actions']}>
                      {evidenceList.length > 0 && (
                        <Button
                          size="small"
                          type="link"
                          style={{ paddingInline: 4 }}
                          icon={<FileTextOutlined />}
                          onClick={() =>
                            setEvidenceModal({
                              title: `${sourceDisplayName} · ${displayTitle}`,
                              items: evidenceList,
                              activeIdx: 0,
                            })
                          }
                        >
                          {tr(`原文快照 (${evidenceList.length})`, `Evidence (${evidenceList.length})`)}
                        </Button>
                      )}
                      {errorList.length > 0 && (
                        <Button
                          size="small"
                          type="link"
                          danger
                          style={{ paddingInline: 4 }}
                          onClick={() =>
                            setExpandedErrors((prev) => ({
                              ...prev,
                              [target.id]: !prev[target.id],
                            }))
                          }
                        >
                          {isErrorsOpen
                            ? tr('收起错误', 'Hide Errors')
                            : tr(`查看错误 (${errorList.length})`, `Errors (${errorList.length})`)}
                          {isErrorsOpen ? <UpOutlined style={{ marginLeft: 4 }} /> : <DownOutlined style={{ marginLeft: 4 }} />}
                        </Button>
                      )}
                    </div>
                  </div>

                  {isErrorsOpen && errorList.length > 0 && (
                    <div className={styles['target-errors-box']}>
                      {errorList.map((errMsg, eIdx) => (
                        <div key={eIdx}>• {errMsg}</div>
                      ))}
                    </div>
                  )}
                </div>
              );
            };

            const primaryRelease = releaseTargets[0];
            const extraReleases = releaseTargets.slice(1);

            return (
              <>
                {/* 1. Core Pricing Targets (Always on top) */}
                {pricingTargets.map((t, i) => renderTargetCard(t, i, pricingTargets.length))}

                {/* 2. Release Date Targets (Primary shown; extra URLs folded cleanly) */}
                {primaryRelease && renderTargetCard(primaryRelease, 0, releaseTargets.length)}
                {extraReleases.length > 0 && (
                  <div
                    style={{
                      border: '1px dashed var(--border)',
                      borderRadius: 8,
                      padding: '8px 12px',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 10,
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <span style={{ fontSize: 12, color: 'var(--muted)' }}>
                        {tr(
                          `另有 ${extraReleases.length} 条单模型发布日期补充页面`,
                          `${extraReleases.length} additional model release-date page(s)`,
                        )}
                      </span>
                      <Button
                        size="small"
                        type="link"
                        onClick={() => setShowExtraReleaseUrls((v) => !v)}
                      >
                        {showExtraReleaseUrls ? tr('收起', 'Collapse') : tr('展开查看', 'Expand')}
                        {showExtraReleaseUrls ? <UpOutlined style={{ marginLeft: 4 }} /> : <DownOutlined style={{ marginLeft: 4 }} />}
                      </Button>
                    </div>
                    {showExtraReleaseUrls && (
                      <div className={styles['target-list']}>
                        {extraReleases.map((t, i) => renderTargetCard(t, i + 1, releaseTargets.length))}
                      </div>
                    )}
                  </div>
                )}

                {/* 3. Optional Extended Spec Targets (Collapsed by default) */}
                {advancedTargets.length > 0 && (
                  <div
                    style={{
                      border: '1px solid var(--border)',
                      borderRadius: 8,
                      padding: '10px 12px',
                      marginTop: 4,
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 10,
                      background: 'var(--surface-sunken)',
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                        <strong style={{ fontSize: 13 }}>
                          {tr(
                            `高级：扩展规格入口（${advancedTargets.length} 条，可选）`,
                            `Advanced: Optional Spec Targets (${advancedTargets.length})`,
                          )}
                        </strong>
                        <span style={{ fontSize: 12, color: 'var(--muted)' }}>
                          {tr(
                            '通用上下文与能力规格已默认由 OpenRouter 免 Key 补齐；全局性能跑分 Key 请在顶栏「扩展数据源」中统一配置。',
                            'General specs are auto-enriched free via OpenRouter; configure the global Artificial Analysis key in "Extensions".',
                          )}
                        </span>
                      </div>
                      <Button
                        size="small"
                        onClick={() => setShowAdvancedTargets((v) => !v)}
                      >
                        {showAdvancedTargets ? tr('收起', 'Hide') : tr('展开', 'Show')}
                        {showAdvancedTargets ? <UpOutlined style={{ marginLeft: 4 }} /> : <DownOutlined style={{ marginLeft: 4 }} />}
                      </Button>
                    </div>
                    {showAdvancedTargets && (
                      <div className={styles['target-list']}>
                        {advancedTargets.map((t, i) => renderTargetCard(t, i, advancedTargets.length))}
                      </div>
                    )}
                  </div>
                )}
              </>
            );
          })()}
        </div>
      )}

      {/* Credential Save Modal */}
      <Modal
        open={Boolean(credTarget)}
        title={
          credTarget
            ? tr(
                `保存入口凭据 · ${credTarget.label || credTarget.id}`,
                `Save API Key · ${credTarget.label || credTarget.id}`,
              )
            : ''
        }
        okText={tr('加密保存', 'Save Securely')}
        cancelText={tr('取消', 'Cancel')}
        confirmLoading={savingCred}
        onOk={() => void handleSaveCredential()}
        onCancel={() => {
          setCredInput('');
          setCredTarget(null);
        }}
        destroyOnClose
      >
        {credTarget && (
          <div className={styles['form-grid']} style={{ marginTop: 12 }}>
            <Notice
              tone="info"
              title={tr(
                `认证方式：${getAuthTypeLabel(credTarget.auth?.type)}`,
                `Auth Header: ${getAuthTypeLabel(credTarget.auth?.type)}`,
              )}
              detail={tr(
                'API Key 会经本地 AES-GCM 加密保存，绝不会写入采集配置、目录导出或任务日志。若后续修改该入口 URL 或认证方式，需要重新保存 Key。',
                'The API Key is encrypted locally via AES-GCM and never written to configs, exports, or job logs. Re-save if you later change the URL or auth type.',
              )}
            />
            <div className={styles['form-field']}>
              <label className={styles['form-label']}>{tr('目标地址', 'Target URL')}</label>
              <code className={styles['target-url-code']}>{credTarget.url}</code>
            </div>
            <div className={styles['form-field']}>
              <label className={styles['form-label']}>API Key</label>
              <Input.Password
                value={credInput}
                onChange={(e) => setCredInput(e.target.value)}
                placeholder={tr('粘贴厂商或评测平台 API Key', 'Paste vendor or benchmark API Key')}
                autoComplete="new-password"
                onPressEnter={() => void handleSaveCredential()}
              />
            </div>
          </div>
        )}
      </Modal>

      {/* Add / Edit Target Modal */}
      <Modal
        open={Boolean(editor)}
        width={680}
        title={
          editor?.mode === 'create'
            ? tr('新增采集入口', 'Add Collection Target')
            : editor?.mode === 'edit_legacy'
              ? tr('编辑内置采集路径', 'Edit Legacy Source URL')
              : tr(`编辑采集入口 · ${editor?.id ?? ''}`, `Edit Target · ${editor?.id ?? ''}`)
        }
        okText={tr('保存配置', 'Save')}
        cancelText={tr('取消', 'Cancel')}
        confirmLoading={savingEditor}
        onOk={() => void handleSaveEditor()}
        onCancel={() => {
          setConflictNotice(null);
          setEditor(null);
        }}
        destroyOnClose
      >
        {editor && (
          <div className={styles['form-grid']} style={{ marginTop: 12 }}>
            {conflictNotice && (
              <Notice
                tone="warning"
                title={tr('版本冲突提示', 'Version Conflict')}
                detail={conflictNotice}
              />
            )}

            {editor.mode === 'edit_legacy' ? (
              <>
                <Notice
                  tone="info"
                  title={tr('内置 / 旧入口说明', 'Legacy Entry Note')}
                  detail={tr(
                    '此入口来自来源的 pricing.urls / release_dates.urls 字段。直接修改将更新原字段；若需要为同一用途配置多条独立入口，请关闭后点击「新增入口」添加显式配置。',
                    'This entry comes from source.data.pricing.urls or release_dates.urls. Saving updates that field directly. To configure multiple entries for this role, add explicit targets instead.',
                  )}
                />
                <div className={styles['form-field']}>
                  <label className={styles['form-label']}>
                    {getTargetRoleLabel(editor.role, locale)} URL
                  </label>
                  <Input
                    value={editor.url}
                    onChange={(e) => setEditor({ ...editor, url: e.target.value })}
                    placeholder="https://..."
                  />
                </div>
              </>
            ) : (
              <>
                <div className={styles['form-row-2']}>
                  <div className={styles['form-field']}>
                    <label className={styles['form-label']}>
                      {tr('入口 ID（厂商内唯一）', 'Target ID (unique)')}
                    </label>
                    <Input
                      value={editor.id}
                      disabled={editor.mode === 'edit'}
                      onChange={(e) => setEditor({ ...editor, id: e.target.value })}
                      placeholder="model-specs / models-api / performance"
                    />
                    <span className={styles['form-hint']}>
                      {tr('允许字母、数字、. _ -，不能以 legacy- 开头', 'Letters, digits, . _ -, cannot start with legacy-')}
                    </span>
                  </div>

                  <div className={styles['form-field']}>
                    <label className={styles['form-label']}>
                      {tr('显示名称（可选）', 'Display Label (optional)')}
                    </label>
                    <Input
                      value={editor.label}
                      onChange={(e) => setEditor({ ...editor, label: e.target.value })}
                      placeholder={tr('例如：官方规格表 / Models API', 'e.g. Official Specs / Models API')}
                    />
                  </div>
                </div>

                <div className={styles['form-row-2']}>
                  <div className={styles['form-field']}>
                    <label className={styles['form-label']}>{tr('采集用途 (role)', 'Role')}</label>
                    <Select
                      value={editor.role}
                      onChange={(role: SourceTargetRole) =>
                        setEditor({
                          ...editor,
                          role,
                          authType: isLegacyRole(role) ? '' : editor.authType,
                          parserType: isLegacyRole(role)
                            ? ''
                            : editor.parserType || 'json',
                        })
                      }
                      options={SOURCE_TARGET_ROLES.map((r) => ({
                        value: r,
                        label: getTargetRoleLabel(r, locale),
                      }))}
                    />
                  </div>

                  <div className={styles['form-field']}>
                    <label className={styles['form-label']}>{tr('启用状态', 'Enabled')}</label>
                    <div style={{ display: 'flex', alignItems: 'center', height: 32, gap: 8 }}>
                      <Switch
                        checked={editor.enabled}
                        onChange={(checked) => setEditor({ ...editor, enabled: checked })}
                      />
                      <span className={styles['form-hint']}>
                        {editor.enabled
                          ? tr('启用（参与单条与整厂刷新）', 'Enabled for refresh')
                          : tr('停用（保留配置但不参与刷新）', 'Disabled (kept without refreshing)')}
                      </span>
                    </div>
                  </div>
                </div>

                {hasLegacyForEditorRole && (
                  <div className={styles['form-field']}>
                    <Notice
                      tone="warning"
                      title={tr('将接管该用途的现有内置入口', 'Takes over legacy URLs for this role')}
                      detail={tr(
                        '一旦存在该用途的显式入口，系统将由显式列表接管原字段。勾选下方选项可自动保留现有的默认地址。',
                        'Adding an explicit target for this role replaces the legacy URL list. Keep the option below checked to carry over existing URLs.',
                      )}
                    />
                    <Checkbox
                      checked={editor.adoptLegacyUrls}
                      onChange={(e) => setEditor({ ...editor, adoptLegacyUrls: e.target.checked })}
                    >
                      {tr('自动将现有的默认地址一并迁入显式入口列表', 'Carry over existing legacy URL(s) into explicit targets')}
                    </Checkbox>
                  </div>
                )}

                <div className={styles['form-field']}>
                  <label className={styles['form-label']}>
                    {tr('采集地址 (URL，留空表示暂未配置)', 'Collection URL (leave empty if unconfigured)')}
                  </label>
                  <Input
                    value={editor.url}
                    onChange={(e) => setEditor({ ...editor, url: e.target.value })}
                    placeholder="https://..."
                  />
                  <span className={styles['form-hint']}>
                    {tr(
                      'URL 不得包含 api_key / key / token 等凭据参数；带鉴权入口必须使用 HTTPS。',
                      'URL must never contain api_key/key/token parameters; authenticated targets require HTTPS.',
                    )}
                  </span>
                </div>

                {!isLegacyRole(editor.role) && (
                  <div className={styles['form-row-2']}>
                    <div className={styles['form-field']}>
                      <label className={styles['form-label']}>
                        {tr('鉴权方式 (auth.type)', 'Authentication (auth.type)')}
                      </label>
                      <Select
                        value={editor.authType}
                        onChange={(val) => setEditor({ ...editor, authType: val })}
                        options={[
                          { value: '', label: tr('公开无需鉴权', 'Public (No Auth)') },
                          ...SOURCE_TARGET_AUTH_TYPES.map((a) => ({
                            value: a,
                            label: getAuthTypeLabel(a),
                          })),
                        ]}
                      />
                    </div>

                    <div className={styles['form-field']}>
                      <label className={styles['form-label']}>
                        {tr('解析类型 (parser.type)', 'Parser Type')}
                      </label>
                      <Select
                        value={editor.parserType}
                        onChange={(val) => setEditor({ ...editor, parserType: val })}
                        options={CAPABILITY_PARSER_TYPES.map((p) => ({
                          value: p,
                          label: p,
                        }))}
                      />
                    </div>
                  </div>
                )}

                {editor.role === 'pricing' && (
                  <div className={styles['form-field']}>
                    <label className={styles['form-label']}>
                      {tr('价格解析规则（可选）', 'Pricing Parser (optional)')}
                    </label>
                    <Select
                      value={editor.parserType}
                      onChange={(val) => setEditor({ ...editor, parserType: val })}
                      options={[
                        { value: '', label: tr('沿用厂商内置规则', 'Use vendor built-in parser') },
                        { value: 'json_models', label: 'json_models' },
                      ]}
                    />
                  </div>
                )}

                {editor.mode === 'edit' &&
                  editor.authType &&
                  (editor.url.trim() !== (editor.originalUrl || '') ||
                    editor.authType !== (editor.originalAuthType || '')) && (
                    <Notice
                      tone="warning"
                      title={tr('保存后需要重新配置 API Key', 'Re-save API Key after changing URL or auth')}
                      detail={tr(
                        '凭据与目标 URL 及鉴权方式绑定，修改后请在入口列表中重新保存 API Key。',
                        'Saved credentials are bound to the URL and auth type; re-save the API Key after updating.',
                      )}
                    />
                  )}

                {!isLegacyRole(editor.role) &&
                  !editor.showAdvanced &&
                  (editor.parserType === 'json' || editor.parserType === 'table') &&
                  editor.url.trim() !== '' && (
                    <>
                      <div className={styles['form-row-2']}>
                        {editor.parserType === 'json' && (
                          <div className={styles['form-field']}>
                            <label className={styles['form-label']}>
                              {tr('列表路径 (items_path)', 'Items Path (items_path)')}
                            </label>
                            <Input
                              value={editor.itemsPath}
                              onChange={(e) => setEditor({ ...editor, itemsPath: e.target.value })}
                              placeholder="data / models"
                            />
                          </div>
                        )}
                        <div className={styles['form-field']}>
                          <label className={styles['form-label']}>
                            {tr('模型标识字段 (id_field)', 'Model ID Field (id_field)')}
                          </label>
                          <Input
                            value={editor.idField}
                            onChange={(e) => setEditor({ ...editor, idField: e.target.value })}
                            placeholder={editor.parserType === 'table' ? 'Model / 模型' : 'id'}
                          />
                        </div>
                      </div>
                      <div className={styles['form-field']}>
                        <label className={styles['form-label']}>
                          {tr('字段映射 (fields JSON)', 'Field Mapping (fields JSON)')}
                        </label>
                        <Input.TextArea
                          className={styles['mono-textarea']}
                          rows={4}
                          value={editor.fieldsJson}
                          onChange={(e) => setEditor({ ...editor, fieldsJson: e.target.value })}
                          placeholder='{"context_window": "limits.context", "max_output_tokens": "limits.output"}'
                        />
                      </div>
                    </>
                  )}

                <div>
                  <button
                    type="button"
                    className={styles['advanced-toggle']}
                    onClick={() => {
                      const nextShow = !editor.showAdvanced;
                      let nextAdv = editor.advancedParserJson;
                      if (nextShow && !nextAdv && !isLegacyRole(editor.role)) {
                        const draftParser: Record<string, any> = {
                          ...(editor.preservedBase?.parser ?? {}),
                          type: editor.parserType || 'json',
                        };
                        if (editor.itemsPath) draftParser.items_path = editor.itemsPath;
                        if (editor.idField) draftParser.id_field = editor.idField;
                        try {
                          if (editor.fieldsJson.trim()) {
                            draftParser.fields = JSON.parse(editor.fieldsJson);
                          }
                        } catch {
                          // ignore
                        }
                        nextAdv = JSON.stringify(draftParser, null, 2);
                      }
                      setEditor({ ...editor, showAdvanced: nextShow, advancedParserJson: nextAdv });
                    }}
                  >
                    {editor.showAdvanced ? <UpOutlined /> : <DownOutlined />}
                    <span>
                      {editor.showAdvanced
                        ? tr('收起高级规则 (parser / profile / conditions)', 'Hide Advanced Settings')
                        : tr('展开高级规则 (parser / profile / conditions)', 'Show Advanced Settings (parser / profile / conditions)')}
                    </span>
                  </button>
                </div>

                {editor.showAdvanced && (
                  <>
                    <div className={styles['form-row-2']}>
                      <div className={styles['form-field']}>
                        <label className={styles['form-label']}>
                          {tr('规格分组 (profile，默认 official)', 'Profile Scope (default: official)')}
                        </label>
                        <Input
                          value={editor.profile}
                          onChange={(e) => setEditor({ ...editor, profile: e.target.value })}
                          placeholder="official / service:... / reference:..."
                        />
                      </div>
                      <div className={styles['form-field']}>
                        <label className={styles['form-label']}>
                          {tr('数据提供方 (provider_id)', 'Provider ID (provider_id)')}
                        </label>
                        <Input
                          value={editor.providerId}
                          onChange={(e) => setEditor({ ...editor, providerId: e.target.value })}
                          placeholder={sourceId}
                        />
                      </div>
                    </div>

                    <div className={styles['form-field']}>
                      <label className={styles['form-label']}>
                        {tr('解析规则 JSON (parser)', 'Parser Config JSON (parser)')}
                      </label>
                      <Input.TextArea
                        className={styles['mono-textarea']}
                        rows={7}
                        value={editor.advancedParserJson}
                        onChange={(e) => setEditor({ ...editor, advancedParserJson: e.target.value })}
                        placeholder='{"type": "index", "link_pattern": "...", "detail": {...}}'
                      />
                    </div>

                    <div className={styles['form-field']}>
                      <label className={styles['form-label']}>
                        {tr('测试口径 / 条件 JSON (conditions)', 'Conditions JSON (conditions)')}
                      </label>
                      <Input.TextArea
                        className={styles['mono-textarea']}
                        rows={3}
                        value={editor.conditionsJson}
                        onChange={(e) => setEditor({ ...editor, conditionsJson: e.target.value })}
                        placeholder='{"effort": "medium", "methodology": "..."}'
                      />
                    </div>
                  </>
                )}
              </>
            )}
          </div>
        )}
      </Modal>

      {/* Evidence Snapshot Modal */}
      <Modal
        open={Boolean(evidenceModal)}
        width={840}
        title={evidenceModal?.title || tr('抓取原文快照', 'Evidence Snapshot')}
        footer={
          <Button onClick={() => setEvidenceModal(null)}>{tr('关闭', 'Close')}</Button>
        }
        onCancel={() => setEvidenceModal(null)}
      >
        {evidenceModal && (
          <div>
            {evidenceModal.items.length > 1 && (
              <div className={styles['evidence-tabs']}>
                {evidenceModal.items.map((ev, idx) => (
                  <Button
                    key={`${ev.id}-${idx}`}
                    size="small"
                    type={idx === evidenceModal.activeIdx ? 'primary' : 'default'}
                    onClick={() => setEvidenceModal({ ...evidenceModal, activeIdx: idx })}
                  >
                    {`${getTargetRoleLabel(ev.role || '', locale)} #${idx + 1}`}
                  </Button>
                ))}
              </div>
            )}
            {activeEvidenceId && loadingEvId === activeEvidenceId && !evidenceCache[activeEvidenceId] ? (
              <div style={{ padding: '44px 0', textAlign: 'center' }}>
                <Spin tip={tr('正在加载原文快照...', 'Loading evidence snapshot...')} />
              </div>
            ) : (
              <MarkdownContentViewer
                content={activeEvidenceId ? evidenceCache[activeEvidenceId]?.text : ''}
                contentType={
                  activeEvidenceId
                    ? evidenceCache[activeEvidenceId]?.content_type ||
                      evidenceModal.items[evidenceModal.activeIdx]?.content_type
                    : undefined
                }
                defaultMode="rendered"
                maxHeight={500}
                meta={
                  activeEvidenceId
                    ? evidenceCache[activeEvidenceId]?.url ||
                      evidenceModal.items[evidenceModal.activeIdx]?.url
                    : undefined
                }
              />
            )}
          </div>
        )}
      </Modal>
    </div>
  );
};
