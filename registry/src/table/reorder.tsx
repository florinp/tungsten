import { useT } from '@tungsten-admin/core';
import { ArrowUpDownIcon, CheckIcon } from 'lucide-react';
import { lazy, Suspense } from 'react';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { TableBody, TableCell, TableRow } from '@/components/ui/table';
import type { PartProps } from '@/components/tungsten/table/table';

// dnd-kit loads only while a table is being reordered.
const ReorderView = lazy(() => import('@/components/tungsten/table/reorder-view'));

/** TableReorder draws the page's rows with handles to drag them into a new order. */
export function TableReorder(props: PartProps) {
  const t = useT();

  return (
    <Suspense
      fallback={
        <TableBody aria-busy="true">
          {(props.parts.table.data?.rows ?? []).map((row) => (
            <TableRow key={row.key}>
              <TableCell colSpan={props.parts.span}>
                <span className="sr-only">{t('tables.reorder.loading')}</span>
                <Skeleton className="h-5 w-full" />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      }
    >
      <ReorderView {...props} />
    </Suspense>
  );
}

/** ReorderToggle starts and stops reordering. */
export function ReorderToggle({ parts }: PartProps) {
  const t = useT();
  const { table } = parts;

  return table.reordering ? (
    <Button size="sm" onClick={() => table.setReordering(false)}>
      <CheckIcon />
      {t('tables.reorder.done')}
    </Button>
  ) : (
    <Button variant="outline" size="sm" onClick={() => table.setReordering(true)}>
      <ArrowUpDownIcon />
      {t('tables.reorder.start')}
    </Button>
  );
}
