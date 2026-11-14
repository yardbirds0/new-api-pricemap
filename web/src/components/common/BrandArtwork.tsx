import React from 'react';
import { useTheme } from '../../theme/ThemeContext';

export type BrandShape = 'mark' | 'wordmark';

export interface BrandArtworkProps {
  shape: BrandShape;
  height: number;
  className?: string;
  label?: string;
}

function PriceMapGlyph({ uid }: { uid: string }) {
  const bgId = `pm-seal-bg-${uid}`;
  const prismId = `pm-seal-prism-${uid}`;

  return (
    <>
      <defs>
        <linearGradient id={bgId} x1="6" y1="6" x2="42" y2="42" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#0ea5e9" stopOpacity="0.24" />
          <stop offset="1" stopColor="#0284c7" stopOpacity="0.1" />
        </linearGradient>
        <linearGradient id={prismId} x1="14" y1="10" x2="34" y2="38" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#bae6fd" />
          <stop offset="0.52" stopColor="#38bdf8" />
          <stop offset="1" stopColor="#0284c7" />
        </linearGradient>
      </defs>
      <rect
        x="3"
        y="3"
        width="42"
        height="42"
        rx="13"
        fill={`url(#${bgId})`}
        stroke="#38bdf8"
        strokeOpacity="0.42"
        strokeWidth="1.25"
      />
      <circle
        cx="24"
        cy="24"
        r="15.5"
        stroke="#7dd3fc"
        strokeOpacity="0.34"
        strokeWidth="1"
        strokeDasharray="3 3"
      />
      <path
        d="M7 27C12 26.5 15.5 25 19 24"
        stroke="#f59e0b"
        strokeWidth="1.7"
        strokeLinecap="round"
        strokeOpacity="0.88"
      />
      <path
        d="M8 21C12.5 21.5 15.5 22.8 19 24"
        stroke="#a78bfa"
        strokeWidth="1.6"
        strokeLinecap="round"
        strokeOpacity="0.88"
      />
      <polygon
        points="24,10 34,26 24,37 14,26"
        fill={`url(#${prismId})`}
        stroke="#e0f2fe"
        strokeWidth="1.25"
        strokeLinejoin="round"
      />
      <path
        d="M24 10V37M14 26L24 23L34 26"
        stroke="#f0f9ff"
        strokeOpacity="0.74"
        strokeWidth="1"
      />
      <path
        d="M30 22.5L41 19.5"
        stroke="#fbbf24"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
      <path
        d="M31 25.5L41.5 25.5"
        stroke="#38bdf8"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
      <path
        d="M30 28.5L41 31.5"
        stroke="#34d399"
        strokeWidth="1.65"
        strokeLinecap="round"
      />
    </>
  );
}

export const BrandArtwork: React.FC<BrandArtworkProps> = ({
  shape,
  height,
  className,
  label,
}) => {
  const { theme } = useTheme();
  const rawId = React.useId();
  const uid = rawId.replace(/[^a-zA-Z0-9_-]/g, '');
  const ink = theme.palette.fg;
  const accent = theme.palette.accent;

  if (shape === 'mark') {
    return (
      <svg
        className={className}
        viewBox="0 0 48 48"
        width={height}
        height={height}
        fill="none"
        role={label ? 'img' : 'presentation'}
        aria-label={label}
        aria-hidden={label ? undefined : true}
        focusable="false"
      >
        <PriceMapGlyph uid={uid} />
      </svg>
    );
  }

  return (
    <span
      className={className}
      role={label ? 'img' : undefined}
      aria-label={label}
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: Math.max(7, Math.round(height * 0.36)),
        lineHeight: 1,
        userSelect: 'none',
      }}
    >
      <svg
        viewBox="0 0 48 48"
        width={height}
        height={height}
        fill="none"
        aria-hidden="true"
        focusable="false"
        style={{ flexShrink: 0, display: 'block' }}
      >
        <PriceMapGlyph uid={uid} />
      </svg>
      <span
        style={{
          fontFamily: 'var(--font-ui, sans-serif)',
          fontSize: Math.max(15, Math.round(height * 0.72)),
          fontWeight: 700,
          letterSpacing: '-0.025em',
          whiteSpace: 'nowrap',
        }}
      >
        <span style={{ color: ink }}>Price</span>
        <span style={{ color: accent }}>Map</span>
      </span>
    </span>
  );
};
