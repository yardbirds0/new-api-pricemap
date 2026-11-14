import React from 'react';
import { Typography } from 'antd';

const { Title } = Typography;

export interface PageHeaderProps {
  headingLevel?: 1 | 2 | 3 | 4 | 5;
  title: React.ReactNode;
  subtitle?: React.ReactNode;
  actions?: React.ReactNode;
  extra?: React.ReactNode;
  className?: string;
}

export const PageHeader: React.FC<PageHeaderProps> = ({
  title,
  subtitle,
  actions,
  extra,
  className,
  headingLevel = 4,
}) => {
  const actionSlot = actions ?? extra;
  return (
    <div className={className ? `terminal-page-head ${className}` : 'terminal-page-head'}>
      <div className="terminal-page-heading">
        <Title level={headingLevel} className="terminal-title">
          {title}
        </Title>
        {subtitle !== undefined && subtitle !== null && (
          <div className="terminal-subtitle">{subtitle}</div>
        )}
      </div>
      {actionSlot !== undefined && actionSlot !== null && (
        <div className="terminal-page-actions">{actionSlot}</div>
      )}
    </div>
  );
};
