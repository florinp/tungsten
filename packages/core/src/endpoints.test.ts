import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { OptionsSearch, uploadBody } from './endpoints.js';
import { addFile, moveFile, room } from './file-upload.js';
import type { OptionsResult } from './wire.gen.js';

describe('OptionsSearch', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('sends one request once typing pauses', async () => {
    const request = vi.fn(async (term: string): Promise<OptionsResult> => ({ options: [{ value: '1', label: term }], hasMore: false }));
    const states: unknown[] = [];
    const search = new OptionsSearch(request, (s) => states.push(s), 200);

    search.search('a');
    search.search('ad');
    search.search('ada');
    await vi.advanceTimersByTimeAsync(200);

    expect(request).toHaveBeenCalledTimes(1);
    expect(request.mock.calls[0]![0]).toBe('ada');
    expect(states.at(-1)).toEqual({ options: [{ value: '1', label: 'ada' }], hasMore: false, loading: false, failed: false });
  });

  it('drops an answer to an older search and aborts its request', async () => {
    const resolvers: ((r: OptionsResult) => void)[] = [];
    const signals: AbortSignal[] = [];
    const request = (_: string, signal: AbortSignal) => {
      signals.push(signal);
      return new Promise<OptionsResult>((resolve) => resolvers.push(resolve));
    };
    const states: { options: { label: string }[]; loading: boolean }[] = [];
    const search = new OptionsSearch(request, (s) => states.push(s), 0);

    search.search('old', true);
    search.search('new', true);
    resolvers[1]!({ options: [{ value: '2', label: 'new' }], hasMore: false });
    resolvers[0]!({ options: [{ value: '1', label: 'old' }], hasMore: false });
    await vi.runAllTimersAsync();

    expect(signals[0]!.aborted).toBe(true);
    expect(states.at(-1)!.options.map((o) => o.label)).toEqual(['new']);
  });

  it('reports a failed search', async () => {
    const states: { failed: boolean }[] = [];
    const search = new OptionsSearch(() => Promise.reject(new Error('down')), (s) => states.push(s), 0);

    search.search('x', true);
    await vi.runAllTimersAsync();

    expect(states.at(-1)!.failed).toBe(true);
  });
});

describe('uploadBody', () => {
  it('holds the request as JSON and the file', async () => {
    const body = uploadBody({ route: 'admin.posts.create', pageKey: '', signature: 's', schema: 'form', field: 'form.cover', state: { title: 'x' } }, new Blob(['png']), 'a.png');

    expect(JSON.parse(body.get('request') as string)).toMatchObject({ field: 'form.cover', state: { title: 'x' } });
    const file = body.get('file') as File;
    expect(file.name).toBe('a.png');
    expect(await file.text()).toBe('png');
  });
});

describe('file lists', () => {
  const a = { name: 'a', token: 't1' };
  const b = { name: 'b', path: 'x/b' };

  it('adds a file, or replaces the one file of a single upload', () => {
    expect(addFile([a], b, true)).toEqual([a, b]);
    expect(addFile([a], b, false)).toEqual([b]);
  });

  it('moves a file within bounds', () => {
    expect(moveFile([a, b], 0, 1)).toEqual([b, a]);
    expect(moveFile([a, b], 1, 2)).toEqual([a, b]);
  });

  it('counts the room left', () => {
    expect(room(5, 0, { multiple: false })).toBe(1);
    expect(room(1, 1, { multiple: true, maxFiles: 3 })).toBe(1);
    expect(room(3, 0, { multiple: true, maxFiles: 3 })).toBe(0);
    expect(room(9, 0, { multiple: true })).toBe(Infinity);
  });
});
