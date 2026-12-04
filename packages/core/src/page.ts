import { usePage } from '@inertiajs/react';
import type { Page as WirePage, Shared, TableData, TenantShared } from './wire.gen.js';

/** AdminPageProps are the props of the tungsten/Page component (ADR-001). */
export interface AdminPageProps {
  [key: string]: unknown;
  tungsten: Shared;
  page: WirePage;
  data?: {
    record?: Record<string, unknown>;
    tables?: Record<string, TableData>;
    /** Record counts of tabs, by table and tab ID; deferred. */
    tabs?: Record<string, Record<string, number>>;
    /** Widget data, by widget ID; deferred, one group per widget. */
    widgets?: Record<string, unknown>;
  };
}

/** useAdminPage returns the current Inertia page with the panel's props. */
export function useAdminPage() {
  return usePage<AdminPageProps>();
}

/** useShared returns the shell's shared props: panel, navigation and user. */
export function useShared(): Shared {
  return useAdminPage().props.tungsten;
}

/**
 * useTenant returns the tenant the page is in, with the switcher's tenants
 * and the tenant menu, in a panel with tenancy; otherwise undefined.
 */
export function useTenant(): TenantShared | undefined {
  return useShared().tenant ?? undefined;
}

/** useWirePage returns the structure of the current panel page. */
export function useWirePage(): WirePage {
  return useAdminPage().props.page;
}

/** useTableData returns the rows and state of the table with id. */
export function useTableData(id: string): TableData | undefined {
  return useAdminPage().props.data?.tables?.[id];
}

/** useRecordState returns the form state the server sent for the page's record. */
export function useRecordState(): Record<string, unknown> {
  return useAdminPage().props.data?.record ?? {};
}
