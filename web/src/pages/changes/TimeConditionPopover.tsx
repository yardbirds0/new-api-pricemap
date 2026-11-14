import React from 'react';
import { Button, Input, InputNumber, Popover, Select } from 'antd';
import {
  DeleteOutlined,
  DownOutlined,
  PlusOutlined,
} from '../../components/icons';
import { useI18n } from '../../i18n';
import {
  SUPPORTED_TIMEZONES,
  WEEKDAY_OPTIONS,
  formatTimeConditionLabel,
  type BillingTierRow,
  type DayFilterMode,
  type TimeConditionSpec,
  type TimeWindow,
} from '../../utils/billingExpr';
import styles from './ChangesPage.module.css';

interface TimeConditionPopoverProps {
  tier: BillingTierRow;
  totalTiers: number;
  disabled?: boolean;
  onChange: (nextSchedule: TimeConditionSpec) => void;
}

export const TimeConditionPopover: React.FC<TimeConditionPopoverProps> = ({
  tier,
  totalTiers,
  disabled,
  onChange,
}) => {
  const { locale, isEn, tr } = useI18n();
  const [open, setOpen] = React.useState(false);

  if (tier.isFallback) {
    return (
      <span
        className={styles['time-fallback-chip']}
        title={tr(
          'New API 分时计费的兜底时段，自动覆盖上方时段以外的所有时间',
          'Fallback tier for New API time-segmented billing; automatically covers all hours not matched above',
        )}
      >
        <span className={styles['tier-dot-fallback']} />
        <span>{tr('其余时段', 'Other hours')}</span>
      </span>
    );
  }

  const s = tier.schedule;
  const label = formatTimeConditionLabel(tier, totalTiers, locale);

  const patch = (partial: Partial<TimeConditionSpec>) => {
    onChange({
      ...s,
      ...partial,
      isCustomPredicate: false,
      dirty: true,
    });
  };

  const updateWindow = (idx: number, field: keyof TimeWindow, val: string) => {
    const nextWins = s.windows.map((w, i) => (i === idx ? { ...w, [field]: val } : w));
    patch({ windows: nextWins });
  };

  const addWindow = () => {
    patch({
      windows: [...s.windows, { start: '14:00', end: '18:00' }],
    });
  };

  const removeWindow = (idx: number) => {
    patch({
      windows: s.windows.filter((_, i) => i !== idx),
    });
  };

  const toggleWeekday = (day: number) => {
    const exists = s.weekdays.includes(day);
    const next = exists ? s.weekdays.filter((d) => d !== day) : [...s.weekdays, day];
    patch({ weekdays: next.length > 0 ? next : [day] });
  };

  const content = (
    <div className={styles['time-popover']}>
      <div className={styles['time-popover-section']}>
        <span className={styles['time-popover-label']}>
          {tr('计费时区 (New API Timezone)', 'Billing Timezone (New API)')}
        </span>
        <Select
          size="small"
          value={s.timezone || 'Asia/Shanghai'}
          options={SUPPORTED_TIMEZONES.map((tz) => ({
            value: tz.value,
            label: isEn ? tz.enLabel : tz.label,
          }))}
          onChange={(tz) => patch({ timezone: tz })}
        />
      </div>

      <div className={styles['time-popover-section']}>
        <span className={styles['time-popover-label']}>
          {tr('生效日期范围', 'Effective Days')}
        </span>
        <Select<DayFilterMode>
          size="small"
          value={s.dayMode}
          onChange={(mode) => {
            if (mode === 'workdays') {
              patch({ dayMode: mode, weekdays: [1, 2, 3, 4, 5] });
            } else if (mode === 'weekends') {
              patch({ dayMode: mode, weekdays: [0, 6] });
            } else if (mode === 'month_day') {
              patch({
                dayMode: mode,
                monthStart: s.monthStart ?? 1,
                monthEnd: s.monthEnd ?? 12,
                dayStart: s.dayStart ?? 1,
                dayEnd: s.dayEnd ?? 31,
              });
            } else {
              patch({ dayMode: mode });
            }
          }}
          options={[
            { value: 'everyday', label: tr('每天', 'Daily') },
            { value: 'workdays', label: tr('工作日（周一至周五）', 'Workdays (Mon–Fri)') },
            { value: 'weekends', label: tr('周末（周六、周日）', 'Weekends (Sat–Sun)') },
            { value: 'weekdays', label: tr('自定义星期几', 'Specific Days') },
            { value: 'month_day', label: tr('指定月份 / 日期范围', 'Date Range') },
          ]}
        />

        {s.dayMode === 'weekdays' && (
          <div className={styles['weekday-pills']} style={{ marginTop: 4 }}>
            {WEEKDAY_OPTIONS.map((w) => {
              const active = s.weekdays.includes(w.value);
              return (
                <button
                  key={w.value}
                  type="button"
                  className={`${styles['weekday-pill']} ${active ? styles['weekday-pill-active'] : ''}`}
                  onClick={() => toggleWeekday(w.value)}
                >
                  {isEn ? w.enLabel : w.label}
                </button>
              );
            })}
          </div>
        )}

        {s.dayMode === 'month_day' && (
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginTop: 4, flexWrap: 'wrap' }}>
            {isEn && <span>Month</span>}
            <InputNumber
              size="small"
              min={1}
              max={12}
              style={{ width: 62 }}
              value={s.monthStart ?? 1}
              onChange={(v) => patch({ monthStart: Number(v || 1) })}
            />
            <span>{tr('至', '–')}</span>
            <InputNumber
              size="small"
              min={1}
              max={12}
              style={{ width: 62 }}
              value={s.monthEnd ?? 12}
              onChange={(v) => patch({ monthEnd: Number(v || 12) })}
            />
            <span>{isEn ? '· Day' : '月 ·'}</span>
            <InputNumber
              size="small"
              min={1}
              max={31}
              style={{ width: 62 }}
              value={s.dayStart ?? 1}
              onChange={(v) => patch({ dayStart: Number(v || 1) })}
            />
            <span>{tr('至', '–')}</span>
            <InputNumber
              size="small"
              min={1}
              max={31}
              style={{ width: 62 }}
              value={s.dayEnd ?? 31}
              onChange={(v) => patch({ dayEnd: Number(v || 31) })}
            />
            {!isEn && <span>日</span>}
          </div>
        )}
      </div>

      <div className={styles['time-popover-section']}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <span className={styles['time-popover-label']}>
            {tr('生效时间段 (HH:mm，支持跨午夜)', 'Time Windows (HH:mm, cross-midnight OK)')}
          </span>
          <Button size="small" type="link" icon={<PlusOutlined />} onClick={addWindow}>
            {tr('加一段', 'Add window')}
          </Button>
        </div>

        {s.windows.length === 0 ? (
          <div style={{ fontSize: 12, color: 'var(--muted)' }}>
            {tr(
              '全天生效（点击右上角「加一段」可指定具体起止小时与分钟）',
              'All day (click "Add window" above to set specific start/end hours)',
            )}
          </div>
        ) : (
          <div className={styles['window-list']}>
            {s.windows.map((win, idx) => (
              <div key={idx} className={styles['window-row']}>
                <Input
                  size="small"
                  aria-label={tr(`时段 ${idx + 1} 开始时间`, `Window ${idx + 1} start time`)}
                  value={win.start}
                  placeholder="09:00"
                  style={{ width: 88, fontFamily: 'var(--font-mono)', textAlign: 'center' }}
                  onChange={(e) => updateWindow(idx, 'start', e.target.value)}
                />
                <span style={{ color: 'var(--muted)' }}>{tr('至', 'to')}</span>
                <Input
                  size="small"
                  aria-label={tr(`时段 ${idx + 1} 结束时间`, `Window ${idx + 1} end time`)}
                  value={win.end}
                  placeholder="18:00"
                  style={{ width: 88, fontFamily: 'var(--font-mono)', textAlign: 'center' }}
                  onChange={(e) => updateWindow(idx, 'end', e.target.value)}
                />
                <Button
                  size="small"
                  type="text"
                  danger
                  icon={<DeleteOutlined />}
                  aria-label={tr(`删除时段 ${idx + 1}`, `Remove window ${idx + 1}`)}
                  onClick={() => removeWindow(idx)}
                />
              </div>
            ))}
          </div>
        )}
      </div>

      <div className={styles['preset-row']}>
        <button
          type="button"
          className={styles['preset-chip']}
          onClick={() =>
            patch({
              timezone: 'Asia/Shanghai',
              dayMode: 'workdays',
              weekdays: [1, 2, 3, 4, 5],
              windows: [
                { start: '09:00', end: '12:00' },
                { start: '14:00', end: '18:00' },
              ],
            })
          }
        >
          {tr('DeepSeek 高峰 (工作日 09-12, 14-18)', 'DeepSeek Peak (Workdays 09-12, 14-18)')}
        </button>
        <button
          type="button"
          className={styles['preset-chip']}
          onClick={() =>
            patch({
              timezone: 'Asia/Shanghai',
              dayMode: 'everyday',
              windows: [{ start: '08:00', end: '22:00' }],
            })
          }
        >
          {tr('日间 08:00–22:00', 'Daytime 08:00–22:00')}
        </button>
        <button
          type="button"
          className={styles['preset-chip']}
          onClick={() =>
            patch({
              timezone: 'Asia/Shanghai',
              dayMode: 'everyday',
              windows: [{ start: '22:00', end: '08:00' }],
            })
          }
        >
          {tr('夜间跨天 22:00–08:00', 'Overnight 22:00–08:00')}
        </button>
      </div>
    </div>
  );

  return (
    <Popover
      trigger="click"
      placement="bottomLeft"
      open={open}
      onOpenChange={(next) => {
        if (!disabled) setOpen(next);
      }}
      content={content}
    >
      <button
        type="button"
        disabled={disabled}
        className={styles['time-trigger-btn']}
        title={tr(`点击设置时段条件：${label}`, `Click to configure time condition: ${label}`)}
      >
        <span className={styles['tier-dot']} />
        <span className={styles['time-trigger-text']}>{label}</span>
        <DownOutlined style={{ fontSize: 10, flexShrink: 0, opacity: 0.65 }} />
      </button>
    </Popover>
  );
};
