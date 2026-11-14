import React from 'react';
import {
  emptyCustomPalette,
  getBuiltInPalette,
  resolvePalette,
  type BuiltInPaletteId,
  type CustomPalette,
  type PaletteRef,
  type ResolvedPalette,
  type ThemeCore,
  type ThemeMode,
} from './palette';
import {
  DEFAULT_THEME_PREFERENCES,
  nextModePreference,
  readStoredThemePreferences,
  resolveModePreference,
  writeStoredThemePreferences,
  type ThemeModePreference,
  type ThemePreferences,
} from './themePreference';
import { themePaletteCssVariables } from './themeConfig';

export interface ThemeContextValue {
  preferences: ThemePreferences;
  modePreference: ThemeModePreference;
  themeMode: ThemeMode;
  theme: ResolvedPalette;
  systemMode: ThemeMode;
  setModePreference: (next: ThemeModePreference) => void;
  cycleModePreference: () => void;
  setPaletteRef: (mode: ThemeMode, ref: PaletteRef) => void;
  updateCustomCore: (mode: ThemeMode, core: ThemeCore) => void;
  updateCustomBase: (mode: ThemeMode, base: BuiltInPaletteId) => void;
  resetCustomPalette: (mode: ThemeMode) => void;
}

const ThemeContext = React.createContext<ThemeContextValue | undefined>(undefined);

function bootstrapPreferences(): { preferences: ThemePreferences; isDirty: boolean } {
  return readStoredThemePreferences() ?? { preferences: DEFAULT_THEME_PREFERENCES, isDirty: false };
}

function useSystemMode(): ThemeMode {
  const [systemMode, setSystemMode] = React.useState<ThemeMode>(() =>
    typeof window !== 'undefined' && window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark',
  );
  React.useEffect(() => {
    if (typeof window === 'undefined' || !window.matchMedia) return undefined;
    const query = window.matchMedia('(prefers-color-scheme: light)');
    const handleChange = (event: MediaQueryListEvent) => setSystemMode(event.matches ? 'light' : 'dark');
    query.addEventListener('change', handleChange);
    return () => query.removeEventListener('change', handleChange);
  }, []);
  return systemMode;
}

export const ThemeProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const bootstrap = React.useMemo(bootstrapPreferences, []);
  const [preferences, setPreferences] = React.useState<ThemePreferences>(bootstrap.preferences);
  const systemMode = useSystemMode();

  const themeMode: ThemeMode = resolveModePreference(preferences.mode, systemMode);
  const theme = React.useMemo(
    () => resolvePalette(themeMode, preferences.palettes[themeMode], preferences.custom[themeMode]),
    [preferences.custom, preferences.palettes, themeMode],
  );

  React.useLayoutEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = theme.id;
    root.dataset.themeMode = themeMode;
    root.dataset.themePreference = preferences.mode;
    root.style.colorScheme = themeMode;
    for (const [name, value] of Object.entries(themePaletteCssVariables(theme.palette))) {
      root.style.setProperty(name, value);
    }
  }, [preferences.mode, theme, themeMode]);

  React.useEffect(() => {
    writeStoredThemePreferences(preferences, false);
  }, [preferences]);

  const setModePreference = React.useCallback(
    (next: ThemeModePreference) => setPreferences((current) => ({ ...current, mode: next })),
    [],
  );

  const cycleModePreference = React.useCallback(() => {
    setPreferences((current) => ({ ...current, mode: nextModePreference(current.mode) }));
  }, []);

  const setPaletteRef = React.useCallback(
    (mode: ThemeMode, ref: PaletteRef) => {
      setPreferences((current) => ({ ...current, palettes: { ...current.palettes, [mode]: ref } }));
    },
    [],
  );

  const updateCustomCore = React.useCallback(
    (mode: ThemeMode, core: ThemeCore) => {
      setPreferences((current) => {
        const existing = current.custom[mode] ?? emptyCustomPalette(mode, current.palettes[mode]);
        return {
          ...current,
          custom: { ...current.custom, [mode]: { ...existing, core } },
        };
      });
    },
    [],
  );

  const updateCustomBase = React.useCallback(
    (mode: ThemeMode, base: BuiltInPaletteId) => {
      setPreferences((current) => ({
        ...current,
        custom: {
          ...current.custom,
          [mode]: { base, core: { ...getBuiltInPalette(base).core } },
        },
      }));
    },
    [],
  );

  const resetCustomPalette = React.useCallback(
    (mode: ThemeMode) => {
      setPreferences((current) => {
        const existing: CustomPalette = current.custom[mode] ?? emptyCustomPalette(mode, current.palettes[mode]);
        return {
          ...current,
          custom: {
            ...current.custom,
            [mode]: { ...existing, core: { ...getBuiltInPalette(existing.base).core } },
          },
        };
      });
    },
    [],
  );

  const value = React.useMemo<ThemeContextValue>(
    () => ({
      preferences,
      modePreference: preferences.mode,
      themeMode,
      theme,
      systemMode,
      setModePreference,
      cycleModePreference,
      setPaletteRef,
      updateCustomCore,
      updateCustomBase,
      resetCustomPalette,
    }),
    [
      cycleModePreference,
      preferences,
      resetCustomPalette,
      setModePreference,
      setPaletteRef,
      systemMode,
      theme,
      themeMode,
      updateCustomBase,
      updateCustomCore,
    ],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
};

export function useTheme(): ThemeContextValue {
  const value = React.useContext(ThemeContext);
  if (!value) throw new Error('useTheme must be used inside ThemeProvider');
  return value;
}
