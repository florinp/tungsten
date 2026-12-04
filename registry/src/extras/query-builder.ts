import type { AnyComponent } from '@tungsten-admin/core';
import { QueryBuilderFilter } from '@/components/tungsten/table/query-builder';

/** renderers are the filters the query builder item draws. */
export const renderers: Record<string, AnyComponent> = { 'filter.query-builder': QueryBuilderFilter };
