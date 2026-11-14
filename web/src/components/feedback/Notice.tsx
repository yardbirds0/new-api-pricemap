import React from 'react';
import { Button } from 'antd';
import { CloseOutlined, ReloadOutlined } from '../icons';
import { useI18n } from '../../i18n';
import { describeError, readableReason } from './toastContent';

export type NoticeTone = 'info' | 'warning' | 'error' | 'success';

export interface NoticeProps {
  tone: NoticeTone;
  title?: React.ReactNode;
  description?: React.ReactNode;
  detail?: React.ReactNode;
  action?: React.ReactNode;
  icon?: React.ReactNode;
  onClose?: () => void;
  className?: string;
  'data-testid'?: string;
}

const TONE_CODES: Record<NoticeTone, string> = {
  info: 'INFO',
  warning: 'WARNING',
  error: 'ERROR',
  success: 'SUCCESS',
};

export const Notice: React.FC<NoticeProps> = ({
  tone,
  title,
  description,
  detail,
  action,
  icon,
  onClose,
  className,
  'data-testid': testId,
}) => {
  const { tr } = useI18n();
  const resolvedDescription = description ?? detail;
  return (
    <div
      role="alert"
      className={['omc-notice', `is-${tone}`, onClose && 'is-closable', className].filter(Boolean).join(' ')}
      data-testid={testId}
    >
      <div className="omc-notice-main">
        <span className="omc-notice-label">
          {icon && <span className="omc-notice-icon" aria-hidden="true">{icon}</span>}
          {TONE_CODES[tone]}
        </span>
        <div className="omc-notice-body">
          <span className="omc-notice-title">{title ?? resolvedDescription}</span>
          {title && resolvedDescription && <span className="omc-notice-detail">{resolvedDescription}</span>}
        </div>
      </div>
      {action && <div className="omc-notice-tools">{action}</div>}
      {onClose && (
        <button type="button" className="omc-notice-close" onClick={onClose} aria-label={tr('关闭', 'Close')}>
          <CloseOutlined />
        </button>
      )}
    </div>
  );
};

export interface LoadFailureProps {
  title: React.ReactNode;
  error?: unknown;
  detail?: React.ReactNode;
  onRetry?: () => void;
  tone?: 'error' | 'warning';
  className?: string;
  'data-testid'?: string;
}

export const LoadFailure: React.FC<LoadFailureProps> = ({
  title,
  error,
  detail,
  onRetry,
  tone = 'error',
  className,
  'data-testid': testId,
}) => {
  const { tr } = useI18n();
  const description = detail ?? (error === undefined ? undefined : readableReason(describeError(error)) || undefined);
  return (
    <Notice
      tone={tone}
      title={title}
      description={description}
      className={['omc-load-failure', className].filter(Boolean).join(' ')}
      data-testid={testId}
      action={
        onRetry ? (
          <Button size="small" icon={<ReloadOutlined />} onClick={onRetry}>
            {tr('重试', 'Retry')}
          </Button>
        ) : undefined
      }
    />
  );
};
