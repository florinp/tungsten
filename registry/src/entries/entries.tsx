import {
  RenderNodes,
  useT,
  type ColorEntryProps,
  type EntryProps,
  type EntryValue,
  type IconEntryProps,
  type ImageEntryProps,
  type KeyValueEntryProps,
  type Node,
  type RepeatableEntryProps,
  type TextEntryProps,
} from '@tungsten-admin/core';
import { CheckIcon, CopyIcon } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';
import { prose } from '@/components/tungsten/lib/prose';
import { slot } from '@/components/tungsten/lib/slot';
import { badgeColor, textColor } from '@/components/tungsten/lib/theme';
import { cn } from '@/lib/utils';

/** Infolist lays out a record's entries, as a form lays out its fields. */
export function Infolist({ node }: { node: Node }) {
  return (
    <div className="flex flex-col gap-6">
      <RenderNodes nodes={node.children} />
    </div>
  );
}

function CopyButton({ text }: { text: string }) {
  const t = useT();
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard?.writeText(text).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    });
  };

  return (
    <Button type="button" variant="ghost" size="icon-xs" onClick={copy} aria-label={t(copied ? 'entries.copied' : 'entries.copy')}>
      {copied ? <CheckIcon /> : <CopyIcon />}
    </Button>
  );
}

/**
 * EntryFrame shows an entry's label, its value or the placeholder when it
 * is blank, a copy button and the helper text.
 */
export function EntryFrame({ props, blank, copy, children }: { props: EntryProps; blank?: boolean; copy?: string; children: ReactNode }) {
  let value: ReactNode = blank ? <span className="text-muted-foreground">{props.placeholder}</span> : children;
  if (props.tooltip && !blank) {
    value = (
      <Tooltip>
        <TooltipTrigger {...slot(<span className="inline-flex max-w-full" />, value)} />
        <TooltipContent>{props.tooltip}</TooltipContent>
      </Tooltip>
    );
  }

  return (
    <div className={cn('flex min-w-0 gap-1.5 text-sm', props.inlineLabel ? 'flex-row items-baseline gap-3' : 'flex-col')}>
      {!props.hiddenLabel && <dt className={cn('font-medium text-muted-foreground', props.inlineLabel && 'w-1/3 shrink-0')}>{props.label}</dt>}
      <dd className="flex min-w-0 flex-col gap-1">
        <div className="flex min-w-0 items-center gap-1">
          {value}
          {props.copyable && !blank && copy && <CopyButton text={copy} />}
        </div>
        {props.helperText && <p className="text-xs text-muted-foreground">{props.helperText}</p>}
      </dd>
    </div>
  );
}

function linked(value: EntryValue, newTab: boolean | undefined, content: ReactNode): ReactNode {
  if (!value.url) return content;

  return (
    <a href={value.url} className="underline-offset-4 hover:underline" {...(newTab ? { target: '_blank', rel: 'noopener noreferrer' } : {})}>
      {content}
    </a>
  );
}

function withTooltip(value: EntryValue, content: ReactNode): ReactNode {
  if (!value.tooltip) return content;

  return (
    <Tooltip>
      <TooltipTrigger {...slot(<span className="inline-flex" />, content)} />
      <TooltipContent>{value.tooltip}</TooltipContent>
    </Tooltip>
  );
}

function TextValue({ value, badge }: { value: EntryValue; badge?: boolean }) {
  if (badge) {
    return (
      <Badge variant="outline" className={badgeColor(value.color)}>
        <Icon name={value.icon} />
        {value.text}
      </Badge>
    );
  }

  return (
    <span className={cn('inline-flex min-w-0 items-center gap-1.5 break-words', textColor(value.color))}>
      <Icon name={value.icon} className="size-4 shrink-0" />
      {value.text}
    </span>
  );
}

/** TextEntry shows a formatted value, or a list of them, as text or badges. */
export function TextEntry({ node }: { node: Node }) {
  const props = node.props as TextEntryProps;
  const { value } = props;
  const items = value.items;
  let content: ReactNode;
  if (items && items.length > 0) {
    const shown = items.map((item, i) => <span key={i}>{withTooltip(item, <TextValue value={item} badge={props.badge} />)}</span>);
    content = props.bulleted ? (
      <ul className="list-disc ps-5">
        {shown.map((item, i) => (
          <li key={i}>{item}</li>
        ))}
      </ul>
    ) : (
      <span className={cn('flex flex-wrap', props.badge ? 'gap-1' : 'gap-x-1')}>
        {props.badge ? shown : shown.flatMap((item, i) => (i === 0 ? [item] : [<span key={`sep${i}`}>,</span>, item]))}
      </span>
    );
  } else if (value.html) {
    // Rendered Markdown or rich text, sanitized on the server.
    content = <div className={prose} dangerouslySetInnerHTML={{ __html: value.html }} />;
  } else {
    content = withTooltip(value, <TextValue value={value} badge={props.badge} />);
  }

  return (
    <EntryFrame props={props} blank={!value.text} copy={value.copy}>
      {linked(value, props.newTab, content)}
    </EntryFrame>
  );
}

const iconSizes: Record<string, string> = { sm: 'size-4', md: 'size-5', lg: 'size-6' };

/** IconEntry shows an icon for the value; its text labels it for screen readers. */
export function IconEntry({ node }: { node: Node }) {
  const props = node.props as IconEntryProps;
  const { value } = props;

  return (
    <EntryFrame props={props} blank={!value.icon}>
      {linked(
        value,
        props.newTab,
        <span className={cn('inline-flex', textColor(value.color))} role="img" aria-label={value.text}>
          <Icon name={value.icon} className={iconSizes[props.size] ?? iconSizes.md} />
        </span>,
      )}
    </EntryFrame>
  );
}

/** ImageEntry shows one image or a row of them. */
export function ImageEntry({ node }: { node: Node }) {
  const props = node.props as ImageEntryProps;
  const t = useT();

  return (
    <EntryFrame props={props} blank={props.images.length === 0}>
      <span className={cn('flex flex-wrap items-center', props.stacked ? '-space-x-2' : 'gap-2')}>
        {props.images.map((image) => (
          <img
            key={image.src}
            src={image.src}
            alt={image.alt ?? ''}
            loading="lazy"
            className={cn('object-cover', props.circular ? 'rounded-full' : 'rounded-md', props.stacked && 'ring-2 ring-background')}
            style={{ height: props.size, width: props.circular || props.stacked ? props.size : 'auto', maxWidth: '100%' }}
          />
        ))}
        {props.more ? <span className="ps-3 text-xs text-muted-foreground">{t('entries.more', { count: props.more })}</span> : null}
      </span>
    </EntryFrame>
  );
}

/** ColorEntry shows a colour swatch with its value. */
export function ColorEntry({ node }: { node: Node }) {
  const props = node.props as ColorEntryProps;
  const { value } = props;

  return (
    <EntryFrame props={props} blank={!value.text} copy={value.copy}>
      <span className="inline-flex items-center gap-2">
        <span className="size-5 rounded-sm border" style={{ backgroundColor: value.text }} aria-hidden="true" />
        <span className="font-mono text-xs">{value.text}</span>
      </span>
    </EntryFrame>
  );
}

/** KeyValueEntry shows an object's keys and values as a table. */
export function KeyValueEntry({ node }: { node: Node }) {
  const props = node.props as KeyValueEntryProps;

  return (
    <EntryFrame props={props} blank={props.rows.length === 0}>
      <div className="w-full overflow-hidden rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{props.keyLabel}</TableHead>
              <TableHead>{props.valueLabel}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {props.rows.map((row) => (
              <TableRow key={row.key}>
                <TableCell className="font-medium">{row.key}</TableCell>
                <TableCell className="whitespace-normal">{row.value}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </EntryFrame>
  );
}

/** RepeatableEntry shows the entries of each item of a list, in cards. */
export function RepeatableEntry({ node }: { node: Node }) {
  const props = node.props as RepeatableEntryProps;

  return (
    <EntryFrame props={props} blank={props.items.length === 0}>
      <div className={cn(gridClasses(props.columns), 'w-full gap-3')}>
        {props.items.map((item, i) => {
          const entries = (
            <dl className="grid gap-4">
              <RenderNodes nodes={item} wrap={gridItem} />
            </dl>
          );
          return props.contained ? (
            <Card key={i} size="sm">
              <CardContent>{entries}</CardContent>
            </Card>
          ) : (
            <div key={i}>{entries}</div>
          );
        })}
      </div>
    </EntryFrame>
  );
}
