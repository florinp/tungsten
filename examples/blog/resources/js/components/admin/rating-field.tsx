import type { FieldProps } from '@tungsten-admin/core';
import { StarIcon } from 'lucide-react';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';

type RatingProps = { label: string; required: boolean; helperText?: string; max?: number };

/**
 * RatingField is the blog's custom field, registered as "app.rating" and
 * used from Go as form.Custom("app.rating", "rating"). It receives the same
 * FieldProps as the built-in fields, so errors and dirty tracking work.
 */
export function RatingField(field: FieldProps<RatingProps, number | null>) {
  const props = field.node.props;
  const max = props.max ?? 5;
  const value = field.value ?? 0;

  return (
    <Field data-invalid={field.invalid}>
      <FieldLabel id={`${field.id}-label`}>
        {props.label}
        {field.required && <span className="text-destructive">*</span>}
        {field.dirty && <span className="ml-auto text-xs font-normal text-muted-foreground">Unsaved</span>}
      </FieldLabel>
      <div role="radiogroup" aria-labelledby={`${field.id}-label`} aria-describedby={field.describedBy} className="flex gap-1">
        {Array.from({ length: max }, (_, i) => i + 1).map((n) => (
          <button
            key={n}
            type="button"
            role="radio"
            aria-checked={value === n}
            aria-label={`${n} of ${max}`}
            disabled={field.disabled || field.readOnly}
            onClick={() => field.onChange(n === value ? 0 : n)}
            onBlur={field.onBlur}
            className="rounded p-0.5 text-amber-500 focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
          >
            <StarIcon className="size-6" fill={n <= value ? 'currentColor' : 'none'} />
          </button>
        ))}
      </div>
      {props.helperText && <FieldDescription id={`${field.id}-description`}>{props.helperText}</FieldDescription>}
      <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
    </Field>
  );
}
