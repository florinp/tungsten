import { RenderNodes, type GridProps, type Node } from '@tungsten-admin/core';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';

/** GridLayout lays its components out in columns, with no chrome. */
export function GridLayout({ node }: { node: Node }) {
  const props = node.props as GridProps;

  return (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
}
