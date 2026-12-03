import { useFieldProps, useT, type KeyValueProps, type Node } from '@tungsten-admin/core';
import { PlusIcon, Trash2Icon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { FieldShell } from '@/components/tungsten/lib/field';

type Row = { key: string; value: string };

const toRows = (value: Record<string, string> | null): Row[] => Object.entries(value ?? {}).map(([key, v]) => ({ key, value: String(v ?? '') }));
const toObject = (rows: Row[]) => Object.fromEntries(rows.filter((r) => r.key.trim() !== '').map((r) => [r.key.trim(), r.value]));

export function KeyValueField({ node }: { node: Node }) {
  const field = useFieldProps<KeyValueProps, Record<string, string> | null>(node);
  const props = field.node.props;
  const [rows, setRows] = useState<Row[]>(() => toRows(field.value));
  const t = useT();
  const editable = !field.disabled && !field.readOnly;

  // Rows hold half-typed entries the value cannot, such as an empty key;
  // follow the value only when it changes from elsewhere, such as a reset.
  const last = useRef(JSON.stringify(field.value ?? {}));
  useEffect(() => {
    const next = JSON.stringify(field.value ?? {});
    if (next !== last.current) {
      last.current = next;
      setRows(toRows(field.value));
    }
  }, [field.value]);

  const update = (next: Row[]) => {
    setRows(next);
    const value = toObject(next);
    last.current = JSON.stringify(value);
    field.onChange(value);
  };

  return (
    <FieldShell field={field} labelFor={false}>
      <div role="group" aria-describedby={field.describedBy} className="flex flex-col gap-2">
        <div className="grid grid-cols-[1fr_1fr_auto] gap-2 text-xs font-medium text-muted-foreground">
          <span>{props.keyLabel || t('forms.key-value.key')}</span>
          <span>{props.valueLabel || t('forms.key-value.value')}</span>
          <span className="w-8" />
        </div>
        {rows.map((row, i) => (
          <div key={i} className="grid grid-cols-[1fr_1fr_auto] gap-2">
            <Input
              aria-label={`${props.keyLabel} ${i + 1}`}
              placeholder={props.keyPlaceholder}
              disabled={!editable || (!props.editableKeys && i < toRows(field.value).length)}
              aria-invalid={field.invalid}
              value={row.key}
              onChange={(e) => update(rows.map((r, j) => (j === i ? { ...r, key: e.target.value } : r)))}
              onBlur={field.onBlur}
            />
            <Input
              aria-label={`${props.valueLabel} ${i + 1}`}
              placeholder={props.valuePlaceholder}
              disabled={!editable}
              aria-invalid={field.invalid}
              value={row.value}
              onChange={(e) => update(rows.map((r, j) => (j === i ? { ...r, value: e.target.value } : r)))}
              onBlur={field.onBlur}
            />
            {props.deletable && editable ? (
              <Button type="button" variant="ghost" size="icon" aria-label={t('forms.key-value.delete', { position: i + 1 })} onClick={() => update(rows.filter((_, j) => j !== i))}>
                <Trash2Icon />
              </Button>
            ) : (
              <span className="w-8" />
            )}
          </div>
        ))}
        {props.addable && editable && (
          <Button type="button" variant="outline" size="sm" className="self-start" onClick={() => setRows([...rows, { key: '', value: '' }])}>
            <PlusIcon />
            {props.addLabel || t('forms.key-value.add')}
          </Button>
        )}
      </div>
    </FieldShell>
  );
}
