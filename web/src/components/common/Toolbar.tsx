import React from 'react';
import clsx from 'clsx';

export interface ToolbarProps extends React.HTMLAttributes<HTMLDivElement> {
  variant?: 'plain' | 'ruled';
  end?: React.ReactNode;
}

export function Toolbar({ variant = 'plain', end, className, children, ...attributes }: ToolbarProps) {
  return (
    <div {...attributes} className={clsx('toolbar', variant === 'ruled' && 'is-ruled', className)}>
      {children}
      {end !== undefined && end !== null && end !== false && <div className="toolbar-end">{end}</div>}
    </div>
  );
}
