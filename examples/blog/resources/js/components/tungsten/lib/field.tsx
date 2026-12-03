import type { FieldProps } from '@tungsten-admin/core';
import type { ReactNode } from 'react';
import { Field, FieldContent, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';

type Common = { label: string; hiddenLabel?: boolean; helperText?: string; hint?: string };

function Label({ field, htmlFor }: { field: FieldProps; htmlFor?: string }) {
  const props = field.node.props as Common;

  return (
    <FieldLabel htmlFor={htmlFor} className={props.hiddenLabel ? 'sr-only' : undefined}>
      {props.label}
      {field.required && (
        <span aria-hidden="true" className="text-destructive">
          *
        </span>
      )}
      {props.hint && <span className="ms-auto text-xs font-normal text-muted-foreground">{props.hint}</span>}
    </FieldLabel>
  );
}

function Below({ field }: { field: FieldProps }) {
  const props = field.node.props as Common;

  return (
    <>
      {props.helperText && <FieldDescription id={`${field.id}-description`}>{props.helperText}</FieldDescription>}
      <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
    </>
  );
}

/**
 * FieldShell draws a field's label, helper text and error around its
 * control. Inline puts a small control, such as a checkbox, before the label.
 * Set labelFor to false when the control is a group without one input.
 */
export function FieldShell({ field, children, inline, labelFor = true }: { field: FieldProps; children: ReactNode; inline?: boolean; labelFor?: boolean }) {
  if (inline) {
    return (
      <Field orientation="horizontal" data-invalid={field.invalid} data-disabled={field.disabled}>
        {children}
        <FieldContent>
          <Label field={field} htmlFor={field.id} />
          <Below field={field} />
        </FieldContent>
      </Field>
    );
  }

  return (
    <Field data-invalid={field.invalid} data-disabled={field.disabled}>
      <Label field={field} htmlFor={labelFor ? field.id : undefined} />
      {children}
      <Below field={field} />
    </Field>
  );
}

/** controlProps are the accessibility props every control gets. */
export function controlProps(field: FieldProps) {
  return {
    id: field.id,
    'aria-invalid': field.invalid,
    'aria-describedby': field.describedBy,
    onFocus: field.onFocus,
    onBlur: field.onBlur,
    disabled: field.disabled,
  };
}
