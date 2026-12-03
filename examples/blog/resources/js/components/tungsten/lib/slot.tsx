import type { ReactElement, ReactNode } from 'react';

// Base UI composes a trigger with another element through `render`. This
// file is the one place the admin depends on that; the radix variant of the
// registry ships a version that uses `asChild` instead (ADR-003).

/**
 * slot returns the props that make a primitive render as element, with
 * children inside it.
 */
export function slot(element: ReactElement, children?: ReactNode): { render: ReactElement; children?: ReactNode } {
  return children === undefined ? { render: element } : { render: element, children };
}

/** selectRoot returns the props a Select root needs to label its values. */
export function selectRoot(items: { value: string; label: string }[]): { items: { value: string; label: string }[] } {
  return { items };
}

/**
 * linkSlot returns the props that make a Button render as a link element,
 * such as Inertia's <Link>, with children inside it.
 */
export function linkSlot(element: ReactElement, children: ReactNode): { render: ReactElement; children: ReactNode; nativeButton: false } {
  return { render: element, children, nativeButton: false };
}

// Controls whose value props differ between Base UI and Radix go through
// these helpers, so field components stay the same in both variants.

/** checkedProps returns a Checkbox or Switch's controlled checked state. */
export function checkedProps(checked: boolean, onChange: (checked: boolean) => void, readOnly = false) {
  return { checked, readOnly, onCheckedChange: (next: boolean) => onChange(next) };
}

/** indeterminateProps returns a Checkbox's controlled state when it can be partly checked. */
export function indeterminateProps(state: 'all' | 'some' | 'none', onChange: (checked: boolean) => void) {
  return { checked: state === 'all', indeterminate: state === 'some', onCheckedChange: (next: boolean) => onChange(next) };
}

/** radioProps returns a RadioGroup's controlled value. */
export function radioProps(value: string, onChange: (value: string) => void, readOnly = false) {
  return { value, readOnly, onValueChange: (next: unknown) => onChange(next == null ? '' : String(next)) };
}

/** toggleGroupProps returns a ToggleGroup's controlled value: always a list here. */
export function toggleGroupProps(multiple: boolean, value: string[], onChange: (value: string[]) => void) {
  return { multiple, value, onValueChange: (next: unknown[]) => onChange(next.map(String)) };
}

/** tabsProps returns a Tabs root's controlled value. */
export function tabsProps(value: string, onChange: (value: string) => void) {
  return { value, onValueChange: (next: unknown) => onChange(String(next)) };
}

/** keepMounted keeps an inactive tab panel's fields mounted. */
export const keepMounted = { keepMounted: true } as const;
