import { useLayoutEffect } from 'react';
import { useAppearance } from './appearance.js';
import type { Locale, Theme } from './wire.gen.js';

/**
 * setStyles sets CSS properties on el's inline style and returns a function
 * that puts back what was there before.
 */
function setStyles(el: HTMLElement, vars: Record<string, string>): () => void {
  const previous = Object.keys(vars).map((name) => [name, el.style.getPropertyValue(name), el.style.getPropertyPriority(name)] as const);
  for (const [name, value] of Object.entries(vars)) el.style.setProperty(name, value);

  return () => {
    for (const [name, value, priority] of previous) {
      if (value) el.style.setProperty(name, value, priority);
      else el.style.removeProperty(name);
    }
  };
}

function setAttribute(el: HTMLElement, name: string, value: string): () => void {
  const previous = el.getAttribute(name);
  el.setAttribute(name, value);

  return () => (previous === null ? el.removeAttribute(name) : el.setAttribute(name, previous));
}

export interface PanelThemeProps {
  theme: Theme;
  locale?: Pick<Locale, 'code' | 'dir'>;
}

/**
 * PanelTheme applies a panel's theme to the document (ADR-009): the custom
 * properties of the current mode as inline styles on <html>, the dark class,
 * the font, and the locale's lang and dir. It swaps the set when the mode
 * changes, and puts back what was there when it unmounts or the theme
 * changes, so two panels' themes never mix. It renders nothing.
 */
export function PanelTheme({ theme, locale }: PanelThemeProps) {
  const { resolved } = useAppearance(theme.darkMode);
  const vars = JSON.stringify((resolved === 'dark' ? theme.dark : theme.light) ?? {});
  const font = theme.font ?? '';

  useLayoutEffect(() => {
    const root = document.documentElement;
    const wasDark = root.classList.contains('dark');
    root.classList.toggle('dark', resolved === 'dark');
    const restoreVars = setStyles(root, JSON.parse(vars) as Record<string, string>);
    const restoreFont = font ? setStyles(root, { 'font-family': font }) : () => {};

    return () => {
      restoreFont();
      restoreVars();
      root.classList.toggle('dark', wasDark);
    };
  }, [resolved, vars, font]);

  const code = locale?.code;
  const dir = locale?.dir;
  useLayoutEffect(() => {
    const root = document.documentElement;
    const restore = [code ? setAttribute(root, 'lang', code) : null, dir ? setAttribute(root, 'dir', dir) : null];

    return () => restore.forEach((fn) => fn?.());
  }, [code, dir]);

  return null;
}
