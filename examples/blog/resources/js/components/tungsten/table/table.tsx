import { useTable, type Node, type TextColumnProps } from '@tungsten-admin/core';
import { ArrowDownIcon, ArrowUpIcon, ChevronsUpDownIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { RecordActions } from '@/components/tungsten/table/record-actions';
import { selectRoot } from '@/components/tungsten/lib/slot';

/** DataTable renders a server-driven table: the rows arrive sorted, paginated and formatted. */
export function DataTable({ node }: { node: Node }) {
  const table = useTable(node);
  const columns = (node.children ?? []).map((column) => ({ node: column, props: column.props as TextColumnProps }));
  const actions = node.slots?.recordActions ?? [];
  const data = table.data;
  if (!data) return null;

  const { meta } = data;

  return (
    <div className="flex flex-col gap-4">
      <div className="overflow-hidden rounded-lg border" aria-busy={table.loading}>
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map(({ node: column, props }) => (
                <TableHead key={column.id}>
                  {props.sortable ? (
                    <Button variant="ghost" size="sm" className="-ml-2" onClick={() => table.sortBy(props.name)} aria-label={`Sort by ${props.label}`}>
                      {props.label}
                      <SortIcon direction={table.sortDirection(props.name)} />
                    </Button>
                  ) : (
                    props.label
                  )}
                </TableHead>
              ))}
              {actions.length > 0 && <TableHead className="w-0" />}
            </TableRow>
          </TableHeader>
          <TableBody>
            {data.rows.length === 0 ? (
              <TableRow>
                <TableCell colSpan={columns.length + 1} className="h-24 text-center text-muted-foreground">
                  {table.props.emptyHeading}
                </TableCell>
              </TableRow>
            ) : (
              data.rows.map((row) => (
                <TableRow key={row.key}>
                  {columns.map(({ node: column, props }) => (
                    <TableCell key={column.id}>{row.cells[props.name]?.text}</TableCell>
                  ))}
                  {actions.length > 0 && (
                    <TableCell>
                      <RecordActions actions={actions} row={row} tableId={table.props.tableId} />
                    </TableCell>
                  )}
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-4 text-sm text-muted-foreground">
        <p>{meta.total === 0 ? 'No results' : `Showing ${meta.from} to ${meta.to} of ${meta.total} results`}</p>
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <span>Per page</span>
            <Select
              {...selectRoot(table.props.perPageOptions.map((n) => ({ value: String(n), label: String(n) })))}
              value={String(meta.perPage)}
              onValueChange={(value: unknown) => table.setPerPage(Number(value))}
            >
              <SelectTrigger size="sm" aria-label="Rows per page">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {table.props.perPageOptions.map((n) => (
                  <SelectItem key={n} value={String(n)}>
                    {n}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {meta.lastPage > 1 && (
            <Pagination className="mx-0 w-auto">
              <PaginationContent>
                <PaginationItem>
                  <PaginationPrevious
                    href="#"
                    aria-disabled={meta.page <= 1}
                    className={meta.page <= 1 ? 'pointer-events-none opacity-50' : undefined}
                    onClick={(event) => {
                      event.preventDefault();
                      table.goToPage(meta.page - 1);
                    }}
                  />
                </PaginationItem>
                {pages(meta.page, meta.lastPage).map((page) => (
                  <PaginationItem key={page}>
                    <PaginationLink
                      href="#"
                      isActive={page === meta.page}
                      onClick={(event) => {
                        event.preventDefault();
                        table.goToPage(page);
                      }}
                    >
                      {page}
                    </PaginationLink>
                  </PaginationItem>
                ))}
                <PaginationItem>
                  <PaginationNext
                    href="#"
                    aria-disabled={meta.page >= meta.lastPage}
                    className={meta.page >= meta.lastPage ? 'pointer-events-none opacity-50' : undefined}
                    onClick={(event) => {
                      event.preventDefault();
                      table.goToPage(meta.page + 1);
                    }}
                  />
                </PaginationItem>
              </PaginationContent>
            </Pagination>
          )}
        </div>
      </div>
    </div>
  );
}

function SortIcon({ direction }: { direction: 'asc' | 'desc' | null }) {
  if (direction === 'asc') return <ArrowUpIcon />;
  if (direction === 'desc') return <ArrowDownIcon />;

  return <ChevronsUpDownIcon className="opacity-50" />;
}

/** pages lists up to five page numbers around the current page. */
function pages(current: number, last: number): number[] {
  const start = Math.max(1, Math.min(current - 2, last - 4));
  const end = Math.min(last, start + 4);

  return Array.from({ length: end - start + 1 }, (_, i) => start + i);
}
