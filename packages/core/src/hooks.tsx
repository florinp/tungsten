import type { ReactNode } from 'react';
import { RenderNodes } from './context.js';
import { useAdminPage } from './page.js';
import type { Node } from './wire.gen.js';

/**
 * HookName is a render hook slot, such as "sidebar.footer" (Go's
 * hook.Name). The server sends each slot's nodes in tungsten.hooks.
 */
export type HookName =
  | 'body.start'
  | 'body.end'
  | 'sidebar.start'
  | 'sidebar.nav.start'
  | 'sidebar.nav.end'
  | 'sidebar.footer'
  | 'topbar.start'
  | 'topbar.end'
  | 'user-menu.before'
  | 'user-menu.after'
  | 'content.start'
  | 'content.end'
  | 'page.header.actions.before'
  | 'page.header.actions.after'
  | 'page.header.widgets.before'
  | 'page.footer.widgets.after'
  | 'list.table.before'
  | 'list.table.after'
  | 'table.toolbar.start'
  | 'table.toolbar.end'
  | 'form.before'
  | 'form.after'
  | 'modal.schema.before'
  | 'modal.schema.after'
  | 'auth.login.form.before'
  | 'auth.login.form.after'
  | 'footer';

/** hookNodes returns the nodes the server placed in the slot name. */
export function hookNodes(hooks: Record<string, Node[]> | undefined, name: HookName): Node[] {
  return hooks?.[name] ?? [];
}

/** useHook returns the nodes in the slot name for the current page. */
export function useHook(name: HookName): Node[] {
  return hookNodes(useAdminPage().props.tungsten?.hooks, name);
}

/**
 * HookSlot renders the render hook slot name: the nodes Go placed there
 * with RenderHook. An empty slot renders nothing, not even its wrapper, so
 * shells can place slots anywhere. `wrap` puts the nodes in an element,
 * such as a list item in a menu.
 */
export function HookSlot({ name, wrap }: { name: HookName; wrap?: (children: ReactNode) => ReactNode }) {
  const nodes = useHook(name);
  if (nodes.length === 0) return null;
  const children = <RenderNodes nodes={nodes} />;

  return <>{wrap ? wrap(children) : children}</>;
}
