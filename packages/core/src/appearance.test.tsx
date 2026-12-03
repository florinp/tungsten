// @vitest-environment jsdom
import { act, cleanup, render } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { APPEARANCE_KEY, appearanceFor, canSwitchAppearance, resolveAppearance, storeAppearance } from './appearance.js';
import { PanelTheme } from './panel-theme.js';
import type { Theme } from './wire.gen.js';

describe('appearanceFor', () => {
  it('is always light when dark mode is off', () => {
    expect(appearanceFor('off', 'dark')).toBe('light');
    expect(appearanceFor('off', null)).toBe('light');
    expect(canSwitchAppearance('off')).toBe(false);
  });

  it('defaults to the panel policy', () => {
    expect(appearanceFor('light', null)).toBe('light');
    expect(appearanceFor('dark', null)).toBe('dark');
    expect(appearanceFor('system', null)).toBe('system');
  });

  it('prefers a valid stored choice', () => {
    expect(appearanceFor('light', 'dark')).toBe('dark');
    expect(appearanceFor('dark', 'system')).toBe('system');
    expect(appearanceFor('system', 'light')).toBe('light');
    expect(appearanceFor('dark', 'purple')).toBe('dark');
    expect(canSwitchAppearance('light')).toBe(true);
    expect(canSwitchAppearance('system')).toBe(true);
  });

  it('resolves system from the preference', () => {
    expect(resolveAppearance('system', true)).toBe('dark');
    expect(resolveAppearance('system', false)).toBe('light');
    expect(resolveAppearance('light', true)).toBe('light');
    expect(resolveAppearance('dark', false)).toBe('dark');
  });
});

// jsdom has no matchMedia; this one lets a test flip the system preference.
let prefersDark = false;
const mediaListeners = new Set<() => void>();
function setSystemDark(dark: boolean) {
  prefersDark = dark;
  mediaListeners.forEach((listener) => listener());
}

beforeEach(() => {
  prefersDark = false;
  window.localStorage.clear();
  window.matchMedia = vi.fn(() => ({
    get matches() {
      return prefersDark;
    },
    addEventListener: (_: string, listener: () => void) => mediaListeners.add(listener),
    removeEventListener: (_: string, listener: () => void) => mediaListeners.delete(listener),
  })) as unknown as typeof window.matchMedia;
});

afterEach(() => {
  cleanup();
  mediaListeners.clear();
});

const theme = (overrides: Partial<Theme> = {}): Theme => ({
  light: { '--primary': 'oklch(0.5 0.2 300)', '--radius': '0.5rem' },
  dark: { '--primary': 'oklch(0.7 0.2 300)' },
  darkMode: 'system',
  ...overrides,
});

describe('PanelTheme', () => {
  const root = document.documentElement;

  it('applies the light set and restores the previous values on unmount', () => {
    root.style.setProperty('--primary', 'red');
    const view = render(<PanelTheme theme={theme()} locale={{ code: 'ar', dir: 'rtl' }} />);
    expect(root.style.getPropertyValue('--primary')).toBe('oklch(0.5 0.2 300)');
    expect(root.style.getPropertyValue('--radius')).toBe('0.5rem');
    expect(root.classList.contains('dark')).toBe(false);
    expect(root.lang).toBe('ar');
    expect(root.dir).toBe('rtl');

    view.unmount();
    expect(root.style.getPropertyValue('--primary')).toBe('red');
    expect(root.style.getPropertyValue('--radius')).toBe('');
    expect(root.getAttribute('dir')).toBeNull();
    root.style.removeProperty('--primary');
  });

  it('switches to the dark set when the mode changes', () => {
    render(<PanelTheme theme={theme()} />);
    act(() => setSystemDark(true));
    expect(root.classList.contains('dark')).toBe(true);
    expect(root.style.getPropertyValue('--primary')).toBe('oklch(0.7 0.2 300)');
    // The light-only variable is gone in dark mode.
    expect(root.style.getPropertyValue('--radius')).toBe('');

    act(() => storeAppearance('light'));
    expect(window.localStorage.getItem(APPEARANCE_KEY)).toBe('light');
    expect(root.classList.contains('dark')).toBe(false);
    expect(root.style.getPropertyValue('--primary')).toBe('oklch(0.5 0.2 300)');
  });

  it('stays light when dark mode is off', () => {
    window.localStorage.setItem(APPEARANCE_KEY, 'dark');
    prefersDark = true;
    render(<PanelTheme theme={theme({ darkMode: 'off' })} />);
    expect(root.classList.contains('dark')).toBe(false);
  });

  it('replaces one panel theme with another without leaking', () => {
    const view = render(<PanelTheme theme={theme({ font: 'Inter, sans-serif' })} />);
    expect(root.style.fontFamily).toBe('Inter, sans-serif');
    view.rerender(<PanelTheme theme={theme({ light: { '--accent': 'blue' } })} />);
    expect(root.style.getPropertyValue('--primary')).toBe('');
    expect(root.style.getPropertyValue('--accent')).toBe('blue');
    expect(root.style.fontFamily).toBe('');
    view.unmount();
    expect(root.style.getPropertyValue('--accent')).toBe('');
  });
});
