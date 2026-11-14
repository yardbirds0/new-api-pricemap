import React from 'react';
import { Layout, Menu, Button, Tooltip, Breadcrumb } from 'antd';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import { useQuery, useQueryClient, useIsFetching } from '@tanstack/react-query';
import { MenuFoldOutlined, MenuUnfoldOutlined } from '../icons';
import { api } from '../../services/api';
import { useI18n } from '../../i18n';
import { BrandArtwork } from './BrandArtwork';
import { HeaderNav } from './HeaderNav';
import { OnboardingTour } from './OnboardingTour';
import { StatusLabel } from './StatusLabel';
import {
  buildMenuItems,
  resolveActiveGroup,
  resolveActiveNavItem,
  resolveSelectedMenuKey,
  type NavItemKey,
} from './navigation';

const { Sider, Content } = Layout;

const WORKSPACE_ROUTES = new Set(['/agent']);

export const AppLayout: React.FC = () => {
  const { locale, tr } = useI18n();

  React.useEffect(() => {
    document.title = 'PriceMap';
    let iconLink = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (!iconLink) {
      iconLink = document.createElement('link');
      iconLink.rel = 'icon';
      document.head.appendChild(iconLink);
    }
    iconLink.type = 'image/svg+xml';
    iconLink.href = '/favicon.svg?v=3';
  }, []);

  const [collapsed, setCollapsed] = React.useState(() =>
    window.matchMedia('(max-width: 900px)').matches,
  );
  React.useEffect(() => {
    const media = window.matchMedia('(max-width: 900px)');
    const resize = (event: MediaQueryListEvent) => setCollapsed(event.matches);
    media.addEventListener('change', resize);
    return () => media.removeEventListener('change', resize);
  }, []);
  const navigate = useNavigate();
  const location = useLocation();
  const queryClient = useQueryClient();
  const isFetchingCount = useIsFetching();

  const { data: health, isError: healthError } = useQuery({
    queryKey: ['healthz'],
    queryFn: () => api.checkHealth(),
    refetchInterval: 15000,
    retry: 1,
  });

  const { data: instancesResp } = useQuery({
    queryKey: ['instances'],
    queryFn: () => api.listResources('instances'),
    staleTime: 15000,
  });

  const selectedKey = resolveSelectedMenuKey(location.pathname);
  const activeItem = resolveActiveNavItem(location.pathname, locale);
  const activeGroup = resolveActiveGroup(location.pathname, locale);
  const isWorkspaceRoute = WORKSPACE_ROUTES.has(selectedKey);

  const handleNavigate = React.useCallback(
    (key: NavItemKey) => {
      navigate(key);
    },
    [navigate],
  );

  const menuItems = React.useMemo(
    () =>
      buildMenuItems({
        collapsed,
        locale,
        onNavigate: handleNavigate,
      }),
    [collapsed, locale, handleNavigate],
  );

  const handleRefreshAll = React.useCallback(() => {
    void queryClient.invalidateQueries();
  }, [queryClient]);

  const handleEnsureSidebarExpanded = React.useCallback(() => {
    if (window.innerWidth > 900) {
      setCollapsed(false);
    }
  }, []);

  const isConnected = Boolean(health?.status === 'ok') && !healthError;
  const activeInstance = instancesResp?.items?.[0];
  const instanceName = activeInstance
    ? String(activeInstance.data.name || activeInstance.data.base_url || activeInstance.id)
    : null;

  return (
    <Layout
      className="app-shell"
      style={{ '--sider-width': collapsed ? '58px' : '236px' } as React.CSSProperties}
    >
      <Sider
        trigger={null}
        collapsible
        collapsed={collapsed}
        width={236}
        collapsedWidth={58}
        className="app-sider"
        theme="dark"
      >
        {collapsed ? (
          <div
            className="app-brand app-brand-collapsed"
            onClick={() => setCollapsed(false)}
            role="button"
            tabIndex={0}
            aria-label={tr('展开侧栏', 'Expand sidebar')}
          >
            <BrandArtwork shape="mark" height={22} />
          </div>
        ) : (
          <div
            className="app-brand"
            onClick={() => navigate('/instances')}
            role="button"
            tabIndex={0}
            aria-label="PriceMap"
          >
            <BrandArtwork shape="wordmark" height={22} className="app-brand-logo" />
          </div>
        )}

        <div className="app-sider-scroll" style={{ overflowY: 'auto' }}>
          <div className="app-sider-viewport">
            <Menu
              mode="inline"
              theme="dark"
              selectedKeys={[selectedKey]}
              items={menuItems}
              className="app-menu"
              inlineCollapsed={false}
            />
          </div>
        </div>

        <div
          style={{
            padding: collapsed ? '12px 0' : '12px 18px',
            borderTop: '1px solid var(--border)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: collapsed ? 'center' : 'space-between',
            gap: 8,
            minHeight: 48,
          }}
        >
          {collapsed ? (
            <Tooltip
              placement="right"
              title={
                isConnected
                  ? instanceName
                    ? tr(`在线 · 已连接 ${instanceName}`, `Online · Connected to ${instanceName}`)
                    : tr('服务在线 · 未连接站点', 'Online · No site connected')
                  : tr('服务离线', 'Service offline')
              }
            >
              <span style={{ display: 'inline-flex', cursor: 'pointer' }}>
                <StatusLabel tone={isConnected ? 'success' : 'danger'}>{''}</StatusLabel>
              </span>
            </Tooltip>
          ) : (
            <>
              <StatusLabel tone={isConnected ? 'success' : 'danger'}>
                {isConnected ? tr('服务在线', 'Online') : tr('服务离线', 'Offline')}
              </StatusLabel>
              <span
                style={{
                  fontSize: 'var(--text-xs)',
                  color: 'var(--muted)',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                  maxWidth: 118,
                }}
                title={instanceName || tr('未连接站点', 'No site')}
              >
                {instanceName || tr('未连接站点', 'No site')}
              </span>
            </>
          )}
        </div>
      </Sider>

      <Layout className="app-body">
        <header className="app-header">
          <div className="app-header-left">
            <Tooltip title={collapsed ? tr('展开侧栏', 'Expand sidebar') : tr('收起侧栏', 'Collapse sidebar')}>
              <Button
                type="text"
                aria-label={collapsed ? tr('展开侧栏', 'Expand sidebar') : tr('收起侧栏', 'Collapse sidebar')}
                icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                onClick={() => setCollapsed(!collapsed)}
              />
            </Tooltip>
            <Breadcrumb
              className="app-breadcrumb"
              items={[
                { title: activeGroup.label },
                {
                  title: <span className="app-breadcrumb-current">{activeItem.label}</span>,
                },
              ]}
            />
          </div>
          <HeaderNav
            isRefreshing={isFetchingCount > 0}
            onRefreshAll={handleRefreshAll}
          />
        </header>

        <Content className="app-content" data-scroll-root>
          <div
            key={location.pathname}
            className={`route-transition${isWorkspaceRoute ? ' workspace-route' : ''}`}
          >
            <Outlet />
          </div>
        </Content>
      </Layout>

      <OnboardingTour onEnsureSidebarExpanded={handleEnsureSidebarExpanded} />
    </Layout>
  );
};
