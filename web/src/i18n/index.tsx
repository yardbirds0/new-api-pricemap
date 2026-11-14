import React from 'react';
import dayjs from 'dayjs';
import 'dayjs/locale/zh-cn';
import 'dayjs/locale/en';

export type Locale = 'zh' | 'en';

export const LOCALE_STORAGE_KEY = 'pricemap_locale';

function readInitialLocale(): Locale {
  if (typeof window === 'undefined') return 'zh';
  try {
    const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    if (stored === 'en' || stored === 'zh') return stored;
  } catch {
    // Ignore storage read issues
  }
  return 'zh';
}

let activeLocale: Locale = readInitialLocale();

function applyDocumentLocale(locale: Locale): void {
  activeLocale = locale;
  dayjs.locale(locale === 'en' ? 'en' : 'zh-cn');
  if (typeof document !== 'undefined') {
    document.documentElement.lang = locale === 'en' ? 'en' : 'zh-CN';
    document.documentElement.dataset.locale = locale;
  }
}

applyDocumentLocale(activeLocale);

export function getCurrentLocale(): Locale {
  return activeLocale;
}

export function trStatic<T>(zh: T, en: T, locale: Locale = activeLocale): T {
  return locale === 'en' ? en : zh;
}

export interface I18nContextValue {
  locale: Locale;
  isEn: boolean;
  setLocale: (next: Locale) => void;
  toggleLocale: () => void;
  tr: <T>(zh: T, en: T) => T;
}

const I18nContext = React.createContext<I18nContextValue | undefined>(undefined);

export const I18nProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [locale, setLocaleState] = React.useState<Locale>(() => readInitialLocale());

  const setLocale = React.useCallback((next: Locale) => {
    applyDocumentLocale(next);
    try {
      window.localStorage.setItem(LOCALE_STORAGE_KEY, next);
    } catch {
      // Ignore storage write issues
    }
    setLocaleState(next);
  }, []);

  const toggleLocale = React.useCallback(() => {
    setLocale(activeLocale === 'en' ? 'zh' : 'en');
  }, [setLocale]);

  React.useLayoutEffect(() => {
    applyDocumentLocale(locale);
  }, [locale]);

  const tr = React.useCallback(
    <T,>(zh: T, en: T): T => (locale === 'en' ? en : zh),
    [locale],
  );

  const value = React.useMemo<I18nContextValue>(
    () => ({
      locale,
      isEn: locale === 'en',
      setLocale,
      toggleLocale,
      tr,
    }),
    [locale, setLocale, toggleLocale, tr],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
};

export function useI18n(): I18nContextValue {
  const ctx = React.useContext(I18nContext);
  if (!ctx) {
    return {
      locale: activeLocale,
      isEn: activeLocale === 'en',
      setLocale: () => undefined,
      toggleLocale: () => undefined,
      tr: <T,>(zh: T, en: T): T => (activeLocale === 'en' ? en : zh),
    };
  }
  return ctx;
}
