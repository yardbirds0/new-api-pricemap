import React from 'react';
import { Button, Tooltip } from 'antd';
import { useI18n } from '../../i18n';
import { BoxOutlined, DownOutlined, KeyOutlined, LoadingOutlined, ReloadOutlined } from '../icons';
import { LobeIcon } from '../LobeIcon';
import { SearchInput } from '../common/SearchInput';
import { ComposerPicker, ComposerPickerList } from './ComposerPicker';
import styles from './Workspace.module.css';

export interface SiteModelOption {
  key: string;
  modelName: string;
  channelId: string;
  channelName: string;
  instanceId: string;
  sourceType: 'newapi' | 'config';
  configId?: string;
}

export interface SiteModelChipProps {
  options: SiteModelOption[];
  selectedKey: string;
  siteLabel: string;
  isLoading?: boolean;
  isSyncing?: boolean;
  isDisabled?: boolean;
  emptyHint?: React.ReactNode;
  onSelect: (option: SiteModelOption) => void;
  onRefresh: () => void;
  onOpenSiteConfig: () => void;
}

const SEARCH_THRESHOLD = 8;

export function SiteModelChip({
  options,
  selectedKey,
  siteLabel,
  isLoading = false,
  isSyncing = false,
  isDisabled = false,
  emptyHint,
  onSelect,
  onRefresh,
  onOpenSiteConfig,
}: SiteModelChipProps) {
  const { tr } = useI18n();
  const [query, setQuery] = React.useState('');

  const active = React.useMemo(
    () => options.find((item) => item.key === selectedKey) ?? null,
    [options, selectedKey],
  );

  const needle = query.trim().toLowerCase();
  const visible = React.useMemo(
    () =>
      needle
        ? options.filter(
            (item) =>
              item.modelName.toLowerCase().includes(needle) ||
              item.channelName.toLowerCase().includes(needle),
          )
        : options,
    [needle, options],
  );

  const label = tr('模型', 'Model');
  const valueLabel = active ? active.modelName : tr('选择模型', 'Select model');
  const isAwaitingFirstRead = isLoading && options.length === 0;

  return (
    <ComposerPicker
      label={label}
      valueLabel={valueLabel}
      icon={active ? <LobeIcon modelId={active.modelName} size={14} /> : <BoxOutlined />}
      testId="target-chip"
      contentTestId="target-popover"
      className={styles['target-chip']}
      isUnset={!active}
      isDisabled={isDisabled}
      onOpenChange={() => setQuery('')}
    >
      {(close) => (
        <div className={styles['picker-body']}>
          <div className={styles['picker-head']}>
            <span>{label}</span>
            <span className={styles['picker-count']}>
              {isLoading ? <LoadingOutlined /> : options.length}
            </span>
            <Tooltip title={tr('同步站点模型', 'Sync site models')}>
              <Button
                type="text"
                size="small"
                className={styles['picker-refresh']}
                aria-label={tr('同步站点模型', 'Sync site models')}
                icon={<ReloadOutlined />}
                loading={isSyncing}
                onClick={onRefresh}
              />
            </Tooltip>
          </div>

          {options.length > SEARCH_THRESHOLD && (
            <div className={styles['picker-search']} data-picker-search>
              <SearchInput
                variant="borderless"
                label={tr('搜索模型或渠道', 'Search models or channels')}
                value={query}
                onChange={setQuery}
              />
            </div>
          )}

          {isAwaitingFirstRead ? (
            <div className={styles['picker-empty']} role="status">
              {tr('加载中...', 'Loading...')}
            </div>
          ) : visible.length > 0 ? (
            <ComposerPickerList
              key={`models:${needle}`}
              label={label}
              value={selectedKey}
              optionTestId="target-model"
              options={visible.map((opt) => ({
                value: opt.key,
                label: opt.modelName,
                detail: opt.channelName,
                icon: <LobeIcon modelId={opt.modelName} size={14} />,
              }))}
              onSelect={(nextKey) => {
                const found = options.find((item) => item.key === nextKey);
                if (found) onSelect(found);
                close();
              }}
            />
          ) : (
            <div className={styles['picker-empty']}>
              {needle
                ? tr('无匹配模型', 'No matching models')
                : emptyHint ??
                  tr(
                    '暂未同步到可用模型，请先连接站点并同步渠道',
                    'No synced models yet. Connect a site and sync channels first.',
                  )}
            </div>
          )}

          <button
            type="button"
            className={styles['picker-key']}
            onClick={() => {
              close();
              onOpenSiteConfig();
            }}
          >
            <KeyOutlined aria-hidden="true" />
            <span className={styles['picker-key-copy']}>
              <span className={styles['picker-key-label']}>{tr('联动站点', 'Linked Site')}</span>
              <span className={styles['picker-key-name']}>
                {siteLabel || tr('配置站点与模型', 'Configure site & model')}
              </span>
            </span>
            <DownOutlined className={styles['picker-caret']} aria-hidden="true" />
          </button>
        </div>
      )}
    </ComposerPicker>
  );
}
