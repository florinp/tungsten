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
import { Loader2Icon } from 'lucide-react';
import { createContext, useContext, useEffect, useRef, useState, type ReactNode, type RefObject } from 'react';
import { toast } from 'sonner';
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
import { cn } from '@/lib/utils';

/** FormChrome gives a wizard its form's submit label and state. */
export const FormChrome = createContext({ submitLabel: '', processing: false });

/** useFormChrome returns the surrounding form's submit label and state, for wizards. */
export function useFormChrome() {
  return useContext(FormChrome);
}

const focusable = 'input:not([type=hidden]), textarea, select, button, [contenteditable=true], [tabindex]:not([tabindex="-1"])';

/**
 * useRevealErrors shows where a submit failed: once the submit finishes
 * with errors, it scrolls the first field marked invalid (or the errors no
 * field shows) into view, focuses it, and says in a toast that the form
 * was not saved. The view would otherwise stay at the submit button.
 */
function useRevealErrors(form: RefObject<HTMLFormElement | null>, processing: boolean, errorCount: number) {
  const t = useT();
  const was = useRef(false);
  const count = useRef(errorCount);
  count.current = errorCount;

  useEffect(() => {
    const finished = was.current && !processing;
    was.current = processing;
    if (!finished) return;
    let frame = 0;
    // The fields mark themselves invalid a render after the errors arrive.
    frame = requestAnimationFrame(() => {
      frame = requestAnimationFrame(() => {
        if (count.current === 0) return;
        const marked = form.current?.querySelectorAll<HTMLElement>('[data-invalid="true"], [data-slot=alert]') ?? [];
        const first = [...marked].find((el) => el.getClientRects().length > 0);
        if (first) {
          const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
          first.scrollIntoView({ block: 'center', behavior: still ? 'auto' : 'smooth' });
          first.querySelector<HTMLElement>(focusable)?.focus({ preventScroll: true });
        }
        toast.error(t('forms.invalid'), { description: t.choice('forms.invalid.fields', count.current) });
      });
    });
    return () => cancelAnimationFrame(frame);
    // Only the end of a submit reveals errors, not each change to them.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [processing]);
}

/**
 * FormButtons is the row of buttons that ends a form. While that end is
 * below the screen, the row floats at the bottom of it, on a background
 * with a line above; at the form's end it is a plain row.
 */
function FormButtons({ children }: { children: ReactNode }) {
  const end = useRef<HTMLDivElement>(null);
  const [floating, setFloating] = useState(false);

  useEffect(() => {
    if (!end.current) return;
    const observer = new IntersectionObserver(([entry]) => {
      if (entry) setFloating(!entry.isIntersecting && entry.boundingClientRect.top > 0);
    });
    observer.observe(end.current);
    return () => observer.disconnect();
  }, []);

  return (
    <>
      {/* The margins take the padding back, so floating moves nothing; the pixel at each side covers the outline of the cards behind. */}
      <div data-floating={floating || undefined} className={cn('sticky bottom-0 z-10 -mx-px -my-3 flex items-center gap-2 border-y border-transparent px-px py-3', floating && 'border-t-border bg-background')}>
        {children}
      </div>
      <div ref={end} aria-hidden="true" className="pointer-events-none absolute -bottom-3 h-px w-px" />
    </>
  );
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
  const ref = useRef<HTMLFormElement>(null);
  useRevealErrors(ref, processing, Object.keys(errors).length);

  return (
    <SchemaFormProvider value={context}>
      <FormChrome.Provider value={{ submitLabel: props.submitLabel || t('forms.save'), processing }}>
        <form ref={ref} onSubmit={submit} noValidate className="relative flex flex-col gap-6">
          {unplaced.length > 0 && (
            <Alert variant="destructive">
              <AlertTitle>{t('forms.invalid')}</AlertTitle>
              <AlertDescription>{unplaced.join(' ')}</AlertDescription>
            </Alert>
          )}
          <RenderNodes nodes={node.children} />
          {(!wizard || props.cancelUrl) && (
            <FormButtons>
              {!wizard && (
                <Button type="submit" disabled={processing} aria-busy={processing}>
                  {processing && <Loader2Icon className="animate-spin" aria-hidden="true" />}
                  {props.submitLabel || t('forms.save')}
                </Button>
              )}
              {props.cancelUrl && <Button variant="outline" {...linkSlot(<Link href={props.cancelUrl} />, t('forms.cancel'))} />}
            </FormButtons>
          )}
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
