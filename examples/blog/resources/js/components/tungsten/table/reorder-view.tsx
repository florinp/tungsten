import { closestCenter, DndContext, KeyboardSensor, PointerSensor, useSensor, useSensors, type DragEndEvent } from '@dnd-kit/core';
import { restrictToVerticalAxis } from '@dnd-kit/modifiers';
import { SortableContext, sortableKeyboardCoordinates, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { moveKey, useT, type Row } from '@tungsten-admin/core';
import { GripVerticalIcon } from 'lucide-react';
import { useEffect, useState } from 'react';
import { TableBody, TableCell, TableRow } from '@/components/ui/table';
import type { PartProps, TableParts } from '@/components/tungsten/table/table';
import { cn } from '@/lib/utils';

/**
 * ReorderView is the body of a table being reordered: each row drags by its
 * handle, with the mouse, touch or the keyboard (space, the arrow keys,
 * space). A drop saves the page's new order at once.
 */
export default function ReorderView({ parts }: PartProps) {
  const t = useT();
  const rows = parts.table.data?.rows ?? [];
  const [order, setOrder] = useState(() => rows.map((r) => r.key));
  const [failed, setFailed] = useState(false);
  const serverOrder = rows.map((r) => r.key).join('\u0000');
  useEffect(() => setOrder(rows.map((r) => r.key)), [serverOrder]); // eslint-disable-line react-hooks/exhaustive-deps
  const sensors = useSensors(useSensor(PointerSensor), useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }));
  const byKey = new Map(rows.map((r) => [r.key, r]));

  const onDragEnd = async ({ active, over }: DragEndEvent) => {
    if (!over || active.id === over.id) return;
    const next = moveKey(order, order.indexOf(String(active.id)), order.indexOf(String(over.id)));
    setOrder(next);
    setFailed(false);
    if (!(await parts.table.reorder(next))) setFailed(true);
  };

  return (
    <DndContext sensors={sensors} collisionDetection={closestCenter} modifiers={[restrictToVerticalAxis]} onDragEnd={onDragEnd}>
      <SortableContext items={order} strategy={verticalListSortingStrategy}>
        <TableBody>
          <TableRow className="hover:bg-transparent max-sm:block">
            <TableCell colSpan={parts.span} className={cn('text-xs max-sm:block max-sm:whitespace-normal', failed ? 'text-destructive' : 'text-muted-foreground')} role={failed ? 'alert' : undefined}>
              {failed ? t('tables.reorder.failed') : t('tables.reorder.hint')}
            </TableCell>
          </TableRow>
          {order.map((key) => {
            const row = byKey.get(key);
            return row ? <SortableRow key={key} row={row} parts={parts} /> : null;
          })}
        </TableBody>
      </SortableContext>
    </DndContext>
  );
}

function SortableRow({ row, parts }: { row: Row; parts: TableParts }) {
  const t = useT();
  const { attributes, listeners, setNodeRef, setActivatorNodeRef, transform, transition, isDragging } = useSortable({ id: row.key });
  const title = Object.values(row.cells)[0]?.text ?? row.key;

  return (
    <TableRow ref={setNodeRef} style={{ transform: CSS.Translate.toString(transform), transition }} data-dragging={isDragging || undefined} className={cn('data-dragging:relative data-dragging:z-10 data-dragging:bg-muted', parts.rowClass(true))}>
      <TableCell className="w-0 max-sm:p-0">
        <button ref={setActivatorNodeRef} type="button" className="flex cursor-grab touch-none items-center rounded-sm p-1 text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none" aria-label={t('tables.reorder.handle', { row: title })} {...attributes} {...listeners}>
          <GripVerticalIcon className="size-4" />
        </button>
      </TableCell>
      {parts.cells(row)}
    </TableRow>
  );
}
