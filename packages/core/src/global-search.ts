import { useEffect, useRef, useState } from 'react';
import { send } from './http.js';
import { useShared } from './page.js';
import type { SearchConfig, SearchResults } from './wire.gen.js';

/** Shortcut is a parsed keyboard shortcut, such as "mod+k". */
export interface Shortcut {
  key: string;
  mod: boolean;
  shift: boolean;
  alt: boolean;
}

/** parseShortcut reads a shortcut such as "mod+k", "ctrl+shift+f" or "/". */
export function parseShortcut(text: string): Shortcut {
  const parts = text.toLowerCase().split('+').map((p) => p.trim());
  // "mod++" names the plus key.
  const key = text.endsWith('++') ? '+' : (parts[parts.length - 1] ?? '');

  return {
    key,
    mod: parts.includes('mod') || parts.includes('ctrl') || parts.includes('cmd') || parts.includes('meta'),
    shift: parts.includes('shift'),
    alt: parts.includes('alt'),
  };
}

/**
 * matchesShortcut reports whether a key press is the shortcut: "mod" is
 * Cmd on a Mac and Ctrl elsewhere.
 */
export function matchesShortcut(event: Pick<KeyboardEvent, 'key' | 'metaKey' | 'ctrlKey' | 'shiftKey' | 'altKey'>, shortcut: Shortcut, mac: boolean): boolean {
  const mod = mac ? event.metaKey : event.ctrlKey;

  return event.key.toLowerCase() === shortcut.key && mod === shortcut.mod && event.shiftKey === shortcut.shift && event.altKey === shortcut.alt;
}

/** shortcutLabel shows a shortcut as the keyboard does, such as "⌘K" or "Ctrl+K". */
export function shortcutLabel(text: string, mac: boolean): string {
  const s = parseShortcut(text);
  const key = s.key.length === 1 ? s.key.toUpperCase() : s.key;
  if (mac) return `${s.mod ? '⌘' : ''}${s.alt ? '⌥' : ''}${s.shift ? '⇧' : ''}${key}`;

  return [s.mod && 'Ctrl', s.alt && 'Alt', s.shift && 'Shift', key].filter(Boolean).join('+');
}

function isMac(): boolean {
  return typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
}

/** typing reports whether the event comes from a field the user types in. */
function typing(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;

  return Boolean(el && (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName)));
}

/**
 * useGlobalSearch drives the shell's global search: it opens with the
 * panel's shortcuts, asks the search endpoint once typing pauses, and
 * drops answers to terms the user has typed past. It returns undefined
 * when the panel has no global search.
 */
export function useGlobalSearch(delay = 250) {
  const config: SearchConfig | null | undefined = useShared().search;
  const [open, setOpen] = useState(false);
  const [term, setTerm] = useState('');
  const [results, setResults] = useState<SearchResults>({ groups: [] });
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  const mac = isMac();
  const keys = config?.keys ?? [];
  const keysText = keys.join(',');
  const controller = useRef<AbortController | null>(null);

  useEffect(() => {
    if (!config) return;
    const shortcuts = keys.map(parseShortcut);
    const onKey = (event: KeyboardEvent) => {
      const shortcut = shortcuts.find((s) => matchesShortcut(event, s, mac));
      // A bare key, such as "/", doesn't open the search while typing.
      if (!shortcut || (!shortcut.mod && typing(event.target))) return;
      event.preventDefault();
      setOpen((o) => !o);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
    // keys is compared by content.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [config?.url, keysText, mac]);

  useEffect(() => {
    if (!config) return;
    const q = term.trim();
    controller.current?.abort();
    if (q === '') {
      setResults({ groups: [] });
      setLoading(false);
      setFailed(false);
      return;
    }
    const abort = new AbortController();
    controller.current = abort;
    setLoading(true);
    const timer = setTimeout(async () => {
      try {
        const res = await send<SearchResults>({ method: 'get', url: `${config.url}?q=${encodeURIComponent(q)}`, signal: abort.signal });
        if (abort.signal.aborted) return;
        setFailed(res.status >= 300 || !res.data);
        setResults(res.status < 300 && res.data ? res.data : { groups: [] });
      } catch {
        if (!abort.signal.aborted) setFailed(true);
      } finally {
        if (!abort.signal.aborted) setLoading(false);
      }
    }, delay);

    return () => {
      clearTimeout(timer);
      abort.abort();
    };
  }, [config, term, delay]);

  if (!config) return undefined;

  return {
    open,
    setOpen: (next: boolean) => {
      setOpen(next);
      if (!next) setTerm('');
    },
    term,
    setTerm,
    results,
    loading,
    failed,
    /** shortcut is the first shortcut as the keyboard shows it, such as "⌘K". */
    shortcut: keys[0] ? shortcutLabel(keys[0], mac) : '',
  };
}

export type GlobalSearchHandle = NonNullable<ReturnType<typeof useGlobalSearch>>;
