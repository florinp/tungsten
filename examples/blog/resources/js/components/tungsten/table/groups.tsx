import { useRegistry, useT, type RowGroup } from '@tungsten-admin/core';
import { ArrowDownWideNarrowIcon, ArrowUpNarrowWideIcon, ChevronDownIcon, ChevronRightIcon } from 'lucide-react';
import { Fragment, useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { TableBody, TableCell, TableRow } from '@/components/ui/table';
import { selectRoot } from '@/components/tungsten/lib/slot';
import type { PartProps } from '@/components/tungsten/table/table';

// Radix selects can't hold an empty value.
const DEFAULT = '__default';

/**
 * TableGroups draws the page's rows under a heading per group. Each group
 * collapses; its count and summaries cover all its records, on every page.
 */
export function TableGroups({ node, parts }: PartProps) {
  const t = useT();
  const registry = useRegistry();
  const data = parts.table.data;
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  if (!data) return null;
  const Summaries = registry.resolve({ id: `${node.id}.table.summaries`, type: 'table.summaries' });
  const groups = data.groups ?? [];

  return (
    <TableBody>
      {groups.map((group: RowGroup) => {
        const closed = collapsed[group.key] ?? false;
        const rows = data.rows.filter((row) => row.group === group.key);
        return (
          <Fragment key={group.key}>
            <TableRow className="bg-muted/50 hover:bg-muted/50">
              <TableCell colSpan={parts.span} className="py-1.5">
                <button
                  type="button"
                  className="flex w-full items-center gap-2 text-start"
                  aria-expanded={!closed}
                  aria-label={t(closed ? 'tables.groups.expand' : 'tables.groups.collapse', { title: group.title })}
                  onClick={() => setCollapsed((c) => ({ ...c, [group.key]: !closed }))}
                >
                  {closed ? <ChevronRightIcon className="size-4 rtl:rotate-180" /> : <ChevronDownIcon className="size-4" />}
                  <span className="font-medium">{group.title}</span>
                  {group.count >= 0 && <Badge variant="secondary">{t.choice('tables.groups.count', group.count)}</Badge>}
                  {group.description && <span className="truncate text-xs text-muted-foreground">{group.description}</span>}
                </button>
              </TableCell>
            </TableRow>
            {!closed && rows.map(parts.row)}
            {!closed && Summaries && group.summaries && <Summaries node={node} parts={parts} group={group} />}
          </Fragment>
        );
      })}
    </TableBody>
  );
}

/** GroupSelector picks the column the rows are grouped by, and the groups' order. */
export function GroupSelector({ parts }: PartProps) {
  const t = useT();
  const { table } = parts;
  const groups = table.props.groups ?? [];
  const fallback = table.props.defaultGroup ?? '';
  // "" is the default group; "none" turns it off.
  const raw = table.group || fallback;
  const current = raw === 'none' ? '' : raw.replace(/^-/, '');
  const desc = raw.startsWith('-');
  const pick = (name: string, descending: boolean) => {
    const next = name === '' ? (fallback ? 'none' : '') : `${descending ? '-' : ''}${name}`;
    table.setGroup(next === fallback ? '' : next);
  };
  const options = [{ value: DEFAULT, label: t('tables.groups.ungrouped') }, ...groups.map((g) => ({ value: g.name, label: g.label }))];

  return (
    <div className="flex items-center gap-1">
      <Select {...selectRoot(options)} value={current || DEFAULT} onValueChange={(v: unknown) => pick(v === DEFAULT || v == null ? '' : String(v), desc)}>
        <SelectTrigger size="sm" aria-label={t('tables.groups.label')}>
          <span className="text-muted-foreground">{t('tables.groups.label')}:</span>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {options.map((o) => (
            <SelectItem key={o.value} value={o.value}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {current && (
        <Button variant="outline" size="icon-sm" aria-label={`${t('tables.groups.direction')}: ${t(desc ? 'tables.groups.descending' : 'tables.groups.ascending')}`} onClick={() => pick(current, !desc)}>
          {desc ? <ArrowDownWideNarrowIcon /> : <ArrowUpNarrowWideIcon />}
        </Button>
      )}
    </div>
  );
}

