import React from 'react';
import clsx from 'clsx';

export interface Fact {
  key: string;
  label: React.ReactNode;
  value: React.ReactNode;
  testId?: string;
}

export interface FactListProps {
  facts?: readonly Fact[];
  rows?: readonly { key?: string; label: React.ReactNode; value: React.ReactNode; testId?: string }[];
  emphasis?: 'strong' | 'quiet';
  className?: string;
  testId?: string;
}

export function FactList({ facts, rows, emphasis = 'strong', className, testId }: FactListProps) {
  const list = facts ?? (rows ?? []).map((r, idx) => ({ key: r.key ?? String(idx), label: r.label, value: r.value, testId: r.testId }));
  return (
    <dl className={clsx('fact-list', `is-${emphasis}`, className)} data-testid={testId}>
      {list.map((fact) => (
        <div className="fact-list-row" key={fact.key} data-testid={fact.testId}>
          <dt>{fact.label}</dt>
          <dd>{fact.value}</dd>
        </div>
      ))}
    </dl>
  );
}
