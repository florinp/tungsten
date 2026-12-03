import { ActionStackProvider, AdminProvider, createRegistry, RenderNodes, useWirePage, type AdminConfig } from '@tungsten-admin/core';
import { Head } from '@inertiajs/react';
import { useMemo, type ReactNode } from 'react';
import { ActionButton } from '@/components/tungsten/actions/action-button';
import { ActionModals } from '@/components/tungsten/actions/modals';
import { renderers } from '@/components/tungsten/renderers';
import { Shell } from '@/components/tungsten/shell';

/**
 * AdminLayout is the persistent layout of every panel page: Inertia keeps it
 * mounted across admin visits, so the sidebar, toasts and open action modals
 * survive the partial reloads an action causes.
 */
export function AdminLayout({ config, children }: { config: AdminConfig; children: ReactNode }) {
  const registry = useMemo(() => createRegistry(renderers, config), [config]);

  return (
    <AdminProvider registry={registry}>
      <ActionStackProvider>
        <Shell>{children}</Shell>
        <ActionModals />
      </ActionStackProvider>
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
          {page.actions.map((action) => (
            <ActionButton key={action.id} action={action} variant="outline" size="default" />
          ))}
        </div>
      </div>
      <RenderNodes nodes={page.body} />
    </>
  );
}
