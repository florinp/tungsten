import type { ActionProps, Node, Row } from '@tungsten-admin/core';
import { ActionButton } from '@/components/tungsten/actions/action-button';

/**
 * RecordActions renders a row's actions: links, and actions that run on the
 * server. Those with an icon show the icon alone, so a row's actions take
 * little of the table's width and look alike.
 */
export function RecordActions({ actions, row, tableId }: { actions: Node[]; row: Row; tableId: string }) {
  return (
    <div className="flex items-center justify-end gap-0.5">
      {actions.map((action) => {
        const state = row.actions[(action.props as ActionProps).name];
        if (!state) return null;

        return (
          <ActionButton
            key={action.id}
            action={action}
            url={state.url}
            disabled={state.disabled}
            reason={state.tooltip}
            iconOnly
            options={{ recordKey: row.key, recordTitle: row.title, only: [`data.tables.${tableId}`, `data.tabs.${tableId}`] }}
          />
        );
      })}
    </div>
  );
}
