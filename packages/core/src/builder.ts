import { get, useFieldArray, useFormState, useWatch } from 'react-hook-form';
import { formPath } from './form-state.js';
import { concretePath, type State } from './paths.js';
import { newItem } from './repeater.js';
import { useSchemaFormState } from './schema-form.js';
import { useScope, type Scope } from './scope.js';
import type { BuilderBlockProps, BuilderProps, Node } from './wire.gen.js';

/** BuilderItem is one block of a builder, to render with its scope. */
export interface BuilderItem {
  /** key is a stable React key for the item. */
  key: string;
  index: number;
  /** type is the item's block name. */
  type: string;
  /** block is the "builder.block" node of the item's type; unset for a type the builder doesn't offer. */
  block?: Node & { props: BuilderBlockProps };
  /** scope is the ScopeProvider value of the block's fields: the item's data. */
  scope: Scope;
}

type BlockNode = Node & { props: BuilderBlockProps };

/** blocksOf returns the "builder.block" children of a builder node. */
export function blocksOf(node: Node): BlockNode[] {
  return (node.children ?? []).filter((child): child is BlockNode => child.type === 'builder.block');
}

/**
 * newBlockItem is a new item of the block in the builder node: its type,
 * and data from the block's fields' defaults.
 */
export function newBlockItem(builder: Node, block: Node, simple: Set<string>): State {
  const item = newItem({ ...block, path: builder.path }, false, simple);
  const name = (block.props as BuilderBlockProps).name;

  return { type: name, data: (item.data as State | undefined) ?? {} };
}

/**
 * useBuilder manages a builder's blocks in the form: add, remove, move and
 * clone happen in the browser, without a request, as a repeater's items do
 * (ADR-002). Render each item's block node inside its scope; the block's
 * fields' paths, such as "content.*.data.title", resolve in it.
 */
export function useBuilder(node: Node) {
  const ctx = useSchemaFormState();
  if (!ctx) throw new Error('Tungsten: render builders inside a schema form.');
  const scope = useScope();
  const props = node.props as BuilderProps;
  const serverPath = concretePath(node.path ?? '', scope.path);
  const name = formPath(serverPath, ctx.simple);
  const array = useFieldArray({ control: ctx.form.control, name });
  const { errors } = useFormState({ control: ctx.form.control, name });
  const own = get(errors, name) as { message?: string; root?: { message?: string } } | undefined;
  const blocks = blocksOf(node);
  const byName = new Map(blocks.map((b) => [b.props.name, b]));
  const types = array.fields.map((field) => String((field as { type?: unknown }).type ?? ''));
  // Watch the label fields, so block titles follow what the user types.
  const labelPaths = types.map((type, i) => {
    const label = byName.get(type)?.props.itemLabel;
    return label ? `${name}.${i}.data.${label}` : `${name}.${i}.type`;
  });
  const labels = useWatch({ control: ctx.form.control, name: labelPaths, disabled: labelPaths.length === 0 }) as unknown[];
  const count = array.fields.length;
  const editable = !scope.disabled && !props.readOnly;
  const room = !props.maxItems || count < props.maxItems;
  const ofType = (type: string) => types.filter((t) => t === type).length;
  const blockRoom = (block: BlockNode) => !block.props.maxItems || ofType(block.props.name) < block.props.maxItems;

  const items: BuilderItem[] = array.fields.map((field, index) => ({
    key: field.id,
    index,
    type: types[index]!,
    block: byName.get(types[index]!),
    scope: { path: `${serverPath}.${index}.data`, disabled: scope.disabled },
  }));
  const renumber = (to: (i: number) => number | undefined) => ctx.renumberItems(serverPath, to);

  return {
    items,
    props,
    blocks,
    /** The value's path in the form. */
    path: name,
    /** error is the builder's own error, such as too many blocks. */
    error: own?.message ?? own?.root?.message,
    canAdd: editable && props.addable && room,
    /** addable lists the blocks the user may add now: those with room left. */
    addable: editable && props.addable && room ? blocks.filter(blockRoom) : [],
    canDelete: editable && props.deletable && count > (props.minItems ?? 0),
    canReorder: editable && props.reorderable,
    canClone: (index: number) => {
      const block = byName.get(types[index] ?? '');
      return editable && props.cloneable && room && block !== undefined && blockRoom(block);
    },
    add: (block: string) => {
      const b = byName.get(block);
      if (b) array.append(newBlockItem(node, b, ctx.simple));
    },
    remove: (index: number) => {
      array.remove(index);
      renumber((i) => (i === index ? undefined : i > index ? i - 1 : i));
    },
    move: (from: number, to: number) => {
      array.move(from, to);
      renumber((i) => {
        if (i === from) return to;
        if (from < to && i > from && i <= to) return i - 1;
        if (from > to && i >= to && i < from) return i + 1;
        return i;
      });
    },
    clone: (index: number) => {
      array.insert(index + 1, structuredClone(ctx.form.getValues(`${name}.${index}`)) as State);
      renumber((i) => (i > index ? i + 1 : i));
    },
    /**
     * label titles a block: its block's label, then the value at the
     * block's ItemLabel when it has one.
     */
    label: (index: number): string => {
      const block = byName.get(types[index] ?? '');
      if (!block) return types[index] ?? '';
      const value = block.props.itemLabel ? labels?.[index] : undefined;
      return value === undefined || value === null || value === '' ? block.props.label : `${block.props.label}: ${String(value)}`;
    },
  };
}
