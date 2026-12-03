import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

/**
 * useUnsavedChanges guards a form with unsaved changes: leaving the page
 * through an Inertia link asks first, and closing or reloading the tab
 * shows the browser's prompt. The form's own submit, other non-GET visits
 * and partial reloads pass. Show a dialog while `pending` is true, with
 * buttons calling leave() and stay().
 */
export function useUnsavedChanges(dirty: boolean, submitting?: { current: boolean }) {
  const [pending, setPending] = useState<string | null>(null);
  const allowed = useRef(false);

  useEffect(() => {
    if (!dirty) return;
    const off = router.on('before', (event) => {
      const visit = event.detail.visit;
      if (allowed.current || submitting?.current || visit.method !== 'get' || visit.only.length > 0) return;
      event.preventDefault();
      setPending(visit.url.href);
      return false;
    });
    const unload = (event: BeforeUnloadEvent) => {
      if (submitting?.current) return;
      event.preventDefault();
      event.returnValue = '';
    };
    window.addEventListener('beforeunload', unload);

    return () => {
      off();
      window.removeEventListener('beforeunload', unload);
    };
  }, [dirty, submitting]);

  return {
    pending: pending !== null,
    leave: () => {
      if (pending === null) return;
      allowed.current = true;
      setPending(null);
      router.visit(pending);
    },
    stay: () => setPending(null),
  };
}
