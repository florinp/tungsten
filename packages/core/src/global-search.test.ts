import { describe, expect, it } from 'vitest';
import { matchesShortcut, parseShortcut, shortcutLabel } from './global-search.js';

const press = (key: string, mods: Partial<Record<'metaKey' | 'ctrlKey' | 'shiftKey' | 'altKey', boolean>> = {}) => ({
  key,
  metaKey: false,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  ...mods,
});

describe('global search shortcuts', () => {
  it('reads mod as Cmd on a Mac and Ctrl elsewhere', () => {
    const k = parseShortcut('mod+k');
    expect(matchesShortcut(press('k', { metaKey: true }), k, true)).toBe(true);
    expect(matchesShortcut(press('k', { ctrlKey: true }), k, true)).toBe(false);
    expect(matchesShortcut(press('K', { ctrlKey: true }), k, false)).toBe(true);
    expect(matchesShortcut(press('k'), k, false)).toBe(false);
    expect(matchesShortcut(press('/'), parseShortcut('/'), false)).toBe(true);
  });

  it('labels shortcuts for the keyboard', () => {
    expect(shortcutLabel('mod+k', true)).toBe('⌘K');
    expect(shortcutLabel('mod+shift+f', false)).toBe('Ctrl+Shift+F');
  });
});
