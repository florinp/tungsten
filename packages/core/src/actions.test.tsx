// @vitest-environment jsdom
import { act, cleanup, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ActionStackProvider, useActionForm, useActions, useActionStack } from './actions.js';
import { useSchemaForm } from './schema-form.js';
import type { ActionEntry } from './action-stack.js';
import type { Node } from './wire.gen.js';

const inertia = vi.hoisted(() => ({
  errors: {} as Record<string, unknown>,
  request: vi.fn(),
  post: vi.fn(),
}));

vi.mock('@inertiajs/react', () => ({
  usePage: () => ({
    props: {
      errors: inertia.errors,
      tungsten: { panel: { id: 'admin', path: '/admin', brand: 'Admin' }, messages: { 'actions.unavailable': 'This action is unavailable.' } },
      page: { route: 'admin.posts.index', signature: 'sig', kind: 'resource.list', actions: [], body: [] },
    },
  }),
  router: { visit: vi.fn(), post: inertia.post, on: vi.fn(() => () => {}) },
  http: { getClient: () => ({ request: inertia.request }) },
}));

const edit: Node = {
  id: 'table.main.record.edit',
  type: 'action',
  props: { name: 'edit', label: 'Edit', color: 'gray', kind: 'run', requiresConfirmation: false, modal: { width: 'lg', cancelLabel: 'Cancel', submitLabel: 'Save' } },
};
const preview: Node = {
  id: 'table.main.record.edit/preview',
  type: 'action',
  props: { name: 'preview', label: 'Preview', color: 'gray', kind: 'run', requiresConfirmation: false, modal: { width: 'lg', cancelLabel: 'Close' } },
};

let api: ReturnType<typeof useActions>;
let entries: ActionEntry[] = [];

function Probe() {
  api = useActions();
  entries = useActionStack();
  return (
    <>
      {entries.map((entry) =>
        entry.status === 'ready' && entry.mount ? <Modal key={entry.key} entry={entry} /> : null,
      )}
    </>
  );
}

function Modal({ entry }: { entry: ActionEntry }) {
  const { form, errors } = useActionForm(entry);
  return (
    <div data-testid={`modal-${entry.action.id}`}>
      <span data-testid={`title-${entry.action.id}`}>{String(form.getValues('title') ?? '')}</span>
      <span data-testid={`errors-${entry.action.id}`}>{JSON.stringify(errors)}</span>
    </div>
  );
}

function PageForm() {
  const { errors } = useSchemaForm({ action: '/admin/posts/1', method: 'put', defaultValues: { title: 'x' } });
  return <span data-testid="page-errors">{JSON.stringify(errors)}</span>;
}

function mountAnswer(data: Record<string, unknown>) {
  return { status: 200, data: { schema: 'action', operation: 'edit', form: [{ id: 'action.title', type: 'field.text-input', path: 'title', props: {} }], data, footer: [] } };
}

beforeEach(() => {
  inertia.errors = {};
  inertia.request.mockReset();
  inertia.post.mockReset();
});
afterEach(cleanup);

describe('action stack', () => {
  it('mounts a nested action with its parent state and runs it in its own bag', async () => {
    inertia.request.mockResolvedValueOnce(mountAnswer({ title: 'Saved' })).mockResolvedValueOnce(mountAnswer({}));
    render(
      <ActionStackProvider>
        <Probe />
      </ActionStackProvider>,
    );

    act(() => api.open(edit, { recordKey: '7', only: ['data.tables.main'] }));
    await waitFor(() => expect(screen.getByTestId('title-table.main.record.edit').textContent).toBe('Saved'));
    expect(inertia.request.mock.calls[0]![0]).toMatchObject({
      url: '/admin/-/actions/mount',
      data: { route: 'admin.posts.index', signature: 'sig', action: 'table.main.record.edit', recordKey: '7' },
    });

    act(() => api.open(preview, { recordKey: '7' }));
    await waitFor(() => expect(entries.map((e) => e.status)).toEqual(['ready', 'ready']));
    expect(inertia.request.mock.calls[1]![0].data).toMatchObject({
      action: 'table.main.record.edit/preview',
      recordKey: '7',
      stack: [{ action: 'table.main.record.edit', data: { title: 'Saved' } }],
    });

    act(() => api.run(entries[1]!.key, { note: 'x' }));
    const [url, body, options] = inertia.post.mock.calls[0]!;
    expect(url).toBe('/admin/-/actions/run');
    expect(body).toMatchObject({ action: 'table.main.record.edit/preview', stack: [{ action: 'table.main.record.edit' }], data: { note: 'x' } });
    expect(options).toMatchObject({ errorBag: 'action:table.main.record.edit/preview', only: ['data.tables.main'], preserveState: true });

    // A halted run keeps the modal open; a success closes it.
    act(() => {
      options.onFlash({ tungsten: { notifications: [], action: { action: 'table.main.record.edit/preview', status: 'halted' } } });
      options.onSuccess();
    });
    expect(entries).toHaveLength(2);
    act(() => {
      options.onFlash({ tungsten: { notifications: [], action: { action: 'table.main.record.edit/preview', status: 'success', cancelParents: true } } });
      options.onSuccess();
    });
    expect(entries).toHaveLength(0);
  });

  it('shows modal errors in the modal and never on the page form', async () => {
    inertia.request.mockResolvedValueOnce(mountAnswer({ title: '' }));
    inertia.errors = { 'action:table.main.record.edit': { title: 'The title field is required.' } };
    render(
      <ActionStackProvider>
        <PageForm />
        <Probe />
      </ActionStackProvider>,
    );

    act(() => api.open(edit, { recordKey: '7' }));
    await waitFor(() => expect(screen.getByTestId('errors-table.main.record.edit').textContent).toContain('The title field is required.'));
    expect(screen.getByTestId('page-errors').textContent).toBe('{}');
  });

  it('marks a failed mount instead of opening the form', async () => {
    inertia.request.mockRejectedValueOnce({ response: { status: 403, data: '' } });
    render(
      <ActionStackProvider>
        <Probe />
      </ActionStackProvider>,
    );

    act(() => api.open(edit, { recordKey: '7' }));
    await waitFor(() => expect(entries[0]?.status).toBe('failed'));
    expect(entries[0]?.message).toBe('This action is unavailable.');
    act(() => api.close(entries[0]!.key));
    expect(entries).toHaveLength(0);
  });
});
