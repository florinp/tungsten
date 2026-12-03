import { useCallback, useSyncExternalStore } from 'react';
import type { DarkMode } from './wire.gen.js';

/** Appearance is the user's choice: light, dark, or whatever the system prefers. */
export type Appearance = 'light' | 'dark' | 'system';

/**
 * APPEARANCE_KEY is the localStorage key of the user's choice. The inline
 * head script the server writes reads the same key, so the first paint and
 * React agree (ADR-009).
 */
export const APPEARANCE_KEY = 'tungsten.appearance';

const DARK_QUERY = '(prefers-color-scheme: dark)';

function isAppearance(value: unknown): value is Appearance {
  return value === 'light' || value === 'dark' || value === 'system';
}

/** canSwitchAppearance reports whether a panel lets the user pick light or dark. */
export function canSwitchAppearance(darkMode: DarkMode | undefined): boolean {
  return isAppearance(darkMode);
}

/**
 * appearanceFor returns the appearance in effect for a panel's dark-mode
 * policy and the stored choice. "off" is always light. Otherwise a valid
 * stored choice wins, and the policy is the default.
 */
export function appearanceFor(darkMode: DarkMode | undefined, stored: string | null | undefined): Appearance {
  if (!isAppearance(darkMode)) return 'light';
  if (isAppearance(stored)) return stored;

  return darkMode;
}

/** resolveAppearance turns an appearance into the mode to paint. */
export function resolveAppearance(appearance: Appearance, prefersDark: boolean): 'light' | 'dark' {
  if (appearance === 'system') return prefersDark ? 'dark' : 'light';

  return appearance;
}

// The stored choice and the system preference live outside React; every
// component reading them subscribes to this one store.
const listeners = new Set<() => void>();

function readStored(): string | null {
  try {
    return window.localStorage.getItem(APPEARANCE_KEY);
  } catch {
    return null;
  }
}

function media(): MediaQueryList | undefined {
  return typeof window !== 'undefined' && typeof window.matchMedia === 'function' ? window.matchMedia(DARK_QUERY) : undefined;
}

function snapshot(): string {
  if (typeof window === 'undefined') return '|0';

  return `${readStored() ?? ''}|${media()?.matches ? 1 : 0}`;
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  const query = media();
  query?.addEventListener?.('change', listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key === null || event.key === APPEARANCE_KEY) listener();
  };
  window.addEventListener('storage', onStorage);

  return () => {
    listeners.delete(listener);
    query?.removeEventListener?.('change', listener);
    window.removeEventListener('storage', onStorage);
  };
}

/** storeAppearance saves the user's choice and tells every reader. */
export function storeAppearance(appearance: Appearance) {
  try {
    window.localStorage.setItem(APPEARANCE_KEY, appearance);
  } catch {
    // Private mode may refuse storage; the choice then lasts this page only.
  }
  listeners.forEach((listener) => listener());
}

export interface AppearanceState {
  /** appearance is the choice in effect: stored, or the panel's default. */
  appearance: Appearance;
  /** resolved is the mode painted, with "system" resolved. */
  resolved: 'light' | 'dark';
  /** switchable is false when the panel turns dark mode off. */
  switchable: boolean;
  setAppearance(appearance: Appearance): void;
}

/**
 * useAppearance returns the appearance for a panel's dark-mode policy. It
 * follows the stored choice, other tabs, and the system preference.
 */
export function useAppearance(darkMode: DarkMode | undefined): AppearanceState {
  const state = useSyncExternalStore(subscribe, snapshot, () => '|0');
  const [stored, dark] = state.split('|');
  const appearance = appearanceFor(darkMode, stored || null);
  const setAppearance = useCallback((next: Appearance) => storeAppearance(next), []);

  return {
    appearance,
    resolved: resolveAppearance(appearance, dark === '1'),
    switchable: canSwitchAppearance(darkMode),
    setAppearance,
  };
}
