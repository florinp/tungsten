import { createContext, useContext, type ReactNode } from 'react';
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

/**
 * RenderNode renders node with the component registered for its type. Extra
 * props are passed through, such as the row a column renders. A node with
 * no renderer renders `fallback`, and logs a warning once per type.
 */
export function RenderNode({ node, fallback = null, ...rest }: { node: Node; fallback?: ReactNode; [prop: string]: unknown }) {
  const Component = useRegistry().resolve(node);
  if (!Component) {
    const key = node.component ?? node.type;
    if (!warned.has(key)) {
      warned.add(key);
      console.warn(`Tungsten: no component renders "${key}". Install its registry item or register it in resources/js/tungsten.tsx.`);
    }

    return <>{fallback}</>;
  }

  return <Component node={node} {...rest} />;
}

/** RenderNodes renders each node in order. */
export function RenderNodes({ nodes, ...rest }: { nodes: Node[] | undefined; [prop: string]: unknown }) {
  return (
    <>
      {(nodes ?? []).map((node) => (
        <RenderNode key={node.id} node={node} {...rest} />
      ))}
    </>
  );
}
