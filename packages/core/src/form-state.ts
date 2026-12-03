import { templatePath, type State } from './paths.js';
import type { Node } from './wire.gen.js';

// The server's form state holds a simple repeater's items as plain values,
// such as ["a", "b"]. React Hook Form's field arrays need objects, so the
// browser holds them as [{ value: "a" }, { value: "b" }]: hydrate wraps
// them when state comes in, and dehydrate unwraps them when it goes out.

/**
 * simpleRepeaters returns the template paths of the simple repeaters in
 * nodes, such as "aliases" or "items.*.tags".
 */
export function simpleRepeaters(nodes: Node[] | undefined): Set<string> {
  const out = new Set<string>();
  const visit = (nodes: Node[] | undefined) => {
    for (const node of nodes ?? []) {
      if (node.type === 'field.repeater' && node.path && (node.props as { simple?: boolean } | undefined)?.simple) {
        out.add(node.path);
      }
      visit(node.children);
    }
  };
  visit(nodes);

  return out;
}

function convert(value: unknown, at: string, simple: Set<string>, wrap: boolean): unknown {
  const child = (key: string) => (at === '' ? key : `${at}.${key}`);
  if (Array.isArray(value)) {
    if (simple.has(at)) {
      return value.map((item) => {
        if (wrap) return { value: item };
        return item !== null && typeof item === 'object' && 'value' in item ? (item as { value: unknown }).value : item;
      });
    }
    return value.map((item) => convert(item, child('*'), simple, wrap));
  }
  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(Object.entries(value).map(([k, v]) => [k, convert(v, child(k), simple, wrap)]));
  }

  return value;
}

/** hydrate turns server state into the form's values. */
export function hydrate(state: State, simple: Set<string>): State {
  return convert(state, '', simple, true) as State;
}

/** dehydrate turns the form's values into server state. */
export function dehydrate(values: State, simple: Set<string>): State {
  return convert(values, '', simple, false) as State;
}

/** hydrateAt converts a server value that belongs at the concrete path. */
export function hydrateAt(path: string, value: unknown, simple: Set<string>): unknown {
  return convert(value, templatePath(path), simple, true);
}

/**
 * formPath maps a server state path to the form's: an item of a simple
 * repeater, such as "aliases.1", is "aliases.1.value" in the form.
 */
export function formPath(path: string, simple: Set<string>): string {
  const template = templatePath(path);
  const cut = template.lastIndexOf('.');
  if (cut > 0 && template.slice(cut) === '.*' && simple.has(template.slice(0, cut))) return `${path}.value`;

  return path;
}

/**
 * belongsTo reports whether the form path belongs to one of the given field
 * template paths: the field itself or a path inside it, such as an item of a
 * repeater. A field that only shares a prefix, such as "price_note" for
 * "price", does not belong.
 */
export function belongsTo(path: string, fields: string[]): boolean {
  const template = templatePath(path).replace(/\.value$/, '');

  return fields.some((field) => template === field || template.startsWith(`${field}.`));
}

/**
 * errorPaths lists the paths of react-hook-form's nested errors, such as
 * "links.1.url", or "aliases.root" for a repeater's own error.
 */
export function errorPaths(errors: unknown, prefix = ''): string[] {
  if (!errors || typeof errors !== 'object') return [];
  const error = errors as { message?: unknown; type?: unknown };
  if (typeof error.message === 'string' && typeof error.type === 'string') return [prefix];

  return Object.entries(errors).flatMap(([key, value]) => (key === 'ref' ? [] : errorPaths(value, prefix ? `${prefix}.${key}` : key)));
}
