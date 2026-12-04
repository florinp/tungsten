import {
  badgeFor,
  checkProtocol,
  HookSlot,
  useHook,
  pageLayout,
  PanelTheme,
  useAppearance,
  useNavGroupOpen,
  useNotifications,
  useRegistry,
  useShared,
  useSidebarOpen,
  useT,
  useWirePage,
  type Appearance,
  type NavGroup,
  type NavItem,
  type Notification,
} from '@tungsten-admin/core';
import { Link, router } from '@inertiajs/react';
import { ChevronDownIcon, ChevronsUpDownIcon, LogOutIcon, MonitorIcon, MoonIcon, ShieldCheckIcon, SunIcon, UserIcon } from 'lucide-react';
import { Fragment, type ReactNode } from 'react';
import { toast } from 'sonner';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Separator } from '@/components/ui/separator';
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarRail,
  SidebarTrigger,
} from '@/components/ui/sidebar';
import { Toaster } from '@/components/ui/sonner';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Icon } from '@/components/tungsten/lib/icons';
import { NotificationsBell } from '@/components/tungsten/notifications';
import { TenantSwitcher } from '@/components/tungsten/tenant-switcher';
import { slot } from '@/components/tungsten/lib/slot';
import { badgeColor } from '@/components/tungsten/lib/theme';
import { cn } from '@/lib/utils';

/**
 * Shell is the panel's frame. Most pages get the sidebar, the header with
 * breadcrumbs, and the user menu; sign-in pages and errors shown to guests
 * get a centered column instead. Both apply the panel's theme and show toasts.
 */
/**
 * GlobalSearchSlot shows the global search when the panel has it and the
 * global-search item is installed (laravel tungsten:install --with
 * global-search).
 */
function GlobalSearchSlot() {
  const shared = useShared();
  const Search = useRegistry().resolve({ id: 'shell.global-search', type: 'shell.global-search' });

  return shared.search && Search ? <Search node={{ id: 'shell.global-search', type: 'shell.global-search' }} /> : null;
}

export function Shell({ children }: { children: ReactNode }) {
  const shared = useShared();
  const page = useWirePage();
  const protocol = checkProtocol(shared);
  const { resolved } = useAppearance(shared.theme?.darkMode);
  const rtl = shared.locale?.dir === 'rtl';
  useNotifications(showToast);

  const alert = protocol.status !== 'ok' && (
    <div role="alert" className={cn('rounded-md px-4 py-2 text-sm', protocol.status === 'error' ? 'bg-destructive/10 text-destructive' : 'bg-muted')}>
      {protocol.message}
    </div>
  );
  const body = protocol.status === 'error' ? null : children;

  return (
    <TooltipProvider>
      {shared.theme && <PanelTheme theme={shared.theme} locale={shared.locale} />}
      <HookSlot name="body.start" />
      {pageLayout(page, shared) === 'simple' ? (
        <SimpleLayout>
          {alert}
          {body}
        </SimpleLayout>
      ) : (
        <PanelLayout alert={alert}>{body}</PanelLayout>
      )}
      <HookSlot name="body.end" />
      {/* Toasts sit at the bottom, clear of the top bar's search and notifications. */}
      <Toaster position={rtl ? 'bottom-left' : 'bottom-right'} dir={rtl ? 'rtl' : 'ltr'} theme={resolved} />
    </TooltipProvider>
  );
}

/** SimpleLayout centers the page in a narrow column, with no sidebar. */
function SimpleLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-svh flex-col items-center justify-center bg-muted p-6 md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        {children}
        <LocaleLinks />
      </div>
    </div>
  );
}

function PanelLayout({ alert, children }: { alert: ReactNode; children: ReactNode }) {
  const shared = useShared();
  const page = useWirePage();
  const t = useT();
  const [open, setOpen] = useSidebarOpen();

  return (
    <SidebarProvider open={open} onOpenChange={setOpen}>
      {/* The first stop for the keyboard: past the sidebar to the page. */}
      <a
        href="#content"
        className="sr-only rounded-md bg-background px-3 py-2 text-sm font-medium shadow-md ring-2 ring-ring focus:not-sr-only focus:fixed focus:start-2 focus:top-2 focus:z-50"
      >
        {t('shell.skip')}
      </a>
      <Sidebar collapsible="icon" side={shared.locale?.dir === 'rtl' ? 'right' : 'left'}>
        <SidebarHeader>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton size="lg" {...slot(<Link href={shared.panel.path} />, <Brand />)} />
            </SidebarMenuItem>
          </SidebarMenu>
          <TenantSwitcher />
          <HookSlot name="sidebar.start" />
        </SidebarHeader>
        <SidebarContent>
          <HookSlot name="sidebar.nav.start" wrap={(children) => <SidebarGroup>{children}</SidebarGroup>} />
          {shared.navigation.map((group, index) => (
            <NavGroupView key={group.label || index} group={group} />
          ))}
          <HookSlot name="sidebar.nav.end" wrap={(children) => <SidebarGroup>{children}</SidebarGroup>} />
        </SidebarContent>
        <SidebarFooter>
          <HookSlot name="sidebar.footer" />
          <UserMenu />
        </SidebarFooter>
        <SidebarRail />
      </Sidebar>
      {/* min-w-0 keeps wide content, such as a table, scrolling inside the page instead of widening it. */}
      <SidebarInset className="min-w-0">
        <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4">
          <SidebarTrigger className="-ms-1" aria-label={t('shell.sidebar.toggle')} title={t('shell.sidebar.toggle')} />
          {/* A 16px rule, centred in the bar rather than hung from its top. */}
          <Separator orientation="vertical" className="me-2 data-vertical:h-4 data-vertical:self-center" />
          <HookSlot name="topbar.start" />
          {/* The crumbs keep to one line in the bar: a long one, such as a record's title, is cut off with "…" and shown whole on hover. */}
          <Breadcrumb aria-label={t('shell.breadcrumbs')} className="min-w-0">
            <BreadcrumbList className="flex-nowrap">
              {page.breadcrumbs.map((crumb, index) => {
                // The middle crumbs give way, so the first and last stay
                // whole; a trail of one or two shrinks as it must.
                const middle = index > 0 && index < page.breadcrumbs.length - 1;
                const keep = page.breadcrumbs.length > 2 && !middle;
                return (
                  <Fragment key={index}>
                    {index > 0 && <BreadcrumbSeparator className="shrink-0 rtl:rotate-180" />}
                    <BreadcrumbItem className={keep ? 'shrink-0' : 'min-w-0'}>
                      {crumb.url ? (
                        <BreadcrumbLink className="truncate" title={crumb.label} {...slot(<Link href={crumb.url} />, crumb.label)} />
                      ) : (
                        <BreadcrumbPage className="truncate" title={crumb.label}>
                          {crumb.label}
                        </BreadcrumbPage>
                      )}
                    </BreadcrumbItem>
                  </Fragment>
                );
              })}
            </BreadcrumbList>
          </Breadcrumb>
          <div className="ms-auto flex items-center gap-2">
            <GlobalSearchSlot />
            <HookSlot name="topbar.end" />
            <NotificationsBell />
          </div>
        </header>
        {alert && <div className="px-4 pt-4">{alert}</div>}
        <div id="content" tabIndex={-1} className="flex flex-1 flex-col gap-6 p-4 outline-none md:p-6">
          {children}
        </div>
        <HookSlot name="footer" wrap={(children) => <footer className="px-4 pb-4 md:px-6">{children}</footer>} />
      </SidebarInset>
    </SidebarProvider>
  );
}

/** Brand shows the panel's logo for the current mode, or its name. */
export function Brand({ className }: { className?: string }) {
  const shared = useShared();
  const { resolved } = useAppearance(shared.theme?.darkMode);
  const logo = resolved === 'dark' && shared.panel.darkLogo ? shared.panel.darkLogo : shared.panel.logo;

  if (logo) return <img src={logo} alt={shared.panel.brand} className={cn('h-6 w-auto', className)} />;

  return <span className={cn('truncate font-semibold', className)}>{shared.panel.brand}</span>;
}

/** NavGroupView is one labelled group of the sidebar; a collapsible one folds. */
function NavGroupView({ group }: { group: NavGroup }) {
  const [open, setOpen] = useNavGroupOpen(group);
  const items = (
    <SidebarGroupContent>
      <SidebarMenu>
        {group.items.map((item) => (
          <NavItemView key={item.id || item.url} item={item} />
        ))}
      </SidebarMenu>
    </SidebarGroupContent>
  );
  const label = (
    <>
      <Icon name={group.icon} />
      <span>{group.label}</span>
    </>
  );

  if (!group.label || !group.collapsible) {
    return (
      <SidebarGroup>
        {group.label && <SidebarGroupLabel className="gap-2">{label}</SidebarGroupLabel>}
        {items}
      </SidebarGroup>
    );
  }

  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <SidebarGroup>
        <SidebarGroupLabel
          className="gap-2 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
          {...slot(
            <CollapsibleTrigger />,
            <>
              {label}
              <ChevronDownIcon className={cn('ms-auto transition-transform', open ? 'rotate-180' : '')} />
            </>,
          )}
        />
        <CollapsibleContent>{items}</CollapsibleContent>
      </SidebarGroup>
    </Collapsible>
  );
}

function NavItemView({ item }: { item: NavItem }) {
  const shared = useShared();
  const badge = badgeFor(shared, item);
  const link = item.newTab ? <a href={item.url} target="_blank" rel="noopener" /> : <Link href={item.url} />;

  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        isActive={item.active}
        tooltip={item.label}
        {...slot(
          link,
          <>
            <Icon name={item.icon} />
            <span>{item.label}</span>
            {/* The badge sits outside the link, so the link says what it counts. */}
            {badge && <span className="sr-only">{badge.tooltip ? `(${badge.text} ${badge.tooltip})` : `(${badge.text})`}</span>}
          </>,
        )}
      />
      {badge &&
        (badge.tooltip ? (
          <Tooltip>
            <TooltipTrigger
              {...slot(
                <SidebarMenuBadge className={cn(badge.color && badgeColor(badge.color), 'pointer-events-auto')} aria-hidden="true" />,
                badge.text,
              )}
            />
            <TooltipContent side="right">{badge.tooltip}</TooltipContent>
          </Tooltip>
        ) : (
          <SidebarMenuBadge className={cn(badge.color && badgeColor(badge.color))} aria-hidden="true">
            {badge.text}
          </SidebarMenuBadge>
        ))}
    </SidebarMenuItem>
  );
}

const appearanceIcons = { light: SunIcon, dark: MoonIcon, system: MonitorIcon } as const;

/**
 * UserMenu lists, in order: the profile and two-factor links, the panel's own entries, the
 * appearance and language switchers, and signing out.
 */
function UserMenu() {
  const shared = useShared();
  const t = useT();
  const appearance = useAppearance(shared.theme?.darkMode);
  const user = shared.user;
  const locale = shared.locale;
  const switchLocale = locale && locale.available.length > 1 && locale.switchUrl;
  const profile = shared.auth?.profile;
  const mfa = shared.auth?.mfa;
  const logout = shared.auth?.logout;

  const sections: ReactNode[] = [];
  const before = useHook('user-menu.before');
  const after = useHook('user-menu.after');
  if (before.length > 0) sections.push(<HookSlot key="before" name="user-menu.before" wrap={(children) => <div className="px-2 py-1.5">{children}</div>} />);
  const links = [
    profile && <DropdownMenuItem key="profile" {...slot(<Link href={profile} />, <><UserIcon />{t('shell.profile')}</>)} />,
    mfa && <DropdownMenuItem key="mfa" {...slot(<Link href={mfa} />, <><ShieldCheckIcon />{t('shell.mfa')}</>)} />,
    ...(shared.userMenu ?? []).map((item, index) =>
      item.kind === 'separator' ? (
        <DropdownMenuSeparator key={index} />
      ) : (
        <DropdownMenuItem
          key={index}
          {...slot(item.newTab ? <a href={item.url} target="_blank" rel="noopener" /> : <Link href={item.url ?? '#'} />, <><Icon name={item.icon} />{item.label}</>)}
        />
      ),
    ),
  ].filter(Boolean);
  if (links.length > 0) sections.push(<DropdownMenuGroup key="links">{links}</DropdownMenuGroup>);
  if (appearance.switchable) {
    sections.push(
      <DropdownMenuGroup key="appearance">
        <DropdownMenuLabel>{t('shell.appearance')}</DropdownMenuLabel>
        <DropdownMenuRadioGroup value={appearance.appearance} onValueChange={(value: unknown) => appearance.setAppearance(value as Appearance)}>
          {(['light', 'dark', 'system'] as const).map((mode) => {
            const ModeIcon = appearanceIcons[mode];
            return (
              <DropdownMenuRadioItem key={mode} value={mode}>
                <ModeIcon />
                {t(`shell.appearance.${mode}`)}
              </DropdownMenuRadioItem>
            );
          })}
        </DropdownMenuRadioGroup>
      </DropdownMenuGroup>,
    );
  }
  if (switchLocale) {
    sections.push(
      <DropdownMenuGroup key="locale">
        <DropdownMenuLabel>{t('shell.locale')}</DropdownMenuLabel>
        <DropdownMenuRadioGroup value={locale.code} onValueChange={(value: unknown) => router.post(switchLocale, { locale: String(value) })}>
          {locale.available.map((option) => (
            <DropdownMenuRadioItem key={option.code} value={option.code} lang={option.code}>
              {option.label}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuGroup>,
    );
  }
  if (logout) {
    sections.push(
      <DropdownMenuGroup key="logout">
        <DropdownMenuItem onClick={() => router.post(logout)}>
          <LogOutIcon />
          {t('shell.logout')}
        </DropdownMenuItem>
      </DropdownMenuGroup>,
    );
  }
  if (after.length > 0) sections.push(<HookSlot key="after" name="user-menu.after" wrap={(children) => <div className="px-2 py-1.5">{children}</div>} />);
  if (!user && sections.length === 0) return null;

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger
            {...slot(
              <SidebarMenuButton size="lg" aria-label={t('shell.user-menu')} className="data-[popup-open]:bg-sidebar-accent data-[state=open]:bg-sidebar-accent" />,
              <>
                <Avatar className="size-8 rounded-lg">
                  {user?.avatarUrl && <AvatarImage src={user.avatarUrl} alt="" />}
                  <AvatarFallback className="rounded-lg">{initials(user?.name)}</AvatarFallback>
                </Avatar>
                <span className="grid flex-1 text-start text-sm leading-tight">
                  <span className="truncate font-medium">{user?.name ?? t('shell.user-menu')}</span>
                  {user?.email && <span className="truncate text-xs text-muted-foreground">{user.email}</span>}
                </span>
                <ChevronsUpDownIcon className="ms-auto size-4" />
              </>,
            )}
          />
          <DropdownMenuContent side="top" align="start" className="min-w-56">
            {sections.map((section, index) => (
              <Fragment key={index}>
                {index > 0 && <DropdownMenuSeparator />}
                {section}
              </Fragment>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  );
}

/** LocaleLinks lets guests on sign-in pages switch the language. */
function LocaleLinks() {
  const shared = useShared();
  const t = useT();
  const locale = shared.locale;
  const url = locale?.switchUrl;
  if (!locale || !url || locale.available.length < 2) return null;

  return (
    <nav aria-label={t('shell.locale')} className="flex flex-wrap justify-center gap-1">
      {locale.available.map((option) => (
        <Button
          key={option.code}
          variant="link"
          size="sm"
          lang={option.code}
          aria-current={option.code === locale.code ? 'true' : undefined}
          className={option.code === locale.code ? 'text-foreground' : 'text-muted-foreground'}
          onClick={() => router.post(url, { locale: option.code })}
        >
          {option.label}
        </Button>
      ))}
    </nav>
  );
}

function initials(name?: string): string {
  const parts = (name ?? '').trim().split(/\s+/).filter(Boolean);

  return parts
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join('');
}

function showToast(notification: Notification) {
  // A toast has room for one link, such as a download; the bell lists all.
  const link = notification.actions?.[0];
  const options = {
    description: notification.body || undefined,
    action: link ? { label: link.label, onClick: () => window.open(link.url, link.newTab ? '_blank' : '_self') } : undefined,
  };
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
