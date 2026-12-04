import { normalizeCode, useFieldProps, type Node, type OneTimeCodeProps } from '@tungsten-admin/core';
import { REGEXP_ONLY_DIGITS, REGEXP_ONLY_DIGITS_AND_CHARS } from 'input-otp';
import { InputOTP, InputOTPGroup, InputOTPSlot } from '@/components/ui/input-otp';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';

/** OneTimeCodeField is a code typed one character per box, such as a two-factor code. */
export function OneTimeCodeField({ node }: { node: Node }) {
  const field = useFieldProps<OneTimeCodeProps, string | null>(node);
  const props = field.node.props;
  const length = props.length || 6;
  const alphanumeric = props.pattern === 'alphanumeric';

  return (
    <FieldShell field={field}>
      <InputOTP
        {...controlProps(field)}
        name={field.path}
        maxLength={length}
        pattern={alphanumeric ? REGEXP_ONLY_DIGITS_AND_CHARS : REGEXP_ONLY_DIGITS}
        inputMode={alphanumeric ? 'text' : 'numeric'}
        autoComplete="one-time-code"
        autoFocus={props.autofocus}
        value={field.value ?? ''}
        onChange={(value: string) => field.onChange(alphanumeric ? value.toUpperCase() : value)}
        pasteTransformer={(text: string) => normalizeCode(text, props.pattern, length)}
      >
        <InputOTPGroup>
          {Array.from({ length }, (_, index) => (
            <InputOTPSlot key={index} index={index} />
          ))}
        </InputOTPGroup>
      </InputOTP>
    </FieldShell>
  );
}
