import React from 'react';
import { Button, Dropdown, Form, Input } from 'antd';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowRightOutlined,
  CheckOutlined,
  DesktopOutlined,
  ExclamationCircleOutlined,
  KeyOutlined,
  LanguagesOutlined,
  LockOutlined,
  MoonOutlined,
  SafetyCertificateOutlined,
  SunOutlined,
  UserOutlined,
} from '../icons';
import {
  api,
  ApiClientError,
  setCsrfToken,
  setUnauthorizedHandler,
} from '../../services/api';
import type { AuthSessionInfo } from '../../types/api';
import { useTheme } from '../../theme/ThemeContext';
import { useI18n, type Locale } from '../../i18n';
import { PriceMapSeal, PrismAstrolabePanorama } from './PriceMapAuthArtwork';
import styles from './AuthGate.module.css';

export const AuthContext = React.createContext<AuthSessionInfo | null>(null);

export function useAuth(): AuthSessionInfo | null {
  return React.useContext(AuthContext);
}

async function fetchAuthSession(): Promise<AuthSessionInfo> {
  const session = await api.getAuthMe();
  setCsrfToken(session.csrf_token);
  return session;
}

export const AuthGate: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const queryClient = useQueryClient();
  const { tr } = useI18n();

  const sessionQuery = useQuery({
    queryKey: ['auth'],
    queryFn: fetchAuthSession,
    retry: false,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });

  React.useEffect(() => {
    setUnauthorizedHandler(() => {
      setCsrfToken('');
      queryClient.setQueryData<AuthSessionInfo>(['auth'], (prev) => ({
        authenticated: false,
        auth_enabled: true,
        needs_setup: false,
        env_managed: prev?.env_managed ?? false,
      }));
    });
    return () => setUnauthorizedHandler(undefined);
  }, [queryClient]);

  if (sessionQuery.isPending) {
    return (
      <div className={styles.waitScreen} role="status" aria-label={tr('正在连接 PriceMap', 'Connecting to PriceMap')}>
        <PriceMapSeal size={52} className={styles.waitSeal} />
        <span>{tr('正在开启 PriceMap', 'Opening PriceMap')}</span>
      </div>
    );
  }

  const session = sessionQuery.data;
  if (session && (!session.auth_enabled || session.authenticated)) {
    return <AuthContext.Provider value={session}>{children}</AuthContext.Provider>;
  }

  const initialErr =
    sessionQuery.error instanceof Error ? sessionQuery.error.message : '';

  return (
    <AdminSignInScreen
      needsSetup={Boolean(session?.needs_setup)}
      setupLocked={Boolean(session?.setup_locked)}
      initialError={initialErr}
      onAuthenticated={(nextSession) => {
        setCsrfToken(nextSession.csrf_token);
        queryClient.setQueryData(['auth'], nextSession);
        void queryClient.invalidateQueries({
          predicate: (q) => q.queryKey[0] !== 'auth',
        });
      }}
    />
  );
};

interface AdminSignInScreenProps {
  needsSetup: boolean;
  setupLocked?: boolean;
  initialError?: string;
  onAuthenticated: (session: AuthSessionInfo) => void;
}

const AdminSignInScreen: React.FC<AdminSignInScreenProps> = ({
  needsSetup,
  setupLocked = false,
  initialError = '',
  onAuthenticated,
}) => {
  const { themeMode, modePreference, cycleModePreference } = useTheme();
  const { locale, setLocale, tr } = useI18n();
  const [form] = Form.useForm();
  const [submitting, setSubmitting] = React.useState(false);
  const [errorMsg, setErrorMsg] = React.useState(initialError);

  React.useEffect(() => {
    const pageTitle = needsSetup
      ? tr('初始化管理员 · PriceMap', 'Initialize Admin · PriceMap')
      : tr('管理员登录 · PriceMap', 'Admin Sign In · PriceMap');
    const prevTitle = document.title;
    document.title = pageTitle;
    return () => {
      document.title = prevTitle;
    };
  }, [needsSetup, tr]);

  const modeIcon =
    modePreference === 'light' ? (
      <SunOutlined />
    ) : modePreference === 'dark' ? (
      <MoonOutlined />
    ) : (
      <DesktopOutlined />
    );

  const modeText =
    modePreference === 'light'
      ? tr('浅色', 'Light')
      : modePreference === 'dark'
        ? tr('深色', 'Dark')
        : tr('自动', 'Auto');

  const handleFinish = async (values: {
    username: string;
    password: string;
    confirmPassword?: string;
  }) => {
    setErrorMsg('');
    if (needsSetup && values.password !== values.confirmPassword) {
      setErrorMsg(tr('两次输入的密码不一致，请重新确认', 'Passwords do not match'));
      return;
    }
    setSubmitting(true);
    try {
      const next = needsSetup
        ? await api.setupAdmin({
            username: values.username.trim(),
            password: values.password,
          })
        : await api.loginAdmin({
            username: values.username.trim(),
            password: values.password,
            remember: true,
          });
      onAuthenticated(next);
    } catch (err) {
      if (err instanceof ApiClientError) {
        setErrorMsg(err.message);
      } else if (err instanceof Error) {
        setErrorMsg(err.message);
      } else {
        setErrorMsg(tr('登录请求失败，请稍后重试', 'Authentication failed, please try again'));
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className={styles.authRoot} data-mode={themeMode}>
      <section className={styles.storyPane} aria-hidden="true">
        <PrismAstrolabePanorama />
        <div className={styles.storyVeil} />
        <div className={styles.storyContent}>
          <div className={styles.brandRow}>
            <PriceMapSeal size={42} />
            <strong className={styles.brandName}>PriceMap</strong>
            <span className={styles.brandTag}>New API</span>
          </div>

          <div className={styles.verseBlock}>
            <span className={styles.verseEyebrow}>
              {tr('NEW API 模型定价与渠道映射', 'NEW API PRICING & MAPPING')}
            </span>
            <h1 className={styles.verseTitle}>
              {locale === 'en' ? (
                <>
                  Standardize Model Names.
                  <br />
                  Sync Official Gateway Rates.
                </>
              ) : (
                <>
                  统一渠道模型命名，
                  <br />
                  同步官方价格与倍率。
                </>
              )}
            </h1>
            <p className={styles.verseDesc}>
              {tr(
                '直接从各厂商官方文档拉取模型单价，把不同上游渠道的模型归并为标准名称，核对差价后再写回 New API 后台。',
                'Pull model pricing directly from official vendor docs, map upstream channel models to standard IDs, and review diffs before writing back to New API.',
              )}
            </p>
          </div>

          <em className={styles.storyFoot}>
            {tr(
              '支持官方价格历史留档、分时计费换算与写回变更随时回退。',
              'Official price history · Time-tiered billing · One-click writeback rollback',
            )}
          </em>
        </div>
      </section>

      <section className={styles.formPane}>
        <div className={styles.topToolbar}>
          <button
            type="button"
            className={styles.toolBtn}
            onClick={cycleModePreference}
            title={tr('切换外观模式', 'Switch theme mode')}
          >
            {modeIcon}
            <span>{modeText}</span>
          </button>

          <Dropdown
            trigger={['click']}
            placement="bottomRight"
            menu={{
              selectedKeys: [locale],
              items: [
                {
                  key: 'zh',
                  label: (
                    <span style={{ display: 'inline-flex', alignItems: 'center', justifyContent: 'space-between', minWidth: 96, gap: 10 }}>
                      <span>简体中文</span>
                      {locale === 'zh' && <CheckOutlined style={{ color: 'var(--accent)', fontSize: 12 }} />}
                    </span>
                  ),
                },
                {
                  key: 'en',
                  label: (
                    <span style={{ display: 'inline-flex', alignItems: 'center', justifyContent: 'space-between', minWidth: 96, gap: 10 }}>
                      <span>English</span>
                      {locale === 'en' && <CheckOutlined style={{ color: 'var(--accent)', fontSize: 12 }} />}
                    </span>
                  ),
                },
              ],
              onClick: ({ key }) => {
                if (key === 'zh' || key === 'en') {
                  setLocale(key as Locale);
                }
              },
            }}
          >
            <button type="button" className={styles.toolBtn}>
              <LanguagesOutlined />
              <span>{locale === 'en' ? 'EN' : '中文'}</span>
            </button>
          </Dropdown>
        </div>

        <div className={styles.authCard}>
          <div className={styles.mobileBrand}>
            <PriceMapSeal size={36} />
            <strong>PriceMap</strong>
          </div>

          <span className={styles.cardEyebrow}>
            <i className={styles.diamond} />
            {needsSetup
              ? tr('首次部署初始化', 'INITIAL SETUP')
              : tr('安全访问控制', 'ADMIN CONSOLE')}
          </span>

          <h2 className={styles.cardTitle}>
            {needsSetup
              ? tr('设置管理员账号', 'Create Admin Account')
              : tr('登录管理控制台', 'Sign In to PriceMap')}
          </h2>

          <p className={styles.cardDesc}>
            {needsSetup
              ? tr(
                  '首次启动请创建网站管理员账号与密码，凭据将加密存储在本地密钥库中。',
                  'Set up your administrator username and password. Credentials are encrypted in the local vault.',
                )
              : setupLocked
                ? tr(
                    '当前未开放远端页面初始化。请通过环境变量 PRICEMAP_ADMIN_USER / PRICEMAP_ADMIN_PASS 配置管理员账号密码，或在服务器本机完成初始化。',
                    'Remote browser initialization is disabled. Set PRICEMAP_ADMIN_USER / PRICEMAP_ADMIN_PASS or initialize locally on 127.0.0.1.',
                  )
                : tr(
                    '请输入网站管理员账号与密码以查看和配置站点定价。',
                    'Enter your administrator credentials to view and manage gateway pricing.',
                  )}
          </p>

          <Form
            form={form}
            layout="vertical"
            requiredMark={false}
            size="large"
            initialValues={{ username: needsSetup ? 'admin' : '' }}
            onFinish={(vals) => void handleFinish(vals)}
            onValuesChange={() => {
              if (errorMsg) setErrorMsg('');
            }}
          >
            <Form.Item
              label={tr('管理员账号', 'Administrator Username')}
              name="username"
              rules={[
                { required: true, message: tr('请输入管理员账号', 'Please enter username') },
                { min: 2, message: tr('账号至少 2 个字符', 'At least 2 characters') },
              ]}
            >
              <Input
                autoComplete="username"
                maxLength={40}
                autoFocus={!needsSetup}
                placeholder={tr('例如：admin', 'e.g. admin')}
                prefix={<UserOutlined style={{ color: 'var(--fg-3)', marginRight: 4 }} />}
              />
            </Form.Item>

            <Form.Item
              label={needsSetup ? tr('设置管理员密码', 'Administrator Password') : tr('管理员密码', 'Password')}
              name="password"
              rules={[
                { required: true, message: tr('请输入管理员密码', 'Please enter password') },
                ...(needsSetup
                  ? [{ min: 6, message: tr('密码长度至少 6 位', 'At least 6 characters') }]
                  : []),
              ]}
            >
              <Input.Password
                autoComplete={needsSetup ? 'new-password' : 'current-password'}
                maxLength={128}
                autoFocus={needsSetup}
                placeholder={needsSetup ? tr('至少 6 位字符', 'At least 6 characters') : tr('输入管理员密码', 'Enter password')}
                prefix={<KeyOutlined style={{ color: 'var(--fg-3)', marginRight: 4 }} />}
              />
            </Form.Item>

            {needsSetup && (
              <Form.Item
                label={tr('确认管理员密码', 'Confirm Password')}
                name="confirmPassword"
                rules={[
                  { required: true, message: tr('请再次输入管理员密码', 'Please confirm password') },
                ]}
              >
                <Input.Password
                  autoComplete="new-password"
                  maxLength={128}
                  placeholder={tr('再次输入上方密码', 'Re-enter password')}
                  prefix={<LockOutlined style={{ color: 'var(--fg-3)', marginRight: 4 }} />}
                />
              </Form.Item>
            )}

            {errorMsg && (
              <div className={styles.errorBox} role="alert">
                <ExclamationCircleOutlined className={styles.errorIcon} />
                <span>{errorMsg}</span>
              </div>
            )}

            <Button
              type="primary"
              htmlType="submit"
              block
              loading={submitting}
              className={styles.submitBtn}
              data-testid="auth-submit-btn"
            >
              <span>
                {needsSetup
                  ? tr('创建账号并进入', 'Initialize & Enter')
                  : tr('进入控制台', 'Sign In')}
              </span>
              <ArrowRightOutlined style={{ fontSize: 15 }} />
            </Button>
          </Form>

          <span className={styles.cardFoot}>
            <SafetyCertificateOutlined style={{ fontSize: 13 }} />
            <span>
              {tr(
                '本地加密会话保护 · 未授权无法读取任何配置与价格数据',
                'Encrypted local session · All pricing & gateway data require authentication',
              )}
            </span>
          </span>
        </div>
      </section>
    </main>
  );
};
