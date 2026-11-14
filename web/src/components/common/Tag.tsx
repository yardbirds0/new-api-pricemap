import React from 'react';
import clsx from 'clsx';

export type TagTone = 'neutral' | 'success' | 'warn' | 'danger' | 'accent';

export interface TagProps extends React.HTMLAttributes<HTMLSpanElement> {
  tone?: TagTone;
  icon?: React.ReactNode;
  size?: 'default' | 'small';
}

export const Tag = React.forwardRef<HTMLSpanElement, TagProps>(function Tag(
  { tone = 'neutral', icon, size = 'default', className, children, ...attributes },
  ref,
) {
  return (
    <span {...attributes} ref={ref} className={clsx('tag', `is-${tone}`, size === 'small' && 'is-small', className)}>
      {icon !== undefined && icon !== null && <span className="tag-icon" aria-hidden="true">{icon}</span>}
      {children}
    </span>
  );
});

export interface ToggleTagProps extends Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, 'onChange'> {
  checked: boolean;
  onChange: (checked: boolean) => void;
}

export function ToggleTag({ checked, onChange, className, children, ...attributes }: ToggleTagProps) {
  return (
    <button
      {...attributes}
      type="button"
      aria-pressed={checked}
      className={clsx('tag is-toggle', className)}
      onClick={() => onChange(!checked)}
    >
      {children}
    </button>
  );
}
