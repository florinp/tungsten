import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import type { Flash, Notification } from './wire.gen.js';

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
