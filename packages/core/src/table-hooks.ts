import { router, usePoll } from '@inertiajs/react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { createLiveTrigger } from './live.js';
import { postJSON } from './http.js';
import { useAdminPage, useTableData } from './page.js';
import {
  isSelected,
  matchingQuery,
  nextSort,
  noSelection,
  pageSelection,
  prefixedQuery,
  querySelection,
  reorderChange,
  selectAllMatching,
  selectedCount,
  selectPage,
  selectRow,
  sortDirection,
  tableQuery,
  toggleColumn,
  wireSelection,
  withoutIndicator,
  type Filters,
  type SortDirection,
  type TableChange,
  type TableDefaults,
  type TableSelection,
} from './table.js';
import type { ActionProps, ColumnProps, FilterIndicator, Node, ReorderRequest, Selection, TableProps } from './wire.gen.js';

/**
 * useTable reads a table node's data and changes its state with partial
 * reloads of data.tables.<id> only, with the props the table names in
 * reloads (header widgets it is exposed to). The state stays in the URL, so a reload
 * or a shared link shows the same rows (ADR-006). A table with a poll
 * interval reloads its rows on that interval.
 */
export function useTable(node: Node) {
  const props = node.props as TableProps;
  const data = useTableData(props.tableId);
  const page = useAdminPage().props;
  const tabCounts = page.data?.tabs?.[props.tableId];
  const [loading, setLoading] = useState(false);
  const only = [`data.tables.${props.tableId}`, ...(props.reloads ?? [])];
  const defaults: TableDefaults = { perPage: props.perPageOptions[0] ?? 10, tab: props.tabs?.[0]?.id, persist: props.persist };
  const state = data?.state;

  usePoll(props.pollMs ?? 0, { only }, { autoStart: Boolean(props.pollMs) });

  const visit = (change: TableChange) => {
    if (!state) return;
    let query = tableQuery(state, change, defaults);
    if (props.paramPrefix) query = prefixedQuery(window.location.search, props.paramPrefix, query);
    router.get(`${window.location.pathname}${query ? `?${query}` : ''}`, {}, {
      only,
      preserveState: true,
      preserveScroll: true,
      replace: true,
      onStart: () => setLoading(true),
      onFinish: () => setLoading(false),
    });
  };

  const filters: Filters = state?.filters ?? {};
  const columns = (node.children ?? []).map((c) => c.props as ColumnProps);

  return {
    props,
    data,
    loading,
    /** The record counts of the tabs that show one, once they have loaded. */
    tabCounts,
    /** The columns the table shows. */
    visibleColumns: (node.children ?? []).filter((c) => !state?.hidden.includes((c.props as ColumnProps).name)),
    /** The columns the user can show or hide. */
    toggleableColumns: columns.filter((c) => c.toggleable),
    isHidden: (column: string) => state?.hidden.includes(column) ?? false,
    /** matchingQuery is the query string of every record the table matches. */
    matchingQuery: () => (state ? matchingQuery(state, defaults) : ''),
    /**
     * headerActionSelection is what a header action runs on: the table's
     * query, for one that sends it, such as an export; else nothing.
     */
    headerActionSelection: (action: Node): Selection | undefined =>
      (action.props as ActionProps).tableQuery && state ? querySelection(state, defaults) : undefined,
    sortDirection: (column: string): SortDirection => sortDirection(state?.sort ?? '', column),
    sortBy: (column: string) => visit({ sort: nextSort(state?.sort ?? '', column) }),
    goToPage: (page: number) => visit({ page }),
    setPerPage: (perPage: number) => visit({ perPage }),
    search: (term: string) => visit({ search: term }),
    searchColumn: (column: string, term: string) => visit({ searchColumns: { ...state?.searchColumns, [column]: term } }),
    setTab: (tab: string) => visit({ tab }),
    setFilters: (next: Filters) => visit({ filters: next }),
    setFilter: (name: string, value: unknown) => visit({ filters: { ...filters, [name]: value } }),
    removeIndicator: (indicator: FilterIndicator) => visit({ filters: withoutIndicator(filters, indicator) }),
    resetFilters: () => visit({ filters: {} }),
    clearSearchAndFilters: () => visit({ filters: {}, search: '', searchColumns: {} }),
    toggleColumn: (column: ColumnProps, shown: boolean) =>
      visit({ columns: toggleColumn(state?.columns ?? [], column.name, shown, column.hiddenByDefault ?? false) }),
    /** group is the active group name, "-name" when descending, or "". */
    group: state?.group ?? '',
    setGroup: (group: string) => visit({ group }),
    /** reordering reports whether the rows show in their order column's order, to drag. */
    reordering: state?.reordering ?? false,
    setReordering: (on: boolean) => visit(reorderChange(on, props.defaultGroup)),
    /**
     * reorder saves the page's rows in a new order, then reloads them. It
     * resolves false when the server refused the order.
     */
    reorder: async (keys: string[]): Promise<boolean> => {
      if (!state) return false;
      const body: ReorderRequest = {
        route: page.page.route,
        pageKey: page.page.recordKey ?? '',
        signature: page.page.signature,
        table: props.tableId,
        query: matchingQuery(state, defaults),
        keys,
      };
      const res = await postJSON<unknown>(`${page.tungsten.panel.path}/-/reorder`, body);
      router.reload({ only });
      return res.status < 300;
    },
  };
}

export type TableHandle = ReturnType<typeof useTable>;

/**
 * useTableSelection holds the rows selected for bulk actions. Selecting
 * "all matching" covers every record the table's query matches, on every
 * page. A change to the search, filters or tab clears the selection, since
 * it was made for other records.
 */
export function useTableSelection(table: TableHandle) {
  const [selection, setSelection] = useState<TableSelection>(noSelection);
  const query = table.matchingQuery();
  const keys = useMemo(() => table.data?.rows.map((r) => r.key) ?? [], [table.data]);

  useEffect(() => setSelection(noSelection), [query]);

  return {
    selection,
    isSelected: (key: string) => isSelected(selection, key),
    selectRow: (key: string, selected: boolean) => setSelection((s) => selectRow(s, key, selected)),
    selectPage: (selected: boolean) => setSelection((s) => selectPage(s, keys, selected)),
    selectAllMatching: () => setSelection(selectAllMatching()),
    clear: () => setSelection(noSelection),
    /** page reports whether all, some or none of the page's rows are selected. */
    page: pageSelection(selection, keys),
    /** count is how many records are selected, or null when the table doesn't count them. */
    count: selectedCount(selection, table.data?.meta.total ?? 0),
    /** empty reports whether nothing is selected. */
    empty: selection.all ? false : selection.keys.length === 0,
    /** wire is the selection as a bulk action's run sends it. */
    wire: (): Selection => wireSelection(selection, query),
  };
}

/**
 * useSearchTerm holds what the user types into a table search box. It calls
 * onSearch once typing pauses for delay milliseconds, with a term other than
 * value, and follows value when the table's state changes it, which also
 * drops a search still waiting to be sent.
 */
export function useSearchTerm(value: string, onSearch: (term: string) => void, delay = 400): [string, (term: string) => void] {
  const [term, setTerm] = useState(value);
  // The trigger outlives renders, so it reads the latest values from here.
  const latest = useRef({ term: value, value, onSearch });
  latest.current.value = value;
  latest.current.onSearch = onSearch;
  const trigger = useMemo(
    () =>
      createLiveTrigger({ on: 'debounce', debounce: delay }, () => {
        const { term, value, onSearch } = latest.current;
        if (term !== value) onSearch(term);
      }),
    [delay],
  );
  useEffect(() => trigger.dispose, [trigger]);
  useEffect(() => {
    trigger.dispose();
    latest.current.term = value;
    setTerm(value);
  }, [value, trigger]);
  const change = useCallback(
    (next: string) => {
      latest.current.term = next;
      setTerm(next);
      trigger.change(next);
    },
    [trigger],
  );

  return [term, change];
}
