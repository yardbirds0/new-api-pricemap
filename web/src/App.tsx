import React from 'react';
import { createBrowserRouter, RouterProvider, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { App as AntdApp, ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import { AppLayout } from './components/common/AppLayout';
import { AuthGate } from './components/auth/AuthGate';
import { ThemeProvider, useTheme } from './theme/ThemeContext';
import { createThemeConfig } from './theme/themeConfig';
import { I18nProvider, useI18n } from './i18n';
import { InstancesPage } from './pages/instances/InstancesPage';
import { ModelsPage } from './pages/models/ModelsPage';
import { MappingResultsPage } from './pages/models/MappingResultsPage';
import { PricingPage } from './pages/pricing/PricingPage';
import { SourcesPage } from './pages/sources/SourcesPage';
import { ChangesPage } from './pages/changes/ChangesPage';
import { AgentPage } from './pages/agent/AgentPage';
import { AgentRecordsPage } from './pages/records/AgentRecordsPage';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
      staleTime: 10000,
    },
  },
});

const router = createBrowserRouter([
  {
    path: '/',
    element: <AppLayout />,
    children: [
      { index: true, element: <Navigate to="/instances" replace /> },
      { path: 'instances', element: <InstancesPage /> },
      { path: 'site-models', element: <Navigate to="/models" replace /> },
      { path: 'models', element: <ModelsPage /> },
      { path: 'mapping-results', element: <MappingResultsPage /> },
      { path: 'pricing', element: <PricingPage /> },
      { path: 'model-list', element: <PricingPage /> },
      { path: 'sources', element: <SourcesPage /> },
      { path: 'changes', element: <ChangesPage /> },
      { path: 'agent', element: <AgentPage /> },
      { path: 'records', element: <AgentRecordsPage /> },
      { path: 'usage/events', element: <AgentRecordsPage /> },
      { path: '*', element: <Navigate to="/instances" replace /> },
    ],
  },
]);

const AppFrame: React.FC = () => {
  const { theme } = useTheme();
  const { locale } = useI18n();
  const themeConfig = React.useMemo(() => createThemeConfig(theme), [theme]);

  return (
    <ConfigProvider locale={locale === 'en' ? enUS : zhCN} theme={themeConfig}>
      <AntdApp
        message={{ maxCount: 3, duration: 2 }}
        notification={{ placement: 'top', top: 16, maxCount: 1, showProgress: true, pauseOnHover: true }}
      >
        <AuthGate>
          <RouterProvider router={router} />
        </AuthGate>
      </AntdApp>
    </ConfigProvider>
  );
};

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <I18nProvider>
        <ThemeProvider>
          <AppFrame />
        </ThemeProvider>
      </I18nProvider>
    </QueryClientProvider>
  );
}

export default App;
