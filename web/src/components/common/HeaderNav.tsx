import React from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Dropdown, Input, InputNumber, Modal, Space, Switch, Tooltip } from 'antd';
import {
  ApiOutlined,
  CheckOutlined,
  CloudServerOutlined,
  CompassOutlined,
  DeleteOutlined,
  DesktopOutlined,
  DownOutlined,
  KeyOutlined,
  LanguagesOutlined,
  LogoutOutlined,
  MoonOutlined,
  ReloadOutlined,
  SunOutlined,
  UserOutlined,
} from '../icons';
import { useTheme } from '../../theme/ThemeContext';
import { useI18n, type Locale } from '../../i18n';
import { HeaderAction } from './HeaderAction';
import { startOnboardingTour } from './OnboardingTour';
import { ConfirmAction } from './ConfirmAction';
import { StatusLabel } from './StatusLabel';
import { api, setCsrfToken } from '../../services/api';
import type { AuthSessionInfo, InstanceData } from '../../types/api';
import { useToast } from '../feedback';
import { useAuth } from '../auth/AuthGate';
import styles from './HeaderNav.module.css';

interface HeaderNavProps {
  isRefreshing?: boolean;
  onRefreshAll?: () => void;
}

const OPEN_SITE_SETTINGS_EVENT = 'pricemap:open-site-settings';

export function openGlobalSiteSettings(): void {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent(OPEN_SITE_SETTINGS_EVENT));
  }
}

function inferDefaultSiteName(rawUrl: string, fallback: string): string {
  try {
    const parsed = new URL(rawUrl);
    return parsed.host || fallback;
  } catch {
    return fallback;
  }
}

export const HeaderNav: React.FC<HeaderNavProps> = ({
  isRefreshing = false,
  onRefreshAll,
}) => {
  const { modePreference, cycleModePreference } = useTheme();
  const { locale, setLocale, tr } = useI18n();
  const toast = useToast();
  const queryClient = useQueryClient();
  const auth = useAuth();

  const [siteModalOpen, setSiteModalOpen] = React.useState(false);
  const [pwdModalOpen, setPwdModalOpen] = React.useState(false);
  const [currPwd, setCurrPwd] = React.useState('');
  const [nextPwd, setNextPwd] = React.useState('');
  const [confirmPwd, setConfirmPwd] = React.useState('');
  const [updatingPwd, setUpdatingPwd] = React.useState(false);
  const [instUrl, setInstUrl] = React.useState('');
  const [instName, setInstName] = React.useState('');
  const [instUserId, setInstUserId] = React.useState<number>(1);
  const [instAdminToken, setInstAdminToken] = React.useState('');
  const [instInferenceToken, setInstInferenceToken] = React.useState('');
  const [instLegacyWrites, setInstLegacyWrites] = React.useState(true);
  const [saving, setSaving] = React.useState(false);
  const [probing, setProbing] = React.useState(false);
  const [provisioningKey, setProvisioningKey] = React.useState(false);

  const instancesQuery = useQuery({
    queryKey: ['instances'],
    queryFn: () => api.listResources<InstanceData>('instances', { limit: 10 }),
    staleTime: 15000,
  });

  const activeInstance = instancesQuery.data?.items?.[0] ?? null;

  const modeLabels = {
    light: tr('浅色模式 (点击切换)', 'Light mode (click to switch)'),
    dark: tr('深色模式 (点击切换)', 'Dark mode (click to switch)'),
    system: tr('跟随系统 (点击切换)', 'System theme (click to switch)'),
  } as const;

  const modeIcon =
    modePreference === 'light' ? (
      <SunOutlined />
    ) : modePreference === 'dark' ? (
      <MoonOutlined />
    ) : (
      <DesktopOutlined />
    );

  const openSiteModal = React.useCallback(() => {
    if (activeInstance) {
      setInstUrl(activeInstance.data.base_url ?? '');
      setInstName(activeInstance.data.name ?? '');
      setInstUserId(activeInstance.data.user_id ?? 1);
      setInstAdminToken('');
      setInstInferenceToken('');
      setInstLegacyWrites(activeInstance.data.allow_legacy_writes ?? true);
    } else {
      setInstUrl('');
      setInstName('');
      setInstUserId(1);
      setInstAdminToken('');
      setInstInferenceToken('');
      setInstLegacyWrites(true);
    }
    setSiteModalOpen(true);
  }, [activeInstance]);

  React.useEffect(() => {
    const handler = () => openSiteModal();
    window.addEventListener(OPEN_SITE_SETTINGS_EVENT, handler);
    return () => window.removeEventListener(OPEN_SITE_SETTINGS_EVENT, handler);
  }, [openSiteModal]);

  const handleSaveSite = async () => {
    const normalizedUrl = instUrl.trim().replace(/\/+$/, '');
    if (!normalizedUrl) {
      toast.warning(tr('请填写服务器地址', 'Please enter the server address'));
      return;
    }
    if (!activeInstance && !instAdminToken.trim()) {
      toast.warning(tr('请填写管理员授权令牌', 'Please enter the admin access token'));
      return;
    }

    setSaving(true);
    try {
      const targetId = activeInstance?.id || 'default';
      const defaultLabel = inferDefaultSiteName(normalizedUrl, tr('New API 站点', 'New API Site'));
      const payload: Record<string, any> = {
        id: targetId,
        name: instName.trim() || defaultLabel,
        base_url: normalizedUrl,
        user_id: Number(instUserId) || 1,
        allow_legacy_writes: instLegacyWrites,
        locked: false,
      };
      if (instAdminToken.trim()) {
        payload.admin_token = instAdminToken.trim();
      }
      if (instInferenceToken.trim()) {
        payload.inference_token = instInferenceToken.trim();
      }

      if (activeInstance) {
        await api.updateResource('instances', activeInstance.id, payload, activeInstance.version);
        toast.success(tr('站点设置已更新', 'Site settings updated'));
      } else {
        await api.createResource('instances', payload);
        toast.success(tr('站点已连接', 'Site connected'));
      }

      setSiteModalOpen(false);
      setInstAdminToken('');
      setInstInferenceToken('');
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['instances'] }),
        queryClient.invalidateQueries({ queryKey: ['channels'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['site-pricing'] }),
      ]);
      onRefreshAll?.();
    } catch (err) {
      toast.error(tr('保存站点设置失败', 'Failed to save site settings'), { error: err });
    } finally {
      setSaving(false);
    }
  };

  const handleProbeSite = async () => {
    if (!activeInstance) return;
    setProbing(true);
    try {
      const res = await api.probeInstance(activeInstance.id);
      toast.success(tr('服务器连接正常', 'Server connection verified'), {
        detail: tr(
          `远端共检测到 ${res.channels_total} 个渠道`,
          `Detected ${res.channels_total} remote channel(s)`,
        ),
      });
    } catch (err) {
      toast.error(tr('连接测试失败', 'Connection test failed'), { error: err });
    } finally {
      setProbing(false);
    }
  };

  const handleAutoProvisionInferenceKey = async () => {
    if (!activeInstance) return;
    setProvisioningKey(true);
    try {
      const res = await api.provisionInferenceToken(activeInstance.id, { name: 'PriceMap' });
      await queryClient.invalidateQueries({ queryKey: ['instances'] });
      toast.success(
        res.reused
          ? tr('已绑定站点现有的 PriceMap 推理 Key', 'Bound existing PriceMap Inference Key')
          : tr('已自动创建并保存 PriceMap 推理 Key', 'Auto-created and saved PriceMap Inference Key'),
      );
    } catch (err) {
      toast.error(tr('自动创建推理 Key 失败', 'Failed to auto-create Inference Key'), { error: err });
    } finally {
      setProvisioningKey(false);
    }
  };

  const handleDisconnectSite = async () => {
    if (!activeInstance) return;
    try {
      await api.deleteResource('instances', activeInstance.id, activeInstance.version);
      toast.success(tr('已断开当前站点连接', 'Disconnected from current site'));
      setSiteModalOpen(false);
      setInstUrl('');
      setInstName('');
      setInstUserId(1);
      setInstAdminToken('');
      setInstInferenceToken('');
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['instances'] }),
        queryClient.invalidateQueries({ queryKey: ['channels'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['site-pricing'] }),
      ]);
      onRefreshAll?.();
    } catch (err) {
      toast.error(tr('断开站点失败', 'Failed to disconnect site'), { error: err });
    }
  };

  const languageMenuItems = React.useMemo(
    () => [
      {
        key: 'zh',
        label: (
          <span
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              minWidth: 112,
              gap: 12,
            }}
          >
            <span>简体中文</span>
            {locale === 'zh' && <CheckOutlined style={{ color: 'var(--accent)', fontSize: 13 }} />}
          </span>
        ),
      },
      {
        key: 'en',
        label: (
          <span
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              minWidth: 112,
              gap: 12,
            }}
          >
            <span>English</span>
            {locale === 'en' && <CheckOutlined style={{ color: 'var(--accent)', fontSize: 13 }} />}
          </span>
        ),
      },
    ],
    [locale],
  );

  const connectedSummary = activeInstance
    ? `${activeInstance.data.name || activeInstance.data.base_url} (${activeInstance.data.base_url})`
    : null;

  const handleLogout = async () => {
    try {
      await api.logoutAdmin();
    } catch {
      // Clear local session regardless
    }
    setCsrfToken('');
    queryClient.setQueryData<AuthSessionInfo>(['auth'], {
      authenticated: false,
      auth_enabled: true,
      needs_setup: false,
      env_managed: auth?.env_managed ?? false,
    });
  };

  const handleUpdatePassword = async () => {
    if (!currPwd) {
      toast.warning(tr('请输入当前密码', 'Please enter your current password'));
      return;
    }
    if (nextPwd.length < 6) {
      toast.warning(tr('新密码长度至少为 6 位', 'New password must be at least 6 characters'));
      return;
    }
    if (nextPwd !== confirmPwd) {
      toast.warning(tr('两次输入的新密码不一致', 'New passwords do not match'));
      return;
    }
    setUpdatingPwd(true);
    try {
      const updated = await api.changeAdminPassword({
        current_password: currPwd,
        new_password: nextPwd,
      });
      setCsrfToken(updated.csrf_token);
      queryClient.setQueryData(['auth'], updated);
      setPwdModalOpen(false);
      setCurrPwd('');
      setNextPwd('');
      setConfirmPwd('');
      toast.success(tr('管理员密码已更新', 'Administrator password updated'));
    } catch (err) {
      toast.error(tr('修改密码失败', 'Failed to update password'), { error: err });
    } finally {
      setUpdatingPwd(false);
    }
  };

  return (
    <>
      <div className="app-header-actions">
        <HeaderAction
          label={tr('重新查看新手功能引导', 'Replay onboarding tour')}
          icon={<CompassOutlined />}
          onClick={startOnboardingTour}
          data-testid="header-onboarding-tour"
        >
          <span>{tr('新手引导', 'Guide')}</span>
        </HeaderAction>
        <HeaderAction
          label={tr('刷新当前页数据', 'Refresh page data')}
          icon={<ReloadOutlined spin={isRefreshing} />}
          onClick={onRefreshAll}
        />
        <HeaderAction
          label={modeLabels[modePreference]}
          icon={modeIcon}
          onClick={cycleModePreference}
        />
        <Dropdown
          trigger={['click']}
          placement="bottomRight"
          menu={{
            selectedKeys: [locale],
            items: languageMenuItems,
            onClick: ({ key }) => {
              if (key === 'zh' || key === 'en') {
                setLocale(key as Locale);
              }
            },
          }}
        >
          <HeaderAction
            label={tr('切换界面语言', 'Switch language')}
            tooltip={false}
            icon={<LanguagesOutlined />}
            data-testid="header-language-select"
          >
            <span>{locale === 'en' ? 'EN' : '中文'}</span>
            <DownOutlined style={{ fontSize: 11, opacity: 0.65 }} />
          </HeaderAction>
        </Dropdown>
        <span className="app-header-divider" aria-hidden="true" />
        <Tooltip
          placement="bottomRight"
          title={
            connectedSummary
              ? tr(`当前站点：${connectedSummary}（点击修改连接或令牌）`, `Connected: ${connectedSummary} (click to configure)`)
              : tr('点击配置 New API 服务器地址与管理员令牌', 'Click to configure New API server URL and admin token')
          }
        >
          <button
            type="button"
            className={styles.siteGatewayBtn}
            data-connected={activeInstance ? 'true' : 'false'}
            onClick={openSiteModal}
            aria-label={tr('站点设置', 'Site Settings')}
            data-testid="header-site-settings"
            data-tour="site-settings-btn"
          >
            <span className={styles.siteGatewaySurface} aria-hidden="true" />
            <span className={styles.beaconWrap} aria-hidden="true">
              <span className={styles.beaconDot} />
              <span className={styles.beaconRing} />
            </span>
            <span className={styles.gatewayIcon} aria-hidden="true">
              <CloudServerOutlined />
            </span>
            <span className={styles.gatewayLabel}>{tr('站点设置', 'Site Settings')}</span>
            <span className={styles.gatewayStateBadge}>
              {activeInstance ? tr('已连接', 'Online') : tr('待接入', 'Setup')}
            </span>
          </button>
        </Tooltip>
        {auth?.auth_enabled && auth.authenticated && (
          <Dropdown
            trigger={['click']}
            placement="bottomRight"
            menu={{
              items: [
                ...(auth.env_managed
                  ? []
                  : [
                      {
                        key: 'password',
                        icon: <KeyOutlined />,
                        label: tr('修改管理员密码', 'Change Password'),
                      },
                    ]),
                {
                  key: 'logout',
                  danger: true,
                  icon: <LogoutOutlined />,
                  label: tr('退出登录', 'Sign Out'),
                },
              ],
              onClick: ({ key }) => {
                if (key === 'password') {
                  setCurrPwd('');
                  setNextPwd('');
                  setConfirmPwd('');
                  setPwdModalOpen(true);
                } else if (key === 'logout') {
                  void handleLogout();
                }
              },
            }}
          >
            <HeaderAction
              label={tr(`当前管理员：${auth.username || 'admin'}`, `Admin: ${auth.username || 'admin'}`)}
              tooltip={false}
              icon={<UserOutlined />}
              data-testid="header-admin-menu"
            >
              <span>{auth.username || 'admin'}</span>
              <DownOutlined style={{ fontSize: 11, opacity: 0.65 }} />
            </HeaderAction>
          </Dropdown>
        )}
      </div>

      <Modal
        open={siteModalOpen}
        title={tr('站点设置', 'Site Settings')}
        width={520}
        onCancel={() => setSiteModalOpen(false)}
        footer={
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: activeInstance ? 'space-between' : 'flex-end',
              gap: 8,
              width: '100%',
            }}
          >
            {activeInstance && (
              <ConfirmAction
                title={tr(
                  '确认断开当前 New API 站点连接？',
                  'Disconnect the current New API site connection?',
                )}
                confirmLabel={tr('断开站点', 'Disconnect')}
                isDanger
                onConfirm={() => void handleDisconnectSite()}
              >
                <Button danger icon={<DeleteOutlined />}>
                  {tr('断开站点', 'Disconnect')}
                </Button>
              </ConfirmAction>
            )}
            <Space>
              <Button onClick={() => setSiteModalOpen(false)}>{tr('取消', 'Cancel')}</Button>
              {activeInstance && (
                <Button
                  icon={<ApiOutlined />}
                  loading={probing}
                  onClick={() => void handleProbeSite()}
                >
                  {tr('测试连接', 'Test Connection')}
                </Button>
              )}
              <Button type="primary" loading={saving} onClick={() => void handleSaveSite()}>
                {activeInstance ? tr('保存设置', 'Save Settings') : tr('保存并连接', 'Save & Connect')}
              </Button>
            </Space>
          </div>
        }
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14, paddingTop: 8 }}>
          {activeInstance && (
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 10,
                padding: '8px 12px',
                background: 'var(--surface)',
                border: '1px solid var(--border)',
                borderRadius: 'var(--radius-sm)',
                fontSize: 'var(--text-xs)',
              }}
            >
              <StatusLabel tone="success">{tr('已连接', 'Connected')}</StatusLabel>
              <span
                style={{
                  color: 'var(--fg-2)',
                  fontFamily: 'var(--font-mono)',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {activeInstance.data.base_url}
              </span>
            </div>
          )}

          <div>
            <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {tr('服务器地址', 'Server Address')}
            </div>
            <Input
              placeholder={tr(
                '例如 http://192.168.1.10:3000 或 https://api.example.com',
                'e.g. http://192.168.1.10:3000 or https://api.example.com',
              )}
              value={instUrl}
              onChange={(e) => setInstUrl(e.target.value)}
            />
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 140px', gap: 12 }}>
            <div>
              <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
                {tr('站点名称 (选填)', 'Site Name (Optional)')}
              </div>
              <Input
                placeholder={tr('例如：生产主站（留空默认用域名）', 'e.g. Main Site (defaults to host)')}
                value={instName}
                onChange={(e) => setInstName(e.target.value)}
              />
            </div>
            <div>
              <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
                {tr('管理员 User ID', 'Admin User ID')}
              </div>
              <InputNumber
                style={{ width: '100%' }}
                min={1}
                value={instUserId}
                onChange={(v) => setInstUserId(Number(v) || 1)}
              />
            </div>
          </div>

          <div>
            <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {activeInstance?.data.admin_secret_ref
                ? tr(
                    '管理员授权令牌 (已配置，留空保持原令牌不变)',
                    'Admin Access Token (configured; leave blank to keep existing)',
                  )
                : tr('管理员授权令牌', 'Admin Access Token')}
            </div>
            <Input.Password
              placeholder={
                activeInstance?.data.admin_secret_ref
                  ? tr('如需更换请输入新的系统访问令牌', 'Enter a new system access token to replace')
                  : tr('输入 New API 系统访问令牌', 'Enter New API system access token')
              }
              value={instAdminToken}
              onChange={(e) => setInstAdminToken(e.target.value)}
            />
          </div>

          <div>
            <div
              style={{
                marginBottom: 4,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 8,
                color: 'var(--fg-2)',
                fontSize: 'var(--text-sm)',
              }}
            >
              <span>
                {activeInstance?.data.inference_secret_ref
                  ? tr(
                      '站点推理 Key (选填，已配置，留空保持不变)',
                      'Site Inference Key (optional, configured; leave blank to keep)',
                    )
                  : tr(
                      '站点推理 Key (选填，供智能体调用 /v1，非渠道上游 Key)',
                      'Site Inference Key (optional, for /v1 Agent calls; not channel key)',
                    )}
              </span>
              {activeInstance?.data.admin_secret_ref && (
                <Button
                  type="link"
                  size="small"
                  style={{ padding: 0, height: 'auto', fontSize: 'var(--text-xs)' }}
                  loading={provisioningKey}
                  onClick={() => void handleAutoProvisionInferenceKey()}
                >
                  {tr('自动创建 PriceMap 推理 Key', 'Auto-Create PriceMap Key')}
                </Button>
              )}
            </div>
            <Input.Password
              placeholder={tr('例如 sk-...（未填可在智能体发送时弹窗补充或自动创建）', 'e.g. sk-... (can also be added or auto-created when sending in Agent)')}
              value={instInferenceToken}
              onChange={(e) => setInstInferenceToken(e.target.value)}
            />
          </div>

          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              paddingTop: 2,
            }}
          >
            <span style={{ color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {tr('兼容旧版 New API 写回接口', 'Legacy New API writeback compatibility')}
            </span>
            <Switch checked={instLegacyWrites} onChange={setInstLegacyWrites} />
          </div>
        </div>
      </Modal>

      <Modal
        open={pwdModalOpen}
        title={tr('修改管理员密码', 'Change Administrator Password')}
        width={420}
        onCancel={() => setPwdModalOpen(false)}
        onOk={() => void handleUpdatePassword()}
        confirmLoading={updatingPwd}
        okText={tr('保存新密码', 'Update Password')}
        cancelText={tr('取消', 'Cancel')}
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14, paddingTop: 8 }}>
          <div>
            <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {tr('当前密码', 'Current Password')}
            </div>
            <Input.Password
              value={currPwd}
              onChange={(e) => setCurrPwd(e.target.value)}
              placeholder={tr('输入当前管理员密码', 'Enter current password')}
            />
          </div>
          <div>
            <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {tr('新密码', 'New Password')}
            </div>
            <Input.Password
              value={nextPwd}
              onChange={(e) => setNextPwd(e.target.value)}
              placeholder={tr('至少 6 位字符', 'At least 6 characters')}
            />
          </div>
          <div>
            <div style={{ marginBottom: 4, color: 'var(--fg-2)', fontSize: 'var(--text-sm)' }}>
              {tr('确认新密码', 'Confirm New Password')}
            </div>
            <Input.Password
              value={confirmPwd}
              onChange={(e) => setConfirmPwd(e.target.value)}
              placeholder={tr('再次输入新密码', 'Re-enter new password')}
            />
          </div>
        </div>
      </Modal>
    </>
  );
};
