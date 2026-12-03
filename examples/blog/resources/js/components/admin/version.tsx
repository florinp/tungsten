import type { CustomLayoutProps, Node } from '@tungsten-admin/core';

/**
 * Version is a custom layout the blog places in the sidebar footer with a
 * render hook: RenderHook(hook.SidebarFooter, layout.Custom("app.version")).
 */
export function Version({ node }: { node: Node }) {
  const { version } = (node.props as CustomLayoutProps).config as { version: string };

  return <p className="px-2 text-xs text-muted-foreground group-data-[collapsible=icon]:hidden">Tungsten {version}</p>;
}
