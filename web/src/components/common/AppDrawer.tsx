import React from 'react';
import { Drawer } from 'antd';
import type { DrawerProps } from 'antd';
import clsx from 'clsx';
import { useI18n } from '../../i18n';

const DRAWER_WIDTHS = {
  narrow: 'min(420px, 100vw)',
  medium: 'min(600px, 100vw)',
  wide: 'min(760px, 100vw)',
} as const;

export type AppDrawerWidth = keyof typeof DRAWER_WIDTHS | number;

export interface AppDrawerProps
  extends Omit<DrawerProps, 'size' | 'width' | 'placement' | 'closable' | 'footer'> {
  width?: AppDrawerWidth;
  footer?: React.ReactNode;
  footerActions?: React.ReactNode;
  footerStart?: React.ReactNode;
}

export function AppDrawer({
  width = 'medium',
  footer,
  footerActions,
  footerStart,
  className,
  children,
  ...rest
}: AppDrawerProps) {
  const { tr } = useI18n();
  const resolvedFooter = footer ?? footerActions;
  const hasFooter = isRendered(resolvedFooter) || isRendered(footerStart);
  const resolvedSize = typeof width === 'number' ? `min(${width}px, 100vw)` : DRAWER_WIDTHS[width];
  return (
    <Drawer
      {...rest}
      className={clsx('app-drawer', className)}
      placement="right"
      size={resolvedSize}
      closable={{ placement: 'end', 'aria-label': tr('关闭', 'Close') }}
      footer={
        hasFooter ? (
          <div className="app-drawer-footer">
            {isRendered(footerStart) && <div className="app-drawer-footer-start">{footerStart}</div>}
            {isRendered(resolvedFooter) && <div className="app-drawer-footer-actions">{resolvedFooter}</div>}
          </div>
        ) : undefined
      }
    >
      {children}
    </Drawer>
  );
}

function isRendered(node: React.ReactNode): boolean {
  return node !== undefined && node !== null && node !== false && node !== '';
}
