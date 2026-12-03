/** State is a form's state: nested objects and lists. */
export type State = Record<string, unknown>;

/**
 * resolvePath returns the state path a condition's or dependency's path
 * names: path inside the repeater item scope, or without its leading "/"
 * from the root. Go's cond.Resolve does the same.
 */
export function resolvePath(path: string, scope: string): string {
  if (path.startsWith('/')) return path.slice(1);
  if (scope === '') return path;

  return `${scope}.${path}`;
}

/** lookup returns the value at a dotted path, and whether it is there. */
export function lookup(state: unknown, path: string): [unknown, boolean] {
  if (path === '') return [undefined, false];
  let cur: unknown = state;
  for (const part of path.split('.')) {
    if (Array.isArray(cur)) {
      if (!/^\d+$/.test(part)) return [undefined, false];
      const i = Number(part);
      if (i >= cur.length) return [undefined, false];
      cur = cur[i];
    } else if (cur !== null && typeof cur === 'object') {
      if (!Object.hasOwn(cur, part)) return [undefined, false];
      cur = (cur as Record<string, unknown>)[part];
    } else {
      return [undefined, false];
    }
  }

  return [cur, true];
}

/** getPath returns the value at a dotted path, or undefined. */
export function getPath(state: unknown, path: string): unknown {
  return lookup(state, path)[0];
}

/**
 * setPath returns a copy of state with value at a dotted path, creating the
 * objects on the way. A list index past the end is ignored.
 */
export function setPath(state: State, path: string, value: unknown): State {
  const parts = path.split('.');

  const put = (node: unknown, i: number): unknown => {
    const part = parts[i]!;
    const last = i === parts.length - 1;
    if (Array.isArray(node)) {
      const index = Number(part);
      if (!/^\d+$/.test(part) || index > node.length) return node;
      const copy = node.slice();
      copy[index] = last ? value : put(copy[index], i + 1);
      return copy;
    }
    const object = node !== null && typeof node === 'object' ? (node as Record<string, unknown>) : {};
    return { ...object, [part]: last ? value : put(object[part], i + 1) };
  };

  return put(state, 0) as State;
}

/**
 * concretePath fills the "*" segments of a template path, such as
 * "items.*.name", from the repeater item scope, such as "items.2": the
 * scope's segments replace the template's leading ones.
 */
export function concretePath(template: string, scope: string): string {
  if (scope === '' || !template.includes('*')) return template;
  const parts = template.split('.');
  const fill = scope.split('.');
  for (let i = 0; i < fill.length && i < parts.length; i++) {
    if (parts[i] === '*' || parts[i] === fill[i]) parts[i] = fill[i]!;
    else break;
  }

  return parts.join('.');
}

/** templatePath replaces the list indexes of a concrete path with "*". */
export function templatePath(path: string): string {
  return path
    .split('.')
    .map((part) => (/^\d+$/.test(part) ? '*' : part))
    .join('.');
}
