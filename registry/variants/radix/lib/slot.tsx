import { cloneElement, type ReactElement, type ReactNode } from 'react';

// Radix composes a trigger with another element through `asChild`. This
// file is the one place the admin depends on that; the base variant of the
// registry ships a version that uses `render` instead (ADR-003).

/**
 * slot returns the props that make a primitive render as element, with
 * children inside it.
 */
export function slot(element: ReactElement, children?: ReactNode): { asChild: true; children: ReactElement } {
  return { asChild: true, children: children === undefined ? element : cloneElement(element, undefined, children) };
}

/** selectRoot returns the props a Select root needs to label its values. */
export function selectRoot(_items: { value: string; label: string }[]): Record<string, never> {
  return {};
}

/**
 * linkSlot returns the props that make a Button render as a link element,
 * such as Inertia's <Link>, with children inside it.
 */
export function linkSlot(element: ReactElement, children: ReactNode): { asChild: true; children: ReactElement } {
  return slot(element, children);
}

// Controls whose value props differ between Base UI and Radix go through
// these helpers, so field components stay the same in both variants.

/**
 * checkedProps returns a Checkbox or Switch's controlled checked state.
 * Radix has no read-only mode: a read-only control ignores changes.
 */
export function checkedProps(checked: boolean, onChange: (checked: boolean) => void, readOnly = false) {
  return {
    checked,
    'aria-readonly': readOnly || undefined,
    onCheckedChange: (next: boolean | 'indeterminate') => !readOnly && onChange(next === true),
  };
}

/** indeterminateProps returns a Checkbox's controlled state when it can be partly checked. */
export function indeterminateProps(state: 'all' | 'some' | 'none', onChange: (checked: boolean) => void) {
  return {
    checked: state === 'all' ? true : state === 'some' ? ('indeterminate' as const) : false,
    onCheckedChange: (next: boolean | 'indeterminate') => onChange(next === true),
  };
}

/** radioProps returns a RadioGroup's controlled value; see checkedProps for read-only. */
export function radioProps(value: string, onChange: (value: string) => void, readOnly = false) {
  return { value, 'aria-readonly': readOnly || undefined, onValueChange: (next: string) => !readOnly && onChange(next) };
}

/** toggleGroupProps returns a ToggleGroup's controlled value: always a list here. */
export function toggleGroupProps(multiple: boolean, value: string[], onChange: (value: string[]) => void) {
  return multiple
    ? { type: 'multiple' as const, value, onValueChange: onChange }
    : { type: 'single' as const, value: value[0] ?? '', onValueChange: (next: string) => onChange(next ? [next] : []) };
}

/** tabsProps returns a Tabs root's controlled value. */
export function tabsProps(value: string, onChange: (value: string) => void) {
  return { value, onValueChange: onChange };
}

/** keepMounted keeps an inactive tab panel's fields mounted. */
export const keepMounted = { forceMount: true } as const;
