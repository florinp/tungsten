---
name: tungsten-frontend
description: Works on a Tungsten panel's React side: installing and upgrading the admin UI, opt-in registry items, the .tungsten-lock.json file, custom React fields, entries, layouts, widgets and pages registered in resources/js/tungsten.tsx, renderer overrides, render hooks, theming, translations in the browser, and tungsten:doctor. Use when editing anything under resources/js/components/tungsten/, resources/js/tungsten.tsx, or a React component a panel draws.
---

# Tungsten Frontend

Read `<docs>/custom-components.md`, `<docs>/upgrading.md`, `<docs>/commands.md`, `<docs>/theming.md` and `<docs>/plugins.md#render-hooks` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`). For Inertia, React and Vite in general, see the `inertia-frontend` skill.

## Who Owns What

| Path | Owner | How it changes |
| --- | --- | --- |
| `github.com/florinp/tungsten` (Go) | Framework | `go get github.com/florinp/tungsten@latest` |
| `@tungsten-admin/core` (npm, pinned exactly) | Framework | `laravel tungsten:upgrade` only; never bump it by hand, its version must match the Go module's |
| `resources/js/components/tungsten/`, `resources/js/pages/tungsten/Page.tsx` | The app, from the `@tungsten` registry | Edit freely; `tungsten:upgrade` keeps edited files and writes a diff |
| `resources/js/tungsten.tsx` | The app | Written once at install, never touched again |
| `resources/js/components/tungsten/.tungsten-lock.json` | Generated | Commit it; never edit it by hand |

## Prefer Go, Then Registration, Then Edits

1. Most UI changes are Go changes: a column's `FormatUsing`, a badge's `Color`, a section's layout, a theme. The server sends the tree; React only draws it.
2. When a node needs a new look or behaviour, write a component and register it under a key in `resources/js/tungsten.tsx`, then refer to the key from Go.
3. Edit the installed components only for changes that should apply everywhere. Each edit becomes a merge at the next upgrade.

## Custom Components

```tsx
// resources/js/tungsten.tsx
import { defineAdmin } from '@tungsten-admin/core';
import { RatingField } from '@/components/admin/rating-field';
import { PostBoard } from '@/components/admin/post-board';

export default defineAdmin({
  components: {
    'app.rating': RatingField,
    'app.post-board': { kind: 'page', component: PostBoard },
  },
  overrides: {},
});
```

An entry is a bare component or `{ kind, component }`, with the kinds `field`, `column`, `entry`, `layout`, `widget`, `action-modal` and `page`. Register layouts, widgets and pages with their kind, so a key used as the wrong kind warns in the console.

| Go | React receives |
| --- | --- |
| `form.Custom(key, name)` | `FieldProps<Props, Value>`: `node`, `path`, `value`, `onChange`, `onBlur`, `id`, `disabled`, `readOnly`, `required`, `invalid`, `error`, `describedBy` |
| `entry.Custom(key, name)` | `{ node }`; `node.props` is `CustomEntryProps` (`state`, `config`) |
| `layout.Custom(key)` | `{ node }`; `CustomLayoutProps`, children drawn with `RenderNodes` |
| `widget.Custom(id, key)` | `{ node }`; read `props` and `data` with `useWidget(node)` |
| `panel.Page(slug).Component(key)` | `{ node }`; `CustomPageProps` (`config`, `data`) |

- Prefix app keys (`app.rating`) so they never clash with a plugin's (`announcements.banner`).
- A custom field gets the same `FieldProps` as built-in fields. Wire `onChange`, `onBlur`, `aria-describedby={field.describedBy}`, `disabled` and `FieldError` so validation, dirty tracking and accessibility keep working. Validation still happens in Go.
- Compose from the shadcn components in `@/components/ui/` and the installed helpers (`EntryFrame` from `@/components/tungsten/entries/entries`, `PageHeader` and `AdminLayout` from `@/components/tungsten/page`), and type props with `@tungsten-admin/core`'s exported types.
- Tables have no custom column type yet.
- `overrides: { 'field.toggle': MyToggle }` replaces a built-in renderer in every panel. The node types are the keys in `resources/js/components/tungsten/renderers.tsx`.
- An unregistered key logs a console warning and renders nothing; `tungsten:doctor` reports custom keys used in Go that `tungsten.tsx` doesn't register.

## Render Hooks

Place components in shell or page slots from Go with `RenderHook(hook.SidebarFooter, layout.Custom("app.version"))` or `ScopedRenderHook(hook.FormBefore, hook.ScopeResource("posts"), ...)`. Use a hook rather than editing the shell. There is no `<head>` slot.

## Theme and Translations

- Colours, radius, font and dark mode come from `panel.Theme(theme.Theme{...})` at run time. Don't hard-code colours in components: use the shadcn tokens (`bg-primary`, `text-muted-foreground`) and Tungsten's `--success`, `--warning`, `--info`, which must stay in `resources/css/app.css`.
- Translate strings in React with `useT()` from `@tungsten-admin/core`. App catalogues reach the browser only when wrapped with `lang.ForBrowser(...)` in Go.

## Install, Upgrade, Doctor

```sh
laravel tungsten:install                              # once; asks nothing
laravel tungsten:install --with rich-editor,table-grouping   # opt-in items; kept on later runs
go get github.com/florinp/tungsten@latest && laravel tungsten:upgrade
laravel tungsten:doctor                               # after any of the above, and when a page looks wrong
```

- Opt-in items: `rich-editor`, `markdown-editor`, `code-editor`, `builder`, `query-builder`, `table-grouping`, `table-summaries`, `table-reorder`, `global-search`. Install only what the Go code uses.
- `tungsten:upgrade` replaces pristine files, keeps modified ones, and writes `<path>.diff`, `<path>.upstream` and a `PROMPT.md` under `storage/framework/tungsten-upgrade/<version>/`. When asked to finish an upgrade, follow that `PROMPT.md`: merge each upstream change into the app's file while keeping the app's edits, then run the checks below.
- Don't run `npx shadcn add` for `@tungsten` items or copy registry files in by hand: the lock file would no longer match.

## Verify

```sh
npm run types:check
npm run build
laravel tungsten:doctor
```
