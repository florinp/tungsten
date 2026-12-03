import { FLASH_KEY } from './notifications.js';
import type { State } from './paths.js';
import type { ActionCall, ActionOutcome, ActionProps, Flash, MountResult, Node, Selection } from './wire.gen.js';

/** ActionEntry is one action on the stack: an open modal or confirmation. */
export interface ActionEntry {
  /** A key unique for the stack's life. */
  key: number;
  /** The action's node. Its ID names it to the server. */
  action: Node;
  /** The record a record action runs on. */
  recordKey?: string;
  /** The records a bulk action runs on. */
  selection?: Selection;
  /** Props to reload after a run, such as ["data.tables.main"]; all when unset. */
  only?: string[];
  /** Called after the action succeeded, such as to clear a selection. */
  onSuccess?: () => void;
  /** "mounting" while the server fills a modal form, then "ready", or "failed". */
  status: 'mounting' | 'ready' | 'failed';
  /** The modal's form, once mounted. */
  mount?: MountResult;
  /** Why mounting failed. */
  message?: string;
}

export type NewEntry = Omit<ActionEntry, 'key' | 'status'>;

/**
 * ActionStack holds the open action modals, bottom first (ADR-007). Each
 * modal form registers a function that reads its state, so a nested action
 * sends its parents' state to the server, which hands it to the handler as
 * c.Parent.Data.
 */
export class ActionStack {
  private entries: ActionEntry[] = [];
  private listeners = new Set<() => void>();
  private states = new Map<number, () => State>();
  private next = 1;

  /** snapshot returns the entries, bottom first. It changes identity on every change. */
  snapshot = (): ActionEntry[] => this.entries;

  subscribe = (fn: () => void): (() => void) => {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  };

  /** push opens an action on top of the stack and returns its key. */
  push(entry: NewEntry): number {
    const key = this.next++;
    const props = entry.action.props as ActionProps;
    this.set([...this.entries, { ...entry, key, status: props.modal ? 'mounting' : 'ready' }]);
    return key;
  }

  /** update changes the entry with key, if it is still open. */
  update(key: number, change: Partial<ActionEntry>): void {
    if (!this.entries.some((e) => e.key === key)) return;
    this.set(this.entries.map((e) => (e.key === key ? { ...e, ...change } : e)));
  }

  /** get returns the open entry with key. */
  get(key: number): ActionEntry | undefined {
    return this.entries.find((e) => e.key === key);
  }

  /** close closes the entry with key and every entry above it. */
  close(key: number): void {
    const index = this.entries.findIndex((e) => e.key === key);
    if (index < 0) return;
    this.entries.slice(index).forEach((e) => this.states.delete(e.key));
    this.set(this.entries.slice(0, index));
  }

  /** clear closes every entry. */
  clear(): void {
    if (this.entries.length === 0) return;
    this.states.clear();
    this.set([]);
  }

  /** register makes state read the form state of the entry with key; it returns an unregister function. */
  register(key: number, state: () => State): () => void {
    this.states.set(key, state);
    return () => {
      if (this.states.get(key) === state) this.states.delete(key);
    };
  }

  /** call names the entry with key to the server, with the entries under it and their state. */
  call(key: number): ActionCall {
    return actionCall(this.entries, key, (e) => this.states.get(e.key)?.() ?? {});
  }

  private set(entries: ActionEntry[]) {
    this.entries = entries;
    this.listeners.forEach((fn) => fn());
  }
}

/**
 * actionCall names the entry with key: its ID, the bottom entry's record or
 * selection, and every entry under it with its form state, bottom first.
 */
export function actionCall(entries: ActionEntry[], key: number, stateOf: (entry: ActionEntry) => State): ActionCall {
  const index = entries.findIndex((e) => e.key === key);
  if (index < 0) throw new Error(`Tungsten: no action with key ${key} is open.`);
  const bottom = entries[0]!;
  const call: ActionCall = { action: entries[index]!.action.id, recordKey: bottom.recordKey ?? '' };
  if (bottom.selection) call.selection = bottom.selection;
  if (index > 0) call.stack = entries.slice(0, index).map((e) => ({ action: e.action.id, data: stateOf(e) }));

  return call;
}

/** outcomeIn reads an action run's outcome from Inertia flash data. */
export function outcomeIn(flash: unknown): ActionOutcome | undefined {
  if (!flash || typeof flash !== 'object') return undefined;
  const entry = (flash as Record<string, unknown>)[FLASH_KEY] as Flash | undefined;

  return entry?.action ?? undefined;
}

/**
 * remainingAfter returns how many entries stay open after the entry at
 * index ran with outcome: success and cancelled close it (success with
 * cancelParents closes them all); halted and failed keep it open. A run
 * that flashed no outcome for it, such as one that redirected away, closes it.
 */
export function remainingAfter(index: number, id: string, outcome: ActionOutcome | undefined): number {
  if (!outcome || outcome.action !== id) return index;
  switch (outcome.status) {
    case 'success':
      return outcome.cancelParents ? 0 : index;
    case 'cancelled':
      return index;
    default:
      return index + 1;
  }
}

/** deepLinkIn reads a deep link from a URL's query string: ?action=<id>&record=<key>. */
export function deepLinkIn(search: string): { action: string; record?: string } | undefined {
  const params = new URLSearchParams(search);
  const action = params.get('action');
  if (!action) return undefined;
  const record = params.get('record');

  return record ? { action, record } : { action };
}

/** withDeepLink returns href with a deep link to the action with id, or without one when id is undefined. */
export function withDeepLink(href: string, id?: string, record?: string): string {
  const url = new URL(href);
  url.searchParams.delete('action');
  url.searchParams.delete('record');
  if (id) {
    url.searchParams.set('action', id);
    if (record) url.searchParams.set('record', record);
  }

  return url.pathname + url.search + url.hash;
}

/** findAction returns the action node with id in nodes, their children or their slots. */
export function findAction(nodes: Node[] | undefined, id: string): { node: Node; slot?: string } | undefined {
  for (const node of nodes ?? []) {
    if (node.type === 'action' && node.id === id) return { node };
    const inChildren = findAction(node.children, id);
    if (inChildren) return inChildren;
    for (const [slot, slotted] of Object.entries(node.slots ?? {})) {
      const found = findAction(slotted, id);
      if (found) return { node: found.node, slot: found.slot ?? slot };
    }
  }

  return undefined;
}
