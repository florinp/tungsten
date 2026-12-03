import { useFieldProps, type Node, type ToggleProps } from '@tungsten-admin/core';
import { Field, FieldContent, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';
import { span } from '@/components/tungsten/fields/text-input';

export function ToggleField({ node }: { node: Node }) {
  const field = useFieldProps<ToggleProps, boolean | null>(node);
  const props = field.node.props;

  return (
    <Field orientation="horizontal" data-invalid={field.invalid} className={span(props.columnSpan)}>
      <Switch
        id={field.id}
        name={field.path}
        checked={field.value === true}
        onCheckedChange={(checked: boolean) => field.onChange(checked)}
        onBlur={field.onBlur}
        disabled={field.disabled}
        aria-invalid={field.invalid}
        aria-describedby={field.describedBy}
      />
      <FieldContent>
        <FieldLabel htmlFor={field.id}>{props.label}</FieldLabel>
        {props.helperText && <FieldDescription id={`${field.id}-description`}>{props.helperText}</FieldDescription>}
        <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
      </FieldContent>
    </Field>
  );
}
