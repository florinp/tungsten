import {
  HookSlot,
  TableFiltersProvider,
  useRegistry,
  useTable,
  useTableFilters,
  useTableSelection,
  useT,
  type ActionProps,
  type ColumnProps,
  type Node,
  type Row,
  type TableHandle,
  type TableMeta,
} from '@tungsten-admin/core';
import { ArrowDownIcon, ArrowUpIcon, ChevronsUpDownIcon, Columns3Icon, FilterIcon, SearchIcon, XIcon } from 'lucide-react';
import { useEffect, useState, type CSSProperties, type ReactNode } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Input } from '@/components/ui/input';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group';
import {
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Icon } from '@/components/tungsten/lib/icons';
import { checkedProps, indeterminateProps, selectRoot, slot, tabsProps } from '@/components/tungsten/lib/slot';
import { ActionButton } from '@/components/tungsten/actions/action-button';
import { RecordActions } from '@/components/tungsten/table/record-actions';
import { cn } from '@/lib/utils';

// Written out in full so Tailwind finds them.
const shownFrom: Record<string, string> = {
  sm: 'hidden sm:table-cell',
  md: 'hidden md:table-cell',
  lg: 'hidden lg:table-cell',
  xl: 'hidden xl:table-cell',
  '2xl': 'hidden 2xl:table-cell',
};
const aligned: Record<string, string> = { center: 'text-center', end: 'text-end' };

function columnClasses(props: ColumnProps): string {
  return cn(props.visibleFrom && shownFrom[props.visibleFrom], props.align && aligned[props.align], props.wrap && 'whitespace-normal');
}

function columnStyle(props: ColumnProps): CSSProperties | undefined {
  return props.width ? { width: props.width } : undefined;
}

/**
 * TableParts is what the table's opt-in items draw with: grouping, summaries
 * and reordering (laravel tungsten:install --with table-grouping, ...). They
 * render rows with the table's own cells, so a row looks the same in every
 * mode.
 */
export interface TableParts {
  table: TableHandle;
  /** columns are the visible columns. */
  columns: Node[];
  /** span is the number of cells in a row. */
  span: number;
  /** leading is the number of cells before the columns, such as the checkbox. */
  leading: number;
  /** trailing is the number of cells after the columns: the record actions. */
  trailing: number;
  /** cells are a row's cells, without the row element. */
  cells: (row: Row) => ReactNode;
  /** row is a row with its cells, as the table draws it. */
  row: (row: Row) => ReactNode;
}

/** Part is the props of a table part an opt-in item renders. */
export interface PartProps {
  node: Node;
  parts: TableParts;
}

/**
 * DataTable renders a server-driven table. The rows arrive sorted,
 * filtered, paginated and formatted; the table's state lives in the URL.
 */
export function DataTable({ node }: { node: Node }) {
  const table = useTable(node);
  const selection = useTableSelection(table);
  const filters = useTableFilters(table, node);
  const registry = useRegistry();
  const t = useT();
  const data = table.data;
  if (!data) return null;

  const { props } = table;
  const columns = table.visibleColumns;
  const recordActions = node.slots?.recordActions ?? [];
  const headerActions = node.slots?.headerActions ?? [];
  const bulkActions = node.slots?.bulkActions ?? [];
  const selectable = props.selectable && bulkActions.length > 0;
  const columnSearch = columns.some((c) => ['individual', 'both'].includes((c.props as ColumnProps).searchable ?? ''));
  const span = columns.length + (selectable ? 1 : 0) + (recordActions.length > 0 ? 1 : 0);
  const keys = data.rows.map((r) => r.key);
  const filtered = data.state.indicators.length > 0 || data.state.search !== '' || Object.values(data.state.searchColumns ?? {}).some(Boolean);
  const reload = [`data.tables.${props.tableId}`, `data.tabs.${props.tableId}`];
  // Grouping, summaries and reordering come in opt-in items; without them
  // the table draws plain rows.
  const part = (type: string) => registry.resolve({ id: `${node.id}.${type}`, type });
  const GroupSelector = props.groups?.length ? part('table.group-selector') : undefined;
  const Groups = data.groups?.length ? part('table.groups') : undefined;
  const Summaries = data.summaries ? part('table.summaries') : undefined;
  const ReorderToggle = props.reorderable ? part('table.reorder-toggle') : undefined;
  const Reorder = data.state.reordering ? part('table.reorder') : undefined;
  const cells = (row: Row) => (
    <>
      {selectable && !Reorder && (
        <TableCell>
          <Checkbox aria-label={t('tables.selection.row')} {...checkedProps(selection.isSelected(row.key), (checked) => selection.selectRow(row.key, checked))} />
        </TableCell>
      )}
      {columns.map((column) => {
        const c = column.props as ColumnProps;
        const Cell = registry.resolve(column);
        return (
          <TableCell key={column.id} className={columnClasses(c)} style={columnStyle(c)}>
            {Cell ? <Cell node={column} cell={row.cells[c.name]} /> : row.cells[c.name]?.text}
          </TableCell>
        );
      })}
      {recordActions.length > 0 && (
        <TableCell>
          <RecordActions actions={recordActions} row={row} tableId={props.tableId} />
        </TableCell>
      )}
    </>
  );
  const parts: TableParts = {
    table,
    columns,
    span: Reorder ? span + 1 - (selectable ? 1 : 0) : span,
    leading: Reorder ? 1 : selectable ? 1 : 0,
    trailing: recordActions.length > 0 ? 1 : 0,
    cells,
    row: (row) => (
      <TableRow key={row.key} data-state={selection.isSelected(row.key) ? 'selected' : undefined}>
        {cells(row)}
      </TableRow>
    ),
  };

  return (
    <div className="flex flex-col gap-4">
      {props.tabs && props.tabs.length > 1 && (
        <Tabs {...tabsProps(data.state.tab ?? props.tabs[0]!.id, table.setTab)}>
          <TabsList>
            {props.tabs.map((tab) => (
              <TabsTrigger key={tab.id} value={tab.id}>
                <Icon name={tab.icon} />
                {tab.label}
                {tab.badge && table.tabCounts?.[tab.id] !== undefined && <Badge variant="secondary">{table.tabCounts[tab.id]}</Badge>}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <HookSlot name="table.toolbar.start" />
        {props.searchable && <SearchInput value={data.state.search} onSearch={table.search} />}
        {filters.nodes.length > 0 && (
          <TableFiltersProvider value={filters}>
            <FiltersPopover nodes={filters.nodes} active={filters.active} onApply={filters.apply} onReset={filters.reset} />
          </TableFiltersProvider>
        )}
        {table.toggleableColumns.length > 0 && <ColumnsMenu table={table} />}
        {GroupSelector && !Reorder && <GroupSelector node={node} parts={parts} />}
        {ReorderToggle && <ReorderToggle node={node} parts={parts} />}
        <HookSlot name="table.toolbar.end" />
        {headerActions.length > 0 && (
          <div className="ms-auto flex items-center gap-2">
            {headerActions.map((action) => (
              <ActionButton key={action.id} action={action} variant="outline" options={{ only: reload, selection: table.headerActionSelection(action) }} />
            ))}
          </div>
        )}
      </div>

      {data.state.indicators.length > 0 && (
        <div className="flex flex-wrap items-center gap-2" aria-label={t('tables.filters.active')}>
          {data.state.indicators.map((indicator) => (
            <Badge key={`${indicator.filter}.${indicator.field ?? ''}`} variant="secondary" className="gap-1 pe-1">
              {indicator.label}
              <button type="button" className="rounded-sm opacity-70 hover:opacity-100" aria-label={t('tables.filters.remove-indicator', { label: indicator.label })} onClick={() => table.removeIndicator(indicator)}>
                <XIcon className="size-3" />
              </button>
            </Badge>
          ))}
          <Button variant="ghost" size="sm" onClick={table.resetFilters}>
            {t('tables.filters.reset')}
          </Button>
        </div>
      )}

      {selectable && !selection.empty && (
        <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/50 px-3 py-2 text-sm" role="region" aria-label={t('tables.selection.label')}>
          <span className="font-medium">{selection.count === null ? t('tables.selection.all-matching-selected') : t.choice('tables.selection.count', selection.count)}</span>
          {!selection.selection.all && selection.page === 'all' && (data.meta.hasMore || data.meta.total > data.rows.length) && (
            <Button variant="link" size="sm" onClick={selection.selectAllMatching}>
              {data.meta.total > 0 ? t('tables.selection.all-matching', { total: data.meta.total }) : t('tables.selection.all-matching-unknown')}
            </Button>
          )}
          <Button variant="ghost" size="sm" onClick={selection.clear}>
            {t('tables.selection.clear')}
          </Button>
          <div className="ms-auto flex items-center gap-2">
            {bulkActions.map((action) => (
              <ActionButton
                key={action.id}
                action={action}
                variant="outline"
                options={{
                  selection: selection.wire(),
                  only: reload,
                  onSuccess: () => (action.props as ActionProps).deselectAfter && selection.clear(),
                }}
              />
            ))}
          </div>
        </div>
      )}

      <div className="overflow-hidden rounded-lg border" aria-busy={table.loading}>
        <Table>
          <TableHeader>
            <TableRow>
              {Reorder && <TableHead className="w-0" />}
              {selectable && !Reorder && (
                <TableHead className="w-0">
                  <Checkbox aria-label={t('tables.selection.all-page')} disabled={keys.length === 0} {...indeterminateProps(selection.page, selection.selectPage)} />
                </TableHead>
              )}
              {columns.map((column) => {
                const c = column.props as ColumnProps;
                return (
                  <TableHead key={column.id} className={columnClasses(c)} style={columnStyle(c)}>
                    {c.sortable ? (
                      <Button variant="ghost" size="sm" className={cn(c.align === 'end' ? '-me-2' : '-ms-2')} onClick={() => table.sortBy(c.name)} aria-label={t('tables.sort-by', { label: c.label })}>
                        {c.label}
                        <SortIcon direction={table.sortDirection(c.name)} />
                      </Button>
                    ) : (
                      c.label
                    )}
                  </TableHead>
                );
              })}
              {recordActions.length > 0 && <TableHead className="w-0" />}
            </TableRow>
            {columnSearch && (
              <TableRow className="hover:bg-transparent">
                {(selectable || Reorder) && <TableHead />}
                {columns.map((column) => {
                  const c = column.props as ColumnProps;
                  return (
                    <TableHead key={column.id} className={cn(columnClasses(c), 'py-2')}>
                      {(c.searchable === 'individual' || c.searchable === 'both') && (
                        <ColumnSearch label={c.label} value={data.state.searchColumns?.[c.name] ?? ''} onSearch={(term) => table.searchColumn(c.name, term)} />
                      )}
                    </TableHead>
                  );
                })}
                {recordActions.length > 0 && <TableHead />}
              </TableRow>
            )}
          </TableHeader>
          {data.rows.length > 0 && Reorder ? (
            <Reorder node={node} parts={parts} />
          ) : data.rows.length > 0 && Groups ? (
            <Groups node={node} parts={parts} />
          ) : (
          <TableBody>
            {data.rows.length === 0 ? (
              <TableRow className="hover:bg-transparent">
                <TableCell colSpan={span}>
                  <Empty>
                    <EmptyHeader>
                      <EmptyMedia variant="icon">
                        <Icon name={props.emptyState.icon} />
                      </EmptyMedia>
                      <EmptyTitle>{props.emptyState.heading}</EmptyTitle>
                      {props.emptyState.description && <EmptyDescription>{props.emptyState.description}</EmptyDescription>}
                    </EmptyHeader>
                    {filtered && (
                      <EmptyContent>
                        <Button variant="outline" size="sm" onClick={() => table.clearSearchAndFilters()}>
                          {t('tables.empty.clear')}
                        </Button>
                      </EmptyContent>
                    )}
                  </Empty>
                </TableCell>
              </TableRow>
            ) : (
              data.rows.map(parts.row)
            )}
          </TableBody>
          )}
          {Summaries && data.rows.length > 0 && !Reorder && <Summaries node={node} parts={parts} />}
        </Table>
      </div>

      <Footer table={table} meta={data.meta} />
    </div>
  );
}

/** SearchInput searches the table once typing pauses. */
function SearchInput({ value, onSearch }: { value: string; onSearch: (term: string) => void }) {
  const [term, setTerm] = useDebounced(value, onSearch);
  const t = useT();

  return (
    <InputGroup className="w-full sm:w-64">
      <InputGroupAddon>
        <SearchIcon />
      </InputGroupAddon>
      <InputGroupInput type="search" placeholder={t('tables.search')} aria-label={t('tables.search')} value={term} onChange={(e) => setTerm(e.target.value)} />
    </InputGroup>
  );
}

function ColumnSearch({ label, value, onSearch }: { label: string; value: string; onSearch: (term: string) => void }) {
  const [term, setTerm] = useDebounced(value, onSearch);
  const t = useT();

  return <Input type="search" className="h-8 font-normal" placeholder={t('tables.search-column', { label: label.toLowerCase() })} aria-label={t('tables.search-column', { label })} value={term} onChange={(e) => setTerm(e.target.value)} />;
}

/**
 * useDebounced keeps what the user types, calls onChange once typing
 * pauses, and follows value when the table's state changes it.
 */
function useDebounced(value: string, onChange: (term: string) => void, delay = 400): [string, (term: string) => void] {
  const [term, setTerm] = useState(value);
  useEffect(() => setTerm(value), [value]);
  useEffect(() => {
    if (term === value) return;
    const timer = setTimeout(() => onChange(term), delay);
    return () => clearTimeout(timer);
    // onChange is a new function on every render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [term, value, delay]);

  return [term, setTerm];
}

function FiltersPopover({ nodes, active, onApply, onReset }: { nodes: Node[]; active: number; onApply: () => void; onReset: () => void }) {
  const [open, setOpen] = useState(false);
  const t = useT();
  const live = nodes.every((n) => (n.props as { live?: boolean }).live);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        {...slot(
          <Button variant="outline" size="sm" />,
          <>
            <FilterIcon />
            {t('tables.filters')}
            {active > 0 && <Badge variant="secondary">{active}</Badge>}
          </>,
        )}
      />
      <PopoverContent align="start" className="w-80">
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            onApply();
            setOpen(false);
          }}
        >
          {nodes.map((filter) => (
            <FilterNode key={filter.id} node={filter} />
          ))}
          <div className="flex justify-between gap-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => {
                onReset();
                setOpen(false);
              }}
            >
              {t('tables.filters.reset')}
            </Button>
            {!live && (
              <Button type="submit" size="sm">
                {t('tables.filters.apply')}
              </Button>
            )}
          </div>
        </form>
      </PopoverContent>
    </Popover>
  );
}

function FilterNode({ node }: { node: Node }) {
  const Component = useRegistry().resolve(node);

  return Component ? <Component node={node} /> : null;
}

function ColumnsMenu({ table }: { table: TableHandle }) {
  const t = useT();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        {...slot(
          <Button variant="outline" size="sm" />,
          <>
            <Columns3Icon />
            {t('tables.columns')}
          </>,
        )}
      />
      <DropdownMenuContent align="start">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t('tables.columns.show')}</DropdownMenuLabel>
          {table.toggleableColumns.map((column) => (
            <DropdownMenuCheckboxItem key={column.name} checked={!table.isHidden(column.name)} onCheckedChange={(checked: boolean) => table.toggleColumn(column, checked)}>
              {column.label || column.name}
            </DropdownMenuCheckboxItem>
          ))}
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

function Footer({ table, meta }: { table: TableHandle; meta: TableMeta }) {
  const t = useT();
  const simple = table.props.pagination === 'simple';
  const range = { first: meta.from, last: meta.to, total: meta.total };
  const summary = meta.from === 0 ? t('tables.pagination.none') : simple ? t('tables.pagination.simple', range) : t('tables.pagination.overview', range);
  const hasNext = simple ? meta.hasMore : meta.page < meta.lastPage;
  const go = (page: number) => (event: { preventDefault(): void }) => {
    event.preventDefault();
    table.goToPage(page);
  };

  return (
    <div className="flex flex-wrap items-center justify-between gap-4 text-sm text-muted-foreground">
      <p>{summary}</p>
      <div className="flex items-center gap-4">
        <div className="flex items-center gap-2">
          <span>{t('tables.pagination.per-page')}</span>
          <Select
            {...selectRoot(table.props.perPageOptions.map((n) => ({ value: String(n), label: String(n) })))}
            value={String(meta.perPage)}
            onValueChange={(value: unknown) => table.setPerPage(Number(value))}
          >
            <SelectTrigger size="sm" aria-label={t('tables.pagination.rows-per-page')}>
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
        {(meta.page > 1 || hasNext) && (
          <Pagination className="mx-0 w-auto">
            <PaginationContent>
              <PaginationItem>
                <PaginationPrevious
                  href="#"
                  text={t('tables.pagination.previous')}
                  aria-label={t('tables.pagination.go-previous')}
                  aria-disabled={meta.page <= 1} className={meta.page <= 1 ? 'pointer-events-none opacity-50' : undefined} onClick={go(meta.page - 1)} />
              </PaginationItem>
              {!simple &&
                pages(meta.page, meta.lastPage).map((page) => (
                  <PaginationItem key={page}>
                    <PaginationLink href="#" isActive={page === meta.page} onClick={go(page)}>
                      {page}
                    </PaginationLink>
                  </PaginationItem>
                ))}
              <PaginationItem>
                <PaginationNext
                  href="#"
                  text={t('tables.pagination.next')}
                  aria-label={t('tables.pagination.go-next')}
                  aria-disabled={!hasNext} className={!hasNext ? 'pointer-events-none opacity-50' : undefined} onClick={go(meta.page + 1)} />
              </PaginationItem>
            </PaginationContent>
          </Pagination>
        )}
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
