/** Errors maps a state path to its message. */
export type Errors = Record<string, string>;

/**
 * normalizeErrors reads the errors prop for one bag. Bags are nested objects
 * keyed by bag name; with AllErrors, messages arrive as lists, and the first
 * one is shown.
 */
export function normalizeErrors(errors: unknown, bag?: string): Errors {
  if (!errors || typeof errors !== 'object') return {};

  let source = errors as Record<string, unknown>;
  if (bag) {
    const nested = source[bag];
    if (!nested || typeof nested !== 'object' || Array.isArray(nested)) return {};
    source = nested as Record<string, unknown>;
  }

  const out: Errors = {};
  for (const [path, value] of Object.entries(source)) {
    if (typeof value === 'string') out[path] = value;
    else if (Array.isArray(value) && typeof value[0] === 'string') out[path] = value[0];
  }

  return out;
}
