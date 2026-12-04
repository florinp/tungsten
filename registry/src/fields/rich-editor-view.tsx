import type { FieldProps, RichEditorProps } from '@tungsten-admin/core';
import { Placeholder } from '@tiptap/extensions';
import { EditorContent, useEditor, useEditorState, type Editor } from '@tiptap/react';
import { StarterKit } from '@tiptap/starter-kit';
import { useEffect } from 'react';
import { EditorToolbar } from '@/components/tungsten/fields/editor-toolbar';
import { prose } from '@/components/tungsten/lib/prose';
import { cn } from '@/lib/utils';

// Each toolbar button's command and active state. The server sanitizes the
// HTML with an allowlist of what these make (richtext.Sanitize).
const commands: Record<string, { run(editor: Editor): void; active?(editor: Editor): boolean }> = {
  bold: { run: (e) => e.chain().focus().toggleBold().run(), active: (e) => e.isActive('bold') },
  italic: { run: (e) => e.chain().focus().toggleItalic().run(), active: (e) => e.isActive('italic') },
  underline: { run: (e) => e.chain().focus().toggleUnderline().run(), active: (e) => e.isActive('underline') },
  strike: { run: (e) => e.chain().focus().toggleStrike().run(), active: (e) => e.isActive('strike') },
  code: { run: (e) => e.chain().focus().toggleCode().run(), active: (e) => e.isActive('code') },
  h2: { run: (e) => e.chain().focus().toggleHeading({ level: 2 }).run(), active: (e) => e.isActive('heading', { level: 2 }) },
  h3: { run: (e) => e.chain().focus().toggleHeading({ level: 3 }).run(), active: (e) => e.isActive('heading', { level: 3 }) },
  bulletList: { run: (e) => e.chain().focus().toggleBulletList().run(), active: (e) => e.isActive('bulletList') },
  orderedList: { run: (e) => e.chain().focus().toggleOrderedList().run(), active: (e) => e.isActive('orderedList') },
  blockquote: { run: (e) => e.chain().focus().toggleBlockquote().run(), active: (e) => e.isActive('blockquote') },
  codeBlock: { run: (e) => e.chain().focus().toggleCodeBlock().run(), active: (e) => e.isActive('codeBlock') },
  undo: { run: (e) => e.chain().focus().undo().run() },
  redo: { run: (e) => e.chain().focus().redo().run() },
};

/** The editor's HTML as the server stores it: "" for an empty document. */
const html = (editor: Editor) => (editor.isEmpty ? '' : editor.getHTML());

export default function RichEditorView({ field }: { field: FieldProps<RichEditorProps, string | null> }) {
  const props = field.node.props;
  const editable = !field.disabled && !field.readOnly;
  const has = (name: string) => props.toolbar.includes(name);
  const editor = useEditor({
    immediatelyRender: false,
    // Leave out what the toolbar doesn't offer, so pasted content keeps
    // only what the user could have made.
    extensions: [
      StarterKit.configure({
        bold: has('bold') ? undefined : false,
        italic: has('italic') ? undefined : false,
        underline: has('underline') ? undefined : false,
        strike: has('strike') ? undefined : false,
        code: has('code') ? undefined : false,
        heading: has('h2') || has('h3') ? { levels: [2, 3] } : false,
        bulletList: has('bulletList') ? undefined : false,
        orderedList: has('orderedList') ? undefined : false,
        blockquote: has('blockquote') ? undefined : false,
        codeBlock: has('codeBlock') ? undefined : false,
        link: has('link') ? { openOnClick: false, protocols: ['http', 'https', 'mailto'] } : false,
      }),
      Placeholder.configure({ placeholder: props.placeholder ?? '' }),
    ],
    content: field.value ?? '',
    editable,
    editorProps: {
      attributes: {
        id: field.id,
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-label': props.label,
        ...(field.describedBy ? { 'aria-describedby': field.describedBy } : {}),
        ...(field.invalid ? { 'aria-invalid': 'true' } : {}),
        class: cn(prose, 'min-h-32 px-3 py-2 outline-none'),
      },
    },
    onUpdate: ({ editor }) => field.onChange(html(editor)),
    onFocus: () => field.onFocus(),
    onBlur: () => field.onBlur(),
  });
  const state = useEditorState({
    editor,
    selector: ({ editor }) => ({
      active: Object.fromEntries(Object.entries(commands).map(([name, c]) => [name, editor ? (c.active?.(editor) ?? false) : false])),
      link: editor?.isActive('link') ?? false,
      href: (editor?.getAttributes('link').href as string | undefined) ?? '',
    }),
  });

  // Follow values set from outside, such as a live field's hook or a reset.
  useEffect(() => {
    if (editor && (field.value ?? '') !== html(editor)) editor.commands.setContent(field.value ?? '', { emitUpdate: false });
  }, [editor, field.value]);
  useEffect(() => {
    editor?.setEditable(editable);
  }, [editor, editable]);

  return (
    <div
      className={cn(
        'rounded-lg border bg-transparent shadow-xs focus-within:border-ring focus-within:ring-[3px] focus-within:ring-ring/50',
        field.invalid && 'border-destructive',
        // Placeholder text, which Tiptap puts in a data attribute.
        '[&_.is-editor-empty:first-child]:before:pointer-events-none [&_.is-editor-empty:first-child]:before:float-start [&_.is-editor-empty:first-child]:before:h-0 [&_.is-editor-empty:first-child]:before:text-muted-foreground [&_.is-editor-empty:first-child]:before:content-[attr(data-placeholder)]',
      )}
    >
      {props.toolbar.length > 0 && editable && (
        <EditorToolbar
          buttons={props.toolbar}
          isActive={(name) => state?.active[name] ?? false}
          run={(name) => editor && commands[name]?.run(editor)}
          link={
            editor && has('link')
              ? {
                  active: state?.link ?? false,
                  href: state?.href ?? '',
                  apply: (url) => editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run(),
                  remove: () => editor.chain().focus().extendMarkRange('link').unsetLink().run(),
                }
              : undefined
          }
        />
      )}
      <EditorContent editor={editor} />
    </div>
  );
}
