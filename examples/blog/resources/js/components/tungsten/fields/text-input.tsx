import { useFieldProps, type Node, type TextInputProps } from '@tungsten-admin/core';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

export function TextInputField({ node }: { node: Node }) {
  const field = useFieldProps<TextInputProps, string | null>(node);
  const props = field.node.props;

  return (
    <Field data-invalid={field.invalid} className={span(props.columnSpan)}>
      <FieldLabel htmlFor={field.id}>
        {props.label}
        {props.required && <span className="text-destructive">*</span>}
      </FieldLabel>
      <Input
        id={field.id}
        name={field.path}
        type={props.inputType}
        placeholder={props.placeholder}
        maxLength={props.maxLength || undefined}
        value={field.value ?? ''}
        onChange={(event) => field.onChange(event.target.value)}
        onBlur={field.onBlur}
        disabled={field.disabled}
        aria-invalid={field.invalid}
        aria-describedby={field.describedBy}
      />
      {props.helperText && <FieldDescription id={`${field.id}-description`}>{props.helperText}</FieldDescription>}
      <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
    </Field>
  );
}

export function span(columnSpan: number) {
  return columnSpan === 0 ? 'col-span-full' : undefined;
}
