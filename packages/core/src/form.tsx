import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { useController, useForm, useFormContext, type FieldValues } from 'react-hook-form';
import { normalizeErrors, type Errors } from './errors.js';
import { useAdminPage } from './page.js';
import type { FieldProps as WireFieldProps, Node } from './wire.gen.js';

/** FieldProps are what every field component receives (ADR-004). */
export interface FieldProps<P = WireFieldProps, V = unknown> {
  node: Node & { props: P };
  path: string;
  value: V;
  onChange(value: V): void;
  onBlur(): void;
  id: string;
  disabled: boolean;
  readOnly: boolean;
  required: boolean;
  invalid: boolean;
  error?: string;
  describedBy?: string;
}

export interface SchemaFormOptions {
  /** URL the form submits to. */
  action: string;
  method: 'post' | 'put' | 'patch' | 'delete';
  /** The record's state, the form's starting values. */
  defaultValues: Record<string, unknown>;
  /** Error bag for forms in action modals: "action:<action-id>". */
  errorBag?: string;
}

/**
 * useSchemaForm holds a schema form's state in React Hook Form, submits it
 * with an Inertia visit, and shows the server's validation errors on the
 * fields that sent them.
 */
export function useSchemaForm({ action, method, defaultValues, errorBag }: SchemaFormOptions) {
  const form = useForm<FieldValues>({ defaultValues });
  const [processing, setProcessing] = useState(false);
  const errors = normalizeErrors(useAdminPage().props.errors, errorBag);
  const shown = useRef<string[]>([]);

  const serialized = JSON.stringify(errors);
  useEffect(() => {
    for (const path of shown.current) {
      if (!(path in errors)) form.clearErrors(path);
    }
    for (const [path, message] of Object.entries(errors)) {
      form.setError(path, { type: 'server', message }, { shouldFocus: path === Object.keys(errors)[0] });
    }
    shown.current = Object.keys(errors);
    // Errors are compared by content: every visit parses a new object.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serialized]);

  const submit = form.handleSubmit((values) => {
    router.visit(action, {
      method,
      data: values,
      errorBag,
      preserveScroll: true,
      // Keep what the user typed when validation fails; otherwise the page
      // remounts with the record as saved.
      preserveState: 'errors',
      onStart: () => setProcessing(true),
      onFinish: () => setProcessing(false),
    });
  });

  return { form, submit, processing, errors };
}

/**
 * useFieldProps connects a field node to the surrounding form, for field
 * components rendered inside React Hook Form's FormProvider.
 */
export function useFieldProps<P extends WireFieldProps = WireFieldProps, V = unknown>(node: Node): FieldProps<P, V> {
  const path = node.path ?? node.id;
  const { control } = useFormContext();
  const { field, fieldState } = useController({ name: path, control });
  const props = node.props as P;
  const id = `field-${node.id.replaceAll('.', '-')}`;
  const error = fieldState.error?.message;

  return {
    node: node as Node & { props: P },
    path,
    value: field.value as V,
    onChange: (value: V) => field.onChange(value),
    onBlur: field.onBlur,
    id,
    disabled: field.disabled ?? false,
    readOnly: false,
    required: props.required,
    invalid: fieldState.invalid,
    error,
    describedBy: error ? `${id}-error` : props.helperText ? `${id}-description` : undefined,
  };
}

export type { Errors };
