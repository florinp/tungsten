// Classes for the theme colors Go names (package theme). success, warning
// and info are tokens the @tungsten/theme item adds to app.css (ADR-009).
// Tailwind finds classes by scanning source, so they are written out in full.

const text: Record<string, string> = {
  primary: 'text-primary',
  success: 'text-success',
  warning: 'text-warning',
  danger: 'text-destructive',
  info: 'text-info',
  gray: 'text-muted-foreground',
};

const badge: Record<string, string> = {
  primary: 'border-transparent bg-primary text-primary-foreground',
  success: 'border-transparent bg-success/15 text-success',
  warning: 'border-transparent bg-warning/15 text-warning',
  danger: 'border-transparent bg-destructive/15 text-destructive',
  info: 'border-transparent bg-info/15 text-info',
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
