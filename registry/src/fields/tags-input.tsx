import { useFieldProps, useT, type Node, type TagsInputProps } from '@tungsten-admin/core';
import { XIcon } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';

export function TagsInputField({ node }: { node: Node }) {
  const field = useFieldProps<TagsInputProps, string[] | null>(node);
  const props = field.node.props;
  const [draft, setDraft] = useState('');
  const t = useT();
  const tags = field.value ?? [];
  const editable = !field.disabled && !field.readOnly;
  const splitKeys = props.splitKeys?.length ? props.splitKeys : ['Enter', ','];

  const add = (text: string) => {
    const tag = text.trim();
    if (tag && !tags.includes(tag)) field.onChange([...tags, tag]);
    setDraft('');
  };

  return (
    <FieldShell field={field}>
      <div
        data-invalid={field.invalid || undefined}
        className="flex min-h-8 w-full flex-wrap items-center gap-1 rounded-lg border border-input px-1.5 py-1 focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50 data-[invalid]:border-destructive dark:bg-input/30"
      >
        {tags.map((tag) => (
          <Badge key={tag} variant="secondary" className="gap-1">
            {tag}
            {editable && (
              <button type="button" aria-label={t('forms.tags.remove', { tag })} onClick={() => field.onChange(tags.filter((t) => t !== tag))}>
                <XIcon className="size-3" />
              </button>
            )}
          </Badge>
        ))}
        <input
          {...controlProps(field)}
          list={props.suggestions?.length ? `${field.id}-suggestions` : undefined}
          placeholder={tags.length === 0 ? props.placeholder : undefined}
          readOnly={field.readOnly}
          className="min-w-24 flex-1 bg-transparent px-1 text-sm outline-none placeholder:text-muted-foreground"
          value={draft}
          onChange={(event) => {
            const text = event.target.value;
            if (splitKeys.includes(',') && text.endsWith(',')) add(text.slice(0, -1));
            else setDraft(text);
          }}
          onKeyDown={(event) => {
            if (splitKeys.includes(event.key) && event.key !== ',') {
              event.preventDefault();
              add(draft);
            } else if (event.key === 'Backspace' && draft === '' && tags.length > 0 && editable) {
              field.onChange(tags.slice(0, -1));
            }
          }}
          onBlur={() => {
            if (draft) add(draft);
            field.onBlur();
          }}
        />
        {props.suggestions?.length ? (
          <datalist id={`${field.id}-suggestions`}>
            {props.suggestions.filter((s) => !tags.includes(s)).map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        ) : null}
      </div>
    </FieldShell>
  );
}
