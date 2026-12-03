import { useActions, type ActionProps, type Node, type RunActionOptions } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/tungsten/lib/icons';
import { linkSlot } from '@/components/tungsten/lib/slot';

type Variant = 'default' | 'destructive' | 'outline' | 'ghost';

export interface ActionButtonProps {
  action: Node;
  /** url is where a link action goes; record actions get it per row. */
  url?: string;
  disabled?: boolean;
  /** variant is the button's look when the action's colour doesn't set one. */
  variant?: Variant;
  size?: 'sm' | 'default';
  /** options are passed to the action, such as the record or the selection. */
  options?: RunActionOptions;
}

/**
 * ActionButton renders an action: a link, or a button that opens the
 * action's modal or confirmation, or runs it at once (ADR-007).
 */
export function ActionButton({ action, url, disabled = false, variant = 'ghost', size = 'sm', options = {} }: ActionButtonProps) {
  const props = action.props as ActionProps;
  const { open, isRunning } = useActions();
  const look: Variant = props.color === 'danger' ? 'destructive' : props.color === 'primary' ? 'default' : variant;
  const content = (
    <>
      <Icon name={props.icon} />
      {props.label}
    </>
  );

  const link = url ?? props.url;
  if (props.kind === 'url' && link) {
    return <Button variant={look} size={size} {...linkSlot(<Link href={link} />, content)} />;
  }

  return (
    <Button type="button" variant={look} size={size} disabled={disabled || isRunning(action, options.recordKey)} onClick={() => open(action, options)}>
      {content}
    </Button>
  );
}
