import type { ComponentType } from 'react';
import type { Node } from './wire.gen.js';

export type ComponentKind = 'field' | 'column' | 'entry' | 'layout' | 'widget' | 'action-modal' | 'page';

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

/**
 * optInItems maps the node types whose renderers come in opt-in registry
 * items to those items, which `laravel tungsten:install --with <item>`
 * installs (ADR-003).
 */
export const optInItems: Record<string, string> = {
  'field.rich-editor': 'rich-editor',
  'field.markdown-editor': 'markdown-editor',
  'field.code-editor': 'code-editor',
  'field.builder': 'builder',
  'builder.block': 'builder',
  'filter.query-builder': 'query-builder',
  'shell.global-search': 'global-search',
  'table.groups': 'table-grouping',
  'table.summaries': 'table-summaries',
  'table.reorder': 'table-reorder',
};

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
  const kinds: Record<string, ComponentKind> = {};
  for (const [key, entry] of Object.entries(config.components ?? {})) {
    if (typeof entry === 'function' || !('component' in entry)) {
      byKey[key] = entry as AnyComponent;
    } else {
      byKey[key] = entry.component;
      kinds[key] = entry.kind;
    }
  }
  const warned = new Set<string>();

  return {
    resolve(node) {
      if (node.component) {
        // Go sends the kind it uses the key as; a registration with
        // another kind is a mistake worth a warning, not a crash.
        const used = (node.props as { kind?: unknown } | undefined)?.kind;
        const registered = kinds[node.component];
        if (registered && typeof used === 'string' && used !== registered && !warned.has(node.component)) {
          warned.add(node.component);
          console.warn(`Tungsten: "${node.component}" is registered as a ${registered} in tungsten.tsx, but the server uses it as a ${used}.`);
        }
        return byKey[node.component];
      }

      return byType[node.type];
    },
  };
}
