/// <reference types="vite/client" />

declare module '@lobehub/icons/es/*' {
  import React from 'react';
  const Component: React.ComponentType<{ size?: number | string; style?: React.CSSProperties; className?: string }>;
  export default Component;
}
