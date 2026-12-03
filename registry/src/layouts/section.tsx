import { RenderNodes, type Node, type SectionProps } from '@tungsten-admin/core';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

const columns: Record<number, string> = {
  1: 'grid-cols-1',
  2: 'grid-cols-1 md:grid-cols-2',
  3: 'grid-cols-1 md:grid-cols-3',
  4: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-4',
};

export function Section({ node }: { node: Node }) {
  const props = node.props as SectionProps;

  return (
    <Card>
      {(props.heading || props.description) && (
        <CardHeader>
          {props.heading && <CardTitle>{props.heading}</CardTitle>}
          {props.description && <CardDescription>{props.description}</CardDescription>}
        </CardHeader>
      )}
      <CardContent>
        <div className={`grid gap-6 ${columns[props.columns] ?? columns[1]}`}>
          <RenderNodes nodes={node.children} />
        </div>
      </CardContent>
    </Card>
  );
}
