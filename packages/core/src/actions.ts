import { router } from '@inertiajs/react';
import { useState } from 'react';
import { useShared, useWirePage } from './page.js';
import type { RequestPayload } from '@inertiajs/core';
import type { ActionRun, Node, Selection } from './wire.gen.js';

export interface RunActionOptions {
  /** The record the action runs on, for record actions. */
  recordKey?: string;
  /** The records a bulk action runs on. */
  selection?: Selection;
  /** The state of the action's modal form. */
  data?: Record<string, unknown>;
  /** Props to reload afterwards, such as ["data.tables.main"]; all when omitted. */
  only?: string[];
  onSuccess?: () => void;
  onFinish?: () => void;
}

/**
 * useRunAction posts actions to the panel's action endpoint as an Inertia
 * visit, signed with the current page's signature (ADR-007). The server
 * re-authorizes, runs the action, flashes a notification and redirects back.
 */
export function useRunAction() {
  const shared = useShared();
  const page = useWirePage();
  const [running, setRunning] = useState<string | null>(null);

  const run = (action: Node, options: RunActionOptions = {}) => {
    const body: ActionRun = {
      route: page.route,
      pageKey: page.recordKey ?? '',
      signature: page.signature,
      action: action.id,
      recordKey: options.recordKey ?? '',
      selection: options.selection,
      data: options.data ?? {},
    };
    router.post(`${shared.panel.path}/-/actions/run`, body as unknown as RequestPayload, {
      only: options.only,
      errorBag: `action:${action.id}`,
      preserveState: true,
      preserveScroll: true,
      onStart: () => setRunning(`${action.id}:${body.recordKey}`),
      onSuccess: () => options.onSuccess?.(),
      onFinish: () => {
        setRunning(null);
        options.onFinish?.();
      },
    });
  };

  return {
    run,
    /** isRunning reports whether action is running on the record with key. */
    isRunning: (action: Node, recordKey = '') => running === `${action.id}:${recordKey}`,
  };
}
