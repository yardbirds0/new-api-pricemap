import React from 'react';
import clsx from 'clsx';

export type StatusTone = 'success' | 'warn' | 'danger' | 'accent' | 'neutral';

export interface StatusLabelProps extends React.HTMLAttributes<HTMLSpanElement> {
  tone: StatusTone;
  children: React.ReactNode;
  className?: string;
}

export const StatusLabel = React.forwardRef<HTMLSpanElement, StatusLabelProps>(function StatusLabel(
  { tone, children, className, ...attributes },
  ref,
) {
  return (
    <span {...attributes} ref={ref} className={clsx('status-label', `is-${tone}`, className)}>
      <span className="status-label-pip" aria-hidden="true" />
      <span className="status-label-text">{children}</span>
    </span>
  );
});
