import type { ColumnProps, FilterIndicator, Node, Selection as WireSelection, TableProps, TableState } from './wire.gen.js';

export type SortDirection = 'asc' | 'desc' | null;

/** nextSort is the sort after clicking column's header: ascending, descending, then none. */
export function nextSort(current: string, column: string): string {
  if (current === column) return `-${column}`;
  if (current === `-${column}`) return '';

  return column;
}

/** sortDirection reads how the sort orders column, or null when it doesn't. */
export function sortDirection(sort: string, column: string): SortDirection {
  if (sort === column) return 'asc';
  if (sort === `-${column}`) return 'desc';

  return null;
}

/** Filters are the table's filter states by filter name, as TableState has them. */
export type Filters = Record<string, unknown>;

export interface TableChange {
  sort?: string;
  page?: number;
  perPage?: number;
  search?: string;
  /** searchColumns replaces the per-column search terms. */
  searchColumns?: Record<string, string>;
  /** filters replaces the filter states. */
  filters?: Filters;
  tab?: string;
  /** columns replaces the column visibility changes, such as ["body", "-status"]. */
  columns?: string[];
  /**
   * group groups the rows by a group name, "-name" for descending groups;
   * "" goes back to the default and "none" turns a default group off.
   */
  group?: string;
  /** reordering shows the rows in their order column's order, to drag them. */
  reordering?: boolean;
}

export interface TableDefaults {
  perPage: number;
  /** The first tab's ID, which the URL leaves out. */
  tab?: string;
  /**
   * persist is set for a table that keeps its state in the session. The
   * server restores the saved state for a URL with no table parameters,
   * so the default state is sent as page=1.
   */
  persist?: boolean;
}

/**
 * tableQuery is the URL query string for the table state after change.
 * Anything that changes which records match, or their order, returns to the
 * first page. Default values are left out so URLs stay short.
 */
export function tableQuery(state: TableState, change: TableChange, defaults: TableDefaults): string {
  const { page: changedPage, columns, ...rest } = change;
  const resetsPage = Object.values(rest).some((v) => v !== undefined);
  const next: TableState = {
    ...state,
    ...Object.fromEntries(Object.entries(rest).filter(([, v]) => v !== undefined)),
    columns: columns ?? state.columns,
    page: changedPage ?? (resetsPage ? 1 : state.page),
  };
  const query = encodeQuery(stateParams(next, defaults));

  return query === '' && defaults.persist ? 'page=1' : query;
}

/**
 * stateParams lists the query parameters of a table state, in the format
 * the server parses: search_cols[name], filters[name], filters[name][] and
 * filters[name][field]. Empty values are left out.
 */
export function stateParams(state: TableState, defaults: TableDefaults): [string, string][] {
  const params: [string, string][] = [];
  if (state.tab && state.tab !== defaults.tab) params.push(['tab', state.tab]);
  if (state.search) params.push(['search', state.search]);
  for (const [column, term] of Object.entries(state.searchColumns ?? {})) {
    if (term) params.push([`search_cols[${column}]`, term]);
  }
  for (const [name, value] of Object.entries(state.filters ?? {})) {
    params.push(...filterParams(`filters[${name}]`, value));
  }
  if (state.sort) params.push(['sort', state.sort]);
  if (state.page > 1) params.push(['page', String(state.page)]);
  if (state.perPage !== defaults.perPage) params.push(['per_page', String(state.perPage)]);
  if (state.columns?.length) params.push(['cols', state.columns.join(',')]);
  if (state.group) params.push(['group', state.group]);
  if (state.reordering) params.push(['reorder', '1']);

  return params;
}

/**
 * reorderChange is the change that starts or stops reordering. The server
 * shows the rows in their order column's order and refuses a searched,
 * filtered, sorted or grouped view, so starting clears those; the tab
 * stays.
 */
export function reorderChange(reordering: boolean, defaultGroup?: string): TableChange {
  if (!reordering) return { reordering: false };

  return { reordering: true, search: '', searchColumns: {}, filters: {}, sort: '', group: defaultGroup ? 'none' : '' };
}

/**
 * moveKey returns keys with the key at from moved to to, as dropping a
 * dragged row does.
 */
export function moveKey(keys: string[], from: number, to: number): string[] {
  if (from === to || from < 0 || to < 0 || from >= keys.length || to >= keys.length) return keys;
  const next = [...keys];
  const [moved] = next.splice(from, 1);
  next.splice(to, 0, moved!);

  return next;
}

function filterParams(key: string, value: unknown): [string, string][] {
  if (value === null || value === undefined || value === '') return [];
  if (Array.isArray(value)) return value.filter((v) => v !== '' && v != null).map((v) => [`${key}[]`, String(v)]);
  if (typeof value === 'object') {
    return Object.entries(value as Record<string, unknown>).flatMap(([field, v]) => filterParams(`${key}[${field}]`, v));
  }
  if (typeof value === 'boolean') return [[key, value ? '1' : '0']];

  return [[key, String(value)]];
}

/** encodeQuery encodes params as a query string, keeping brackets readable. */
export function encodeQuery(params: [string, string][]): string {
  const encode = (s: string) => encodeURIComponent(s).replace(/%5B/g, '[').replace(/%5D/g, ']');

  return params.map(([k, v]) => `${encode(k)}=${encode(v)}`).join('&');
}

/**
 * prefixedQuery puts a table's query into the page's current query string
 * under prefix, as the tables of relation managers keep their state beside
 * the page's own parameters (ADR-006): the parameters that start with
 * prefix are replaced, and the others are kept.
 */
export function prefixedQuery(current: string, prefix: string, query: string): string {
  const kept = new URLSearchParams(current);
  const params: [string, string][] = [...kept.entries()].filter(([key]) => !key.startsWith(prefix));
  for (const [key, value] of new URLSearchParams(query)) params.push([prefix + key, value]);

  return encodeQuery(params);
}

/** matchingQuery is the query string of the records the state matches, whatever page or order. */
export function matchingQuery(state: TableState, defaults: TableDefaults): string {
  return encodeQuery(stateParams({ ...state, page: 1, sort: '', perPage: defaults.perPage, columns: [], group: '', reordering: false }, defaults));
}

/**
 * querySelection is the "all matching" selection a table header action that
 * sends the table's query runs on, such as an export: the matching query
 * with the table's sort, so the file lists the records in the order shown.
 */
export function querySelection(state: TableState, defaults: TableDefaults): WireSelection {
  return { all: true, except: [], query: encodeQuery(stateParams({ ...state, page: 1, perPage: defaults.perPage, columns: [], group: '', reordering: false }, defaults)) };
}

/**
 * toggleColumn returns the column visibility changes after showing or
 * hiding column. A change back to the column's default is dropped.
 */
export function toggleColumn(changes: string[], column: string, shown: boolean, hiddenByDefault: boolean): string[] {
  const rest = changes.filter((c) => c.replace(/^-/, '') !== column);
  if (shown === !hiddenByDefault) return rest;

  return [...rest, shown ? column : `-${column}`];
}

/** withoutIndicator returns the filters after removing what indicator shows. */
export function withoutIndicator(filters: Filters, indicator: FilterIndicator): Filters {
  const { [indicator.filter]: value, ...rest } = filters;
  if (!indicator.field || value === null || typeof value !== 'object' || Array.isArray(value)) return rest;
  const { [indicator.field]: _removed, ...fields } = value as Record<string, unknown>;

  return Object.values(fields).some((v) => v !== '' && v != null) ? { ...rest, [indicator.filter]: fields } : rest;
}

/**
 * TableSelection is the rows a bulk action runs on: some keys, or every
 * record the table's query matches except some.
 */
export type TableSelection = { all: false; keys: string[] } | { all: true; except: string[] };

export const noSelection: TableSelection = { all: false, keys: [] };

/** selectAllMatching selects every record the table's query matches. */
export function selectAllMatching(): TableSelection {
  return { all: true, except: [] };
}

export function isSelected(selection: TableSelection, key: string): boolean {
  return selection.all ? !selection.except.includes(key) : selection.keys.includes(key);
}

/** selectRow selects or deselects the row with key. */
export function selectRow(selection: TableSelection, key: string, selected: boolean): TableSelection {
  if (selection.all) {
    const except = selection.except.filter((k) => k !== key);
    return { all: true, except: selected ? except : [...except, key] };
  }
  const keys = selection.keys.filter((k) => k !== key);

  return { all: false, keys: selected ? [...keys, key] : keys };
}

/** selectPage selects or deselects every row on the page. */
export function selectPage(selection: TableSelection, keys: string[], selected: boolean): TableSelection {
  return keys.reduce((s, key) => selectRow(s, key, selected), selection);
}

/** pageSelection reports whether all, some or none of the page's rows are selected. */
export function pageSelection(selection: TableSelection, keys: string[]): 'all' | 'some' | 'none' {
  const count = keys.filter((k) => isSelected(selection, k)).length;
  if (count === 0) return 'none';

  return count === keys.length ? 'all' : 'some';
}

/**
 * selectedCount is how many records are selected. total is the number of
 * records the query matches, or -1 when the table doesn't count them; an
 * "all matching" selection then has no count.
 */
export function selectedCount(selection: TableSelection, total: number): number | null {
  if (!selection.all) return selection.keys.length;

  return total < 0 ? null : Math.max(0, total - selection.except.length);
}

/** wireSelection is the selection as the action endpoint reads it. */
export function wireSelection(selection: TableSelection, query: string): WireSelection {
  return selection.all ? { all: true, except: selection.except, query } : { keys: selection.keys };
}

/** isFiltered reports whether a search, a column search or a filter narrows the table's rows. */
export function isFiltered(state: TableState): boolean {
  return state.indicators.length > 0 || state.search !== '' || Object.values(state.searchColumns ?? {}).some(Boolean);
}

/** searchesColumn reports whether a column has its own search box. */
export function searchesColumn(column: ColumnProps): boolean {
  return column.searchable === 'individual' || column.searchable === 'both';
}

/** TableLayout is how many cells a table's rows have and where. */
export interface TableLayout {
  /** selectable reports whether rows have a checkbox: the table allows it and has bulk actions. */
  selectable: boolean;
  /** columnSearch reports whether a shown column has its own search box, in a second header row. */
  columnSearch: boolean;
  /** leading is the number of cells before the columns: the drag handle while reordering, else the checkbox. */
  leading: number;
  /** trailing is the number of cells after the columns: the record actions. */
  trailing: number;
  /** span is the number of cells in a row. */
  span: number;
}

/**
 * tableLayout is the layout of a table node's rows with columns shown.
 * Reordering replaces the checkbox with a drag handle.
 */
export function tableLayout(node: Node, columns: Node[], reordering: boolean): TableLayout {
  const selectable = Boolean((node.props as TableProps).selectable) && (node.slots?.bulkActions?.length ?? 0) > 0;
  const leading = reordering || selectable ? 1 : 0;
  const trailing = (node.slots?.recordActions?.length ?? 0) > 0 ? 1 : 0;

  return {
    selectable,
    columnSearch: columns.some((c) => searchesColumn(c.props as ColumnProps)),
    leading,
    trailing,
    span: leading + columns.length + trailing,
  };
}

/** pageNumbers lists up to five page numbers around the current page. */
export function pageNumbers(current: number, last: number): number[] {
  const start = Math.max(1, Math.min(current - 2, last - 4));
  const end = Math.min(last, start + 4);

  return Array.from({ length: end - start + 1 }, (_, i) => start + i);
}
