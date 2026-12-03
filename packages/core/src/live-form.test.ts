import { describe, expect, it, vi } from 'vitest';
import { LiveForm } from './live-form.js';
import type { EvalResult } from './wire.gen.js';

function deferred() {
  let resolve!: (r: EvalResult) => void;
  const promise = new Promise<EvalResult>((r) => (resolve = r));
  return { promise, resolve };
}

function setup() {
  const requests: ReturnType<typeof deferred>[] = [];
  const set = vi.fn();
  const patch = vi.fn();
  const live = new LiveForm({
    page: { route: 'admin.posts.create', pageKey: '', signature: 'sig' },
    schema: 'form',
    state: () => ({ title: 'x' }),
    request: () => {
      const d = deferred();
      requests.push(d);
      return d.promise;
    },
    set,
    patch,
  });
  return { live, requests, set, patch };
}

describe('LiveForm', () => {
  it('applies values and patches', async () => {
    const { live, requests, set, patch } = setup();
    const done = live.changed('title');
    expect(live.busy).toBe(true);
    requests[0]!.resolve({ set: { slug: 'x' }, patch: [{ id: 'form.city', type: 'field.select', props: {} }] });
    await done;
    expect(set).toHaveBeenCalledWith('slug', 'x');
    expect(patch).toHaveBeenCalledWith([{ id: 'form.city', type: 'field.select', props: {} }]);
    expect(live.busy).toBe(false);
  });

  it('drops an answer older than one already applied', async () => {
    const { live, requests, set } = setup();
    const first = live.changed('title');
    const second = live.changed('title');
    requests[1]!.resolve({ set: { slug: 'new' }, patch: [] });
    await second;
    requests[0]!.resolve({ set: { slug: 'old' }, patch: [] });
    await first;
    expect(set.mock.calls).toEqual([['slug', 'new']]);
  });

  it('keeps a value the user edited after the request left', async () => {
    const { live, requests, set } = setup();
    const done = live.changed('title');
    live.edited('slug');
    requests[0]!.resolve({ set: { slug: 'computed', summary: 's' }, patch: [] });
    await done;
    expect(set.mock.calls).toEqual([['summary', 's']]);
  });

  it('applies a value the user edited before the request left', async () => {
    const { live, requests, set } = setup();
    live.edited('slug');
    const done = live.changed('title');
    requests[0]!.resolve({ set: { slug: 'computed' }, patch: [] });
    await done;
    expect(set).toHaveBeenCalledWith('slug', 'computed');
  });
});
