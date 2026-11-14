import React from 'react';
import { createPortal } from 'react-dom';
import { Button } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useLocation, useNavigate } from 'react-router-dom';
import {
  ArrowLeftOutlined,
  ArrowRightOutlined,
  CheckOutlined,
} from '../icons';
import { useI18n } from '../../i18n';
import { setOnboardingDemoMode } from '../../services/onboardingDemoData';
import styles from './OnboardingTour.module.css';

export const ONBOARDING_STORAGE_KEY = 'pricemap.onboarding.v1.completed';
const START_ONBOARDING_EVENT = 'pricemap:start-onboarding';

export function startOnboardingTour(): void {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent(START_ONBOARDING_EVENT));
  }
}

interface BoxRect {
  left: number;
  top: number;
  width: number;
  height: number;
  radius: number;
}

interface Point2D {
  x: number;
  y: number;
}

type CardPlacement = 'bottom' | 'bottom-end' | 'top';

interface TourStepSpec {
  id: string;
  route: string;
  navSelector: string;
  titleZh: string;
  titleEn: string;
  descZh: string;
  descEn: string;
  primarySelectors: string[];
  secondarySelectors?: string[];
  pulsePrimary?: boolean;
  clampOverviewHeight?: boolean;
  padding?: number;
  radius?: number;
  preferPlacement?: CardPlacement;
}

const TOUR_STEPS: TourStepSpec[] = [
  {
    id: 'connect-site',
    route: '/instances',
    navSelector: 'nav:instances',
    titleZh: '连接 New API 后台',
    titleEn: 'Connect Your New API Backend',
    descZh:
      '当前展示的是引导演示数据。引导结束后，可在右上角「站点设置」填入你的服务器地址与系统访问令牌接入后台。',
    descEn:
      'Simulated demo data is shown during this tour. Once finished, open "Site Settings" in the top right to connect your New API server URL and access token.',
    primarySelectors: ['[data-tour="site-settings-btn"]'],
    pulsePrimary: true,
    padding: 5,
    radius: 8,
    preferPlacement: 'bottom-end',
  },
  {
    id: 'official-sources',
    route: '/sources',
    navSelector: 'nav:sources',
    titleZh: '内置官方厂商价格源',
    titleEn: 'Built-in Official Vendor Sources',
    descZh:
      '内置主流原厂清单与预置价格基线，数据直接从各厂商官方定价文档拉取；点击「获取价格」即可同步最新单价并留存历史记录。',
    descEn:
      'Preloaded with mainstream first-party vendors and baseline prices fetched directly from official pricing docs. Click "Sync" to fetch updates and record history.',
    primarySelectors: ['[data-tour="sources-table"] .ant-table', '[data-tour="sources-table"]'],
    secondarySelectors: ['[data-tour="sources-sync-first"]'],
    clampOverviewHeight: true,
    padding: 4,
    radius: 10,
    preferPlacement: 'bottom',
  },
  {
    id: 'official-models',
    route: '/pricing',
    navSelector: 'nav:pricing',
    titleZh: '官方标准模型列表',
    titleEn: 'Official Model Catalog',
    descZh:
      '汇总从官方文档解析出的原厂标准模型（含保留的历史旧模型），自动换算输入、输出、缓存单价及对应的 New API 倍率。',
    descEn:
      'Lists all first-party models parsed from official docs—including retained legacy models—with input, output, cache prices, and New API ratios.',
    primarySelectors: ['[data-tour="pricing-table"] .ant-table', '[data-tour="pricing-table"]'],
    clampOverviewHeight: true,
    padding: 4,
    radius: 10,
    preferPlacement: 'bottom',
  },
  {
    id: 'site-channels',
    route: '/instances',
    navSelector: 'nav:instances',
    titleZh: '查看与同步站点渠道',
    titleEn: 'View & Sync Site Channels',
    descZh:
      '接入后台后，在此查看站点下的全部渠道、启用状态与已配置模型，也可点击右上角全量同步，或按单渠道探测上游可用模型。',
    descEn:
      'Once connected, inspect all channels, statuses, and configured models on your site, sync all in one click, or probe upstream models per channel.',
    primarySelectors: ['[data-tour="instances-table"] .ant-table', '[data-tour="instances-table"]'],
    secondarySelectors: ['[data-tour="instances-sync-btn"]'],
    clampOverviewHeight: true,
    padding: 4,
    radius: 10,
    preferPlacement: 'bottom',
  },
  {
    id: 'model-mapping',
    route: '/models',
    navSelector: 'nav:models',
    titleZh: '渠道模型映射归并',
    titleEn: 'Channel Model Mapping',
    descZh:
      '把不同上游渠道的模型名统一映射为原厂标准名称；保存写回后，可在左侧「映射结果」核对每个出站模型汇总的渠道路由。',
    descEn:
      'Map upstream channel model names to official canonical IDs here, then inspect aggregated outbound routes under "Mapping Summary" in the sidebar.',
    primarySelectors: ['[data-tour="models-table"] .ant-table', '[data-tour="models-table"]'],
    secondarySelectors: ['nav:mapping-results'],
    clampOverviewHeight: true,
    padding: 4,
    radius: 10,
    preferPlacement: 'bottom',
  },
  {
    id: 'price-writeback',
    route: '/changes',
    navSelector: 'nav:changes',
    titleZh: '核对差价并写回倍率',
    titleEn: 'Compare Prices & Write Back',
    descZh:
      '按出站模型对比站点现价与官方参考价，支持设置倍率系数与分时计费时段，写回 New API 后可随时在右上角历史记录中一键回退。',
    descEn:
      'Compare site rates against official prices, configure multipliers or time-tiered billing, and write back to New API with one-click rollback history.',
    primarySelectors: ['[data-tour="changes-table"] .ant-table', '[data-tour="changes-table"]'],
    secondarySelectors: ['[data-tour="changes-history-btn"]'],
    clampOverviewHeight: true,
    padding: 4,
    radius: 10,
    preferPlacement: 'bottom',
  },
  {
    id: 'ai-agent',
    route: '/agent',
    navSelector: 'nav:agent',
    titleZh: 'AI 智能体辅助操作',
    titleEn: 'AI Agent Assistance',
    descZh:
      '在右上角钥匙图标处填入你自己的推理 API Key，即可通过对话让 AI 辅助完成模型名称对齐与倍率写回；调用明细可在左侧「请求记录」查看。',
    descEn:
      'Enter your own Inference API Key via the key icon in the top right to let AI assist with model mapping and price writebacks, with full logs in Request Logs.',
    primarySelectors: ['[data-tour="agent-composer"]', '[data-testid="agent-page"]'],
    secondarySelectors: ['[data-tour="agent-key-btn"]'],
    padding: 6,
    radius: 14,
    preferPlacement: 'bottom',
  },
];

function isBusinessQuery(query: { queryKey: readonly unknown[] }): boolean {
  const head = query.queryKey[0];
  return head !== 'auth' && head !== 'healthz';
}

function easeOutQuint(t: number): number {
  return 1 - Math.pow(1 - t, 5);
}

function queryTourElement(selector: string): HTMLElement | null {
  if (typeof document === 'undefined') return null;
  if (selector.startsWith('nav:')) {
    const navKey = selector.slice(4);
    const span = document.querySelector<HTMLElement>(`[data-tour-nav="${navKey}"]`);
    if (!span) return null;
    return span.closest<HTMLElement>('.ant-menu-item') ?? span;
  }
  return document.querySelector<HTMLElement>(selector);
}

function resolveFirstVisibleElement(selectors?: string[]): HTMLElement | null {
  if (!selectors || selectors.length === 0) return null;
  for (const sel of selectors) {
    const el = queryTourElement(sel);
    if (!el) continue;
    const rect = el.getBoundingClientRect();
    if (rect.width > 4 && rect.height > 4) {
      return el;
    }
  }
  return null;
}

function rectFullyContains(outer: BoxRect, inner: BoxRect): boolean {
  return (
    inner.left >= outer.left - 2 &&
    inner.top >= outer.top - 2 &&
    inner.left + inner.width <= outer.left + outer.width + 2 &&
    inner.top + inner.height <= outer.top + outer.height + 2
  );
}

function rectsNearlySame(a: BoxRect, b: BoxRect): boolean {
  return (
    Math.abs(a.left - b.left) < 12 &&
    Math.abs(a.top - b.top) < 12 &&
    Math.abs(a.width - b.width) < 16 &&
    Math.abs(a.height - b.height) < 16
  );
}

function useMorphRect(target: BoxRect | null, durationMs = 520): BoxRect | null {
  const [current, setCurrent] = React.useState<BoxRect | null>(target);
  const currentRef = React.useRef<BoxRect | null>(target);

  React.useEffect(() => {
    if (!target) {
      currentRef.current = null;
      setCurrent(null);
      return;
    }
    const startRect = currentRef.current;
    if (!startRect) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    const dx = Math.abs(target.left - startRect.left);
    const dy = Math.abs(target.top - startRect.top);
    const dw = Math.abs(target.width - startRect.width);
    const dh = Math.abs(target.height - startRect.height);
    if (dx < 0.5 && dy < 0.5 && dw < 0.5 && dh < 0.5) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    const prefersReduced =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (prefersReduced) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    let rafId = 0;
    const startTime = performance.now();
    const from = { ...startRect };

    const tick = (now: number) => {
      const elapsed = now - startTime;
      const progress = Math.min(1, elapsed / durationMs);
      const eased = easeOutQuint(progress);
      const next: BoxRect = {
        left: from.left + (target.left - from.left) * eased,
        top: from.top + (target.top - from.top) * eased,
        width: from.width + (target.width - from.width) * eased,
        height: from.height + (target.height - from.height) * eased,
        radius: from.radius + (target.radius - from.radius) * eased,
      };
      currentRef.current = next;
      setCurrent(next);
      if (progress < 1) {
        rafId = window.requestAnimationFrame(tick);
      }
    };

    rafId = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(rafId);
  }, [
    target?.left,
    target?.top,
    target?.width,
    target?.height,
    target?.radius,
    durationMs,
  ]);

  return current;
}

function useMorphPoint(target: Point2D | null, durationMs = 480): Point2D | null {
  const [current, setCurrent] = React.useState<Point2D | null>(target);
  const currentRef = React.useRef<Point2D | null>(target);

  React.useEffect(() => {
    if (!target) {
      currentRef.current = null;
      setCurrent(null);
      return;
    }
    const startPt = currentRef.current;
    if (!startPt) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    if (Math.abs(target.x - startPt.x) < 0.5 && Math.abs(target.y - startPt.y) < 0.5) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    const prefersReduced =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (prefersReduced) {
      currentRef.current = target;
      setCurrent(target);
      return;
    }

    let rafId = 0;
    const startTime = performance.now();
    const from = { ...startPt };

    const tick = (now: number) => {
      const progress = Math.min(1, (now - startTime) / durationMs);
      const eased = easeOutQuint(progress);
      const next: Point2D = {
        x: from.x + (target.x - from.x) * eased,
        y: from.y + (target.y - from.y) * eased,
      };
      currentRef.current = next;
      setCurrent(next);
      if (progress < 1) {
        rafId = window.requestAnimationFrame(tick);
      }
    };

    rafId = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(rafId);
  }, [target?.x, target?.y, durationMs]);

  return current;
}

function blockUnderlyingEvent(e: React.SyntheticEvent): void {
  e.preventDefault();
  e.stopPropagation();
}

export interface OnboardingTourProps {
  onEnsureSidebarExpanded?: () => void;
}

export const OnboardingTour: React.FC<OnboardingTourProps> = ({ onEnsureSidebarExpanded }) => {
  const { locale, tr } = useI18n();
  const isEn = locale === 'en';
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const location = useLocation();
  const maskId = React.useId().replace(/:/g, '_');

  const onEnsureSidebarExpandedRef = React.useRef(onEnsureSidebarExpanded);
  onEnsureSidebarExpandedRef.current = onEnsureSidebarExpanded;

  const locationPathRef = React.useRef(location.pathname);
  locationPathRef.current = location.pathname;

  const openRef = React.useRef(false);
  const hasAutoLaunchedRef = React.useRef(false);

  const [open, setOpen] = React.useState(false);
  const [entered, setEntered] = React.useState(false);
  const [stepIdx, setStepIdx] = React.useState(0);
  const [direction, setDirection] = React.useState<'next' | 'prev'>('next');

  const [targetBox, setTargetBox] = React.useState<BoxRect | null>(null);
  const [navBox, setNavBox] = React.useState<BoxRect | null>(null);
  const [secondaryBox, setSecondaryBox] = React.useState<BoxRect | null>(null);
  const [viewport, setViewport] = React.useState(() => ({
    w: typeof window !== 'undefined' ? window.innerWidth : 1440,
    h: typeof window !== 'undefined' ? window.innerHeight : 900,
  }));
  const [cardSize, setCardSize] = React.useState({ w: 396, h: 192 });

  const cardRef = React.useRef<HTMLDivElement | null>(null);

  const currentStep = TOUR_STEPS[stepIdx] ?? TOUR_STEPS[0];

  const beginTour = React.useCallback(() => {
    hasAutoLaunchedRef.current = true;
    openRef.current = true;
    onEnsureSidebarExpandedRef.current?.();

    // Activate isolated mock data mode and immediately reset business queries to demo data
    setOnboardingDemoMode(true);
    void queryClient.cancelQueries({ predicate: isBusinessQuery });
    void queryClient.resetQueries({ predicate: isBusinessQuery });

    setDirection('next');
    setStepIdx(0);
    if (locationPathRef.current !== '/instances') {
      navigate('/instances', { replace: true });
    }
    setOpen(true);
    window.requestAnimationFrame(() => {
      setEntered(true);
    });
  }, [navigate, queryClient]);

  const finishTour = React.useCallback(() => {
    if (!openRef.current) return;
    openRef.current = false;
    try {
      window.localStorage.setItem(ONBOARDING_STORAGE_KEY, '1');
    } catch {
      // ignore storage errors in restricted contexts
    }

    // Exit mock data mode, wipe demo cache synchronously, restore real backend state, and return home
    setOnboardingDemoMode(false);
    void queryClient.cancelQueries({ predicate: isBusinessQuery });
    void queryClient.resetQueries({ predicate: isBusinessQuery });
    navigate('/instances', { replace: true });

    setEntered(false);
    window.setTimeout(() => {
      if (!openRef.current) {
        setOpen(false);
      }
    }, 200);
  }, [navigate, queryClient]);

  // Ensure demo mode is always turned off if component unmounts mid-tour
  React.useEffect(() => {
    return () => {
      if (openRef.current) {
        openRef.current = false;
        setOnboardingDemoMode(false);
      }
    };
  }, []);

  // Auto-launch once on first visit (never re-triggers on route or step changes)
  React.useEffect(() => {
    if (hasAutoLaunchedRef.current || openRef.current) return;
    let completed = false;
    try {
      completed = window.localStorage.getItem(ONBOARDING_STORAGE_KEY) === '1';
    } catch {
      completed = false;
    }
    if (completed) return;
    const timer = window.setTimeout(() => {
      if (!hasAutoLaunchedRef.current && !openRef.current) {
        beginTour();
      }
    }, 120);
    return () => window.clearTimeout(timer);
  }, [beginTour]);

  // Replay trigger from HeaderNav ("新手引导")
  React.useEffect(() => {
    const handleStart = () => {
      beginTour();
    };
    window.addEventListener(START_ONBOARDING_EVENT, handleStart);
    return () => window.removeEventListener(START_ONBOARDING_EVENT, handleStart);
  }, [beginTour]);

  // Navigate to the step's route when tour opens or step changes
  React.useEffect(() => {
    if (!open) return;
    if (locationPathRef.current !== currentStep.route) {
      navigate(currentStep.route);
    }
  }, [open, stepIdx, currentStep.route, navigate]);

  // Measure card dimensions for accurate placement
  React.useEffect(() => {
    if (!open || !cardRef.current) return;
    const measureCard = () => {
      if (!cardRef.current) return;
      const r = cardRef.current.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        setCardSize((prev) =>
          Math.abs(prev.w - r.width) > 1 || Math.abs(prev.h - r.height) > 1
            ? { w: r.width, h: r.height }
            : prev,
        );
      }
    };
    measureCard();
    const ro = new ResizeObserver(measureCard);
    ro.observe(cardRef.current);
    return () => ro.disconnect();
  }, [open, stepIdx, locale]);

  // Measure primary target, active sidebar tab, and optional secondary target
  const measureTargets = React.useCallback(() => {
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    setViewport((prev) => (prev.w !== vw || prev.h !== vh ? { w: vw, h: vh } : prev));

    const pad = currentStep.padding ?? 6;
    const radius = currentStep.radius ?? 10;

    let computedPrimary: BoxRect;
    const primaryEl = resolveFirstVisibleElement(currentStep.primarySelectors);
    if (primaryEl) {
      const r = primaryEl.getBoundingClientRect();
      const left = Math.max(8, r.left - pad);
      const top = Math.max(8, r.top - pad);
      const maxRight = Math.min(vw - 8, r.right + pad);

      let maxAllowedBottom = vh - 12;
      if (currentStep.clampOverviewHeight) {
        const spaceNeededBelow = (cardSize.h || 192) + 34;
        if (vh - spaceNeededBelow - top >= 220) {
          maxAllowedBottom = vh - spaceNeededBelow;
        }
      }
      const bottom = Math.min(maxAllowedBottom, r.bottom + pad);

      computedPrimary = {
        left,
        top,
        width: Math.max(36, maxRight - left),
        height: Math.max(28, bottom - top),
        radius,
      };
    } else {
      const fallbackW = Math.min(520, vw - 48);
      const fallbackH = 170;
      computedPrimary = {
        left: (vw - fallbackW) / 2,
        top: Math.max(76, (vh - fallbackH) / 2 - 50),
        width: fallbackW,
        height: fallbackH,
        radius: 12,
      };
    }
    setTargetBox(computedPrimary);

    // Active left-sidebar navigation tab
    const navEl = queryTourElement(currentStep.navSelector);
    if (navEl) {
      const nr = navEl.getBoundingClientRect();
      if (nr.width > 4 && nr.height > 4) {
        const npad = 2;
        setNavBox({
          left: Math.max(2, nr.left - npad),
          top: Math.max(2, nr.top - npad),
          width: nr.width + npad * 2,
          height: nr.height + npad * 2,
          radius: 8,
        });
      } else {
        setNavBox(null);
      }
    } else {
      setNavBox(null);
    }

    const secEl = resolveFirstVisibleElement(currentStep.secondarySelectors);
    if (secEl) {
      const sr = secEl.getBoundingClientRect();
      const spad = 4;
      if (sr.top < vh - 16 && sr.bottom > 8) {
        const candidate: BoxRect = {
          left: Math.max(6, sr.left - spad),
          top: Math.max(6, sr.top - spad),
          width: sr.width + spad * 2,
          height: sr.height + spad * 2,
          radius: 8,
        };
        setSecondaryBox(rectsNearlySame(computedPrimary, candidate) ? null : candidate);
      } else {
        setSecondaryBox(null);
      }
    } else {
      setSecondaryBox(null);
    }
  }, [currentStep, cardSize.h]);

  React.useEffect(() => {
    if (!open) return;
    measureTargets();
    const timers = [24, 75, 160, 300, 520].map((ms) => window.setTimeout(measureTargets, ms));
    window.addEventListener('resize', measureTargets);
    window.addEventListener('scroll', measureTargets, true);
    return () => {
      timers.forEach((t) => window.clearTimeout(t));
      window.removeEventListener('resize', measureTargets);
      window.removeEventListener('scroll', measureTargets, true);
    };
  }, [open, stepIdx, location.pathname, measureTargets]);

  const goStep = React.useCallback(
    (nextIndex: number) => {
      const clamped = Math.max(0, Math.min(TOUR_STEPS.length - 1, nextIndex));
      if (clamped === stepIdx) return;
      onEnsureSidebarExpandedRef.current?.();
      setDirection(clamped > stepIdx ? 'next' : 'prev');
      setStepIdx(clamped);
    },
    [stepIdx],
  );

  // Keyboard navigation (Left / Right / Escape)
  React.useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        finishTour();
      } else if (e.key === 'ArrowRight') {
        e.preventDefault();
        if (stepIdx < TOUR_STEPS.length - 1) {
          goStep(stepIdx + 1);
        } else {
          finishTour();
        }
      } else if (e.key === 'ArrowLeft') {
        e.preventDefault();
        if (stepIdx > 0) {
          goStep(stepIdx - 1);
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, stepIdx, goStep, finishTour]);

  const desiredCardPos = React.useMemo<Point2D | null>(() => {
    if (!targetBox) return null;
    const vw = viewport.w;
    const vh = viewport.h;
    const cw = Math.min(cardSize.w || 396, vw - 28);
    const ch = cardSize.h || 192;
    const gap = 14;
    const margin = 14;

    const clampX = (x: number) => Math.max(margin, Math.min(vw - cw - margin, x));
    const clampY = (y: number) => Math.max(margin, Math.min(vh - ch - margin, y));

    const pref = currentStep.preferPlacement ?? 'bottom';

    if (pref === 'bottom-end') {
      const x = clampX(targetBox.left + targetBox.width - cw);
      const belowY = targetBox.top + targetBox.height + gap;
      if (belowY + ch <= vh - margin) {
        return { x, y: belowY };
      }
      return { x: clampX(vw - cw - 20), y: clampY(vh - ch - 20) };
    }

    if (pref === 'top') {
      const x = clampX(targetBox.left + (targetBox.width - cw) / 2);
      const aboveY = targetBox.top - ch - gap;
      if (aboveY >= margin + 40) {
        return { x, y: aboveY };
      }
      const belowY = targetBox.top + targetBox.height + gap;
      if (belowY + ch <= vh - margin) {
        return { x, y: belowY };
      }
      return { x, y: clampY(aboveY) };
    }

    const centeredX = clampX(targetBox.left + (targetBox.width - cw) / 2);
    const belowY = targetBox.top + targetBox.height + gap;
    if (belowY + ch <= vh - margin) {
      return { x: centeredX, y: belowY };
    }
    const aboveY = targetBox.top - ch - gap;
    if (aboveY >= margin) {
      return { x: centeredX, y: aboveY };
    }
    return { x: clampX(vw - cw - 20), y: clampY(vh - ch - 20) };
  }, [targetBox, viewport.w, viewport.h, cardSize.w, cardSize.h, currentStep.preferPlacement]);

  const animSpot = useMorphRect(targetBox, 520);
  const animNav = useMorphRect(navBox, 460);
  const animSecondary = useMorphRect(secondaryBox, 460);
  const animCardPos = useMorphPoint(desiredCardPos, 480);

  if (!open || !animSpot || !animCardPos || typeof document === 'undefined') {
    return null;
  }

  const navCutout = animNav && !rectFullyContains(animSpot, animNav) ? animNav : null;
  const secondaryCutout =
    animSecondary &&
    !rectFullyContains(animSpot, animSecondary) &&
    !(navCutout && rectsNearlySame(navCutout, animSecondary))
      ? animSecondary
      : null;

  const isLastStep = stepIdx === TOUR_STEPS.length - 1;

  return createPortal(
    <div
      className={`${styles.overlayRoot} ${entered ? styles.overlayVisible : ''}`}
      role="dialog"
      aria-modal="true"
      aria-label={tr('PriceMap 新手引导', 'PriceMap Onboarding Tour')}
      data-testid="onboarding-tour-overlay"
    >
      {/* Crisp SVG Cutout Dim Mask — zero blur, sharp visibility on primary target + active nav tab */}
      <svg className={styles.maskSvg} aria-hidden="true">
        <defs>
          <mask id={maskId}>
            <rect x="0" y="0" width="100%" height="100%" fill="white" />
            <rect
              x={animSpot.left}
              y={animSpot.top}
              width={animSpot.width}
              height={animSpot.height}
              rx={animSpot.radius}
              ry={animSpot.radius}
              fill="black"
            />
            {navCutout && (
              <rect
                x={navCutout.left}
                y={navCutout.top}
                width={navCutout.width}
                height={navCutout.height}
                rx={navCutout.radius}
                ry={navCutout.radius}
                fill="black"
              />
            )}
            {secondaryCutout && (
              <rect
                x={secondaryCutout.left}
                y={secondaryCutout.top}
                width={secondaryCutout.width}
                height={secondaryCutout.height}
                rx={secondaryCutout.radius}
                ry={secondaryCutout.radius}
                fill="black"
              />
            )}
          </mask>
        </defs>
        <rect
          x="0"
          y="0"
          width="100%"
          height="100%"
          className={styles.maskFill}
          mask={`url(#${maskId})`}
        />
      </svg>

      {/* Active Left-Sidebar Tab Subtle Breathing Glow */}
      {navCutout && (
        <div
          className={styles.navGlowFrame}
          data-testid="onboarding-tour-nav-glow"
          style={{
            transform: `translate3d(${navCutout.left}px, ${navCutout.top}px, 0)`,
            width: navCutout.width,
            height: navCutout.height,
            borderRadius: navCutout.radius,
          }}
        />
      )}

      {/* Primary Morphing Spotlight Frame */}
      <div
        className={`${styles.spotlightFrame} ${currentStep.pulsePrimary ? styles.spotlightPulse : ''}`}
        data-testid="onboarding-tour-spotlight"
        style={{
          transform: `translate3d(${animSpot.left}px, ${animSpot.top}px, 0)`,
          width: animSpot.width,
          height: animSpot.height,
          borderRadius: animSpot.radius,
        }}
      />

      {/* Optional Secondary Outer Ring (zero inner fill, never obscures text) */}
      {animSecondary && (
        <div
          className={styles.actionRing}
          style={{
            transform: `translate3d(${animSecondary.left}px, ${animSecondary.top}px, 0)`,
            width: animSecondary.width,
            height: animSecondary.height,
            borderRadius: animSecondary.radius,
          }}
        />
      )}

      {/* Full-viewport Interaction Blocker: prevents clicking underlying UI during demo tour */}
      <div
        className={styles.interactionBlocker}
        data-testid="onboarding-tour-blocker"
        onClick={blockUnderlyingEvent}
        onDoubleClick={blockUnderlyingEvent}
        onMouseDown={blockUnderlyingEvent}
        onPointerDown={blockUnderlyingEvent}
        onContextMenu={blockUnderlyingEvent}
      />

      {/* Clean Minimalist Guide Card */}
      <div
        ref={cardRef}
        className={styles.tourCard}
        style={{
          transform: `translate3d(${animCardPos.x}px, ${animCardPos.y}px, 0)`,
        }}
        data-testid="onboarding-tour-card"
      >
        <div className={styles.progressTrack}>
          <div
            className={styles.progressFill}
            style={{ width: `${((stepIdx + 1) / TOUR_STEPS.length) * 100}%` }}
          />
        </div>

        <div className={styles.cardInner}>
          <div className={styles.cardTopRow}>
            <span className={styles.stepCounter}>
              {stepIdx + 1} / {TOUR_STEPS.length}
            </span>
            <button
              type="button"
              className={styles.skipBtn}
              onClick={finishTour}
              data-testid="onboarding-tour-skip"
            >
              {tr('跳过', 'Skip')}
            </button>
          </div>

          <div
            key={currentStep.id}
            className={styles.stepBodyAnimated}
            data-dir={direction}
          >
            <h3 className={styles.stepTitle}>
              {isEn ? currentStep.titleEn : currentStep.titleZh}
            </h3>
            <p className={styles.stepDesc}>
              {isEn ? currentStep.descEn : currentStep.descZh}
            </p>
          </div>

          <div className={styles.cardFooter}>
            <div className={styles.dotsRow} role="tablist" aria-label={tr('引导步骤', 'Tour steps')}>
              {TOUR_STEPS.map((st, idx) => (
                <button
                  key={st.id}
                  type="button"
                  role="tab"
                  aria-selected={idx === stepIdx}
                  aria-label={`${idx + 1}: ${isEn ? st.titleEn : st.titleZh}`}
                  className={`${styles.dotBtn} ${idx === stepIdx ? styles.dotBtnActive : ''}`}
                  onClick={() => goStep(idx)}
                />
              ))}
            </div>

            <div className={styles.footerBtns}>
              {stepIdx > 0 && (
                <Button
                  size="small"
                  icon={<ArrowLeftOutlined />}
                  onClick={() => goStep(stepIdx - 1)}
                  data-testid="onboarding-tour-prev"
                >
                  {tr('上一步', 'Back')}
                </Button>
              )}

              {!isLastStep ? (
                <Button
                  size="small"
                  type="primary"
                  onClick={() => goStep(stepIdx + 1)}
                  data-testid="onboarding-tour-next"
                >
                  <span>{tr('下一步', 'Next')}</span>
                  <ArrowRightOutlined style={{ marginLeft: 4 }} />
                </Button>
              ) : (
                <Button
                  size="small"
                  type="primary"
                  icon={<CheckOutlined />}
                  onClick={finishTour}
                  data-testid="onboarding-tour-finish"
                >
                  {tr('完成', 'Done')}
                </Button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>,
    document.body,
  );
};
