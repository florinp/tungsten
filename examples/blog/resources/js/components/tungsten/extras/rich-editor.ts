import type { AnyComponent } from '@tungsten-admin/core';
import { RichEditorField } from '@/components/tungsten/fields/rich-editor';

/** renderers are the node types the rich editor item draws. */
export const renderers: Record<string, AnyComponent> = { 'field.rich-editor': RichEditorField };
