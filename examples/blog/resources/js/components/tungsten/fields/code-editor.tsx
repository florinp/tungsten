import { useFieldProps, useT, type CodeEditorProps, type Node } from '@tungsten-admin/core';
import { lazy, Suspense } from 'react';
import { Skeleton } from '@/components/ui/skeleton';
import { FieldShell } from '@/components/tungsten/lib/field';

// CodeMirror loads only where a code editor renders, and each language
// only when a field uses it (R12).
const CodeEditorView = lazy(() => import('@/components/tungsten/fields/code-editor-view'));

export function CodeEditorField({ node }: { node: Node }) {
  const field = useFieldProps<CodeEditorProps, string | null>(node);
  const t = useT();

  return (
    <FieldShell field={field} labelFor={false}>
      <Suspense
        fallback={
          <div aria-busy="true" style={{ minHeight: field.node.props.minHeight || undefined }} className="rounded-lg border p-3">
            <span className="sr-only">{t('forms.editor.loading')}</span>
            <Skeleton className="h-4 w-1/2" />
          </div>
        }
      >
        <CodeEditorView field={field} />
      </Suspense>
    </FieldShell>
  );
}
