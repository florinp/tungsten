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
