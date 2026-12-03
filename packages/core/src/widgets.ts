import { router, usePoll } from '@inertiajs/react';
import { useState } from 'react';
import { useAdminPage } from './page.js';
import type { ChartWidgetProps, Node, WidgetProps } from './wire.gen.js';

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

/**
 * widgetFilterData is the reload data that picks value in a chart's
 * filter: the query widgets[<id>][filter], which Go reads (and checks
 * against the options) as c.Filter.
 */
export function widgetFilterData(widgetId: string, value: string) {
  return { widgets: { [widgetId]: { filter: value } } };
}

/**
 * useWidgetFilter holds a chart's filter value. Changing it reloads the
 * chart's data only, with the value in the URL, so a reload keeps it.
 */
export function useWidgetFilter(node: Node) {
  const props = node.props as ChartWidgetProps;
  const [value, setValue] = useState(props.filter ?? '');

  return {
    options: props.filters ?? [],
    value,
    setFilter: (next: string) => {
      setValue(next);
      router.reload({ only: [widgetDataProp(node)], data: widgetFilterData(props.widgetId, next) });
    },
  };
}
