import type { AnyComponent } from '@tungsten-admin/core';
import { TableSummaries } from '@/components/tungsten/table/summaries';

/** renderers are the table parts the table summaries item draws. */
export const renderers: Record<string, AnyComponent> = { 'table.summaries': TableSummaries };
