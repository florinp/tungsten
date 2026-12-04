import {
  RenderNodes,
  useFilter,
  useLiveFormFilter,
  useT,
  type DateRangeFilterProps,
  type FilterProps,
  type Node,
  type SelectFilterProps,
  type TernaryFilterProps,
} from '@tungsten-admin/core';
import { useId } from 'react';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldLabel, FieldSet, FieldLegend } from '@/components/ui/field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { DateButton } from '@/components/tungsten/lib/date-button';
import { checkedProps, selectRoot } from '@/components/tungsten/lib/slot';

// Radix selects can't hold an empty value, so "any" has a value of its own.
const ANY = '__any';

function Choice({ label, value, options, onChange }: { label: string; value: string; options: { value: string; label: string }[]; onChange: (value: string) => void }) {
  const id = useId();

  return (
    <Field>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Select {...selectRoot(options)} value={value || ANY} onValueChange={(next: unknown) => onChange(next === ANY || next == null ? '' : String(next))}>
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </Field>
  );
}

/** SelectFilter picks one option, or several as checkboxes. */
export function SelectFilter({ node }: { node: Node }) {
  const { props, value, setValue } = useFilter<SelectFilterProps, string | string[]>(node);

  if (props.multiple) {
    const selected = Array.isArray(value) ? value : [];
    return (
      <FieldSet className="gap-2">
        <FieldLegend variant="label">{props.label}</FieldLegend>
        {props.options.map((option) => (
          <Field key={option.value} orientation="horizontal">
            <Checkbox
              id={`${node.id}.${option.value}`}
              {...checkedProps(selected.includes(option.value), (checked) =>
                setValue(checked ? [...selected, option.value] : selected.filter((v) => v !== option.value)),
              )}
            />
            <FieldLabel htmlFor={`${node.id}.${option.value}`} className="font-normal">
              {option.label}
            </FieldLabel>
          </Field>
        ))}
      </FieldSet>
    );
  }

  return (
    <Choice
      label={props.label}
      value={typeof value === 'string' ? value : ''}
      options={[{ value: ANY, label: props.placeholder }, ...props.options.map((o) => ({ value: o.value, label: o.label }))]}
      onChange={setValue}
    />
  );
}

/** TernaryFilter picks yes, no or either. */
export function TernaryFilter({ node }: { node: Node }) {
  const { props, value, setValue } = useFilter<TernaryFilterProps, string>(node);

  return (
    <Choice
      label={props.label}
      value={value ?? ''}
      options={[
        { value: ANY, label: props.placeholder },
        { value: '1', label: props.trueLabel },
        { value: '0', label: props.falseLabel },
      ]}
      onChange={setValue}
    />
  );
}

/** DateRangeFilter picks the first and last day records may fall on. */
export function DateRangeFilter({ node }: { node: Node }) {
  const { props, value, setValue } = useFilter<DateRangeFilterProps, { from?: string; until?: string }>(node);
  const range = value ?? {};
  const t = useT();

  return (
    <FieldSet className="gap-2">
      <FieldLegend variant="label">{props.label}</FieldLegend>
      <div className="grid grid-cols-2 gap-2">
        {/* The same calendar as a form's date fields, so every date filter looks alike. */}
        <DateButton
          aria-label={t('tables.filters.date-from', { label: props.label })}
          value={range.from ?? ''}
          max={range.until || undefined}
          placeholder={t('forms.date.placeholder')}
          onChange={(from) => setValue({ ...range, from: from || undefined })}
        />
        <DateButton
          aria-label={t('tables.filters.date-until', { label: props.label })}
          value={range.until ?? ''}
          min={range.from || undefined}
          placeholder={t('forms.date.placeholder')}
          onChange={(until) => setValue({ ...range, until: until || undefined })}
        />
      </div>
    </FieldSet>
  );
}

/** FormFilter shows a custom filter's fields. */
export function FormFilter({ node }: { node: Node }) {
  const props = node.props as FilterProps;
  useLiveFormFilter(node);

  return (
    <FieldSet className="gap-2">
      <FieldLegend variant="label">{props.label}</FieldLegend>
      <RenderNodes nodes={node.children ?? []} />
    </FieldSet>
  );
}
