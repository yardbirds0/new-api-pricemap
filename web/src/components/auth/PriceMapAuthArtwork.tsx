import React from 'react';
import styles from './AuthGate.module.css';

/**
 * PriceMap 品牌棱镜徽章：星轨环绕切面水晶棱镜，折射三道标准光谱。
 */
export const PriceMapSeal: React.FC<{ size?: number; className?: string }> = ({
  size = 42,
  className = '',
}) => {
  const uid = React.useId().replace(/[^a-zA-Z0-9_-]/g, '');
  const bgId = `pm-seal-bg-${uid}`;
  const prismId = `pm-seal-prism-${uid}`;

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
      aria-hidden="true"
      className={className}
    >
      <defs>
        <linearGradient id={bgId} x1="6" y1="6" x2="42" y2="42" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#0ea5e9" stopOpacity="0.22" />
          <stop offset="1" stopColor="#0284c7" stopOpacity="0.08" />
        </linearGradient>
        <linearGradient id={prismId} x1="14" y1="10" x2="34" y2="38" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#bae6fd" />
          <stop offset="0.52" stopColor="#38bdf8" />
          <stop offset="1" stopColor="#0284c7" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="42" height="42" rx="13" fill={`url(#${bgId})`} stroke="#38bdf8" strokeOpacity="0.38" strokeWidth="1.2" />
      <circle cx="24" cy="24" r="15.5" stroke="#7dd3fc" strokeOpacity="0.32" strokeWidth="1" strokeDasharray="3 3" />
      <path d="M7 27C12 26.5 15.5 25 19 24" stroke="#f59e0b" strokeWidth="1.6" strokeLinecap="round" strokeOpacity="0.85" />
      <path d="M8 21C12.5 21.5 15.5 22.8 19 24" stroke="#a78bfa" strokeWidth="1.5" strokeLinecap="round" strokeOpacity="0.85" />
      <polygon points="24,10 34,26 24,37 14,26" fill={`url(#${prismId})`} stroke="#e0f2fe" strokeWidth="1.2" strokeLinejoin="round" />
      <path d="M24 10V37M14 26L24 23L34 26" stroke="#f0f9ff" strokeOpacity="0.7" strokeWidth="1" />
      <path d="M30 22.5L41 19.5" stroke="#fbbf24" strokeWidth="1.7" strokeLinecap="round" />
      <path d="M31 25.5L41.5 25.5" stroke="#38bdf8" strokeWidth="1.7" strokeLinecap="round" />
      <path d="M30 28.5L41 31.5" stroke="#34d399" strokeWidth="1.6" strokeLinecap="round" />
    </svg>
  );
};

const STARS: Array<[number, number, number, number]> = [
  [76, 56, 2.0, 0],
  [148, 96, 1.5, 1],
  [226, 46, 2.2, 2],
  [312, 82, 1.6, 0],
  [398, 42, 1.9, 1],
  [486, 68, 2.3, 2],
  [578, 48, 1.7, 0],
  [652, 92, 1.5, 1],
  [816, 122, 1.7, 0],
  [112, 148, 1.4, 2],
  [524, 116, 1.5, 1],
];

/**
 * PriceMap 原创全景矢量动画：
 * 左侧多路离散渠道流光汇聚至悬浮星盘水晶棱镜，折射为三道平行的原厂标准光谱，照亮右侧灯塔网关与静谧海湾。
 */
export const PrismAstrolabePanorama: React.FC = () => {
  return (
    <div className={styles.panoramaWrap} aria-hidden="true">
      <svg
        className={styles.panoramaSvg}
        viewBox="0 0 880 520"
        preserveAspectRatio="xMidYMax slice"
      >
        <defs>
          <radialGradient id="pm-orb-glow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="var(--pm-orb-core)" stopOpacity="0.95" />
            <stop offset="32%" stopColor="var(--pm-orb-halo)" stopOpacity="0.46" />
            <stop offset="100%" stopColor="var(--pm-orb-halo)" stopOpacity="0" />
          </radialGradient>

          <radialGradient id="pm-prism-aura" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#38bdf8" stopOpacity="0.44" />
            <stop offset="48%" stopColor="#fbbf24" stopOpacity="0.16" />
            <stop offset="100%" stopColor="#38bdf8" stopOpacity="0" />
          </radialGradient>

          <radialGradient id="pm-window-warm" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#fde68a" stopOpacity="0.95" />
            <stop offset="45%" stopColor="#f59e0b" stopOpacity="0.42" />
            <stop offset="100%" stopColor="#f59e0b" stopOpacity="0" />
          </radialGradient>

          <linearGradient id="pm-beam-gold" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#fef08a" stopOpacity="0.95" />
            <stop offset="65%" stopColor="#fbbf24" stopOpacity="0.84" />
            <stop offset="100%" stopColor="#fbbf24" stopOpacity="0.22" />
          </linearGradient>

          <linearGradient id="pm-beam-cyan" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#e0f2fe" stopOpacity="0.96" />
            <stop offset="65%" stopColor="#38bdf8" stopOpacity="0.88" />
            <stop offset="100%" stopColor="#38bdf8" stopOpacity="0.24" />
          </linearGradient>

          <linearGradient id="pm-beam-jade" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#a7f3d0" stopOpacity="0.92" />
            <stop offset="65%" stopColor="#34d399" stopOpacity="0.80" />
            <stop offset="100%" stopColor="#34d399" stopOpacity="0.22" />
          </linearGradient>

          <linearGradient id="pm-water-grad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--pm-hill-2)" stopOpacity="0.75" />
            <stop offset="100%" stopColor="var(--pm-water)" stopOpacity="1" />
          </linearGradient>
        </defs>

        {/* Astronomical meridian arcs */}
        <g stroke="var(--pm-line)" strokeWidth="1" fill="none" opacity="0.65">
          <path d="M36 194 C 250 44, 610 44, 844 188" strokeDasharray="4 6" />
          <path d="M110 232 C 300 100, 580 100, 780 226" opacity="0.55" />
        </g>

        {/* Celestial Sun / Crescent Moon */}
        <g transform="translate(744 88)">
          <circle r="96" fill="url(#pm-orb-glow)" className={styles.beaconGlow} />
          <circle r="27" fill="var(--pm-orb-core)" />
          <circle cx="10" cy="-6" r="23" fill="var(--pm-sky-1)" opacity="0.24" />
        </g>

        {/* Twinkling Vendor Constellation */}
        <g fill="#fff8e1">
          {STARS.map(([x, y, r, delayIdx]) => (
            <circle
              key={`${x}-${y}`}
              cx={x}
              cy={y}
              r={r}
              className={`${styles.twinkleStar} ${
                delayIdx === 1 ? styles.twinkleDelay1 : delayIdx === 2 ? styles.twinkleDelay2 : ''
              }`}
            />
          ))}
          <path
            d="M148 96 L226 46 L312 82 L398 42 L486 68"
            stroke="var(--pm-line)"
            strokeWidth="0.9"
            fill="none"
          />
        </g>

        {/* Soft Drifting Clouds */}
        <g className={styles.cloudDrift} fill="#ffffff" opacity="0.16">
          <path d="M92 178c12-20 46-22 62-5 20-11 50-2 54 21H68c-10-7-2-19 24-16z" />
          <path d="M542 152c10-16 38-18 50-4 17-9 42-2 44 17H522c-8-6-2-15 20-13z" />
        </g>

        {/* Distant & Mid Mountain Ridges */}
        <path
          fill="var(--pm-hill-1)"
          d="M0 328 C 92 266, 186 262, 282 300 C 374 250, 474 246, 574 290 C 674 242, 776 246, 880 294 L 880 520 L 0 520 Z"
        />
        <path
          fill="var(--pm-hill-2)"
          d="M0 368 C 118 324, 222 334, 326 368 C 428 328, 534 330, 638 364 C 734 326, 812 328, 880 356 L 880 520 L 0 520 Z"
        />

        {/* Calm Reflective Bay */}
        <rect x="0" y="408" width="880" height="112" fill="url(#pm-water-grad)" />

        {/* Water Shimmer Reflections */}
        <g stroke="#fde68a" strokeLinecap="round" opacity="0.4">
          <line x1="352" y1="430" x2="430" y2="430" strokeWidth="2" />
          <line x1="368" y1="444" x2="414" y2="444" strokeWidth="1.5" />
          <line x1="676" y1="428" x2="748" y2="428" strokeWidth="2.2" />
          <line x1="688" y1="442" x2="736" y2="442" strokeWidth="1.6" />
          <line x1="698" y1="455" x2="726" y2="455" strokeWidth="1.2" />
        </g>

        {/* Left Multi-Channel Upstream Light Ribbons Converging into Central Prism (392, 240) */}
        <g fill="none" strokeLinecap="round">
          <path d="M-20 182 C 120 164, 246 222, 370 238" stroke="#f472b6" strokeOpacity="0.30" strokeWidth="2.2" />
          <path d="M-20 238 C 126 220, 254 234, 370 240" stroke="#a78bfa" strokeOpacity="0.34" strokeWidth="2.4" />
          <path d="M-20 296 C 132 278, 260 250, 370 242" stroke="#38bdf8" strokeOpacity="0.36" strokeWidth="2.6" />
          <path d="M-20 352 C 138 340, 266 264, 370 244" stroke="#34d399" strokeOpacity="0.30" strokeWidth="2.2" />
          <path d="M24 402 C 168 378, 282 282, 370 246" stroke="#fbbf24" strokeOpacity="0.32" strokeWidth="2.2" />

          {/* Animated flowing photon pulses */}
          <path d="M-20 182 C 120 164, 246 222, 370 238" stroke="#f9a8d4" strokeWidth="2.6" className={styles.streamFlow} />
          <path d="M-20 238 C 126 220, 254 234, 370 240" stroke="#c4b5fd" strokeWidth="2.8" className={styles.streamFlowFast} />
          <path d="M-20 296 C 132 278, 260 250, 370 242" stroke="#7dd3fc" strokeWidth="3" className={styles.streamFlow} />
          <path d="M-20 352 C 138 340, 266 264, 370 244" stroke="#6ee7b7" strokeWidth="2.6" className={styles.streamFlowFast} />
          <path d="M24 402 C 168 378, 282 282, 370 246" stroke="#fde68a" strokeWidth="2.6" className={styles.streamFlow} />
        </g>

        {/* Left Upstream Node Beacons */}
        <g>
          {[
            [92, 180, '#f472b6'],
            [144, 229, '#a78bfa'],
            [106, 282, '#38bdf8'],
            [176, 324, '#34d399'],
            [218, 350, '#fbbf24'],
          ].map(([cx, cy, color], idx) => (
            <g key={idx} transform={`translate(${cx} ${cy})`}>
              <circle r="8" fill={color as string} opacity="0.22" />
              <circle r="3.4" fill="#ffffff" stroke={color as string} strokeWidth="1.6" />
            </g>
          ))}
        </g>

        {/* Right Calibrated Official Spectrum Beams (Prism 414,240 -> Gateway Lighthouse 704,256) */}
        <g fill="none" strokeLinecap="round">
          <path d="M414 234 L 700 216" stroke="url(#pm-beam-gold)" strokeWidth="4.2" />
          <path d="M416 241 L 700 246" stroke="url(#pm-beam-cyan)" strokeWidth="4.8" />
          <path d="M414 248 L 700 276" stroke="url(#pm-beam-jade)" strokeWidth="4.2" />

          <path d="M414 234 L 700 216" stroke="#fef9c3" strokeWidth="2.2" className={styles.harmonicFlow} />
          <path d="M416 241 L 700 246" stroke="#f0f9ff" strokeWidth="2.5" className={styles.harmonicFlow} />
          <path d="M414 248 L 700 276" stroke="#d1fae5" strokeWidth="2.2" className={styles.harmonicFlow} />
        </g>

        {/* Central Observatory Pedestal & Promontory */}
        <path
          fill="var(--pm-hill-3)"
          d="M256 426 C 310 380, 352 370, 392 370 C 432 370, 474 380, 528 426 Z"
        />
        <g transform="translate(392 370)">
          <path d="M-34 0 L34 0 L26 -15 L-26 -15 Z" fill="var(--pm-tower-wall)" opacity="0.9" />
          <path d="M-20 -15 L20 -15 L15 -26 L-15 -26 Z" fill="var(--pm-tower-roof)" />
          <ellipse cx="0" cy="-26" rx="26" ry="4.5" fill="#38bdf8" opacity="0.34" />
        </g>

        {/* Central Levitating Crystal Prism & Celestial Astrolabe */}
        <g transform="translate(392 240)">
          <circle r="112" fill="url(#pm-prism-aura)" className={styles.beaconGlow} />

          <g className={styles.ringOrbitSlow}>
            <circle r="72" stroke="var(--pm-prism-stroke)" strokeOpacity="0.34" strokeWidth="1.2" strokeDasharray="6 6" fill="none" />
            <circle cx="0" cy="-72" r="3.2" fill="#fde68a" />
            <circle cx="0" cy="72" r="3.2" fill="#38bdf8" />
            <circle cx="-72" cy="0" r="2.6" fill="#a78bfa" />
            <circle cx="72" cy="0" r="2.6" fill="#34d399" />
          </g>

          <g className={styles.ringOrbitReverse}>
            <circle r="51" stroke="#7dd3fc" strokeOpacity="0.46" strokeWidth="1.3" fill="none" />
            <path d="M-51 0 H-43 M43 0 H51 M0 -51 V-43 M0 43 V51" stroke="#fde68a" strokeWidth="1.6" />
          </g>

          <g className={styles.prismFloat}>
            <polygon points="0,-40 -30,11 0,42" fill="var(--pm-prism-left)" />
            <polygon points="0,-40 30,11 0,42" fill="var(--pm-prism-right)" />
            <polygon points="0,-40 -17,7 0,19 17,7" fill="var(--pm-prism-top)" />
            <polygon
              points="0,-40 30,11 0,42 -30,11"
              fill="none"
              stroke="var(--pm-prism-stroke)"
              strokeWidth="1.8"
              strokeLinejoin="round"
            />
            <line x1="0" y1="-40" x2="0" y2="42" stroke="#ffffff" strokeOpacity="0.72" strokeWidth="1.2" />
            <line x1="-30" y1="11" x2="30" y2="11" stroke="#e0f2fe" strokeOpacity="0.58" strokeWidth="1.1" />
            <circle cx="0" cy="4" r="6.5" fill="#fffbeb" opacity="0.92" />
          </g>
        </g>

        {/* Right Promontory & Warm Gateway Observatory Pavilion */}
        <path
          fill="var(--pm-hill-3)"
          d="M566 438 C 632 378, 706 362, 880 380 L 880 520 L 542 520 Z"
        />

        <g transform="translate(710 258)">
          <circle cx="6" cy="14" r="88" fill="url(#pm-window-warm)" className={styles.beaconGlow} />

          {/* Main Gateway Lighthouse / Observatory */}
          <path d="M-28 116 L-20 -20 L20 -20 L28 116 Z" fill="var(--pm-tower-wall)" />
          <path d="M-30 -20 L0 -50 L30 -20 Z" fill="var(--pm-tower-roof)" />
          <line x1="0" y1="-50" x2="0" y2="-68" stroke="var(--pm-tower-roof)" strokeWidth="2.8" strokeLinecap="round" />
          <circle cx="0" cy="-70" r="4.6" fill="#fde68a" />

          <rect x="-25" y="-22" width="50" height="6.5" rx="2" fill="var(--pm-tower-roof)" />

          {/* Warm Lit Windows */}
          <rect x="-12" y="-6" width="24" height="28" rx="12" fill="#fde68a" />
          <line x1="0" y1="-6" x2="0" y2="22" stroke="var(--pm-tower-roof)" strokeWidth="2" />
          <line x1="-12" y1="8" x2="12" y2="8" stroke="var(--pm-tower-roof)" strokeWidth="2" />

          <rect x="-10" y="38" width="20" height="22" rx="4" fill="#fcd34d" />
          <line x1="0" y1="38" x2="0" y2="60" stroke="var(--pm-tower-roof)" strokeWidth="1.8" />

          {/* Side Annex Cottage */}
          <path d="M26 58 H78 V116 H26 Z" fill="var(--pm-tower-wall)" />
          <path d="M20 60 L52 35 L84 60 Z" fill="var(--pm-tower-roof)" />
          <rect x="39" y="72" width="24" height="20" rx="3" fill="#fde68a" />
          <line x1="51" y1="72" x2="51" y2="92" stroke="var(--pm-tower-roof)" strokeWidth="1.8" />
          <line x1="39" y1="82" x2="63" y2="82" stroke="var(--pm-tower-roof)" strokeWidth="1.8" />
        </g>

        {/* Foreground Silhouette Shore */}
        <path
          fill="var(--pm-hill-3)"
          d="M0 462 C 140 438, 290 446, 440 468 C 600 444, 750 446, 880 466 L 880 520 L 0 520 Z"
          opacity="0.92"
        />
      </svg>
    </div>
  );
};
