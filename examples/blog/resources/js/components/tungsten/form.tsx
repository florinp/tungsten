import { RenderNodes, useRecordState, useSchemaForm, type FormProps, type Node } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { FormProvider } from 'react-hook-form';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { linkSlot } from '@/components/tungsten/lib/slot';

/** SchemaForm renders a page's create or edit form. */
export function SchemaForm({ node }: { node: Node }) {
  const props = node.props as FormProps;
  const record = useRecordState();
  const { form, submit, processing, errors } = useSchemaForm({
    action: props.action,
    method: props.method as 'post' | 'put',
    defaultValues: record,
  });

  // Errors on paths no field shows would otherwise go unseen (ADR-004).
  const paths = new Set(collectPaths(node.children));
  const unplaced = Object.entries(errors).filter(([path]) => !paths.has(path));

  return (
    <FormProvider {...form}>
      <form onSubmit={submit} noValidate className="flex flex-col gap-6">
        {unplaced.length > 0 && (
          <Alert variant="destructive">
            <AlertTitle>The form could not be saved.</AlertTitle>
            <AlertDescription>{unplaced.map(([, message]) => message).join(' ')}</AlertDescription>
          </Alert>
        )}
        <RenderNodes nodes={node.children} />
        <div className="flex items-center gap-2">
          <Button type="submit" disabled={processing}>
            {props.submitLabel}
          </Button>
          {props.cancelUrl && <Button variant="outline" {...linkSlot(<Link href={props.cancelUrl} />, "Cancel")} />}
        </div>
      </form>
    </FormProvider>
  );
}

function collectPaths(nodes: Node[] | undefined): string[] {
  return (nodes ?? []).flatMap((n) => [...(n.path ? [n.path] : []), ...collectPaths(n.children)]);
}
