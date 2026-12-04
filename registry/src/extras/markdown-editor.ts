import type { AnyComponent } from '@tungsten-admin/core';
import { MarkdownEditorField } from '@/components/tungsten/fields/markdown-editor';

/** renderers are the node types the markdown editor item draws. */
export const renderers: Record<string, AnyComponent> = { 'field.markdown-editor': MarkdownEditorField };
