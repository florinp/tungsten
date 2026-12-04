import type { Cell, ColumnProps, IconColumnProps, ImageColumnProps, Node } from '@tungsten-admin/core';
import type { ReactNode } from 'react';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Icon } from '@/components/tungsten/lib/icons';
import { prose } from '@/components/tungsten/lib/prose';
import { slot } from '@/components/tungsten/lib/slot';
import { badgeColor, textColor } from '@/components/tungsten/lib/theme';
import { cn } from '@/lib/utils';

export interface CellProps {
  node: Node;
  cell?: Cell;
}

/** CellShell links a cell to its URL and shows its tooltip. */
function CellShell({ node, cell, children }: CellProps & { children: ReactNode }) {
  const props = node.props as ColumnProps;
  let content = children;
  if (cell?.url) {
    content = (
      <a
        href={cell.url}
        className="underline-offset-4 hover:underline"
        {...(props.newTab ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
      >
        {content}
      </a>
    );
  }
  if (!cell?.tooltip) return <>{content}</>;

  return (
    <Tooltip>
      <TooltipTrigger {...slot(<span className="inline-flex" />, content)} />
      <TooltipContent>{cell.tooltip}</TooltipContent>
    </Tooltip>
  );
}

/** TextCell shows text, with an optional icon, colour and description. */
export function TextCell({ node, cell }: CellProps) {
  if (!cell?.text && !cell?.description) return null;
  if (cell.html) {
    // Rendered Markdown or rich text, sanitized on the server.
    return (
      <CellShell node={node} cell={cell}>
        <div className={cn(prose, 'max-w-prose whitespace-normal')} dangerouslySetInnerHTML={{ __html: cell.html }} />
      </CellShell>
    );
  }

  return (
    <CellShell node={node} cell={cell}>
      <span className="inline-flex flex-col gap-0.5">
        <span className={cn('inline-flex items-center gap-1.5', textColor(cell.color))}>
          <Icon name={cell.icon} className="size-4 shrink-0" />
          {cell.text}
        </span>
        {cell.description && <span className="text-xs text-muted-foreground">{cell.description}</span>}
      </span>
    </CellShell>
  );
}

/** BadgeCell shows the value as a coloured badge. */
export function BadgeCell({ node, cell }: CellProps) {
  if (!cell?.text) return null;
  // A list, such as a post's tags, is a badge for each item.
  const items = cell.items?.length ? cell.items : [cell.text];

  return (
    <CellShell node={node} cell={cell}>
      <span className="inline-flex flex-wrap gap-1">
        {items.map((item, i) => (
          <Badge key={i} variant="outline" className={badgeColor(cell.color)}>
            <Icon name={cell.icon} />
            {item}
          </Badge>
        ))}
      </span>
    </CellShell>
  );
}

const iconSizes: Record<string, string> = { sm: 'size-4', md: 'size-5', lg: 'size-6' };

/** IconCell shows an icon; the cell's text labels it for screen readers. */
export function IconCell({ node, cell }: CellProps) {
  const props = node.props as IconColumnProps;
  if (!cell?.icon) return null;

  return (
    <CellShell node={node} cell={cell}>
      <span className={cn('inline-flex', textColor(cell.color))} role="img" aria-label={cell.text}>
        <Icon name={cell.icon} className={iconSizes[props.size] ?? iconSizes.md} />
      </span>
    </CellShell>
  );
}

/** ImageCell shows an image from a URL. */
export function ImageCell({ node, cell }: CellProps) {
  const props = node.props as ImageColumnProps;
  if (!cell?.image) return null;

  return (
    <CellShell node={node} cell={cell}>
      <img
        src={cell.image}
        alt={cell.text}
        width={props.size}
        height={props.size}
        loading="lazy"
        className={cn('object-cover', props.circular ? 'rounded-full' : 'rounded-md')}
        style={{ width: props.size, height: props.size }}
      />
    </CellShell>
  );
}

/** ColorCell shows a colour swatch with its value. */
export function ColorCell({ node, cell }: CellProps) {
  if (!cell?.text) return null;

  return (
    <CellShell node={node} cell={cell}>
      <span className="inline-flex items-center gap-2">
        <span className="size-4 rounded-sm border" style={{ backgroundColor: cell.text }} aria-hidden="true" />
        <span className="font-mono text-xs">{cell.text}</span>
      </span>
    </CellShell>
  );
}
