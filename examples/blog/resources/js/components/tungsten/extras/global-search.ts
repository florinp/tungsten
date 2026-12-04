import type { AnyComponent } from '@tungsten-admin/core';
import { GlobalSearch } from '@/components/tungsten/global-search';

/** renderers are the shell parts the global search item draws. */
export const renderers: Record<string, AnyComponent> = { 'shell.global-search': GlobalSearch };
