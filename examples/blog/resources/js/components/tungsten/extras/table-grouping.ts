import type { AnyComponent } from '@tungsten-admin/core';
import { GroupSelector, TableGroups } from '@/components/tungsten/table/groups';

/** renderers are the table parts the table grouping item draws. */
export const renderers: Record<string, AnyComponent> = { 'table.groups': TableGroups, 'table.group-selector': GroupSelector };
