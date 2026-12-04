// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useBuilder } from './builder.js';
import { AdminProvider, RenderNodes } from './context.js';
import { useErrorCount, useFieldProps, type FieldProps } from './field.js';
import { createRegistry } from './registry.js';
import { useRepeater } from './repeater.js';
import { SchemaFormProvider, useSchemaForm, useSchemaFormState, type SchemaFormState } from './schema-form.js';
import { ScopeProvider } from './scope.js';
import type { Node } from './wire.gen.js';

const inertia = vi.hoisted(() => ({
  errors: {} as Record<string, string>,
  request: vi.fn(),
}));

vi.mock('@inertiajs/react', () => ({
  usePage: () => ({
    props: {
      errors: inertia.errors,
      tungsten: { panel: { id: 'admin', path: '/admin', brand: 'Admin' } },
      page: { route: 'admin.posts.create', signature: 'sig', operation: 'create', kind: 'resource.create', body: [] },
    },
  }),
  router: { visit: vi.fn(), on: vi.fn(() => () => {}) },
  http: { getClient: () => ({ request: inertia.request }) },
}));

function TextInput({ node }: { node: Node }) {
  const field = useFieldProps<{ label: string; required: boolean }, string | null>(node);
  return (
    <label>
      {field.node.props.label}
      {field.required && ' *'}
      <input
        aria-label={field.node.props.label}
        value={field.value ?? ''}
        disabled={field.disabled}
        onFocus={field.onFocus}
        onChange={(e) => field.onChange(e.target.value)}
        onBlur={field.onBlur}
      />
      {field.error && <span role="alert">{field.error}</span>}
    </label>
  );
}

function Repeater({ node }: { node: Node }) {
  const repeater = useRepeater(node);
  return (
    <div>
      {repeater.items.map((item) => (
        <ScopeProvider key={item.key} scope={item.scope}>
          <h3>{repeater.label(item.index) ?? `Item ${item.index + 1}`}</h3>
          <RenderNodes nodes={node.children} />
          <button onClick={() => repeater.remove(item.index)}>remove {item.index + 1}</button>
          <button onClick={() => repeater.move(item.index, 0)}>first {item.index + 1}</button>
        </ScopeProvider>
      ))}
      <button onClick={repeater.add}>add</button>
    </div>
  );
}

function Builder({ node }: { node: Node }) {
  const builder = useBuilder(node);
  return (
    <div>
      {builder.items.map((item) => (
        <ScopeProvider key={item.key} scope={item.scope}>
          <h3>{builder.label(item.index)}</h3>
          {item.block && <RenderNodes nodes={item.block.children} />}
          <button onClick={() => builder.move(item.index, 0)}>first {item.index + 1}</button>
          {builder.canClone(item.index) && <button onClick={() => builder.clone(item.index)}>clone {item.index + 1}</button>}
        </ScopeProvider>
      ))}
      {builder.addable.map((block) => (
        <button key={block.props.name} onClick={() => builder.add(block.props.name)}>
          add {block.props.name}
        </button>
      ))}
    </div>
  );
}

function Rating(props: FieldProps<{ label: string; max: number }, number | null>) {
  return (
    <div>
      <span data-testid="rating-value">{String(props.value)}</span>
      <span data-testid="rating-max">{props.node.props.max}</span>
      <span data-testid="rating-path">{props.path}</span>
      <span data-testid="rating-dirty">{String(props.dirty)}</span>
      <span data-testid="rating-error">{props.error ?? ''}</span>
      <button onClick={() => props.onChange(5)}>five stars</button>
    </div>
  );
}

function Tab({ node }: { node: Node }) {
  return (
    <section>
      <span data-testid={`${node.id}-errors`}>{useErrorCount(node)}</span>
      <RenderNodes nodes={node.children} />
    </section>
  );
}

const registry = createRegistry(
  { 'field.text-input': TextInput, 'field.repeater': Repeater, 'field.builder': Builder, 'layout.tab': Tab },
  { components: { 'app.rating': Rating } },
);

let state: SchemaFormState | null = null;

function Spy() {
  state = useSchemaFormState();
  return null;
}

function Form({ nodes, record, patches }: { nodes: Node[]; record: Record<string, unknown>; patches?: Node[] }) {
  const { context } = useSchemaForm({ action: '/admin/posts', method: 'post', defaultValues: record, nodes, patches });
  return (
    <AdminProvider registry={registry}>
      <SchemaFormProvider value={context}>
        <RenderNodes nodes={nodes} />
        <Spy />
      </SchemaFormProvider>
    </AdminProvider>
  );
}

const text = (path: string, label: string, extra: Partial<Node> = {}): Node => ({
  id: `form.${path}`,
  type: 'field.text-input',
  path,
  props: { label, required: false },
  ...extra,
});

describe('schema forms', () => {
  beforeEach(() => {
    inertia.errors = {};
    inertia.request.mockReset();
    state = null;
  });
  afterEach(cleanup);

  it('renders nodes outside a schema form, such as the form node itself', () => {
    const card: Node = { id: 'page.card', type: 'field.text-input', path: '', props: { label: 'Outside', required: false } };
    render(
      <AdminProvider registry={createRegistry({ 'field.text-input': () => <p>outside</p> })}>
        <RenderNodes nodes={[card]} />
      </AdminProvider>,
    );

    expect(screen.getByText('outside')).toBeTruthy();
  });

  it('gives a custom field the FieldProps of a built-in one', async () => {
    inertia.errors = { rating: 'The Rating field must be at least 1.' };
    const nodes: Node[] = [
      { id: 'form.rating', type: 'custom', component: 'app.rating', path: 'rating', props: { label: 'Rating', required: false, max: 7 } },
    ];
    render(<Form nodes={nodes} record={{ rating: 0 }} />);

    expect(screen.getByTestId('rating-value').textContent).toBe('0');
    expect(screen.getByTestId('rating-max').textContent).toBe('7');
    expect(screen.getByTestId('rating-path').textContent).toBe('rating');
    expect(await screen.findByText('The Rating field must be at least 1.')).toBeTruthy();
    expect(screen.getByTestId('rating-dirty').textContent).toBe('false');

    fireEvent.click(screen.getByText('five stars'));
    expect(screen.getByTestId('rating-value').textContent).toBe('5');
    expect(screen.getByTestId('rating-dirty').textContent).toBe('true');
    expect(state!.state()).toEqual({ rating: 5 });
    // Changing the value clears the server's error, as on a wizard step.
    expect(screen.getByTestId('rating-error').textContent).toBe('');
  });

  it('counts the errors inside a layout until the user fixes them', () => {
    inertia.errors = { title: 'The Title field is required.', 'links.1.url': 'The URL is invalid.', other: 'Elsewhere.' };
    const tab: Node = {
      id: 'form.tab.main',
      type: 'layout.tab',
      props: {},
      children: [text('title', 'Title'), { id: 'form.links', type: 'field.repeater', path: 'links', props: { label: 'Links' }, children: [text('links.*.url', 'URL')] }],
    };
    render(<Form nodes={[tab]} record={{ title: '', links: [{ url: 'a' }, { url: 'b' }] }} />);

    expect(screen.getByTestId('form.tab.main-errors').textContent).toBe('2');
    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'Fixed' } });
    expect(screen.getByTestId('form.tab.main-errors').textContent).toBe('1');
  });

  it('shows, requires and disables fields by their conditions', () => {
    const nodes: Node[] = [
      text('status', 'Status'),
      text('published_at', 'Published at', {
        visible: { op: 'eq', path: 'status', arg: 'published' },
        required: { op: 'eq', path: 'status', arg: 'published' },
      }),
      text('slug', 'Slug', { disabled: { op: 'operation', arg: ['create'] } }),
    ];
    render(<Form nodes={nodes} record={{ status: 'draft', published_at: null, slug: '' }} />);

    expect(screen.queryByLabelText('Published at')).toBeNull();
    expect((screen.getByLabelText('Slug') as HTMLInputElement).disabled).toBe(true);

    fireEvent.change(screen.getByLabelText('Status'), { target: { value: 'published' } });
    expect(screen.getByLabelText('Published at')).toBeTruthy();
    expect(screen.getByText(/Published at \*/)).toBeTruthy();
  });

  it('titles repeater items with their label field as the user types', () => {
    const nodes: Node[] = [
      {
        id: 'form.links',
        type: 'field.repeater',
        path: 'links',
        props: { label: 'Links', required: false, itemLabel: 'label' },
        children: [text('links.*.label', 'Label')],
      },
    ];
    render(<Form nodes={nodes} record={{ links: [{ label: '' }] }} />);

    expect(screen.getByRole('heading').textContent).toBe('Item 1');
    fireEvent.change(screen.getByLabelText('Label'), { target: { value: 'Docs' } });
    expect(screen.getByRole('heading').textContent).toBe('Docs');
  });

  it('holds simple repeater items as values for the server', () => {
    const nodes: Node[] = [
      {
        id: 'form.aliases',
        type: 'field.repeater',
        path: 'aliases',
        props: { label: 'Aliases', required: false, simple: true, addable: true, deletable: true },
        children: [text('aliases.*', 'Alias')],
      },
    ];
    render(<Form nodes={nodes} record={{ aliases: ['one'] }} />);

    expect((screen.getByLabelText('Alias') as HTMLInputElement).value).toBe('one');
    fireEvent.click(screen.getByText('add'));
    fireEvent.change(screen.getAllByLabelText('Alias')[1]!, { target: { value: 'two' } });
    expect(state!.state()).toEqual({ aliases: ['one', 'two'] });
  });

  it('sends a blur-live field once per blur and applies the answer', async () => {
    inertia.request.mockResolvedValue({ status: 200, data: JSON.stringify({ set: { slug: 'hello-world' }, patch: [] }) });
    const nodes: Node[] = [text('title', 'Title', { live: { on: 'blur' } }), text('slug', 'Slug')];
    render(<Form nodes={nodes} record={{ title: '', slug: '' }} />);

    const title = screen.getByLabelText('Title');
    fireEvent.focus(title);
    for (const value of ['H', 'Hello', 'Hello world']) fireEvent.change(title, { target: { value } });
    await act(async () => {
      fireEvent.blur(title);
    });

    expect(inertia.request).toHaveBeenCalledTimes(1);
    const config = inertia.request.mock.calls[0]![0];
    expect(config.url).toBe('/admin/-/eval');
    expect(config.data).toMatchObject({ route: 'admin.posts.create', signature: 'sig', schema: 'form', changed: 'title', state: { title: 'Hello world' } });
    expect((screen.getByLabelText('Slug') as HTMLInputElement).value).toBe('hello-world');
  });

  it('replaces a node inside one repeater item only', async () => {
    const icon = (label: string, scope: string): Node => ({ ...text('links.*.icon', label), scope });
    inertia.request.mockResolvedValue({ status: 200, data: JSON.stringify({ set: {}, patch: [icon('Note icon', 'links.1')] }) });
    const nodes: Node[] = [
      {
        id: 'form.links',
        type: 'field.repeater',
        path: 'links',
        props: { label: 'Links', required: false },
        children: [text('links.*.kind', 'Kind', { live: { on: 'change' } }), text('links.*.icon', 'Icon')],
      },
    ];
    render(
      <Form
        nodes={nodes}
        record={{ links: [{ kind: 'web' }, { kind: 'web' }] }}
        patches={[icon('Web icon', 'links.0'), icon('Web icon', 'links.1')]}
      />,
    );
    expect(screen.getAllByLabelText('Web icon')).toHaveLength(2);

    await act(async () => {
      fireEvent.change(screen.getAllByLabelText('Kind')[1]!, { target: { value: 'note' } });
    });
    expect(screen.getAllByLabelText('Web icon')).toHaveLength(1);
    expect(screen.getAllByLabelText('Note icon')).toHaveLength(1);

    // Item patches follow their items when items move or go.
    fireEvent.click(screen.getByText('first 2'));
    expect(screen.getAllByLabelText(/icon/).map((el) => el.getAttribute('aria-label'))).toEqual(['Note icon', 'Web icon']);
    fireEvent.click(screen.getByText('remove 1'));
    expect(screen.getAllByLabelText(/icon/).map((el) => el.getAttribute('aria-label'))).toEqual(['Web icon']);
  });

  const builderNode = (): Node => ({
    id: 'form.content',
    type: 'field.builder',
    path: 'content',
    props: { label: 'Content', required: false, addable: true, deletable: true, reorderable: true, cloneable: true, collapsible: false, addLabel: 'Add' },
    children: [
      {
        id: 'form.content.block.heading',
        type: 'builder.block',
        props: { name: 'heading', label: 'Heading', itemLabel: 'text', columns: { default: 1 } },
        children: [
          text('content.*.data.text', 'Heading text', { id: 'form.content.*.heading.text' }),
          text('content.*.data.level', 'Level', { id: 'form.content.*.heading.level', props: { label: 'Level', required: false, default: 'h2' } }),
          text('content.*.data.anchor', 'Anchor', { id: 'form.content.*.heading.anchor', visible: { op: 'eq', path: 'level', arg: 'h2' } }),
        ],
      },
      {
        id: 'form.content.block.quote',
        type: 'builder.block',
        props: { name: 'quote', label: 'Quote', maxItems: 1, columns: { default: 1 } },
        children: [text('content.*.data.text', 'Quote text', { id: 'form.content.*.quote.text' })],
      },
    ],
  });

  it('adds blocks with their defaults and renders each with its own fields', () => {
    render(<Form nodes={[builderNode()]} record={{ content: [{ type: 'quote', data: { text: 'Be brief.' } }] }} />);

    expect((screen.getByLabelText('Quote text') as HTMLInputElement).value).toBe('Be brief.');
    // Quote allows one block, so only the heading can be added.
    expect(screen.queryByText('add quote')).toBeNull();
    expect(screen.queryByText('clone 1')).toBeNull();
    fireEvent.click(screen.getByText('add heading'));
    expect(state!.state()).toEqual({
      content: [
        { type: 'quote', data: { text: 'Be brief.' } },
        { type: 'heading', data: { text: null, level: 'h2', anchor: null } },
      ],
    });
    expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual(['Quote', 'Heading']);

    fireEvent.change(screen.getByLabelText('Heading text'), { target: { value: 'Intro' } });
    expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual(['Quote', 'Heading: Intro']);
  });

  it('evaluates conditions inside a block against its own data', () => {
    render(
      <Form
        nodes={[builderNode()]}
        record={{ content: [{ type: 'heading', data: { text: 'A', level: 'h3' } }, { type: 'heading', data: { text: 'B', level: 'h2' } }] }}
      />,
    );
    expect(screen.getAllByLabelText('Anchor')).toHaveLength(1);
    fireEvent.change(screen.getAllByLabelText('Level')[0]!, { target: { value: 'h2' } });
    expect(screen.getAllByLabelText('Anchor')).toHaveLength(2);

    fireEvent.click(screen.getByText('clone 2'));
    fireEvent.click(screen.getByText('first 3'));
    expect(screen.getAllByLabelText('Heading text').map((el) => (el as HTMLInputElement).value)).toEqual(['B', 'A', 'B']);
  });

  it('names the install command for a field whose opt-in item is missing', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    render(<Form nodes={[{ id: 'form.body', type: 'field.rich-editor', path: 'body', props: { label: 'Body', required: false } }]} record={{ body: '' }} />);

    expect(screen.getByRole('note').getAttribute('data-tungsten-missing')).toBe('rich-editor');
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('laravel tungsten:install --with rich-editor'));
    warn.mockRestore();
  });

  it('replaces a node the server re-rendered', async () => {
    inertia.request.mockResolvedValue({
      status: 200,
      data: JSON.stringify({ set: {}, patch: [text('city', 'Town')] }),
    });
    const nodes: Node[] = [text('country', 'Country', { live: { on: 'change' } }), text('city', 'City')];
    render(<Form nodes={nodes} record={{ country: '', city: '' }} />);

    await act(async () => {
      fireEvent.change(screen.getByLabelText('Country'), { target: { value: 'NO' } });
    });
    expect(screen.getByLabelText('Town')).toBeTruthy();
  });
});
