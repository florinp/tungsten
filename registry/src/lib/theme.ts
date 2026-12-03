// Classes for the theme colors Go names (package theme). Tailwind finds
// classes by scanning source, so they are written out in full.

const text: Record<string, string> = {
  primary: 'text-primary',
  success: 'text-emerald-600 dark:text-emerald-400',
  warning: 'text-amber-600 dark:text-amber-400',
  danger: 'text-destructive',
  info: 'text-sky-600 dark:text-sky-400',
  gray: 'text-muted-foreground',
};

const badge: Record<string, string> = {
  primary: 'border-transparent bg-primary text-primary-foreground',
  success: 'border-transparent bg-emerald-500/15 text-emerald-700 dark:text-emerald-300',
  warning: 'border-transparent bg-amber-500/15 text-amber-700 dark:text-amber-300',
  danger: 'border-transparent bg-destructive/15 text-destructive',
  info: 'border-transparent bg-sky-500/15 text-sky-700 dark:text-sky-300',
  gray: 'border-transparent bg-muted text-muted-foreground',
};

/** textColor returns the text classes for a theme color, or "" for none. */
export function textColor(color?: string): string {
  return (color && text[color]) || '';
}

/** badgeColor returns the badge classes for a theme color; gray for none. */
export function badgeColor(color?: string): string {
  return (color && badge[color]) || badge.gray!;
}
