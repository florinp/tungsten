import { useFieldProps, type Node, type TextareaProps } from '@tungsten-admin/core';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Textarea } from '@/components/ui/textarea';
import { span } from '@/components/tungsten/fields/text-input';

export function TextareaField({ node }: { node: Node }) {
  const field = useFieldProps<TextareaProps, string | null>(node);
  const props = field.node.props;

  return (
    <Field data-invalid={field.invalid} className={span(props.columnSpan)}>
      <FieldLabel htmlFor={field.id}>
        {props.label}
        {props.required && <span className="text-destructive">*</span>}
      </FieldLabel>
      <Textarea
        id={field.id}
        name={field.path}
        rows={props.rows}
        // The textarea grows with its content unless the field sets a height.
        className={props.rows ? 'field-sizing-fixed' : undefined}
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
