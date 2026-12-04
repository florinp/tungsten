import { useCallback, useState } from 'react';
import type { Badge, NavGroup, NavItem, Page, Shared, TenantOption } from './wire.gen.js';

/** SIDEBAR_KEY is the localStorage key of the sidebar's open state. */
export const SIDEBAR_KEY = 'tungsten.sidebar';

/** navGroupKey is the localStorage key of a collapsible group's state. */
export function navGroupKey(group: Pick<NavGroup, 'label'>): string {
  return `tungsten.nav.${group.label ?? ''}`;
}

function read(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // Storage may be refused; the state then lasts this page only.
  }
}

/**
 * useSidebarOpen returns the sidebar's open state, remembered in
 * localStorage rather than shadcn's cookie, which the server would fail to
 * decrypt (navigation.md).
 */
export function useSidebarOpen(): [boolean, (open: boolean) => void] {
  const [open, setOpen] = useState(() => read(SIDEBAR_KEY) !== 'false');
  const set = useCallback((next: boolean) => {
    setOpen(next);
    write(SIDEBAR_KEY, String(next));
  }, []);

  return [open, set];
}

/**
 * useNavGroupOpen returns whether a group shows its items. A collapsible
 * group starts as the server says and then remembers the user's choice;
 * other groups are always open.
 */
export function useNavGroupOpen(group: NavGroup): [boolean, (open: boolean) => void] {
  const key = navGroupKey(group);
  const [open, setOpen] = useState(() => {
    if (!group.collapsible) return true;
    const stored = read(key);

    return stored === 'expanded' ? true : stored === 'collapsed' ? false : !group.collapsed;
  });
  const set = useCallback(
    (next: boolean) => {
      setOpen(next);
      write(key, next ? 'expanded' : 'collapsed');
    },
    [key],
  );

  return [group.collapsible ? open : true, set];
}

/** badgeFor returns an item's badge once the deferred badges have arrived. */
export function badgeFor(shared: Pick<Shared, 'badges'>, item: Pick<NavItem, 'id' | 'badge'>): Badge | undefined {
  if (!item.badge) return undefined;
  const badge = shared.badges?.[item.id];

  return badge?.text ? badge : undefined;
}

/**
 * filterTenants returns the tenants whose label holds term, ignoring case
 * and accents, for the searchable tenant switcher.
 */
export function filterTenants(tenants: TenantOption[], term: string): TenantOption[] {
  const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLocaleLowerCase();
  const want = fold(term.trim());
  if (want === '') return tenants;

  return tenants.filter((tenant) => fold(tenant.label).includes(want));
}

/**
 * SIMPLE_KINDS are page kinds drawn without the panel's sidebar besides
 * the auth.* pages: the page that registers a tenant, which a user with no
 * tenant yet sees.
 */
const SIMPLE_KINDS = new Set(['tenant.register']);

/**
 * isAuthKind reports whether kind is a sign-in step: signing in,
 * registering, resetting a password, verifying an address, and the
 * two-factor pages. The profile is a panel page.
 */
function isAuthKind(kind: string): boolean {
  return kind.startsWith('auth.') && kind !== 'auth.profile';
}

/**
 * pageLayout says how the shell frames a page: "simple" is a centered card
 * with no sidebar, for sign-in pages and for errors shown to guests;
 * "panel" is the sidebar and header.
 */
export function pageLayout(page: Pick<Page, 'kind'>, shared: Pick<Shared, 'user'>): 'panel' | 'simple' {
  if (isAuthKind(page.kind) || SIMPLE_KINDS.has(page.kind)) return 'simple';
  if (page.kind === 'error' && !shared.user) return 'simple';

  return 'panel';
}
