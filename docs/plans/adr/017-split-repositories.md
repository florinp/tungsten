# ADR-017: Core and registry in their own repositories, the registry on GitHub

- **Status:** Accepted (2026-12-04). Supersedes ADR-013's repository layout and the hosted registry of ADR-003 and Q5.
- **Related:** ADR-003, ADR-013

## Context

ADR-013 kept the Go module, `@tungsten-admin/core` and the registry in one repository. ADR-003 served the registry as static JSON at `registry.tungsten-admin.dev/v<version>/{style}/{name}.json`, built by `registry/build.mjs` for two bases and eight styles and deployed to Cloudflare Pages.

The shadcn CLI can now install from a GitHub repository with a root `registry.json`, reading the source files directly: `npx shadcn add owner/repo/item#ref` (https://ui.shadcn.com/docs/registry/github). The `shadcn` 4.24.0 the framework pins supports it, through the programmatic API the `tungsten` bin uses too. With it, the registry needs no build, no host and no domain.

Two things in the old layout didn't fit:

- `{style}` only exists in `components.json` namespace URLs, and the CLI accepts only URLs there, not GitHub repositories. The built JSON was the same for every style anyway, and the only file that differed between the bases was `lib/slot.tsx`.
- A GitHub item's dependencies don't inherit its ref. Each one must name its own tag.

## Decision

Three repositories, released together with the same `v<version>` tag:

| Repository | Holds |
|---|---|
| `github.com/florinp/tungsten` | The Go module, the docs and the sample app |
| `github.com/florinp/tungsten-core` | `@tungsten-admin/core` |
| `github.com/florinp/tungsten-registry` | The `@tungsten` registry: `registry.json` at the root, the TSX under `src/` |

- **Items depend on each other as `florinp/tungsten-registry/<item>#v<version>`.** `npm version` in the registry repository rewrites every ref before it commits and tags (`scripts/set-version.mjs`), and `scripts/check.mjs` fails when one is off.
- **The base adapter is its own item.** `slot` (Base UI) and `slot-radix` write the same file. `tungsten:install` and `tungsten:upgrade` read the `style` in `components.json` and add the matching one to the sync, so there is one item per name and no `{style}`.
- **The installer no longer adds `@tungsten` to `components.json`.** `--registry` takes `owner/repo#ref`, default `florinp/tungsten-registry#v<version>`, or a local directory. The lock records it, `tungsten:doctor` checks that it's this version's tag, and `tungsten:upgrade` removes the `@tungsten` namespace an older version added.
- **A local build stands in for GitHub.** The registry's `scripts/build-local.mjs` writes item JSON files with the dependencies rewritten to absolute paths. `--registry <dir>` installs from it, so the CI fixture and the sample app work before anything is pushed.
- **The wire types are generated in the core repository.** Its `scripts/sync-go.sh` runs this module's `internal/cmd/tsgen` (from `TUNGSTEN_DIR`, or the module at the package's version) and copies `cond/testdata/conditions.json`. Its CI fails when either differs. This module's tsgen test checks a `../tungsten-core` checkout when there is one.

## Consequences

- No registry host, domain, deploy script or Cloudflare account. `registry/build.mjs`, `registry/deploy.sh` and `registry/wrangler.toml` are gone.
- **Cost:** a protocol change touches two repositories: the Go change here, then `scripts/sync-go.sh` in tungsten-core. The tags of all three must match; nothing enforces it across repositories except each repository's CI and `tungsten:doctor`.
- **Cost:** this repository's CI checks out the other two (`actions/checkout` with `repository:`), so they must stay public or the workflow needs a token.
- **Cost:** installs fetch from GitHub. Anonymous reads are rate limited by GitHub; the shadcn CLI uses `gh` credentials or `GH_TOKEN` when they're there.
- The upgrade test reads M7's registry from this repository's history with `git archive`, and the current one from a `../tungsten-registry` checkout.
