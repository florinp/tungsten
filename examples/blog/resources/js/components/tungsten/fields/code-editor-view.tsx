import type { CodeEditorProps, FieldProps } from '@tungsten-admin/core';
import { oneDarkHighlightStyle } from '@codemirror/theme-one-dark';
import { defaultHighlightStyle, syntaxHighlighting, type LanguageSupport } from '@codemirror/language';
import { Compartment, EditorState, type Extension } from '@codemirror/state';
import { EditorView } from '@codemirror/view';
import { basicSetup } from 'codemirror';
import { useEffect, useRef, useState } from 'react';
import { cn } from '@/lib/utils';

// Each language loads on first use, so a JSON field doesn't fetch Python.
const languages: Record<string, () => Promise<LanguageSupport>> = {
  css: () => import('@codemirror/lang-css').then((m) => m.css()),
  go: () => import('@codemirror/lang-go').then((m) => m.go()),
  html: () => import('@codemirror/lang-html').then((m) => m.html()),
  javascript: () => import('@codemirror/lang-javascript').then((m) => m.javascript({ jsx: true })),
  json: () => import('@codemirror/lang-json').then((m) => m.json()),
  markdown: () => import('@codemirror/lang-markdown').then((m) => m.markdown()),
  php: () => import('@codemirror/lang-php').then((m) => m.php()),
  python: () => import('@codemirror/lang-python').then((m) => m.python()),
  sql: () => import('@codemirror/lang-sql').then((m) => m.sql()),
  typescript: () => import('@codemirror/lang-javascript').then((m) => m.javascript({ jsx: true, typescript: true })),
  xml: () => import('@codemirror/lang-xml').then((m) => m.xml()),
  yaml: () => import('@codemirror/lang-yaml').then((m) => m.yaml()),
};

// The editor takes its colours from the shadcn theme's variables.
const theme = EditorView.theme({
  '&': { backgroundColor: 'transparent', color: 'var(--foreground)', fontSize: '0.8125rem' },
  '&.cm-focused': { outline: 'none' },
  '.cm-content': { caretColor: 'var(--foreground)', fontFamily: 'var(--font-mono, ui-monospace, monospace)' },
  '.cm-gutters': { backgroundColor: 'var(--muted)', color: 'var(--muted-foreground)', border: 'none' },
  '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'color-mix(in oklab, var(--muted) 60%, transparent)' },
  '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': { backgroundColor: 'color-mix(in oklab, var(--primary) 25%, transparent)' },
  '.cm-scroller': { overflow: 'auto' },
});

/** isDark follows the admin's dark mode, which toggles a class on <html>. */
function useDark(): boolean {
  const [dark, setDark] = useState(() => document.documentElement.classList.contains('dark'));
  useEffect(() => {
    const observer = new MutationObserver(() => setDark(document.documentElement.classList.contains('dark')));
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
    return () => observer.disconnect();
  }, []);

  return dark;
}

export default function CodeEditorView({ field }: { field: FieldProps<CodeEditorProps, string | null> }) {
  const props = field.node.props;
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const latest = useRef(field);
  latest.current = field;
  const [compartments] = useState(() => ({ language: new Compartment(), editable: new Compartment(), look: new Compartment() }));
  const editable = !field.disabled && !field.readOnly;
  const dark = useDark();

  useEffect(() => {
    const extensions: Extension[] = [
      basicSetup,
      theme,
      compartments.language.of([]),
      compartments.editable.of([EditorView.editable.of(editable), EditorState.readOnly.of(!editable)]),
      compartments.look.of([]),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) latest.current.onChange(update.state.doc.toString());
        if (update.focusChanged) (update.view.hasFocus ? latest.current.onFocus : latest.current.onBlur)();
      }),
      EditorView.contentAttributes.of({
        'aria-label': props.label,
        ...(field.describedBy ? { 'aria-describedby': field.describedBy } : {}),
      }),
    ];
    view.current = new EditorView({ parent: host.current!, state: EditorState.create({ doc: field.value ?? '', extensions }) });

    return () => view.current?.destroy();
    // The view is made once; the effects below reconfigure it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    let cancelled = false;
    const load = languages[props.language ?? ''];
    if (!load) {
      view.current?.dispatch({ effects: compartments.language.reconfigure([]) });
      return;
    }
    void load().then((support) => {
      if (!cancelled) view.current?.dispatch({ effects: compartments.language.reconfigure(support) });
    });
    return () => {
      cancelled = true;
    };
  }, [props.language, compartments]);

  useEffect(() => {
    view.current?.dispatch({
      effects: [
        compartments.editable.reconfigure([EditorView.editable.of(editable), EditorState.readOnly.of(!editable)]),
        compartments.look.reconfigure([
          props.wrap ? EditorView.lineWrapping : [],
          props.lineNumbers ? [] : EditorView.theme({ '.cm-gutters': { display: 'none' } }),
          EditorView.theme({
            '.cm-content, .cm-gutter': { minHeight: props.minHeight ? `${props.minHeight}px` : 'auto' },
            '.cm-scroller': props.maxHeight ? { maxHeight: `${props.maxHeight}px` } : {},
          }),
          syntaxHighlighting(dark ? oneDarkHighlightStyle : defaultHighlightStyle),
        ]),
      ],
    });
  }, [editable, props.wrap, props.lineNumbers, props.minHeight, props.maxHeight, dark, compartments]);

  // Follow values set from outside, such as a live field's hook.
  useEffect(() => {
    const v = view.current;
    const next = field.value ?? '';
    if (v && v.state.doc.toString() !== next) v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: next } });
  }, [field.value]);

  return (
    <div
      ref={host}
      id={field.id}
      className={cn(
        'overflow-hidden rounded-lg border shadow-xs focus-within:border-ring focus-within:ring-[3px] focus-within:ring-ring/50',
        field.invalid && 'border-destructive',
      )}
    />
  );
}
