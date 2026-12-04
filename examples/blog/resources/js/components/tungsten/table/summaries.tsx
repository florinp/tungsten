import { useT, type ColumnProps, type RowGroup, type SummaryValue } from '@tungsten-admin/core';
import { TableCell, TableFooter, TableRow } from '@/components/ui/table';
import type { PartProps, TableParts } from '@/components/tungsten/table/table';
import { cn } from '@/lib/utils';

/**
 * TableSummaries shows the columns' summaries under the rows: over the
 * page, when the records run over several pages, and over every matching
 * record. With group, it shows that group's summaries instead, inside the
 * grouped rows.
 */
export function TableSummaries({ parts, group }: PartProps & { group?: RowGroup }) {
  const t = useT();
  const summaries = parts.table.data?.summaries;

  if (group) {
    return group.summaries ? <SummaryRow parts={parts} label={t('tables.summaries.group')} values={group.summaries} muted /> : null;
  }
  if (!summaries) return null;

  return (
    // On a phone the table's rows stack (table.tsx), and so do these: the
    // label, then each summarized column's values under its name.
    <TableFooter className="max-sm:block">
      {summaries.page && <SummaryRow parts={parts} label={t('tables.summaries.page')} values={summaries.page} />}
      <SummaryRow parts={parts} label={t('tables.summaries.all')} values={summaries.all} />
    </TableFooter>
  );
}

function SummaryRow({ parts, label, values, muted }: { parts: TableParts; label: string; values: Record<string, SummaryValue[]>; muted?: boolean }) {
  // The label takes the cells before the first summarized column.
  const first = parts.columns.findIndex((c) => (values[(c.props as ColumnProps).name] ?? []).length > 0);
  const before = parts.leading + Math.max(first, 0);

  return (
    <TableRow className={cn('hover:bg-transparent max-sm:flex max-sm:flex-col max-sm:gap-1 max-sm:p-3', muted && 'bg-muted/30')}>
      {before > 0 && (
        <TableCell colSpan={before} className="text-xs font-medium text-muted-foreground max-sm:p-0">
          {label}
        </TableCell>
      )}
      {parts.columns.slice(Math.max(first, 0)).map((column, i) => {
        const c = column.props as ColumnProps;
        const list = values[c.name] ?? [];
        return (
          <TableCell
            key={column.id}
            data-label={c.label}
            className={cn(
              'align-top max-sm:p-0 max-sm:empty:hidden',
              list.length > 0 && 'max-sm:flex max-sm:justify-between max-sm:gap-4 max-sm:before:text-xs max-sm:before:text-muted-foreground max-sm:before:content-[attr(data-label)]',
              c.align === 'end' && 'text-end',
              c.align === 'center' && 'text-center',
            )}
          >
            {before === 0 && i === 0 && <span className="block text-xs font-medium text-muted-foreground">{label}</span>}
            {list.length > 0 && (
              <div>
                {list.map((v) => (
                  // The value keeps to one line; the label may sit above it, so a
                  // summary doesn't widen its column past the column's values.
                  <span key={v.label} className="block text-xs whitespace-normal">
                    <span className="text-muted-foreground">{v.label}</span> <span className="font-medium whitespace-nowrap tabular-nums">{v.text || '–'}</span>
                  </span>
                ))}
              </div>
            )}
          </TableCell>
        );
      })}
      {parts.trailing > 0 && <TableCell colSpan={parts.trailing} className="max-sm:hidden" />}
    </TableRow>
  );
}
