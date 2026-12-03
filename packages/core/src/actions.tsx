import { router } from '@inertiajs/react';
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import { ActionStack, deepLinkIn, findAction, outcomeIn, remainingAfter, withDeepLink, type ActionEntry } from './action-stack.js';
import { postJSON } from './http.js';
import { createTranslator } from './i18n.js';
import { useShared, useWirePage } from './page.js';
import type { State } from './paths.js';
import { useSchemaForm } from './schema-form.js';
import type { RequestPayload } from '@inertiajs/core';
import type { ActionOutcome, ActionProps, ActionRun, MountRequest, MountResult, Node, Page, Selection, Shared } from './wire.gen.js';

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

interface Actions {
  stack: ActionStack;
  /** The key of the action running, as "<id>:<record key>", or null. */
  running: string | null;
  setRunning(key: string | null): void;
  page: Page;
  shared: Shared;
}

const ActionsContext = createContext<Actions | null>(null);

function useActionsContext(): Actions {
  const ctx = useContext(ActionsContext);
  if (!ctx) throw new Error('Tungsten: render actions inside <ActionStackProvider>.');

  return ctx;
}

/**
 * ActionStackProvider holds the stack of open action modals for the admin
 * shell (ADR-007). It lives in the persistent layout, so modals survive the
 * partial reloads their runs cause; visiting another page closes them. On
 * page load it opens a deep-linked action: ?action=<id>&record=<key>.
 */
export function ActionStackProvider({ children }: { children: ReactNode }) {
  const [stack] = useState(() => new ActionStack());
  const [running, setRunning] = useState<string | null>(null);
  const page = useWirePage();
  const shared = useShared();
  const pageKey = `${page.route}|${page.recordKey ?? ''}`;
  const value = useMemo(() => ({ stack, running, setRunning, page, shared }), [stack, running, page, shared]);
  const latest = useRef(value);
  latest.current = value;

  // A visit to another page closes every modal; a deep link on the new page
  // opens its action.
  useEffect(() => {
    stack.clear();
    const link = deepLinkIn(window.location.search);
    if (!link) return;
    const found = findAction([...page.actions, ...page.body], link.action);
    const props = found?.node.props as ActionProps | undefined;
    if (!found || !props?.deepLinkable) return;
    const only = found.slot ? tableReload(page, found.node.id) : undefined;
    openAction(latest.current, found.node, { recordKey: link.record, only });
    // Only the page's identity matters here.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pageKey]);

  return <ActionsContext.Provider value={value}>{children}</ActionsContext.Provider>;
}

/** tableReload returns the props a table action reloads, from its ID. */
function tableReload(page: Page, id: string): string[] | undefined {
  const table = page.body.find((n) => n.type === 'table' && id.startsWith(`${n.id}.`));
  const tableId = (table?.props as { tableId?: string } | undefined)?.tableId;

  return tableId ? [`data.tables.${tableId}`, `data.tabs.${tableId}`] : undefined;
}

/** useActionStack returns the open action modals, bottom first. */
export function useActionStack(): ActionEntry[] {
  const { stack } = useActionsContext();

  return useSyncExternalStore(stack.subscribe, stack.snapshot);
}

/**
 * useActions opens and runs actions. open shows the action's modal or
 * confirmation on top of the stack, mounting a modal form on the server
 * first; an action with neither runs at once. run submits an open action;
 * close closes it with every modal above it.
 */
export function useActions() {
  const ctx = useActionsContext();

  return {
    open: (action: Node, options: RunActionOptions = {}) => openAction(ctx, action, options),
    run: (key: number, data: State = {}, events?: { onStart?: () => void; onFinish?: () => void }) => runEntry(ctx, key, data, events),
    close: (key: number) => closeEntry(ctx, key),
    /** isRunning reports whether action is running on the record with key. */
    isRunning: (action: Node, recordKey = '') => ctx.running === `${action.id}:${recordKey}`,
  };
}

function openAction(ctx: Actions, action: Node, options: RunActionOptions) {
  const props = action.props as ActionProps;
  if (props.kind !== 'run') return;
  const entry = { action, recordKey: options.recordKey, selection: options.selection, only: options.only, onSuccess: options.onSuccess };
  if (!props.modal && !props.requiresConfirmation) {
    const key = ctx.stack.push(entry);
    return runEntry(ctx, key, options.data ?? {}, { onFinish: () => ctx.stack.get(key) && ctx.stack.close(key) });
  }

  const bottom = ctx.stack.snapshot().length === 0;
  const key = ctx.stack.push(entry);
  if (bottom && props.deepLinkable) {
    window.history.replaceState(window.history.state, '', withDeepLink(window.location.href, action.id, options.recordKey));
  }
  if (props.modal) void mountEntry(ctx, key);
}

async function mountEntry(ctx: Actions, key: number) {
  const body: MountRequest = { ...pageRef(ctx.page), ...ctx.stack.call(key) };
  const t = createTranslator(ctx.shared.messages, ctx.shared.locale?.code);
  try {
    const res = await postJSON<MountResult & { message?: string }>(`${ctx.shared.panel.path}/-/actions/mount`, body);
    if (res.status === 200 && res.data) {
      ctx.stack.update(key, { status: 'ready', mount: res.data });
      return;
    }
    const message =
      res.status === 403 ? t('actions.unavailable') : res.status === 404 ? t('actions.modal.record-missing') : t('actions.modal.load-failed-status', { status: res.status });
    ctx.stack.update(key, { status: 'failed', message: res.data?.message || message });
  } catch {
    ctx.stack.update(key, { status: 'failed', message: t('actions.modal.no-answer') });
  }
}

function closeEntry(ctx: Actions, key: number) {
  const entries = ctx.stack.snapshot();
  if (entries[0]?.key === key) clearDeepLink(entries[0]);
  ctx.stack.close(key);
}

function clearDeepLink(bottom: ActionEntry) {
  if ((bottom.action.props as ActionProps).deepLinkable && deepLinkIn(window.location.search)) {
    window.history.replaceState(window.history.state, '', withDeepLink(window.location.href));
  }
}

function pageRef(page: Page) {
  return { route: page.route, pageKey: page.recordKey ?? '', signature: page.signature };
}

/**
 * runEntry posts an open action to the action endpoint as an Inertia visit
 * (ADR-007). Its errors go to the bag "action:<id>", so they reach its
 * modal only. Afterwards the flashed outcome decides which modals close.
 */
function runEntry(ctx: Actions, key: number, data: State, events?: { onStart?: () => void; onFinish?: () => void }) {
  const entries = ctx.stack.snapshot();
  const index = entries.findIndex((e) => e.key === key);
  const entry = entries[index];
  const bottom = entries[0];
  if (!entry || !bottom) return;

  const body: ActionRun = { ...pageRef(ctx.page), ...ctx.stack.call(key), data };
  let outcome: ActionOutcome | undefined;
  router.post(`${ctx.shared.panel.path}/-/actions/run`, body as unknown as RequestPayload, {
    only: bottom.only,
    errorBag: `action:${entry.action.id}`,
    preserveState: true,
    preserveScroll: true,
    onStart: () => {
      ctx.setRunning(`${entry.action.id}:${bottom.recordKey ?? ''}`);
      events?.onStart?.();
    },
    onFlash: (flash) => {
      outcome = outcomeIn(flash);
    },
    onSuccess: () => {
      const keep = remainingAfter(index, entry.action.id, outcome);
      if (keep > index) return;
      const closing = ctx.stack.snapshot()[keep];
      if (closing) closeEntry(ctx, closing.key);
      if (keep === 0 && (!outcome || outcome.status === 'success')) bottom.onSuccess?.();
    },
    onFinish: () => {
      ctx.setRunning(null);
      events?.onFinish?.();
    },
  });
}

/**
 * useActionForm holds the form of an open action's modal: its state in
 * React Hook Form, its live fields and wizard steps sent with the action's
 * stack, and its submit as a run of the action. The form's errors come from
 * the bag "action:<id>" only.
 */
export function useActionForm(entry: ActionEntry) {
  const ctx = useActionsContext();
  const mount = entry.mount;
  if (!mount) throw new Error('Tungsten: useActionForm needs a mounted action.');
  const mounted = useCallback(() => ctx.stack.call(entry.key), [ctx.stack, entry.key]);
  const result = useSchemaForm({
    action: '',
    method: 'post',
    defaultValues: mount.data,
    nodes: mount.form,
    schema: mount.schema,
    errorBag: `action:${entry.action.id}`,
    patches: mount.patches,
    operation: mount.operation,
    mounted,
    send: (state, events) => runEntry(ctx, entry.key, state, events),
  });
  const { state } = result.context;
  const read = useRef(state);
  read.current = state;
  useEffect(() => ctx.stack.register(entry.key, () => read.current()), [ctx.stack, entry.key]);

  return result;
}

/**
 * useRunAction posts actions to the panel's action endpoint as an Inertia
 * visit, signed with the current page's signature, without a modal.
 * Prefer useActions, which handles modals, confirmations and outcomes.
 */
export function useRunAction() {
  const shared = useShared();
  const page = useWirePage();
  const [running, setRunning] = useState<string | null>(null);

  const run = (action: Node, options: RunActionOptions = {}) => {
    const body: ActionRun = {
      ...pageRef(page),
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
