import { useI18n } from '../../i18n';
import { ComposerPicker, ComposerPickerList } from './ComposerPicker';
import styles from './Workspace.module.css';

export const REASONING_EFFORTS = ['none', 'low', 'medium', 'high', 'xhigh', 'max'] as const;

export interface ReasoningEffortPickerProps {
  /** Empty string uses the model's default behavior. */
  value: string;
  onChange: (value: string) => void;
  isDisabled?: boolean;
}

const PARAMETER_LABELS: Record<string, string> = {
  none: 'Off',
  low: 'Low',
  medium: 'Medium',
  high: 'High',
  xhigh: 'xHigh',
  max: 'Max',
};

export function ReasoningEffortPicker({ value, onChange, isDisabled = false }: ReasoningEffortPickerProps) {
  const { tr } = useI18n();
  const title = tr('思考强度', 'Reasoning Effort');

  const detailOf = (level: string): string | undefined => {
    switch (level) {
      case 'none':
        return tr('关闭', 'Disabled');
      case 'low':
        return tr('低', 'Low');
      case 'medium':
        return tr('中', 'Medium');
      case 'high':
        return tr('高', 'High');
      case 'xhigh':
        return tr('超高', 'Extra high');
      case 'max':
        return tr('最高', 'Maximum');
      default:
        return undefined;
    }
  };

  const parameterLabelOf = (level: string) => PARAMETER_LABELS[level] ?? level;

  return (
    <ComposerPicker
      label={title}
      valueLabel={value ? parameterLabelOf(value) : tr('默认', 'Default')}
      testId="effort-chip"
      contentTestId="effort-popover"
      isDisabled={isDisabled}
      className={styles['effort-chip']}
      surfaceClassName={styles['effort-surface']}
    >
      {(close) => (
        <>
          <div className={styles['picker-head']}>
            <span>{title}</span>
          </div>
          <ComposerPickerList
            label={title}
            value={value}
            shouldShowSelectionMark={false}
            options={[
              { value: '', label: tr('模型默认', 'Model default') },
              ...REASONING_EFFORTS.map((level) => {
                const pLabel = parameterLabelOf(level);
                const detail = detailOf(level);
                return {
                  value: level,
                  label: pLabel,
                  accessibleLabel: `${title}: ${pLabel}`,
                  detail: detail === pLabel ? undefined : detail,
                };
              }),
            ]}
            onSelect={(next) => {
              onChange(next);
              close();
            }}
          />
        </>
      )}
    </ComposerPicker>
  );
}
