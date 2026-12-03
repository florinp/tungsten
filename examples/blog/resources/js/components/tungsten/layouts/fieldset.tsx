import { RenderNodes, useScope, type FieldsetProps, type Node } from '@tungsten-admin/core';
import { FieldLegend, FieldSet } from '@/components/ui/field';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';

export function FieldsetLayout({ node }: { node: Node }) {
  const props = node.props as FieldsetProps;

  return (
    <FieldSet className="rounded-lg border p-4" disabled={useScope().disabled}>
      <FieldLegend className="px-1">{props.legend}</FieldLegend>
      <div className={gridClasses(props.columns)}>
        <RenderNodes nodes={node.children} wrap={gridItem} />
      </div>
    </FieldSet>
  );
}
