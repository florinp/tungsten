// @vitest-environment jsdom
import { act, cleanup, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { badgeFor, filterTenants, pageLayout, SIDEBAR_KEY, useNavGroupOpen, useSidebarOpen } from './navigation.js';
import type { NavGroup } from './wire.gen.js';

beforeEach(() => window.localStorage.clear());
afterEach(cleanup);

describe('useSidebarOpen', () => {
  it('starts open and remembers the choice', () => {
    const { result } = renderHook(() => useSidebarOpen());
    expect(result.current[0]).toBe(true);
    act(() => result.current[1](false));
    expect(result.current[0]).toBe(false);
    expect(window.localStorage.getItem(SIDEBAR_KEY)).toBe('false');
    expect(renderHook(() => useSidebarOpen()).result.current[0]).toBe(false);
  });
});

describe('useNavGroupOpen', () => {
  const group = (over: Partial<NavGroup>): NavGroup => ({ label: 'Settings', items: [], ...over });

  it('keeps groups that cannot fold open', () => {
    window.localStorage.setItem('tungsten.nav.Settings', 'collapsed');
    expect(renderHook(() => useNavGroupOpen(group({}))).result.current[0]).toBe(true);
  });

  it('starts from the server state, then remembers the choice', () => {
    const { result } = renderHook(() => useNavGroupOpen(group({ collapsible: true, collapsed: true })));
    expect(result.current[0]).toBe(false);
    act(() => result.current[1](true));
    expect(window.localStorage.getItem('tungsten.nav.Settings')).toBe('expanded');
    expect(renderHook(() => useNavGroupOpen(group({ collapsible: true, collapsed: true }))).result.current[0]).toBe(true);
  });
});

describe('badgeFor', () => {
  it('shows a badge only for items that have one, once it arrives', () => {
    const item = { id: 'resource.posts', badge: true };
    expect(badgeFor({}, item)).toBeUndefined();
    expect(badgeFor({ badges: { 'resource.posts': { text: '3' } } }, item)).toEqual({ text: '3' });
    expect(badgeFor({ badges: { 'resource.posts': { text: '3' } } }, { ...item, badge: false })).toBeUndefined();
  });
});

describe('pageLayout', () => {
  it('frames sign-in pages and guest errors simply', () => {
    expect(pageLayout({ kind: 'auth.login' }, { user: null })).toBe('simple');
    expect(pageLayout({ kind: 'auth.password-reset' }, { user: null })).toBe('simple');
    expect(pageLayout({ kind: 'auth.profile' }, { user: { name: 'A' } })).toBe('panel');
    expect(pageLayout({ kind: 'auth.register' }, { user: null })).toBe('simple');
    expect(pageLayout({ kind: 'auth.email-verification' }, { user: { name: 'A' } })).toBe('simple');
    expect(pageLayout({ kind: 'auth.mfa-challenge' }, { user: null })).toBe('simple');
    expect(pageLayout({ kind: 'auth.mfa-setup' }, { user: { name: 'A' } })).toBe('simple');
    expect(pageLayout({ kind: 'tenant.register' }, { user: { name: 'A' } })).toBe('simple');
    expect(pageLayout({ kind: 'tenant.profile' }, { user: { name: 'A' } })).toBe('panel');
    expect(pageLayout({ kind: 'error' }, { user: null })).toBe('simple');
    expect(pageLayout({ kind: 'error' }, { user: { name: 'A' } })).toBe('panel');
    expect(pageLayout({ kind: 'resource.list' }, { user: { name: 'A' } })).toBe('panel');
  });
});

describe('filterTenants', () => {
  const tenants = [
    { key: 'acme', label: 'Acme', url: '/app/acme' },
    { key: 'cafe', label: 'Café Ölmühle', url: '/app/cafe' },
  ];

  it('keeps every tenant for an empty term', () => {
    expect(filterTenants(tenants, '  ')).toEqual(tenants);
  });

  it('matches labels ignoring case and accents', () => {
    expect(filterTenants(tenants, 'ACM').map((t) => t.key)).toEqual(['acme']);
    expect(filterTenants(tenants, 'olmuh').map((t) => t.key)).toEqual(['cafe']);
    expect(filterTenants(tenants, 'zzz')).toEqual([]);
  });
});
