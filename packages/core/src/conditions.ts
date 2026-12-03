import { lookup, resolvePath, type State } from './paths.js';
import type { Condition, Env } from './wire.gen.js';

// evaluate mirrors Go's cond.Eval: both sides run the shared fixtures in
// cond/testdata/conditions.json, so a condition holds in the browser exactly
// when it holds on the server (ADR-002).

/** evaluate reports whether c holds for state. An unknown operator is false. */
export function evaluate(c: Condition, state: State, env: Partial<Env> = {}): boolean {
  const scope = env.scope ?? '';
  const [found, ok] = lookup(state, resolvePath(c.path ?? '', scope));
  const value = ok ? found : null;

  switch (c.op) {
    case 'eq':
      return equal(value, c.arg);
    case 'ne':
      return !equal(value, c.arg);
    case 'in':
      return within(value, c.arg);
    case 'nin':
      return !within(value, c.arg);
    case 'gt':
      return (compare(value, c.arg) ?? Number.NaN) > 0;
    case 'gte':
      return (compare(value, c.arg) ?? Number.NaN) >= 0;
    case 'lt':
      return (compare(value, c.arg) ?? Number.NaN) < 0;
    case 'lte':
      return (compare(value, c.arg) ?? Number.NaN) <= 0;
    case 'filled':
      return !blank(value);
    case 'blank':
      return blank(value);
    case 'truthy':
      return truthy(value);
    case 'falsy':
      return !truthy(value);
    case 'matches':
      return matches(value, c.arg);
    case 'and':
      return (c.args ?? []).every((arg) => evaluate(arg, state, env));
    case 'or':
      return (c.args ?? []).some((arg) => evaluate(arg, state, env));
    case 'not':
      return c.args?.length === 1 && !evaluate(c.args[0]!, state, env);
    case 'operation':
      return within(env.operation ?? '', c.arg);
  }

  return false;
}

/**
 * conditionPaths returns the state paths c reads, resolved in scope, so a
 * component can watch only those.
 */
export function conditionPaths(c: Condition | undefined, scope = ''): string[] {
  const out = new Set<string>();
  const visit = (c: Condition) => {
    if (c.path) out.add(resolvePath(c.path, scope));
    c.args?.forEach(visit);
  };
  if (c) visit(c);

  return [...out];
}

const numericText = /^\s*-?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?\s*$/;

function number(v: unknown): number | undefined {
  if (typeof v === 'number') return v;
  if (typeof v === 'string' && numericText.test(v)) return Number.parseFloat(v.trim());

  return undefined;
}

const isNil = (v: unknown) => v === null || v === undefined;

function equal(value: unknown, arg: unknown): boolean {
  if (isNil(value) || isNil(arg)) return isNil(value) && isNil(arg);
  if (Array.isArray(value) || Array.isArray(arg)) return false;
  if (typeof value === 'number' || typeof arg === 'number') {
    const a = number(value);
    const b = number(arg);
    return a !== undefined && b !== undefined && a === b;
  }
  if (typeof value === 'string' || typeof value === 'boolean') return value === arg;

  return JSON.stringify(value) === JSON.stringify(arg);
}

function within(value: unknown, arg: unknown): boolean {
  if (!Array.isArray(arg)) return false;
  const has = (v: unknown) => arg.some((option) => equal(v, option));
  if (Array.isArray(value)) return value.some(has);

  return !isNil(value) && has(value);
}

function compare(value: unknown, arg: unknown): number | undefined {
  const a = number(value);
  const b = number(arg);
  if (a !== undefined && b !== undefined) return a < b ? -1 : a > b ? 1 : 0;
  if (typeof value === 'string' && typeof arg === 'string' && !numericText.test(value) && !numericText.test(arg)) {
    return value < arg ? -1 : value > arg ? 1 : 0;
  }

  return undefined;
}

function blank(v: unknown): boolean {
  if (isNil(v)) return true;
  if (typeof v === 'string') return v.trim() === '';
  if (Array.isArray(v)) return v.length === 0;
  if (typeof v === 'object') return Object.keys(v as object).length === 0;

  return false;
}

function truthy(v: unknown): boolean {
  if (isNil(v)) return false;
  if (typeof v === 'boolean') return v;
  if (typeof v === 'string') return v !== '' && v !== '0' && v !== 'false';
  if (typeof v === 'number') return v !== 0 && !Number.isNaN(v);

  return !blank(v);
}

function matches(value: unknown, arg: unknown): boolean {
  if (typeof arg !== 'string' || isNil(value) || Array.isArray(value)) return false;
  let re: RegExp;
  try {
    re = new RegExp(arg, 'u');
  } catch {
    return false;
  }

  return re.test(typeof value === 'string' ? value : String(value));
}
