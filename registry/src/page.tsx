import { ActionStackProvider, AdminProvider, createRegistry, pageLayout, RenderNodes, useShared, useWirePage, type AdminConfig } from '@tungsten-admin/core';
import { Head } from '@inertiajs/react';
import { useMemo, type ReactNode } from 'react';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { ActionButton } from '@/components/tungsten/actions/action-button';
import { ActionModals } from '@/components/tungsten/actions/modals';
import { Relations } from '@/components/tungsten/relations';
import { renderers } from '@/components/tungsten/renderers';
import { Brand, Shell } from '@/components/tungsten/shell';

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

/**
 * AdminPage renders the current page: its title, header actions and body.
 * A sign-in page is a card with the brand; an error page is its body alone.
 */
export function AdminPage() {
  const page = useWirePage();
  const shared = useShared();

  if (page.kind === 'error') {
    return (
      <>
        <Head title={page.title} />
        <RenderNodes nodes={page.body} />
      </>
    );
  }

  if (pageLayout(page, shared) === 'simple') {
    return (
      <>
        <Head title={page.title} />
        <Card>
          <CardHeader className="flex flex-col items-center gap-2 text-center">
            <Brand className="mb-2 text-lg" />
            <h1 className="text-xl font-semibold tracking-tight">{page.title}</h1>
            {page.subheading && <p className="text-sm text-muted-foreground">{page.subheading}</p>}
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <RenderNodes nodes={page.body} />
          </CardContent>
        </Card>
      </>
    );
  }

  return (
    <>
      <Head title={page.title} />
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold tracking-tight">{page.title}</h1>
          {page.subheading && <p className="text-sm text-muted-foreground">{page.subheading}</p>}
        </div>
        <div className="flex items-center gap-2">
          {page.actions.map((action) => (
            <ActionButton key={action.id} action={action} variant="outline" size="default" />
          ))}
        </div>
      </div>
      {page.header && <RenderNodes nodes={page.header} />}
      <RenderNodes nodes={page.body} />
      {page.relations && <Relations relations={page.relations} />}
      {page.footer && <RenderNodes nodes={page.footer} />}
    </>
  );
}
