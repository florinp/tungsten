import { RenderNodes, type GroupProps, type Node } from '@tungsten-admin/core';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';

/** GroupLayout holds components that share conditions; it draws nothing itself. */
export function GroupLayout({ node }: { node: Node }) {
  const props = node.props as GroupProps;

  return (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
}
