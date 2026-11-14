import React from 'react';
import type { MenuProps } from 'antd';
import {
  CloudServerOutlined,
  BlockOutlined,
  GlobalOutlined,
  HistoryOutlined,
  NodeIndexOutlined,
  SwapOutlined,
  RobotOutlined,
  TableOutlined,
} from '../icons';
import type { Locale } from '../../i18n';

export type NavItemKey =
  | '/instances'
  | '/sources'
  | '/pricing'
  | '/models'
  | '/mapping-results'
  | '/changes'
  | '/agent'
  | '/records';

export type NavGroupKey = 'gateway' | 'pricing' | 'operate';

export interface NavItemConfig {
  key: NavItemKey;
  label: string;
  description: string;
  icon: React.ReactElement;
}

export interface NavGroupConfig {
  key: NavGroupKey;
  label: string;
  children: NavItemConfig[];
}

export function getNavGroups(locale: Locale = 'zh'): NavGroupConfig[] {
  const en = locale === 'en';
  return [
    {
      key: 'pricing',
      label: en ? 'Pricing & Sources' : '定价与来源',
      children: [
        {
          key: '/sources',
          label: en ? 'Official Sources' : '官方价格源',
          description: en
            ? 'Fetch official model pricing from mainstream vendors'
            : '按主流厂商顺序获取官方模型价格',
          icon: <GlobalOutlined />,
        },
        {
          key: '/pricing',
          label: en ? 'Official Models' : '官方模型列表',
          description: en
            ? 'Browse identified official model prices, ratios, and tier details'
            : '浏览全量已识别的官方模型价格、倍率与费率详情',
          icon: <TableOutlined />,
        },
      ],
    },
    {
      key: 'gateway',
      label: en ? 'Gateway Integration' : '网关接入',
      children: [
        {
          key: '/instances',
          label: en ? 'Sites & Channels' : '站点与渠道',
          description: en
            ? 'Connect your New API instance and synchronize channels'
            : '连接当前 New API 站点并同步渠道',
          icon: <CloudServerOutlined />,
        },
        {
          key: '/models',
          label: en ? 'Model Mapping' : '站点模型与映射',
          description: en
            ? 'Manage channel upstream models and site mappings by channel, letter, or vendor'
            : '按渠道、首字母或厂商管理渠道上游模型与站点映射',
          icon: <BlockOutlined />,
        },
        {
          key: '/mapping-results',
          label: en ? 'Mapping Summary' : '映射结果',
          description: en
            ? 'Inspect outbound models and all aggregated channels & upstream targets'
            : '汇总站点出站模型及其映射的所有渠道与上游模型',
          icon: <NodeIndexOutlined />,
        },
        {
          key: '/changes',
          label: en ? 'Price Writeback' : '倍率写回',
          description: en
            ? 'Compare reference prices, configure time-of-use rates, and write back to site'
            : '按站点出站模型对比参考价格、设置分时价格并写回站点',
          icon: <SwapOutlined />,
        },
      ],
    },
    {
      key: 'operate',
      label: en ? 'AI Workbench' : '智能工作台',
      children: [
        {
          key: '/agent',
          label: en ? 'Agent' : '智能体',
          description: en
            ? 'Connect synced New API models and manage pricing data conversationally'
            : '联动已同步的 New API 模型并对话操控内部数据',
          icon: <RobotOutlined />,
        },
        {
          key: '/records',
          label: en ? 'Request Logs' : '请求记录',
          description: en
            ? 'Inspect AI model request logs, token usage, latency, and cache hit rates'
            : '查看智能体请求记录、Token 消耗、耗时与缓存命中率',
          icon: <HistoryOutlined />,
        },
      ],
    },
  ];
}

export const NAV_GROUPS: NavGroupConfig[] = getNavGroups('zh');
export const NAV_ITEMS: NavItemConfig[] = NAV_GROUPS.flatMap((group) => group.children);

export function resolveSelectedMenuKey(pathname: string): NavItemKey {
  if (pathname === '/site-models' || pathname.startsWith('/site-models/')) {
    return '/models';
  }
  if (pathname === '/usage/events' || pathname.startsWith('/usage/events/')) {
    return '/records';
  }
  const matched = NAV_ITEMS.find(
    (item) => pathname === item.key || pathname.startsWith(`${item.key}/`),
  );
  return matched?.key || '/instances';
}

export function resolveActiveNavItem(pathname: string, locale: Locale = 'zh'): NavItemConfig {
  const key = resolveSelectedMenuKey(pathname);
  const items = getNavGroups(locale).flatMap((g) => g.children);
  return items.find((item) => item.key === key) || items[0];
}

export function resolveActiveGroup(pathname: string, locale: Locale = 'zh'): NavGroupConfig {
  const key = resolveSelectedMenuKey(pathname);
  const groups = getNavGroups(locale);
  return (
    groups.find((group) => group.children.some((item) => item.key === key)) ||
    groups[0]
  );
}

export function buildMenuItems(options: {
  collapsed: boolean;
  locale?: Locale;
  onNavigate: (key: NavItemKey) => void;
}): MenuProps['items'] {
  const { collapsed, locale = 'zh', onNavigate } = options;
  const groups = getNavGroups(locale);
  const items = groups.flatMap((group) => group.children);

  const toLeafItem = (item: NavItemConfig) => ({
    key: item.key,
    icon: item.icon,
    label: <span data-tour-nav={item.key.replace(/^\//, '')}>{item.label}</span>,
    title: collapsed ? item.label : undefined,
    onClick: () => onNavigate(item.key),
  });

  if (collapsed) {
    return items.map(toLeafItem);
  }

  return groups.map((group) => ({
    type: 'group' as const,
    key: group.key,
    label: group.label,
    children: group.children.map(toLeafItem),
  }));
}
