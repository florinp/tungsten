import { applyMask, useFieldProps, useT, type Node, type TextInputProps } from '@tungsten-admin/core';
import { EyeIcon, EyeOffIcon } from 'lucide-react';
import { useState } from 'react';
import { Input } from '@/components/ui/input';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput, InputGroupText } from '@/components/ui/input-group';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { Icon } from '@/components/tungsten/lib/icons';
import { cn } from '@/lib/utils';

export function TextInputField({ node }: { node: Node }) {
  const field = useFieldProps<TextInputProps, string | number | null>(node);
  const props = field.node.props;
  const [revealed, setRevealed] = useState(false);
  const t = useT();
  const numeric = props.inputType === 'number';

  const input = {
    ...controlProps(field),
    name: field.path,
    type: props.inputType === 'password' && revealed ? 'text' : props.inputType,
    placeholder: props.placeholder,
    maxLength: props.maxLength || undefined,
    minLength: props.minLength || undefined,
    min: props.min ?? undefined,
    max: props.max ?? undefined,
    step: props.step ?? undefined,
    readOnly: field.readOnly,
    autoFocus: props.autofocus,
    autoComplete: props.autocomplete,
    inputMode: numeric ? ('decimal' as const) : undefined,
    value: field.value ?? '',
    onChange: (event: React.ChangeEvent<HTMLInputElement>) => {
      const text = event.target.value;
      if (numeric) field.onChange(text === '' || Number.isNaN(Number(text)) ? (text === '' ? null : text) : Number(text));
      else field.onChange(props.mask ? applyMask(props.mask, text) : text);
    },
  };

  // Near its limit a field counts its characters, so text past the limit
  // isn't cut off unseen; at the limit the count is announced.
  const length = typeof field.value === 'string' ? field.value.length : 0;
  const max = props.maxLength ?? 0;
  const counted = !numeric && max > 0 && length >= max * 0.9;
  const full = counted && length >= max;

  const decorated = props.prefix || props.suffix || props.prefixIcon || props.suffixIcon || props.revealable;

  return (
    <FieldShell field={field}>
      {decorated ? (
        <InputGroup>
          <InputGroupInput {...input} />
          {(props.prefix || props.prefixIcon) && (
            <InputGroupAddon align="inline-start">
              <Icon name={props.prefixIcon} />
              {props.prefix && <InputGroupText>{props.prefix}</InputGroupText>}
            </InputGroupAddon>
          )}
          {(props.suffix || props.suffixIcon || props.revealable) && (
            <InputGroupAddon align="inline-end">
              {props.suffix && <InputGroupText>{props.suffix}</InputGroupText>}
              <Icon name={props.suffixIcon} />
              {props.revealable && (
                <InputGroupButton size="icon-xs" aria-label={t(revealed ? 'forms.password.hide' : 'forms.password.show')} onClick={() => setRevealed(!revealed)}>
                  {revealed ? <EyeOffIcon /> : <EyeIcon />}
                </InputGroupButton>
              )}
            </InputGroupAddon>
          )}
        </InputGroup>
      ) : (
        <Input {...input} />
      )}
      {counted && (
        <p className={cn('text-end text-xs tabular-nums', full ? 'text-destructive' : 'text-muted-foreground')} aria-live={full ? 'polite' : 'off'}>
          {t('forms.characters', { count: length, max })}
        </p>
      )}
    </FieldShell>
  );
}
