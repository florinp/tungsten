import {
  ActionStackProvider,
  AdminProvider,
  createRegistry,
  HookSlot,
  pageLayout,
  RenderNodes,
  useShared,
  useWirePage,
  type AdminConfig,
  type Node,
} from '@tungsten-admin/core';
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
    const login = page.kind === 'auth.login';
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
            {login && <HookSlot name="auth.login.form.before" />}
            <RenderNodes nodes={page.body} />
            {login && <HookSlot name="auth.login.form.after" />}
          </CardContent>
        </Card>
      </>
    );
  }

  const list = page.kind === 'resource.list';
  const form = page.kind === 'resource.create' || page.kind === 'resource.edit';

  return (
    <>
      <Head title={page.title} />
      <HookSlot name="content.start" />
      <PageHeader title={page.title} subheading={page.subheading} actions={page.actions} />
      <HookSlot name="page.header.widgets.before" />
      {page.header && <RenderNodes nodes={page.header} />}
      {list && <HookSlot name="list.table.before" />}
      {form && <HookSlot name="form.before" />}
      <RenderNodes nodes={page.body} />
      {form && <HookSlot name="form.after" />}
      {list && <HookSlot name="list.table.after" />}
      {page.relations && <Relations relations={page.relations} />}
      {page.footer && <RenderNodes nodes={page.footer} />}
      <HookSlot name="page.footer.widgets.after" />
      <HookSlot name="content.end" />
    </>
  );
}

/**
 * PageHeader is a page's title, subheading and header actions, with the
 * page.header.actions render hooks beside the actions. Custom React pages
 * rendered with tungsten.Render use it too.
 */
export function PageHeader({ title, subheading, actions = [], children }: { title: string; subheading?: string; actions?: Node[]; children?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4">
      {/* A long title wraps beside the actions; they move below it only when the title would have less than 16rem. */}
      <div className="flex min-w-0 flex-1 basis-64 flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight text-balance break-words">{title}</h1>
        {subheading && <p className="text-sm text-muted-foreground">{subheading}</p>}
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <HookSlot name="page.header.actions.before" />
        {actions.map((action) => (
          <ActionButton key={action.id} action={action} variant="outline" size="default" />
        ))}
        {children}
        <HookSlot name="page.header.actions.after" />
      </div>
    </div>
  );
}
