import { useI18n } from '../../i18n';
import { ApiOutlined } from '../icons';
import { ComposerPicker, ComposerPickerList } from './ComposerPicker';
import styles from './Workspace.module.css';

export type InferenceEndpoint = 'chat' | 'responses';

export const DEFAULT_INFERENCE_ENDPOINT: InferenceEndpoint = 'chat';

export const INFERENCE_ENDPOINTS: readonly InferenceEndpoint[] = ['chat', 'responses'];

export const INFERENCE_ENDPOINT_PATHS: Record<InferenceEndpoint, string> = {
  chat: '/v1/chat/completions',
  responses: '/v1/responses',
};

export function parseInferenceEndpoint(value: unknown): InferenceEndpoint {
  return value === 'responses' ? 'responses' : 'chat';
}

export interface EndpointPickerProps {
  value: InferenceEndpoint;
  onChange: (value: InferenceEndpoint) => void;
  isDisabled?: boolean;
}

export function EndpointPicker({ value, onChange, isDisabled = false }: EndpointPickerProps) {
  const { tr } = useI18n();
  const title = tr('推理端点', 'Inference Endpoint');
  const shortLabel = value === 'responses' ? 'Responses' : 'Chat';

  return (
    <ComposerPicker
      label={title}
      valueLabel={shortLabel}
      icon={<ApiOutlined />}
      testId="endpoint-chip"
      contentTestId="endpoint-popover"
      isDisabled={isDisabled}
      surfaceClassName={styles['endpoint-surface']}
    >
      {(close) => (
        <>
          <div className={styles['picker-head']}>
            <span>{title}</span>
          </div>
          <ComposerPickerList
            label={title}
            value={value}
            options={INFERENCE_ENDPOINTS.map((endpoint) => ({
              value: endpoint,
              label: endpoint === 'responses' ? 'Responses' : 'Chat Completions',
              detail: INFERENCE_ENDPOINT_PATHS[endpoint],
            }))}
            onSelect={(next) => {
              onChange(parseInferenceEndpoint(next));
              close();
            }}
          />
        </>
      )}
    </ComposerPicker>
  );
}
