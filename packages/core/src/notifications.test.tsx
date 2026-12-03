// @vitest-environment jsdom
import { act, cleanup, renderHook, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { appendPage, markedRead, notificationsURL, useDatabaseNotifications } from './notifications.js';
import type { DatabaseNotification, Shared } from './wire.gen.js';

const inertia = vi.hoisted(() => ({
  tungsten: {} as Partial<Shared>,
  request: vi.fn(),
  poll: vi.fn(),
}));

vi.mock('@inertiajs/react', () => ({
  usePage: () => ({ props: { tungsten: inertia.tungsten } }),
  usePoll: inertia.poll,
  router: { on: vi.fn(() => () => {}) },
  http: { getClient: () => ({ request: inertia.request }) },
}));

const note = (id: string, over: Partial<DatabaseNotification> = {}): DatabaseNotification => ({
  id,
  status: 'info',
  title: `N${id}`,
  createdAt: '2026-12-04T10:00:00Z',
  ...over,
});

beforeEach(() => {
  inertia.tungsten = { notifications: { url: '/admin/-/notifications', pollSeconds: 30 }, unread: 2 };
  inertia.request.mockReset();
  inertia.poll.mockReset();
});
afterEach(cleanup);

describe('helpers', () => {
  it('pages back with a cursor', () => {
    expect(notificationsURL('/admin/-/notifications')).toBe('/admin/-/notifications');
    expect(notificationsURL('/admin/-/notifications', '01AB')).toBe('/admin/-/notifications?before=01AB');
  });

  it('marks one or every notification read, keeping earlier reads', () => {
    const items = [note('2'), note('1', { readAt: '2026-12-01T00:00:00Z' })];
    expect(markedRead(items, '2', 'now').map((n) => n.readAt)).toEqual(['now', '2026-12-01T00:00:00Z']);
    expect(markedRead(items, null, 'now').map((n) => n.readAt)).toEqual(['now', '2026-12-01T00:00:00Z']);
  });

  it('appends an older page without repeating items', () => {
    expect(appendPage([note('3'), note('2')], [note('2'), note('1')]).map((n) => n.id)).toEqual(['3', '2', '1']);
  });
});

describe('useDatabaseNotifications', () => {
  it('polls the unread count on the panel interval', () => {
    const { result } = renderHook(() => useDatabaseNotifications(false));
    expect(result.current.enabled).toBe(true);
    expect(result.current.unread).toBe(2);
    expect(inertia.poll).toHaveBeenCalledWith(30000, { only: ['tungsten.unread'] }, { autoStart: true });
    expect(inertia.request).not.toHaveBeenCalled();
  });

  it('does not poll a live count, and is off without the bell', () => {
    inertia.tungsten = { notifications: { url: '/admin/-/notifications', pollSeconds: 0, live: true }, unread: 0 };
    renderHook(() => useDatabaseNotifications(false));
    expect(inertia.poll).toHaveBeenCalledWith(0, { only: ['tungsten.unread'] }, { autoStart: false });

    inertia.tungsten = {};
    expect(renderHook(() => useDatabaseNotifications(false)).result.current.enabled).toBe(false);
  });

  it('loads the list when opened, then pages, reads and deletes', async () => {
    inertia.request.mockResolvedValueOnce({ status: 200, data: { items: [note('3'), note('2')], unread: 2, next: '2' } });
    const { result } = renderHook(() => useDatabaseNotifications(true));
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(inertia.request).toHaveBeenLastCalledWith(expect.objectContaining({ method: 'get', url: '/admin/-/notifications' }));
    expect(result.current.hasMore).toBe(true);

    inertia.request.mockResolvedValueOnce({ status: 200, data: { items: [note('1')], unread: 2 } });
    await act(() => result.current.loadMore());
    expect(inertia.request).toHaveBeenLastCalledWith(expect.objectContaining({ url: '/admin/-/notifications?before=2' }));
    expect(result.current.items.map((n) => n.id)).toEqual(['3', '2', '1']);
    expect(result.current.hasMore).toBe(false);

    inertia.request.mockResolvedValueOnce({ status: 200, data: { unread: 1 } });
    await act(() => result.current.markRead('3'));
    expect(inertia.request).toHaveBeenLastCalledWith(expect.objectContaining({ method: 'post', url: '/admin/-/notifications/3/read' }));
    expect(result.current.items[0]!.readAt).toBeTruthy();
    expect(result.current.unread).toBe(1);

    inertia.request.mockResolvedValueOnce({ status: 200, data: { unread: 1 } });
    await act(() => result.current.remove('1'));
    expect(inertia.request).toHaveBeenLastCalledWith(expect.objectContaining({ method: 'delete', url: '/admin/-/notifications/1' }));
    expect(result.current.items.map((n) => n.id)).toEqual(['3', '2']);

    inertia.request.mockResolvedValueOnce({ status: 200, data: { unread: 0 } });
    await act(() => result.current.markAllRead());
    expect(result.current.items.every((n) => n.readAt)).toBe(true);
    expect(result.current.unread).toBe(0);
  });

  it('shows an error when the list fails to load', async () => {
    inertia.request.mockResolvedValueOnce({ status: 500, data: undefined });
    const { result } = renderHook(() => useDatabaseNotifications(true));
    await waitFor(() => expect(result.current.status).toBe('error'));
  });
});
