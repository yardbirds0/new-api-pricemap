import React from 'react';
import { Popconfirm } from 'antd';
import type { ButtonProps, PopconfirmProps } from 'antd';
import { useI18n } from '../../i18n';

export interface ConfirmActionProps
  extends Omit<PopconfirmProps, 'okText' | 'cancelText' | 'okButtonProps' | 'okType'> {
  confirmLabel?: React.ReactNode;
  isDanger?: boolean;
  isConfirming?: boolean;
  confirmButtonProps?: ButtonProps;
}

export function ConfirmAction({
  confirmLabel,
  isDanger = false,
  isConfirming = false,
  confirmButtonProps,
  children,
  ...rest
}: ConfirmActionProps) {
  const { tr } = useI18n();
  return (
    <Popconfirm
      {...rest}
      okText={confirmLabel ?? tr('确认', 'Confirm')}
      cancelText={tr('取消', 'Cancel')}
      okButtonProps={{ ...confirmButtonProps, danger: isDanger, loading: isConfirming || undefined }}
    >
      {children}
    </Popconfirm>
  );
}
