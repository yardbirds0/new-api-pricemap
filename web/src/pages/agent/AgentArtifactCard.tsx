import React, { useCallback, useMemo, useState } from 'react';
import { App, Tooltip } from 'antd';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import clsx from 'clsx';
import { CheckOutlined, LoadingOutlined, RollbackOutlined } from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import { useI18n } from '../../i18n';
import { api } from '../../services/api';
import type {
  AgentArtifact,
  ChangeOperation,
  ReviewData,
  SiteMappingRow,
} from '../../types/api';
import {
  formatTimeConditionLabel,
  siteEntryToPresentation,
  type SitePricePresentation,
} from '../../utils/billingExpr';
import { formatCleanRate, resolveVendorMeta } from '../../utils/decimalPricing';
import {
  resolveSourceLabel,
  type AgentLookupMaps,
} from '../../utils/agentPresentation';
import { ChannelInlineLink, ModelInlineLink } from './AgentEntityLinks';
import styles from './AgentArtifactCard.module.css';

type DiffDeltaKind = 'new' | 'schedule' | 'aligned' | 'price' | 'route' | 'model' | 'config';

interface PackagedDiffRow {
  key: string;
  target: string;
  modelName: string;
  vendorSlug: string;
  channelIds: string[];
  channelLabel: string;
  beforePres?: SitePricePresentation;
  afterPres?: SitePricePresentation;
  beforeText?: string;
  afterText?: string;
  deltaLabel: string;
  deltaKind: DiffDeltaKind;
  deltaTone: 'warn' | 'success' | 'info' | 'neutral';
  priority: number; // higher = shown first in collapsed preview
}

function formatUsdShort(raw?: string | null): string {
  if (raw === undefined || raw === null) return '—';
  const trimmed = String(raw).trim();
  if (!trimmed || trimmed === '—' || trimmed === '-') return '—';
  const cleaned = formatCleanRate(trimmed, 4);
  if (!cleaned || cleaned === '—') return '—';
  return `$${cleaned}`;
}

function renderFourDimCells(
  pres: SitePricePresentation | undefined,
  expanded: boolean,
  isAfter: boolean,
  tr: (zh: string, en: string) => string,
): React.ReactNode {
  const baseClass = clsx(
    styles['diff-td-price'],
    isAfter && styles['diff-td-price-after'],
  );

  if (!pres || pres.kind === 'unpriced') {
    return (
      <td
        colSpan={4}
        className={clsx(baseClass, styles['diff-td-first'], styles['diff-td-last'], styles['diff-val-unknown'])}
        style={{ textAlign: 'center' }}
      >
        {tr('未设置定价', 'Unpriced')}
      </td>
    );
  }

  if (pres.kind === 'fixed_price') {
    return (
      <td
        colSpan={4}
        className={clsx(baseClass, styles['diff-td-first'], styles['diff-td-last'])}
        style={{ textAlign: 'center' }}
      >
        {tr(
          `按次 ${formatUsdShort(pres.fixedPriceUsd)} / 次`,
          `${formatUsdShort(pres.fixedPriceUsd)} / call`,
        )}
      </td>
    );
  }

  if (pres.kind === 'tiered' && pres.tiers.length > 0) {
    const shownTiers = pres.tiers.slice(0, expanded ? pres.tiers.length : 2);
    const dims: Array<keyof Pick<(typeof shownTiers)[number], 'inputUsd' | 'outputUsd' | 'cacheReadUsd' | 'cacheWriteUsd'>> = [
      'inputUsd',
      'outputUsd',
      'cacheReadUsd',
      'cacheWriteUsd',
    ];
    return dims.map((dimKey, dIdx) => (
      <td
        key={dimKey}
        className={clsx(
          baseClass,
          dIdx === 0 && styles['diff-td-first'],
          dIdx === 3 && styles['diff-td-last'],
        )}
      >
        <div className={styles['diff-tier-stack']}>
          {shownTiers.map((tier, tIdx) => {
            const val = formatUsdShort(tier[dimKey]);
            const tag = tier.isFallback
              ? tr('平谷', 'Off-peak')
              : expanded
                ? formatTimeConditionLabel(tier, 1)
                : tr('高峰', 'Peak');
            return (
              <span key={tier.id || tIdx} className={styles['diff-tier-line']}>
                {dIdx === 0 && <span className={styles['tier-tag']}>{tag}</span>}
                <span className={val === '—' ? styles['diff-val-unknown'] : undefined}>
                  {val}
                </span>
              </span>
            );
          })}
        </div>
      </td>
    ));
  }

  const t = pres.tiers[0];
  if (!t) {
    return (
      <td
        colSpan={4}
        className={clsx(baseClass, styles['diff-td-first'], styles['diff-td-last'], styles['diff-val-unknown'])}
        style={{ textAlign: 'center' }}
      >
        {tr('自定义计费', 'Custom billing')}
      </td>
    );
  }

  const vals = [
    formatUsdShort(t.inputUsd),
    formatUsdShort(t.outputUsd),
    formatUsdShort(t.cacheReadUsd),
    formatUsdShort(t.cacheWriteUsd),
  ];

  return vals.map((val, dIdx) => (
    <td
      key={dIdx}
      className={clsx(
        baseClass,
        dIdx === 0 && styles['diff-td-first'],
        dIdx === 3 && styles['diff-td-last'],
        val === '—' && styles['diff-val-unknown'],
      )}
    >
      {val}
    </td>
  ));
}

function summarizePriceDiff(
  beforePres: SitePricePresentation,
  afterPres: SitePricePresentation,
  tr: (zh: string, en: string) => string,
): {
  label: string;
  kind: DiffDeltaKind;
  tone: 'warn' | 'success' | 'info' | 'neutral';
  priority: number;
} {
  if (beforePres.kind === 'unpriced') {
    return { label: tr('新增定价', 'New price'), kind: 'new', tone: 'success', priority: 90 };
  }
  if (beforePres.kind === 'tiered' && afterPres.kind === 'standard') {
    return {
      label: tr('分时 → 全天固定', 'Tiered → Fixed'),
      kind: 'schedule',
      tone: 'warn',
      priority: 95,
    };
  }
  if (beforePres.kind === 'standard' && afterPres.kind === 'tiered') {
    return {
      label: tr('固定 → 分时计费', 'Fixed → Tiered'),
      kind: 'schedule',
      tone: 'info',
      priority: 85,
    };
  }
  const bTier = beforePres.tiers[0];
  const aTier = afterPres.tiers[0];
  if (bTier && aTier) {
    const calcPct = (beforeRaw?: string, afterRaw?: string): number => {
      const b = Number(beforeRaw);
      const a = Number(afterRaw);
      return Number.isFinite(b) && b > 0 && Number.isFinite(a) ? ((a - b) / b) * 100 : 0;
    };
    const inPct = calcPct(bTier.inputUsd, aTier.inputUsd);
    const outPct = calcPct(bTier.outputUsd, aTier.outputUsd);
    const crPct = calcPct(bTier.cacheReadUsd, aTier.cacheReadUsd);
    const cwPct = calcPct(bTier.cacheWriteUsd, aTier.cacheWriteUsd);
    const fmtPct = (v: number) => `${v > 0 ? '+' : ''}${Math.round(v)}%`;

    if (Math.abs(inPct) >= 0.8 || Math.abs(outPct) >= 0.8) {
      if (Math.abs(inPct - outPct) < 1.2) {
        return {
          label:
            inPct > 0
              ? tr(`上调 ${fmtPct(inPct)}`, `Up ${fmtPct(inPct)}`)
              : tr(`下调 ${fmtPct(inPct)}`, `Down ${fmtPct(inPct)}`),
          kind: 'price',
          tone: inPct > 0 ? 'warn' : 'info',
          priority: 100,
        };
      }
      const parts: string[] = [];
      if (Math.abs(inPct) >= 0.8) parts.push(tr(`入 ${fmtPct(inPct)}`, `In ${fmtPct(inPct)}`));
      if (Math.abs(outPct) >= 0.8) parts.push(tr(`出 ${fmtPct(outPct)}`, `Out ${fmtPct(outPct)}`));
      return {
        label: parts.join(' / '),
        kind: 'price',
        tone: Math.max(inPct, outPct) > 0 ? 'warn' : 'info',
        priority: 100,
      };
    }

    if (Math.abs(crPct) >= 0.8 || Math.abs(cwPct) >= 0.8) {
      const parts: string[] = [];
      if (Math.abs(crPct) >= 0.8) parts.push(tr(`读 ${fmtPct(crPct)}`, `CR ${fmtPct(crPct)}`));
      if (Math.abs(cwPct) >= 0.8) parts.push(tr(`写 ${fmtPct(cwPct)}`, `CW ${fmtPct(cwPct)}`));
      return {
        label: parts.join(' / '),
        kind: 'price',
        tone: Math.max(crPct, cwPct) > 0 ? 'warn' : 'info',
        priority: 92,
      };
    }
  }
  return {
    label: tr('精度对齐', 'Precision aligned'),
    kind: 'aligned',
    tone: 'neutral',
    priority: 20,
  };
}

function buildDiffRowsFromOperations(
  operations: ChangeOperation[],
  lookups: AgentLookupMaps | undefined,
  tr: (zh: string, en: string) => string,
): PackagedDiffRow[] {
  // Build reverse map from downstream_model -> channel IDs & names
  const channelIdsByModel = new Map<string, string[]>();
  const channelsByModel = new Map<string, string[]>();
  if (lookups) {
    for (const offer of lookups.offeringById.values()) {
      if (!offer.data?.enabled_in_channel || offer.data?.remote_missing) continue;
      const dm = offer.data.downstream_model;
      if (!dm) continue;
      const cid = String(offer.data.channel_id ?? '');
      const chName =
        lookups.channelNameById.get(`${offer.data.instance_id || 'default'}:${cid}`) ||
        lookups.channelNameById.get(cid) ||
        '';
      if (!chName) continue;
      const list = channelsByModel.get(dm) ?? [];
      if (!list.includes(chName)) list.push(chName);
      channelsByModel.set(dm, list);

      const idList = channelIdsByModel.get(dm) ?? [];
      if (cid && !idList.includes(cid)) idList.push(cid);
      channelIdsByModel.set(dm, idList);
    }
  }

  const rows: PackagedDiffRow[] = operations.map((op, idx) => {
    const modelName = op.model || op.key || tr(`变更项 #${idx + 1}`, `Item #${idx + 1}`);
    const vendorMeta = resolveVendorMeta(undefined, modelName);
    const vendorSlug = vendorMeta.key !== 'other' ? vendorMeta.key : modelName;

    if (op.target === 'model_pricing') {
      const beforeObj =
        op.before_exists && op.before && typeof op.before === 'object'
          ? (op.before as Record<string, any>)
          : undefined;
      const afterObj =
        op.value && typeof op.value === 'object'
          ? (op.value as Record<string, any>)
          : undefined;
      const beforePres = beforeObj
        ? siteEntryToPresentation({ configured: beforeObj, effective: beforeObj })
        : ({ kind: 'unpriced', tiers: [] } as SitePricePresentation);
      const afterPres = afterObj
        ? siteEntryToPresentation({ configured: afterObj, effective: afterObj })
        : ({ kind: 'unpriced', tiers: [] } as SitePricePresentation);

      const diff = summarizePriceDiff(beforePres, afterPres, tr);
      const chs = channelsByModel.get(modelName) ?? [];
      const cids = channelIdsByModel.get(modelName) ?? [];
      return {
        key: `${op.target}:${modelName}:${idx}`,
        target: op.target,
        modelName,
        vendorSlug,
        channelIds: cids,
        channelLabel: chs.join(' · '),
        beforePres,
        afterPres,
        deltaLabel: diff.label,
        deltaKind: diff.kind,
        deltaTone: diff.tone,
        priority: diff.priority,
      };
    }

    const cid = String(op.channel_id ?? '');
    const chName =
      (cid && lookups?.channelNameById.get(`default:${cid}`)) ||
      (cid && lookups?.channelNameById.get(cid)) ||
      (cid ? tr(`渠道 #${cid}`, `Channel #${cid}`) : '');

    if (op.target === 'channel_mapping') {
      const oldTarget = op.before
        ? tr(`原转发上游 ${String(op.before)}`, `Was forwarded to ${String(op.before)}`)
        : tr('原未设置转发映射', 'No prior forwarding map');
      const newTarget = op.value
        ? tr(
            `对外名 ${modelName}（转发上游 ${String(op.value)}）`,
            `Expose ${modelName} (forward to ${String(op.value)})`,
          )
        : tr('移除转发映射', 'Remove forwarding map');
      return {
        key: `${op.target}:${cid}:${modelName}:${idx}`,
        target: op.target,
        modelName,
        vendorSlug,
        channelIds: cid ? [cid] : [],
        channelLabel: chName,
        beforeText: oldTarget,
        afterText: newTarget,
        deltaLabel: op.before ? tr('更新路由', 'Update route') : tr('新增路由', 'Add route'),
        deltaKind: 'route',
        deltaTone: 'info',
        priority: 80,
      };
    }

    if (op.target === 'channel_models') {
      const added = Boolean(op.value);
      return {
        key: `${op.target}:${cid}:${modelName}:${idx}`,
        target: op.target,
        modelName,
        vendorSlug,
        channelIds: cid ? [cid] : [],
        channelLabel: chName,
        beforeText: op.before
          ? tr('已在渠道列表', 'In channel list')
          : tr('未在渠道列表', 'Not in channel list'),
        afterText: added
          ? tr('加入渠道模型列表', 'Add to channel models')
          : tr('移出渠道模型列表', 'Remove from channel models'),
        deltaLabel: added ? tr('启用模型', 'Enable model') : tr('移除模型', 'Remove model'),
        deltaKind: 'model',
        deltaTone: added ? 'success' : 'warn',
        priority: 75,
      };
    }

    return {
      key: `${op.target}:${modelName}:${idx}`,
      target: op.target || 'other',
      modelName,
      vendorSlug,
      channelIds: cid ? [cid] : [],
      channelLabel: chName,
      beforeText: op.before !== undefined ? String(op.before) : tr('默认', 'Default'),
      afterText: String(op.value ?? ''),
      deltaLabel: tr('配置调整', 'Config change'),
      deltaKind: 'config',
      deltaTone: 'info',
      priority: 60,
    };
  });

  return rows.sort((a, b) => b.priority - a.priority || a.modelName.localeCompare(b.modelName));
}

function ChangeArtifactCard({
  artifact,
  lookups,
  siteName,
}: {
  artifact: AgentArtifact;
  lookups?: AgentLookupMaps;
  siteName?: string;
}) {
  const { tr } = useI18n();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [expanded, setExpanded] = useState(false);
  const [busyAction, setBusyAction] = useState<'apply' | 'rollback' | null>(null);

  const changeQuery = useQuery({
    queryKey: ['agent-change-detail', artifact.id],
    queryFn: () => api.getChange(artifact.id),
    staleTime: 5000,
  });

  const change = changeQuery.data;
  const status = change?.data?.status || artifact.status || 'previewed';
  const operations = change?.data?.operations ?? [];
  const siteMappingRows: SiteMappingRow[] = useMemo(
    () => (Array.isArray(change?.data?.site_mapping?.rows) ? change!.data.site_mapping!.rows! : []),
    [change],
  );
  const removedOldModelsSet = useMemo(() => {
    const s = new Set<string>();
    for (const op of operations) {
      if (op.target === 'channel_models' && op.value === false && op.model) {
        s.add(`${String(op.channel_id ?? '')}\x00${op.model}`);
      }
    }
    return s;
  }, [operations]);

  const diffRows = useMemo(
    () => buildDiffRowsFromOperations(operations, lookups, tr),
    [operations, lookups, tr],
  );

  const stats = useMemo(() => {
    if (siteMappingRows.length > 0) {
      return {
        isSiteMapping: true,
        total: siteMappingRows.length,
        priceAdjust: 0,
        scheduleChange: 0,
        aligned: 0,
      };
    }
    let priceAdjust = 0;
    let scheduleChange = 0;
    let aligned = 0;
    for (const r of diffRows) {
      if (r.deltaKind === 'schedule') scheduleChange += 1;
      else if (r.deltaKind === 'aligned') aligned += 1;
      else if (r.deltaKind === 'price' || r.deltaKind === 'new') priceAdjust += 1;
    }
    return {
      isSiteMapping: artifact.change_type === 'site_mapping',
      total: diffRows.length || artifact.operations_count || 0,
      priceAdjust,
      scheduleChange,
      aligned,
    };
  }, [siteMappingRows, diffRows, artifact.change_type, artifact.operations_count]);

  const handleApply = useCallback(async () => {
    setBusyAction('apply');
    try {
      const fresh = await api.getChange(artifact.id);
      const job = await api.applyChange(
        fresh.id,
        fresh.version,
        `agent-apply-${fresh.id}-v${fresh.version}`,
      );
      await api.waitForJob(job);
      const hasChannelRouteOps = (fresh.data.operations ?? []).some(
        (op) => op.target === 'channel_mapping' || op.target === 'channel_models',
      );
      if (hasChannelRouteOps && fresh.data.instance_id) {
        try {
          await api.waitForJob(await api.syncInstance(fresh.data.instance_id));
        } catch {
          // Non-blocking channel refresh
        }
      }
      const mappedCount = fresh.data.site_mapping?.rows?.length ?? 0;
      const appliedCount = fresh.data.operations?.length ?? stats.total;
      message.success(
        mappedCount > 0
          ? tr(
              `已成功应用 ${mappedCount} 项模型名称映射`,
              `Applied ${mappedCount} model route mappings to site`,
            )
          : tr(
              `已成功应用全部 ${appliedCount} 项变更`,
              `Applied all ${appliedCount} changes to site`,
            ),
      );
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['agent-change-detail', artifact.id] }),
        queryClient.invalidateQueries({ queryKey: ['agent-session'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-records'] }),
        queryClient.invalidateQueries({ queryKey: ['changes'] }),
        queryClient.invalidateQueries({ queryKey: ['site-pricing'] }),
        queryClient.invalidateQueries({ queryKey: ['channels'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-configs'] }),
      ]);
    } catch (err) {
      message.error(err instanceof Error ? err.message : tr('应用变更失败', 'Failed to apply changes'));
    } finally {
      setBusyAction(null);
    }
  }, [artifact.id, stats.total, message, queryClient, tr]);

  const handleRollback = useCallback(async () => {
    setBusyAction('rollback');
    try {
      const fresh = await api.getChange(artifact.id);
      const job = await api.rollbackChange(
        fresh.id,
        fresh.version,
        `agent-rollback-${fresh.id}-v${fresh.version}`,
      );
      await api.waitForJob(job);
      const hasChannelRouteOps = (fresh.data.operations ?? []).some(
        (op) => op.target === 'channel_mapping' || op.target === 'channel_models',
      );
      if (hasChannelRouteOps && fresh.data.instance_id) {
        try {
          await api.waitForJob(await api.syncInstance(fresh.data.instance_id));
        } catch {
          // Non-blocking channel refresh
        }
      }
      message.success(
        tr(
          '已撤回本次站点变更，恢复原有配置',
          'Rolled back site changes and restored previous configuration',
        ),
      );
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['agent-change-detail', artifact.id] }),
        queryClient.invalidateQueries({ queryKey: ['agent-session'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-records'] }),
        queryClient.invalidateQueries({ queryKey: ['changes'] }),
        queryClient.invalidateQueries({ queryKey: ['site-pricing'] }),
        queryClient.invalidateQueries({ queryKey: ['channels'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-configs'] }),
      ]);
    } catch (err) {
      message.error(err instanceof Error ? err.message : tr('撤回变更失败', 'Failed to roll back changes'));
    } finally {
      setBusyAction(null);
    }
  }, [artifact.id, message, queryClient, tr]);

  const isApplied = status === 'applied' || status === 'reconciled';
  const isReconciled = status === 'reconciled';
  const isRolledBack = status === 'rolled_back';
  const isRejected = status === 'rejected';
  const canApply = status === 'previewed' || status === 'rolled_back' || status === 'partial';

  const cardTitle =
    artifact.change_type === 'site_mapping'
      ? tr('站点渠道路由变更', 'Site Channel Route Changes')
      : tr('站点模型价格变更', 'Site Model Price Changes');

  const previewLimit = 3;
  const visibleRows = expanded ? diffRows : diffRows.slice(0, previewLimit);
  const visibleMappingRows = expanded ? siteMappingRows : siteMappingRows.slice(0, previewLimit);
  const resolvedSite =
    siteName ||
    (change?.data?.instance_id && lookups?.siteNameById.get(change.data.instance_id)) ||
    tr('当前站点', 'Current Site');

  return (
    <div
      className={styles['card']}
      data-state={isApplied ? 'applied' : isRolledBack || isRejected ? 'muted' : 'pending'}
    >
      <div className={styles['header']}>
        <div className={styles['header-main']}>
          <span
            className={styles['status-dot']}
            data-tone={isApplied ? 'success' : isRolledBack || isRejected ? 'muted' : undefined}
          />
          <span className={styles['title']}>{cardTitle}</span>
          <span className={styles['pill']}>{resolvedSite}</span>
          <span className={clsx(styles['pill'], styles['pill-info'])}>
            {stats.isSiteMapping
              ? tr(`共 ${stats.total} 项名称映射`, `${stats.total} route mappings`)
              : tr(`共 ${stats.total} 项修改`, `${stats.total} changes`)}
          </span>
          {stats.priceAdjust > 0 && (
            <span className={clsx(styles['pill'], styles['pill-warn'])}>
              {tr(`${stats.priceAdjust} 项价格调整`, `${stats.priceAdjust} price changes`)}
            </span>
          )}
          {stats.scheduleChange > 0 && (
            <span className={clsx(styles['pill'], styles['pill-warn'])}>
              {tr(`${stats.scheduleChange} 项分时调整`, `${stats.scheduleChange} schedule changes`)}
            </span>
          )}
          {stats.aligned > 0 && (
            <span className={styles['pill']}>
              {tr(`${stats.aligned} 项精度对齐`, `${stats.aligned} precision aligned`)}
            </span>
          )}
        </div>

        <div className={styles['actions']}>
          {isApplied && (
            <>
              <span className={styles['applied-badge']}>
                <CheckOutlined />
                <span>{isReconciled ? tr('已对账', 'Reconciled') : tr('已生效', 'Applied')}</span>
              </span>
              <button
                type="button"
                className={styles['ghost-btn']}
                disabled={busyAction !== null}
                onClick={() => void handleRollback()}
              >
                {busyAction === 'rollback' ? <LoadingOutlined /> : <RollbackOutlined />}
                <span>
                  {busyAction === 'rollback'
                    ? tr('撤回中...', 'Rolling back...')
                    : tr('撤回变更', 'Rollback')}
                </span>
              </button>
            </>
          )}
          {isRolledBack && <span className={styles['pill']}>{tr('已撤回', 'Rolled Back')}</span>}
          {isRejected && <span className={styles['pill']}>{tr('已拒绝', 'Rejected')}</span>}
          {canApply && (
            <button
              type="button"
              className={styles['confirm-btn']}
              disabled={busyAction !== null}
              onClick={() => void handleApply()}
            >
              {busyAction === 'apply' ? <LoadingOutlined /> : <CheckOutlined />}
              <span>
                {busyAction === 'apply'
                  ? tr('正在应用变更...', 'Applying...')
                  : isRolledBack
                    ? tr('重新应用变更', 'Re-apply Changes')
                    : tr('确认应用变更', 'Confirm & Write Back')}
              </span>
            </button>
          )}
        </div>
      </div>

      {changeQuery.isLoading && diffRows.length === 0 && siteMappingRows.length === 0 ? (
        <div className={styles['loading-row']}>
          <LoadingOutlined />
          <span>{tr('正在加载变更前后对比明细...', 'Loading before/after comparison details...')}</span>
        </div>
      ) : siteMappingRows.length > 0 ? (
        <div className={styles['diff-wrap']}>
          <table className={styles['diff-table']}>
            <thead>
              <tr>
                <th>{tr('所属渠道', 'Channel')}</th>
                <th>{tr('修改前 · 原对外名称', 'Before · Old Outbound Name')}</th>
                <th className={styles['diff-th-center']} aria-hidden="true" />
                <th>{tr('修改后 · 新对外标准名', 'After · New Outbound Name')}</th>
                <th>
                  {tr('渠道上游接口 ID（转发保持不变）', 'Channel Upstream ID (Unchanged)')}
                </th>
                <th className={styles['diff-th-center']}>{tr('变更方式', 'Mode')}</th>
              </tr>
            </thead>
            <tbody>
              {visibleMappingRows.map((row, idx) => {
                const cid = String(row.channel_id ?? '');
                const targetName = row.alias || row.downstream_model;
                const vMeta = resolveVendorMeta(undefined, targetName || row.upstream_model);
                const vSlug = vMeta.key !== 'other' ? vMeta.key : targetName;
                const isRenamed = row.alias !== row.downstream_model;
                const replacesOld =
                  isRenamed && removedOldModelsSet.has(`${cid}\x00${row.downstream_model}`);
                const modeLabel = !isRenamed
                  ? tr('校准上游绑定', 'Align upstream')
                  : replacesOld
                    ? tr('替换为标准名', 'Rename outbound')
                    : tr('新增标准名（保留原名）', 'Add alias (keep old)');
                const modeTone = isRenamed && replacesOld ? 'success' : 'info';

                return (
                  <tr key={row.offering_id || `${cid}:${row.downstream_model}:${idx}`}>
                    <td style={{ whiteSpace: 'nowrap' }}>
                      {cid ? (
                        <ChannelInlineLink rawText={cid} variant="inline" />
                      ) : (
                        <span>—</span>
                      )}
                    </td>
                    <td>
                      <ModelInlineLink
                        modelName={row.downstream_model}
                        vendorSlug={vSlug}
                        channelHint={cid}
                        variant="table"
                      />
                    </td>
                    <td className={styles['arrow-cell']} aria-hidden="true">
                      →
                    </td>
                    <td>
                      <span className={clsx(styles['route-name-cell'], styles['route-name-new'])}>
                        <LobeIcon name={vSlug} modelId={targetName} size={15} />
                        <span>{targetName}</span>
                      </span>
                    </td>
                    <td>
                      <Tooltip
                        title={tr(
                          `调用方将统一使用左侧的新对外标准名「${targetName}」请求网关；网关向该渠道服务器转发请求时会自动映射为此上游接口 ID（${row.upstream_model}），必须保持渠道上游真实 ID 不变才能正常调用。`,
                          `Callers use the new canonical outbound name "${targetName}"; New API forwards the request to this channel's upstream provider model ID (${row.upstream_model}), which must stay unchanged.`,
                        )}
                      >
                        <span className={styles['upstream-keep-badge']}>
                          {row.upstream_model}
                        </span>
                      </Tooltip>
                    </td>
                    <td style={{ textAlign: 'center', whiteSpace: 'nowrap' }}>
                      <span
                        className={clsx(
                          styles['pill'],
                          modeTone === 'success' && styles['pill-success'],
                          modeTone === 'info' && styles['pill-info'],
                        )}
                      >
                        {modeLabel}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>

          {siteMappingRows.length > previewLimit && (
            <button
              type="button"
              className={styles['expand-bar']}
              onClick={() => setExpanded((prev) => !prev)}
            >
              <span>
                {expanded
                  ? tr('收起名称映射明细 ▴', 'Collapse route mappings ▴')
                  : tr(
                      `展开查看全部 ${siteMappingRows.length} 项名称映射明细 ▾`,
                      `View all ${siteMappingRows.length} route mappings ▾`,
                    )}
              </span>
            </button>
          )}
        </div>
      ) : diffRows.length > 0 ? (
        <div className={styles['diff-wrap']}>
          {diffRows.every((r) => r.target === 'model_pricing') ? (
            <table className={styles['diff-table']}>
              <thead>
                <tr>
                  <th rowSpan={2}>{tr('模型与所属渠道', 'Outbound Model & Channel')}</th>
                  <th colSpan={4} className={styles['diff-th-group']}>
                    {tr('修改前 · 站点现价（$ / 1M）', 'Current Site Price ($ / 1M)')}
                  </th>
                  <th
                    colSpan={4}
                    className={clsx(styles['diff-th-group'], styles['diff-th-group-after'])}
                  >
                    {tr('修改后 · 目标新价（$ / 1M）', 'Target Site Price ($ / 1M)')}
                  </th>
                  <th rowSpan={2} className={styles['diff-th-center']}>
                    {tr('变更说明', 'vs. Current Site')}
                  </th>
                </tr>
                <tr>
                  <th className={clsx(styles['diff-th-sub'], styles['diff-th-sub-first'])}>
                    {tr('输入', 'Input')}
                  </th>
                  <th className={styles['diff-th-sub']}>{tr('输出', 'Output')}</th>
                  <th className={styles['diff-th-sub']}>{tr('缓存读', 'Cache R')}</th>
                  <th className={clsx(styles['diff-th-sub'], styles['diff-th-sub-last'])}>
                    {tr('缓存写', 'Cache W')}
                  </th>
                  <th className={clsx(styles['diff-th-sub'], styles['diff-th-sub-first'])}>
                    {tr('输入', 'Input')}
                  </th>
                  <th className={styles['diff-th-sub']}>{tr('输出', 'Output')}</th>
                  <th className={styles['diff-th-sub']}>{tr('缓存读', 'Cache R')}</th>
                  <th className={clsx(styles['diff-th-sub'], styles['diff-th-sub-last'])}>
                    {tr('缓存写', 'Cache W')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {visibleRows.map((row) => (
                  <tr key={row.key}>
                    <td>
                      <div className={styles['model-cell']}>
                        <ModelInlineLink
                          modelName={row.modelName}
                          vendorSlug={row.vendorSlug}
                          channelHint={row.channelIds[0] || row.channelLabel}
                          variant="table"
                        />
                        {row.channelIds.length > 0 ? (
                          <div className={styles['channel-chips-row']}>
                            {row.channelIds.map((cid) => (
                              <ChannelInlineLink key={cid} rawText={cid} variant="inline" />
                            ))}
                          </div>
                        ) : row.channelLabel ? (
                          <div className={styles['channel-chips-row']}>
                            <ChannelInlineLink rawText={row.channelLabel} variant="inline" />
                          </div>
                        ) : null}
                      </div>
                    </td>
                    {renderFourDimCells(row.beforePres, expanded, false, tr)}
                    {renderFourDimCells(row.afterPres, expanded, true, tr)}
                    <td style={{ textAlign: 'center', whiteSpace: 'nowrap' }}>
                      <span
                        className={clsx(
                          styles['pill'],
                          row.deltaTone === 'warn' && styles['pill-warn'],
                          row.deltaTone === 'success' && styles['pill-success'],
                          row.deltaTone === 'info' && styles['pill-info'],
                        )}
                      >
                        {row.deltaLabel}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <>
              <div className={styles['diff-head']}>
                <span>{tr('模型与所属渠道', 'Model & Channel')}</span>
                <span>{tr('修改前', 'Before')}</span>
                <span />
                <span>{tr('修改后', 'After')}</span>
                <span>{tr('变更说明', 'Change')}</span>
              </div>

              {visibleRows.map((row) => (
                <div key={row.key} className={styles['diff-row']}>
                  <div className={styles['model-cell']}>
                    <ModelInlineLink
                      modelName={row.modelName}
                      vendorSlug={row.vendorSlug}
                      channelHint={row.channelIds[0] || row.channelLabel}
                      variant="table"
                    />
                    {row.channelIds.length > 0 && (
                      <div className={styles['channel-chips-row']}>
                        {row.channelIds.map((cid) => (
                          <ChannelInlineLink key={cid} rawText={cid} variant="inline" />
                        ))}
                      </div>
                    )}
                  </div>

                  <div className={clsx(styles['rate-cell'], styles['rate-before'])}>
                    <span className={styles['rate-line']}>{row.beforeText || '—'}</span>
                  </div>

                  <div className={styles['arrow-cell']} aria-hidden="true">
                    →
                  </div>

                  <div className={clsx(styles['rate-cell'], styles['rate-after'])}>
                    <span className={styles['rate-line']}>{row.afterText || '—'}</span>
                  </div>

                  <div className={styles['delta-cell']}>
                    <span
                      className={clsx(
                        styles['pill'],
                        row.deltaTone === 'warn' && styles['pill-warn'],
                        row.deltaTone === 'success' && styles['pill-success'],
                        row.deltaTone === 'info' && styles['pill-info'],
                      )}
                    >
                      {row.deltaLabel}
                    </span>
                  </div>
                </div>
              ))}
            </>
          )}

          <button
            type="button"
            className={styles['expand-bar']}
            onClick={() => setExpanded((prev) => !prev)}
          >
            <span>
              {expanded
                ? tr('收起修改明细 ▴', 'Collapse details ▴')
                : diffRows.length > previewLimit
                  ? tr(
                      `展开查看全部 ${diffRows.length} 项修改明细（含全部四项价格对比）▾`,
                      `View all ${diffRows.length} changes (full 4-price comparison) ▾`,
                    )
                  : tr('展开查看完整时段与字段对比 ▾', 'View full schedule & field details ▾')}
            </span>
          </button>
        </div>
      ) : null}
    </div>
  );
}

function ReviewArtifactCard({
  artifact,
  lookups,
}: {
  artifact: AgentArtifact;
  lookups?: AgentLookupMaps;
}) {
  const { locale, tr } = useI18n();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [busyAction, setBusyAction] = useState<'approve' | 'reject' | null>(null);
  const [expanded, setExpanded] = useState(false);

  const reviewQuery = useQuery({
    queryKey: ['agent-review-detail', artifact.id],
    queryFn: () => api.getReview(artifact.id),
    staleTime: 5000,
  });

  const review = reviewQuery.data;
  const rData: Partial<ReviewData> = review?.data ?? {};
  const status = rData.status || artifact.status || 'pending';
  const pType = rData.type || artifact.proposal_type || 'mapping';

  const offeringId = rData.offering_id || artifact.offering_id || '';
  const modelId = rData.model_id || artifact.model_id || '';
  const offerRes = offeringId ? lookups?.offeringById.get(offeringId) : undefined;
  const modelRes = modelId ? lookups?.modelById.get(modelId) : undefined;

  const chId = offerRes?.data?.channel_id !== undefined ? String(offerRes.data.channel_id) : '';
  const channelLabel =
    (chId && lookups?.channelNameById.get(`${offerRes?.data?.instance_id || 'default'}:${chId}`)) ||
    (chId && lookups?.channelNameById.get(chId)) ||
    (chId ? tr(`渠道 #${chId}`, `Channel #${chId}`) : tr('站点渠道', 'Site Channel'));

  const downstreamName =
    offerRes?.data?.downstream_model ||
    offerRes?.data?.upstream_model ||
    artifact.label
      .replace(/^(?:模型映射提案|Model\s*Mapping\s*Proposal)\s*·\s*/i, '')
      .replace(/\s*→.*$/, '') ||
    tr('渠道模型', 'Channel Model');
  const upstreamSlug = offerRes?.data?.upstream_model || '';

  const targetModelName =
    modelRes?.data?.display_name ||
    modelRes?.data?.official_id ||
    (rData.data?.official_id as string | undefined) ||
    tr('标准模型', 'Canonical Model');
  const targetVendor =
    resolveSourceLabel(
      modelRes?.data?.publisher_id ||
        modelRes?.data?.source_id ||
        (rData.data?.publisher_id as string | undefined),
      lookups,
      locale,
    ) || tr('官方目录', 'Official Catalog');
  const iconMeta = resolveVendorMeta(
    modelRes?.data?.publisher_id || (rData.data?.publisher_id as string | undefined),
    targetModelName || downstreamName,
  );
  const iconSlug = iconMeta.key !== 'other' ? iconMeta.key : downstreamName;

  const handleApprove = useCallback(async () => {
    setBusyAction('approve');
    try {
      const fresh = await api.getReview(artifact.id);
      await api.approveReview(fresh.id, fresh.version);
      message.success(
        tr(
          `已确认应用：${downstreamName} → ${targetModelName}`,
          `Confirmed & applied: ${downstreamName} → ${targetModelName}`,
        ),
      );
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['agent-review-detail', artifact.id] }),
        queryClient.invalidateQueries({ queryKey: ['agent-session'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-records'] }),
        queryClient.invalidateQueries({ queryKey: ['offerings'] }),
        queryClient.invalidateQueries({ queryKey: ['models'] }),
        queryClient.invalidateQueries({ queryKey: ['prices'] }),
      ]);
    } catch (err) {
      message.error(err instanceof Error ? err.message : tr('确认变更失败', 'Failed to confirm change'));
    } finally {
      setBusyAction(null);
    }
  }, [artifact.id, downstreamName, targetModelName, message, queryClient, tr]);

  const handleReject = useCallback(async () => {
    setBusyAction('reject');
    try {
      const fresh = await api.getReview(artifact.id);
      await api.rejectReview(
        fresh.id,
        fresh.version,
        tr('用户在智能体对话中忽略该项', 'Rejected by user in Agent chat'),
      );
      message.info(tr('已忽略该变更项', 'Change item rejected'));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['agent-review-detail', artifact.id] }),
        queryClient.invalidateQueries({ queryKey: ['agent-session'] }),
        queryClient.invalidateQueries({ queryKey: ['agent-records'] }),
      ]);
    } catch (err) {
      message.error(err instanceof Error ? err.message : tr('操作失败', 'Operation failed'));
    } finally {
      setBusyAction(null);
    }
  }, [artifact.id, message, queryClient, tr]);

  const isApproved = status === 'approved' || status === 'auto_applied';
  const isRejected = status === 'rejected';
  const isPending = status === 'pending';

  const title =
    pType === 'mapping'
      ? tr('模型标准身份关联确认', 'Model Identity Mapping Confirmation')
      : pType === 'catalog_upsert'
        ? tr('官方目录与价格更新确认', 'Catalog & Price Update Confirmation')
        : tr('数据变更确认', 'Data Change Confirmation');

  const upsertSummary = useMemo(() => {
    if (pType !== 'catalog_upsert' || !rData.data) return '';
    const d = rData.data;
    if (Array.isArray(d.components)) {
      const inC = d.components.find((c: any) => c.dimension === 'input');
      const outC = d.components.find((c: any) => c.dimension === 'output');
      const sym = String(d.currency || 'USD').toUpperCase() === 'CNY' ? '¥' : '$';
      if (inC?.amount && outC?.amount) {
        return tr(
          `输入 ${sym}${inC.amount} · 输出 ${sym}${outC.amount} / 1M`,
          `Input ${sym}${inC.amount} · Output ${sym}${outC.amount} / 1M`,
        );
      }
    }
    return d.official_id
      ? tr(`新增标准模型：${String(d.official_id)}`, `New canonical model: ${String(d.official_id)}`)
      : tr('补充目录价格数据', 'Update catalog pricing');
  }, [pType, rData.data, tr]);

  return (
    <div
      className={styles['card']}
      data-state={isApproved ? 'applied' : isRejected ? 'muted' : 'pending'}
    >
      <div className={styles['header']}>
        <div className={styles['header-main']}>
          <span
            className={styles['status-dot']}
            data-tone={isApproved ? 'success' : isRejected ? 'muted' : undefined}
          />
          <span className={styles['title']}>{title}</span>
          {chId ? (
            <ChannelInlineLink rawText={chId} variant="inline" />
          ) : (
            <span className={styles['pill']}>{channelLabel}</span>
          )}
        </div>

        <div className={styles['actions']}>
          {isApproved && (
            <span className={styles['applied-badge']}>
              <CheckOutlined />
              <span>{tr('已应用', 'Applied')}</span>
            </span>
          )}
          {isRejected && <span className={styles['pill']}>{tr('已忽略', 'Rejected')}</span>}
          {isPending && (
            <>
              <button
                type="button"
                className={styles['ghost-btn']}
                disabled={busyAction !== null}
                onClick={() => void handleReject()}
              >
                <span>{tr('忽略', 'Reject')}</span>
              </button>
              <button
                type="button"
                className={styles['confirm-btn']}
                disabled={busyAction !== null}
                onClick={() => void handleApprove()}
              >
                {busyAction === 'approve' ? <LoadingOutlined /> : <CheckOutlined />}
                <span>
                  {busyAction === 'approve'
                    ? tr('正在应用...', 'Applying...')
                    : tr('确认应用', 'Confirm & Apply')}
                </span>
              </button>
            </>
          )}
        </div>
      </div>

      {pType === 'mapping' ? (
        <div className={styles['mapping-diagram']}>
          <div className={styles['mapping-box']}>
            <span className={styles['mapping-caption']}>
              {tr('当前站点渠道模型', 'Site Channel Offering')}
            </span>
            <div className={styles['mapping-primary']}>
              <ModelInlineLink
                modelName={downstreamName}
                vendorSlug={iconSlug}
                channelHint={chId || channelLabel}
                variant="table"
              />
            </div>
            <span className={styles['mapping-sub']}>
              {channelLabel}
              {upstreamSlug && upstreamSlug !== downstreamName
                ? tr(` · 上游 ${upstreamSlug}`, ` · Upstream ${upstreamSlug}`)
                : ''}
            </span>
          </div>

          <div className={styles['arrow-cell']} aria-hidden="true">
            →
          </div>

          <div className={clsx(styles['mapping-box'], styles['mapping-box-target'])}>
            <span className={styles['mapping-caption']}>
              {tr('关联至标准官方模型', 'Map to Canonical Model')}
            </span>
            <div className={styles['mapping-primary']}>
              <LobeIcon name={iconSlug} modelId={targetModelName} size={16} />
              <span>{targetModelName}</span>
            </div>
            <span className={styles['mapping-sub']}>
              {tr(`厂商目录：${targetVendor}`, `Catalog Vendor: ${targetVendor}`)}
            </span>
          </div>
        </div>
      ) : (
        <div className={styles['mapping-diagram']}>
          <div className={styles['mapping-box']}>
            <span className={styles['mapping-caption']}>{tr('更新来源', 'Source')}</span>
            <div className={styles['mapping-primary']}>
              <LobeIcon name={iconSlug} modelId={targetModelName} size={16} />
              <span>{targetVendor}</span>
            </div>
          </div>
          <div className={styles['arrow-cell']} aria-hidden="true">
            →
          </div>
          <div className={clsx(styles['mapping-box'], styles['mapping-box-target'])}>
            <span className={styles['mapping-caption']}>
              {tr('写入本地标准目录', 'Write to Local Catalog')}
            </span>
            <div className={styles['mapping-primary']}>
              <span>{upsertSummary || targetModelName}</span>
            </div>
          </div>
        </div>
      )}

      {(rData.reason || (rData.literal_claims && rData.literal_claims.length > 0)) && (
        <>
          {expanded && (
            <div
              style={{
                padding: '8px 16px 12px',
                fontSize: '12px',
                color: 'var(--ink-2)',
                borderTop: '1px solid var(--border-soft)',
              }}
            >
              {rData.reason && (
                <div>
                  {tr('说明：', 'Notes: ')}
                  {rData.reason}
                </div>
              )}
              {rData.literal_claims?.map((claim, idx) => (
                <div key={idx}>
                  {tr('核验摘录：', 'Evidence quote: ')}
                  {claim}
                </div>
              ))}
            </div>
          )}
          <button
            type="button"
            className={styles['expand-bar']}
            onClick={() => setExpanded((prev) => !prev)}
          >
            <span>
              {expanded
                ? tr('收起详情说明 ▴', 'Hide details ▴')
                : tr('查看匹配依据与说明 ▾', 'View matching basis & notes ▾')}
            </span>
          </button>
        </>
      )}
    </div>
  );
}

export function AgentArtifactsSection({
  artifacts,
  lookups,
  siteName,
}: {
  artifacts?: AgentArtifact[];
  lookups?: AgentLookupMaps;
  siteName?: string;
}) {
  const { tr } = useI18n();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [batchApproving, setBatchApproving] = useState(false);

  const list = artifacts ?? [];
  const pendingReviews = useMemo(
    () => list.filter((a) => a.kind === 'review' && a.status === 'pending'),
    [list],
  );

  const handleBatchApprove = useCallback(async () => {
    if (pendingReviews.length === 0) return;
    setBatchApproving(true);
    let okCount = 0;
    try {
      for (const art of pendingReviews) {
        const fresh = await api.getReview(art.id);
        if (fresh.data.status === 'pending') {
          await api.approveReview(fresh.id, fresh.version);
          okCount += 1;
        }
      }
      if (okCount > 0) {
        message.success(
          tr(
            `已一键确认并应用 ${okCount} 项变更`,
            `Confirmed and applied ${okCount} changes`,
          ),
        );
      }
      await queryClient.invalidateQueries();
    } catch (err) {
      message.error(
        err instanceof Error ? err.message : tr('批量确认部分未完成', 'Batch confirmation partially failed'),
      );
    } finally {
      setBatchApproving(false);
    }
  }, [pendingReviews, message, queryClient, tr]);

  if (list.length === 0) return null;

  return (
    <div className={styles['card-list']}>
      {pendingReviews.length >= 2 && (
        <div className={styles['batch-bar']}>
          <span>
            {tr(
              `本轮生成了 ${pendingReviews.length} 项待确认变更，核对无误可一键全部应用`,
              `${pendingReviews.length} pending changes generated in this turn — review and apply all at once`,
            )}
          </span>
          <button
            type="button"
            className={styles['confirm-btn']}
            disabled={batchApproving}
            onClick={() => void handleBatchApprove()}
          >
            {batchApproving ? <LoadingOutlined /> : <CheckOutlined />}
            <span>
              {batchApproving
                ? tr('正在批量应用...', 'Applying all...')
                : tr(`一键确认全部 (${pendingReviews.length})`, `Confirm All (${pendingReviews.length})`)}
            </span>
          </button>
        </div>
      )}

      {list.map((art) =>
        art.kind === 'change' ? (
          <ChangeArtifactCard
            key={`change-${art.id}`}
            artifact={art}
            lookups={lookups}
            siteName={siteName}
          />
        ) : (
          <ReviewArtifactCard
            key={`review-${art.id}`}
            artifact={art}
            lookups={lookups}
          />
        ),
      )}
    </div>
  );
}
