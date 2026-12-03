import { useFieldProps, useT, type CheckboxListProps, type Node } from '@tungsten-admin/core';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldContent, FieldDescription, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { FieldShell } from '@/components/tungsten/lib/field';
import { gridClasses } from '@/components/tungsten/lib/grid';
import { checkedProps } from '@/components/tungsten/lib/slot';

export function CheckboxListField({ node }: { node: Node }) {
  const field = useFieldProps<CheckboxListProps, string[] | null>(node);
  const props = field.node.props;
  const [search, setSearch] = useState('');
  const t = useT();
  const selected = new Set(field.value ?? []);
  const options = props.options.filter((o) => !search || o.label.toLowerCase().includes(search.toLowerCase()));
  const editable = !field.disabled && !field.readOnly;

  const set = (next: Set<string>) => {
    // Keep the options' order.
    field.onChange(props.options.map((o) => o.value).filter((v) => next.has(v)));
    field.onBlur();
  };
  const toggle = (value: string, on: boolean) => {
    const next = new Set(selected);
    if (on) next.add(value);
    else next.delete(value);
    set(next);
  };

  return (
    <FieldShell field={field} labelFor={false}>
      {(props.searchable || props.bulkToggleable) && (
        <div className="flex items-center gap-2">
          {props.searchable && <Input type="search" placeholder={t('forms.checkbox-list.search')} aria-label={t('forms.checkbox-list.search')} value={search} onChange={(e) => setSearch(e.target.value)} className="max-w-xs" />}
          {props.bulkToggleable && editable && (
            <>
              <Button type="button" variant="ghost" size="sm" onClick={() => set(new Set(props.options.filter((o) => !o.disabled).map((o) => o.value)))}>
                {t('forms.checkbox-list.select-all')}
              </Button>
              <Button type="button" variant="ghost" size="sm" onClick={() => set(new Set())}>
                {t('forms.checkbox-list.deselect-all')}
              </Button>
            </>
          )}
        </div>
      )}
      <div role="group" aria-describedby={field.describedBy} className={gridClasses({ default: 1, md: props.columns || 1 }).replace('gap-6', 'gap-3')}>
        {options.map((option) => {
          const id = `${field.id}-${option.value}`;
          return (
            <Field key={option.value} orientation="horizontal">
              <Checkbox
                id={id}
                name={field.path}
                value={option.value}
                disabled={!editable || option.disabled}
                aria-invalid={field.invalid}
                {...checkedProps(selected.has(option.value), (on) => toggle(option.value, on))}
              />
              <FieldContent>
                <FieldLabel htmlFor={id} className="font-normal">
                  {option.label}
                </FieldLabel>
                {option.description && <FieldDescription>{option.description}</FieldDescription>}
              </FieldContent>
            </Field>
          );
        })}
      </div>
    </FieldShell>
  );
}
