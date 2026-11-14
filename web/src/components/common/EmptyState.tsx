import React from 'react';
import clsx from 'clsx';

export interface EmptyStateProps {
  title: React.ReactNode;
  description?: React.ReactNode;
  children?: React.ReactNode;
  size?: 'block' | 'compact';
  className?: string;
  testId?: string;
}

export function EmptyState({ title, description, children, size = 'block', className, testId }: EmptyStateProps) {
  return (
    <div className={clsx('empty-state', `is-${size}`, className)} data-testid={testId}>
      {size === 'block' && (
        <span className="empty-state-mark" aria-hidden="true">
          <span />
          <span />
          <span />
        </span>
      )}
      <p className="empty-state-title">{title}</p>
      {description !== undefined && description !== null && (
        <p className="empty-state-description">{description}</p>
      )}
      {children !== undefined && children !== null && children !== false && (
        <div className="empty-state-action">{children}</div>
      )}
    </div>
  );
}
