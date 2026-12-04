import { usePage } from '@inertiajs/react';
import { useMemo } from 'react';
import type { Locale, Shared } from './wire.gen.js';

/** Args are the values a message's placeholders take, by name. */
export type Args = Record<string, string | number | null | undefined>;

/**
 * Translate looks up a framework string by key, as the Go lang package
 * does (ADR-012). A key with no message comes back as the key.
 */
export interface Translate {
  (key: string, args?: Args): string;
  /**
   * choice picks the form of a "|"-separated message for count: "{1} One
   * post|[2,*] :count posts", or "One post|:count posts" by the locale's
   * plural rules. :count is filled with count.
   */
  choice(key: string, count: number, args?: Args): string;
}

/**
 * fill replaces each :name in text with its arg. :Name gives the arg with
 * its first letter in upper case and :NAME gives it all in upper case, as
 * Laravel's translator does. Longer names are replaced first, so :count is
 * not read as :co.
 */
export function fill(text: string, args?: Args): string {
  if (!args || !text.includes(':')) return text;
  const names = Object.keys(args).sort((a, b) => b.length - a.length || (a < b ? -1 : a > b ? 1 : 0));
  if (names.length === 0) return text;

  const values = new Map<string, string>();
  const tokens: string[] = [];
  for (const name of names) {
    const value = args[name] == null ? '' : String(args[name]);
    for (const [token, replacement] of [
      [`:${name.toUpperCase()}`, value.toUpperCase()],
      [`:${upperFirst(name)}`, upperFirst(value)],
      [`:${name}`, value],
    ] as const) {
      if (values.has(token)) continue;
      values.set(token, replacement);
      tokens.push(token);
    }
  }
  // Alternatives are tried in order at each position, like Go's
  // strings.Replacer: upper case first, then longer names first.
  const pattern = new RegExp(tokens.map(escape).join('|'), 'g');

  return text.replace(pattern, (token) => values.get(token) ?? token);
}

/** choose picks the form of a "|"-separated message for count n. */
export function choose(text: string, n: number, locale = 'en'): string {
  const forms = text.split('|');
  if (forms.length === 1) return text;
  const plain: string[] = [];
  for (const raw of forms) {
    const form = raw.trim();
    const body = matchesCount(form, n);
    if (body !== null) return body;
    if (!form.startsWith('{') && !form.startsWith('[')) plain.push(form);
  }
  if (plain.length === 0) return forms[forms.length - 1]!.trim();
  if (plain.length === 1 || pluralRules(locale).select(n) === 'one') return plain[0]!;

  return plain[1]!;
}

/** matchesCount returns form without a leading "{n}", "[a,b]" or "[a,*]" matching n, or null. */
function matchesCount(form: string, n: number): string | null {
  if (form.startsWith('{')) {
    const end = form.indexOf('}');
    if (end < 0) return null;
    const match = form
      .slice(1, end)
      .split(',')
      .some((v) => v.trim() !== '' && Number(v.trim()) === n);

    return match ? form.slice(end + 1).trim() : null;
  }
  if (form.startsWith('[')) {
    const end = form.indexOf(']');
    if (end < 0) return null;
    const [low, high] = form.slice(1, end).split(',').map((v) => v.trim());
    if (low === undefined || high === undefined) return null;
    if (low !== '*' && (low === '' || Number.isNaN(Number(low)) || n < Number(low))) return null;
    if (high !== '*' && (high === '' || Number.isNaN(Number(high)) || n > Number(high))) return null;

    return form.slice(end + 1).trim();
  }

  return null;
}

/** createTranslator returns a Translate over messages, for locale's plural rules. */
export function createTranslator(messages: Record<string, string> | undefined, locale = 'en'): Translate {
  const lookup = messages ?? {};
  const t = ((key: string, args?: Args) => fill(lookup[key] ?? key, args)) as Translate;
  t.choice = (key, count, args) => fill(choose(lookup[key] ?? key, count, locale), { count, ...args });

  return t;
}

function sharedProps(): Partial<Shared> | undefined {
  // Read loosely: pages outside a panel, and tests, may lack the prop.
  return (usePage().props as { tungsten?: Partial<Shared> }).tungsten;
}

/**
 * useT returns the translator for the page's locale, over the framework
 * strings the server shares as tungsten.messages.
 */
export function useT(): Translate {
  const shared = sharedProps();
  const messages = shared?.messages;
  const code = shared?.locale?.code ?? 'en';

  return useMemo(() => createTranslator(messages, code), [messages, code]);
}

const fallbackLocale: Locale = { code: 'en', dir: 'ltr', available: [] };

/** useLocale returns the page's locale and the locales the user may switch to. */
export function useLocale(): Locale {
  return sharedProps()?.locale ?? fallbackLocale;
}

const rules = new Map<string, Intl.PluralRules>();

function pluralRules(locale: string): Intl.PluralRules {
  let found = rules.get(locale);
  if (!found) {
    try {
      found = new Intl.PluralRules(locale);
    } catch {
      found = new Intl.PluralRules('en');
    }
    rules.set(locale, found);
  }

  return found;
}

function upperFirst(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

function escape(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/**
 * formatDateTime formats an ISO 8601 time as a medium date and short time
 * in locale, such as "4 Dec 2026, 14:05". Text that isn't a time comes back
 * as it is; an unknown locale falls back to the browser's.
 */
export function formatDateTime(iso: string, locale: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  try {
    return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(date);
  } catch {
    return date.toLocaleString();
  }
}
