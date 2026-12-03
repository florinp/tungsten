import { createContext, useContext, useEffect, type ReactNode } from 'react';
import { useController, useFormContext } from 'react-hook-form';
import { hydrate } from './form-state.js';
import { SchemaFormProvider, useSchemaForm, type SchemaFormState } from './schema-form.js';
import type { TableHandle } from './table-hooks.js';
import type { FilterProps, Node } from './wire.gen.js';

interface FiltersState {
  /** apply reloads the table with the filters' current state. */
  apply(): void;
}

const FiltersContext = createContext<FiltersState | null>(null);

/**
 * useTableFilters holds the table's filters in one form, so a filter's
 * changes wait for apply unless the filter is live. Custom form filters
 * render their fields inside it. The form follows the table's state when
 * the server changes it, such as after an indicator is removed.
 */
export function useTableFilters(table: TableHandle, node: Node) {
  const nodes = node.slots?.filters ?? [];
  const filters = table.data?.state.filters ?? {};
  // The form is never submitted: apply reloads the table instead.
  const { form, context } = useSchemaForm({
    action: '',
    method: 'post',
    defaultValues: filters,
    nodes,
    schema: `${node.id}.filter`,
  });

  const serialized = JSON.stringify(filters);
  useEffect(() => {
    form.reset(hydrate(filters, context.simple));
    // The state is compared by content: every reload parses a new object.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serialized]);

  const apply = () => table.setFilters(context.state());

  return {
    nodes,
    context,
    apply,
    reset: () => table.resetFilters(),
    /** active is how many indicators the applied filters show. */
    active: table.data?.state.indicators.length ?? 0,
  };
}

/** TableFiltersProvider makes the filters' form available to the filters. */
export function TableFiltersProvider({ value, children }: { value: { context: SchemaFormState; apply(): void }; children: ReactNode }) {
  return (
    <SchemaFormProvider value={value.context}>
      <FiltersContext.Provider value={{ apply: value.apply }}>{children}</FiltersContext.Provider>
    </SchemaFormProvider>
  );
}

/**
 * useFilter returns a filter's state in the filters' form. Setting it
 * applies the filters at once when the filter is live.
 */
export function useFilter<P extends FilterProps, V = unknown>(node: Node) {
  const props = node.props as P;
  const filters = useContext(FiltersContext);
  const { field } = useController({ name: props.name });

  return {
    props,
    value: field.value as V | undefined,
    setValue: (value: V) => {
      field.onChange(value);
      if (props.live) filters?.apply();
    },
  };
}

/**
 * useLiveFormFilter applies the filters shortly after a live form filter's
 * fields change.
 */
export function useLiveFormFilter(node: Node, delay = 500) {
  const props = node.props as FilterProps;
  const filters = useContext(FiltersContext);
  const form = useFormContext();

  useEffect(() => {
    if (!props.live || !filters) return;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const subscription = form.watch((_, { name }) => {
      if (!name?.startsWith(`${props.name}.`)) return;
      clearTimeout(timer);
      timer = setTimeout(() => filters.apply(), delay);
    });

    return () => {
      subscription.unsubscribe();
      clearTimeout(timer);
    };
  }, [props.live, props.name, filters, form, delay]);
}
