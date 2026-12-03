import { createContext, useContext, type ReactNode } from 'react';

/** Scope is where a component sits in a schema form. */
export interface Scope {
  /** The concrete path of the repeater item, such as "items.2", or "". */
  path: string;
  /**
   * The template path of a simple repeater's item field, such as
   * "aliases.*", when the scope is such an item: the field's value is held
   * at "<item>.value" in the form.
   */
  simpleItem?: string;
  /** Whether a layout around the component is disabled. */
  disabled: boolean;
}

const ScopeContext = createContext<Scope>({ path: '', disabled: false });

/** useScope returns the scope of the component being rendered. */
export function useScope(): Scope {
  return useContext(ScopeContext);
}

/** ScopeProvider sets the scope of its children. */
export function ScopeProvider({ scope, children }: { scope: Scope; children: ReactNode }) {
  return <ScopeContext.Provider value={scope}>{children}</ScopeContext.Provider>;
}
