import { usePoll } from '@inertiajs/react';
import { useAdminPage } from './page.js';
import type { Node, WidgetProps } from './wire.gen.js';

/**
 * widgetDataProp is the prop that holds a widget's data:
 * data.tables.<id> for a table widget, else data.widgets.<id>.
 */
export function widgetDataProp(node: Node): string {
  const id = (node.props as WidgetProps).widgetId;

  return node.type === 'widget.table' ? `data.tables.${id}` : `data.widgets.${id}`;
}

/**
 * useWidget reads a widget's props and data. The data is undefined until
 * its deferred group loads; a widget with a poll interval reloads only its
 * own data on that interval (S5). A table widget's table polls itself.
 */
export function useWidget<T = unknown>(node: Node) {
  const props = node.props as WidgetProps;
  const page = useAdminPage();
  const prop = widgetDataProp(node);
  const data = page.props.data?.widgets?.[props.widgetId] as T | undefined;
  const pollMs = node.type === 'widget.table' ? 0 : (props.pollMs ?? 0);

  usePoll(pollMs, { only: [prop] }, { autoStart: pollMs > 0 });

  return { props, data, prop };
}
