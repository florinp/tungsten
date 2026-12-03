import { router, usePage, usePoll } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { send } from './http.js';
import type { DatabaseNotification, Flash, Notification, NotificationList, Shared } from './wire.gen.js';

/** FLASH_KEY is the flash key that carries notifications, as in Go's notify.FlashKey. */
export const FLASH_KEY = 'tungsten';

/** notificationsIn reads the panel's notifications from Inertia flash data. */
export function notificationsIn(flash: unknown): Notification[] {
  if (!flash || typeof flash !== 'object') return [];
  const entry = (flash as Record<string, unknown>)[FLASH_KEY] as Flash | undefined;

  return Array.isArray(entry?.notifications) ? entry.notifications : [];
}

/**
 * useNotifications calls show for each notification the server flashes: the
 * ones on the first page load, then the ones each later visit brings.
 */
export function useNotifications(show: (notification: Notification) => void) {
  const initial = usePage().flash;
  const seen = useRef(new WeakSet<object>());
  const latest = useRef(show);
  latest.current = show;

  useEffect(() => {
    const handle = (flash: unknown) => {
      if (!flash || typeof flash !== 'object' || seen.current.has(flash)) return;
      seen.current.add(flash);
      notificationsIn(flash).forEach((n) => latest.current(n));
    };
    handle(initial);

    return router.on('flash', (event) => handle(event.detail.flash));
    // Only the first page's flash is read here; later ones arrive as events.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
}

/** UNREAD_PROP is the prop that holds the unread count, which polling reloads. */
export const UNREAD_PROP = 'tungsten.unread';

/** notificationsURL is the URL of a page of notifications, older than before. */
export function notificationsURL(base: string, before?: string): string {
  return before ? `${base}?before=${encodeURIComponent(before)}` : base;
}

/** markedRead returns items with the one with id, or all of them, read at at. */
export function markedRead(items: DatabaseNotification[], id: string | null, at: string): DatabaseNotification[] {
  return items.map((n) => ((id === null || n.id === id) && !n.readAt ? { ...n, readAt: at } : n));
}

/** appendPage adds an older page to items, leaving out ones already listed. */
export function appendPage(items: DatabaseNotification[], page: DatabaseNotification[]): DatabaseNotification[] {
  const seen = new Set(items.map((n) => n.id));

  return [...items, ...page.filter((n) => !seen.has(n.id))];
}

export type NotificationsStatus = 'idle' | 'loading' | 'ready' | 'error';

/**
 * useDatabaseNotifications drives the bell (ADR-014): the unread count, and
 * while the sheet is open, the list of the user's notifications with
 * actions to read and delete them. The count reloads on the panel's poll
 * interval; a panel with live notifications makes it a live prop instead,
 * which Inertia reloads when the user's channel announces a notification.
 * While the sheet is open, a change in the count reloads the list.
 */
export function useDatabaseNotifications(open: boolean) {
  const page = usePage<{ tungsten: Shared }>();
  const config = page.props.tungsten?.notifications ?? null;
  const shared = page.props.tungsten?.unread ?? 0;
  const pollMs = config && !config.live ? config.pollSeconds * 1000 : 0;
  const [unread, setUnread] = useState(shared);
  const [items, setItems] = useState<DatabaseNotification[]>([]);
  const [next, setNext] = useState<string | undefined>();
  const [status, setStatus] = useState<NotificationsStatus>('idle');

  usePoll(pollMs, { only: [UNREAD_PROP] }, { autoStart: pollMs > 0 });
  useEffect(() => setUnread(shared), [shared]);

  const url = config?.url ?? '';
  const refresh = useCallback(async () => {
    if (!url) return;
    setStatus('loading');
    try {
      const res = await send<NotificationList>({ method: 'get', url });
      if (res.status !== 200 || !res.data) throw new Error(String(res.status));
      setItems(res.data.items);
      setNext(res.data.next || undefined);
      setUnread(res.data.unread);
      setStatus('ready');
    } catch {
      setStatus('error');
    }
  }, [url]);

  useEffect(() => {
    if (open) void refresh();
  }, [open, shared, refresh]);

  const loadMore = useCallback(async () => {
    if (!url || !next) return;
    const res = await send<NotificationList>({ method: 'get', url: notificationsURL(url, next) });
    if (res.status !== 200 || !res.data) return setStatus('error');
    const page = res.data;
    setItems((current) => appendPage(current, page.items));
    setNext(page.next || undefined);
    setUnread(page.unread);
  }, [url, next]);

  const change = useCallback(
    async (method: 'post' | 'delete', path: string, apply: (items: DatabaseNotification[]) => DatabaseNotification[]) => {
      const res = await send<{ unread: number }>({ method, url: `${url}${path}` });
      if (res.status === 200 && res.data) {
        setItems(apply);
        setUnread(res.data.unread);
      } else if (res.status === 404) {
        // Gone already, in another tab: show the list as it is now.
        void refresh();
      }
    },
    [url, refresh],
  );

  return {
    /** enabled is false when the panel has no database notifications. */
    enabled: config !== null,
    unread,
    items,
    status,
    hasMore: next !== undefined,
    refresh,
    loadMore,
    markRead: (id: string) => change('post', `/${encodeURIComponent(id)}/read`, (list) => markedRead(list, id, new Date().toISOString())),
    markAllRead: () => change('post', '/read-all', (list) => markedRead(list, null, new Date().toISOString())),
    remove: (id: string) => change('delete', `/${encodeURIComponent(id)}`, (list) => list.filter((n) => n.id !== id)),
  };
}

export type DatabaseNotificationsHandle = ReturnType<typeof useDatabaseNotifications>;
