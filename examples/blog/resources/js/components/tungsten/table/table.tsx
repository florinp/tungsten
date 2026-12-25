import {
  HookSlot,
  isFiltered,
  pageNumbers,
  searchesColumn,
  tableLayout,
  TableFiltersProvider,
  useRegistry,
  useSearchTerm,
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
import { ArrowDownIcon, ArrowUpIcon, ChevronsUpDownIcon, Columns3Icon, FilterIcon, SearchIcon, SearchXIcon, XIcon } from 'lucide-react';
import { useEffect, useRef, useState, type CSSProperties, type ReactNode, type RefObject } from 'react';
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
// The record actions stay at the table's end while its columns scroll
// under them, on an opaque background that follows the row's hover and
// selected states. A line sets them off only while there are columns under
// them (useColumnsUnderEnd).
const stickyEnd =
  'sticky end-0 z-[1] bg-background transition-colors in-data-columns-under:shadow-[inset_1px_0_0_var(--border)] rtl:in-data-columns-under:shadow-[inset_-1px_0_0_var(--border)] [tr:hover>&]:bg-[color-mix(in_srgb,var(--muted)_50%,var(--background))] [tr:has([aria-expanded=true])>&]:bg-[color-mix(in_srgb,var(--muted)_50%,var(--background))] [tr[data-state=selected]>&]:bg-muted';

/**
 * useColumnsUnderEnd reports whether the table in frame is wider than its
 * frame and not scrolled to its end, so columns lie under the sticky record
 * actions.
 */
function useColumnsUnderEnd(frame: HTMLElement | null): boolean {
  const [under, setUnder] = useState(false);

  useEffect(() => {
    const table = frame?.querySelector('table');
    const scroller = table?.parentElement;
    if (!table || !scroller) return;
    // scrollLeft is negative in a right-to-left table, and may be a fraction.
    const update = () => setUnder(scroller.scrollWidth - scroller.clientWidth - Math.abs(scroller.scrollLeft) > 1);
    const resized = new ResizeObserver(update);
    resized.observe(scroller);
    resized.observe(table);
    scroller.addEventListener('scroll', update, { passive: true });
    return () => {
      resized.disconnect();
      scroller.removeEventListener('scroll', update);
    };
  }, [frame]);

  return under;
}

function columnClasses(props: ColumnProps): string {
  return cn(props.visibleFrom && shownFrom[props.visibleFrom], props.align && aligned[props.align], props.wrap && 'min-w-48 whitespace-normal');
}

// Below the sm breakpoint a row is a card: its checkbox beside a column of
// "label … value" lines, the first column as its heading, and its actions
// last. The header turns into a row of sort buttons. Columns shown only
// from a wider breakpoint stay hidden, so they get none of this.
const stacked = {
  table: 'max-sm:block',
  section: 'max-sm:block',
  headRow: 'max-sm:flex max-sm:flex-wrap max-sm:items-center max-sm:gap-1 max-sm:p-2',
  sortHead: 'max-sm:h-auto max-sm:p-0',
  // With a checkbox, it takes the first column and the cells the second.
  row: (lead: boolean) =>
    cn(
      'max-sm:grid max-sm:gap-x-3 max-sm:gap-y-1 max-sm:p-3',
      lead ? 'max-sm:grid-cols-[auto_minmax(0,1fr)] max-sm:*:col-start-2 max-sm:[&>:first-child]:col-start-1' : 'max-sm:grid-cols-1',
    ),
  lead: 'max-sm:p-0 max-sm:pt-0.5',
  heading: 'max-sm:p-0 max-sm:whitespace-normal max-sm:text-start max-sm:font-medium',
  cell: 'max-sm:flex max-sm:items-center max-sm:justify-between max-sm:gap-4 max-sm:p-0 max-sm:whitespace-normal max-sm:text-end max-sm:before:text-start max-sm:before:text-muted-foreground max-sm:before:content-[attr(data-label)]',
  actions: 'max-sm:static max-sm:bg-transparent max-sm:p-0 max-sm:pt-1 max-sm:shadow-none!',
};

function stackedCell(props: ColumnProps, first: boolean): string | undefined {
  if (props.visibleFrom) return undefined;

  return first ? stacked.heading : stacked.cell;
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
  /**
   * rowClass is the class of a row that draws cells(row) itself, so it
   * stacks on a phone as the table's own rows do. lead says whether a cell,
   * such as a drag handle, comes before them.
   */
  rowClass: (lead: boolean) => string;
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
  const top = useRef<HTMLDivElement>(null);
  // State, not a ref: the frame mounts only once the rows have loaded.
  const [frame, setFrame] = useState<HTMLDivElement | null>(null);
  const columnsUnder = useColumnsUnderEnd(frame);
  const data = table.data;
  if (!data) return null;

  const { props } = table;
  const columns = table.visibleColumns;
  const recordActions = node.slots?.recordActions ?? [];
  const headerActions = node.slots?.headerActions ?? [];
  const bulkActions = node.slots?.bulkActions ?? [];
  const reload = [`data.tables.${props.tableId}`, `data.tabs.${props.tableId}`];
  // Grouping, summaries and reordering come in opt-in items; without them
  // the table draws plain rows.
  const part = (type: string) => registry.resolve({ id: `${node.id}.${type}`, type });
  const GroupSelector = props.groups?.length ? part('table.group-selector') : undefined;
  const Groups = data.groups?.length ? part('table.groups') : undefined;
  const Summaries = data.summaries ? part('table.summaries') : undefined;
  const ReorderToggle = props.reorderable ? part('table.reorder-toggle') : undefined;
  const Reorder = data.state.reordering ? part('table.reorder') : undefined;
  const { selectable, columnSearch, leading, trailing, span } = tableLayout(node, columns, Boolean(Reorder));
  const cells = (row: Row) => (
    <>
      {selectable && !Reorder && (
        <TableCell className={stacked.lead}>
          <Checkbox aria-label={t('tables.selection.row')} {...checkedProps(selection.isSelected(row.key), (checked) => selection.selectRow(row.key, checked))} />
        </TableCell>
      )}
      {columns.map((column, index) => {
        const c = column.props as ColumnProps;
        const Cell = registry.resolve(column);
        return (
          <TableCell key={column.id} className={cn(columnClasses(c), stackedCell(c, index === 0))} style={columnStyle(c)} data-label={c.label}>
            {Cell ? <Cell node={column} cell={row.cells[c.name]} /> : row.cells[c.name]?.text}
          </TableCell>
        );
      })}
      {recordActions.length > 0 && (
        <TableCell className={cn(stickyEnd, stacked.actions)}>
          <RecordActions actions={recordActions} row={row} tableId={props.tableId} />
        </TableCell>
      )}
    </>
  );
  // A search or filter that matches nothing says so, not that the table has
  // no records yet.
  const filtered = isFiltered(data.state);
  const empty = filtered ? { heading: t('tables.empty.no-matches'), description: t('tables.empty.no-matches.description') } : props.emptyState;
  const parts: TableParts = {
    table,
    columns,
    span,
    leading,
    trailing,
    cells,
    rowClass: stacked.row,
    row: (row) => (
      <TableRow key={row.key} className={stacked.row(selectable && !Reorder)} data-state={selection.isSelected(row.key) ? 'selected' : undefined}>
        {cells(row)}
      </TableRow>
    ),
  };

  return (
    <div ref={top} className="flex flex-col gap-4">
      {props.tabs && props.tabs.length > 1 && (
        <Tabs {...tabsProps(data.state.tab ?? props.tabs[0]!.id, table.setTab)}>
          {/* On a narrow screen the tabs scroll sideways instead of widening the page. */}
          <TabsList className="max-w-full justify-start overflow-x-auto [scrollbar-width:none]">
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
          <div className="ms-auto flex flex-wrap items-center gap-2">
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

      {/* While a change loads, the rows dim and take no clicks; the dimming waits a moment so a quick answer doesn't flicker. */}
      <div
        ref={setFrame}
        data-slot="table-frame"
        data-columns-under={columnsUnder || undefined}
        className={cn('overflow-hidden rounded-lg border transition-opacity duration-150', table.loading && 'pointer-events-none opacity-50 delay-200')}
        aria-busy={table.loading}
      >
        <Table className={stacked.table}>
          <TableHeader className={stacked.section}>
            <TableRow className={stacked.headRow}>
              {Reorder && <TableHead className="w-0" />}
              {selectable && !Reorder && (
                <TableHead className={cn('w-0', stacked.sortHead)}>
                  <Checkbox aria-label={t('tables.selection.all-page')} disabled={data.rows.length === 0} {...indeterminateProps(selection.page, selection.selectPage)} />
                </TableHead>
              )}
              {columns.map((column) => {
                const c = column.props as ColumnProps;
                return (
                  <TableHead key={column.id} className={cn(columnClasses(c), c.sortable ? stacked.sortHead : 'max-sm:hidden')} style={columnStyle(c)}>
                    {c.sortable ? (
                      <Button variant="ghost" size="sm" className={cn(c.align === 'end' ? '-me-2' : '-ms-2', 'text-sm max-sm:m-0')} onClick={() => table.sortBy(c.name)} aria-label={t('tables.sort-by', { label: c.label })}>
                        {c.label}
                        <SortIcon direction={table.sortDirection(c.name)} />
                      </Button>
                    ) : (
                      c.label
                    )}
                  </TableHead>
                );
              })}
              {recordActions.length > 0 && <TableHead className={cn('w-0 max-sm:hidden', stickyEnd)} />}
            </TableRow>
            {columnSearch && (
              <TableRow className="hover:bg-transparent max-sm:hidden">
                {leading > 0 && <TableHead />}
                {columns.map((column) => {
                  const c = column.props as ColumnProps;
                  return (
                    <TableHead key={column.id} className={cn(columnClasses(c), 'py-2')}>
                      {searchesColumn(c) && (
                        <ColumnSearch label={c.label} value={data.state.searchColumns?.[c.name] ?? ''} onSearch={(term) => table.searchColumn(c.name, term)} />
                      )}
                    </TableHead>
                  );
                })}
                {recordActions.length > 0 && <TableHead className={stickyEnd} />}
              </TableRow>
            )}
          </TableHeader>
          {data.rows.length > 0 && Reorder ? (
            <Reorder node={node} parts={parts} />
          ) : data.rows.length > 0 && Groups ? (
            <Groups node={node} parts={parts} />
          ) : (
          <TableBody className={stacked.section}>
            {data.rows.length === 0 ? (
              <TableRow className="hover:bg-transparent">
                <TableCell colSpan={span}>
                  <Empty>
                    <EmptyHeader>
                      <EmptyMedia variant="icon">{filtered ? <SearchXIcon /> : <Icon name={props.emptyState.icon} />}</EmptyMedia>
                      <EmptyTitle>{empty.heading}</EmptyTitle>
                      {empty.description && <EmptyDescription>{empty.description}</EmptyDescription>}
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

      <Footer table={table} meta={data.meta} top={top} />
    </div>
  );
}

/** SearchInput searches the table once typing pauses. */
function SearchInput({ value, onSearch }: { value: string; onSearch: (term: string) => void }) {
  const [term, setTerm] = useSearchTerm(value, onSearch);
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
  const [term, setTerm] = useSearchTerm(value, onSearch);
  const t = useT();

  return <Input type="search" className="h-8 font-normal" placeholder={t('tables.search-column', { label: label.toLowerCase() })} aria-label={t('tables.search-column', { label })} value={term} onChange={(e) => setTerm(e.target.value)} />;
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

function Footer({ table, meta, top }: { table: TableHandle; meta: TableMeta; top: RefObject<HTMLDivElement | null> }) {
  const t = useT();
  // A page picked here at the end of the table opens at its start, once its
  // rows arrive, if the start is above the screen.
  const paged = useRef(false);
  useEffect(() => {
    if (table.loading || !paged.current) return;
    paged.current = false;
    const el = top.current;
    if (!el || el.getBoundingClientRect().top >= 0) return;
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    el.scrollIntoView({ block: 'start', behavior: reduced ? 'auto' : 'smooth' });
  }, [table.loading, top]);
  const simple = table.props.pagination === 'simple';
  const range = { first: meta.from, last: meta.to, total: meta.total };
  const summary = meta.from === 0 ? t('tables.pagination.none') : simple ? t('tables.pagination.simple', range) : t('tables.pagination.overview', range);
  const hasNext = simple ? meta.hasMore : meta.page < meta.lastPage;
  const go = (page: number) => (event: { preventDefault(): void }) => {
    event.preventDefault();
    paged.current = true;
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
                pageNumbers(meta.page, meta.lastPage).map((page) => (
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

