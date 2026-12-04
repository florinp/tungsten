import { describe, expect, it } from 'vitest';
import {
  isFiltered,
  moveKey,
  pageNumbers,
  searchesColumn,
  tableLayout,
  prefixedQuery,
  reorderChange,
  matchingQuery,
  querySelection,
  nextSort,
  noSelection,
  pageSelection,
  selectAllMatching,
  selectedCount,
  selectPage,
  selectRow,
  sortDirection,
  tableQuery,
  toggleColumn,
  wireSelection,
  withoutIndicator,
} from './table.js';
import type { Node, TableState } from './wire.gen.js';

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

const empty: TableState = {
  group: '',
  reordering: false,
  sort: '',
  page: 1,
  perPage: 10,
  search: '',
  searchColumns: {},
  filters: {},
  tab: 'all',
  columns: [],
  hidden: [],
  indicators: [],
};
const defaults = { perPage: 10, tab: 'all' };

describe('tableQuery', () => {
  const state: TableState = { ...empty, sort: 'title', page: 3, perPage: 25 };

  it('keeps the current state and applies the change', () => {
    expect(tableQuery(state, { page: 4 }, defaults)).toBe('sort=title&page=4&per_page=25');
  });

  it('goes back to the first page when the matching records or their order change', () => {
    expect(tableQuery(state, { sort: '-title' }, defaults)).toBe('sort=-title&per_page=25');
    expect(tableQuery(state, { perPage: 50 }, defaults)).toBe('sort=title&per_page=50');
    expect(tableQuery(state, { search: 'go' }, defaults)).toBe('search=go&sort=title&per_page=25');
    expect(tableQuery(state, { tab: 'drafts' }, defaults)).toBe('tab=drafts&sort=title&per_page=25');
    expect(tableQuery(state, { filters: { featured: '1' } }, defaults)).toBe('filters[featured]=1&sort=title&per_page=25');
  });

  it('keeps the page when only columns change', () => {
    expect(tableQuery(state, { columns: ['body'] }, defaults)).toBe('sort=title&page=3&per_page=25&cols=body');
  });

  it('leaves defaults out of the URL', () => {
    expect(tableQuery(empty, {}, defaults)).toBe('');
  });

  it('sends page=1 for the default state of a persisted table', () => {
    expect(tableQuery(empty, {}, { ...defaults, persist: true })).toBe('page=1');
  });

  it('encodes every kind of filter state and column search', () => {
    const filters = {
      status: ['draft', 'published'],
      featured: false,
      created_at: { from: '2026-01-01', until: '' },
      words: { min: 3 },
      empty: '',
      none: null,
    };
    const query = tableQuery(empty, { filters, searchColumns: { body: 'a b&c' } }, defaults);
    expect(query).toBe(
      'search_cols[body]=a%20b%26c&filters[status][]=draft&filters[status][]=published&filters[featured]=0&filters[created_at][from]=2026-01-01&filters[words][min]=3',
    );
    expect(new URLSearchParams(query).get('search_cols[body]')).toBe('a b&c');
  });
});

describe('prefixedQuery', () => {
  it('replaces only the parameters under the prefix', () => {
    expect(prefixedQuery('?tab=x&comments_page=3&comments_search=old&tags_sort=name', 'comments_', 'search=new&sort=-body')).toBe(
      'tab=x&tags_sort=name&comments_search=new&comments_sort=-body',
    );
  });

  it('keeps brackets readable', () => {
    expect(prefixedQuery('', 'tags_', 'filters[kind][]=a')).toBe('tags_filters[kind][]=a');
  });
});

describe('matchingQuery', () => {
  it('keeps what decides which records match, and drops paging, order and columns', () => {
    const state = { ...empty, tab: 'drafts', search: 'go', page: 4, sort: 'title', perPage: 50, columns: ['body'], filters: { featured: '1' } };
    expect(matchingQuery(state, defaults)).toBe('tab=drafts&search=go&filters[featured]=1');
  });
});

describe('querySelection', () => {
  it('selects every matching record, in the table order', () => {
    const state = { ...empty, tab: 'drafts', search: 'go', page: 4, sort: '-title', perPage: 50, columns: ['body'], filters: { featured: '1' } };
    expect(querySelection(state, defaults)).toEqual({ all: true, except: [], query: 'tab=drafts&search=go&filters[featured]=1&sort=-title' });
  });
});

describe('toggleColumn', () => {
  it('records changes from the defaults only', () => {
    expect(toggleColumn([], 'body', true, true)).toEqual(['body']);
    expect(toggleColumn(['body'], 'body', false, true)).toEqual([]);
    expect(toggleColumn(['body'], 'status', false, false)).toEqual(['body', '-status']);
    expect(toggleColumn(['-status'], 'status', true, false)).toEqual([]);
  });
});

describe('withoutIndicator', () => {
  const filters = { status: ['draft'], range: { from: '2026-01-01', until: '2026-02-01' } };

  it('clears a whole filter', () => {
    expect(withoutIndicator(filters, { filter: 'status', label: '' })).toEqual({ range: filters.range });
  });

  it('clears one field of a filter, and the filter with its last field', () => {
    const once = withoutIndicator(filters, { filter: 'range', field: 'from', label: '' });
    expect(once).toEqual({ status: ['draft'], range: { until: '2026-02-01' } });
    expect(withoutIndicator(once, { filter: 'range', field: 'until', label: '' })).toEqual({ status: ['draft'] });
  });
});

describe('selection', () => {
  it('selects and deselects rows and pages', () => {
    let s = selectRow(noSelection, 'a', true);
    s = selectPage(s, ['a', 'b', 'c'], true);
    expect(s).toEqual({ all: false, keys: ['a', 'b', 'c'] });
    expect(pageSelection(s, ['a', 'b', 'c'])).toBe('all');
    s = selectRow(s, 'b', false);
    expect(pageSelection(s, ['a', 'b', 'c'])).toBe('some');
    expect(pageSelection(selectPage(s, ['a', 'c'], false), ['a', 'b', 'c'])).toBe('none');
    expect(selectedCount(s, 100)).toBe(2);
  });

  it('selects every matching record, leaving some out', () => {
    const s = selectRow(selectAllMatching(), 'b', false);
    expect(s).toEqual({ all: true, except: ['b'] });
    expect(selectedCount(s, 100)).toBe(99);
    expect(selectedCount(s, -1)).toBe(null);
    expect(pageSelection(s, ['a', 'b'])).toBe('some');
    expect(wireSelection(s, 'tab=drafts')).toEqual({ all: true, except: ['b'], query: 'tab=drafts' });
    expect(wireSelection({ all: false, keys: ['a'] }, 'x')).toEqual({ keys: ['a'] });
  });
});

describe('grouping and reordering', () => {
  const state: TableState = { group: '', reordering: false, sort: 'title', page: 2, perPage: 10, search: 'go', searchColumns: {}, filters: { status: 'draft' }, tab: 'all', columns: [], hidden: [], indicators: [] };
  const defaults = { perPage: 10, tab: 'all' };

  it('puts the group in the URL and leaves it out of the matching query', () => {
    expect(tableQuery(state, { group: '-status' }, defaults)).toBe('search=go&filters[status]=draft&sort=title&group=-status');
    expect(matchingQuery({ ...state, group: 'status', reordering: true }, defaults)).toBe('search=go&filters[status]=draft');
  });

  it('clears the search, filters, sort and group to reorder', () => {
    expect(tableQuery({ ...state, group: 'status' }, reorderChange(true), defaults)).toBe('reorder=1');
    expect(tableQuery({ ...state, group: '' }, reorderChange(true, 'status'), defaults)).toBe('group=none&reorder=1');
    expect(tableQuery({ ...state, search: '', filters: {}, sort: '', reordering: true }, reorderChange(false), defaults)).toBe('');
  });

  it('moves a dragged key', () => {
    expect(moveKey(['a', 'b', 'c'], 2, 0)).toEqual(['c', 'a', 'b']);
    expect(moveKey(['a', 'b', 'c'], 0, 5)).toEqual(['a', 'b', 'c']);
  });
});

describe('pageNumbers', () => {
  it('lists five pages around the current one', () => {
    expect(pageNumbers(5, 10)).toEqual([3, 4, 5, 6, 7]);
  });

  it('keeps to the first and last pages', () => {
    expect(pageNumbers(1, 10)).toEqual([1, 2, 3, 4, 5]);
    expect(pageNumbers(10, 10)).toEqual([6, 7, 8, 9, 10]);
    expect(pageNumbers(2, 3)).toEqual([1, 2, 3]);
    expect(pageNumbers(1, 1)).toEqual([1]);
  });
});

describe('isFiltered', () => {
  const base = { search: '', searchColumns: {}, indicators: [] } as unknown as TableState;

  it('is false without a search, a column search or a filter', () => {
    expect(isFiltered(base)).toBe(false);
    expect(isFiltered({ ...base, searchColumns: { title: '' } })).toBe(false);
  });

  it('is true for any of them', () => {
    expect(isFiltered({ ...base, search: 'go' })).toBe(true);
    expect(isFiltered({ ...base, searchColumns: { title: 'go' } })).toBe(true);
    expect(isFiltered({ ...base, indicators: [{ filter: 'status', label: 'Draft' }] })).toBe(true);
  });
});

describe('searchesColumn', () => {
  it('is true for columns searched on their own', () => {
    expect(searchesColumn({ searchable: 'individual' } as never)).toBe(true);
    expect(searchesColumn({ searchable: 'both' } as never)).toBe(true);
    expect(searchesColumn({ searchable: 'global' } as never)).toBe(false);
    expect(searchesColumn({} as never)).toBe(false);
  });
});

describe('tableLayout', () => {
  const column = (name: string, searchable?: string): Node => ({ id: name, type: 'column.text', props: { name, searchable } });
  const action: Node = { id: 'a', type: 'action', props: {} };
  const table = (selectable: boolean, slots: Record<string, Node[]>): Node => ({ id: 't', type: 'table', props: { selectable }, slots });

  it('counts the checkbox, the columns and the record actions', () => {
    const layout = tableLayout(table(true, { bulkActions: [action], recordActions: [action] }), [column('a'), column('b')], false);
    expect(layout).toEqual({ selectable: true, columnSearch: false, leading: 1, trailing: 1, span: 4 });
  });

  it('has no checkbox without bulk actions', () => {
    const layout = tableLayout(table(true, {}), [column('a')], false);
    expect(layout).toMatchObject({ selectable: false, leading: 0, trailing: 0, span: 1 });
  });

  it('puts the drag handle first while reordering, with or without the checkbox', () => {
    expect(tableLayout(table(false, {}), [column('a')], true)).toMatchObject({ leading: 1, span: 2 });
    expect(tableLayout(table(true, { bulkActions: [action] }), [column('a')], true)).toMatchObject({ selectable: true, leading: 1, span: 2 });
  });

  it('has a column search row when a shown column has its own search', () => {
    expect(tableLayout(table(false, {}), [column('a', 'global'), column('b', 'both')], false).columnSearch).toBe(true);
  });
});
