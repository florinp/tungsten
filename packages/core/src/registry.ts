import type { ComponentType } from 'react';
import type { Node } from './wire.gen.js';

export type ComponentKind = 'field' | 'column' | 'entry' | 'layout' | 'widget' | 'action-modal';

// Renderers receive different props per node type, so the registry stores
// them loosely and each caller states the props it passes.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type AnyComponent = ComponentType<any>;

export type ComponentEntry = AnyComponent | { kind: ComponentKind; component: AnyComponent };

export interface AdminConfig {
  /** Custom components by key, referenced from Go as form.Custom("app.rating", ...). */
  components?: Record<string, ComponentEntry>;
  /** Replacements for built-in renderers, keyed by node type such as "field.toggle". */
  overrides?: Record<string, AnyComponent>;
}

/** defineAdmin declares the app's custom components, in resources/js/tungsten.tsx. */
export function defineAdmin(config: AdminConfig): AdminConfig {
  return config;
}

export interface Registry {
  /** resolve finds the component that renders node, or undefined. */
  resolve(node: Pick<Node, 'type' | 'component'> & Partial<Node>): AnyComponent | undefined;
}

/** createRegistry combines the installed renderers with the app's config. */
export function createRegistry(builtins: Record<string, AnyComponent>, config: AdminConfig = {}): Registry {
  const byType = { ...builtins, ...config.overrides };
  const byKey: Record<string, AnyComponent> = {};
  for (const [key, entry] of Object.entries(config.components ?? {})) {
    byKey[key] = typeof entry === 'function' || !('component' in entry) ? (entry as AnyComponent) : entry.component;
  }

  return {
    resolve(node) {
      if (node.component) return byKey[node.component];

      return byType[node.type];
    },
  };
}
