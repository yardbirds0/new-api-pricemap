import React, { createContext, useCallback, useContext, useMemo, useState } from 'react';
import { Input, Modal, Popover, Tooltip } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import clsx from 'clsx';
import { LobeIcon } from '../../components/LobeIcon';
import { useI18n, type Locale } from '../../i18n';
import type { PriceData, Resource, SitePricingSnapshot } from '../../types/api';
import { siteEntryToPresentation } from '../../utils/billingExpr';
import { formatCleanRate, resolveVendorMeta } from '../../utils/decimalPricing';
import {
  resolveChannelSummary,
  resolveSourceLabel,
  type AgentLookupMaps,
  type ChannelSummaryInfo,
} from '../../utils/agentPresentation';
import workspace from '../../components/workspace/Workspace.module.css';
import styles from './AgentEntityLinks.module.css';

/* ── Context & Modal State ─────────────────────────────────────────────────── */

interface AgentInteractiveContextValue {
  lookups?: AgentLookupMaps;
  sitePricing?: SitePricingSnapshot | null;
  siteName?: string;
  openChannelModal: (channelId: string, highlightModel?: string) => void;
}

const AgentInteractiveContext = createContext<AgentInteractiveContextValue>({
  openChannelModal: () => undefined,
});

export function useAgentInteractive(): AgentInteractiveContextValue {
  return useContext(AgentInteractiveContext);
}

export function AgentInteractiveProvider({
  lookups,
  sitePricing,
  siteName,
  children,
}: {
  lookups?: AgentLookupMaps;
  sitePricing?: SitePricingSnapshot | null;
  siteName?: string;
  children: React.ReactNode;
}) {
  const [modalState, setModalState] = useState<{
    open: boolean;
    channelId: string;
    highlightModel?: string;
  }>({ open: false, channelId: '' });

  const openChannelModal = useCallback((channelId: string, highlightModel?: string) => {
    if (!channelId) return;
    setModalState({ open: true, channelId, highlightModel });
  }, []);

  const closeModal = useCallback(() => {
    setModalState((prev) => ({ ...prev, open: false }));
  }, []);

  const ctxVal = useMemo<AgentInteractiveContextValue>(
    () => ({ lookups, sitePricing, siteName, openChannelModal }),
    [lookups, sitePricing, siteName, openChannelModal],
  );

  return (
    <AgentInteractiveContext.Provider value={ctxVal}>
      {children}
      <ChannelModelsModal
        open={modalState.open}
        channelId={modalState.channelId}
        highlightModel={modalState.highlightModel}
        lookups={lookups}
        sitePricing={sitePricing}
        siteName={siteName}
        onSelectChannel={(cid) => setModalState({ open: true, channelId: cid, highlightModel: undefined })}
        onClose={closeModal}
      />
    </AgentInteractiveContext.Provider>
  );
}

/* ── Window Slicer (Max 5 Items + Target Highlight + Ellipsis) ─────────────── */

function pickWindowWithTarget<T>(
  items: readonly T[],
  targetIndex: number,
  maxVisible = 5,
): {
  visible: T[];
  leadingHidden: number;
  trailingHidden: number;
} {
  if (items.length <= maxVisible) {
    return { visible: [...items], leadingHidden: 0, trailingHidden: 0 };
  }
  const safeIdx = targetIndex >= 0 && targetIndex < items.length ? targetIndex : 0;
  const half = Math.floor(maxVisible / 2);
  let start = safeIdx - half;
  if (start < 0) start = 0;
  if (start + maxVisible > items.length) {
    start = items.length - maxVisible;
  }
  return {
    visible: items.slice(start, start + maxVisible),
    leadingHidden: start,
    trailingHidden: items.length - (start + maxVisible),
  };
}

function formatFourDimValue(raw: string | null | undefined, prefix = '$'): string {
  if (raw === undefined || raw === null) return '—';
  const trimmed = String(raw).trim();
  if (!trimmed || trimmed === '—' || trimmed === '-') return '—';
  const stripped = trimmed.replace(/^[$¥￥]\s*/, '');
  const cleaned = formatCleanRate(stripped, 4);
  if (cleaned === '—') return trimmed;
  return prefix ? `${prefix}${cleaned}` : cleaned;
}

/* ── Inline Channel Hyperlink + 5-Channel Highlight Tooltip ────────────────── */

export function ChannelInlineLink({
  rawText,
  variant = 'chip',
  className,
}: {
  rawText: string;
  variant?: 'chip' | 'inline';
  className?: string;
}) {
  const { tr } = useI18n();
  const { lookups, openChannelModal } = useAgentInteractive();
  const channel = useMemo(() => resolveChannelSummary(rawText, lookups), [rawText, lookups]);

  if (!channel) {
    return (
      <span className={clsx(styles['channel-chip'], variant === 'inline' && styles['channel-chip-inline'], className)}>
        {rawText}
      </span>
    );
  }

  const allChannels = lookups?.channelsList ?? [channel];
  const targetIdx = allChannels.findIndex(
    (c) => c.instanceId === channel.instanceId && c.id === channel.id,
  );
  const win = pickWindowWithTarget(allChannels, targetIdx, 5);

  const popoverContent = (
    <div className={styles['tip-card']}>
      <div className={styles['tip-head']}>
        <div className={styles['tip-title']}>
          <span>{tr('站点全部渠道', 'All Site Channels')}</span>
        </div>
        <span className={styles['tip-count']}>
          {tr(`共 ${allChannels.length} 个渠道`, `${allChannels.length} total`)}
        </span>
      </div>

      <div className={styles['tip-list']}>
        {win.leadingHidden > 0 && (
          <div className={styles['tip-ellipsis']}>
            <span>…</span>
            <span>{tr(`前略 ${win.leadingHidden} 个渠道`, `+ ${win.leadingHidden} earlier...`)}</span>
          </div>
        )}
        {win.visible.map((ch) => {
          const isCurrent = ch.instanceId === channel.instanceId && ch.id === channel.id;
          return (
            <div
              key={`${ch.instanceId}:${ch.id}`}
              className={styles['tip-item']}
              data-highlight={isCurrent ? 'true' : undefined}
              data-clickable="true"
              onClick={(e) => {
                e.stopPropagation();
                openChannelModal(ch.id);
              }}
            >
              <div className={styles['tip-item-main']}>
                <span
                  className={styles['channel-dot']}
                  data-disabled={!ch.enabled ? 'true' : undefined}
                />
                <span className={styles['channel-id-tag']}>#{ch.id}</span>
                <span className={styles['tip-item-name']}>{ch.name}</span>
              </div>
              <div className={styles['tip-item-meta']}>
                {!ch.enabled && <span>{tr('未启用 ·', 'Inactive ·')}</span>}
                <span>
                  {tr(
                    `${ch.models.length} 模型`,
                    `${ch.models.length} model${ch.models.length === 1 ? '' : 's'}`,
                  )}
                </span>
                {isCurrent && (
                  <span className={styles['tip-current-badge']}>{tr('当前', 'Current')}</span>
                )}
              </div>
            </div>
          );
        })}
        {win.trailingHidden > 0 && (
          <div className={styles['tip-ellipsis']}>
            <span>…</span>
            <span>{tr(`另有 ${win.trailingHidden} 个渠道`, `+ ${win.trailingHidden} more...`)}</span>
          </div>
        )}
      </div>

      <div
        className={styles['tip-foot']}
        onClick={(e) => {
          e.stopPropagation();
          openChannelModal(channel.id);
        }}
      >
        <span>
          {tr(
            `点击查看「${channel.name}」全部 ${channel.models.length} 个模型`,
            `View all ${channel.models.length} models in "${channel.name}"`,
          )}
        </span>
        <span>↗</span>
      </div>
    </div>
  );

  return (
    <Popover
      content={popoverContent}
      trigger="hover"
      mouseEnterDelay={0.12}
      mouseLeaveDelay={0.1}
      placement="top"
      arrow={false}
    >
      <button
        type="button"
        className={clsx(
          styles['channel-chip'],
          variant === 'inline' && styles['channel-chip-inline'],
          className,
        )}
        data-disabled={!channel.enabled ? 'true' : undefined}
        onClick={(e) => {
          e.stopPropagation();
          openChannelModal(channel.id);
        }}
      >
        <span
          className={styles['channel-dot']}
          data-disabled={!channel.enabled ? 'true' : undefined}
        />
        <span className={styles['channel-id-tag']}>#{channel.id}</span>
        <span className={styles['channel-chip-name']}>{channel.name}</span>
      </button>
    </Popover>
  );
}

/* ── Inline Model Hyperlink + 5-Model Channel Highlight Tooltip ────────────── */

export function ModelInlineLink({
  modelName,
  vendorSlug,
  channelHint,
  variant = 'table',
  showIcon = true,
}: {
  modelName: string;
  vendorSlug?: string;
  channelHint?: string;
  variant?: 'table' | 'inline';
  showIcon?: boolean;
}) {
  const { locale, tr } = useI18n();
  const { lookups, openChannelModal } = useAgentInteractive();
  const cleanName = modelName.replace(/`/g, '').trim();

  const resolvedChannel = useMemo<ChannelSummaryInfo | undefined>(() => {
    if (!lookups || !cleanName) return undefined;
    if (channelHint) {
      // channelHint may contain multiple channels joined by " · "
      const firstPart = channelHint.split(/\s*[·,，/]\s*/)[0];
      const byHint = resolveChannelSummary(firstPart || channelHint, lookups);
      if (byHint) return byHint;
    }
    const matchingChannels = lookups.channelsByModel.get(cleanName.toLowerCase());
    if (matchingChannels && matchingChannels.length > 0) {
      return matchingChannels[0];
    }
    return undefined;
  }, [lookups, cleanName, channelHint]);

  const vendorKey = useMemo(() => {
    if (vendorSlug) return vendorSlug;
    const meta = resolveVendorMeta(undefined, cleanName);
    return meta.key !== 'other' ? meta.key : cleanName;
  }, [vendorSlug, cleanName]);

  const catalogModel = useMemo(
    () => lookups?.modelBySlug.get(cleanName.toLowerCase()),
    [lookups, cleanName],
  );

  if (!resolvedChannel && !catalogModel) {
    return (
      <span
        className={clsx(
          styles['model-link'],
          variant === 'inline' && styles['model-link-inline'],
        )}
        data-interactive="false"
      >
        {showIcon && (
          <span className={styles['model-link-icon']}>
            <LobeIcon name={vendorKey} modelId={cleanName} size={variant === 'inline' ? 12 : 15} hideIfUnknown />
          </span>
        )}
        <span className={styles['model-link-name']}>{cleanName}</span>
      </span>
    );
  }

  let popoverContent: React.ReactNode;
  if (resolvedChannel) {
    const channelModels = resolvedChannel.models.some(
      (m) => m.toLowerCase() === cleanName.toLowerCase(),
    )
      ? resolvedChannel.models
      : [cleanName, ...resolvedChannel.models];
    const targetIdx = channelModels.findIndex(
      (m) => m.toLowerCase() === cleanName.toLowerCase(),
    );
    const win = pickWindowWithTarget(channelModels, targetIdx, 5);
    const otherChannels = (lookups?.channelsByModel.get(cleanName.toLowerCase()) ?? []).filter(
      (c) => !(c.instanceId === resolvedChannel.instanceId && c.id === resolvedChannel.id),
    );

    popoverContent = (
      <div className={styles['tip-card']}>
        <div className={styles['tip-head']}>
          <div className={styles['tip-title']}>
            <LobeIcon name={resolvedChannel.name} size={14} hideIfUnknown />
            <span>
              #{resolvedChannel.id} {resolvedChannel.name}
            </span>
          </div>
          <span className={styles['tip-count']}>
            {tr(
              `共 ${resolvedChannel.models.length} 个模型`,
              `Channel Models (${resolvedChannel.models.length} total)`,
            )}
          </span>
        </div>

        <div className={styles['tip-list']}>
          {win.leadingHidden > 0 && (
            <div className={styles['tip-ellipsis']}>
              <span>…</span>
              <span>{tr(`前略 ${win.leadingHidden} 个模型`, `+ ${win.leadingHidden} earlier...`)}</span>
            </div>
          )}
          {win.visible.map((mdl) => {
            const isTarget = mdl.toLowerCase() === cleanName.toLowerCase();
            return (
              <div
                key={mdl}
                className={styles['tip-item']}
                data-highlight={isTarget ? 'true' : undefined}
                data-clickable="true"
                onClick={(e) => {
                  e.stopPropagation();
                  openChannelModal(resolvedChannel.id, mdl);
                }}
              >
                <div className={styles['tip-item-main']}>
                  <LobeIcon modelId={mdl} size={13} hideIfUnknown />
                  <span className={styles['tip-item-name']}>{mdl}</span>
                </div>
                <div className={styles['tip-item-meta']}>
                  {isTarget && (
                    <span className={styles['tip-current-badge']}>{tr('当前', 'Current')}</span>
                  )}
                </div>
              </div>
            );
          })}
          {win.trailingHidden > 0 && (
            <div className={styles['tip-ellipsis']}>
              <span>…</span>
              <span>{tr(`另有 ${win.trailingHidden} 个模型`, `+ ${win.trailingHidden} more...`)}</span>
            </div>
          )}
        </div>

        <div
          className={styles['tip-foot']}
          onClick={(e) => {
            e.stopPropagation();
            openChannelModal(resolvedChannel.id, cleanName);
          }}
        >
          <span>
            {tr(
              `点击查看渠道全部模型${otherChannels.length > 0 ? `（另见于 ${otherChannels.length} 个渠道）` : ''}`,
              `View all channel models${otherChannels.length > 0 ? ` (also in ${otherChannels.length} other channel${otherChannels.length === 1 ? '' : 's'})` : ''}`,
            )}
          </span>
          <span>↗</span>
        </div>
      </div>
    );
  } else {
    const pubLabel = resolveSourceLabel(
      catalogModel?.data?.publisher_id || catalogModel?.data?.source_id,
      lookups,
      locale,
    );
    popoverContent = (
      <div className={styles['tip-card']}>
        <div className={styles['tip-head']}>
          <div className={styles['tip-title']}>
            <LobeIcon name={vendorKey} modelId={cleanName} size={14} />
            <span>{cleanName}</span>
          </div>
          <span className={styles['tip-count']}>{tr('标准目录模型', 'Catalog Model')}</span>
        </div>
        <div style={{ color: 'var(--fg-2)', fontSize: 12 }}>
          {tr(
            `模型厂商：${pubLabel || '官方目录'}`,
            `Vendor: ${pubLabel || 'Official Catalog'}`,
          )}
        </div>
      </div>
    );
  }

  return (
    <Popover
      content={popoverContent}
      trigger="hover"
      mouseEnterDelay={0.12}
      mouseLeaveDelay={0.1}
      placement="top"
      arrow={false}
    >
      <button
        type="button"
        className={clsx(
          styles['model-link'],
          variant === 'inline' && styles['model-link-inline'],
        )}
        data-interactive={resolvedChannel ? 'true' : 'false'}
        onClick={(e) => {
          if (!resolvedChannel) return;
          e.stopPropagation();
          openChannelModal(resolvedChannel.id, cleanName);
        }}
      >
        {showIcon && (
          <span className={styles['model-link-icon']}>
            <LobeIcon
              name={vendorKey}
              modelId={cleanName}
              size={variant === 'inline' ? 12 : 15}
            />
          </span>
        )}
        <span className={styles['model-link-name']}>{cleanName}</span>
      </button>
    </Popover>
  );
}

/* ── Channel Models Popup Modal ────────────────────────────────────────────── */

function ChannelModelsModal({
  open,
  channelId,
  highlightModel,
  lookups,
  sitePricing,
  siteName,
  onSelectChannel,
  onClose,
}: {
  open: boolean;
  channelId: string;
  highlightModel?: string;
  lookups?: AgentLookupMaps;
  sitePricing?: SitePricingSnapshot | null;
  siteName?: string;
  onSelectChannel: (channelId: string) => void;
  onClose: () => void;
}) {
  const { isEn, tr } = useI18n();
  const [search, setSearch] = useState('');

  const channel = useMemo(() => {
    if (!lookups || !channelId) return undefined;
    return resolveChannelSummary(channelId, lookups) || lookups.channelsList[0];
  }, [lookups, channelId]);

  const rows = useMemo(() => {
    if (!channel) return [];
    const q = search.trim().toLowerCase();
    return channel.models
      .filter((mdl) => {
        if (!q) return true;
        const meta = channel.modelMetaByLower.get(mdl.toLowerCase());
        return (
          mdl.toLowerCase().includes(q) ||
          Boolean(meta?.officialModelName?.toLowerCase().includes(q)) ||
          Boolean(meta?.upstreamModel?.toLowerCase().includes(q))
        );
      })
      .map((mdl, idx) => {
        const meta = channel.modelMetaByLower.get(mdl.toLowerCase());
        const siteEntry = sitePricing?.models?.[mdl];
        const pres = siteEntry
          ? siteEntryToPresentation(siteEntry)
          : ({ kind: 'unpriced', tiers: [] } as const);
        const tier = pres.tiers[0];
        const isHighlighted =
          Boolean(highlightModel) && mdl.toLowerCase() === highlightModel!.toLowerCase();
        return {
          index: idx + 1,
          modelName: mdl,
          meta,
          pres,
          inputText: tier ? formatFourDimValue(tier.inputUsd, '$') : '—',
          outputText: tier ? formatFourDimValue(tier.outputUsd, '$') : '—',
          cacheReadText: tier ? formatFourDimValue(tier.cacheReadUsd, '$') : '—',
          cacheWriteText: tier ? formatFourDimValue(tier.cacheWriteUsd, '$') : '—',
          isTiered: pres.kind === 'tiered',
          isPriced: pres.kind !== 'unpriced',
          isHighlighted,
        };
      });
  }, [channel, search, sitePricing, highlightModel]);

  const stats = useMemo(() => {
    if (!channel) return { total: 0, mapped: 0, priced: 0 };
    let mapped = 0;
    let priced = 0;
    for (const mdl of channel.models) {
      const meta = channel.modelMetaByLower.get(mdl.toLowerCase());
      if (meta?.modelId || meta?.officialModelName) mapped += 1;
      const entry = sitePricing?.models?.[mdl];
      if (entry && siteEntryToPresentation(entry).kind !== 'unpriced') priced += 1;
    }
    return { total: channel.models.length, mapped, priced };
  }, [channel, sitePricing]);

  return (
    <Modal
      open={open && Boolean(channel)}
      onCancel={onClose}
      footer={null}
      width={840}
      centered
      destroyOnHidden
      title={
        channel ? (
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <LobeIcon name={channel.name} size={18} hideIfUnknown />
            <span>
              {tr(`渠道 #${channel.id} · ${channel.name}`, `Channel #${channel.id} · ${channel.name}`)}
            </span>
            <span
              className={styles['delta-pill']}
              data-tone={channel.enabled ? 'success' : 'neutral'}
            >
              {channel.enabled ? tr('已启用', 'Enabled') : tr('已禁用', 'Disabled')}
            </span>
            {siteName && (
              <span className={styles['delta-pill']} data-tone="neutral">
                {siteName}
              </span>
            )}
          </div>
        ) : (
          tr('渠道模型详情', 'Channel Models')
        )
      }
    >
      {channel && (
        <div className={styles['modal-wrap']}>
          {(lookups?.channelsList.length ?? 0) > 1 && (
            <div className={styles['modal-channels-bar']}>
              {lookups!.channelsList.map((ch) => (
                <button
                  key={`${ch.instanceId}:${ch.id}`}
                  type="button"
                  className={styles['modal-channel-tab']}
                  data-active={ch.id === channel.id ? 'true' : undefined}
                  onClick={() => onSelectChannel(ch.id)}
                >
                  <span
                    className={styles['channel-dot']}
                    data-disabled={!ch.enabled ? 'true' : undefined}
                  />
                  <span>
                    #{ch.id} {ch.name}
                  </span>
                  <span style={{ opacity: 0.72 }}>({ch.models.length})</span>
                </button>
              ))}
            </div>
          )}

          <div className={styles['modal-toolbar']}>
            <div className={styles['modal-stats']}>
              <span className={styles['modal-stat-pill']}>
                {isEn ? (
                  <>
                    <strong>{stats.total}</strong> models total
                  </>
                ) : (
                  <>
                    共 <strong>{stats.total}</strong> 个模型
                  </>
                )}
              </span>
              <span className={styles['modal-stat-pill']}>
                {isEn ? (
                  <>
                    <strong>{stats.mapped}</strong> mapped to catalog
                  </>
                ) : (
                  <>
                    已关联标准目录 <strong>{stats.mapped}</strong> 个
                  </>
                )}
              </span>
              <span className={styles['modal-stat-pill']}>
                {isEn ? (
                  <>
                    <strong>{stats.priced}</strong> priced on site
                  </>
                ) : (
                  <>
                    已设站点价 <strong>{stats.priced}</strong> 个
                  </>
                )}
              </span>
            </div>

            <Input
              size="small"
              allowClear
              prefix={<SearchOutlined />}
              placeholder={tr('筛选本渠道模型...', 'Filter models in this channel...')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              style={{ width: 220 }}
            />
          </div>

          <div className={styles['modal-table-scroll']}>
            <table className={styles['rich-table']}>
              <thead>
                <tr>
                  <th rowSpan={2} style={{ width: 44 }}>
                    #
                  </th>
                  <th rowSpan={2}>{tr('渠道出站模型', 'Outbound Model')}</th>
                  <th rowSpan={2}>{tr('标准模型关联', 'Canonical Mapping')}</th>
                  <th colSpan={4} className={styles['th-group']}>
                    {tr('当前站点价格（$ / 1M）', 'Current Site Price ($ / 1M)')}
                  </th>
                </tr>
                <tr>
                  <th className={clsx(styles['th-sub'], styles['th-sub-first'])}>
                    {tr('输入', 'Input')}
                  </th>
                  <th className={styles['th-sub']}>{tr('输出', 'Output')}</th>
                  <th className={styles['th-sub']}>{tr('缓存读', 'Cache R')}</th>
                  <th className={clsx(styles['th-sub'], styles['th-sub-last'])}>
                    {tr('缓存写', 'Cache W')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.length === 0 ? (
                  <tr>
                    <td colSpan={7} style={{ textAlign: 'center', padding: 24, color: 'var(--muted)' }}>
                      {tr('该渠道暂无匹配的模型', 'No matching models in this channel')}
                    </td>
                  </tr>
                ) : (
                  rows.map((r) => (
                    <tr
                      key={r.modelName}
                      className={r.isHighlighted ? styles['modal-row-highlight'] : undefined}
                    >
                      <td style={{ color: 'var(--muted)', fontVariantNumeric: 'tabular-nums' }}>
                        {r.index}
                      </td>
                      <td className={styles['td-nowrap']}>
                        <div style={{ display: 'inline-flex', alignItems: 'center', gap: 7 }}>
                          <LobeIcon modelId={r.modelName} size={15} />
                          <span style={{ fontWeight: 600 }}>{r.modelName}</span>
                          {r.isHighlighted && (
                            <span className={styles['tip-current-badge']}>
                              {tr('当前', 'Current')}
                            </span>
                          )}
                          {r.isTiered && (
                            <span className={styles['delta-pill']} data-tone="info">
                              {tr('分时计费', 'Tiered')}
                            </span>
                          )}
                        </div>
                        {r.meta?.upstreamModel && (
                          <div style={{ fontSize: 11, color: 'var(--muted)', paddingLeft: 22 }}>
                            {tr(`上游：${r.meta.upstreamModel}`, `Upstream: ${r.meta.upstreamModel}`)}
                          </div>
                        )}
                      </td>
                      <td className={styles['td-nowrap']}>
                        {r.meta?.officialModelName ? (
                          <span className={styles['modal-mapped-cell']}>
                            <LobeIcon
                              name={r.meta.vendor || r.meta.officialModelName}
                              modelId={r.meta.officialModelName}
                              size={13}
                              hideIfUnknown
                            />
                            <span>{r.meta.officialModelName}</span>
                          </span>
                        ) : (
                          <span className={styles['price-unknown']}>{tr('未关联', 'Unmapped')}</span>
                        )}
                      </td>
                      {[r.inputText, r.outputText, r.cacheReadText, r.cacheWriteText].map(
                        (val, pIdx) => (
                          <td
                            key={pIdx}
                            className={clsx(
                              styles['td-price'],
                              pIdx === 0 && styles['td-price-first'],
                              pIdx === 3 && styles['td-price-last'],
                              val === '—' && styles['price-unknown'],
                              (val === '$0' || val === '0') && styles['price-zero'],
                            )}
                          >
                            {val}
                          </td>
                        ),
                      )}
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </Modal>
  );
}

/* ── Smart Two-Row Pricing Markdown Table ──────────────────────────────────── */

type ColumnSpec =
  | {
      type: 'single';
      srcIdx: number;
      title: string;
      role: 'model' | 'channel' | 'basis' | 'delta' | 'text';
    }
  | {
      type: 'price_composite';
      srcIdx: number;
      groupTitle: string;
      currencyPrefix: string; // '$' | '¥' | ''
      order: 'in_cache_out' | 'standard';
      priceRole: 'source' | 'site';
      emphasize: boolean;
    }
  | {
      type: 'price_quad';
      srcIndices: [number | null, number | null, number | null, number | null];
      groupTitle: string;
      currencyPrefix: string;
      emphasize: boolean;
    };

function detectPriceDimRole(header: string): 'in' | 'out' | 'cacheRead' | 'cacheWrite' | null {
  const h = header.replace(/`/g, '').trim();
  if (/缓存写|缓写|创建缓存|cache[_\s-]*write|create[_\s-]*cache|\bcw\b/i.test(h)) return 'cacheWrite';
  if (/缓存读|缓存命中|缓读|缓存|cache[_\s-]*read|cache[_\s-]*hit|cache|\bcr\b/i.test(h)) return 'cacheRead';
  if (/输入|入站|prompt|\binput\b|\bin\b/i.test(h) && !/输出|output|\bout\b/i.test(h)) return 'in';
  if (/输出|补全|completion|\boutput\b|\bout\b/i.test(h) && !/输入|input|\bin\b/i.test(h)) return 'out';
  return null;
}

function cleanGroupTitle(
  rawHeader: string,
  tr: (zh: string, en: string) => string,
  isEn: boolean,
): {
  groupTitle: string;
  currencyPrefix: string;
  order: 'in_cache_out' | 'standard';
  priceRole: 'source' | 'site';
  emphasize: boolean;
} {
  const h = rawHeader.replace(/`/g, '').trim();
  const isCny = /CNY|RMB|人民币|¥|￥|元/i.test(h);
  const isUsd = /USD|\$|美元/i.test(h);
  const currencyPrefix = isUsd ? '$' : isCny ? '¥' : '';

  const cachePos = h.search(/缓存|cache|\bcr\b/i);
  const outPos = h.search(/输出|output|\bout\b/i);
  const order: 'in_cache_out' | 'standard' =
    cachePos >= 0 && outPos >= 0 && cachePos < outPos ? 'in_cache_out' : 'standard';

  const priceRole: 'source' | 'site' =
    /官方|渠道价|厂商|上游报价|成本|official|channel\s*(?:price|quote|rate)|vendor|upstream|source\s*price|cost/i.test(
      h,
    )
      ? 'source'
      : 'site';
  const emphasize = /变更后|目标|新价|写回|target|after|new\s*price|updated|writeback/i.test(h);

  // Strip dimension enumeration like "输入·缓存读·输出" or "Input / Output / Cache R / Cache W" from inside parens
  let baseName = h
    .replace(/[（(][^）)]*[）)]/g, '')
    .replace(
      /(?:输入|输出|缓存读?|缓存写?|input|output|in|out|cache\s*(?:read|write|r|w)?|cr|cw)(?:\s*[·/、|]\s*(?:输入|输出|缓存读?|缓存写?|input|output|in|out|cache\s*(?:read|write|r|w)?|cr|cw))+/gi,
      '',
    )
    .trim();

  if (emphasize) {
    baseName = tr('变更后站点价', 'Target Site Price');
  } else if (priceRole === 'source') {
    baseName = tr('官方/渠道价', 'Official / Channel');
  } else if (/现价|当前|修改前|current|before/i.test(h)) {
    baseName = tr('当前站点价', 'Current Site Price');
  } else if (!baseName || (isEn && /[\u4e00-\u9fa5]/.test(baseName))) {
    baseName = tr('站点价格', 'Site Price');
  } else if (!isEn && !/[\u4e00-\u9fa5]/.test(baseName)) {
    baseName = tr('站点价格', 'Site Price');
  }

  const unitLabel = isUsd ? '$ / 1M' : isCny ? 'CNY / 1M' : '/ 1M';
  return {
    groupTitle: isEn ? `${baseName} (${unitLabel})` : `${baseName}（${unitLabel}）`,
    currencyPrefix,
    order,
    priceRole,
    emphasize,
  };
}

function isCompositePriceColumn(header: string, sampleCells: string[]): boolean {
  const h = header.replace(/`/g, '').trim();
  if (
    /依据|来源|对比|变动|差异|说明|状态|渠道$|模型$|^basis$|^source$|vs\.?\s*(?:current|site)|comparison|delta|diff|change|status|channel$|model$/i.test(
      h,
    )
  ) {
    return false;
  }
  const hasPriceWord =
    /价|报价|单价|price|pricing|rate|quote|CNY\s*\/\s*1M|USD\s*\/\s*1M|\$\s*\/\s*1M|¥\s*\/\s*1M|输入.*输出|input.*output|\bin\b.*\bout\b/i.test(
      h,
    );
  if (!hasPriceWord) return false;
  // Check if at least one body cell has 2..4 values separated by · or / or contains price numbers
  return sampleCells.some((c) => {
    const clean = c.replace(/`/g, '').trim();
    if (!clean || clean === '—') return false;
    const parts = clean.split(/\s*(?:·|\/|\||，|,)\s*/);
    return parts.length >= 2 && parts.length <= 4 && /\d/.test(clean);
  });
}

function localizeSingleHeaderTitle(
  rawTitle: string,
  role: 'model' | 'channel' | 'basis' | 'delta' | 'text',
  tr: (zh: string, en: string) => string,
  isEn: boolean,
): string {
  const t = rawTitle.trim();
  if (role === 'model') {
    if (/出站模型|outbound\s*model/i.test(t)) return tr('出站模型', 'Outbound Model');
    if (/渠道模型|channel\s*model/i.test(t)) return tr('渠道模型', 'Channel Model');
    if (/标准模型|canonical\s*model|official\s*model/i.test(t)) return tr('标准模型', 'Canonical Model');
    if (/^(?:模型|model)$/i.test(t)) return tr('模型', 'Model');
    if (isEn && /[\u4e00-\u9fa5]/.test(t)) return 'Outbound Model';
    return t;
  }
  if (role === 'channel') return tr('渠道', 'Channel');
  if (role === 'basis') return tr('依据', 'Basis');
  if (role === 'delta') {
    if (/现价|current|site/i.test(t)) return tr('与站点现价对比', 'vs. Current Site');
    return tr('变更说明', 'Change');
  }
  if (/^(?:项目|字段|属性|参数|item|field|property)$/i.test(t)) return tr('项目', 'Item');
  if (/^(?:值|内容|结果|value)$/i.test(t)) return tr('值', 'Value');
  if (/^(?:状态|status)$/i.test(t)) return tr('状态', 'Status');
  if (/^(?:说明|备注|note|notes|remark)$/i.test(t)) return tr('说明', 'Notes');
  return t;
}

function buildColumnSpecs(
  head: string[],
  bodyRows: string[][],
  tr: (zh: string, en: string) => string,
  isEn: boolean,
): {
  specs: ColumnSpec[];
  hasTwoRowHeader: boolean;
} {
  const specs: ColumnSpec[] = [];
  let i = 0;
  while (i < head.length) {
    const h = head[i].replace(/`/g, '').trim();
    const colSamples = bodyRows.map((r) => r[i] || '').slice(0, 8);

    // Check if consecutive single-dimension price headers start at i (e.g. 输入 | 输出 | 缓存读 | 缓存写 or Input | Output | Cache R | Cache W)
    const dim0 = detectPriceDimRole(h);
    if (dim0 === 'in' && i + 1 < head.length && detectPriceDimRole(head[i + 1]) !== null) {
      const indices: [number | null, number | null, number | null, number | null] = [
        null,
        null,
        null,
        null,
      ];
      const prefixHint = h;
      let j = i;
      while (j < head.length) {
        const d = detectPriceDimRole(head[j]);
        if (!d) break;
        const slot = d === 'in' ? 0 : d === 'out' ? 1 : d === 'cacheRead' ? 2 : 3;
        if (indices[slot] !== null) break;
        indices[slot] = j;
        j += 1;
      }
      const meta = cleanGroupTitle(prefixHint, tr, isEn);
      const unitStr =
        meta.currencyPrefix === '$'
          ? '$ / 1M'
          : meta.currencyPrefix === '¥'
            ? 'CNY / 1M'
            : '/ 1M';
      const isSourceQuad = /官方|渠道|official|channel/i.test(prefixHint);
      specs.push({
        type: 'price_quad',
        srcIndices: indices,
        groupTitle: isSourceQuad
          ? tr(`官方/渠道价（${unitStr}）`, `Official / Channel (${unitStr})`)
          : tr(`价格明细（${unitStr}）`, `Price Breakdown (${unitStr})`),
        currencyPrefix: meta.currencyPrefix,
        emphasize: meta.emphasize,
      });
      i = j;
      continue;
    }

    if (isCompositePriceColumn(h, colSamples)) {
      const meta = cleanGroupTitle(h, tr, isEn);
      specs.push({
        type: 'price_composite',
        srcIdx: i,
        groupTitle: meta.groupTitle,
        currencyPrefix: meta.currencyPrefix,
        order: meta.order,
        priceRole: meta.priceRole,
        emphasize: meta.emphasize,
      });
      i += 1;
      continue;
    }

    let role: 'model' | 'channel' | 'basis' | 'delta' | 'text' = 'text';
    if (/模型|model/i.test(h) && !/关联说明|数量|count|mapping\s*note/i.test(h)) role = 'model';
    else if (/^(?:渠道|所属渠道|站点渠道|channel|channels|site\s*channel)$/i.test(h)) role = 'channel';
    else if (/^(?:依据|价格依据|来源|报价来源|basis|price\s*basis|source|quote\s*source)$/i.test(h))
      role = 'basis';
    else if (
      /对比|变动|变更说明|调整|差异|涨跌|vs\.?\s*(?:current|site)|delta|diff|change|adjustment|comparison/i.test(
        h,
      )
    )
      role = 'delta';

    specs.push({
      type: 'single',
      srcIdx: i,
      title: localizeSingleHeaderTitle(h, role, tr, isEn),
      role,
    });
    i += 1;
  }

  const hasTwoRowHeader = specs.some(
    (s) => s.type === 'price_composite' || s.type === 'price_quad',
  );
  return { specs, hasTwoRowHeader };
}

function findCatalogPriceForModel(
  modelName: string,
  channelHint: string,
  basisHint: string,
  lookups?: AgentLookupMaps,
): Resource<PriceData> | undefined {
  if (!lookups || !modelName) return undefined;
  const clean = modelName.replace(/`/g, '').trim().toLowerCase();

  let modelId = lookups.modelBySlug.get(clean)?.id;
  if (!modelId && channelHint) {
    const ch = resolveChannelSummary(channelHint, lookups);
    modelId = ch?.modelMetaByLower.get(clean)?.modelId;
  }
  if (!modelId) {
    const ch = lookups.channelsByModel.get(clean)?.[0];
    modelId = ch?.modelMetaByLower.get(clean)?.modelId;
  }
  if (!modelId) return undefined;

  const prices = lookups.pricesByModelId.get(modelId);
  if (!prices || prices.length === 0) return undefined;

  const hintLower = basisHint.toLowerCase();
  let preferredProvider = '';
  if (hintLower.includes('硅基') || hintLower.includes('silicon')) preferredProvider = 'siliconflow';
  else if (
    hintLower.includes('百炼') ||
    hintLower.includes('阿里') ||
    hintLower.includes('bailian') ||
    hintLower.includes('qwen')
  )
    preferredProvider = 'alibaba-qwen';
  else if (
    hintLower.includes('火山') ||
    hintLower.includes('豆包') ||
    hintLower.includes('volcengine') ||
    hintLower.includes('ark')
  )
    preferredProvider = 'bytedance-ark';
  else if (hintLower.includes('deepseek') || hintLower.includes('深度求索'))
    preferredProvider = 'deepseek';

  if (preferredProvider) {
    const matched = prices.find(
      (p) =>
        p.data?.provider_id?.toLowerCase() === preferredProvider ||
        p.data?.source_id?.toLowerCase() === preferredProvider,
    );
    if (matched) return matched;
  }
  return prices[0];
}

function parseCompositePriceFourDims(
  rawCell: string,
  spec: Extract<ColumnSpec, { type: 'price_composite' }>,
  rowContext: {
    modelName: string;
    channelHint: string;
    basisHint: string;
    lookups?: AgentLookupMaps;
    sitePricing?: SitePricingSnapshot | null;
  },
): [string, string, string, string] {
  const cleaned = rawCell.replace(/`/g, '').trim();
  if (!cleaned || cleaned === '—' || cleaned === '-') {
    return ['—', '—', '—', '—'];
  }

  const parts = cleaned
    .split(/\s*(?:·|\/|\||，|,)\s*/)
    .map((p) => p.trim())
    .filter(Boolean);

  let rawIn: string | undefined;
  let rawOut: string | undefined;
  let rawCacheRead: string | undefined;
  let rawCacheWrite: string | undefined;

  if (parts.length === 1) {
    rawIn = parts[0];
  } else if (parts.length === 2) {
    [rawIn, rawOut] = parts;
  } else if (parts.length === 3) {
    if (spec.order === 'in_cache_out') {
      [rawIn, rawCacheRead, rawOut] = parts;
    } else {
      [rawIn, rawOut, rawCacheRead] = parts;
    }
  } else {
    if (spec.order === 'in_cache_out') {
      [rawIn, rawCacheRead, rawCacheWrite, rawOut] = parts;
    } else {
      [rawIn, rawOut, rawCacheRead, rawCacheWrite] = parts;
    }
  }

  const isMissing = (v?: string) =>
    !v || v === '—' || v === '-' || v === '无' || v === '未设' || /^(?:none|unset|n\/a)$/i.test(v);

  // Cross-fill explicit 0 (or recorded amount) from catalog / sitePricing when Markdown omitted cacheRead/cacheWrite
  if (spec.priceRole === 'source' && (isMissing(rawCacheRead) || isMissing(rawCacheWrite))) {
    const catPrice = findCatalogPriceForModel(
      rowContext.modelName,
      rowContext.channelHint,
      rowContext.basisHint,
      rowContext.lookups,
    );
    if (catPrice?.data?.components) {
      if (isMissing(rawCacheRead)) {
        const cr = catPrice.data.components.find(
          (c) => c.dimension === 'cache_read' || c.dimension === 'input_cache_read',
        );
        if (cr?.amount !== undefined && cr.amount !== '') {
          rawCacheRead = cr.amount;
        }
      }
      if (isMissing(rawCacheWrite)) {
        const cw = catPrice.data.components.find(
          (c) => c.dimension === 'cache_write' || c.dimension === 'input_cache_write',
        );
        if (cw?.amount !== undefined && cw.amount !== '') {
          rawCacheWrite = cw.amount;
        }
      }
    }
  } else if (spec.priceRole === 'site' && (isMissing(rawCacheRead) || isMissing(rawCacheWrite))) {
    const modelKey = rowContext.modelName.replace(/`/g, '').trim();
    const siteEntry = rowContext.sitePricing?.models?.[modelKey];
    if (siteEntry) {
      const pres = siteEntryToPresentation(siteEntry);
      const t = pres.tiers[0];
      if (t) {
        if (isMissing(rawCacheRead) && t.cacheReadUsd !== '') {
          rawCacheRead = t.cacheReadUsd;
        }
        if (isMissing(rawCacheWrite) && t.cacheWriteUsd !== '') {
          rawCacheWrite = t.cacheWriteUsd;
        }
      }
    }
  }

  // Decide display prefix: keep '$' if column is USD ($), keep plain number or ¥ if CNY
  const prefix = spec.currencyPrefix === '$' ? '$' : '';
  return [
    formatFourDimValue(rawIn, prefix),
    formatFourDimValue(rawOut, prefix),
    formatFourDimValue(rawCacheRead, prefix),
    formatFourDimValue(rawCacheWrite, prefix),
  ];
}

function summarizeDeltaCell(
  rawCell: string,
  tr: (zh: string, en: string) => string,
): {
  badgeLabel: string;
  tone: 'neutral' | 'warn' | 'success' | 'info';
  tooltip?: string;
} {
  const clean = rawCell
    .replace(/`/g, '')
    .replace(/^⚠️\s*/, '')
    .trim();
  if (!clean || clean === '—' || clean === '-') {
    return { badgeLabel: '—', tone: 'neutral' };
  }

  // Case 1: 仅精度对齐 / Precision aligned
  if (/精度对齐|无实质变动|持平|一致|precision\s*align|unchanged|no\s*(?:substantive\s*)?change|\bsame\b/i.test(clean)) {
    const origMatch = clean.match(/[（(]([^）)]+)[）)]/);
    return {
      badgeLabel: tr('精度对齐', 'Precision aligned'),
      tone: 'neutral',
      tooltip: origMatch
        ? tr(`仅小数精度对齐（${origMatch[1]}）`, `Decimal precision aligned (${origMatch[1]})`)
        : undefined,
    };
  }

  // Case 2: 分时 / 计费方式变更 / Schedule or billing mode change
  if (/计费方式变更|分时|schedule\s*change|tiered|time[-\s]*of[-\s]*day/i.test(clean)) {
    const isToTiered = /固定\s*(?:→|->|to)\s*分时|(?:fixed|flat|standard)\s*(?:→|->|to)\s*tiered/i.test(
      clean,
    );
    const isToFixed = /分时\s*(?:→|->|to)\s*(?:全天)?固定|tiered\s*(?:→|->|to)\s*(?:fixed|flat|standard)/i.test(
      clean,
    );
    const badgeLabel = isToTiered
      ? tr('固定 → 分时计费', 'Fixed → Tiered')
      : isToFixed
        ? tr('分时 → 全天固定', 'Tiered → Fixed')
        : tr('分时变更', 'Schedule change');
    return {
      badgeLabel,
      tone: 'warn',
      tooltip: clean !== badgeLabel ? clean : undefined,
    };
  }

  // Case 3: 新增 / 首次设价 / New price
  if (/新增|首次|\bnew(?:\s+price|\s+pricing)?\b|newly\s*priced|initial\s*price|\badded\b/i.test(clean)) {
    const badgeLabel = tr('新增定价', 'New price');
    return {
      badgeLabel,
      tone: 'success',
      tooltip: clean !== badgeLabel ? clean : undefined,
    };
  }

  // Case 4: Extract input / output / cache percentage changes (both Chinese and English)
  const inPctMatch =
    clean.match(/(?:输入|\binput\b|\bin\b)[^、,，;；/]*?([+-]\d+(?:\.\d+)?)%/i) ||
    clean.match(/(?:^|[、,，;；/\s])入\s*([+-]\d+(?:\.\d+)?)%/);
  const outPctMatch =
    clean.match(/(?:输出|\boutput\b|\bout\b)[^、,，;；/]*?([+-]\d+(?:\.\d+)?)%/i) ||
    clean.match(/(?:^|[、,，;；/\s])出\s*([+-]\d+(?:\.\d+)?)%/);
  const crPctMatch =
    clean.match(/(?:缓存读|缓读|cache\s*read|\bcr\b)[^、,，;；/]*?([+-]\d+(?:\.\d+)?)%/i) ||
    clean.match(/(?:^|[、,，;；/\s])读\s*([+-]\d+(?:\.\d+)?)%/);
  const cwPctMatch =
    clean.match(/(?:缓存写|缓写|cache\s*write|\bcw\b)[^、,，;；/]*?([+-]\d+(?:\.\d+)?)%/i) ||
    clean.match(/(?:^|[、,，;；/\s])写\s*([+-]\d+(?:\.\d+)?)%/);

  if (inPctMatch || outPctMatch || crPctMatch || cwPctMatch) {
    const parts: string[] = [];
    let maxVal = -Infinity;
    const fmt = (v: number) => `${v > 0 ? '+' : ''}${Math.round(v)}%`;
    if (inPctMatch) {
      const v = Number(inPctMatch[1]);
      maxVal = Math.max(maxVal, v);
      parts.push(tr(`入 ${fmt(v)}`, `In ${fmt(v)}`));
    }
    if (outPctMatch) {
      const v = Number(outPctMatch[1]);
      maxVal = Math.max(maxVal, v);
      parts.push(tr(`出 ${fmt(v)}`, `Out ${fmt(v)}`));
    }
    if (crPctMatch) {
      const v = Number(crPctMatch[1]);
      maxVal = Math.max(maxVal, v);
      parts.push(tr(`读 ${fmt(v)}`, `CR ${fmt(v)}`));
    }
    if (cwPctMatch) {
      const v = Number(cwPctMatch[1]);
      maxVal = Math.max(maxVal, v);
      parts.push(tr(`写 ${fmt(v)}`, `CW ${fmt(v)}`));
    }
    return {
      badgeLabel: parts.join(' / '),
      tone: maxVal > 0 ? 'warn' : 'info',
      tooltip: clean,
    };
  }

  // Generic percentage match
  const anyPct = clean.match(/([+-]\d+(?:\.\d+)?)%/);
  if (anyPct) {
    const v = Number(anyPct[1]);
    const pctStr = `${v > 0 ? '+' : ''}${Math.round(v)}%`;
    return {
      badgeLabel: v > 0 ? tr(`上调 ${pctStr}`, `Up ${pctStr}`) : tr(`下调 ${pctStr}`, `Down ${pctStr}`),
      tone: v > 0 ? 'warn' : 'info',
      tooltip: clean,
    };
  }

  if (/涨价|上调|price\s*up|increase|markup/i.test(clean)) {
    return {
      badgeLabel: clean.length > 14 ? tr('价格上调', 'Price up') : tr(clean, 'Price up'),
      tone: 'warn',
      tooltip: clean.length > 14 ? clean : undefined,
    };
  }
  if (/降价|下调|price\s*down|decrease|discount/i.test(clean)) {
    return {
      badgeLabel: clean.length > 14 ? tr('价格下调', 'Price down') : tr(clean, 'Price down'),
      tone: 'info',
      tooltip: clean.length > 14 ? clean : undefined,
    };
  }
  if (/保持现价|不改|跳过|keep(?:\s+current)?|skipped/i.test(clean)) {
    const badgeLabel = tr('保持现价', 'Keep current');
    return {
      badgeLabel,
      tone: 'neutral',
      tooltip: clean !== badgeLabel ? clean : undefined,
    };
  }

  return {
    badgeLabel: clean.length > 18 ? `${clean.slice(0, 17)}…` : clean,
    tone: 'neutral',
    tooltip: clean.length > 18 ? clean : undefined,
  };
}

function localizeBasisCell(
  cleanBasis: string,
  lookups: AgentLookupMaps | undefined,
  locale: Locale,
): string {
  if (locale !== 'en' || !cleanBasis) return cleanBasis;
  const chMatch = cleanBasis.match(/^(.+?)\s*渠道(?:报价|价)$/);
  if (chMatch) {
    return `${resolveSourceLabel(chMatch[1], lookups, 'en')} channel`;
  }
  const offMatch = cleanBasis.match(/^(.+?)\s*官方(?:直连)?价$/);
  if (offMatch) {
    return `${resolveSourceLabel(offMatch[1], lookups, 'en')} official`;
  }
  if (/^官方(?:直连)?价$/.test(cleanBasis)) return 'Official';
  if (/^渠道(?:报价|价)$/.test(cleanBasis)) return 'Channel';
  if (cleanBasis === '保持现价') return 'Keep current';
  return resolveSourceLabel(cleanBasis, lookups, 'en');
}

export function AgentMarkdownTable({
  head,
  bodyRows,
  renderInline,
}: {
  head: string[];
  bodyRows: string[][];
  renderInline: (text: string) => React.ReactNode;
}) {
  const { locale, isEn, tr } = useI18n();
  const { lookups, sitePricing } = useAgentInteractive();
  const { specs, hasTwoRowHeader } = useMemo(
    () => buildColumnSpecs(head, bodyRows, tr, isEn),
    [head, bodyRows, tr, isEn],
  );

  // Locate model, channel, and basis source column indices so cells in the same row share context!
  const modelColIdx = useMemo(() => {
    const found = specs.find((s) => s.type === 'single' && s.role === 'model');
    return found && found.type === 'single' ? found.srcIdx : -1;
  }, [specs]);

  const channelColIdx = useMemo(() => {
    const found = specs.find((s) => s.type === 'single' && s.role === 'channel');
    return found && found.type === 'single' ? found.srcIdx : -1;
  }, [specs]);

  const basisColIdx = useMemo(() => {
    const found = specs.find((s) => s.type === 'single' && s.role === 'basis');
    return found && found.type === 'single' ? found.srcIdx : -1;
  }, [specs]);

  return (
    <div className={styles['table-card']}>
      <table className={styles['rich-table']}>
        <thead>
          <tr>
            {specs.map((spec, sIdx) => {
              if (spec.type === 'price_composite' || spec.type === 'price_quad') {
                return (
                  <th key={sIdx} colSpan={4} className={styles['th-group']}>
                    {spec.groupTitle}
                  </th>
                );
              }
              return (
                <th
                  key={sIdx}
                  rowSpan={hasTwoRowHeader ? 2 : undefined}
                  className={spec.role === 'delta' ? styles['th-center'] : undefined}
                >
                  {spec.title}
                </th>
              );
            })}
          </tr>
          {hasTwoRowHeader && (
            <tr>
              {specs.map((spec, sIdx) => {
                if (spec.type !== 'price_composite' && spec.type !== 'price_quad') {
                  return null;
                }
                return (
                  <React.Fragment key={sIdx}>
                    <th className={clsx(styles['th-sub'], styles['th-sub-first'])}>
                      {tr('输入', 'Input')}
                    </th>
                    <th className={styles['th-sub']}>{tr('输出', 'Output')}</th>
                    <th className={styles['th-sub']}>{tr('缓存读', 'Cache R')}</th>
                    <th className={clsx(styles['th-sub'], styles['th-sub-last'])}>
                      {tr('缓存写', 'Cache W')}
                    </th>
                  </React.Fragment>
                );
              })}
            </tr>
          )}
        </thead>
        <tbody>
          {bodyRows.map((row, rIdx) => {
            const rowModelRaw = modelColIdx >= 0 ? row[modelColIdx] || '' : '';
            const rowChannelRaw = channelColIdx >= 0 ? row[channelColIdx] || '' : '';
            const rowBasisRaw = basisColIdx >= 0 ? row[basisColIdx] || '' : '';

            return (
              <tr key={rIdx}>
                {specs.map((spec, sIdx) => {
                  if (spec.type === 'price_composite') {
                    const cell = row[spec.srcIdx] || '';
                    const dims = parseCompositePriceFourDims(cell, spec, {
                      modelName: rowModelRaw,
                      channelHint: rowChannelRaw,
                      basisHint: rowBasisRaw,
                      lookups,
                      sitePricing,
                    });
                    return dims.map((val, dIdx) => (
                      <td
                        key={`${sIdx}-${dIdx}`}
                        className={clsx(
                          styles['td-price'],
                          dIdx === 0 && styles['td-price-first'],
                          dIdx === 3 && styles['td-price-last'],
                          spec.emphasize && val !== '—' && styles['td-price-strong'],
                          val === '—' && styles['price-unknown'],
                          (val === '0' || val === '$0' || val === '¥0') && styles['price-zero'],
                        )}
                      >
                        {val}
                      </td>
                    ));
                  }

                  if (spec.type === 'price_quad') {
                    const prefix = spec.currencyPrefix === '$' ? '$' : '';
                    return spec.srcIndices.map((colIdx, dIdx) => {
                      const rawVal = colIdx !== null ? row[colIdx] || '' : '';
                      const val = formatFourDimValue(rawVal, prefix);
                      return (
                        <td
                          key={`${sIdx}-${dIdx}`}
                          className={clsx(
                            styles['td-price'],
                            dIdx === 0 && styles['td-price-first'],
                            dIdx === 3 && styles['td-price-last'],
                            spec.emphasize && val !== '—' && styles['td-price-strong'],
                            val === '—' && styles['price-unknown'],
                            (val === '0' || val === '$0' || val === '¥0') && styles['price-zero'],
                          )}
                        >
                          {val}
                        </td>
                      );
                    });
                  }

                  const cell = row[spec.srcIdx] || '';
                  if (spec.role === 'model') {
                    return (
                      <td key={sIdx} className={styles['td-nowrap']}>
                        <ModelInlineLink
                          modelName={cell}
                          channelHint={rowChannelRaw || undefined}
                          variant="table"
                        />
                      </td>
                    );
                  }

                  if (spec.role === 'channel') {
                    const subParts = cell
                      .split(/\s*[、/,]\s*/)
                      .map((p) => p.trim())
                      .filter(Boolean);
                    return (
                      <td key={sIdx} className={styles['td-nowrap']}>
                        <div style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                          {(subParts.length > 0 ? subParts : [cell]).map((sp, spIdx) => (
                            <ChannelInlineLink key={spIdx} rawText={sp} variant="chip" />
                          ))}
                        </div>
                      </td>
                    );
                  }

                  if (spec.role === 'basis') {
                    const cleanBasis = cell.replace(/`/g, '').trim();
                    const displayBasis = localizeBasisCell(cleanBasis, lookups, locale);
                    return (
                      <td key={sIdx} className={styles['td-nowrap']}>
                        <span className={styles['source-tag']}>
                          <LobeIcon name={cleanBasis} size={13} hideIfUnknown />
                          <span>{displayBasis}</span>
                        </span>
                      </td>
                    );
                  }

                  if (spec.role === 'delta') {
                    const delta = summarizeDeltaCell(cell, tr);
                    const pillEl = (
                      <span className={styles['delta-pill']} data-tone={delta.tone}>
                        {delta.badgeLabel}
                      </span>
                    );
                    return (
                      <td key={sIdx} className={styles['td-center']}>
                        {delta.tooltip ? <Tooltip title={delta.tooltip}>{pillEl}</Tooltip> : pillEl}
                      </td>
                    );
                  }

                  return <td key={sIdx}>{renderInline(cell)}</td>;
                })}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

/* ── Rich Inline Markdown Formatter (Nested Bold + Model & Channel Links) ──── */

const MODEL_SLUG_PREFIX_RE =
  /^(?:pro\/|lora\/)?(?:deepseek|qwen|qwq|qvq|glm|chatglm|claude|gpt-\d|o[134](?:-|$)|gemini|gemma|hunyuan|minimax|abab|kimi|moonshot|doubao|seed-|mistral|codestral|pixtral|llama|meta-llama|grok|step-|ernie|baichuan|yi-|mimo|bge-)[a-z0-9._/-]*$/i;

function isLikelyModelCodeSpan(codeText: string, lookups?: AgentLookupMaps): boolean {
  const trimmed = codeText.trim();
  if (!trimmed || trimmed.length > 64 || /\s/.test(trimmed)) return false;
  if (lookups?.knownModelNames.has(trimmed.toLowerCase())) return true;
  return MODEL_SLUG_PREFIX_RE.test(trimmed);
}

function extractLineChannelHint(line: string, lookups?: AgentLookupMaps): string | undefined {
  if (!lookups) return undefined;
  const m = line.match(/(?:(?:渠道|channel)\s*#?(\d+)|#(\d+)\s*[\u4e00-\u9fa5A-Za-z0-9_-]*)/i);
  if (m) {
    const id = m[1] || m[2];
    if (id && lookups.channelByKey.has(id)) return id;
  }
  for (const ch of lookups.channelsList) {
    if (ch.name && ch.name.length >= 2 && line.toLowerCase().includes(ch.name.toLowerCase())) {
      return ch.id;
    }
  }
  return undefined;
}

function renderPlainTextWithChannels(
  text: string,
  lookups: AgentLookupMaps | undefined,
  keyPrefix: string,
): React.ReactNode {
  if (!text || !lookups || lookups.channelsList.length === 0) return text;

  // Match explicit channel mentions like "渠道 2", "渠道 #5", "Channel 2", "channel #2", "#2 硅基流动", or "#4（火山引擎...）"
  const pattern =
    /((?:渠道|[Cc]hannel)\s*#?\d+(?:\s*·?\s*[\u4e00-\u9fa5A-Za-z0-9_-]+)?|#\d+(?:\s+[\u4e00-\u9fa5A-Za-z0-9_-]+)?)/g;
  const rawParts = text.split(pattern);
  if (rawParts.length === 1) return text;

  const out: React.ReactNode[] = [];
  for (let idx = 0; idx < rawParts.length; idx++) {
    const part = rawParts[idx];
    if (idx % 2 === 1) {
      const ch = resolveChannelSummary(part, lookups);
      if (ch) {
        out.push(<ChannelInlineLink key={`${keyPrefix}-ch-${idx}`} rawText={part} variant="inline" />);
        // If the immediately following text starts with "（<channel.name>）" / "「<channel.name>」" or "（<channel.name>（已禁用））", strip the duplicate channel name!
        if (idx + 1 < rawParts.length && ch.name) {
          const next = rawParts[idx + 1];
          const escapedName = ch.name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
          rawParts[idx + 1] = next
            .replace(new RegExp(`^\\s*[（(「"]\\s*${escapedName}\\s*[）)」"]`, 'i'), '')
            .replace(new RegExp(`^([（(])\\s*${escapedName}\\s*(?=[，,（(])`, 'i'), '$1')
            .replace(/^[（(]\s*([（(][^）)]+[）)])\s*[）)]/, '$1');
        }
        continue;
      }
    }
    if (part) out.push(part);
  }
  return out;
}

export function renderRichInlineMarkdown(
  text: string,
  lookups?: AgentLookupMaps,
  lineChannelHint?: string,
  keyPrefix = 'in',
): React.ReactNode {
  if (!text) return null;
  const effectiveChannelHint = lineChannelHint ?? extractLineChannelHint(text, lookups);

  // Split top-level **bold** first so **`model-id` text** works recursively without showing raw backticks!
  const boldParts = text.split(/(\*\*[\s\S]+?\*\*)/g);
  if (boldParts.length > 1) {
    return boldParts.map((part, idx) => {
      if (part.startsWith('**') && part.endsWith('**') && part.length > 4) {
        return (
          <strong key={`${keyPrefix}-b-${idx}`}>
            {renderRichInlineMarkdown(
              part.slice(2, -2),
              lookups,
              effectiveChannelHint,
              `${keyPrefix}-b-${idx}`,
            )}
          </strong>
        );
      }
      return renderRichInlineMarkdown(
        part,
        lookups,
        effectiveChannelHint,
        `${keyPrefix}-t-${idx}`,
      );
    });
  }

  // Split `inline code` spans
  const codeParts = text.split(/(`[^`]+`)/g);
  return codeParts.map((part, idx) => {
    if (part.startsWith('`') && part.endsWith('`') && part.length > 2) {
      const inner = part.slice(1, -1).trim();
      if (isLikelyModelCodeSpan(inner, lookups)) {
        return (
          <ModelInlineLink
            key={`${keyPrefix}-m-${idx}`}
            modelName={inner}
            channelHint={effectiveChannelHint}
            variant="inline"
          />
        );
      }
      if (lookups && !/^\d+$/.test(inner) && resolveChannelSummary(inner, lookups)) {
        return (
          <ChannelInlineLink
            key={`${keyPrefix}-c-${idx}`}
            rawText={inner}
            variant="inline"
          />
        );
      }
      return (
        <code key={`${keyPrefix}-cd-${idx}`} className={workspace['inline-code']}>
          {inner}
        </code>
      );
    }
    return (
      <React.Fragment key={`${keyPrefix}-p-${idx}`}>
        {renderPlainTextWithChannels(part, lookups, `${keyPrefix}-p-${idx}`)}
      </React.Fragment>
    );
  });
}
