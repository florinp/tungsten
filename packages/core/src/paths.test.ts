import { describe, expect, it } from 'vitest';
import { concretePath, getPath, setPath, templatePath } from './paths.js';

describe('paths', () => {
  it('reads nested objects and lists', () => {
    expect(getPath({ items: [{ name: 'a' }, { name: 'b' }] }, 'items.1.name')).toBe('b');
    expect(getPath({ items: [] }, 'items.0.name')).toBeUndefined();
  });

  it('writes without changing the original', () => {
    const state = { items: [{ name: 'a' }], title: 'x' };
    const next = setPath(state, 'items.0.name', 'b');
    expect(next).toEqual({ items: [{ name: 'b' }], title: 'x' });
    expect(state.items[0]!.name).toBe('a');
    expect(setPath({}, 'address.city', 'Oslo')).toEqual({ address: { city: 'Oslo' } });
  });

  it('fills template paths from a scope', () => {
    expect(concretePath('items.*.name', 'items.2')).toBe('items.2.name');
    expect(concretePath('items.*.tags.*', 'items.2.tags.0')).toBe('items.2.tags.0');
    expect(concretePath('title', 'items.2')).toBe('title');
    expect(templatePath('items.2.tags.0')).toBe('items.*.tags.*');
  });
});
