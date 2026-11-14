import React from 'react';
import { Button, Tooltip } from 'antd';
import { CheckOutlined, CopyOutlined } from '../icons';
import { copyText } from '../../utils/clipboard';
import { useToast } from '../feedback';
import { useI18n } from '../../i18n';

const COPIED_MS = 1500;

export interface CopyButtonProps {
  text: string;
  label?: string;
  size?: 'small' | 'middle';
  disabled?: boolean;
  className?: string;
  showLabel?: boolean;
}

export function CopyButton({ text, label, size = 'small', disabled, className, showLabel = false }: CopyButtonProps) {
  const toast = useToast();
  const { tr } = useI18n();
  const [hasCopied, setHasCopied] = React.useState(false);
  const timerRef = React.useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  React.useEffect(() => () => clearTimeout(timerRef.current), []);

  const defaultLabel = tr('复制', 'Copy');
  const name = hasCopied ? tr('已复制', 'Copied') : (label ?? defaultLabel);
  const onClick = async () => {
    if (!(await copyText(text))) {
      toast.error(tr('复制失败', 'Copy failed'));
      return;
    }
    setHasCopied(true);
    clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => setHasCopied(false), COPIED_MS);
  };

  const icon = hasCopied ? <CheckOutlined /> : <CopyOutlined />;
  const copyState = hasCopied ? 'copied' : undefined;
  if (showLabel) {
    return (
      <Button size={size} className={className} disabled={disabled} icon={icon} data-copy-state={copyState} onClick={() => void onClick()}>
        {label ?? defaultLabel}
      </Button>
    );
  }
  return (
    <Tooltip title={name}>
      <Button
        type="text"
        size={size}
        className={className}
        aria-label={name}
        data-copy-state={copyState}
        disabled={disabled}
        icon={icon}
        onClick={(e) => {
          e.stopPropagation();
          void onClick();
        }}
      />
    </Tooltip>
  );
}
