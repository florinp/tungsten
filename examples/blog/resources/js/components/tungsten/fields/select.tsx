import { useFieldProps, type Node, type SelectProps } from '@tungsten-admin/core';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { span } from '@/components/tungsten/fields/text-input';
import { selectRoot } from '@/components/tungsten/lib/slot';

export function SelectField({ node }: { node: Node }) {
  const field = useFieldProps<SelectProps, string | null>(node);
  const props = field.node.props;

  return (
    <Field data-invalid={field.invalid} className={span(props.columnSpan)}>
      <FieldLabel htmlFor={field.id}>
        {props.label}
        {props.required && <span className="text-destructive">*</span>}
      </FieldLabel>
      <Select
        {...selectRoot(props.options)}
        name={field.path}
        value={field.value ?? ''}
        onValueChange={(value: unknown) => field.onChange(typeof value === 'string' ? value : '')}
        disabled={field.disabled}
      >
        <SelectTrigger id={field.id} className="w-full" aria-invalid={field.invalid} aria-describedby={field.describedBy} onBlur={field.onBlur}>
          <SelectValue placeholder={props.placeholder || 'Select an option'} />
        </SelectTrigger>
        <SelectContent>
          {props.options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {props.helperText && <FieldDescription id={`${field.id}-description`}>{props.helperText}</FieldDescription>}
      <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
    </Field>
  );
}
