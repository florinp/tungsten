import { get, useFieldArray, useFormState, useWatch } from 'react-hook-form';
import { formPath, hydrateAt } from './form-state.js';
import { concretePath, setPath, type State } from './paths.js';
import { useSchemaFormState } from './schema-form.js';
import { useScope, type Scope } from './scope.js';
import type { Node, RepeaterProps } from './wire.gen.js';

/** RepeaterItem is one item of a repeater, to render with its scope. */
export interface RepeaterItem {
  /** key is a stable React key for the item. */
  key: string;
  index: number;
  /** scope is the ScopeProvider value of the item's fields. */
  scope: Scope;
}

/**
 * useRepeater manages a repeater's items in the form: add, remove, move
 * and clone happen in the browser, without a request (ADR-002). Render each
 * item's fields, the repeater node's children, inside its scope.
 */
export function useRepeater(node: Node) {
  const ctx = useSchemaFormState();
  if (!ctx) throw new Error('Tungsten: render repeaters inside a schema form.');
  const scope = useScope();
  const props = node.props as RepeaterProps;
  const serverPath = concretePath(node.path ?? '', scope.path);
  const name = formPath(serverPath, ctx.simple);
  const array = useFieldArray({ control: ctx.form.control, name });
  const { errors } = useFormState({ control: ctx.form.control, name });
  const own = get(errors, name) as { message?: string; root?: { message?: string } } | undefined;
  const count = array.fields.length;
  // Watch the label fields, so item titles follow what the user types.
  const labelPaths = props.itemLabel ? array.fields.map((_, i) => `${name}.${i}.${props.itemLabel}`) : [];
  const labels = useWatch({ control: ctx.form.control, name: labelPaths, disabled: labelPaths.length === 0 }) as unknown[];

  const items: RepeaterItem[] = array.fields.map((field, index) => ({
    key: field.id,
    index,
    scope: {
      path: `${serverPath}.${index}`,
      simpleItem: props.simple ? `${node.path}.*` : undefined,
      disabled: scope.disabled,
    },
  }));
  const editable = !scope.disabled && !props.readOnly;

  return {
    items,
    props,
    /** The value's path in the form. */
    path: name,
    /** error is the repeater's own error, such as too many items. */
    error: own?.message ?? own?.root?.message,
    canAdd: editable && props.addable && (!props.maxItems || count < props.maxItems),
    canDelete: editable && props.deletable && count > (props.minItems ?? 0),
    canReorder: editable && props.reorderable,
    canClone: editable && props.cloneable && (!props.maxItems || count < props.maxItems),
    add: () => array.append(newItem(node, props.simple, ctx.simple)),
    remove: (index: number) => {
      array.remove(index);
      ctx.renumberItems(serverPath, (i) => (i === index ? undefined : i > index ? i - 1 : i));
    },
    move: (from: number, to: number) => {
      array.move(from, to);
      ctx.renumberItems(serverPath, (i) => {
        if (i === from) return to;
        if (from < to && i > from && i <= to) return i - 1;
        if (from > to && i >= to && i < from) return i + 1;
        return i;
      });
    },
    clone: (index: number) => {
      const copy = structuredClone(ctx.form.getValues(`${name}.${index}`)) as State;
      // A copy of a related record's item is a new record.
      if (props.itemKey && copy && typeof copy === 'object') delete copy[props.itemKey];
      array.insert(index + 1, copy);
      ctx.renumberItems(serverPath, (i) => (i > index ? i + 1 : i));
    },
    /** label titles an item with the value at ItemLabel inside it. */
    label: (index: number): string | undefined => {
      if (!props.itemLabel) return undefined;
      const value = labels?.[index];
      return value === undefined || value === null || value === '' ? undefined : String(value);
    },
  };
}

/** newItem is a new item of the repeater node, from its fields' defaults. */
export function newItem(node: Node, simpleItems: boolean, simple: Set<string>): State {
  const prefix = `${node.path}.*`;
  if (simpleItems) {
    const field = (node.children ?? [])[0];
    return { value: (field?.props as { default?: unknown } | undefined)?.default ?? null };
  }

  let item: State = {};
  const visit = (nodes: Node[] | undefined) => {
    for (const child of nodes ?? []) {
      if (child.path?.startsWith(`${prefix}.`)) {
        const rest = child.path.slice(prefix.length + 1);
        if (!rest.includes('*')) {
          const value = (child.props as { default?: unknown } | undefined)?.default ?? null;
          item = setPath(item, rest, hydrateAt(child.path, value, simple));
          continue;
        }
      }
      visit(child.children);
    }
  };
  visit(node.children);

  return item;
}
