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
