import type { AnyComponent } from '@tungsten-admin/core';
import { CodeEditorField } from '@/components/tungsten/fields/code-editor';

/** renderers are the node types the code editor item draws. */
export const renderers: Record<string, AnyComponent> = { 'field.code-editor': CodeEditorField };
