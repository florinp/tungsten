import { createContext, useContext, type ReactNode } from 'react';
import { CustomField, useCondition } from './field.js';
import { patchKey, useSchemaFormState } from './schema-form.js';
import { ScopeProvider, useScope } from './scope.js';
import type { Node } from './wire.gen.js';
import type { Registry } from './registry.js';

const RegistryContext = createContext<Registry | null>(null);

/** AdminProvider makes the renderer registry available to RenderNode. */
export function AdminProvider({ registry, children }: { registry: Registry; children: ReactNode }) {
  return <RegistryContext.Provider value={registry}>{children}</RegistryContext.Provider>;
}

/** useRegistry returns the renderer registry. */
export function useRegistry(): Registry {
  const registry = useContext(RegistryContext);
  if (!registry) throw new Error('Tungsten: render admin nodes inside <AdminProvider>.');

  return registry;
}

const warned = new Set<string>();

/** Wrap places a rendered node in its parent, such as in a grid cell. */
export type Wrap = (node: Node, element: ReactNode) => ReactNode;

export interface RenderNodeProps {
  node: Node;
  fallback?: ReactNode;
  /** wrap places the node in its parent; it is not called for hidden nodes. */
  wrap?: Wrap;
  [prop: string]: unknown;
}

/**
 * RenderNode renders node with the component registered for its type. Extra
 * props are passed through, such as the row a column renders. Inside a
 * schema form it applies the node's conditions: a hidden node renders
 * nothing, and a disabled one disables everything in it. A node the server
 * re-rendered is drawn as re-rendered. A node with no renderer renders
 * `fallback`, and logs a warning once per type.
 */
export function RenderNode({ node: original, ...rest }: RenderNodeProps) {
  const patches = useSchemaFormState()?.patches;
  const scope = useScope().path;
  // A patch for this repeater item wins over one for every item.
  const patched = (scope && patches?.[patchKey(original.id, scope)]) || patches?.[original.id] || original;

  return <Gate key={patched === original ? 'original' : 'patched'} node={patched} {...rest} />;
}

function Gate({ node, fallback = null, wrap, ...rest }: RenderNodeProps) {
  const scope = useScope();
  const visible = useCondition(node.visible, true);
  const disabled = useCondition(node.disabled, false);
  const Component = useRegistry().resolve(node);
  if (node.hidden || !visible) return null;

  let element: ReactNode;
  if (!Component) {
    const key = node.component ?? node.type;
    if (!warned.has(key)) {
      warned.add(key);
      console.warn(`Tungsten: no component renders "${key}". Install its registry item or register it in resources/js/tungsten.tsx.`);
    }
    element = <>{fallback}</>;
  } else if (node.component && node.path) {
    element = <CustomField node={node} component={Component} />;
  } else {
    element = <Component node={node} {...rest} />;
  }
  if (disabled && !scope.disabled) {
    element = <ScopeProvider scope={{ ...scope, disabled: true }}>{element}</ScopeProvider>;
  }

  return wrap ? wrap(node, element) : element;
}

/** RenderNodes renders each node in order. */
export function RenderNodes({ nodes, ...rest }: { nodes: Node[] | undefined; wrap?: Wrap; [prop: string]: unknown }) {
  return (
    <>
      {(nodes ?? []).map((node) => (
        <RenderNode key={node.id} node={node} {...rest} />
      ))}
    </>
  );
}
