import { useFieldProps, useT, type Node, type RichEditorProps } from '@tungsten-admin/core';
import { lazy, Suspense } from 'react';
import { Skeleton } from '@/components/ui/skeleton';
import { FieldShell } from '@/components/tungsten/lib/field';

// Tiptap is large, so it loads only where a rich editor renders (R12).
const RichEditorView = lazy(() => import('@/components/tungsten/fields/rich-editor-view'));

export function RichEditorField({ node }: { node: Node }) {
  const field = useFieldProps<RichEditorProps, string | null>(node);
  const t = useT();

  return (
    <FieldShell field={field} labelFor={false}>
      <Suspense
        fallback={
          <div className="rounded-lg border" aria-busy="true">
            <span className="sr-only">{t('forms.editor.loading')}</span>
            <Skeleton className="m-1 h-7 w-2/3" />
            <Skeleton className="m-3 h-24" />
          </div>
        }
      >
        <RichEditorView field={field} />
      </Suspense>
    </FieldShell>
  );
}
