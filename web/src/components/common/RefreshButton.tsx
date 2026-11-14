import { Button, Tooltip } from 'antd';
import type { ButtonProps } from 'antd';
import { ReloadOutlined } from '../icons';
import { useI18n } from '../../i18n';

export interface RefreshButtonProps {
  onRefresh: () => void;
  isRefreshing?: boolean;
  label?: string;
  isIconOnly?: boolean;
  disabled?: boolean;
  size?: ButtonProps['size'];
  className?: string;
}

export function RefreshButton({
  onRefresh,
  isRefreshing = false,
  label,
  isIconOnly = false,
  disabled,
  size,
  className,
}: RefreshButtonProps) {
  const { tr } = useI18n();
  const name = label ?? tr('刷新', 'Refresh');
  const icon = <ReloadOutlined spin={isRefreshing} />;
  if (isIconOnly) {
    return (
      <Tooltip title={name}>
        <Button
          size={size}
          className={className}
          icon={icon}
          aria-label={name}
          aria-busy={isRefreshing}
          disabled={disabled}
          onClick={onRefresh}
        />
      </Tooltip>
    );
  }
  return (
    <Button size={size} className={className} icon={icon} aria-busy={isRefreshing} disabled={disabled} onClick={onRefresh}>
      {name}
    </Button>
  );
}
