import { useRunAction, type ActionProps, type Node, type RunActionOptions } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { useState } from 'react';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/tungsten/lib/icons';
import { linkSlot, slot } from '@/components/tungsten/lib/slot';

type Variant = 'default' | 'destructive' | 'outline' | 'ghost';

export interface ActionButtonProps {
  action: Node;
  /** url is where a link action goes; record actions get it per row. */
  url?: string;
  disabled?: boolean;
  /** variant is the button's look when the action's colour doesn't set one. */
  variant?: Variant;
  /** options are passed to the run, such as the record or the selection. */
  options?: RunActionOptions;
}

/**
 * ActionButton renders an action: a link, or a button that runs it on the
 * server, after a confirmation dialog when the action asks for one.
 */
export function ActionButton({ action, url, disabled = false, variant = 'ghost', options = {} }: ActionButtonProps) {
  const props = action.props as ActionProps;
  const { run, isRunning } = useRunAction();
  const [open, setOpen] = useState(false);
  const look: Variant = props.color === 'danger' ? 'destructive' : props.color === 'primary' ? 'default' : variant;
  const running = isRunning(action, options.recordKey);
  const content = (
    <>
      <Icon name={props.icon} />
      {props.label}
    </>
  );

  const link = url ?? props.url;
  if (props.kind === 'url' && link) {
    return <Button variant={look} size="sm" {...linkSlot(<Link href={link} />, content)} />;
  }

  const execute = () =>
    run(action, {
      ...options,
      onSuccess: () => {
        setOpen(false);
        options.onSuccess?.();
      },
    });

  if (!props.requiresConfirmation) {
    return (
      <Button variant={look} size="sm" disabled={disabled || running} onClick={execute}>
        {content}
      </Button>
    );
  }

  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger {...slot(<Button variant={look} size="sm" disabled={disabled} />, content)} />
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{props.modalHeading || props.label}</AlertDialogTitle>
          {props.modalDescription && <AlertDialogDescription>{props.modalDescription}</AlertDialogDescription>}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction variant={look === 'destructive' ? 'destructive' : 'default'} disabled={running} onClick={execute}>
            {props.modalSubmitLabel || props.label}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
