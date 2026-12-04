// @vitest-environment jsdom
import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useSearchTerm } from './table-hooks.js';

vi.mock('@inertiajs/react', () => ({ router: {}, usePoll: () => undefined, usePage: () => ({ props: {} }) }));

describe('useSearchTerm', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('searches once typing pauses, with the last term', () => {
    const onSearch = vi.fn();
    const { result } = renderHook(() => useSearchTerm('', onSearch));

    act(() => result.current[1]('g'));
    act(() => vi.advanceTimersByTime(200));
    act(() => result.current[1]('go'));
    expect(result.current[0]).toBe('go');
    act(() => vi.advanceTimersByTime(399));
    expect(onSearch).not.toHaveBeenCalled();
    act(() => vi.advanceTimersByTime(1));
    expect(onSearch).toHaveBeenCalledExactlyOnceWith('go');
  });

  it("doesn't search for the term the table already has", () => {
    const onSearch = vi.fn();
    const { result } = renderHook(() => useSearchTerm('go', onSearch));

    act(() => result.current[1]('gox'));
    act(() => result.current[1]('go'));
    act(() => vi.advanceTimersByTime(400));
    expect(onSearch).not.toHaveBeenCalled();
  });

  it('follows the table and drops a pending search when the table changes the term', () => {
    const onSearch = vi.fn();
    const { result, rerender } = renderHook(({ value }) => useSearchTerm(value, onSearch), { initialProps: { value: 'go' } });

    act(() => result.current[1]('gopher'));
    rerender({ value: '' });
    expect(result.current[0]).toBe('');
    act(() => vi.advanceTimersByTime(400));
    expect(onSearch).not.toHaveBeenCalled();
  });
});
