import type { LinkProps, Node } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';

/** LinkNode is a small text link, such as "Forgot your password?" under a sign-in form. */
export function LinkNode({ node }: { node: Node }) {
  const props = node.props as LinkProps;

  return (
    <p className="text-sm">
      <Link href={props.url} className="text-muted-foreground underline-offset-4 hover:text-foreground hover:underline">
        {props.label}
      </Link>
    </p>
  );
}
