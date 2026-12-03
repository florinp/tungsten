import { useT, type ErrorProps, type Node } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { linkSlot } from '@/components/tungsten/lib/slot';

/** ErrorPage is the body of an error page: the status, what went wrong, and ways back. */
export function ErrorPage({ node }: { node: Node }) {
  const props = node.props as ErrorProps;
  const t = useT();

  return (
    <div className="flex flex-col items-center gap-4 py-12 text-center">
      <p className="text-5xl font-semibold tracking-tight text-muted-foreground tabular-nums">{props.status}</p>
      <h1 className="text-2xl font-semibold tracking-tight">{props.title}</h1>
      {props.message && <p className="max-w-md text-muted-foreground">{props.message}</p>}
      <div className="flex flex-wrap items-center justify-center gap-2">
        <Button variant="outline" onClick={() => window.history.back()}>
          {t('errors.back')}
        </Button>
        {props.homeUrl && <Button {...linkSlot(<Link href={props.homeUrl} />, t('errors.home'))} />}
      </div>
    </div>
  );
}
