# 91: Risks and open questions

There are four parts:

1. Risks, with mitigations.
2. Every UNVERIFIED assumption the plans rely on, with the milestone that settles it.
3. The naming proposal.
4. Questions for the project owner. Each has the default these plans already use, so work can continue unanswered.

## 1. Risks

| # | Risk | Likelihood | Impact | Mitigation | Owner milestone |
|---|---|---|---|---|---|
| R1 | **Laravel for Go 0.x API churn.** We build on v0.1.1 (research/laravel-go.md, "Sources and method"). The framework is on a 0.x line; no stability policy was found. APIs we depend on in less-documented ways are the most exposed: `validation.For` with third-party `FieldRules`, `inertia.Share`, `Registrar` methods, `db.Fields`, `model.Builder` method set, generic methods on `Builder[T]`. | High | High | Pin a minimum and a tested maximum Laravel for Go version in `go.mod` and in `tungsten:doctor`. Run a CI job against Laravel for Go `main` weekly. Keep every touchpoint behind an internal adapter package (`internal/lg`) so a break is fixed in one place. Contribute upstream the seams we need (a public rules-from-paths constructor, translatable messages, a database notification channel). M8: `tungsten:doctor` warns outside the tested range (`testedLaravelMin`, `testedLaravelBelow` in `doctor.go`), read from the binary's build info. Since ADR-018 Tungsten's version follows Laravel for Go's minor line; 0.3.0 is on v0.3.0 and tests v0.3.0 to below v0.4.0. v0.3.0 made the user type implement `auth.Authenticatable`, so `panel.Panel[U]` is constrained to it and `EmailVerification` checks for `auth.MustVerifyEmail` at startup. The weekly job against `main` and `internal/lg` are not built. | Continuous; first adapter in M1 |
| R2 | **shadcn CLI and registry drift.** The CLI had 30+ changelog entries in 2026, `add` behaviour around prompts changed, and the CLI's commands are "not part of the public API" (research/shadcn.md §4). | High | Medium | Pin the shadcn CLI version per release. Use the programmatic `addRegistryItems` instead of parsing CLI output. Run CI against three fixture apps (one per base). Bump the pin deliberately with a changelog entry. | M1 (pin), M8 (matrix) |
| R3 | **Primitive-base drift** (Base UI, Radix, React Aria). The same import has different props (`render` vs `asChild`), and Aria lacks some components (research/shadcn.md §1). A future default change would hit every new install. | Medium | Medium | Author against the shadcn default (Base UI). Put the base-dependent trigger compositions in one adapter file per base. Serve per-base variants through `{style}`. Use only documented props shared by all bases, as listed per component in `02-component-map.md`. | M1 spike 3, M8 |
| R4 | **Developers edit registry files, then cannot upgrade.** This is inherent to shadcn's ownership model (research/shadcn.md §10). | High | Medium | Keep the logic in `@tungsten-admin/core` so edited files are thin. The lock file plus the pristine/modified split means only edited files need merging. Export diffs and an agent prompt. Promise a stable `FieldProps`/`ColumnProps` contract within a protocol version. | M8 |
| R5 | **The validation bridge fails** (ADR-008 option A). | Medium | Medium | Spike in M1. The fallback (map wrapper) is proven against v0.1.1 and sits behind `internal/validate`. | M1 |
| R6 | **Payload size and request cost of rebuilding definitions per request** (ADR-001, ADR-005). | Low | Medium | Budgets in `03-architecture.md` §9, measured in M1 and M2. Cache static subtrees per resource when a definition declares itself request-independent (`resource.Static()`, later). | M1/M2 |
| R7 | **Twin condition evaluators diverge** (Go `cond.Eval` and TS `evaluate`). | Medium | High (security: a field visible in the browser but dropped on the server, or the reverse) | One shared JSON fixture suite run by both in CI. The operator set is closed and grows only with protocol review. | M2 |
| R8 | **Trademark and name collision.** The old working name "laravel-admin" put the "Laravel" trademark first and collided with a well-known PHP package (z-song/laravel-admin). | Resolved | | Renamed to Tungsten (§3). Check that the npm scope, GitHub repository and registry domain are free before the first release (U29). | Before M8 |
| R9 | **No multi-guard** forces admins and customers into one user type (ADR-010). | Certain | Low/Medium | Document the role-column pattern. Revisit if Laravel for Go adds guards. | M5: documented in auth-and-mfa.md and shown by the blog's `is_admin` column |
| R10 | **Reverb-dependent features** (live props, live notifications) are unavailable in many deployments. Broadcasting defaults to `discard` (https://laravel.com/go/docs/broadcasting#configuration). | Certain | Low | Polling fallbacks everywhere (`usePoll`), with live props as an upgrade. | M7, M9 |
| R11 | **Generic methods on generic types** (Go 1.27) are newer language surface. Tooling such as gopls, linters or `go/types`-based generators may lag. | Low | Medium | Laravel for Go already uses them (src: model/load.go:76), so the toolchain floor is the same. Use them only where a second type is needed (ADR-005). `tsgen` uses `go/types` from the same toolchain. | M1 |
| R12 | **The single Inertia page means one large page module.** Code-splitting heavy fields depends on registry items using `React.lazy`. | Low | Low | Opt-in heavy items (rich editor, code editor, charts) import their libraries lazily. Measure in M7. | M7: charts load Recharts through `React.lazy`. In the blog's build, the page chunk is 186.8 kB gzipped, and the 120.4 kB gzipped chart chunk loads only where a chart renders (307.4 kB gzipped with an eager import; widgets.md). M12: the rich, markdown and code editors are opt-in items whose libraries load through `React.lazy` (Tiptap 403.8 kB, the Markdown preview 164.5 kB, CodeMirror 95.2 kB plus a 309.9 kB core and one chunk per language). Without the items the blog's tungsten chunk grew 1.9 kB (0.74 kB gzipped) over M11, for HTML entries and cells; with all four, eager JS grows another 14.5 kB (3.8 kB gzipped) (roadmap M12 status) |

## 2. UNVERIFIED assumptions

Each row names the document that relies on it and the milestone or spike that settles it.

| # | Assumption | Relied on by | Settled in |
|---|---|---|---|
| U1 | `validation.For` accepts a third-party `FieldRules` whose pointer targets a field of a `reflect.StructOf` value, and produces nested error paths and presence checks. | ADR-008 | M1 spike 1 |
| U2 | shadcn `addRegistryItems()` from `shadcn/registry` honours `~/` and `@components/` targets and applies the same transforms as `shadcn add`, without prompting. | ADR-003 | M1 spike 2 |
| U3 | The shadcn CLI's `transformAsChild` does or does not convert `asChild` for Base UI hosts; this decides how many per-base variants we need. | ADR-003 | M1 spike 3 |
| U4 | `shadcn add` behaviour at the per-file overwrite prompt with no TTY (hang, abort or default No) (research/shadcn.md, "UNVERIFIED"). We avoid the prompt entirely, but `tungsten:doctor`'s `--dry-run` use must not trigger it. | ADR-003, console-generators | M1 |
| U5 | Inertia `useHttp` parses a Laravel-style 422 `{message, errors}` body into `errors` (research/inertia-client.md, "UNVERIFIED" 5). | ADR-002, ADR-007, ADR-008 | M2 (eval errors) |
| U6 | The multi-guard collision (fixed session keys) was read from source, not tested (research/laravel-go.md Part C). It only affects the rejected option. | ADR-010 | not needed |
| U7 | `storage.TemporaryUploadURL` on local disks. | ADR-015 (direct-upload variant only) | after v1 |
| U8 | Password reset: whether a missing `password.reset` route fails at startup or at send time (src: auth/passwords.go:90 calls `urls.Route` at send time). | ADR-010 | M5: Laravel for Go fails at send time; Tungsten checks at startup from a `Bare` callback and panics with a message naming `RegisterGlobalResetRoute()` (ADR-010, "Milestone 5 result") |
| U9 | Behaviour of `model.Update` with an unknown column key when the model has no `Updating` hook (research/laravel-go.md Part C). We only pass field-map columns, so this is defensive. | ADR-006 | M1 test |
| U10 | Whether Laravel for Go breaks its API in 0.x minor releases (no policy found). | ADR-013, R1 | ongoing |
| U11 | Nested dialogs (a Dialog inside a Dialog, an AlertDialog inside a Sheet) behave correctly in Base UI and React Aria, as they do in Radix. | ADR-007 | M4: holds in Base UI (ADR-007, "Milestone 4 result"); React Aria untested |
| U12 | `import.meta.glob` into `node_modules` (only matters for the rejected options). | ADR-003, ADR-011 | not needed |
| U13 | A Go TOTP library's maintenance state in 2026 (`github.com/pquerna/otp` is the candidate). | ADR-010 Part 3 | M11 (2026-12-04): not maintained. `go list -m -versions` ends at v1.5.0 (2024-12-31); the last commit is a typo fix (2025-08-07); 30 issues are open. Tungsten implements RFC 6238 itself in `mfa/totp.go`, tested against the RFC's Appendix B vectors (S19) |
| U14 | Go image-processing library choice for crop and resize. | ADR-015 | after v1 |
| U15 | A `process.Run` child gets no TTY (no TTY API found; research/laravel-go.md Part C, "Console"). The installer is designed for non-interactive children either way. | ADR-003 | M1 |
| U16 | No ctx-based way to obtain `*laravel.App` inside a package command to `Call` another command. `tungsten:install` therefore runs `migrate` by shelling out to `os.Args[0]`, or asks the user to run it. | console-generators | M8: resolved by not calling. `(*App).Call` exists, but a package's command values get no `*laravel.App`, and shelling out to `os.Args[0]` breaks under `go run` and `air`. No Tungsten command runs another app command: `tungsten:plugin` tells the user to run `laravel migrate`, the plugin's migrations register through `Boot`, and `tungsten:upgrade` calls `tungsten:doctor` as a Go value |
| U17 | Whether generic methods can satisfy interface methods in Go 1.27. We avoid relying on it. | ADR-005 | not needed |
| U18 | Whether two `inertia.Share` calls for nested keys under `tungsten` merge or overwrite. Sharing the whole `tungsten` map in one call avoids the question. | 03-architecture | M1 |
| U19 | Multipart PUT parsing: we submit file forms as POST with `_method` spoofing. `SpoofMethods` is in Laravel for Go's default global stack (research/laravel-go.md Part B §4), so this only needs a test. | ADR-004, ADR-015 | M6 |
| U20 | shadcn's `sidebar_state` cookie survives Laravel for Go's `EncryptCookies` middleware. Not relied on (S15). | navigation.md | not needed |
| U21 | `crypt` key-derivation API for the page signature's HMAC key. | panels.md, ADR-001 | M1 |
| U22 | `auth.Attempt` with a non-email identifier column (username login). | auth-and-mfa.md | M5: works when the app sets `auth.Session[U]{Username: "username"}`; `panel.LoginIdentifier("username")` names the form field to match |
| U23 | `model.Exists` builder signature, and whether `model.Unique`/`model.Exists` rules accept extra `Where` constraints for tenant scoping (S18). | tenancy.md, ADR-008 | M10: resolved. `model.Exists[T](column ...string)` and `model.Unique[T](column ...string)` both take `Where(column, value)` and `WhereGroup(func(*model.Builder[T]) *model.Builder[T])`. `Unique()` in a tenant panel adds `WhereGroup` with the resource's tenant scope |
| U24 | `laraveltest` JSON posts with `X-Inertia: true` behave like browser Inertia visits (redirects, error bags) (S23). | testing-helpers.md, ADR-016 | M1 |
| U25 | Base UI Combobox supports creatable values (chips) for TagsInput (S3). | forms.md, 02 | M2 |
| U26 | Recharts coverage of polar area and bubble charts (S4). | 02, widgets.md | M7: line, bar, area, pie, doughnut (`Pie` `innerRadius`), radar and scatter are built on Recharts 3.8.0. Polar area and bubble stay later (widgets.md, "As built (M7)") |
| U27 | Exact prop names of shadcn parts used by the registry (`Field` horizontal orientation, `Chart` container, tooltip and legend part names, Code Block highlighting engine). | 02 | M1 to M7, per component. M7: `chart` verified (`ChartContainer`, `ChartTooltip`, `ChartTooltipContent`, `ChartLegend`, `ChartLegendContent`, `ChartStyle`, `ChartConfig`; widgets.md, "As built (M7)") |
| U28 | Licences and 2026 maintenance state of every extra library (`react-hook-form`, `react-imask`, `react-colorful`, `react-dropzone`, `@dnd-kit/*`, Tiptap extensions, CodeMirror, `react-markdown`, QR renderer, `goldmark`, `bluemonday`, `pquerna/otp`) (S24). | 02 §libraries | before each library ships. M11 (2026-12-04): `pquerna/otp` is Apache-2.0 but not used (U13). The QR renderer is `rsc.io/qr` v0.2.0 (BSD-3-Clause, no dependencies, released 2018-06-05; QR is a fixed standard, so its age is accepted), drawn on the server as SVG. The code boxes use `input-otp` 1.5.0 (MIT, published 2026-08-18) through shadcn's `input-otp`. M12 (2026-12-04): `bluemonday` v1.0.27 (BSD-3-Clause; last release 2024-07-04, last commit 2025-04-04, not archived; slow-moving but used widely, accepted, watch for advisories) and `goldmark` v1.8.7 (MIT, released 2026-10-30; v2 exists and is new, so v1 is kept for now). npm, all MIT: Tiptap 3.35.1 (`@tiptap/react`, `pm`, `starter-kit`, `extensions`), `codemirror` 6.0.2 with `@codemirror/view` 6.44.2, `state` 6.7.6, `language` 6.13.1, `theme-one-dark` 6.1.3 and twelve `lang-*` packages, `react-markdown` 10.1.0 and `remark-gfm` 4.0.1. They install only with `--with`. The registry pins exact versions, but the shadcn CLI writes caret ranges into the app's package.json. M12 second half (2026-12-04), all MIT: `@dnd-kit/core` 6.3.1, `@dnd-kit/sortable` 10.0.0, `@dnd-kit/utilities` 3.2.2, `@dnd-kit/modifiers` 9.0.0 (peer React >=16.8; core's last release is from 2024, slow but stable and widely used, accepted) and `cmdk` 1.1.1 (through shadcn `command`). They install only with `--with` |
| U29 | The npm scope `@tungsten-admin`, the GitHub repository `florinp/tungsten` and the registry domain are free. | §3, ADR-003, ADR-013 | M8 (2026-12-04), checked, nothing registered: `npm view @tungsten-admin/core` gives E404 and the npm scope `tungsten-admin` does not exist, so it looks free. `github.com/florinp/tungsten` does not exist; the account `florinp` does, so the repository can be created only by that account's owner. `tungsten.dev` is taken (Cloudflare name servers, serves a site), so the registry moved to `registry.tungsten-admin.dev`; `tungsten-admin.dev` has no DNS records, which suggests but does not prove it is unregistered. Registering the scope, repository and domain is left for the release |

U20 to U28 come from the subsystem documents and the component map; their questions are in §4.2. U29 comes from the rename.

## 3. Name and module path

**Decided: Tungsten.** The project was renamed from the working name "laravel-admin", which had two problems:

- It collided with z-song/laravel-admin, a widely used PHP admin package, which hurts search and causes confusion.
- It put the "Laravel" trademark at the front of a third-party project.

Tungsten is the material light-bulb filaments are made of, which nods to Filament without copying its name. It is short and has no clash with Laravel for Go package names.

| Artifact | Name |
|---|---|
| Go module | `github.com/florinp/tungsten` |
| Root package | `tungsten` (`tungsten.New(panels...)`) |
| npm runtime | `@tungsten-admin/core` |
| shadcn registry namespace | `@tungsten` |
| Host paths | `resources/js/components/tungsten/`, `resources/js/pages/tungsten/Page.tsx`, `resources/js/tungsten.tsx` |
| Commands | `tungsten:install`, `tungsten:upgrade`, `tungsten:doctor`, `make:tungsten-resource`, … |

Every plan document and `go.mod` use these names. The research notes under `research/` are left as written. Panel IDs such as `admin`, and the route names derived from them, belong to the developer and are unchanged.

Availability of the npm scope `@tungsten-admin`, the GitHub repository name and the registry domain was checked in M8 (U29). `tungsten.dev`, in ADR-003's sketch, is taken, so the registry is planned at `registry.tungsten-admin.dev`. Nothing is registered yet.

**Alternatives considered:**

- **"Panel"**: too generic.
- **"Gofilament"**: trades on another project's name.
- **"Lumen"**: Laravel already used it for a framework.

## 4. Open questions

### 4.1 Cross-cutting questions

Each row gives the question, the recommended answer the plans already assume, and what changes if the answer differs.

| # | Question | Recommended answer (used by the plans) | If answered differently |
|---|---|---|---|
| Q1 | ~~Final name and module path~~ | **Resolved:** Tungsten, `github.com/florinp/tungsten` (§3) | none |
| Q2 | **Default shadcn base** for `tungsten:install` on an app with no `components.json` | `base` (Base UI), the shadcn default since July 2026 | Pass `--base=radix`. Our variants support all three either way. |
| Q3 | **Is strict authorization the default?** (a resource without `Can` refuses startup) | No. Allow by default with a debug-mode startup warning; `panel.StrictAuthorization()` opts in (ADR-010) | Flip the default; the generators then always emit a `Can` method |
| Q4 | **Should `tungsten:install` create the app's semantic colour tokens and the no-flash head script automatically?** It edits developer-owned `app.css` and the root view. | Yes for `app.css` (through a registry theme item, the standard shadcn mechanism). The head script is printed for the developer to paste, because the root view is Go-owned HTML. | Print both, or write both |
| Q5 | **Is a hosted registry acceptable?** It requires a domain and static hosting per version (ADR-003). | Superseded by ADR-017: the registry is a GitHub registry (florinp/tungsten-registry) at the version's tag. `{style}` is not needed, since only the base adapter differs and it is its own item. Was: Cloudflare Pages (or similar) with per-version paths | Ship registry JSON inside the npm package and install from a local path. Less standard, but no hosting. |
| Q6 | **Database notifications, MFA and tenancy after v1.0** | Yes (M9 to M11) | Move one into v1 and extend v1 by about one L milestone |
| Q7 | **MFA secret storage:** a package table vs fields on the user model | Package table `tungsten_mfa` (no model change). M11: built so | An `mfa.User` interface on `U` |
| Q8 | **Should generators edit `bootstrap/app.go`?** (Laravel for Go's own `make:job` edits `var All` with AST edits; research/laravel-go.md Part C, "Console") | No. Print the registration line, because explicit registration is fixed decision 6. Offer `--register` to AST-insert into a `resources.go` file that lists resources, never `bootstrap/app.go`. | Always insert |
| Q9 | **Client-side validation hints on by default?** | Off; the server is the source of truth (ADR-004) | On; affects only UX |
| Q10 | **One user type only:** acceptable for v1? | Yes: role column or separate binary (ADR-010) | Requires upstream multi-guard support in Laravel for Go |
| Q11 | **Supported shadcn styles:** all eight or a subset? | All, since registry files use semantic tokens and the style transforms are applied at install time | Restrict to `nova` and `vega` to cut the CI matrix |
| Q12 | **Upstream contributions to Laravel for Go** (public rules-from-paths constructor, translatable validation messages, database notification channel, configurable login route for `auth.Authenticate`) | Yes: propose each after its workaround ships, so the workaround remains the fallback | Keep workarounds permanently |

### 4.2 Questions from the subsystem documents

Each subsystem file ends with its own "Open questions" section and a recommended default. The ones that change the plan are collected here.

| # | Question | Recommended answer (used by the plans) | Source |
|---|---|---|---|
| S1 | Input masks: `react-imask` or a mask of our own? | `react-imask`, lazy-loaded only when a field has `.Mask(...)`. Re-check bundle size in M2. | forms.md, 02 |
| S2 | Colour picker library | `react-colorful` in an opt-in registry item | forms.md |
| S3 | TagsInput on Combobox chips needs creatable values (UNVERIFIED in Base UI Combobox) | Spike in M2; fallback is `InputGroup` + `Badge` chips | 02 |
| S4 | Chart types | Bar, line, area, pie, doughnut, radar, scatter. Drop polar area and bubble (UNVERIFIED in Recharts). | 02, widgets.md |
| S5 | Widget loading | One deferred group per widget (`widget:<id>`); no polling unless `Poll(d)` is set | widgets.md |
| S6 | Trend helper (`widget.Trend[T]`) | Later; needs date-bucket SQL per dialect | widgets.md |
| S7 | Custom data sources and unsupported query features | Optional `data.Capabilities` interface (which sorts, filters and searches it supports), checked at startup | tables.md |
| S8 | Bulk "all matching" limit | 10,000 rows unless `Chunked()` or `Queued()` | actions.md, ADR-007 |
| S9 | Page saves in a transaction by default? | Yes | resources-and-pages.md |
| S10 | Redirect after create | The edit page (Filament's default) | resources-and-pages.md |
| S11 | `BeforeSave`/`AfterSave` on create too? | No: edit only; create has `BeforeCreate`/`AfterCreate` (as in Filament) | resources-and-pages.md |
| S12 | Does the page signature include the user ID? | Yes, so a signature cannot be replayed by another user | actions.md |
| S13 | Page-level wizard steps | Validated on the server per step (`validate-step`) | schemas.md |
| S14 | Markdown rendering in entries and columns | **Resolved in M12:** `entry.Text(...).Markdown()` and `t.Text(...).Markdown()` render with `goldmark` (GFM, raw HTML dropped) and sanitize with `bluemonday`'s UGC policy on the server (package `richtext`); `.HTML()` does the same for rich editor HTML. Maintenance checked under U28. | infolists.md |
| S15 | Sidebar open state | `localStorage`, not shadcn's `sidebar_state` cookie: Laravel for Go's `EncryptCookies` would likely reject an unencrypted client-written cookie (UNVERIFIED). | navigation.md |
| S16 | Missing `password.reset` route | Fail at startup with a clear message; `panel.RegisterGlobalResetRoute()` is opt-in (U8) | auth-and-mfa.md, ADR-010 |
| S17 | Tenant access denied: 403 or 404? | 404, so tenant existence does not leak | tenancy.md |
| S18 | `model.Unique`/`model.Exists` with tenant constraints | M10: both accept `Where` and `WhereGroup` (U23), so no `tenancy.Unique[T]` rule was needed | tenancy.md |
| S19 | TOTP library | M11: RFC 6238 directly (`mfa/totp.go`, SHA-1, 6 digits, 30-second steps, ±1 step), because `pquerna/otp` is not maintained (U13) | auth-and-mfa.md |
| S25 | Hashing recovery codes and email codes | M11: HMAC-SHA256 keyed from the app key, not bcrypt: the codes are random (50 bits for a recovery code), so a slow hash adds nothing, and a fast one lets a challenge check every code. Recovery codes are also encrypted in the column | auth-and-mfa.md |
| S20 | shadcn CLI pin | Exact `devDependency` (`shadcn@4.24.x`) written by `tungsten:install`, run with `npx` from `node_modules` | console-generators.md |
| S21 | Where upgrade diffs go | `storage/framework/tungsten-upgrade/<version>/` | console-generators.md, ADR-003 |
| S22 | Toasts on all bases | Sonner on every base (it has no primitive-base dependency) | notifications.md |
| S23 | `tungstentest` submissions | JSON bodies with Inertia headers, pending the M1 check of how `laraveltest` posts interact with Inertia redirects (research/laravel-go.md, "Gaps and UNVERIFIED items") | testing-helpers.md |
| S24 | Licences of extra libraries | Add a licence check to release CI before any library ships; every licence in 02 is UNVERIFIED until then. M11 checked its two (U28) | 02 |

Every subsystem document keeps its full list under "Open questions"; the rows above are the ones that change behaviour or dependencies.
