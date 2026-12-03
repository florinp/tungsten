import { useRunAction, type ActionProps, type Node, type Row } from '@tungsten-admin/core';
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

type Variant = 'default' | 'destructive' | 'ghost';

function variant(color: string): Variant {
  return color === 'danger' ? 'destructive' : color === 'primary' ? 'default' : 'ghost';
}

/** RecordActions renders a row's actions: links, and actions that run on the server. */
export function RecordActions({ actions, row, tableId }: { actions: Node[]; row: Row; tableId: string }) {
  return (
    <div className="flex items-center justify-end gap-1">
      {actions.map((action) => {
        const state = row.actions[(action.props as ActionProps).name];
        if (!state) return null;

        return <RecordAction key={action.id} action={action} url={state.url} disabled={state.disabled} recordKey={row.key} tableId={tableId} />;
      })}
    </div>
  );
}

function RecordAction({ action, url, disabled, recordKey, tableId }: { action: Node; url?: string; disabled: boolean; recordKey: string; tableId: string }) {
  const props = action.props as ActionProps;
  const { run, isRunning } = useRunAction();
  const [open, setOpen] = useState(false);
  const content = (
    <>
      <Icon name={props.icon} />
      {props.label}
    </>
  );

  if (props.kind === 'url' && url) {
    return <Button variant="ghost" size="sm" {...linkSlot(<Link href={url} />, content)} />;
  }

  const execute = () =>
    run(action, {
      recordKey,
      only: [`data.tables.${tableId}`],
      onSuccess: () => setOpen(false),
    });

  if (!props.requiresConfirmation) {
    return (
      <Button variant={variant(props.color) === 'destructive' ? 'destructive' : 'ghost'} size="sm" disabled={disabled || isRunning(action, recordKey)} onClick={execute}>
        {content}
      </Button>
    );
  }

  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger {...slot(<Button variant={variant(props.color) === 'destructive' ? 'destructive' : 'ghost'} size="sm" disabled={disabled} />, content)} />
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{props.modalHeading || props.label}</AlertDialogTitle>
          {props.modalDescription && <AlertDialogDescription>{props.modalDescription}</AlertDialogDescription>}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction variant={variant(props.color) === 'destructive' ? 'destructive' : 'default'} disabled={isRunning(action, recordKey)} onClick={execute}>
            {props.modalSubmitLabel || props.label}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
