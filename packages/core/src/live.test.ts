import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createLiveTrigger } from './live.js';

describe('createLiveTrigger', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('on blur sends exactly one request per blur that changed the value', () => {
    const send = vi.fn();
    const live = createLiveTrigger({ on: 'blur' }, send);

    live.focus('');
    for (const value of ['H', 'He', 'Hel', 'Hell', 'Hello']) live.change(value);
    expect(send).not.toHaveBeenCalled();
    live.blur();
    expect(send).toHaveBeenCalledTimes(1);

    live.focus('Hello');
    live.blur();
    expect(send).toHaveBeenCalledTimes(1);

    live.focus('Hello');
    live.change('Hello!');
    live.change('Hello');
    live.blur();
    expect(send).toHaveBeenCalledTimes(1);

    live.change('Bye');
    live.blur();
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('on change sends every change', () => {
    const send = vi.fn();
    const live = createLiveTrigger({ on: 'change' }, send);
    live.change('a');
    live.change('b');
    live.blur();
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('debounced sends once the value settles, or at once on blur', () => {
    const send = vi.fn();
    const live = createLiveTrigger({ on: 'debounce', debounce: 300 }, send);
    live.change('a');
    vi.advanceTimersByTime(200);
    live.change('ab');
    vi.advanceTimersByTime(200);
    expect(send).not.toHaveBeenCalled();
    vi.advanceTimersByTime(100);
    expect(send).toHaveBeenCalledTimes(1);

    live.change('abc');
    live.blur();
    expect(send).toHaveBeenCalledTimes(2);
    vi.advanceTimersByTime(1000);
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('stops after dispose', () => {
    const send = vi.fn();
    const live = createLiveTrigger({ on: 'debounce', debounce: 100 }, send);
    live.change('a');
    live.dispose();
    vi.advanceTimersByTime(500);
    expect(send).not.toHaveBeenCalled();
  });
});
