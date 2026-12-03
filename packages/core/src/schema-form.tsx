import { router } from '@inertiajs/react';
import { createContext, useContext, useEffect, useMemo, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import { FormProvider, useForm, type FieldValues, type UseFormReturn } from 'react-hook-form';
import { normalizeErrors, type Errors } from './errors.js';
import { belongsTo, dehydrate, formPath, hydrate, hydrateAt, simpleRepeaters } from './form-state.js';
import { postJSON } from './http.js';
import { LiveForm } from './live-form.js';
import { useAdminPage, useShared, useWirePage } from './page.js';
import { templatePath, type State } from './paths.js';
import type { ActionCall, EvalResult, Node } from './wire.gen.js';

/** SchemaFormState is what the components of a schema form share. */
export interface SchemaFormState {
  form: UseFormReturn<FieldValues>;
  /** The schema's ID, such as "form". */
  schema: string;
  /** The form's operation, such as "create", for conditions. */
  operation: string;
  /** Template paths of the simple repeaters. */
  simple: Set<string>;
  /** Nodes the server re-rendered, by patchKey. */
  patches: Record<string, Node>;
  /**
   * renumberItems moves the patches of the repeater at path (a concrete
   * state path) with its items: to maps an item's old index to its new one,
   * or to undefined for an item that is gone.
   */
  renumberItems(path: string, to: (index: number) => number | undefined): void;
  live: LiveForm;
  /** The server's validation errors, by form path. */
  errors: Errors;
  /** state returns the form's state as the server reads it. */
  state(): State;
  /** mounted names the action whose modal holds the form; unset for a page form. */
  mounted?: () => ActionCall;
}

const SchemaFormContext = createContext<SchemaFormState | null>(null);

/** useSchemaFormState returns the surrounding schema form, or null. */
export function useSchemaFormState(): SchemaFormState | null {
  return useContext(SchemaFormContext);
}

export interface SchemaFormOptions {
  /** URL the form submits to. */
  action: string;
  method: 'post' | 'put' | 'patch' | 'delete';
  /** The record's state, the form's starting values. */
  defaultValues: Record<string, unknown>;
  /** The form's nodes. */
  nodes?: Node[];
  /** The schema's ID; the default is "form". */
  schema?: string;
  /** Error bag for forms in action modals: "action:<action-id>". */
  errorBag?: string;
  /** Nodes rendered for single repeater items, from the form's props. */
  patches?: Node[];
  /** The form's operation, for conditions; the page's by default. */
  operation?: string;
  /** mounted names the action whose modal holds the form, for live fields and wizard steps. */
  mounted?: () => ActionCall;
  /** send submits the state instead of a visit to action, as an action modal does. */
  send?: (state: State, events: { onStart: () => void; onFinish: () => void }) => void;
}

/**
 * patchKey is where a re-rendered node is kept: by ID, and by the repeater
 * item it was rendered for when it has a scope, since items share IDs.
 */
export function patchKey(id: string, scope?: string): string {
  return scope ? `${scope}|${id}` : id;
}

/** renumber moves the patches inside the repeater at path to new item indexes. */
export function renumber(patches: Record<string, Node>, path: string, to: (index: number) => number | undefined): Record<string, Node> {
  const out: Record<string, Node> = {};
  for (const [key, node] of Object.entries(patches)) {
    if (!node.scope?.startsWith(`${path}.`)) {
      out[key] = node;
      continue;
    }
    const [head = '', ...rest] = node.scope.slice(path.length + 1).split('.');
    const index = to(Number(head));
    if (index === undefined) continue;
    const scope = [path, String(index), ...rest].join('.');
    out[patchKey(node.id, scope)] = { ...node, scope };
  }

  return out;
}

const keyed = (nodes: Node[]) => Object.fromEntries(nodes.map((n) => [patchKey(n.id, n.scope), n]));

/**
 * useSchemaForm holds a schema form's state in React Hook Form, sends its
 * live fields' changes to the server (ADR-002), submits it with an Inertia
 * visit, and shows the server's validation errors on the fields that sent
 * them. Render the form inside <SchemaFormProvider value={result.context}>.
 */
export function useSchemaForm({ action, method, defaultValues, nodes, schema = 'form', errorBag, patches: initial, operation, mounted, send }: SchemaFormOptions) {
  const simple = useMemo(() => simpleRepeaters(nodes), [nodes]);
  const form = useForm<FieldValues>({ defaultValues: hydrate(defaultValues, simple) });
  const [processing, setProcessing] = useState(false);
  const [patches, setPatches] = useState<Record<string, Node>>(() => keyed(initial ?? []));
  const page = useWirePage();
  const shared = useShared();
  const serverErrors = normalizeErrors(useAdminPage().props.errors, errorBag);
  const errors: Errors = Object.fromEntries(Object.entries(serverErrors).map(([path, message]) => [formPath(path, simple), message]));
  const shown = useRef<string[]>([]);
  const submitting = useRef(false);

  const state = () => dehydrate(form.getValues(), simple);

  const live = useMemo(
    () =>
      new LiveForm({
        page: { route: page.route, pageKey: page.recordKey ?? '', signature: page.signature },
        schema,
        state,
        mounted,
        request: async (body) => {
          const res = await postJSON<EvalResult>(`${shared.panel.path}/-/eval`, body);
          if (res.status !== 200 || !res.data) throw new Error(`Tungsten: the eval request answered ${res.status}.`);
          return res.data;
        },
        set: (path, value) =>
          form.setValue(formPath(path, simple), hydrateAt(path, value, simple), { shouldDirty: true, shouldValidate: false }),
        patch: (nodes) => setPatches((current) => ({ ...current, ...keyed(nodes) })),
        onError: (error) => console.warn(error),
      }),
    // The page's identity is fixed for the form's life.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [page.route, page.recordKey, page.signature, schema, simple],
  );

  const serialized = JSON.stringify(errors);
  useEffect(() => {
    for (const path of shown.current) {
      if (!(path in errors)) form.clearErrors(path);
    }
    const first = Object.keys(errors)[0];
    for (const [path, message] of Object.entries(errors)) {
      form.setError(path, { type: 'server', message }, { shouldFocus: path === first });
    }
    shown.current = Object.keys(errors);
    // Errors are compared by content: every visit parses a new object.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serialized]);

  const submit = form.handleSubmit(() => {
    submitting.current = true;
    const events = {
      onStart: () => setProcessing(true),
      onFinish: () => {
        submitting.current = false;
        setProcessing(false);
      },
    };
    if (send) return send(state(), events);
    router.visit(action, {
      method,
      data: state() as Record<string, never>,
      errorBag,
      preserveScroll: true,
      // Keep what the user typed when validation fails; otherwise the page
      // remounts with the record as saved.
      preserveState: 'errors',
      ...events,
    });
  });

  const context: SchemaFormState = {
    form,
    schema,
    operation: operation ?? page.operation ?? '',
    simple,
    patches,
    renumberItems: (path, to) => setPatches((current) => renumber(current, path, to)),
    live,
    errors,
    state,
    mounted,
  };

  return { form, submit, processing, errors, context, submitting };
}

/** SchemaFormProvider makes a schema form available to its fields. */
export function SchemaFormProvider({ value, children }: { value: SchemaFormState; children: ReactNode }) {
  return (
    <SchemaFormContext.Provider value={value}>
      <FormProvider {...value.form}>{children}</FormProvider>
    </SchemaFormContext.Provider>
  );
}

/** useLiveBusy reports whether a live request of the form is in flight. */
export function useLiveBusy(): boolean {
  const live = useSchemaFormState()?.live;

  return useSyncExternalStore(
    (fn) => live?.subscribe(fn) ?? (() => {}),
    () => live?.busy ?? false,
  );
}

/** fieldPaths returns the template paths of the fields in nodes. */
export function fieldPaths(nodes: Node[] | undefined): string[] {
  return (nodes ?? []).flatMap((n) => [...(n.path ? [n.path] : []), ...fieldPaths(n.children)]);
}

/**
 * unplacedErrors returns the errors on paths no field in nodes shows, which
 * a form shows above its fields so they are not missed (ADR-004).
 */
export function unplacedErrors(errors: Errors, nodes: Node[] | undefined): Errors {
  const paths = new Set(fieldPaths(nodes));

  return Object.fromEntries(
    Object.entries(errors).filter(([path]) => {
      const template = templatePath(path);
      return !paths.has(template) && !paths.has(template.replace(/\.value$/, ''));
    }),
  );
}

/**
 * countErrors returns how many of errors belong to fields inside node, such
 * as the fields of a tab, so the tab can be marked.
 */
export function countErrors(node: Node, errors: Record<string, unknown>): number {
  const paths = fieldPaths(node.children);

  return Object.keys(errors).filter((path) => belongsTo(path, paths)).length;
}
