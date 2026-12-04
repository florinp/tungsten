import {
  HookSlot,
  RenderNodes,
  SchemaFormProvider,
  unplacedErrors,
  useActionForm,
  useActions,
  useActionStack,
  useT,
  type ActionEntry,
  type ActionModal,
  type ActionProps,
} from '@tungsten-admin/core';
import { useEffect, useState, type ReactNode } from 'react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { ActionButton } from '@/components/tungsten/actions/action-button';
import { FormChrome } from '@/components/tungsten/form';

// Literal class names, so Tailwind finds them.
const dialogWidths: Record<string, string> = {
  sm: 'sm:max-w-sm',
  md: 'sm:max-w-md',
  lg: 'sm:max-w-lg',
  xl: 'sm:max-w-xl',
  '2xl': 'sm:max-w-2xl',
  '3xl': 'sm:max-w-3xl',
  '4xl': 'sm:max-w-4xl',
  '5xl': 'sm:max-w-5xl',
  full: 'sm:max-w-[calc(100%-2rem)]',
};
const sheetWidths: Record<string, string> = {
  sm: 'data-[side=right]:sm:max-w-sm',
  md: 'data-[side=right]:sm:max-w-md',
  lg: 'data-[side=right]:sm:max-w-lg',
  xl: 'data-[side=right]:sm:max-w-xl',
  '2xl': 'data-[side=right]:sm:max-w-2xl',
  '3xl': 'data-[side=right]:sm:max-w-3xl',
  '4xl': 'data-[side=right]:sm:max-w-4xl',
  '5xl': 'data-[side=right]:sm:max-w-5xl',
  full: 'data-[side=right]:sm:max-w-full',
};

/**
 * ActionModals renders the open actions as nested dialogs: modal forms,
 * slide-overs and confirmations (ADR-007). Each layer renders the next one
 * inside its popup, so the dialogs nest: Escape and a click outside close
 * the top layer only.
 */
export function ActionModals() {
  const entries = useActionStack();

  return <Layer entries={entries} index={0} />;
}

function Layer({ entries, index }: { entries: ActionEntry[]; index: number }): ReactNode {
  const entry = entries[index];
  if (!entry) return null;
  const props = entry.action.props as ActionProps;
  const next = entries[index + 1];
  const child = next ? <Layer key={next.key} entries={entries} index={index + 1} /> : null;

  if (props.modal) return <ModalLayer entry={entry} modal={props.modal}>{child}</ModalLayer>;
  if (props.requiresConfirmation) return <Confirmation entry={entry}>{child}</Confirmation>;

  // An action that runs at once shows nothing while it runs.
  return child;
}

/** Confirmation asks before running an action with no form. */
function Confirmation({ entry, children }: { entry: ActionEntry; children: ReactNode }) {
  const { run, close } = useActions();
  const [busy, setBusy] = useState(false);
  const t = useT();
  const props = entry.action.props as ActionProps;

  return (
    <AlertDialog open onOpenChange={(open: boolean) => !open && !busy && close(entry.key)}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{props.modalHeading || props.label}</AlertDialogTitle>
          {/* A record action from a table row names its record, so the user can see which one it is about. */}
          {entry.recordTitle && <p className="line-clamp-2 text-sm font-medium break-words">{entry.recordTitle}</p>}
          <AlertDialogDescription>{props.modalDescription || t('actions.modal.confirm')}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={busy}>{t('actions.cancel')}</AlertDialogCancel>
          <AlertDialogAction
            variant={props.color === 'danger' ? 'destructive' : 'default'}
            disabled={busy}
            onClick={() => run(entry.key, {}, { onStart: () => setBusy(true), onFinish: () => setBusy(false) })}
          >
            {props.modalSubmitLabel || props.label}
          </AlertDialogAction>
        </AlertDialogFooter>
        {children}
      </AlertDialogContent>
    </AlertDialog>
  );
}

/** ModalLayer is an action's modal form, as a dialog or a slide-over. */
function ModalLayer({ entry, modal, children }: { entry: ActionEntry; modal: ActionModal; children: ReactNode }) {
  const { close } = useActions();
  const [dirty, setDirty] = useState(false);
  const [asking, setAsking] = useState(false);
  const t = useT();
  const props = entry.action.props as ActionProps;
  const heading = modal.heading || props.label;
  const tryClose = () => (modal.confirmClose && dirty ? setAsking(true) : close(entry.key));

  const body =
    entry.status === 'ready' && entry.mount ? (
      <ActionForm entry={entry} modal={modal} slideOver={!!modal.slideOver} onDirty={setDirty} onCancel={tryClose} />
    ) : entry.status === 'failed' ? (
      <Alert variant="destructive">
        <AlertTitle>{t('actions.modal.load-failed')}</AlertTitle>
        <AlertDescription>{entry.message}</AlertDescription>
      </Alert>
    ) : (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label={t('actions.modal.loading')}>
        <Skeleton className="h-4 w-1/3" />
        <Skeleton className="h-9 w-full" />
        <Skeleton className="h-4 w-1/4" />
        <Skeleton className="h-9 w-full" />
      </div>
    );

  const confirmClose = (
    <AlertDialog open={asking} onOpenChange={(open: boolean) => !open && setAsking(false)}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{t('actions.modal.unsaved.title')}</AlertDialogTitle>
          <AlertDialogDescription>{t('actions.modal.unsaved.description')}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>{t('actions.modal.unsaved.keep')}</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => close(entry.key)}>
            {t('actions.modal.unsaved.discard')}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );

  if (modal.slideOver) {
    return (
      <Sheet open onOpenChange={(open: boolean) => !open && tryClose()}>
        <SheetContent side="right" className={`w-full ${sheetWidths[modal.width] ?? sheetWidths.md}`}>
          <SheetHeader>
            <SheetTitle>{heading}</SheetTitle>
            {modal.description && <SheetDescription>{modal.description}</SheetDescription>}
          </SheetHeader>
          {entry.status === 'ready' ? body : <div className="px-4">{body}</div>}
          {confirmClose}
          {children}
        </SheetContent>
      </Sheet>
    );
  }

  return (
    <Dialog open onOpenChange={(open: boolean) => !open && tryClose()}>
      <DialogContent className={`max-h-[calc(100dvh-2rem)] ${dialogWidths[modal.width] ?? dialogWidths.lg}`}>
        <DialogHeader>
          <DialogTitle>{heading}</DialogTitle>
          {modal.description && <DialogDescription>{modal.description}</DialogDescription>}
        </DialogHeader>
        {body}
        {confirmClose}
        {children}
      </DialogContent>
    </Dialog>
  );
}

interface ActionFormProps {
  entry: ActionEntry;
  modal: ActionModal;
  slideOver: boolean;
  onDirty: (dirty: boolean) => void;
  onCancel: () => void;
}

/**
 * ActionForm is a mounted modal's form. Its errors come from the action's
 * own error bag, so they never mark the page form behind it (ADR-004).
 * Nested modals render outside the <form>, so their submits stay theirs.
 */
function ActionForm({ entry, modal, slideOver, onDirty, onCancel }: ActionFormProps) {
  const { form, submit, processing, errors, context } = useActionForm(entry);
  const t = useT();
  const mount = entry.mount!;
  const unplaced = Object.values(unplacedErrors(errors, mount.form));
  // A wizard draws its own buttons, ending with the submit button.
  const wizard = mount.form.some((node) => node.type === 'layout.wizard');
  const dirty = form.formState.isDirty;
  useEffect(() => onDirty(dirty), [dirty, onDirty]);

  const Footer = slideOver ? SheetFooter : DialogFooter;
  const buttons = (
    <Footer>
      {(mount.footer ?? []).length > 0 && (
        <div className="me-auto flex flex-wrap items-center gap-2">
          {mount.footer!.map((action) => (
            <ActionButton key={action.id} action={action} variant="outline" size="default" />
          ))}
        </div>
      )}
      <Button type="button" variant="outline" onClick={onCancel}>
        {modal.cancelLabel || t('actions.cancel')}
      </Button>
      {modal.submitLabel && !wizard && (
        <Button type="submit" variant={modal.danger ? 'destructive' : 'default'} disabled={processing}>
          {modal.submitLabel}
        </Button>
      )}
    </Footer>
  );

  return (
    <SchemaFormProvider value={context}>
      <FormChrome.Provider value={{ submitLabel: modal.submitLabel || t('actions.submit'), processing }}>
        <form onSubmit={submit} noValidate className="flex min-h-0 flex-1 flex-col gap-4">
          <div className={`flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto ${slideOver ? 'px-4' : '-mx-1 px-1'}`}>
            {unplaced.length > 0 && (
              <Alert variant="destructive">
                <AlertTitle>{t('forms.invalid')}</AlertTitle>
                <AlertDescription>{unplaced.join(' ')}</AlertDescription>
              </Alert>
            )}
            <HookSlot name="modal.schema.before" />
            <RenderNodes nodes={mount.form} />
            <HookSlot name="modal.schema.after" />
          </div>
          {buttons}
        </form>
      </FormChrome.Provider>
    </SchemaFormProvider>
  );
}
