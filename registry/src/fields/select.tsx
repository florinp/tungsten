import { useFieldProps, useOptionsSearch, useT, type FieldProps, type Node, type Option, type SelectProps } from '@tungsten-admin/core';
import { CheckIcon, ChevronsUpDownIcon, LoaderIcon, XIcon } from 'lucide-react';
import { useRef, useState, type KeyboardEvent } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { selectRoot, slot } from '@/components/tungsten/lib/slot';

type Value = string | string[] | null;

export function SelectField({ node }: { node: Node }) {
  const field = useFieldProps<SelectProps, Value>(node);
  const props = field.node.props;
  if (props.searchable || props.multiple) return <SearchSelect field={field} />;

  return <PlainSelect field={field} />;
}

function PlainSelect({ field }: { field: FieldProps<SelectProps, Value> }) {
  const props = field.node.props;
  const t = useT();
  const { disabled, ...control } = controlProps(field);
  const value = typeof field.value === 'string' ? field.value : '';

  return (
    <FieldShell field={field}>
      <Select
        {...selectRoot(props.options)}
        name={field.path}
        value={value}
        onValueChange={(next: unknown) => field.onChange(typeof next === 'string' && next !== '' ? next : null)}
        disabled={disabled || field.readOnly}
      >
        <SelectTrigger {...control} className="w-full">
          <SelectValue placeholder={props.placeholder || t('forms.select.placeholder')} />
        </SelectTrigger>
        <SelectContent>
          {props.options.map((option) => (
            <SelectItem key={option.value} value={option.value} disabled={option.disabled}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </FieldShell>
  );
}

/**
 * SearchSelect is a select with a search box: the options are filtered in
 * the browser, or searched on the server for a remote select, and a
 * multiple select shows its choices as chips.
 */
function SearchSelect({ field }: { field: FieldProps<SelectProps, Value> }) {
  const props = field.node.props;
  const t = useT();
  const [open, setOpen] = useState(false);
  const [term, setTerm] = useState('');
  const [active, setActive] = useState(0);
  // Labels of options picked from search results, which the props don't hold.
  const known = useRef(new Map<string, string>());
  const remote = useOptionsSearch(field.node.id, term, open && Boolean(props.remote));
  const editable = !field.disabled && !field.readOnly;

  const chosen = Array.isArray(field.value) ? field.value : typeof field.value === 'string' && field.value !== '' ? [field.value] : [];
  for (const option of props.options) known.current.set(option.value, option.label);
  const label = (value: string) => known.current.get(value) ?? value;

  const needle = term.trim().toLowerCase();
  const options: Option[] = props.remote ? remote.options : props.options.filter((o) => !needle || o.label.toLowerCase().includes(needle));
  const listbox = `${field.id}-options`;

  const pick = (option: Option) => {
    if (option.disabled) return;
    known.current.set(option.value, option.label);
    if (props.multiple) {
      field.onChange(chosen.includes(option.value) ? chosen.filter((v) => v !== option.value) : [...chosen, option.value]);
      return;
    }
    // Picking the chosen option again clears an optional select.
    field.onChange(chosen[0] === option.value && !field.required ? null : option.value);
    setOpen(false);
  };
  const remove = (value: string) => field.onChange(props.multiple ? chosen.filter((v) => v !== value) : null);

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      const step = event.key === 'ArrowDown' ? 1 : -1;
      setActive((i) => (options.length ? (i + step + options.length) % options.length : 0));
    } else if (event.key === 'Enter') {
      event.preventDefault();
      const option = options[active];
      if (option) pick(option);
    }
  };

  const { disabled, ...control } = controlProps(field);

  return (
    <FieldShell field={field}>
      <div className="flex flex-col gap-2">
        {props.multiple && chosen.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {chosen.map((value) => (
              <Badge key={value} variant="secondary" className="gap-1">
                {label(value)}
                {editable && (
                  <button type="button" aria-label={t('forms.select.remove', { option: label(value) })} onClick={() => remove(value)}>
                    <XIcon className="size-3" />
                  </button>
                )}
              </Badge>
            ))}
          </div>
        )}
        <Popover
          open={open}
          onOpenChange={(next: boolean) => {
            setOpen(next);
            if (!next) {
              setTerm('');
              field.onBlur();
            }
          }}
        >
          <PopoverTrigger
            {...slot(
              <Button
                type="button"
                variant="outline"
                role="combobox"
                aria-expanded={open}
                aria-controls={listbox}
                {...control}
                disabled={disabled || !editable}
                className="w-full justify-between font-normal"
              />,
              <>
                <span className={!props.multiple && chosen[0] ? 'truncate' : 'truncate text-muted-foreground'}>
                  {!props.multiple && chosen[0] ? label(chosen[0]) : props.placeholder || t('forms.select.placeholder')}
                </span>
                <ChevronsUpDownIcon className="opacity-50" />
              </>,
            )}
          />
          <PopoverContent className="w-72 p-0" align="start">
            <div className="border-b p-2">
              <Input
                autoFocus
                type="search"
                role="searchbox"
                aria-label={t('forms.select.search')}
                aria-controls={listbox}
                placeholder={t('forms.select.search')}
                value={term}
                onChange={(event) => {
                  setTerm(event.target.value);
                  setActive(0);
                }}
                onKeyDown={onKeyDown}
              />
            </div>
            <div id={listbox} role="listbox" aria-multiselectable={props.multiple || undefined} className="max-h-64 overflow-y-auto p-1">
              {props.remote && remote.loading && (
                <p className="flex items-center gap-2 px-2 py-1.5 text-sm text-muted-foreground">
                  <LoaderIcon className="size-4 animate-spin" />
                  {t('forms.select.searching')}
                </p>
              )}
              {!(props.remote && remote.loading) && options.length === 0 && <p className="px-2 py-1.5 text-sm text-muted-foreground">{t('forms.select.empty')}</p>}
              {options.map((option, index) => {
                const selected = chosen.includes(option.value);
                return (
                  <div
                    key={option.value}
                    role="option"
                    aria-selected={selected}
                    aria-disabled={option.disabled || undefined}
                    data-active={index === active || undefined}
                    onMouseEnter={() => setActive(index)}
                    onMouseDown={(event) => event.preventDefault()}
                    onClick={() => pick(option)}
                    className="flex cursor-default items-center gap-2 rounded-md px-2 py-1.5 text-sm select-none data-[active]:bg-accent data-[active]:text-accent-foreground aria-disabled:opacity-50"
                  >
                    <CheckIcon className={`size-4 ${selected ? '' : 'invisible'}`} />
                    {option.label}
                  </div>
                );
              })}
              {props.remote && remote.hasMore && <p className="px-2 py-1.5 text-xs text-muted-foreground">{t('forms.select.more')}</p>}
            </div>
          </PopoverContent>
        </Popover>
      </div>
    </FieldShell>
  );
}
