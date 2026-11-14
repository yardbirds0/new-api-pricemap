import { Input } from 'antd';
import type { InputProps } from 'antd';
import clsx from 'clsx';
import { SearchOutlined } from '../icons';

export interface SearchInputProps
  extends Omit<InputProps, 'value' | 'onChange' | 'prefix' | 'allowClear' | 'aria-label' | 'type'> {
  value: string;
  onChange: (value: string) => void;
  label: string;
}

export function SearchInput({ value, onChange, label, placeholder, className, ...rest }: SearchInputProps) {
  return (
    <Input
      {...rest}
      className={clsx('search-input', className)}
      allowClear
      prefix={<SearchOutlined aria-hidden="true" />}
      aria-label={label}
      placeholder={placeholder ?? label}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}
