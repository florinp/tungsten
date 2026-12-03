import type { CustomPageProps, Node } from '@tungsten-admin/core';
import { Link } from '@inertiajs/react';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

type Board = Record<string, { id: number; title: string }[]>;

/**
 * PostBoard is the blog's custom page component, registered as
 * "app.post-board" with the kind "page". Go's panel.Page("post-board")
 * passes the columns as config and the posts as data.
 */
export function PostBoard({ node }: { node: Node }) {
  const props = node.props as CustomPageProps;
  const columns = (props.config as { columns: string[] }).columns;
  const board = (props.data ?? {}) as Board;

  return (
    <div className="grid gap-4 md:grid-cols-2">
      {columns.map((status) => (
        <Card key={status}>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="capitalize">{status}</CardTitle>
            <Badge variant="secondary">{board[status]?.length ?? 0}</Badge>
          </CardHeader>
          <CardContent className="flex flex-col gap-2">
            {(board[status] ?? []).map((post) => (
              <Link key={post.id} href={`/admin/posts/${post.id}/edit`} className="rounded-md border px-3 py-2 text-sm hover:bg-muted">
                {post.title}
              </Link>
            ))}
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
