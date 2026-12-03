import { router } from '@inertiajs/react';
import { useState } from 'react';
import { useTableData } from './page.js';
import { nextSort, sortDirection, tableQuery, type SortDirection, type TableChange } from './table.js';
import type { Node, TableProps } from './wire.gen.js';

/**
 * useTable reads a table node's data and changes its state with partial
 * reloads of data.tables.<id> only. The state stays in the URL, so a reload
 * or a shared link shows the same rows (ADR-006).
 */
export function useTable(node: Node) {
  const props = node.props as TableProps;
  const data = useTableData(props.tableId);
  const [loading, setLoading] = useState(false);

  const visit = (change: TableChange) => {
    if (!data) return;
    router.get(window.location.pathname, tableQuery(data.state, change, props.perPageOptions[0] ?? 10), {
      only: [`data.tables.${props.tableId}`],
      preserveState: true,
      preserveScroll: true,
      replace: true,
      onStart: () => setLoading(true),
      onFinish: () => setLoading(false),
    });
  };

  return {
    props,
    data,
    loading,
    sortDirection: (column: string): SortDirection => sortDirection(data?.state.sort ?? '', column),
    sortBy: (column: string) => visit({ sort: nextSort(data?.state.sort ?? '', column) }),
    goToPage: (page: number) => visit({ page }),
    setPerPage: (perPage: number) => visit({ perPage }),
  };
}
