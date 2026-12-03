import type { ActionsProps, Node } from '@tungsten-admin/core';
import { ActionButton } from '@/components/tungsten/actions/action-button';

const justify: Record<string, string> = {
  start: 'justify-start',
  center: 'justify-center',
  end: 'justify-end',
  between: 'justify-between',
};

/** ActionsLayout renders a row of actions placed in a form (layout.Actions). */
export function ActionsLayout({ node }: { node: Node }) {
  const props = node.props as ActionsProps;

  return (
    <div className={`flex flex-wrap items-center gap-2 ${justify[props.alignment] ?? 'justify-start'}`}>
      {node.children?.map((action) => <ActionButton key={action.id} action={action} variant="outline" />)}
    </div>
  );
}
