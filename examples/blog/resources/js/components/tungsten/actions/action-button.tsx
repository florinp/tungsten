import { useActions, type ActionProps, type Node, type RunActionOptions } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import type { ReactElement } from 'react';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Icon } from '@/components/tungsten/lib/icons';
import { linkSlot, slot } from '@/components/tungsten/lib/slot';
import { cn } from '@/lib/utils';

type Variant = 'default' | 'destructive' | 'outline' | 'ghost';

export interface ActionButtonProps {
  action: Node;
  /** url is where a link action goes; record actions get it per row. */
  url?: string;
  disabled?: boolean;
  /** variant is the button's look when the action's colour doesn't set one. */
  variant?: Variant;
  size?: 'sm' | 'default';
  /**
   * iconOnly shows an action that has an icon as the icon alone, named for
   * screen readers and in a tooltip. A table's row actions use it, so they
   * leave the columns room.
   */
  iconOnly?: boolean;
  /** options are passed to the action, such as the record or the selection. */
  options?: RunActionOptions;
}

/**
 * ActionButton renders an action: a link, or a button that opens the
 * action's modal or confirmation, or runs it at once (ADR-007).
 */
export function ActionButton({ action, url, disabled = false, variant = 'ghost', size = 'sm', iconOnly = false, options = {} }: ActionButtonProps) {
  const props = action.props as ActionProps;
  const { open, isRunning } = useActions();
  const compact = iconOnly && Boolean(props.icon);
  const danger = props.color === 'danger';
  // An icon-only danger action is as quiet as its neighbours, only red.
  const look: Variant = compact ? 'ghost' : danger ? 'destructive' : props.color === 'primary' ? 'default' : variant;
  const style = {
    variant: look,
    size: compact ? (size === 'sm' ? 'icon-sm' : 'icon') : size,
    className: cn(compact && danger && 'text-destructive hover:bg-destructive/10 hover:text-destructive dark:hover:bg-destructive/20'),
    'aria-label': compact ? props.label : undefined,
  } as const;
  const content = (
    <>
      <Icon name={props.icon} />
      {!compact && props.label}
    </>
  );

  const link = url ?? props.url;
  const button: ReactElement =
    props.kind === 'url' && link ? (
      <Button {...style} {...linkSlot(<Link href={link} />, content)} />
    ) : (
      <Button type="button" {...style} disabled={disabled || isRunning(action, options.recordKey)} onClick={() => open(action, options)}>
        {content}
      </Button>
    );
  if (!compact) return button;

  return (
    <Tooltip>
      <TooltipTrigger {...slot(button)} />
      <TooltipContent>{props.label}</TooltipContent>
    </Tooltip>
  );
}
