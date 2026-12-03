import type { TableState } from './wire.gen.js';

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

export interface TableChange {
  sort?: string;
  page?: number;
  perPage?: number;
}

/**
 * tableQuery is the URL query for the table state after change. Changing the
 * sort or page size returns to the first page, and default values are left
 * out so URLs stay short.
 */
export function tableQuery(state: TableState, change: TableChange, defaultPerPage: number): Record<string, string> {
  const resetsPage = change.sort !== undefined || change.perPage !== undefined;
  const sort = change.sort ?? state.sort;
  const page = change.page ?? (resetsPage ? 1 : state.page);
  const perPage = change.perPage ?? state.perPage;

  const query: Record<string, string> = {};
  if (sort) query.sort = sort;
  if (page > 1) query.page = String(page);
  if (perPage !== defaultPerPage) query.per_page = String(perPage);

  return query;
}
