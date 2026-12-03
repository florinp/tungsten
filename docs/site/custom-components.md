# Custom components

When the built-in renderers are not enough, draw a part of a page with a React component of your own. Go refers to the component by a key, such as `"app.rating"`. React registers the component under that key in `resources/js/tungsten.tsx`:

```tsx
import { defineAdmin } from '@tungsten-admin/core';
import { RatingEntry } from '@/components/admin/rating-entry';
import { PostBoard } from '@/components/admin/post-board';
import { RatingField } from '@/components/admin/rating-field';
import { Version } from '@/components/admin/version';

export default defineAdmin({
  components: {
    'app.rating': RatingField,
    'app.rating-entry': RatingEntry,
    'app.post-board': { kind: 'page', component: PostBoard },
    'app.version': { kind: 'layout', component: Version },
  },
  overrides: {},
});
```

An entry is a component, or `{ kind, component }`. The kinds are `field`, `column`, `entry`, `layout`, `widget`, `action-modal` and `page`. Custom layouts and pages tell the browser the kind Go uses them as, and a key registered with another kind logs a warning in the console. A node whose key has no component logs a warning and renders nothing.

| Go | React receives |
|---|---|
| `form.Custom(key, name)` | `FieldProps` |
| `entry.Custom(key, name)` | `{ node }`, with `CustomEntryProps` |
| `layout.Custom(key)` | `{ node }`, with `CustomLayoutProps` and the rendered children |
| `widget.Custom(id, key)` | `{ node }`, with `CustomWidgetProps` |
| `panel.Page(slug).Component(key)` | `{ node }`, with `CustomPageProps` |

Tables have no custom column type yet.

## Fields

```go
form.Custom("app.rating", "rating").Props(map[string]any{"max": 5}).Default(0).Rules(atLeastOne{})
```

A custom field is a real field: it binds to a state path, validates on the server, and takes conditions, `Live` and every other field method. `Props` passes extra props, merged with the field's own (`label`, `required`, `helperText`, ...), which win on a clash.

The component receives the same `FieldProps` as the built-in fields, so errors and dirty tracking work:

```tsx
import type { FieldProps } from '@tungsten-admin/core';
import { StarIcon } from 'lucide-react';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';

type RatingProps = { label: string; required: boolean; max?: number };

export function RatingField(field: FieldProps<RatingProps, number | null>) {
  const max = field.node.props.max ?? 5;
  const value = field.value ?? 0;

  return (
    <Field data-invalid={field.invalid}>
      <FieldLabel id={`${field.id}-label`}>{field.node.props.label}</FieldLabel>
      <div role="radiogroup" aria-labelledby={`${field.id}-label`} aria-describedby={field.describedBy} className="flex gap-1">
        {Array.from({ length: max }, (_, i) => i + 1).map((n) => (
          <button key={n} type="button" role="radio" aria-checked={value === n}
            disabled={field.disabled || field.readOnly}
            onClick={() => field.onChange(n === value ? 0 : n)} onBlur={field.onBlur}>
            <StarIcon className="size-6" fill={n <= value ? 'currentColor' : 'none'} />
          </button>
        ))}
      </div>
      <FieldError id={`${field.id}-error`}>{field.error}</FieldError>
    </Field>
  );
}
```

## Entries

```go
entry.Custom("app.rating-entry", "rating").Props(map[string]any{"max": 5})
```

The component gets the entry's raw value as `props.state` and the Go `Props` as `props.config`. `EntryFrame` from the installed entries draws the label, tooltip and placeholder:

```tsx
import type { CustomEntryProps, Node } from '@tungsten-admin/core';
import { EntryFrame } from '@/components/tungsten/entries/entries';

export function RatingEntry({ node }: { node: Node }) {
  const props = node.props as CustomEntryProps;
  const max = (props.config as { max?: number } | undefined)?.max ?? 5;
  const value = typeof props.state === 'number' ? props.state : 0;

  return (
    <EntryFrame props={props} blank={value === 0}>
      <span aria-label={`${value} of ${max}`}>{'★'.repeat(value)}</span>
    </EntryFrame>
  );
}
```

## Layouts

```go
layout.Custom("app.version").Props(map[string]string{"version": panel.Version})
```

A custom layout may hold components with `Schema(...)`; they arrive rendered as `node.children`, and the component draws them with `RenderNodes`. Without children it is a custom block, such as a banner in a [render hook](./plugins.md#render-hooks). `Props` passes fixed config as `props.config`; `PropsUsing(fn)` computes it on each render. `Name(name)` sets the node ID when a schema holds two layouts with one key.

```tsx
import type { CustomLayoutProps, Node } from '@tungsten-admin/core';

export function Version({ node }: { node: Node }) {
  const { version } = (node.props as CustomLayoutProps).config as { version: string };

  return <p className="px-2 text-xs text-muted-foreground">Tungsten {version}</p>;
}
```

## Widgets

```go
widget.Custom("welcome", "app.welcome").
	Props(map[string]any{"title": "Welcome back"}).
	Data(func(c widget.Context) (any, error) {
		return model.Query[models.Post]().WhereEq("status", models.PostDraft).Count(c)
	})
```

`Props` passes `props.config`. `Data` runs each time the widget loads, which is after the page by default ([Widgets](./widgets.md#loading-and-polling)). Read both with `useWidget`:

```tsx
import { useWidget, type CustomWidgetProps, type Node } from '@tungsten-admin/core';

export function Welcome({ node }: { node: Node }) {
  const { props, data } = useWidget<number>(node);
  const { title } = (props as CustomWidgetProps).config as { title: string };

  return <div>{title}: {data ?? '…'} drafts</div>;
}
```

Register it with `{ kind: 'widget', component: Welcome }`.

## Pages

A [custom page](./custom-pages.md#component-a-registered-react-component) with `Component(key)` gets its `Props` as `props.config` and its `Data` result as `props.data`:

```tsx
import type { CustomPageProps, Node } from '@tungsten-admin/core';

type Board = Record<string, { id: number; title: string }[]>;

export function PostBoard({ node }: { node: Node }) {
  const props = node.props as CustomPageProps;
  const columns = (props.config as { columns: string[] }).columns;
  const board = (props.data ?? {}) as Board;

  return (
    <div className="grid gap-4 md:grid-cols-2">
      {columns.map((status) => (
        <section key={status}>
          <h2>{status}</h2>
          {(board[status] ?? []).map((post) => <p key={post.id}>{post.title}</p>)}
        </section>
      ))}
    </div>
  );
}
```

## Replacing a built-in renderer

`overrides` replaces the renderer of a node type in every panel:

```tsx
export default defineAdmin({
  components: {},
  overrides: { 'field.toggle': MyToggle },
});
```

The node types are the names in `resources/js/components/tungsten/renderers.tsx`, such as `field.text-input`, `column.badge`, `entry.text` and `widget.chart`. You may also edit the installed components directly; they are your files.
