import { checkProtocol, useNotifications, useShared, useWirePage, type Notification } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { Fragment, type ReactNode } from 'react';
import { toast } from 'sonner';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Separator } from '@/components/ui/separator';
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarRail,
  SidebarTrigger,
} from '@/components/ui/sidebar';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { Icon } from '@/components/tungsten/lib/icons';
import { slot } from '@/components/tungsten/lib/slot';

/** Shell is the panel's frame: sidebar navigation, header with breadcrumbs, and toasts. */
export function Shell({ children }: { children: ReactNode }) {
  const shared = useShared();
  const page = useWirePage();
  const protocol = checkProtocol(shared);
  useNotifications(showToast);

  return (
    <TooltipProvider>
      <SidebarProvider>
        <Sidebar collapsible="icon">
          <SidebarHeader>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton size="lg" {...slot(<Link href={shared.panel.path} />, <span className="truncate font-semibold">{shared.panel.brand}</span>)} />
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarHeader>
          <SidebarContent>
            {shared.navigation.map((group, index) => (
              <SidebarGroup key={group.label || index}>
                {group.label && <SidebarGroupLabel>{group.label}</SidebarGroupLabel>}
                <SidebarGroupContent>
                  <SidebarMenu>
                    {group.items.map((item) => (
                      <SidebarMenuItem key={item.url}>
                        <SidebarMenuButton
                          isActive={item.active}
                          tooltip={item.label}
                          {...slot(
                            <Link href={item.url} />,
                            <>
                              <Icon name={item.icon} />
                              <span>{item.label}</span>
                            </>,
                          )}
                        />
                      </SidebarMenuItem>
                    ))}
                  </SidebarMenu>
                </SidebarGroupContent>
              </SidebarGroup>
            ))}
          </SidebarContent>
          <SidebarRail />
        </Sidebar>
        <SidebarInset>
          <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4">
            <SidebarTrigger className="-ml-1" />
            <Separator orientation="vertical" className="mr-2 data-[orientation=vertical]:h-4" />
            <Breadcrumb>
              <BreadcrumbList>
                {page.breadcrumbs.map((crumb, index) => (
                  <Fragment key={index}>
                    {index > 0 && <BreadcrumbSeparator />}
                    <BreadcrumbItem>
                      {crumb.url ? <BreadcrumbLink {...slot(<Link href={crumb.url} />, crumb.label)} /> : <BreadcrumbPage>{crumb.label}</BreadcrumbPage>}
                    </BreadcrumbItem>
                  </Fragment>
                ))}
              </BreadcrumbList>
            </Breadcrumb>
            {shared.user && <span className="ml-auto text-sm text-muted-foreground">{shared.user.name}</span>}
          </header>
          {protocol.status !== 'ok' && (
            <div role="alert" className={`border-b px-4 py-2 text-sm ${protocol.status === 'error' ? 'bg-destructive/10 text-destructive' : 'bg-muted'}`}>
              {protocol.message}
            </div>
          )}
          <div className="flex flex-1 flex-col gap-6 p-4 md:p-6">{protocol.status === 'error' ? null : children}</div>
        </SidebarInset>
        <Toaster position="top-right" />
      </SidebarProvider>
    </TooltipProvider>
  );
}

function showToast(notification: Notification) {
  const options = notification.body ? { description: notification.body } : undefined;
  switch (notification.status) {
    case 'success':
      return toast.success(notification.title, options);
    case 'warning':
      return toast.warning(notification.title, options);
    case 'danger':
      return toast.error(notification.title, options);
    default:
      return toast.info(notification.title, options);
  }
}
