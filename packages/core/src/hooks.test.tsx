// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AdminProvider } from './context.js';
import { HookSlot, hookNodes } from './hooks.js';
import { createRegistry } from './registry.js';
import type { Node } from './wire.gen.js';

const hooks: Record<string, Node[]> = {
  'sidebar.footer': [{ id: 'hook.sidebar.footer.0.custom.app-streak', type: 'custom', component: 'app.streak', props: { kind: 'layout', config: { days: 3 } } }],
};

vi.mock('@inertiajs/react', () => ({
  usePage: () => ({ props: { tungsten: { hooks } } }),
}));

function Streak({ node }: { node: Node }) {
  return <p>{(node.props as { config: { days: number } }).config.days} days</p>;
}

afterEach(cleanup);

describe('HookSlot', () => {
  const registry = createRegistry({}, { components: { 'app.streak': { kind: 'layout', component: Streak } } });

  it('renders the nodes the server placed in the slot', () => {
    render(
      <AdminProvider registry={registry}>
        <HookSlot name="sidebar.footer" wrap={(children) => <div data-testid="slot">{children}</div>} />
      </AdminProvider>,
    );
    expect(screen.getByTestId('slot').textContent).toBe('3 days');
  });

  it('renders nothing, not even its wrapper, for an empty slot', () => {
    const { container } = render(
      <AdminProvider registry={registry}>
        <HookSlot name="topbar.end" wrap={(children) => <div data-testid="empty">{children}</div>} />
      </AdminProvider>,
    );
    expect(container.innerHTML).toBe('');
    expect(hookNodes(undefined, 'footer')).toEqual([]);
  });
});
