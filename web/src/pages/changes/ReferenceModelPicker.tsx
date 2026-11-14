import React from 'react';
import { createPortal } from 'react-dom';
import { Input, Select } from 'antd';
import { DownOutlined, SearchOutlined } from '../../components/icons';
import { LobeIcon } from '../../components/LobeIcon';
import { useI18n } from '../../i18n';
import { computeModelSimilarity } from '../models/modelMatching';
import styles from './ChangesPage.module.css';

export interface ReferenceSourceOption {
  value: string; // 'official' | sourceId | 'custom'
  label: string;
}

export interface CatalogPriceCandidate {
  priceId: string;
  modelResourceId: string;
  officialId: string;
  publisherId: string;
  vendorName: string;
  sourceId: string;
  sourceName: string;
  basis: string;
  currency: string;
  priceHint: string;
}

interface ReferenceModelPickerProps {
  outboundModel: string;
  sourceKey: string;
  selectedPriceId?: string;
  multiplier: string;
  sourceOptions: ReferenceSourceOption[];
  candidatesInSource: CatalogPriceCandidate[];
  activeCandidate?: CatalogPriceCandidate;
  disabled?: boolean;
  onSourceChange: (nextSourceKey: string) => void;
  onModelSelect: (candidate: CatalogPriceCandidate) => void;
  onMultiplierChange: (nextMultiplier: string) => void;
}

export const ReferenceModelPicker: React.FC<ReferenceModelPickerProps> = ({
  outboundModel,
  sourceKey,
  multiplier,
  sourceOptions,
  candidatesInSource,
  activeCandidate,
  disabled,
  onSourceChange,
  onModelSelect,
  onMultiplierChange,
}) => {
  const { tr } = useI18n();
  const [open, setOpen] = React.useState(false);
  const [query, setQuery] = React.useState('');
  const [activeIndex, setActiveIndex] = React.useState(0);
  const [editingMult, setEditingMult] = React.useState(false);
  const [multInputVal, setMultInputVal] = React.useState(multiplier || '1');

  const triggerRef = React.useRef<HTMLButtonElement>(null);
  const popoverRef = React.useRef<HTMLDivElement>(null);
  const searchInputRef = React.useRef<any>(null);

  const [rect, setRect] = React.useState<{
    top: number;
    left: number;
    width: number;
    openUpward: boolean;
  } | null>(null);

  React.useEffect(() => {
    if (!editingMult) {
      setMultInputVal(multiplier || '1');
    }
  }, [multiplier, editingMult]);

  const rankedCandidates = React.useMemo(() => {
    const q = query.trim().toLowerCase();
    const scored = candidatesInSource
      .map((c) => {
        const sim = computeModelSimilarity(outboundModel, c.officialId, c.basis);
        return { ...c, similarity: sim.similarity };
      })
      .filter((c) => {
        if (!q) return true;
        return (
          c.officialId.toLowerCase().includes(q) ||
          c.vendorName.toLowerCase().includes(q) ||
          c.sourceName.toLowerCase().includes(q)
        );
      });

    scored.sort(
      (a, b) =>
        b.similarity - a.similarity ||
        (a.officialId.includes('/') ? 1 : 0) - (b.officialId.includes('/') ? 1 : 0) ||
        a.officialId.localeCompare(b.officialId),
    );
    return scored.slice(0, 60);
  }, [candidatesInSource, outboundModel, query]);

  const updateRect = React.useCallback(() => {
    const el = triggerRef.current;
    if (!el) return;
    const box = el.getBoundingClientRect();
    const spaceBelow = window.innerHeight - box.bottom;
    const openUpward = spaceBelow < 310 && box.top > 330;
    const width = Math.max(box.width, 360);
    const left = Math.min(box.left, Math.max(12, window.innerWidth - width - 16));
    const top = openUpward ? Math.max(12, box.top - 6) : box.bottom + 4;
    setRect({ top, left, width, openUpward });
  }, []);

  React.useEffect(() => {
    if (!open) return;
    updateRect();
    const timer = window.setTimeout(() => {
      searchInputRef.current?.focus?.();
    }, 10);
    const onWin = () => updateRect();
    window.addEventListener('scroll', onWin, true);
    window.addEventListener('resize', onWin);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('scroll', onWin, true);
      window.removeEventListener('resize', onWin);
    };
  }, [open, updateRect]);

  React.useEffect(() => {
    if (!open) return;
    const onDown = (ev: MouseEvent) => {
      const t = ev.target as Node | null;
      if (!t) return;
      if (triggerRef.current?.contains(t) || popoverRef.current?.contains(t)) return;
      setOpen(false);
    };
    document.addEventListener('mousedown', onDown);
    return () => document.removeEventListener('mousedown', onDown);
  }, [open]);

  React.useEffect(() => {
    setActiveIndex(0);
  }, [query, open]);

  const handleSelectCandidate = (cand: CatalogPriceCandidate) => {
    onModelSelect(cand);
    setOpen(false);
    setQuery('');
  };

  const handleSearchKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') {
      setOpen(false);
      return;
    }
    if (rankedCandidates.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActiveIndex((i) => (i + 1) % rankedCandidates.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActiveIndex((i) => (i - 1 + rankedCandidates.length) % rankedCandidates.length);
    } else if (e.key === 'Enter' && rankedCandidates[activeIndex]) {
      e.preventDefault();
      handleSelectCandidate(rankedCandidates[activeIndex]);
    }
  };

  const commitMultiplier = (raw: string) => {
    const cleaned = raw.trim();
    const num = Number(cleaned);
    if (cleaned && Number.isFinite(num) && num >= 0) {
      onMultiplierChange(cleaned);
    } else {
      setMultInputVal(multiplier || '1');
    }
    setEditingMult(false);
  };

  const isCustom = sourceKey === 'custom';

  return (
    <div className={styles['ref-selector-row']}>
      {/* Left narrower Select: Source / Channel */}
      <Select
        size="small"
        aria-label={tr(`${outboundModel} 参考价格来源`, `${outboundModel} reference price source`)}
        className={styles['ref-source-select']}
        disabled={disabled}
        value={sourceKey}
        options={sourceOptions}
        popupMatchSelectWidth={190}
        onChange={(nextSrc) => {
          setOpen(false);
          setQuery('');
          onSourceChange(nextSrc);
        }}
      />

      {/* Middle: Searchable Model Picker (or '—' when custom) */}
      {isCustom ? (
        <div
          className={styles['ref-model-dash-box']}
          aria-label={tr(`${outboundModel} 自定义价格模式`, `${outboundModel} custom price mode`)}
          title={tr(
            '已手动自定义价格（切换左侧来源可重新选择参考模型）',
            'Custom price mode (switch source on the left to pick a reference model)',
          )}
        >
          —
        </div>
      ) : (
        <>
          <button
            ref={triggerRef}
            type="button"
            disabled={disabled}
            aria-label={tr(`${outboundModel} 选择参考模型`, `${outboundModel} select reference model`)}
            className={styles['ref-model-trigger']}
            onClick={() => setOpen((v) => !v)}
          >
            {activeCandidate ? (
              <span className={styles['ref-model-trigger-main']}>
                <LobeIcon
                  name={activeCandidate.publisherId}
                  modelId={activeCandidate.officialId}
                  size={15}
                  hideIfUnknown
                />
                <span className={styles['ref-model-trigger-name']}>
                  {activeCandidate.officialId}
                </span>
              </span>
            ) : (
              <span className={styles['ref-model-trigger-placeholder']}>
                {tr('点击搜索参考模型...', 'Select reference model...')}
              </span>
            )}
            <DownOutlined style={{ fontSize: 11, color: 'var(--muted)', flexShrink: 0 }} />
          </button>

          {open &&
            rect &&
            createPortal(
              <div
                ref={popoverRef}
                className={styles['model-popover']}
                style={{
                  left: rect.left,
                  width: rect.width,
                  ...(rect.openUpward
                    ? { bottom: window.innerHeight - rect.top }
                    : { top: rect.top }),
                }}
              >
                <div className={styles['model-popover-search']}>
                  <Input
                    ref={searchInputRef}
                    size="small"
                    prefix={<SearchOutlined style={{ color: 'var(--muted)' }} />}
                    allowClear
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    onKeyDown={handleSearchKeyDown}
                    placeholder={tr('搜索此来源下的模型名称...', 'Search models in this source...')}
                  />
                </div>
                <div className={styles['model-popover-meta']}>
                  <span>
                    {query.trim()
                      ? tr(
                          `匹配 ${rankedCandidates.length} 个模型`,
                          `${rankedCandidates.length} matching models`,
                        )
                      : tr(
                          `按与「${outboundModel}」相似度推荐`,
                          `Recommended by similarity to "${outboundModel}"`,
                        )}
                  </span>
                  <span>{tr('点击套用价格', 'Click to apply')}</span>
                </div>
                <div className={styles['model-popover-list']} role="listbox">
                  {rankedCandidates.length === 0 ? (
                    <div className={styles['model-popover-empty']}>
                      {tr('当前来源下未找到匹配的模型', 'No matching models')}
                    </div>
                  ) : (
                    rankedCandidates.map((cand, idx) => (
                      <button
                        key={cand.priceId}
                        type="button"
                        role="option"
                        aria-selected={idx === activeIndex}
                        className={`${styles['model-popover-item']} ${idx === activeIndex ? styles['model-popover-item-active'] : ''}`}
                        onMouseEnter={() => setActiveIndex(idx)}
                        onClick={() => handleSelectCandidate(cand)}
                      >
                        <div className={styles['model-popover-item-left']}>
                          <LobeIcon
                            name={cand.publisherId}
                            modelId={cand.officialId}
                            size={17}
                            hideIfUnknown
                          />
                          <div className={styles['model-popover-item-text']}>
                            <span className={styles['model-popover-item-id']}>
                              {cand.officialId}
                            </span>
                            <span className={styles['model-popover-item-sub']}>
                              {cand.vendorName}
                              {sourceKey === 'official' ? '' : ` · ${cand.sourceName}`}
                              {cand.priceHint ? ` · ${cand.priceHint}` : ''}
                            </span>
                          </div>
                        </div>
                        <span className={styles['model-popover-sim']}>{cand.similarity}%</span>
                      </button>
                    ))
                  )}
                </div>
              </div>,
              document.body,
            )}
        </>
      )}

      {/* Right: 1̲x Underline Multiplier Control */}
      <div className={styles['mult-control']}>
        {editingMult ? (
          <span className={styles['mult-inline-input-wrap']}>
            <input
              type="text"
              inputMode="decimal"
              autoFocus
              aria-label={tr(`${outboundModel} 价格倍率`, `${outboundModel} price multiplier`)}
              className={styles['mult-inline-input']}
              value={multInputVal}
              onChange={(e) => {
                const v = e.target.value;
                setMultInputVal(v);
                const n = Number(v.trim());
                if (v.trim() !== '' && Number.isFinite(n) && n >= 0) {
                  onMultiplierChange(v.trim());
                }
              }}
              onBlur={(e) => commitMultiplier(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  commitMultiplier((e.target as HTMLInputElement).value);
                } else if (e.key === 'Escape') {
                  setMultInputVal(multiplier || '1');
                  setEditingMult(false);
                }
              }}
            />
            <span className={styles['mult-x']}>x</span>
          </span>
        ) : (
          <button
            type="button"
            disabled={disabled}
            aria-label={tr(
              `${outboundModel} 点击修改参考价乘数（当前 ${multiplier || '1'}x）`,
              `${outboundModel} edit reference multiplier (current ${multiplier || '1'}x)`,
            )}
            title={tr(
              '点击数字输入倍率（按参考价格乘以多少倍）',
              'Click number to enter multiplier applied to reference price',
            )}
            className={styles['mult-btn']}
            onClick={() => {
              setMultInputVal(multiplier || '1');
              setEditingMult(true);
            }}
          >
            <span className={styles['mult-underlined']}>{multiplier || '1'}</span>
            <span className={styles['mult-x']}>x</span>
          </button>
        )}
      </div>
    </div>
  );
};
