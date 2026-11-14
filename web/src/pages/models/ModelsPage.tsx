import React from 'react';
import { createPortal } from 'react-dom';
import { useQuery } from '@tanstack/react-query';
import { Button, Checkbox, Input, Segmented, Select, Table, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  ArrowRightOutlined,
  CloseOutlined,
  DownOutlined,
  SaveOutlined,
  SearchOutlined,
  SwapOutlined,
  SyncOutlined,
  ThunderboltOutlined,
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
import { LoadFailure, Notice, useToast } from '../../components/feedback';
import { useI18n } from '../../i18n';
import { localizeLegacyNote, localizeSourceName } from '../../i18n/catalogNames';
import { api } from '../../services/api';
import type { ModelData, PriceData, SourceData } from '../../types/api';
import { resolveVendorMeta } from '../../utils/decimalPricing';
import {
  buildOfficialModelCatalog,
  getInitialLetter,
  rankOfficialModelsForUpstream,
  type OfficialCatalogOption,
} from './modelMatching';
import { saveMappingReferencePref } from './mappingTargetPrefs';
import { useSiteModels, type SiteRoute } from './useSiteModels';
import styles from './ModelsPage.module.css';

type ClassificationMode = 'channel' | 'initial' | 'vendor';
type MappingFilter = 'all' | 'mapped' | 'unmapped' | 'dirty';

function isDraftEffectiveChange(route: SiteRoute, rawDraft?: string): boolean {
  const trimmed = (rawDraft ?? '').trim();
  if (!trimmed) return false;
  if (!route.hasExplicitMapping) return true;
  return trimmed !== route.name;
}

interface MappingTargetPickerProps {
  route: SiteRoute;
  value: string;
  catalog: OfficialCatalogOption[];
  disabled?: boolean;
  onChange: (nextValue: string, matchedOption?: OfficialCatalogOption) => void;
}

const MappingTargetPicker: React.FC<MappingTargetPickerProps> = ({
  route,
  value,
  catalog,
  disabled,
  onChange,
}) => {
  const { locale, tr } = useI18n();
  const [open, setOpen] = React.useState(false);
  const [dropdownSearch, setDropdownSearch] = React.useState('');
  const [activeIndex, setActiveIndex] = React.useState(0);
  const [rect, setRect] = React.useState<{
    top: number;
    left: number;
    width: number;
    openUpward: boolean;
  } | null>(null);

  const wrapRef = React.useRef<HTMLDivElement>(null);
  const popoverRef = React.useRef<HTMLDivElement>(null);

  const effectiveSearch = dropdownSearch.trim() || '';
  const candidates = React.useMemo(
    () => rankOfficialModelsForUpstream(route.upstream, catalog, effectiveSearch, 50),
    [route.upstream, catalog, effectiveSearch],
  );

  const updatePosition = React.useCallback(() => {
    const el = wrapRef.current;
    if (!el) return;
    const box = el.getBoundingClientRect();
    const spaceBelow = window.innerHeight - box.bottom;
    const openUpward = spaceBelow < 320 && box.top > 340;
    const width = Math.max(box.width, 380);
    const left = Math.min(box.left, Math.max(12, window.innerWidth - width - 16));
    const top = openUpward ? Math.max(12, box.top - 6) : box.bottom + 4;
    setRect({ top, left, width, openUpward });
  }, []);

  React.useEffect(() => {
    if (!open) return;
    updatePosition();
    const onScrollOrResize = () => updatePosition();
    window.addEventListener('scroll', onScrollOrResize, true);
    window.addEventListener('resize', onScrollOrResize);
    return () => {
      window.removeEventListener('scroll', onScrollOrResize, true);
      window.removeEventListener('resize', onScrollOrResize);
    };
  }, [open, updatePosition]);

  React.useEffect(() => {
    if (!open) return;
    const onMouseDown = (event: MouseEvent) => {
      const target = event.target as Node | null;
      if (!target) return;
      if (wrapRef.current?.contains(target) || popoverRef.current?.contains(target)) {
        return;
      }
      setOpen(false);
    };
    document.addEventListener('mousedown', onMouseDown);
    return () => document.removeEventListener('mousedown', onMouseDown);
  }, [open]);

  React.useEffect(() => {
    setActiveIndex(0);
  }, [effectiveSearch, open]);

  const selectCandidate = (opt: OfficialCatalogOption) => {
    onChange(opt.officialId, opt);
    setOpen(false);
    setDropdownSearch('');
  };

  const handleKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === 'Escape') {
      setOpen(false);
      return;
    }
    if (!open && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      setOpen(true);
      return;
    }
    if (!open || candidates.length === 0) return;
    if (event.key === 'ArrowDown') {
      event.preventDefault();
      setActiveIndex((prev) => (prev + 1) % candidates.length);
    } else if (event.key === 'ArrowUp') {
      event.preventDefault();
      setActiveIndex((prev) => (prev - 1 + candidates.length) % candidates.length);
    } else if (event.key === 'Enter' && candidates[activeIndex]) {
      // Only auto-pick from dropdown on Enter if dropdown search is focused or cell value is empty
      if (document.activeElement !== wrapRef.current?.querySelector('input') || !value.trim()) {
        event.preventDefault();
        selectCandidate(candidates[activeIndex]);
      } else {
        setOpen(false);
      }
    }
  };

  const dirty = isDraftEffectiveChange(route, value);
  const channelDisplay =
    route.channel.data.name ||
    tr(`渠道 #${route.channel.data.id}`, `Channel #${route.channel.data.id}`);

  return (
    <div
      ref={wrapRef}
      className={`${styles['target-input-wrap']} ${dirty ? styles['target-input-dirty'] : ''}`}
    >
      <Input
        aria-label={tr(
          `调整映射 ${channelDisplay} ${route.upstream}`,
          `Adjust mapping for ${channelDisplay} ${route.upstream}`,
        )}
        value={value}
        disabled={disabled}
        placeholder={
          route.hasExplicitMapping
            ? tr('点击输入或选择新映射模型...', 'Type or select a new target model...')
            : tr('点击输入或选择官方模型...', 'Type or select an official model...')
        }
        onFocus={() => {
          if (!disabled) setOpen(true);
        }}
        onClick={() => {
          if (!disabled) setOpen(true);
        }}
        onChange={(e) => {
          const next = e.target.value;
          const exact = catalog.find(
            (c) => c.officialId.toLowerCase() === next.trim().toLowerCase(),
          );
          onChange(next, exact);
          if (!open) setOpen(true);
        }}
        onKeyDown={handleKeyDown}
        suffix={
          value ? (
            <button
              type="button"
              className={styles['input-clear-btn']}
              aria-label={tr('清空此行调整', 'Clear adjustment for this row')}
              onClick={(e) => {
                e.stopPropagation();
                onChange('', undefined);
              }}
            >
              <CloseOutlined />
            </button>
          ) : (
            <DownOutlined className={styles['input-chevron']} />
          )
        }
      />

      {open &&
        rect &&
        createPortal(
          <div
            ref={popoverRef}
            className={styles['popover-panel']}
            style={{
              left: rect.left,
              width: rect.width,
              ...(rect.openUpward
                ? { bottom: window.innerHeight - rect.top }
                : { top: rect.top }),
            }}
          >
            <div className={styles['popover-search-row']}>
              <Input
                size="small"
                prefix={<SearchOutlined style={{ color: 'var(--muted)' }} />}
                allowClear
                value={dropdownSearch}
                onChange={(e) => setDropdownSearch(e.target.value)}
                onKeyDown={handleKeyDown}
                placeholder={tr(
                  '搜索官方模型列表（输入模型名或厂商）...',
                  'Search official models by name or vendor...',
                )}
              />
            </div>
            <div className={styles['popover-meta-row']}>
              <span>
                {effectiveSearch
                  ? tr(
                      `搜索结果 · 匹配 ${candidates.length} 个官方模型`,
                      `Search results · ${candidates.length} matching model(s)`,
                    )
                  : tr(
                      `按与「${route.upstream}」相似度推荐`,
                      `Recommended by similarity to "${route.upstream}"`,
                    )}
              </span>
              <span>{tr('点击即填入', 'Click to apply')}</span>
            </div>
            <div className={styles['popover-list']} role="listbox">
              {candidates.length === 0 ? (
                <div className={styles['popover-empty']}>
                  {tr(
                    '未找到匹配的官方模型，可直接在表格输入框中填写自定义模型名',
                    'No matching models — you can type a custom model name directly in the cell input',
                  )}
                </div>
              ) : (
                candidates.map((opt, idx) => {
                  const simTone =
                    opt.similarity >= 92
                      ? styles['sim-high']
                      : opt.similarity >= 72
                        ? styles['sim-mid']
                        : styles['sim-low'];
                  const localizedNote = localizeLegacyNote(opt.legacyNote, locale);
                  const localizedVendor = resolveVendorMeta(
                    opt.publisherId,
                    opt.officialId,
                    locale,
                  ).name;
                  const localizedSource = localizeSourceName(
                    opt.sourceId,
                    opt.sourceName,
                    locale,
                  );
                  return (
                    <button
                      key={opt.officialId}
                      type="button"
                      role="option"
                      aria-selected={idx === activeIndex}
                      className={`${styles['popover-item']} ${idx === activeIndex ? styles['popover-item-active'] : ''}`}
                      onMouseEnter={() => setActiveIndex(idx)}
                      onClick={() => selectCandidate(opt)}
                    >
                      <div className={styles['popover-item-main']}>
                        <LobeIcon name={opt.publisherId} modelId={opt.officialId} size={18} />
                        <div className={styles['popover-item-text']}>
                          <span className={styles['popover-item-id-row']}>
                            <span className={styles['popover-item-id']}>{opt.officialId}</span>
                            {opt.isLegacy && (
                              <span
                                className={styles['legacy-badge']}
                                title={
                                  localizedNote
                                    ? tr(
                                        `此模型官方现行价格表已不再提供：${localizedNote}`,
                                        `No longer in active official pricing: ${localizedNote}`,
                                      )
                                    : tr(
                                        '此模型官方现行价格表已不再提供，此处保留其历史参考定价',
                                        'No longer in active official pricing; historical reference pricing retained',
                                      )
                                }
                              >
                                {tr('旧', 'Legacy')}
                              </span>
                            )}
                          </span>
                          <span className={styles['popover-item-sub']}>
                            <span>{localizedVendor}</span>
                            <span>
                              ·{' '}
                              {opt.basis === 'official'
                                ? tr('官方价', 'Official')
                                : tr(`渠道 (${localizedSource})`, `Channel (${localizedSource})`)}
                            </span>
                            {opt.priceHint && <span>· {opt.priceHint}</span>}
                          </span>
                        </div>
                      </div>
                      <div className={styles['popover-item-right']}>
                        <span className={`${styles['sim-badge']} ${simTone}`}>
                          {opt.similarity}%
                        </span>
                      </div>
                    </button>
                  );
                })
              )}
            </div>
          </div>,
          document.body,
        )}
    </div>
  );
};

export function ModelsPage() {
  const { locale, isEn, tr } = useI18n();
  const site = useSiteModels();
  const toast = useToast();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();

  // Upper section state
  const [classification, setClassification] = React.useState<ClassificationMode>('channel');
  const [selectedLetter, setSelectedLetter] = React.useState<string>('ALL');
  const [search, setSearch] = React.useState(searchParams.get('model') ?? '');
  const [channelFilter, setChannelFilter] = React.useState<string>('all');
  const [mappingFilter, setMappingFilter] = React.useState<MappingFilter>('all');

  // Draft adjustments: offeringId -> adjusted outbound model name
  const [drafts, setDrafts] = React.useState<Record<string, string>>({});
  const [draftMatchedOpts, setDraftMatchedOpts] = React.useState<
    Record<string, OfficialCatalogOption>
  >({});
  const [keepOriginal, setKeepOriginal] = React.useState(false);
  const [saving, setSaving] = React.useState(false);
  const [smartFillCount, setSmartFillCount] = React.useState<number | null>(null);

  // Load Official Model Catalog
  const modelsQuery = useQuery({
    queryKey: ['models'],
    queryFn: () => api.listAllResources<ModelData>('models'),
  });
  const pricesQuery = useQuery({
    queryKey: ['prices'],
    queryFn: () => api.listAllResources<PriceData>('prices'),
  });
  const sourcesQuery = useQuery({
    queryKey: ['sources'],
    queryFn: () => api.listResources<SourceData>('sources', { limit: 200 }),
  });

  const officialCatalog = React.useMemo(
    () =>
      buildOfficialModelCatalog(
        modelsQuery.data?.items ?? [],
        pricesQuery.data?.items ?? [],
        sourcesQuery.data?.items ?? [],
      ).map((item) => ({
        ...item,
        vendorName: resolveVendorMeta(item.publisherId, item.officialId, locale).name,
        sourceName: localizeSourceName(item.sourceId, item.sourceName, locale),
      })),
    [modelsQuery.data, pricesQuery.data, sourcesQuery.data, locale],
  );

  // Dirty routes ready to write back
  const dirtyRoutes = React.useMemo(
    () => site.routes.filter((r) => isDraftEffectiveChange(r, drafts[r.offering.id])),
    [site.routes, drafts],
  );

  // Available initial letters across all routes
  const letterCounts = React.useMemo(() => {
    const counts = new Map<string, number>();
    for (const r of site.routes) {
      const letter = getInitialLetter(r.upstream);
      counts.set(letter, (counts.get(letter) ?? 0) + 1);
    }
    return Array.from(counts.entries()).sort((a, b) => a[0].localeCompare(b[0]));
  }, [site.routes]);

  // Filtered and classified upper routes
  const classifiedRoutes = React.useMemo(() => {
    const q = search.trim().toLowerCase();
    const list = site.routes.filter((r) => {
      if (channelFilter !== 'all' && String(r.channel.data.id) !== channelFilter) return false;
      const isDirty = isDraftEffectiveChange(r, drafts[r.offering.id]);
      if (mappingFilter === 'mapped' && !r.hasExplicitMapping) return false;
      if (mappingFilter === 'unmapped' && r.hasExplicitMapping) return false;
      if (mappingFilter === 'dirty' && !isDirty) return false;
      if (classification === 'initial' && selectedLetter !== 'ALL') {
        if (getInitialLetter(r.upstream) !== selectedLetter) return false;
      }
      if (!q) return true;
      const draftVal = drafts[r.offering.id] ?? '';
      return [
        r.channel.data.name,
        r.upstream,
        r.existingMapping,
        r.name,
        draftVal,
      ]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
        .includes(q);
    });

    const sorted = [...list];
    if (classification === 'channel') {
      sorted.sort(
        (a, b) =>
          Number(a.channel.data.id) - Number(b.channel.data.id) ||
          a.upstream.localeCompare(b.upstream, undefined, { sensitivity: 'base' }),
      );
    } else if (classification === 'initial') {
      sorted.sort(
        (a, b) =>
          getInitialLetter(a.upstream).localeCompare(getInitialLetter(b.upstream)) ||
          a.upstream.localeCompare(b.upstream, undefined, { sensitivity: 'base' }) ||
          Number(a.channel.data.id) - Number(b.channel.data.id),
      );
    } else {
      sorted.sort((a, b) => {
        const va = resolveVendorMeta(undefined, a.upstream, locale);
        const vb = resolveVendorMeta(undefined, b.upstream, locale);
        return (
          va.order - vb.order ||
          a.upstream.localeCompare(b.upstream, undefined, { sensitivity: 'base' }) ||
          Number(a.channel.data.id) - Number(b.channel.data.id)
        );
      });
    }
    return sorted;
  }, [
    site.routes,
    channelFilter,
    mappingFilter,
    classification,
    selectedLetter,
    search,
    drafts,
    locale,
  ]);

  const mappedCount = React.useMemo(
    () => site.routes.filter((r) => r.hasExplicitMapping).length,
    [site.routes],
  );
  const unmappedCount = site.routes.length - mappedCount;

  const statTiles = React.useMemo<StatTile<MappingFilter>[]>(
    () => [
      {
        key: 'all',
        label: tr('渠道上游模型总数', 'Total Upstream Models'),
        count: site.routes.length,
        tone: 'neutral',
        hint: tr(
          `来自 ${site.channels.length} 个接入渠道`,
          `Across ${site.channels.length} connected channel(s)`,
        ),
      },
      {
        key: 'mapped',
        label: tr('已设置映射', 'Mapped'),
        count: mappedCount,
        tone: mappedCount > 0 ? 'success' : 'neutral',
        hint: tr(
          `${unmappedCount} 条尚未设置显式映射`,
          `${unmappedCount} without explicit mapping`,
        ),
      },
      {
        key: 'unmapped',
        label: tr('未设置映射', 'Unmapped'),
        count: unmappedCount,
        tone: unmappedCount > 0 ? 'warn' : 'neutral',
        hint:
          unmappedCount > 0
            ? tr(
                '可点击调整列快速匹配官方模型',
                'Click the target column to match official models',
              )
            : tr('全部模型均已配置映射', 'All models have explicit mappings'),
      },
      {
        key: 'dirty',
        label: tr('待保存调整', 'Unsaved Edits'),
        count: dirtyRoutes.length,
        tone: dirtyRoutes.length > 0 ? 'accent' : 'neutral',
        hint:
          dirtyRoutes.length > 0
            ? tr('确认无误后点击下方保存并写回站点', 'Save & write back below when ready')
            : tr('当前无未保存调整', 'No unsaved mapping adjustments'),
      },
    ],
    [
      site.routes.length,
      site.channels.length,
      mappedCount,
      unmappedCount,
      dirtyRoutes.length,
      tr,
    ],
  );

  const handleDraftChange = React.useCallback(
    (offeringId: string, nextValue: string, matchedOption?: OfficialCatalogOption) => {
      setDrafts((prev) => {
        const copy = { ...prev };
        if (!nextValue) {
          delete copy[offeringId];
        } else {
          copy[offeringId] = nextValue;
        }
        return copy;
      });
      setDraftMatchedOpts((prev) => {
        const copy = { ...prev };
        if (!nextValue || !matchedOption) {
          delete copy[offeringId];
        } else {
          copy[offeringId] = matchedOption;
        }
        return copy;
      });
      if (nextValue.trim() && matchedOption) {
        saveMappingReferencePref(nextValue.trim(), {
          sourceKey:
            matchedOption.basis === 'official'
              ? 'official'
              : matchedOption.sourceId || 'official',
          modelResourceId: matchedOption.modelResourceId,
          officialId: matchedOption.officialId,
        });
      }
    },
    [],
  );

  const handleSmartFillUnmapped = () => {
    const unmapped = site.routes.filter((r) => !r.hasExplicitMapping && !r.offering.data.locked);
    if (unmapped.length === 0) {
      toast.info(
        tr(
          '所有渠道模型均已设置映射，也可直接在「调整后映射」列修改任意行',
          'All channel models already have mappings; you can still edit any row in the Adjusted Mapping column',
        ),
      );
      return;
    }
    let filled = 0;
    const nextDrafts = { ...drafts };
    const nextMatched = { ...draftMatchedOpts };
    for (const r of unmapped) {
      if (nextDrafts[r.offering.id]?.trim()) continue;
      const top = rankOfficialModelsForUpstream(r.upstream, officialCatalog, '', 1)[0];
      if (top && top.similarity >= 85) {
        nextDrafts[r.offering.id] = top.officialId;
        nextMatched[r.offering.id] = top;
        saveMappingReferencePref(top.officialId, {
          sourceKey: top.basis === 'official' ? 'official' : top.sourceId || 'official',
          modelResourceId: top.modelResourceId,
          officialId: top.officialId,
        });
        filled++;
      }
    }
    setDrafts(nextDrafts);
    setDraftMatchedOpts(nextMatched);
    if (filled > 0) {
      setSmartFillCount(filled);
    } else {
      toast.info(
        tr(
          '未找到高把握度的同名官方模型，请点击输入框从候选列表中选择',
          'No high-confidence official matches found; click an input cell to pick from candidates',
        ),
      );
    }
  };

  const handleSaveAndApply = async () => {
    if (!site.instance || dirtyRoutes.length === 0) return;
    // Validate comma / whitespace constraints before submitting
    for (const r of dirtyRoutes) {
      const target = (drafts[r.offering.id] ?? '').trim();
      if (!target || /[,\r\n\t]/.test(target)) {
        toast.error(
          tr(
            `「${r.upstream}」的调整后映射名称包含非法字符（不能包含逗号或换行）`,
            `Adjusted mapping for "${r.upstream}" contains invalid characters (no commas or line breaks allowed)`,
          ),
        );
        return;
      }
    }

    setSaving(true);
    try {
      const change = await api.previewSiteMapping({
        instance_id: site.instance.id,
        keep_original: keepOriginal,
        expected_versions: Object.fromEntries(
          dirtyRoutes.map((r) => [r.offering.id, r.offering.version]),
        ),
        routes: dirtyRoutes.map((r) => ({
          offering_id: r.offering.id,
          downstream_model: (drafts[r.offering.id] ?? '').trim(),
          upstream_model: r.upstream,
        })),
      });

      await api.waitForJob(await api.applyChange(change.id, change.version));
      await api.syncInstance(site.instance.id);

      // Persist reference source & model preference for pricing writeback
      let hasMatchedCatalogModel = false;
      for (const r of dirtyRoutes) {
        const target = (drafts[r.offering.id] ?? '').trim();
        const opt = draftMatchedOpts[r.offering.id];
        if (target && opt) {
          hasMatchedCatalogModel = true;
          saveMappingReferencePref(target, {
            sourceKey: opt.basis === 'official' ? 'official' : opt.sourceId || 'official',
            modelResourceId: opt.modelResourceId,
            officialId: opt.officialId,
          });
        }
      }
      await site.refresh();

      if (hasMatchedCatalogModel) {
        try {
          await api.matchCatalog({
            instance_id: site.instance.id,
            apply_exact: true,
            configured_only: true,
          });
          await site.refresh();
        } catch {
          // Non-blocking catalog refresh
        }
      }

      const count = dirtyRoutes.length;
      setDrafts({});
      setDraftMatchedOpts({});
      setSmartFillCount(null);
      toast.success(
        tr(
          `已成功保存并写回 ${count} 条模型映射`,
          `Saved and wrote back ${count} model mapping(s)`,
        ),
      );
    } catch (error) {
      toast.error(tr('写回站点映射失败', 'Failed to write back site mappings'), { error });
    } finally {
      setSaving(false);
    }
  };

  const upperColumns = React.useMemo<ColumnsType<SiteRoute>>(
    () => [
      {
        title: tr('渠道名称', 'Channel'),
        key: 'channel',
        width: '20%',
        render: (_, r) => {
          const enabled = Number(r.channel.data.status) === 1;
          return (
            <div className={styles['channel-cell']}>
              <LobeIcon name={r.channel.data.name} size={20} />
              <span className={styles['channel-name']}>
                {r.channel.data.name ||
                  tr(`渠道 ${r.channel.data.id}`, `Channel ${r.channel.data.id}`)}
              </span>
              <span className={styles['channel-id']}>#{r.channel.data.id}</span>
              {!enabled && (
                <Tag tone="warn" size="small">
                  {tr('未启用', 'Disabled')}
                </Tag>
              )}
            </div>
          );
        },
      },
      {
        title: tr('渠道上游模型名称', 'Upstream Model'),
        key: 'upstream',
        width: '28%',
        render: (_, r) => {
          const vendor = resolveVendorMeta(undefined, r.upstream, locale);
          return (
            <div className={styles['upstream-cell']}>
              <LobeIcon name={vendor.key} modelId={r.upstream} size={18} hideIfUnknown />
              <Tooltip title={r.upstream} placement="topLeft">
                <span className={styles['upstream-name']}>{r.upstream}</span>
              </Tooltip>
              <CopyButton
                text={r.upstream}
                label={tr('复制渠道上游模型名', 'Copy upstream model name')}
              />
            </div>
          );
        },
      },
      {
        title: tr('已有映射', 'Current Mapping'),
        key: 'existing',
        width: '24%',
        render: (_, r) => {
          if (!r.hasExplicitMapping || !r.existingMapping) {
            return <span className={styles['unmapped-label']}>{tr('未设置', 'Unmapped')}</span>;
          }
          const mappedVendor = resolveVendorMeta(undefined, r.existingMapping, locale);
          return (
            <div className={styles['upstream-cell']}>
              <LobeIcon
                name={mappedVendor.key}
                modelId={r.existingMapping}
                size={18}
                hideIfUnknown
              />
              <Tooltip title={r.existingMapping} placement="topLeft">
                <span className={styles['upstream-name']}>{r.existingMapping}</span>
              </Tooltip>
              <CopyButton
                text={r.existingMapping}
                label={tr('复制已有映射模型名', 'Copy current mapping name')}
              />
            </div>
          );
        },
      },
      {
        title: tr('调整后映射', 'Adjusted Mapping'),
        key: 'adjusted',
        width: '28%',
        render: (_, r) => (
          <MappingTargetPicker
            route={r}
            value={drafts[r.offering.id] ?? ''}
            catalog={officialCatalog}
            disabled={Boolean(r.offering.data.locked) || saving}
            onChange={(val, opt) => handleDraftChange(r.offering.id, val, opt)}
          />
        ),
      },
    ],
    [drafts, handleDraftChange, locale, officialCatalog, saving, tr],
  );

  return (
    <div className={`terminal-page ${styles['site-page']}`}>
      <PageHeader
        headingLevel={1}
        title={tr('站点模型与映射', 'Site Models & Mapping')}
        subtitle={tr(
          '将各渠道上游模型对齐为官方标准模型名称，并在写回前实时预览映射调整',
          'Align channel upstream model names to official canonical IDs and stage mapping changes before writing back',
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
                    toast.success(
                      tr(
                        '已从 New API 同步最新渠道与模型映射',
                        'Synced latest channels and model mappings from New API',
                      ),
                    ),
                  )
                  .catch((error) => toast.error(tr('同步失败', 'Sync failed'), { error }))
              }
            >
              {tr('同步站点模型', 'Sync Site Models')}
            </Button>
            <Button
              icon={<ThunderboltOutlined />}
              disabled={!site.routes.length || saving}
              onClick={handleSmartFillUnmapped}
            >
              {tr('智能填充未映射', 'Auto-Match Unmapped')}
            </Button>
            <Button onClick={() => navigate('/mapping-results')}>
              {tr('查看映射结果', 'Mapping Summary')} <ArrowRightOutlined />
            </Button>
          </>
        }
      />

      {site.error ? (
        <LoadFailure
          title={tr('读取站点模型与映射失败', 'Failed to load site models and mappings')}
          error={site.error}
          onRetry={() => void site.refresh()}
        />
      ) : !site.instance && !site.loading ? (
        <EmptyState
          title={tr('尚未连接 New API 站点', 'No New API Site Connected')}
          description={tr(
            '请先连接并同步你的 New API 站点，随后即可在此管理渠道模型映射并查看出站模型。',
            'Connect and sync your New API site first to manage channel model mappings and inspect outbound models.',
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
            selected={mappingFilter}
            onSelect={setMappingFilter}
            ariaLabel={tr('站点模型与映射统计', 'Site models and mapping statistics')}
          />

          {smartFillCount !== null && (
            <Notice
              tone="info"
              title={tr(
                `已为 ${smartFillCount} 条未映射模型填入高相似度推荐模型，请核对无误后点击「保存并写回站点」。`,
                `Auto-filled high-similarity matches for ${smartFillCount} unmapped model(s). Review and click "Save & Write Back" to apply.`,
              )}
              onClose={() => setSmartFillCount(null)}
            />
          )}

          {/* Upper Section: Channel Upstream Model Mapping */}
          <section className={styles['section-card']}>
            <div className={styles['section-header']}>
              <div>
                <h2 className={styles['section-title']}>
                  {tr('渠道上游模型与映射配置', 'Channel Upstream Models & Mapping')}
                </h2>
                <p className={styles['section-desc']}>
                  {tr(
                    '第三列仅展示站点当前已配置好的映射；点击第四列输入框可直接输入，或从按相似度排名的官方模型下弹列表中选取。',
                    'Current Mapping shows mappings already saved on the site; click Adjusted Mapping to enter a custom name or pick from official models ranked by similarity.',
                  )}
                </p>
              </div>
              <Segmented<ClassificationMode>
                value={classification}
                onChange={(val) => {
                  setClassification(val);
                  if (val !== 'initial') setSelectedLetter('ALL');
                }}
                options={[
                  { label: tr('按渠道显示', 'By Channel'), value: 'channel' },
                  { label: tr('按模型首字母', 'By Initial'), value: 'initial' },
                  { label: tr('按厂商分类', 'By Vendor'), value: 'vendor' },
                ]}
              />
            </div>

            {classification === 'initial' && letterCounts.length > 0 && (
              <div
                className={styles['letter-bar']}
                role="toolbar"
                aria-label={tr('按首字母筛选模型', 'Filter models by initial')}
              >
                <span className={styles['letter-bar-label']}>{tr('首字母：', 'Initial:')}</span>
                <button
                  type="button"
                  className={`${styles['letter-btn']} ${selectedLetter === 'ALL' ? styles['letter-btn-active'] : ''}`}
                  onClick={() => setSelectedLetter('ALL')}
                >
                  {tr('全部', 'All')}
                </button>
                {letterCounts.map(([letter, count]) => (
                  <button
                    key={letter}
                    type="button"
                    className={`${styles['letter-btn']} ${selectedLetter === letter ? styles['letter-btn-active'] : ''}`}
                    onClick={() => setSelectedLetter(letter)}
                  >
                    <span>{letter}</span>
                    <span className={styles['letter-count']}>{count}</span>
                  </button>
                ))}
              </div>
            )}

            <Toolbar className={styles['toolbar']}>
              <div className={styles['toolbar-left']}>
                <SearchInput
                  className={styles['search']}
                  value={search}
                  onChange={(val) => {
                    setSearch(val);
                    if (searchParams.has('model')) setSearchParams({});
                  }}
                  label={tr('搜索模型或渠道', 'Search models or channels')}
                  placeholder={tr(
                    '搜索渠道、上游模型或映射名称...',
                    'Search channel, upstream model, or mapping name...',
                  )}
                />
                <Select
                  aria-label={tr('筛选渠道', 'Filter by channel')}
                  value={channelFilter}
                  onChange={setChannelFilter}
                  style={{ minWidth: 185 }}
                  options={[
                    {
                      value: 'all',
                      label: tr(
                        `全部渠道 (${site.channels.length})`,
                        `All Channels (${site.channels.length})`,
                      ),
                    },
                    ...site.channels.map((c) => ({
                      value: String(c.data.id),
                      label: `${c.data.name || tr(`渠道 ${c.data.id}`, `Channel ${c.data.id}`)} (#${c.data.id})${
                        Number(c.data.status) !== 1 ? tr(' · 未启用', ' · Disabled') : ''
                      }`,
                    })),
                  ]}
                />
              </div>
              <div className={styles['toolbar-right']}>
                <span style={{ fontSize: 13, color: 'var(--muted)' }}>
                  {isEn ? (
                    <>
                      Showing{' '}
                      <strong style={{ color: 'var(--fg)' }}>{classifiedRoutes.length}</strong> /{' '}
                      {site.routes.length}
                    </>
                  ) : (
                    <>
                      显示 <strong style={{ color: 'var(--fg)' }}>{classifiedRoutes.length}</strong>{' '}
                      / {site.routes.length} 条
                    </>
                  )}
                </span>
              </div>
            </Toolbar>

            {dirtyRoutes.length > 0 && (
              <div className={styles['dirty-bar']}>
                <div className={styles['dirty-bar-info']}>
                  <SwapOutlined style={{ color: 'var(--accent)' }} />
                  {isEn ? (
                    <span>
                      <strong>{dirtyRoutes.length}</strong> mapping adjustment(s) staged — write
                      back to the site to update Mapping Summary and Pricing Writeback
                    </span>
                  ) : (
                    <span>
                      已调整 <strong>{dirtyRoutes.length}</strong>{' '}
                      条映射，确认无误后写回站点即可在「映射结果」与「倍率写回」中生效
                    </span>
                  )}
                  <Checkbox
                    checked={keepOriginal}
                    onChange={(e) => setKeepOriginal(e.target.checked)}
                  >
                    {tr('改名时保留原出站模型名', 'Keep original outbound model name when renaming')}
                  </Checkbox>
                </div>
                <div className={styles['dirty-bar-actions']}>
                  <Button
                    disabled={saving}
                    onClick={() => {
                      setDrafts({});
                      setDraftMatchedOpts({});
                    }}
                  >
                    {tr('清空调整', 'Discard Edits')}
                  </Button>
                  <Button
                    type="primary"
                    icon={<SaveOutlined />}
                    loading={saving}
                    onClick={() => void handleSaveAndApply()}
                  >
                    {tr(
                      `保存并写回站点 (${dirtyRoutes.length})`,
                      `Save & Write Back (${dirtyRoutes.length})`,
                    )}
                  </Button>
                </div>
              </div>
            )}

            <div data-tour="models-table">
              <Table<SiteRoute>
                className="data-table"
                tableLayout="fixed"
                rowKey={(r) => r.offering.id}
                columns={upperColumns}
                dataSource={classifiedRoutes}
                loading={site.loading}
                pagination={{
                  pageSize: 20,
                  showSizeChanger: true,
                  pageSizeOptions: ['15', '20', '50', '100'],
                  showTotal: (total, range) =>
                    tr(
                      `第 ${range[0]}-${range[1]} 条 / 共 ${total} 条`,
                      `${range[0]}-${range[1]} of ${total}`,
                    ),
                }}
                locale={{
                  emptyText: tr(
                    '没有符合筛选条件的渠道上游模型',
                    'No upstream models match the current filters',
                  ),
                }}
              />
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
