import { filterTenants, useT, useTenant, type MenuItem, type TenantOption } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { CheckIcon, ChevronsUpDownIcon } from 'lucide-react';
import { useState, type ReactElement, type ReactNode } from 'react';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar';
import { Icon } from '@/components/tungsten/lib/icons';
import { linkSlot, slot } from '@/components/tungsten/lib/slot';

/**
 * TenantSwitcher shows the tenant the page is in, at the top of the
 * sidebar, in a panel with tenancy (ADR-010). Its menu lists the user's
 * other tenants and the tenant menu's links: the tenant's settings and the
 * page that registers a new one. With more than ten tenants it becomes a
 * popover with a search box.
 */
export function TenantSwitcher() {
  const tenant = useTenant();
  if (!tenant) return null;

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        {tenant.searchable ? (
          <SearchableSwitcher current={tenant.current} tenants={tenant.switcher} menu={tenant.menu} />
        ) : (
          <MenuSwitcher current={tenant.current} tenants={tenant.switcher} menu={tenant.menu} />
        )}
      </SidebarMenuItem>
    </SidebarMenu>
  );
}

interface SwitcherProps {
  current: TenantOption;
  tenants: TenantOption[];
  menu: MenuItem[];
}

function MenuSwitcher({ current, tenants, menu }: SwitcherProps) {
  const t = useT();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger {...slot(switcherButton(t('tenancy.switcher.label')), <Current tenant={current} />)} />
      <DropdownMenuContent align="start" className="min-w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t('tenancy.switcher.label')}</DropdownMenuLabel>
          {tenants.map((option) => (
            <DropdownMenuItem key={option.key} {...slot(tenantLink(option), <TenantRow tenant={option} current={option.key === current.key} />)} />
          ))}
        </DropdownMenuGroup>
        {menu.length > 0 && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {menu.map((item, index) => (
                <DropdownMenuItem key={index} {...slot(menuLink(item.url ?? '#'), <><Icon name={item.icon} />{item.label}</>)} />
              ))}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

function SearchableSwitcher({ current, tenants, menu }: SwitcherProps) {
  const t = useT();
  const [term, setTerm] = useState('');
  const shown = filterTenants(tenants, term);

  return (
    <Popover onOpenChange={(open: boolean) => !open && setTerm('')}>
      <PopoverTrigger {...slot(switcherButton(t('tenancy.switcher.label')), <Current tenant={current} />)} />
      <PopoverContent align="start" className="w-64 p-1">
        <Input
          autoFocus
          value={term}
          onChange={(event) => setTerm(event.target.value)}
          placeholder={t('tenancy.switcher.search')}
          aria-label={t('tenancy.switcher.search')}
          className="mb-1"
        />
        <nav aria-label={t('tenancy.switcher.label')} className="flex max-h-72 flex-col overflow-y-auto">
          {shown.map((option) => (
            <Button key={option.key} variant="ghost" size="sm" className="justify-start" {...linkSlot(tenantLink(option), <TenantRow tenant={option} current={option.key === current.key} />)} />
          ))}
          {shown.length === 0 && <p className="px-2 py-1.5 text-sm text-muted-foreground">{t('tenancy.switcher.empty')}</p>}
        </nav>
        {menu.length > 0 && (
          <>
            <Separator className="my-1" />
            {menu.map((item, index) => (
              <Button key={index} variant="ghost" size="sm" className="w-full justify-start" {...linkSlot(menuLink(item.url ?? '#'), <><Icon name={item.icon} />{item.label}</>)} />
            ))}
          </>
        )}
      </PopoverContent>
    </Popover>
  );
}

function switcherButton(label: string): ReactElement {
  return <SidebarMenuButton size="lg" aria-label={label} className="data-[popup-open]:bg-sidebar-accent data-[state=open]:bg-sidebar-accent" />;
}

function Current({ tenant }: { tenant: TenantOption }) {
  return (
    <>
      <TenantAvatar tenant={tenant} className="size-8" />
      <span className="flex-1 truncate text-start text-sm font-medium">{tenant.label}</span>
      <ChevronsUpDownIcon className="ms-auto size-4" />
    </>
  );
}

function TenantRow({ tenant, current }: { tenant: TenantOption; current: boolean }): ReactNode {
  return (
    <>
      <TenantAvatar tenant={tenant} className="size-6" />
      <span className="truncate">{tenant.label}</span>
      {current && <CheckIcon className="ms-auto size-4" aria-hidden />}
    </>
  );
}

function TenantAvatar({ tenant, className }: { tenant: TenantOption; className: string }) {
  return (
    <Avatar className={`${className} rounded-md`}>
      {tenant.avatarUrl && <AvatarImage src={tenant.avatarUrl} alt="" />}
      <AvatarFallback className="rounded-md text-xs">{tenant.label.slice(0, 1).toUpperCase()}</AvatarFallback>
    </Avatar>
  );
}

/**
 * tenantLink links to a tenant's dashboard: an Inertia visit in the same
 * app, a full page load to another host in domain mode.
 */
function tenantLink(tenant: TenantOption): ReactElement {
  return menuLink(tenant.url);
}

function menuLink(url: string): ReactElement {
  return /^https?:\/\//.test(url) ? <a href={url} /> : <Link href={url} />;
}
