import { describe, expect, it } from 'vitest';
import { nextSort, sortDirection, tableQuery } from './table.js';

describe('nextSort', () => {
  it('cycles a column through ascending, descending and unsorted', () => {
    expect(nextSort('', 'title')).toBe('title');
    expect(nextSort('title', 'title')).toBe('-title');
    expect(nextSort('-title', 'title')).toBe('');
  });

  it('starts ascending when another column was sorted', () => {
    expect(nextSort('-status', 'title')).toBe('title');
  });
});

describe('sortDirection', () => {
  it('reads the direction of a column', () => {
    expect(sortDirection('title', 'title')).toBe('asc');
    expect(sortDirection('-title', 'title')).toBe('desc');
    expect(sortDirection('-status', 'title')).toBe(null);
  });
});

describe('tableQuery', () => {
  const state = { sort: 'title', page: 3, perPage: 25 };

  it('keeps the current state and applies the change', () => {
    expect(tableQuery(state, { page: 4 }, 10)).toEqual({ sort: 'title', page: '4', per_page: '25' });
  });

  it('goes back to the first page when the sort or page size changes', () => {
    expect(tableQuery(state, { sort: '-title' }, 10)).toEqual({ sort: '-title', per_page: '25' });
    expect(tableQuery(state, { perPage: 50 }, 10)).toEqual({ sort: 'title', per_page: '50' });
  });

  it('leaves defaults out of the URL', () => {
    expect(tableQuery({ sort: '', page: 1, perPage: 10 }, {}, 10)).toEqual({});
  });
});
