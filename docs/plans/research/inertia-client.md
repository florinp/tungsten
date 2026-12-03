# Research: Inertia.js v3 client side (React adapter)

- **Date checked:** December 2026 (2026-12-03)
- **Scope:** `@inertiajs/react` ^3.8, `@inertiajs/vite` ^3.8, React 19, TypeScript, Vite. Host entry is `void createInertiaApp({ serverHead: true, progress: {...} })` with no `resolve`. The Go server side (`go.laravel.com/inertia`) is researched separately.
- **Versions seen:** latest release `v3.11.0` (2026-11-02). Source read at `inertiajs/inertia@3.x`, commit `5d892c6` (2026-11-10). `@inertiajs/vite` package.json version is `3.11.0`.
- **Method:** I read the official docs from their source repo (`github.com/inertiajs/docs`, `v3/` folder, which is the source for `https://inertiajs.com/docs/v3/...`) and the adapter source code. I used context7 for Vite `import.meta.glob`.

### Citation keys

Docs live at `https://inertiajs.com/docs/v3/<path>`. Keys below map to these URLs.

| Key | URL |
|---|---|
| [upgrade] | https://inertiajs.com/docs/v3/getting-started/upgrade-guide |
| [csetup] | https://inertiajs.com/docs/v3/installation/client-side-setup |
| [layouts] | https://inertiajs.com/docs/v3/the-basics/layouts |
| [forms] | https://inertiajs.com/docs/v3/the-basics/forms |
| [validation] | https://inertiajs.com/docs/v3/the-basics/validation |
| [uploads] | https://inertiajs.com/docs/v3/the-basics/file-uploads |
| [http] | https://inertiajs.com/docs/v3/the-basics/http-requests |
| [visits] | https://inertiajs.com/docs/v3/the-basics/manual-visits |
| [instant] | https://inertiajs.com/docs/v3/the-basics/instant-visits |
| [optimistic] | https://inertiajs.com/docs/v3/the-basics/optimistic-updates |
| [title] | https://inertiajs.com/docs/v3/the-basics/title-and-meta |
| [partial] | https://inertiajs.com/docs/v3/data-props/partial-reloads |
| [deferred] | https://inertiajs.com/docs/v3/data-props/deferred-props |
| [merge] | https://inertiajs.com/docs/v3/data-props/merging-props |
| [infinite] | https://inertiajs.com/docs/v3/data-props/infinite-scroll |
| [once] | https://inertiajs.com/docs/v3/data-props/once-props |
| [visible] | https://inertiajs.com/docs/v3/data-props/load-when-visible |
| [poll] | https://inertiajs.com/docs/v3/data-props/polling |
| [prefetch] | https://inertiajs.com/docs/v3/data-props/prefetching |
| [flash] | https://inertiajs.com/docs/v3/data-props/flash-data |
| [remember] | https://inertiajs.com/docs/v3/data-props/remembering-state |
| [shared] | https://inertiajs.com/docs/v3/data-props/shared-data |
| [live] | https://inertiajs.com/docs/v3/data-props/live-props |
| [protocol] | https://inertiajs.com/docs/v3/core-concepts/the-protocol |
| [assets] | https://inertiajs.com/docs/v3/advanced/asset-versioning |
| [history-enc] | https://inertiajs.com/docs/v3/security/history-encryption |
| [ts] | https://inertiajs.com/docs/v3/advanced/typescript |
| [ssr] | https://inertiajs.com/docs/v3/advanced/server-side-rendering |
| [split] | https://inertiajs.com/docs/v3/advanced/code-splitting |
| [events] | https://inertiajs.com/docs/v3/advanced/events |
| [src:vite] | https://github.com/inertiajs/inertia/blob/3.x/packages/vite/src/pagesTransform.ts (also `index.ts`, `astUtils.ts`, `ssr.ts`, `frameworks/react.ts`) |
| [src:react] | https://github.com/inertiajs/inertia/tree/3.x/packages/react/src (`createInertiaApp.ts`, `useForm.ts`, `useHttp.ts`, `useProp.ts`, `index.ts`) |
| [src:core] | https://github.com/inertiajs/inertia/tree/3.x/packages/core/src (`types.ts`, `requestParams.ts`, `request.ts`, `http.ts`, `head.ts`, `xhrHttpClient.ts`) |
| [changelog] | https://github.com/inertiajs/inertia/blob/3.x/CHANGELOG.md |
| [vite-glob] | https://vite.dev/guide/features.html#glob-import (via context7 `/vitejs/vite`), plus `packages/vite/src/node/plugins/importMetaGlob.ts` in vitejs/vite |
| [iui-modal] | https://github.com/inertiaui/modal (third-party) |

---

## 1. v3 overview and upgrade guide (v2 to v3)

**New in v3** [upgrade]
- Axios is gone. A built-in XHR client replaces it. SSR now works in Vite dev with no separate Node server. A new `@inertiajs/vite` plugin handles page resolution and SSR setup.
- New features: the `useHttp` hook for standalone requests, optimistic updates with automatic rollback, layout props (`setLayoutProps`), better exception handling, instant visits, `<Form>` generics, `layout` default option, `preserveErrors`, and a page object passed to `resolve(name, page)`.
- Features added in later v3.x releases (doc badges or changelog):
  - v3.6: background requests no longer force a reload on asset-version mismatch [assets]
  - v3.7: `cancel()` on `<Form>`, `cancelOnUnmount`, and `usePoll().polling` [forms][poll]
  - v3.9: `usePoll` `background` option [poll]
  - v3.10: the `QUERY` method, via `router.query`, `form.query`, `useHttp().query` and `<Link method="query">` [visits][prefetch]
  - v3.11: live props (broadcast-driven refresh) [changelog]
  - Also in v3.x: `WhenMounted` and BigInt support [changelog]

**Breaking changes** [upgrade]
- Requires React 19+ (and Svelte 5+). On the PHP side, PHP 8.2+ and Laravel 11+.
- Axios removed. The built-in client supports interceptors via `http.onRequest/onResponse/onError`. You can opt back in with `http: axiosAdapter(instance)` from `@inertiajs/core` [csetup].
- `qs` and `lodash-es` are no longer bundled. Install them yourself if app code imports them.
- Events renamed: `invalid` is now `httpException` (`inertia:httpException`) and `exception` is now `networkError`. New per-visit `onHttpException` and `onNetworkError`. Returning `false` from `onHttpException`, or calling `preventDefault()` on the global event, stops the navigation to the error page.
- `router.cancel()` is replaced by `router.cancelAll()`, which cancels sync, async and prefetch requests by default. `cancelAll({ async: false, prefetch: false })` gives the v2 behaviour.
- The `future.*` options are removed and all four are now always on. The initial page is always delivered in `<script type="application/json" data-page="app">`. The `data-page` attribute on the root div is gone.
- The head attribute `inertia` is renamed to `data-inertia`.
- `hideProgress()` and `revealProgress()` are removed. Use `progress.hide()` and `progress.reveal()`.
- React `<Deferred>` no longer falls back to its fallback during partial reloads. Use the new `reloading` slot prop instead.
- `useForm` now resets `processing` and `progress` only in `onFinish`.
- `Inertia::lazy()` is removed (PHP). Use `optional`.
- React layouts: an arrow-function component assigned directly to `.layout` no longer works. Wrap it in an array: `Page.layout = [Layout]`.
- ES2022 target, ESM-only packages (no `require()`).
- Page object: `clearHistory` and `encryptHistory` are now sent only when `true`.
- Nested prop types: `optional`, `defer` and `merge` now work at any depth. On the client, `only`, `except`, `<Deferred data>` and `<WhenVisible data>` accept dot-paths such as `router.reload({ only: ['auth.notifications'] })`.

## 2. `@inertiajs/vite`, page resolution, layouts, setup, serverHead, SSR

### 2.1 How the plugin resolves pages (source-verified) [src:vite]
- The plugin is a Vite `transform` that runs on every `.js/.jsx/.ts/.tsx` file containing `InertiaApp`. It detects the framework from the import specifier (`@inertiajs/react`, `@inertiajs/vue3` or `@inertiajs/svelte`). It then finds a top-level `createInertiaApp(...)` call; `void createInertiaApp(...)`, `await ...` and `.then/.catch` chains are unwrapped.
- **No `resolve` and no `pages` property:** the plugin injects a default resolver at the start of the options object (`{ resolve: ..., ...yourOptions }`). The resolver uses **two directories relative to the entry file**, `./pages` and `./Pages`, with the React extensions `.tsx` then `.jsx`. It is lazy by default:

  ```ts
  // generated for resources/js/app.tsx (React)
  resolve: async (name, page) => {
    const pages = import.meta.glob(['./pages/**/*{.tsx,.jsx}', './Pages/**/*{.tsx,.jsx}'], { eager: false })
    const module = await (pages[`./pages/${name}.tsx`] || pages[`./pages/${name}.jsx`]
                       || pages[`./Pages/${name}.tsx`] || pages[`./Pages/${name}.jsx`])?.()
    if (!module) throw new Error(`Page not found: ${name}`)
    return module.default ?? module
  }
  ```
  (Derived from `buildResolver`/`buildGlob`: `${dir}/**/*${ext}` with `ext = "{.tsx,.jsx}"`.)
- **Mapping rule:** page name `admin/Users/Index` maps to `resources/js/pages/admin/Users/Index.tsx`. It is literal string concatenation: no case folding, no `::` handling. The page name may contain `/` for subfolders. The plugin warms up page files in dev so Vite pre-discovers their dependencies.
- **`pages` shorthand** [csetup][src:vite]: either `pages: './AppPages'` or `pages: { path, extension, lazy, transform }`.
  - `path` is a **single string**. Giving `path` replaces both defaults.
  - `extension` is a string or an array of strings.
  - `lazy` defaults to `true`. `lazy: false` generates `{ eager: true }` [split].
  - `transform: (name, page) => string` rewrites the name before lookup.
  - The values must be **literals**. The plugin reads them from the AST with `extractString`/`extractBoolean`. Variables and spreads are not read. `transform` is copied verbatim as source text.
- **If a `resolve` or `pages` property is present, nothing is injected.** If the options object only contains a spread such as `{...opts}`, the plugin still injects a `resolve` before the spread, so a spread-in `resolve` overrides the injected one (inferred from `injectResolver`).
- **Plugin options** [src:vite]:
  - `inertia({ ssr?: string | false | { entry, port, host, cluster, formatErrors, sourcemap }, frameworks?: FrameworkConfig | FrameworkConfig[] })`.
  - **There is no plugin-level option for page directories, multiple directories, or namespaces.** `frameworks` only overrides `{ package, extensions, extractDefault, ssr }` per adapter.

### 2.2 Resolving pages outside `resources/js/pages` (e.g. `admin/Page`, `vendor::Page`)
- `pages.transform` cannot do this. The lookup is always `pages[\`${dir}/${resolvedName}${ext}\`]` against a glob rooted at `dir`. A name like `../../vendor/...` is not a key of that glob [src:vite].
- **Option A: supply your own `resolve`.** This disables the plugin's injection but keeps the SSR transform (see 2.5). `resolve(name, page)` receives the full page object in v3 [csetup][upgrade]. A custom resolver can parse a namespace such as `admin::Users/Index` and choose between several `import.meta.glob` maps:
  ```ts
  createInertiaApp({
    resolve: async (name) => {
      const app = import.meta.glob<ResolvedComponent>('./pages/**/*.tsx')
      const admin = import.meta.glob<ResolvedComponent>('/vendor/admin/resources/js/pages/**/*.tsx') // or an alias path
      const [ns, rest] = name.includes('::') ? name.split('::') : [null, name]
      const loader = ns === 'admin' ? admin[`/vendor/admin/resources/js/pages/${rest}.tsx`] : app[`./pages/${rest}.tsx`]
      if (!loader) throw new Error(`Page not found: ${name}`)
      return loader()
    },
    serverHead: true,
  })
  ```
  (Illustrative only, not an implementation.) The `ResolvedComponent` type is exported by `@inertiajs/react` [ts].
- Vite `import.meta.glob` rules [vite-glob]:
  - Patterns must be relative (`./`), absolute from the project root (`/`), or **an alias path** (`resolve.alias`).
  - Arguments must be literals.
  - Arrays and negative patterns are allowed.
  - `base` may rebase the keys.
- `node_modules`: Vite's glob passes `ignore: ['**/node_modules/**']` unless `{ exhaustive: true }` is set [vite-glob: importMetaGlob.ts]. Globbing a package's page folder therefore needs `exhaustive: true` or a non-`node_modules` path. Examples: an alias pointing to the package's source dir, a workspace or linked package, or pages published into the host repo. Whether the ignore applies when the glob's common base is itself inside `node_modules` is UNVERIFIED.
- **Option B: a single directory with a "namespace" subfolder.** Keep the plugin default and use names like `admin/Users/Index`. This only works if the framework's page files live under (or are copied or symlinked into) `resources/js/pages/admin/`. Symlink behaviour with Vite glob is UNVERIFIED.
- **Option C: the package exports a resolver or registry,** e.g. `export const adminPages = import.meta.glob('./pages/**/*.tsx')` inside the package's own source. The host composes it in `resolve`. This needs Vite to transform the package source rather than serve a prebundled copy (e.g. `optimizeDeps.exclude`), which is UNVERIFIED. A plain eager map of imports avoids glob issues but loses per-page code splitting.
- **Server-side coupling to flag:** the host root template preloads `resources/js/pages/{{.Component}}.tsx` [split]. A namespaced component such as `admin::X` would produce a path that does not exist. The Go side needs its own mapping, or should skip the second `vite` argument for framework pages. Error behaviour of the Go `vite` helper is UNVERIFIED (server research).

### 2.3 Layouts [layouts][upgrade]
- **Persistent per-page layout:** `Page.layout = (page) => <Layout>{page}</Layout>`, `Page.layout = Layout` (function declaration), or `[Layout]` for an arrow-function component.
  - Nested: `[Site, Nested]`.
  - Static props: `[Layout, { title }]`.
  - Named: `{ app: AppLayout, content: [ContentLayout, { padding: 'sm' }] }`.
  - Callback: `(props) => [Layout, {...}]`, or `(props) => ({ title })` (props-only) when a default layout exists.
- **Default layout:** `createInertiaApp({ layout: (name, page) => Layout | null | [...] })`. Per-page layouts win. You can return `null` to exclude pages, e.g. by name prefix. This is the natural hook for wrapping all `admin/*` pages in a panel shell.
- **Layout props:** `setLayoutProps({...})` or `setLayoutProps('name', {...})`, plus `resetLayoutProps()`. Priority: dynamic > static > component defaults. Dynamic props auto-reset on navigation unless `preserveState` is set. They are typed via `InertiaConfig.layoutProps/namedLayoutProps` [ts]. (The upgrade guide mentions `useLayoutProps`; the docs and exports only show `setLayoutProps`/`resetLayoutProps` [src:react index.ts].)

### 2.4 `createInertiaApp` options (React) [csetup][src:react][src:core types.ts]
- `id` (default `'app'`)
- `resolve(name, page)`
- `pages`
- `layout(name, page)`
- `setup({ el, App, props })`
- `withApp(app, { ssr, page }) => ReactElement`, for wrapping providers. It is mutually exclusive with `setup`.
- `title(title, page)`
- `serverHead`
- `progress` (object or `false`)
- `defaults`, of type `{ form: { recentlySuccessfulDuration, forceIndicesArrayFormatInFormData, withAllErrors }, prefetch: { cacheFor, hoverDelay }, visitOptions(href, opts) }`
- `nonce`
- `http` (custom client or `{ xsrfCookieName, xsrfHeaderName }`)
- `live` (transport)
- `strictMode`
- `dev`

Other points:
- Without `setup`, the adapter mounts itself. It calls `hydrateRoot` if the root has `data-server-rendered`, otherwise `createRoot`. It wraps in `StrictMode` if requested, then applies `withApp` [src:react createInertiaApp.ts].
- `config.set('form.recentlySuccessfulDuration', 1000)` etc. changes settings at runtime [csetup].
- **`serverHead`** (`boolean | string | (page) => string[]`) [title][src:core head.ts]:
  - `true` reads `page.props.head` (an array of HTML strings) on the first render and on every `navigate`, and feeds it to the head manager as a "server" provider.
  - A string names another prop.
  - A function computes the strings.
  - This is the documented pairing for Laravel Go's `head.Merge(r, head.Head{...})` with `{{.Head}}` in the root template [title].
  - Client `<Head>` elements are concatenated after the server head. Root-template elements carrying `data-inertia="key"` are adopted and replaced by `<Head>` elements with a matching `head-key` [title].

### 2.5 SSR [ssr][src:vite ssr.ts, frameworks/react.ts]
- Dev: the plugin exposes `POST /__inertia_ssr` on the Vite dev server. The Go adapter posts there in hot mode. Enable it with `INERTIA_SSR=true`; for Go, production uses `INERTIA_SSR_URL`, default `http://127.0.0.1:13714` [ssr].
- SSR entry auto-detection order: `resources/js/ssr.{ts,tsx,js,jsx}`, `src/ssr.*`, `resources/js/app.*`, `src/app.*`. So the **same `app.tsx` is reused for SSR**. The plugin wraps the call with `createServer(renderPage)` (prod only) and `export default renderPage`.
- Production: `vite build && vite build --ssr`, then run the Node server.
- A manual `setup` disables the auto SSR wrapping. You then need a separate `ssr.tsx` with `createServer(page => createInertiaApp({ page, render: renderToString, resolve, setup }))` and `hydrateRoot` on the client [csetup][ssr].
- `<WhenMounted fallback>` wraps browser-only components [ssr].
- SSR failures are non-fatal. They return JSON `{error,type,component,url,hint,...}` and the adapter falls back to client rendering [protocol].

## 3. Forms

### 3.1 `useForm` [forms][src:react useForm.ts]
- **Signatures:**
  - `useForm(data)`
  - `useForm(rememberKey | null, data)`
  - `useForm(method, url, data)`, which turns on precognition
  - `useForm(urlMethodPair /* Wayfinder */, data)`
  - `data` may be a function.
- **State and methods (`InertiaFormProps<TForm>`):**
  ```ts
  data: TForm; isDirty: boolean; errors: FormDataErrors<TForm>; hasErrors: boolean
  processing: boolean; progress: Progress | null   // { percentage, total, ... } during uploads
  wasSuccessful: boolean; recentlySuccessful: boolean   // true for form.recentlySuccessfulDuration (2000ms)
  setData(key, value) | setData(obj) | setData(prev => next)
  transform(cb: (data) => payload)
  setDefaults() | setDefaults(field, value) | setDefaults(partial)   // React name; docs prose calls it "defaults()"
  reset(...fields); clearErrors(...fields); resetAndClearErrors(...fields)
  setError(field, msg) | setError({ field: msg })
  submit(method, url, opts) | submit(wayfinder) | submit()   // no-arg when method/url pre-bound
  get/post/put/patch/delete/query(url, opts)   // opts = visit options + callbacks
  cancel(); dontRemember(...fields); optimistic(cb); withPrecognition(method, url)
  ```
- Keys are typed with dot-notation (`FormDataKeys<T>`), so `errors['items.0.name']` and `setData('user.name', v)` type-check for nested data [ts].
- `processing` and `progress` reset in `onFinish` (v3 change) [upgrade].
- `isDirty` compares the current data to the defaults. `setDefaults()` rebases it. `<Form setDefaultsOnSuccess>` does the same automatically [forms].

### 3.2 `<Form>` component [forms]
- An uncontrolled HTML-like form: `<Form action method>` collects named inputs. It supports nested names (`report[tags][]`), dotted names (`user.name`, with `\.` escapes for literal dots), files, `transform`, and Wayfinder `action={store()}`.
- Render-prop slot exposes:
  - `errors, hasErrors, processing, progress, wasSuccessful, recentlySuccessful`
  - `setError, clearErrors, resetAndClearErrors, defaults, isDirty, reset, submit, cancel`
  - precognition helpers: `validate, valid, invalid, validating, touch, touched`
- Props:
  - `errorBag, queryStringArrayFormat, headers, showProgress, transform, optimistic, invalidateCacheTags`
  - `disableWhileProcessing` (adds `inert`)
  - `cancelOnUnmount`
  - `resetOnSuccess` / `resetOnError` (bool or field list), `setDefaultsOnSuccess`
  - `validationTimeout, validateFiles, withAllErrors`
  - `options={{ preserveScroll, preserveState, preserveUrl, replace, only, except, reset }}`
  - all visit events (`onBefore`, `onStart`, `onProgress`, `onSuccess`, `onError`, `onFinish`, `onCancel`, `onCancelToken`)
- A `ref` exposes the methods and state. `useFormContext<T>()` gives nested children the same API, or `null` outside a `<Form>` [forms][ts]. `<Form<T>>` generics type the errors [ts].

### 3.3 Errors: how they arrive and their shape [validation][protocol][src:core types.ts]
- No 422 for Inertia visits. The server redirects back. Errors arrive as the `errors` page prop (always present; `{}` when none; a missing prop is treated as `{}`). The client fires `onError(errors)` when `page.props.errors` is non-empty. `useForm` and `<Form>` copy them into `form.errors`, scoped to that form.
- Shape: `Errors = Record<string, ErrorValue>`, where `ErrorValue` is `string` by default. It becomes `string[]` when the server sends all messages (Go: `inertia.Middleware{AllErrors: true}`) and TS is configured with `errorValueType: string[]` [validation][ts]. The client "renders the shape it receives" [protocol].
- Keys are **flat dot-notation strings**, e.g. `errors['user.name']` [forms]. Array items follow the same convention, e.g. `items.0.name`. That is the Laravel convention and is consistent with `FormDataKeys`. The exact Go key format for slice fields is UNVERIFIED and belongs to server research.
- **Error bags:** the client sends `X-Inertia-Error-Bag: <name>` when `errorBag` is set. The server then nests errors under `errors.<bag>`. With `useForm`, bags are unnecessary because errors are scoped per form [validation][protocol]. On the Go server: `r.ValidateIn[T]("bag")` or `&web.InputError{Bag:...}` [validation].
- `preserveState` defaults to `true` for post/put/patch/delete/query/reload, so input survives a validation redirect. `preserveState: 'errors'` and `preserveScroll: 'errors'` are also available [visits].
- `preserveErrors: true` on a partial reload keeps the current errors. `<WhenVisible>` sets it by default [partial][visible].

### 3.4 Precognition / live validation (client built in) [forms][protocol]
- Built into `useForm`, `<Form>` and `useHttp`. The `laravel-precognition` client is bundled in core [src:core http.ts]. Enable it with `useForm('post', '/users', data)` or `.withPrecognition(method, url)`.
- API: `validate(field | {only, onSuccess, onValidationError, onBeforeValidation, onFinish})`, `valid(f)`, `invalid(f)`, `validating`, `touch(f)`, `touched(f?)`, `setValidationTimeout(ms)` (default debounce 1500ms), `validateFiles()`, `withAllErrors()`.
- A field validates only after its value differs from the initial data.
- Wire format:
  - The request carries `Precognition: true` and `Precognition-Validate-Only: a,b`.
  - On success the server returns `204` with `Precognition-Success: true`.
  - On failure it returns `422` with the errors in the body, plus `Vary: Precognition` [protocol].
  - The Go server must implement this. Its support is UNVERIFIED here.

### 3.5 File uploads, progress, remember
- If the data contains any `File`/`Blob`, even nested, the client sends `multipart/form-data` via `FormData`. `forceFormData: true` forces it. `progress` (`percentage`) is exposed on `useForm`, `<Form>` and `useHttp` [uploads][forms].
- PUT/PATCH with files: use POST with method spoofing (`_method`) if the server cannot parse multipart on PUT [uploads]. Whether Go needs this is UNVERIFIED.
- `defaults.form.forceIndicesArrayFormatInFormData` switches array keys between `a[0]` and `a[]` (default brackets) [src:core types.ts].
- **Remembering:**
  - `useForm('Key', data)` stores data and errors in history state; `.dontRemember('password')` excludes fields.
  - `useRemember(initial, key?)` returns `[state, setState]` for local state.
  - `router.remember(data, key)` and `router.restore(key)` do it manually [remember][forms].

## 4. Partial reloads, deferred/merge/once/scroll props, polling, prefetching, history, shared and flash data

### 4.1 Partial reloads and headers [partial][protocol][src:core requestParams.ts]
- `router.reload({ only, except, reset, data, preserveErrors, ... })` or `router.visit(url, { only, except })`. `<Link only={[...]}>` also works. Partial reloads only apply to the **same component**.
- Client headers:
  - `X-Inertia-Partial-Component: <current component>` on partial requests
  - `X-Inertia-Partial-Data: only ∪ reset` (comma-joined)
  - `X-Inertia-Partial-Except`
  - `X-Inertia-Reset`
  - `Cache-Control: no-cache` on reloads
- Dot-paths are allowed. If both Data and Except are sent, the server narrows by Data and then removes Except [protocol].
- Always-sent headers: `X-Inertia: true`, `X-Requested-With: XMLHttpRequest`, `Accept: text/html, application/xhtml+xml`, `X-Inertia-Version` (omitted if empty), and `X-XSRF-TOKEN` from the `XSRF-TOKEN` cookie (same-origin only; names configurable) [protocol][src:core xhrHttpClient.ts].
- Conditional headers: `X-Inertia-Except-Once-Props`, `X-Inertia-Error-Bag`, `X-Inertia-Infinite-Scroll-Merge-Intent`, `X-Socket-Id`, `Purpose: prefetch` [protocol].
- Prop categories (server-declared; the client only applies metadata) [protocol][partial]:

  | Category | Full visit | Partial reload |
  |---|---|---|
  | regular | sent | only if selected |
  | lazy | evaluated | only when needed |
  | **optional** | never sent, not announced | sent only if selected |
  | **always** | sent | sent even if excluded |
  | **deferred** | announced in `deferredProps` | loaded per group in follow-up reloads |

### 4.2 Deferred, WhenVisible, useProp
- `<Deferred data="x" | ["a","b"] fallback={...} rescue={({reloading}) => ...}>{({reloading}) => ...}</Deferred>`. `data` and `fallback` are required [deferred][src:react Deferred.ts].
- The client sends one partial reload per group in `deferredProps`. A prop the server failed to resolve is listed in `rescuedProps` and the `rescue` slot renders [protocol][deferred].
- `<WhenVisible data buffer={px} as="span" always params={{...}} fallback>{({fetching}) => ...}</WhenVisible>` uses IntersectionObserver and partial reloads [visible].
- `useProp<T>('path')` returns `{ value, loading, loaded }`. It reads by dot-path and tracks refreshes [src:react useProp.ts][live].

### 4.3 Merge, deep merge, prepend, matching, reset
- Server-labelled through `mergeProps`, `prependProps`, `deepMergeProps` and `matchPropsOn` (`"posts.id"`, split at the last dot). Items are matched by key and replaced in place, otherwise appended. **Merging only happens on partial reloads**; a full visit replaces [merge][protocol].
- `router.reload({ reset: ['results'] })` makes the server resend without the merge label [merge][protocol].
- Client-only prop edits (no request): `router.replaceProp('user.name', v)`, `router.appendToProp('messages', item)`, `router.prependToProp(path, (cur, props) => ...)` [visits].

### 4.4 Infinite scroll (`<InfiniteScroll>`) [infinite][protocol]
- `<InfiniteScroll data="users">` loads pages through partial reloads with `X-Inertia-Infinite-Scroll-Merge-Intent`. The server provides `scrollProps.users = { pageName, previousPage, nextPage, currentPage, reset }` plus `mergeProps: ['users.data']`.
- Props: `buffer`, `preserveUrl` (otherwise it syncs `?page=`), `onlyNext`/`onlyPrevious`, `reverse`, `autoScroll`, `manual`, `manualAfter={n}`, `as`, `itemsElement`/trigger selectors or refs, and custom scroll containers.
- Slots: `loading`, `previous`, `next`, and the default slot.
- Multiple instances use distinct `pageName`s. Reset with `router.reload({ reset: ['users'] })`.

### 4.5 Once props [once][protocol]
- The server marks them, and the client remembers them across pages that include the same prop. The client sends `X-Inertia-Except-Once-Props: k1,k2` for non-expired keys. Metadata format: `onceProps: { key: { prop, expiresAt|null } }`.
- `router.reload({ only: ['plans'] })` force-refreshes. Once props work with prefetching, and expired ones invalidate cached prefetches.

### 4.6 Polling, live props [poll][live]
- `usePoll(ms, reloadOptions | () => reloadOptions, { autoStart, mode: 'overlap'|'cancel'|'rest', background: 'throttle'|'pause'|'continue' })` returns `{ start, stop, polling }`.
- Live props (v3.11) refresh a prop on broadcast events through a `live` transport passed to `createInertiaApp`: `echo()`, `pusher()`, `actionCable()`, or a custom `LiveTransport` (WebSocket or SSE). The host's ^3.8 range needs 3.11+ for this. Server metadata is `liveProps: { order: { listeners: [{ channel: { name, type }, events: [...] }], throttle } }`.

### 4.7 Prefetching [prefetch]
- `<Link prefetch | "click" | "mount" | [...] cacheFor="1m" | ["30s","1m"] cacheTags="users">`
- `router.prefetch(url, visitOpts, { cacheFor, cacheTags })`
- `usePrefetch()` returns `{ isPrefetching, isPrefetched, lastUpdatedAt, flush }`
- Flushing: `router.flush(url, opts)`, `router.flushAll()`, `router.flushByCacheTags(tags)`. `invalidateCacheTags` is available on visits, forms and `<Form>`.
- Defaults: hover delay 75ms, cache 30s. Prefetch requests carry `Purpose: prefetch`.

### 4.8 History and visit options [visits][history-enc]
- `router.visit(url, opts)` and the shorthands `get/post/put/patch/delete/query/reload`. Full options:
  ```ts
  { method, data, replace, preserveState, preserveScroll, only, except, headers, errorBag, forceFormData,
    queryStringArrayFormat: 'brackets'|'indices', async, showProgress, fresh, reset, preserveUrl, prefetch,
    preserveErrors, viewTransition, component /* instant visit */, pageProps, invalidateCacheTags, optimistic,
    onCancelToken, onCancel, onBefore, onStart, onProgress, onSuccess, onError, onHttpException,
    onNetworkError, onFinish, onPrefetching, onPrefetched, onFlash }
  ```
- Same-URL visits default to `replace: true`. `preserveState` and `preserveScroll` accept `boolean | 'errors' | (page) => boolean`.
- `router.cancelAll()` and cancel tokens are available.
- Global defaults go in `defaults.visitOptions(href, opts)` [csetup].
- **Client-side visits** make no request: `router.push({ url, component, props, ... })` and `router.replace({ props: (cur, once) => ... })` [visits].
- **Instant visits:** `<Link component="Dashboard">` or `router.visit(url, { component, pageProps })` swaps the component immediately. Only props named in `sharedProps` are carried over until the response arrives [instant].
- **Optimistic updates:** `optimistic` option or `form.optimistic(cb)`, with automatic rollback [optimistic].
- **History encryption:**
  - The server sets `encryptHistory`. The client encrypts with `crypto.subtle` (HTTPS only) and keeps the key in sessionStorage.
  - `clearHistory: true` or `router.clearHistory()` rotates the key.
  - Go: `EncryptHistory: true` on the middleware, or `inertia.EncryptHistory(r)` per request. There is no per-page opt-out when it is on globally [history-enc].
- **Events:** `router.on(name, cb)` returns an unsubscribe function. The same events fire as `inertia:<name>` DOM events. Names: `before, start, progress, finish, cancel, beforeUpdate, navigate, clientVisit, success, error, httpException, networkError, prefetched, prefetching, flash, location, live` [events][src:core types.ts].

### 4.9 Shared data, `usePage`, flash
- Shared props are merged into page props. Read them with `usePage().props.auth` [shared]. `usePage<T>()` returns `Page<T & SharedPageProps>` [src:react usePage.ts].
- **Flash is first-class in v3:**
  - The server puts it in the top-level `page.flash`, not in props. It is not stored in history state.
  - The client reads it with `usePage().flash`, `onFlash` per visit, the global `router.on('flash')`, or the `inertia:flash` DOM event (fires on every response that carries flash).
  - `router.flash(key, val) | router.flash(obj) | router.flash(cur => next)` sets it on the client.
  - Typed via `InertiaConfig.flashDataType` [flash][protocol][ts].

## 5. Non-page requests (JSON endpoints)

- **`useHttp` is the v3 first-party helper** [http][src:react useHttp.ts]. It has the same ergonomics as `useForm` but makes no page visit:
  - Signatures: `useHttp(data)`, `useHttp(rememberKey, data)`, `useHttp(method, url, data)`.
  - Methods `get/post/put/patch/delete/query/submit` return `Promise<TResponse>` (parsed JSON).
  - State: `data, setData, errors, hasErrors, processing, progress, wasSuccessful, recentlySuccessful, isDirty`, plus `cancel()`, `optimistic()`, `withAllErrors()`, `withPrecognition()`, `dontRemember()`.
- Wire behaviour [src:react useHttp.ts]:
  - Sends `Accept: application/json`.
  - **GET merges `data` into the query string.** Other methods send JSON, or `FormData` if files are present.
  - **Does not send `X-Inertia`.**
  - A `422` response is parsed into `errors`, so a JSON endpoint should return Laravel-style `{ errors: {...} }`. The exact body shape the parser expects is UNVERIFIED; check `useHttp.ts`/precognition client before fixing the Go JSON error format.
  - Callbacks: `onBefore` (return `false` to abort), `onStart`, `onProgress`, `onSuccess(data, response)`, `onError(errors)`, `onHttpException(response)`, `onNetworkError(err)`, `onCancel`, `onFinish`.
  - Typing: `useHttp<TForm, TResponse>()` [ts].
- Fit for admin use cases: select-option search (`get('/admin/api/options', ...)` with `cancel()`/debounce) and dependent fields. Each concern needs its own instance because state is per instance [http].
- **Lower level:** `http.getClient().request({ method, url, data, headers, signal, onUploadProgress })` from `@inertiajs/react` uses the same XHR client and interceptors. Third parties such as inertiaui/modal use it [src:core http.ts][iui-modal].
- Interceptors: `http.onRequest/onResponse/onError` apply to router, `useForm`, `<Form>` and `useHttp` [csetup].
- **Axios:** no longer a dependency. It is optional via `axiosAdapter()` from `@inertiajs/core` (install axios yourself) [upgrade][csetup]. Plain `fetch` works too, but you must add the `X-XSRF-TOKEN` header yourself.

## 6. Modals

- **No first-party modal or dialog routing in v3.** The docs mention modals only for the dev error modal (non-Inertia responses shown in an iframe dialog; `core/src/dialog.ts`) [events][src:core]. Related primitives you can build on:
  - `preserveUrl` and `preserveState` visits
  - `router.push/replace` client-side visits
  - instant visits (`component` + `pageProps`)
  - `useHttp` to fetch data into a self-managed dialog
  - `<Form cancelOnUnmount>`, explicitly aimed at forms inside modals [forms]
- **Third-party: `inertiaui/modal`** (Pascal Baljet, also the `@inertiajs/vite` author) [iui-modal]:
  - The `3.x` branch (v3.2.0, 2026-11-21) peer-depends on `@inertiajs/react ^3`, React 19 and Tailwind 4.
  - Opens any route as a modal or slideover: `ModalLink`, `Modal`, `useModal`, stacked modals, and a "base route" via the Laravel-side `Inertia::modal()`.
  - Client mechanism: `http.getClient().request` with `X-Inertia: true`, `X-Inertia-Version`, `X-InertiaUI-Modal: <id>`, `X-InertiaUI-Modal-Base-Url`, and partial headers for modal reloads. It renders `response.component` through the app's `resolveComponent`.
  - Its README says it is designed and tested for Laravel; other backends may work but are unsupported. The base-URL/direct-visit feature needs server support (PHP package), which Go would have to replicate. Go compatibility is UNVERIFIED.

## 7. TypeScript [ts][src:core types.ts]

- Global augmentation (the file must be a module):
  ```ts
  import '@inertiajs/core'
  declare module '@inertiajs/core' {
    export interface InertiaConfig {
      sharedPageProps: { auth: { user: { id: number; name: string } | null }; head?: string[] }
      flashDataType: { toast?: { type: 'success' | 'error'; message: string } }
      errorValueType: string            // or string[] when the server sends all messages
      layoutProps: { title: string }
      namedLayoutProps: { app: { title: string } }
    }
  }
  ```
- With pnpm, hoist `@inertiajs/core` (`public-hoist-pattern[]=@inertiajs/core`) or add it as a direct dependency, otherwise augmentation fails [ts].
- Page props: `usePage<{ posts: Post[] }>()` merges with `sharedPageProps`. Page components themselves receive props as normal React props; typing them is up to you. `Page<SharedProps>` is the page object type.
- Generics are available on:
  - `useForm<T>`, `<Form<T>>`, `useFormContext<T>`, `useHttp<TForm, TResponse>`
  - `useRemember<T>`, `router.restore<T>`, `router.post<TData>`
  - `router.push/replace<TProps>`, `router.flash<T>`, `setLayoutProps<T>`
  - `LayoutCallback`, `ResolvedComponent`
- Type generation: the docs only point to Laravel Wayfinder (`next`, beta) for PHP. There is no Go type generator in the client docs [ts]. Go-side generation (e.g. tygo) is out of scope here and UNVERIFIED.
- `@types/react` and `@types/react-dom` are optional peer dependencies [changelog].

## 8. Protocol: page object, versioning, 409 [protocol][assets][src:core types.ts]

- Initial HTML: `<script data-page="app" type="application/json">{page}</script><div id="app"></div>`. The JSON must not contain a literal `</script>`; escape `/` or `<`, and never HTML-entity-encode it. With SSR the div carries `data-server-rendered="true"`.
- JSON response: `Content-Type: application/json`, `X-Inertia: true`, `Vary: X-Inertia`.
- **Page object (v3):**
  ```ts
  interface Page<SharedProps> {
    component: string; props: PageProps & SharedProps & { errors: Errors & ErrorBag }; url: string; version: string | null
    encryptHistory?: true; clearHistory?: true; preserveFragment?: true; preserveBigIntegers?: true   // only when true
    mergeProps?: string[]; prependProps?: string[]; deepMergeProps?: string[]; matchPropsOn?: string[]
    deferredProps?: Record<group, string[]>   // full visits only
    rescuedProps?: string[]                     // partial reloads only (typed non-optional in TS)
    sharedProps?: string[]                      // top-level shared keys, used by instant visits
    scrollProps?: Record<prop, { pageName; previousPage; nextPage; currentPage; reset }>
    onceProps?: Record<key, { prop: string; expiresAt: number | null }>
    liveProps?: Record<path, { listeners: { channel: { name; type }; events: string[] }[]; throttle?: number }>
    flash?: Record<string, unknown>             // only when present; not saved in history
  }
  ```
  Every page has `component`, `props`, `url` and `version`. The client reads missing optional fields as empty or `false`. `preserveBigIntegers` wraps big ints as `{"$bigint":"..."}`.
- **Asset versioning:**
  - The client sends `X-Inertia-Version` (when non-empty).
  - On a GET mismatch, the server replies `409 Conflict` with `X-Inertia-Location: <full url>` and `X-Inertia-Version: <new>`.
  - For a user-initiated visit the client then does a full `window.location` visit. For background requests (polling, reload) it does not reload (since v3.6); the next user-initiated visit picks the change up.
  - An empty version string disables versioning.
- **Other 409s:**
  - `X-Inertia-Location` is also used for external redirects (full-page visit).
  - `X-Inertia-Redirect` is used for redirects whose target has a `#fragment`; the client makes a new Inertia GET.
- Redirects: a 302 after PUT/PATCH/DELETE/QUERY must become a 303.
- Any non-Inertia response is treated as an HTTP exception: a cancelable `httpException` event, then the error modal. An Inertia response with status ≥400 also fires `httpException` before rendering.

## 9. Embedding a framework's pages in a host app

- **Resolution from a package:** see 2.2. The Vite plugin supports one directory (or the `./pages` + `./Pages` default) relative to the entry file. Cross-directory or namespaced resolution requires a custom `resolve(name, page)` that composes several literal `import.meta.glob`s (alias or absolute paths; `exhaustive: true` for `node_modules`). Use `page` for context-aware choices, e.g. a page-object flag [csetup][src:vite][vite-glob].
- **Layouts for framework pages:** the `layout(name, page)` default can attach the admin shell to `admin/*` or namespaced names without touching the pages [layouts]. `withApp` can add framework providers (theme, query client, toasts) without a custom `setup`, so the auto SSR wrapping is kept [csetup].
- **Multiple apps or roots:**
  - `createInertiaApp({ id: 'admin-app' })` mounts on another root id, and the server must render a matching id [csetup].
  - A separate Vite entry (e.g. `resources/js/admin.tsx`) can host its own `createInertiaApp` with its own `pages` or `resolve`. The plugin transforms any module that contains the call, and globs are relative to that file [src:vite].
  - Caveat: SSR auto-detects **one** entry (`ssr.*` before `app.*`), so per-entry SSR needs `inertia({ ssr: { entry } })`. Multiple SSR entries are UNVERIFIED.
  - Only one Inertia router exists per page load (core singleton), so two simultaneous Inertia apps on one document are not supported (UNVERIFIED; inferred from the `router` singleton export).
- **Different root template per route:** this is a server concern (the Go `inertia.Root`/template selection). The client only needs the right `id` and entry. Note: navigating between pages served by different entries/templates within one SPA session is not possible. Inertia swaps components inside one app, so crossing apps needs a full page load, e.g. a 409 `X-Inertia-Location` or a plain `<a>` (inference).
- **Preload path:** the host template's `{{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}` assumes the default mapping. Framework-owned components need a server-side map or must be omitted from the preload [split].
- **Head:** with `serverHead: true`, framework pages can set titles and meta from Go via `head.Merge`, with no client `<Head>` needed [title].
- **Shared data and flash:** the framework can rely on `usePage().flash` for toasts and on `sharedPageProps` augmentation. If the host already augments `InertiaConfig`, the framework must not conflict: interface merging needs identical property types, so two declarations of `sharedPageProps` with different types will error (TS rule, UNVERIFIED in this context).

## UNVERIFIED

1. Whether `import.meta.glob` patterns rooted inside `node_modules/<pkg>/...` match without `exhaustive: true`. The ignore is `**/node_modules/**` relative to the glob's common base. Untested.
2. Whether Vite symlinked page directories (Option B in 2.2) are picked up by the default glob.
3. Whether a page registry built with `import.meta.glob` inside a published npm package is transformed by the host's Vite (may need `optimizeDeps.exclude` or a source-shipped package).
4. The upgrade guide mentions a `useLayoutProps` hook; the React exports only show `setLayoutProps`/`resetLayoutProps`.
5. The exact JSON body `useHttp` expects on a 422 (assumed Laravel-style `{ message, errors }`).
6. The Go server's error key format for nested/array fields (assumed `items.0.name`), Precognition support, multipart parsing on PUT/PATCH, and Go `vite` helper behaviour for non-existent page paths. All belong to server-side research.
7. Multiple SSR entries in one Vite config, and two Inertia apps on one document (router is a module singleton).
8. inertiaui/modal compatibility with a non-Laravel (Go) backend beyond plain Inertia JSON responses (its base-URL feature relies on a PHP package).
9. The generated default resolver's glob string: reconstructed from `buildGlob`, not observed in a built bundle.
