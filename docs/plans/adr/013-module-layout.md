# ADR-013: Module and repository layout

- **Status:** Accepted (planning). The repository layout is superseded by ADR-017: `packages/core` and `registry/` moved to their own repositories, and the registry is read from GitHub.
- **Related:** ADR-003, `03-architecture.md`

## Context

Fixed decision 1 requires that the framework ships "as a Laravel for Go package (or a small set of modules)". Three artifacts must be released together (ADR-003):

- the Go module
- the npm package `@tungsten-admin/core`
- the shadcn registry (static JSON)

Laravel for Go packages are ordinary Go modules that the app constructs and passes to `laravel.Run` (https://laravel.com/go/docs/packages#writing-a-package). Filament is a monorepo of about 12 Composer packages (forms, tables, actions, infolists, notifications, widgets, support, …) split for reuse outside panels (research/filament.md §1).

## Options

### A. One Go module with many packages, plus `packages/core` (npm) and `registry/` in the same repository (chosen)

```
github.com/florinp/tungsten            (Go module root, package tungsten)
├── tungsten.go           tungsten.New(...) — the laravel.Package
├── panel/             Panel[U], navigation, render hooks, Registrar
├── resource/          Resource[T], Definition[T], Context, Ability, pages
├── schema/            Schema, Component, State, Context, Operation, Setter
├── cond/              Condition + Go evaluator (ADR-002)
├── form/              fields
├── layout/            Section, Grid, Tabs, Wizard, Fieldset, Group
├── entry/             infolist entries
├── table/             Table[T], columns, filters, summaries
├── action/            Action, RecordAction[T], BulkAction[T], Context, export/import
├── data/              Source[T], Models[T], Query, Page, FieldMap
├── widget/            Stats, Chart, Table, Custom
├── notify/            flash notifications; database channel (later)
├── theme/             Theme, Color palettes, OKLCH generation
├── lang/              translator + embedded catalogue
├── icon/              icon name constants (Lucide names)
├── tenancy/           (later)
├── mfa/               (later)
├── plugin/            Plugin interface
├── hook/              render hook names
├── wire/              protocol types (source of TS generation)
├── tungstentest/         test helpers over laraveltest
├── internal/…         endpoints, validation bridge, tsgen, upgrade tooling
├── packages/core/     npm @tungsten-admin/core (TypeScript)
├── registry/          registry source (TSX) + build to static JSON per style and base
└── examples/blog/     sample app used by milestone 1 and CI
```

- **For:** one `go get`, one version tag, atomic changes across Go, TypeScript and the registry, and CI that builds the sample app with all three artifacts at the same commit.
- **Against:** a polyglot repository with Go, Node and a static site, and one large module. Go only compiles the packages an app imports, so binary size is unaffected.

### B. Multiple Go modules (forms, tables, …) as in Filament

- **For:** forms and tables could be used outside panels.
- **Against:** version skew between modules, multi-module tagging, and `replace` directives during development. The reuse case (forms in a non-admin Inertia page) is served by the packages within one module anyway.

### C. Separate repositories for Go, npm and the registry

- **Against:** cross-repository changes for every protocol tweak, which defeats the lockstep versioning ADR-003 requires.

## Decision

**A.** The module path is `github.com/florinp/tungsten`, with the Go package names above. The name is a placeholder; see `91-risks-and-open-questions.md` for the naming question.

- Release script: tag `vX.Y.Z` → `npm publish packages/core` → build `registry/` → upload to `registry.<domain>/vX.Y.Z/`. CI blocks the tag until the sample app's end-to-end tests pass against all three artifacts.
- Public Go API: every package above except `internal/…`. Before 1.0, the API may break in minor releases (0.x). Laravel for Go is itself on a 0.x line (the docs show the version "0.x Main"; research/laravel-go.md Part A). Whether Laravel for Go breaks its API in 0.x minor releases is UNVERIFIED, since no changelog policy was found.

## Consequences

- One repository and one version line.
- **Cost:** contributors need Go 1.27+, Node 22+ and pnpm.
- **Cost:** the registry needs a host (Cloudflare Pages or similar) and a domain.
