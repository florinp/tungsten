import type { AnyComponent } from '@tungsten-admin/core';
import { ReorderToggle, TableReorder } from '@/components/tungsten/table/reorder';

/** renderers are the table parts the table reorder item draws. */
export const renderers: Record<string, AnyComponent> = { 'table.reorder': TableReorder, 'table.reorder-toggle': ReorderToggle };
