import type { LinkProps, Node } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { linkSlot, slot } from '@/components/tungsten/lib/slot';

/**
 * LinkNode is a small text link, such as "Forgot your password?" under a
 * sign-in form. A link whose method is "post", such as "Sign out", posts.
 */
export function LinkNode({ node }: { node: Node }) {
  const props = node.props as LinkProps;
  const post = props.method === 'post';

  return (
    <p className="text-sm">
      <Link
        href={props.url}
        method={post ? 'post' : undefined}
        as={post ? 'button' : undefined}
        className="cursor-pointer text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
      >
        {props.label}
      </Link>
    </p>
  );
}

/** LinkButton draws a link as a small outlined button, such as "Set up" on the MFA page. */
export function LinkButton({ link }: { link: LinkProps }) {
  const post = link.method === 'post';

  return post ? (
    <Button variant="outline" size="sm" {...slot(<Link href={link.url} method="post" as="button" />, link.label)} />
  ) : (
    <Button variant="outline" size="sm" {...linkSlot(<Link href={link.url} />, link.label)} />
  );
}
