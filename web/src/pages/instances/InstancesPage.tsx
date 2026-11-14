import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Input, InputNumber, Table } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  EditOutlined,
  SyncOutlined,
} from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import {
  AppDrawer,
  CopyButton,
  EmptyState,
  FactList,
  PageHeader,
  SearchInput,
  StatusLabel,
  Tag,
  Toolbar,
  openGlobalSiteSettings,
} from '../../components/common';
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { useI18n } from '../../i18n';
import { api } from '../../services/api';
import type { ChannelData, InstanceData, Resource } from '../../types/api';
import { formatShortTime } from '../../utils/format';
import styles from './InstancesPage.module.css';

export const InstancesPage: React.FC = () => {
  const { tr } = useI18n();
  const toast = useToast();
  const queryClient = useQueryClient();

  const [search, setSearch] = React.useState('');

  // Initial site setup form state (when no site is connected yet)
  const [instName, setInstName] = React.useState('');
  const [instUrl, setInstUrl] = React.useState('');
  const [instUserId, setInstUserId] = React.useState<number>(1);
  const [instAdminToken, setInstAdminToken] = React.useState('');
  const [instInferenceToken, setInstInferenceToken] = React.useState('');
  const [savingInstance, setSavingInstance] = React.useState(false);

  // Channel model list drawer
  const [channelModelsDrawer, setChannelModelsDrawer] = React.useState<{
    kind: 'configured' | 'upstream';
    channelName: string;
    channelId: string;
    models: string[];
    discovered?: number;
  } | null>(null);

  const [syncing, setSyncing] = React.useState(false);
  const [scanningChannelKey, setScanningChannelKey] = React.useState<string | null>(null);

  const instancesQuery = useQuery({
    queryKey: ['instances'],
    queryFn: () => api.listResources<InstanceData>('instances', { limit: 10 }),
  });

  const channelsQuery = useQuery({
    queryKey: ['channels'],
    queryFn: () => api.listAllResources<ChannelData>('channels'),
  });

  const instances = instancesQuery.data?.items ?? [];
  const activeInstance = instances[0] ?? null;
  const allChannels = (channelsQuery.data?.items ?? []).filter((channel) => channel.data.present_remotely !== false);

  const instanceChannels = React.useMemo(() => {
    if (!activeInstance) return [];
    return allChannels.filter((ch) => ch.data.instance_id === activeInstance.id);
  }, [activeInstance, allChannels]);

  const totalModelCount = React.useMemo(() => {
    const set = new Set<string>();
    for (const ch of instanceChannels) {
      const list = (ch.data.models ?? '')
        .split(',')
        .map((m) => m.trim())
        .filter(Boolean);
      for (const m of list) set.add(m);
    }
    return set.size;
  }, [instanceChannels]);

  const handleSaveInstance = async () => {
    const trimmedUrl = instUrl.trim().replace(/\/+$/, '');
    if (!trimmedUrl) {
      toast.warning(tr('请填写服务器地址', 'Please enter the server address'));
      return;
    }
    if (!instAdminToken.trim()) {
      toast.warning(tr('请填写管理员授权令牌', 'Please enter the admin access token'));
      return;
    }
    setSavingInstance(true);
    try {
      let defaultName = tr('New API 站点', 'New API Site');
      try {
        defaultName = new URL(trimmedUrl).host || defaultName;
      } catch {
        // ignore URL parse error
      }
      const payload: Record<string, any> = {
        id: 'default',
        name: instName.trim() || defaultName,
        base_url: trimmedUrl,
        user_id: Number(instUserId) || 1,
        allow_legacy_writes: true,
        locked: false,
        admin_token: instAdminToken.trim(),
      };
      if (instInferenceToken.trim()) {
        payload.inference_token = instInferenceToken.trim();
      }

      await api.createResource('instances', payload);
      toast.success(tr('站点已连接', 'Site connected'));
      setInstAdminToken('');
      setInstInferenceToken('');
      await queryClient.invalidateQueries({ queryKey: ['instances'] });
    } catch (err) {
      toast.error(tr('保存站点连接失败', 'Failed to save site connection'), { error: err });
    } finally {
      setSavingInstance(false);
    }
  };

  const handleSyncInstance = async () => {
    if (!activeInstance) return;
    setSyncing(true);
    try {
      const job = await api.waitForJob(await api.syncInstance(activeInstance.id));
      const count = job.data?.result?.channels_synced ?? 0;
      toast.success(tr('渠道与模型同步完成', 'Channels and models synced'), {
        detail: tr(
          `已同步 ${count} 个渠道及其模型列表`,
          `Synced ${count} channel(s) and their model lists`,
        ),
      });
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['channels'] }),
        queryClient.invalidateQueries({ queryKey: ['catalog-groups'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-configs'] }),
      ]);
    } catch (err) {
      toast.error(tr('同步渠道失败', 'Failed to sync channels'), { error: err });
    } finally {
      setSyncing(false);
    }
  };

  const handleFetchChannelModels = React.useCallback(
    async (ch: Resource<ChannelData>) => {
      if (!activeInstance) return;
      const channelId = String(ch.data.id ?? ch.id);
      const key = `models:${channelId}`;
      setScanningChannelKey(key);
      try {
        const res = await api.fetchChannelModels(activeInstance.id, channelId);
        const modelsStr = String(res.channel?.models ?? ch.data.models ?? '');
        const list = modelsStr
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean);
        setChannelModelsDrawer({
          kind: 'configured',
          channelName: ch.data.name || '',
          channelId,
          models: list,
        });
        await Promise.all([
          queryClient.invalidateQueries({ queryKey: ['channels'] }),
          queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        ]);
      } catch (err) {
        toast.error(tr('拉取渠道模型失败', 'Failed to fetch channel models'), { error: err });
      } finally {
        setScanningChannelKey(null);
      }
    },
    [activeInstance, queryClient, toast, tr],
  );

  const handleScanUpstream = React.useCallback(
    async (ch: Resource<ChannelData>) => {
      if (!activeInstance) return;
      const channelId = String(ch.data.id ?? ch.id);
      const key = `upstream:${channelId}`;
      setScanningChannelKey(key);
      try {
        const res = await api.scanUpstreamModels(activeInstance.id, channelId);
        const fetchedCount = res.models?.length ?? 0;
        setChannelModelsDrawer({
          kind: 'upstream',
          channelName: ch.data.name || '',
          channelId,
          models: res.models ?? [],
          discovered: res.discovered,
        });
        toast.success(
          tr(`已获取 ${fetchedCount} 个上游模型`, `Fetched ${fetchedCount} upstream model(s)`),
        );
        await queryClient.invalidateQueries({ queryKey: ['offerings'] });
      } catch (err) {
        toast.error(tr('获取上游模型失败', 'Failed to probe upstream models'), { error: err });
      } finally {
        setScanningChannelKey(null);
      }
    },
    [activeInstance, queryClient, toast, tr],
  );

  const filteredChannels = React.useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return instanceChannels;
    return instanceChannels.filter(
      (ch) =>
        ch.id.toLowerCase().includes(q) ||
        String(ch.data.id ?? '').toLowerCase().includes(q) ||
        (ch.data.name ?? '').toLowerCase().includes(q) ||
        (ch.data.models ?? '').toLowerCase().includes(q),
    );
  }, [instanceChannels, search]);

  const channelModelsDrawerTitle = React.useMemo(() => {
    if (!channelModelsDrawer) return undefined;
    const displayChannel =
      channelModelsDrawer.channelName || `#${channelModelsDrawer.channelId}`;
    return channelModelsDrawer.kind === 'upstream'
      ? tr(`上游模型列表 · ${displayChannel}`, `Upstream Models · ${displayChannel}`)
      : tr(`渠道已配置模型 · ${displayChannel}`, `Configured Models · ${displayChannel}`);
  }, [channelModelsDrawer, tr]);

  const channelColumns = React.useMemo<ColumnsType<Resource<ChannelData>>>(
    () => [
      {
        title: tr('渠道名称', 'Channel'),
        key: 'name',
        width: 240,
        render: (_, record) => {
          const cid = record.data.id ?? record.id;
          return (
            <div className={styles['cell-main']}>
              <span className={styles['cell-title']}>
                {record.data.name || tr(`渠道 #${cid}`, `Channel #${cid}`)}
              </span>
              <span className={styles['cell-sub']}>
                {tr(`渠道 ID: #${cid}`, `Channel ID: #${cid}`)}
              </span>
            </div>
          );
        },
      },
      {
        title: tr('状态', 'Status'),
        key: 'status',
        width: 120,
        render: (_, record) => (
          <StatusLabel tone={record.data.status === 1 ? 'success' : 'warn'}>
            {record.data.status === 1 ? tr('已启用', 'Enabled') : tr('未启用', 'Disabled')}
          </StatusLabel>
        ),
      },
      {
        title: tr('已配置模型', 'Configured Models'),
        key: 'models',
        render: (_, record) => {
          const list = (record.data.models ?? '')
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
          if (list.length === 0) {
            return <span style={{ color: 'var(--muted)' }}>{tr('暂无模型', 'No models')}</span>;
          }
          return (
            <div className={styles['tag-list']}>
              {list.slice(0, 5).map((m) => (
                <Tag key={m} size="small" tone="neutral">
                  <span
                    style={{
                      display: 'inline-flex',
                      alignItems: 'center',
                      gap: 4,
                      whiteSpace: 'nowrap',
                    }}
                  >
                    <LobeIcon modelId={m} size={13} hideIfUnknown />
                    <span>{m}</span>
                  </span>
                </Tag>
              ))}
              {list.length > 5 && (
                <Tag
                  size="small"
                  tone="accent"
                  onClick={() =>
                    setChannelModelsDrawer({
                      kind: 'configured',
                      channelName: record.data.name || '',
                      channelId: String(record.data.id ?? record.id),
                      models: list,
                    })
                  }
                >
                  {tr(`共 ${list.length} 个模型`, `${list.length} models total`)}
                </Tag>
              )}
            </div>
          );
        },
      },
      {
        title: tr('操作', 'Actions'),
        key: 'actions',
        align: 'right',
        width: 220,
        render: (_, record) => {
          const channelId = String(record.data.id ?? record.id);
          const isLoadingModels = scanningChannelKey === `models:${channelId}`;
          const isLoadingUpstream = scanningChannelKey === `upstream:${channelId}`;
          return (
            <div className={styles['row-actions']}>
              <Button
                size="small"
                loading={isLoadingModels}
                onClick={() => void handleFetchChannelModels(record)}
              >
                {tr('更新模型', 'Refresh Models')}
              </Button>
              <Button
                size="small"
                loading={isLoadingUpstream}
                onClick={() => void handleScanUpstream(record)}
              >
                {tr('探测上游', 'Probe Upstream')}
              </Button>
            </div>
          );
        },
      },
    ],
    [handleFetchChannelModels, handleScanUpstream, scanningChannelKey, tr],
  );

  return (
    <div className="terminal-page">
      <PageHeader
        title={tr('站点与渠道', 'Site & Channels')}
        subtitle={
          activeInstance
            ? tr(
                '管理当前连接的 New API 站点上游渠道与已配置模型清单',
                'Manage upstream channels and configured model lists on your connected New API site',
              )
            : tr(
                '连接你的 New API 站点，自动拉取渠道与模型清单',
                'Connect your New API site to sync channels and model inventories',
              )
        }
        actions={
          activeInstance ? (
            <Button
              type="primary"
              icon={<SyncOutlined spin={syncing} />}
              loading={syncing}
              onClick={() => void handleSyncInstance()}
              data-tour="instances-sync-btn"
            >
              {tr('同步渠道与模型', 'Sync Channels & Models')}
            </Button>
          ) : undefined
        }
      />

      {instancesQuery.isError && (
        <LoadFailure
          title={tr('读取站点状态失败', 'Failed to load site status')}
          error={instancesQuery.error}
          onRetry={() => void instancesQuery.refetch()}
        />
      )}

      {!activeInstance ? (
        <div className={styles['setup-card']}>
          <div className={styles['setup-head']}>
            <h2 className={styles['setup-title']}>
              {tr(
                '第一步：配置服务器地址与管理员授权',
                'Step 1: Configure Server Address & Admin Authorization',
              )}
            </h2>
            <p className={styles['setup-desc']}>
              {tr(
                '填写 New API 服务器地址（IP:端口或域名）与管理员授权令牌，连接后即可一键同步全部渠道与模型。',
                'Enter your New API server address (IP:port or domain) and admin access token to sync all channels and models in one click.',
              )}
            </p>
          </div>

          <div className={styles['form-stack']}>
            <div className={styles['form-field']}>
              <label className={styles['form-label']}>
                {tr('服务器地址', 'Server Address')}
              </label>
              <Input
                placeholder={tr(
                  '例如 http://192.168.1.10:3000 或 https://api.example.com',
                  'e.g. http://192.168.1.10:3000 or https://api.example.com',
                )}
                value={instUrl}
                onChange={(e) => setInstUrl(e.target.value)}
              />
            </div>

            <div className={styles['form-grid']}>
              <div className={styles['form-field']}>
                <label className={styles['form-label']}>
                  {tr('站点名称 (选填)', 'Site Name (Optional)')}
                </label>
                <Input
                  placeholder={tr('例如：生产主站（留空默认使用域名）', 'e.g. Main Site (defaults to host)')}
                  value={instName}
                  onChange={(e) => setInstName(e.target.value)}
                />
              </div>
              <div className={styles['form-field']}>
                <label className={styles['form-label']}>
                  {tr('管理员 User ID', 'Admin User ID')}
                </label>
                <InputNumber
                  style={{ width: '100%' }}
                  min={1}
                  value={instUserId}
                  onChange={(v) => setInstUserId(Number(v) || 1)}
                />
              </div>
            </div>

            <div className={styles['form-field']}>
              <label className={styles['form-label']}>
                {tr('管理员授权令牌', 'Admin Access Token')}
              </label>
              <Input.Password
                placeholder={tr('输入 New API 系统访问令牌', 'Enter New API system access token')}
                value={instAdminToken}
                onChange={(e) => setInstAdminToken(e.target.value)}
              />
              <span className={styles['form-hint']}>
                {tr(
                  '用于读取渠道列表和写回模型价格倍率，加密存储于本地密钥库。',
                  'Used to read channels and write back model pricing ratios; stored encrypted in the local secret store.',
                )}
              </span>
            </div>

            <div className={styles['form-field']}>
              <label className={styles['form-label']}>
                {tr('推理令牌 (Inference API Key，选填)', 'Inference API Key (Optional)')}
              </label>
              <Input.Password
                placeholder={tr(
                  'sk-... (供智能体调用该站点的模型)',
                  'sk-... (for agents to call models on this site)',
                )}
                value={instInferenceToken}
                onChange={(e) => setInstInferenceToken(e.target.value)}
              />
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', paddingTop: 4 }}>
              <Button
                type="primary"
                loading={savingInstance}
                onClick={() => void handleSaveInstance()}
              >
                {tr('连接站点', 'Connect Site')}
              </Button>
            </div>
          </div>
        </div>
      ) : (
        <div className={styles['workbench']}>
          <div className={styles['site-card']}>
            <div className={styles['site-card-main']}>
              <div className={styles['site-card-head']}>
                <StatusLabel tone="success">{tr('已连接', 'Connected')}</StatusLabel>
                <span className={styles['site-card-title']}>
                  {activeInstance.data.name || tr('New API 站点', 'New API Site')}
                </span>
                <span className={styles['site-card-url']}>
                  <code>{activeInstance.data.base_url}</code>
                  <CopyButton
                    text={activeInstance.data.base_url}
                    label={tr('复制站点地址', 'Copy site URL')}
                  />
                </span>
              </div>
              <div className={styles['site-card-meta']}>
                <span>
                  {tr('管理员 ID', 'Admin ID')}: {activeInstance.data.user_id ?? 1}
                </span>
                <span>
                  {tr('管理令牌', 'Admin Token')}:{' '}
                  {activeInstance.data.admin_secret_ref
                    ? tr('已配置', 'Configured')
                    : tr('未配置', 'Not configured')}
                </span>
                <span>
                  {tr('推理令牌', 'Inference Key')}:{' '}
                  {activeInstance.data.inference_secret_ref
                    ? tr('已配置', 'Configured')
                    : tr('未配置', 'Not configured')}
                </span>
                <span>
                  {tr(
                    `已同步渠道: ${instanceChannels.length} 个`,
                    `Synced Channels: ${instanceChannels.length}`,
                  )}
                </span>
                <span>
                  {tr(
                    `去重模型: ${totalModelCount} 个`,
                    `Unique Models: ${totalModelCount}`,
                  )}
                </span>
                <span>
                  {tr('最近更新', 'Last Updated')}: {formatShortTime(activeInstance.updated_at)}
                </span>
              </div>
            </div>

            <div className={styles['site-card-actions']}>
              <Button icon={<EditOutlined />} onClick={openGlobalSiteSettings}>
                {tr('修改连接', 'Edit Connection')}
              </Button>
            </div>
          </div>

          <Toolbar className={styles['toolbar']}>
            <SearchInput
              className={styles['search']}
              value={search}
              onChange={setSearch}
              label={tr(
                '搜索渠道名称、ID 或模型',
                'Search channel name, ID, or model',
              )}
            />
          </Toolbar>

          {filteredChannels.length === 0 ? (
            <EmptyState
              title={
                instanceChannels.length === 0
                  ? tr('尚未拉取渠道列表', 'No channels synced yet')
                  : tr('没有匹配的渠道', 'No matching channels')
              }
              description={
                instanceChannels.length === 0
                  ? tr(
                      '点击右上角「同步渠道与模型」，从当前连接的 New API 站点拉取全部渠道和模型。',
                      'Click "Sync Channels & Models" in the top right to fetch all channels and models from your New API site.',
                    )
                  : tr('请尝试更换搜索关键词。', 'Try adjusting your search keywords.')
              }
            >
              {instanceChannels.length === 0 && (
                <Button
                  type="primary"
                  icon={<SyncOutlined spin={syncing} />}
                  loading={syncing}
                  onClick={() => void handleSyncInstance()}
                >
                  {tr('同步渠道与模型', 'Sync Channels & Models')}
                </Button>
              )}
            </EmptyState>
          ) : (
            <div data-tour="instances-table">
              <Table
                className="data-table"
                rowKey="id"
                columns={channelColumns}
                dataSource={filteredChannels}
                pagination={{ pageSize: 20, showSizeChanger: false }}
                locale={{ emptyText: tr('暂无渠道数据', 'No channels') }}
              />
            </div>
          )}
        </div>
      )}

      {/* Channel models detail drawer */}
      <AppDrawer
        open={Boolean(channelModelsDrawer)}
        title={channelModelsDrawerTitle}
        onClose={() => setChannelModelsDrawer(null)}
        width={520}
      >
        {channelModelsDrawer && (
          <div className={styles['form-stack']}>
            <FactList
              rows={[
                {
                  label: tr('渠道 ID', 'Channel ID'),
                  value: `#${channelModelsDrawer.channelId}`,
                },
                {
                  label: tr('模型总数', 'Total Models'),
                  value: tr(
                    `${channelModelsDrawer.models.length} 个`,
                    `${channelModelsDrawer.models.length}`,
                  ),
                },
                ...(channelModelsDrawer.discovered !== undefined
                  ? [
                      {
                        label: tr('新发现模型数', 'Newly Discovered'),
                        value: tr(
                          `${channelModelsDrawer.discovered} 个`,
                          `${channelModelsDrawer.discovered}`,
                        ),
                      },
                    ]
                  : []),
              ]}
            />
            {channelModelsDrawer.models.length === 0 ? (
              <Notice tone="warning" title={tr('该渠道暂无模型', 'No models in this channel')} />
            ) : (
              <div className={styles['model-chips']}>
                {channelModelsDrawer.models.map((m) => (
                  <Tag key={m} tone="neutral">
                    <span
                      style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 5,
                        whiteSpace: 'nowrap',
                      }}
                    >
                      <LobeIcon modelId={m} size={14} hideIfUnknown />
                      <span>{m}</span>
                    </span>
                  </Tag>
                ))}
              </div>
            )}
          </div>
        )}
      </AppDrawer>
    </div>
  );
};
