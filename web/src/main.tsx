import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './assets/fonts/sarasa/core.css';
import './index.css';
import { registerSarasaFontShards } from './theme/sarasaFont';
import App from './App';

registerSarasaFontShards();

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
