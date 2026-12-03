import { useEffect, useMemo, useRef } from 'react';
import { createFormControl, useController, useFormState, useWatch } from 'react-hook-form';
import { conditionPaths, evaluate } from './conditions.js';
import { errorPaths, formPath } from './form-state.js';
import { createLiveTrigger } from './live.js';
import { concretePath } from './paths.js';
import { countErrors, useSchemaFormState } from './schema-form.js';
import { useScope } from './scope.js';
import type { AnyComponent } from './registry.js';
import type { Condition, FieldProps as WireFieldProps, Node } from './wire.gen.js';

/**
 * FieldProps are what every field component receives, built-in or custom
 * (ADR-004). Errors, dirty tracking, conditions and live updates come with
 * them.
 */
export interface FieldProps<P = WireFieldProps, V = unknown> {
  node: Node & { props: P };
  /** The value's path in the form, such as "items.2.name". */
  path: string;
  value: V;
  onChange(value: V): void;
  onFocus(): void;
  onBlur(): void;
  id: string;
  disabled: boolean;
  readOnly: boolean;
  required: boolean;
  invalid: boolean;
  dirty: boolean;
  error?: string;
  describedBy?: string;
  /** The concrete path of the repeater item the field sits in, or "". */
  scope: string;
}

// useWatch needs a control even when it watches nothing: outside a schema
// form it would otherwise read the missing form context and throw.
const idle = createFormControl().control;

/**
 * useCondition evaluates a node's condition against the surrounding form's
 * state, re-rendering only when a path it reads changes. Outside a schema
 * form, or without a condition, it returns fallback.
 */
export function useCondition(condition: Condition | null | undefined, fallback: boolean): boolean {
  const ctx = useSchemaFormState();
  const scope = useScope();
  const names = useMemo(
    () => (condition && ctx ? conditionPaths(condition, scope.path).map((p) => formPath(p, ctx.simple)) : []),
    [condition, ctx, scope.path],
  );
  useWatch({ control: ctx?.form.control ?? idle, name: names, disabled: names.length === 0 });
  if (!condition || !ctx) return fallback;

  return evaluate(condition, ctx.state(), { scope: scope.path, operation: ctx.operation });
}

/**
 * useErrorCount returns how many fields inside node have an error, such as
 * the fields of a tab, so the tab can be marked. It counts the errors the
 * form holds now: those of the last submit or wizard step, less those the
 * user has since fixed.
 */
export function useErrorCount(node: Node): number {
  const ctx = useSchemaFormState();
  const { errors } = useFormState({ control: ctx?.form.control ?? idle });
  if (!ctx) return 0;

  return countErrors(node, Object.fromEntries(errorPaths(errors).map((path) => [path, true])));
}

/**
 * useFieldProps connects a field node to the surrounding schema form, for
 * field components rendered inside a SchemaFormProvider.
 */
export function useFieldProps<P extends WireFieldProps = WireFieldProps, V = unknown>(node: Node): FieldProps<P, V> {
  const ctx = useSchemaFormState();
  if (!ctx) throw new Error('Tungsten: render fields inside a schema form.');
  const scope = useScope();
  const serverPath = concretePath(node.path ?? node.id, scope.path);
  const path = scope.simpleItem && node.path === scope.simpleItem ? `${serverPath}.value` : formPath(serverPath, ctx.simple);
  const { field, fieldState } = useController({ name: path, control: ctx.form.control });
  const props = (node.props ?? {}) as P;
  const id = `field-${path.replaceAll('.', '-')}`;
  const error = fieldState.error?.message;
  const required = useCondition(node.required, false) || props.required;

  const trigger = useMemo(
    () => (node.live ? createLiveTrigger(node.live, () => void ctx.live.changed(serverPath)) : undefined),
    [node.live, ctx.live, serverPath],
  );
  useEffect(() => () => trigger?.dispose(), [trigger]);
  const value = useRef(field.value);
  value.current = field.value;

  return {
    node: node as Node & { props: P },
    path,
    value: field.value as V,
    onChange: (next: V) => {
      field.onChange(next);
      // The server's message no longer describes the new value.
      if (fieldState.error) ctx.form.clearErrors(path);
      ctx.live.edited(serverPath);
      trigger?.change(next);
    },
    onFocus: () => trigger?.focus(value.current),
    onBlur: () => {
      field.onBlur();
      trigger?.blur();
    },
    id,
    disabled: scope.disabled,
    readOnly: props.readOnly ?? false,
    required,
    invalid: fieldState.invalid,
    dirty: fieldState.isDirty,
    error,
    describedBy: error ? `${id}-error` : props.helperText ? `${id}-description` : undefined,
    scope: scope.path,
  };
}

/**
 * CustomField renders a custom component (form.Custom in Go) with the same
 * FieldProps as a built-in field.
 */
export function CustomField({ node, component: Component }: { node: Node; component: AnyComponent }) {
  const props = useFieldProps(node);

  return <Component {...props} />;
}
