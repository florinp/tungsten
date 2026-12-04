import type { AnyComponent } from '@tungsten-admin/core';
import { BuilderBlock, BuilderField } from '@/components/tungsten/fields/builder';

/** renderers are the node types the builder item draws. */
export const renderers: Record<string, AnyComponent> = { 'field.builder': BuilderField, 'builder.block': BuilderBlock };
