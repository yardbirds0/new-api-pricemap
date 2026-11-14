import React from 'react';
import clsx from 'clsx';
import { Tooltip } from 'antd';
import { StatusLabel, type StatusTone } from './StatusLabel';
import styles from './StatTiles.module.css';

export interface StatTile<K extends string> {
  key: K;
  label: React.ReactNode;
  count: number | undefined;
  tone: StatusTone;
  hint?: React.ReactNode;
  clickable?: boolean;
}

export interface StatTilesProps<K extends string> {
  tiles: readonly StatTile<K>[];
  selected?: K | readonly K[] | null;
  onSelect?: (key: K) => void;
  ariaLabel: string;
  testId?: string;
  tileTestIdPrefix?: string;
  className?: string;
}

export function StatTiles<K extends string>({
  tiles,
  selected,
  onSelect,
  ariaLabel,
  testId,
  tileTestIdPrefix,
  className,
}: StatTilesProps<K>) {
  return (
    <div
      className={clsx(styles['stat-tiles'], className)}
      style={{ '--stat-tile-count': tiles.length } as React.CSSProperties}
      role="group"
      aria-label={ariaLabel}
      data-testid={testId}
    >
      {tiles.map((tile) => {
        const isToned = tile.tone !== 'neutral' && tile.tone !== 'accent' && (tile.count ?? 0) > 0;
        const isClickable = (tile.clickable ?? true) && Boolean(onSelect);
        const isSelected =
          isClickable &&
          selected !== undefined &&
          selected !== null &&
          (Array.isArray(selected)
            ? (selected as readonly K[]).includes(tile.key)
            : selected === tile.key);

        const content = (
          <>
            <span className={styles['stat-tile-label']}>
              {tile.tone === 'neutral' ? tile.label : <StatusLabel tone={tile.tone}>{tile.label}</StatusLabel>}
            </span>
            <span className={clsx(styles['stat-tile-value'], isToned && styles[`stat-${tile.tone}`])}>
              {tile.count === undefined ? '—' : tile.count.toLocaleString()}
            </span>
          </>
        );

        const tileNode = isClickable ? (
          <button
            key={tile.key}
            type="button"
            className={clsx(styles['stat-tile'], isSelected && styles['stat-tile-active'])}
            aria-pressed={isSelected}
            onClick={() => onSelect?.(tile.key)}
            data-testid={tileTestIdPrefix ? `${tileTestIdPrefix}-${tile.key}` : undefined}
          >
            {content}
          </button>
        ) : (
          <div
            key={tile.key}
            className={clsx(styles['stat-tile'], styles['stat-tile-static'])}
            data-testid={tileTestIdPrefix ? `${tileTestIdPrefix}-${tile.key}` : undefined}
          >
            {content}
          </div>
        );

        return tile.hint ? <Tooltip key={tile.key} title={tile.hint}>{tileNode}</Tooltip> : tileNode;
      })}
    </div>
  );
}
