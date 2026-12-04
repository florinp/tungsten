import {
  RenderNodes,
  SchemaFormProvider,
  unplacedErrors,
  useRecordState,
  useSchemaForm,
  useT,
  useUnsavedChanges,
  type FormProps,
  type Node,
} from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { createContext, useContext } from 'react';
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
import { linkSlot } from '@/components/tungsten/lib/slot';

/** FormChrome gives a wizard its form's submit label and state. */
export const FormChrome = createContext({ submitLabel: '', processing: false });

/** useFormChrome returns the surrounding form's submit label and state, for wizards. */
export function useFormChrome() {
  return useContext(FormChrome);
}

/** SchemaForm renders a page's create or edit form. */
export function SchemaForm({ node }: { node: Node }) {
  const props = node.props as FormProps;
  const t = useT();
  const record = useRecordState();
  const { form, submit, processing, errors, context, submitting } = useSchemaForm({
    action: props.action,
    method: props.method as 'post' | 'put',
    defaultValues: record,
    nodes: node.children,
    schema: node.id,
    patches: props.patches,
  });
  // Auth forms, such as sign-in, are unguarded: their links lead on.
  const guard = useUnsavedChanges(form.formState.isDirty && !props.unguarded, submitting);

  // Errors on paths no field shows would otherwise go unseen (ADR-004).
  const unplaced = Object.values(unplacedErrors(errors, node.children));
  // A wizard draws its own buttons, ending with the submit button.
  const wizard = node.children?.some((child) => child.type === 'layout.wizard');

  return (
    <SchemaFormProvider value={context}>
      <FormChrome.Provider value={{ submitLabel: props.submitLabel || t('forms.save'), processing }}>
        <form onSubmit={submit} noValidate className="flex flex-col gap-6">
          {unplaced.length > 0 && (
            <Alert variant="destructive">
              <AlertTitle>{t('forms.invalid')}</AlertTitle>
              <AlertDescription>{unplaced.join(' ')}</AlertDescription>
            </Alert>
          )}
          <RenderNodes nodes={node.children} />
          <div className="flex items-center gap-2">
            {!wizard && (
              <Button type="submit" disabled={processing}>
                {props.submitLabel || t('forms.save')}
              </Button>
            )}
            {props.cancelUrl && <Button variant="outline" {...linkSlot(<Link href={props.cancelUrl} />, t('forms.cancel'))} />}
          </div>
        </form>
      </FormChrome.Provider>
      <AlertDialog open={guard.pending} onOpenChange={(open: boolean) => !open && guard.stay()}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('forms.unsaved.title')}</AlertDialogTitle>
            <AlertDialogDescription>{t('forms.unsaved.description')}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('forms.unsaved.stay')}</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={guard.leave}>
              {t('forms.unsaved.leave')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </SchemaFormProvider>
  );
}
