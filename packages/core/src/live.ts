import type { Live } from './wire.gen.js';

/**
 * LiveTrigger decides when a live field's changes go to the server
 * (ADR-002). Field components report focus, changes and blur; the trigger
 * calls send at the moments its mode allows.
 */
export interface LiveTrigger {
  /** focus records the value the field had when it got focus. */
  focus(value: unknown): void;
  change(value: unknown): void;
  blur(): void;
  dispose(): void;
}

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/**
 * createLiveTrigger returns the trigger for a field's Live settings:
 *
 *   - "change" sends every change;
 *   - "blur" sends once when the field loses focus with a value other than
 *     the one it last sent or had on focus, so typing a title then leaving
 *     the field is exactly one request;
 *   - "debounce" sends once changes stop for the debounce delay, and at once
 *     on blur when a send is pending.
 */
export function createLiveTrigger(live: Pick<Live, 'on'> & { debounce?: number }, send: () => void): LiveTrigger {
  let baseline: unknown = undefined;
  let hasBaseline = false;
  let current: unknown = undefined;
  let dirty = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const stop = () => {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  };
  const fire = () => {
    stop();
    dirty = false;
    baseline = current;
    hasBaseline = true;
    send();
  };

  return {
    focus(value) {
      if (!dirty) {
        baseline = value;
        hasBaseline = true;
      }
    },
    change(value) {
      current = value;
      switch (live.on) {
        case 'change':
          fire();
          return;
        case 'debounce':
          dirty = true;
          stop();
          timer = setTimeout(fire, live.debounce ?? 0);
          return;
        default:
          dirty = !hasBaseline || !same(current, baseline);
      }
    },
    blur() {
      if (live.on === 'change') return;
      if (live.on === 'debounce') {
        if (timer !== undefined) fire();
        return;
      }
      if (dirty) fire();
    },
    dispose: stop,
  };
}
