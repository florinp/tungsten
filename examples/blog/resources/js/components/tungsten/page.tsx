import { AdminProvider, createRegistry, RenderNodes, useWirePage, type ActionProps, type AdminConfig } from '@tungsten-admin/core';
import { Head, Link } from '@inertiajs/react';
import { useMemo, type ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/tungsten/lib/icons';
import { linkSlot } from '@/components/tungsten/lib/slot';
import { renderers } from '@/components/tungsten/renderers';
import { Shell } from '@/components/tungsten/shell';

/**
 * AdminLayout is the persistent layout of every panel page: Inertia keeps it
 * mounted across admin visits, so the sidebar and toasts survive navigation.
 */
export function AdminLayout({ config, children }: { config: AdminConfig; children: ReactNode }) {
  const registry = useMemo(() => createRegistry(renderers, config), [config]);

  return (
    <AdminProvider registry={registry}>
      <Shell>{children}</Shell>
    </AdminProvider>
  );
}

/** AdminPage renders the current page: its title, header actions and body. */
export function AdminPage() {
  const page = useWirePage();

  return (
    <>
      <Head title={page.title} />
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">{page.title}</h1>
        <div className="flex items-center gap-2">
          {page.actions.map((action) => {
            const props = action.props as ActionProps;
            if (props.kind !== 'url' || !props.url) return null;

            return (
              <Button
                key={action.id}
                {...linkSlot(
                  <Link href={props.url} />,
                  <>
                    <Icon name={props.icon} />
                    {props.label}
                  </>,
                )}
              />
            );
          })}
        </div>
      </div>
      <RenderNodes nodes={page.body} />
    </>
  );
}
