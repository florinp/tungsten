import { applyMarkdown, useFieldProps, useT, type MarkdownEditorProps, type Node } from '@tungsten-admin/core';
import { lazy, Suspense, useRef, useState } from 'react';
import { Skeleton } from '@/components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { EditorToolbar } from '@/components/tungsten/fields/editor-toolbar';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { tabsProps } from '@/components/tungsten/lib/slot';

// The Markdown renderer loads only when the preview tab first opens (R12).
const MarkdownPreview = lazy(() => import('@/components/tungsten/fields/markdown-preview'));

export function MarkdownEditorField({ node }: { node: Node }) {
  const field = useFieldProps<MarkdownEditorProps, string | null>(node);
  const props = field.node.props;
  const t = useT();
  const [tab, setTab] = useState('write');
  const area = useRef<HTMLTextAreaElement>(null);
  const editable = !field.disabled && !field.readOnly;
  const value = field.value ?? '';

  // Runs a toolbar button on the textarea's selection, then puts the
  // selection back where the button left it.
  const run = (button: string, url?: string) => {
    const el = area.current;
    if (!el) return;
    const next = applyMarkdown({ text: value, start: el.selectionStart, end: el.selectionEnd }, button, url);
    field.onChange(next.text);
    requestAnimationFrame(() => {
      el.focus();
      el.setSelectionRange(next.start, next.end);
    });
  };

  return (
    <FieldShell field={field}>
      <Tabs {...tabsProps(tab, setTab)} className="gap-0 rounded-lg border">
        <div className="flex flex-wrap items-center justify-between gap-1 border-b max-sm:flex-nowrap">
          <TabsList variant="line" className="shrink-0 px-1">
            <TabsTrigger value="write">{t('forms.markdown-editor.write')}</TabsTrigger>
            <TabsTrigger value="preview">{t('forms.markdown-editor.preview')}</TabsTrigger>
          </TabsList>
          {tab === 'write' && editable && props.toolbar.length > 0 && (
            <div className="min-w-0 [&>[role=toolbar]]:border-b-0">
              <EditorToolbar
                buttons={props.toolbar}
                isActive={() => false}
                run={(button) => run(button)}
                link={{ active: false, href: '', apply: (url) => run('link', url), remove: () => {} }}
              />
            </div>
          )}
        </div>
        <TabsContent value="write">
          <Textarea
            ref={area}
            {...controlProps(field)}
            name={field.path}
            rows={props.rows}
            placeholder={props.placeholder}
            maxLength={props.maxLength || undefined}
            readOnly={field.readOnly}
            autoFocus={props.autofocus}
            className="rounded-none border-0 font-mono text-sm shadow-none focus-visible:ring-0 [field-sizing:fixed]"
            value={value}
            onChange={(event) => field.onChange(event.target.value)}
          />
        </TabsContent>
        <TabsContent value="preview" className="min-h-24 px-3 py-2">
          {tab === 'preview' &&
            (value.trim() === '' ? (
              <p className="text-sm text-muted-foreground">{t('forms.markdown-editor.nothing')}</p>
            ) : (
              <Suspense fallback={<Skeleton className="h-16" />}>
                <MarkdownPreview source={value} />
              </Suspense>
            ))}
        </TabsContent>
      </Tabs>
    </FieldShell>
  );
}
