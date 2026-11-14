import React from 'react';
import { useNavigate } from 'react-router-dom';
import { Button, Segmented, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  ArrowRightOutlined,
  SyncOutlined,
} from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import {
  CopyButton,
  EmptyState,
  PageHeader,
  SearchInput,
  StatTiles,
  Tag,
  Toolbar,
  type StatTile,
} from '../../components/common';
import { LoadFailure, useToast } from '../../components/feedback';
import { useI18n } from '../../i18n';
import { resolveVendorMeta } from '../../utils/decimalPricing';
import {
  buildOutboundModelSummary,
  type OutboundModelRow,
} from './modelMatching';
import { useSiteModels } from './useSiteModels';
import styles from './ModelsPage.module.css';

type OutboundSortMode = 'name' | 'vendor';
type ResultFilter = 'all' | 'multi' | 'single' | 'disabled_only';

export function MappingResultsPage() {
  const { locale, isEn, tr } = useI18n();
  const site = useSiteModels();
  const toast = useToast();
  const navigate = useNavigate();

  const [sortMode, setSortMode] = React.useState<OutboundSortMode>('name');
  const [filterMode, setFilterMode] = React.useState<ResultFilter>('all');
  const [search, setSearch] = React.useState('');

  const allOutboundRows = React.useMemo(
    () =>
      buildOutboundModelSummary(site.routes, {}, sortMode).map((row) => {
        const vendor = resolveVendorMeta(undefined, row.outboundModel, locale);
        return {
          ...row,
          vendorName: vendor.name,
          targets: row.targets.map((t) =>
            t.channelName === `渠道 #${t.channelId}` || t.channelName === `Channel #${t.channelId}`
              ? { ...t, channelName: tr(`渠道 #${t.channelId}`, `Channel #${t.channelId}`) }
              : t,
          ),
        };
      }),
    [site.routes, sortMode, locale, tr],
  );

  const multiChannelCount = React.useMemo(
    () => allOutboundRows.filter((r) => r.targets.length > 1).length,
    [allOutboundRows],
  );
  const singleChannelCount = React.useMemo(
    () => allOutboundRows.filter((r) => r.targets.length === 1).length,
    [allOutboundRows],
  );
  const disabledOnlyCount = React.useMemo(
    () => allOutboundRows.filter((r) => r.enabledChannelCount === 0).length,
    [allOutboundRows],
  );

  const filteredRows = React.useMemo(() => {
    const q = search.trim().toLowerCase();
    return allOutboundRows.filter((row) => {
      if (filterMode === 'multi' && row.targets.length <= 1) return false;
      if (filterMode === 'single' && row.targets.length !== 1) return false;
      if (filterMode === 'disabled_only' && row.enabledChannelCount > 0) return false;

      if (!q) return true;
      if (
        row.outboundModel.toLowerCase().includes(q) ||
        row.vendorName.toLowerCase().includes(q)
      ) {
        return true;
      }
      return row.targets.some(
        (t) =>
          t.channelName.toLowerCase().includes(q) ||
          t.upstreamModel.toLowerCase().includes(q),
      );
    });
  }, [allOutboundRows, filterMode, search]);

  const statTiles = React.useMemo<StatTile<ResultFilter>[]>(
    () => [
      {
        key: 'all',
        label: tr('站点出站模型总数', 'Total Outbound Models'),
        count: allOutboundRows.length,
        tone: 'accent',
        hint: tr(
          `由 ${site.channels.length} 个渠道聚合出站`,
          `Aggregated from ${site.channels.length} channel(s)`,
        ),
      },
      {
        key: 'multi',
        label: tr('多渠道映射聚合', 'Multi-Channel Aggregated'),
        count: multiChannelCount,
        tone: multiChannelCount > 0 ? 'success' : 'neutral',
        hint: tr('同一出站模型关联多个上游渠道', 'Served by multiple upstream channels'),
      },
      {
        key: 'single',
        label: tr('单渠道直供', 'Single-Channel'),
        count: singleChannelCount,
        tone: 'neutral',
        hint: tr('由单一渠道提供上游服务', 'Served by a single upstream channel'),
      },
      {
        key: 'disabled_only',
        label: tr('仅未启用渠道', 'Disabled Channels Only'),
        count: disabledOnlyCount,
        tone: disabledOnlyCount > 0 ? 'warn' : 'neutral',
        hint:
          disabledOnlyCount > 0
            ? tr('对应渠道当前均处于未启用状态', 'All backing channels are currently disabled')
            : tr('所有出站模型均有可用渠道', 'Every outbound model has an enabled channel'),
      },
    ],
    [
      allOutboundRows.length,
      site.channels.length,
      multiChannelCount,
      singleChannelCount,
      disabledOnlyCount,
      tr,
    ],
  );

  const columns = React.useMemo<ColumnsType<OutboundModelRow>>(
    () => [
      {
        title: tr('站点出站模型', 'Outbound Model'),
        key: 'outbound',
        width: '28%',
        render: (_, row) => (
          <div className={styles['outbound-model-info']}>
            <div className={styles['outbound-model-name-row']}>
              <Tooltip title={row.outboundModel} placement="topLeft">
                <span className={styles['outbound-model-name']}>{row.outboundModel}</span>
              </Tooltip>
              <CopyButton
                text={row.outboundModel}
                label={tr('复制出站模型名', 'Copy outbound model name')}
              />
            </div>
            <div className={styles['outbound-model-meta']}>
              <span className={styles['vendor-capsule']}>
                <LobeIcon name={row.vendorKey} modelId={row.outboundModel} size={13} />
                <span>{row.vendorName}</span>
              </span>
              <span>
                {tr(`共 ${row.targets.length} 个渠道映射`, `${row.targets.length} channel route(s)`)}
                {row.enabledChannelCount < row.targets.length
                  ? tr(
                      `（${row.enabledChannelCount} 个已启用）`,
                      ` (${row.enabledChannelCount} enabled)`,
                    )
                  : ''}
              </span>
            </div>
          </div>
        ),
      },
      {
        title: tr('映射渠道与渠道上游模型', 'Mapped Channels & Upstream Models'),
        key: 'targets',
        render: (_, row) => (
          <div className={styles['target-lines']}>
            {row.targets.map((t) => (
              <div key={t.offeringId} className={styles['target-line']}>
                <span className={styles['target-channel-badge']}>
                  <LobeIcon name={t.channelName} size={16} />
                  <span>{t.channelName}</span>
                  <span className={styles['channel-id']}>#{t.channelId}</span>
                  {!t.channelEnabled && (
                    <Tag tone="warn" size="small">
                      {tr('未启用', 'Disabled')}
                    </Tag>
                  )}
                </span>
                <span className={styles['target-arrow']}>→</span>
                <Tooltip title={t.upstreamModel} placement="topLeft">
                  <span className={styles['target-upstream']}>{t.upstreamModel}</span>
                </Tooltip>
                <CopyButton
                  text={t.upstreamModel}
                  label={tr('复制渠道上游模型名', 'Copy upstream model name')}
                />
              </div>
            ))}
          </div>
        ),
      },
    ],
    [tr],
  );

  return (
    <div className={`terminal-page ${styles['site-page']}`}>
      <PageHeader
        headingLevel={1}
        title={tr('映射结果', 'Mapping Summary')}
        subtitle={tr(
          '汇总当前站点对外提供的出站模型及其上游渠道映射关系',
          'Summary of all outbound models exposed by the site and their upstream channel routes',
        )}
        extra={
          <>
            <Button
              icon={<SyncOutlined spin={site.syncing} />}
              loading={site.syncing}
              disabled={!site.instance}
              onClick={() =>
                void site
                  .sync()
                  .then(() =>
                    toast.success(tr('已同步最新站点映射结果', 'Synced latest site mapping summary')),
                  )
                  .catch((error) => toast.error(tr('同步失败', 'Sync failed'), { error }))
              }
            >
              {tr('同步站点模型', 'Sync Site Models')}
            </Button>
            <Button type="primary" onClick={() => navigate('/changes')}>
              {tr('设置模型价格', 'Configure Pricing')} <ArrowRightOutlined />
            </Button>
          </>
        }
      />

      {site.error ? (
        <LoadFailure
          title={tr('读取映射结果失败', 'Failed to load mapping summary')}
          error={site.error}
          onRetry={() => void site.refresh()}
        />
      ) : !site.instance && !site.loading ? (
        <EmptyState
          title={tr('尚未连接 New API 站点', 'No New API Site Connected')}
          description={tr(
            '请先连接并同步你的 New API 站点，随后即可查看站点出站模型映射结果。',
            'Connect and sync your New API site first to inspect outbound model mapping results.',
          )}
        >
          <Button type="primary" onClick={() => navigate('/instances')}>
            {tr('前往连接站点', 'Connect Site')}
          </Button>
        </EmptyState>
      ) : (
        <div className={styles['workbench']}>
          <StatTiles
            tiles={statTiles}
            selected={filterMode}
            onSelect={setFilterMode}
            ariaLabel={tr('映射结果统计', 'Mapping summary statistics')}
          />

          <section className={styles['section-card']}>
            <Toolbar className={styles['toolbar']}>
              <div className={styles['toolbar-left']}>
                <SearchInput
                  className={styles['search']}
                  value={search}
                  onChange={setSearch}
                  label={tr('搜索出站模型或渠道', 'Search outbound models or channels')}
                  placeholder={tr(
                    '搜索出站模型、厂商、渠道或上游模型...',
                    'Search outbound model, vendor, channel, or upstream model...',
                  )}
                />
                <Segmented<OutboundSortMode>
                  value={sortMode}
                  onChange={setSortMode}
                  options={[
                    { label: tr('按模型名称排序', 'Sort by Model Name'), value: 'name' },
                    { label: tr('按厂商排序', 'Sort by Vendor'), value: 'vendor' },
                  ]}
                />
              </div>
              <div className={styles['toolbar-right']}>
                <span style={{ fontSize: 13, color: 'var(--muted)' }}>
                  {isEn ? (
                    <>
                      Showing{' '}
                      <strong style={{ color: 'var(--fg)' }}>{filteredRows.length}</strong> /{' '}
                      {allOutboundRows.length} outbound models
                    </>
                  ) : (
                    <>
                      显示 <strong style={{ color: 'var(--fg)' }}>{filteredRows.length}</strong> /{' '}
                      {allOutboundRows.length} 个出站模型
                    </>
                  )}
                </span>
              </div>
            </Toolbar>

            <Table<OutboundModelRow>
              className="data-table"
              tableLayout="fixed"
              rowKey="outboundModel"
              columns={columns}
              dataSource={filteredRows}
              loading={site.loading}
              pagination={{
                pageSize: 20,
                showSizeChanger: true,
                pageSizeOptions: ['15', '20', '50', '100'],
                showTotal: (total, range) =>
                  tr(
                    `显示 ${range[0]}-${range[1]} / 共 ${total} 个出站模型`,
                    `${range[0]}-${range[1]} of ${total} outbound models`,
                  ),
              }}
              locale={{
                emptyText: tr(
                  '没有符合筛选条件的出站模型',
                  'No outbound models match the current filters',
                ),
              }}
            />
          </section>
        </div>
      )}
    </div>
  );
}

export default MappingResultsPage;
