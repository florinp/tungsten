import { useQueryBuilder, useT, type Node, type QueryNode, type QueryPath } from '@tungsten-admin/core';
import { PlusIcon, Trash2Icon } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldLabel, FieldLegend, FieldSet } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { checkedProps, selectRoot } from '@/components/tungsten/lib/slot';
import { cn } from '@/lib/utils';

type Builder = ReturnType<typeof useQueryBuilder>;

/**
 * QueryBuilderFilter edits a tree of rules: groups whose rules must all
 * match, or any of them, nested as deep as the filter allows. Like other
 * filters, the rules apply with the filters' Apply button. The server
 * checks every rule against the filter's constraints.
 */
export function QueryBuilderFilter({ node }: { node: Node }) {
  const qb = useQueryBuilder(node);

  return (
    <FieldSet className="gap-2">
      <FieldLegend variant="label">{qb.props.label}</FieldLegend>
      <Group qb={qb} group={qb.root} path={[]} />
    </FieldSet>
  );
}

function Group({ qb, group, path }: { qb: Builder; group: QueryNode; path: QueryPath }) {
  const t = useT();
  const rules = group.rules ?? [];
  const type = group.type === 'or' ? 'or' : 'and';

  return (
    <div className={cn('flex flex-col gap-2', path.length > 0 && 'rounded-md border border-dashed p-2')}>
      <div className="flex items-center gap-2">
        <Choice
          label={`${t('tables.query.match-all')} / ${t('tables.query.match-any')}`}
          hideLabel
          value={type}
          options={[
            { value: 'and', label: t('tables.query.match-all') },
            { value: 'or', label: t('tables.query.match-any') },
          ]}
          onChange={(v) => qb.setType(path, v === 'or' ? 'or' : 'and')}
        />
        {path.length > 0 && (
          <Button type="button" variant="ghost" size="icon-sm" className="ms-auto" aria-label={t('tables.query.remove-group')} onClick={() => qb.remove(path)}>
            <Trash2Icon />
          </Button>
        )}
      </div>
      {rules.length === 0 && path.length === 0 && <p className="text-xs text-muted-foreground">{t('tables.query.empty')}</p>}
      {rules.map((child, i) => (
        <div key={i} className="flex flex-col gap-2">
          {i > 0 && <span className="text-xs font-medium text-muted-foreground uppercase">{t(`tables.query.${type}`)}</span>}
          {child.type ? <Group qb={qb} group={child} path={[...path, i]} /> : <Rule qb={qb} rule={child} path={[...path, i]} />}
        </div>
      ))}
      <div className="flex flex-wrap gap-2">
        <Button type="button" variant="outline" size="sm" disabled={qb.full} onClick={() => qb.addRule(path)}>
          <PlusIcon />
          {t('tables.query.add-rule')}
        </Button>
        {qb.canNest(path) && (
          <Button type="button" variant="ghost" size="sm" disabled={qb.full} onClick={() => qb.addGroup(path)}>
            <PlusIcon />
            {t('tables.query.add-group')}
          </Button>
        )}
      </div>
      {qb.full && path.length === 0 && <p className="text-xs text-muted-foreground">{t('tables.query.limit', { max: qb.props.maxRules })}</p>}
    </div>
  );
}

function Rule({ qb, rule, path }: { qb: Builder; rule: QueryNode; path: QueryPath }) {
  const t = useT();
  const constraint = qb.props.constraints.find((c) => c.name === rule.constraint);
  const operator = qb.operatorOf(rule);
  const id = `${qb.props.name}.${path.join('.')}`;

  return (
    <div className="flex flex-col gap-2 rounded-md border bg-muted/30 p-2">
      <div className="flex items-center gap-2">
        <Choice
          label={t('tables.query.constraint')}
          hideLabel
          value={rule.constraint ?? ''}
          options={qb.props.constraints.map((c) => ({ value: c.name, label: c.label }))}
          onChange={(v) => qb.setConstraint(path, v)}
        />
        <Button type="button" variant="ghost" size="icon-sm" aria-label={t('tables.query.remove-rule')} onClick={() => qb.remove(path)}>
          <Trash2Icon />
        </Button>
      </div>
      {constraint && (
        <Choice
          label={t('tables.query.operator')}
          hideLabel
          value={rule.operator ?? ''}
          options={constraint.operators.map((o) => ({ value: o.name, label: rule.not ? o.notLabel : o.label }))}
          onChange={(v) => qb.setOperator(path, v)}
        />
      )}
      {operator && <Value id={id} qb={qb} rule={rule} path={path} />}
      <Field orientation="horizontal">
        <Switch id={`${id}.not`} size="sm" {...checkedProps(Boolean(rule.not), (not) => qb.setNot(path, not))} />
        <FieldLabel htmlFor={`${id}.not`} className="text-xs font-normal">
          {operator?.notLabel ?? ''}
        </FieldLabel>
      </Field>
    </div>
  );
}

function Value({ id, qb, rule, path }: { id: string; qb: Builder; rule: QueryNode; path: QueryPath }) {
  const t = useT();
  const operator = qb.operatorOf(rule)!;
  const value = rule.value;
  const text = typeof value === 'string' ? value : '';
  const set = (v: string | string[]) => qb.setValue(path, v);
  const label = t('tables.query.value');

  switch (operator.input) {
    case 'none':
      return null;
    case 'select':
      return <Choice label={label} hideLabel value={text} options={operator.options ?? []} onChange={set} placeholder />;
    case 'multiselect': {
      const chosen = Array.isArray(value) ? (value as string[]) : [];
      return (
        <FieldSet className="gap-1">
          <FieldLegend className="sr-only">{label}</FieldLegend>
          {(operator.options ?? []).map((o) => (
            <Field key={o.value} orientation="horizontal">
              <Checkbox id={`${id}.${o.value}`} {...checkedProps(chosen.includes(o.value), (on) => set(on ? [...chosen, o.value] : chosen.filter((v) => v !== o.value)))} />
              <FieldLabel htmlFor={`${id}.${o.value}`} className="font-normal">
                {o.label}
              </FieldLabel>
            </Field>
          ))}
        </FieldSet>
      );
    }
  }
  const types = { text: 'text', number: 'number', date: 'date', month: 'month', year: 'number' } as const;

  return (
    <Input
      type={types[operator.input]}
      aria-label={label}
      value={text}
      min={operator.input === 'year' ? 1 : undefined}
      max={operator.input === 'year' ? 9999 : undefined}
      step={operator.input === 'number' ? 'any' : undefined}
      maxLength={operator.input === 'text' ? 200 : undefined}
      onChange={(e) => set(e.target.value)}
    />
  );
}

// Radix selects can't hold an empty value.
const NONE = '__none';

function Choice({ label, hideLabel, value, options, onChange, placeholder }: { label: string; hideLabel?: boolean; value: string; options: { value: string; label: string }[]; onChange: (value: string) => void; placeholder?: boolean }) {
  const t = useT();
  const items = placeholder ? [{ value: NONE, label: t('forms.select.placeholder') }, ...options] : options;

  return (
    <Select {...selectRoot(items)} value={value || (placeholder ? NONE : '')} onValueChange={(next: unknown) => onChange(next === NONE || next == null ? '' : String(next))}>
      <SelectTrigger size="sm" className="w-full min-w-0" aria-label={hideLabel ? label : undefined}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {items.map((o) => (
          <SelectItem key={o.value} value={o.value}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
