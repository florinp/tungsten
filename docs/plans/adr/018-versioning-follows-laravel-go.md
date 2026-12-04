# ADR-018: Tungsten's version follows Laravel for Go's

- **Status:** Accepted (2026-12-04). Replaces the `1.0.0-rc.1` version of M8 and the v1.0.0 release target in the roadmap.
- **Related:** ADR-003, ADR-017, R1

## Context

Tungsten was at `1.0.0-rc.1` while Laravel for Go was at v0.1.1. Laravel for Go is on a 0.x line and breaks its API between minor releases: v0.2.0 changed the signatures of `channel.Private`, `auth.Ability` and several cache, storage, db and redis helpers (https://github.com/laravel/go-framework/blob/0.x/docs/upgrade.md). A Tungsten release only works with the Laravel for Go minor line it was built against, so a version number that doesn't say which line that is gives users nothing to go on, and a 1.0 promise of stability can't hold on top of a 0.x framework.

## Decision

- **Tungsten's major and minor version are Laravel for Go's.** Tungsten 0.2.x is built and tested with `go.laravel.com` v0.2.x. When Laravel for Go releases 0.3.0, Tungsten upgrades to it and releases 0.3.0.
- **The patch version is Tungsten's own.** Fixes and features that don't need a new Laravel for Go minor ship as 0.2.1, 0.2.2 and so on, whatever Laravel for Go's patch is.
- **The three repositories keep one version** (ADR-017): `panel.Version`, `@tungsten-admin/core`'s `package.json` and `VERSION` in its `protocol.ts`, and the tungsten-registry's `package.json` and item refs.
- **`tungsten:doctor` tests the matching minor line:** `testedLaravelMin` is `v0.<minor>.0` (or the patch `go.mod` needs) and `testedLaravelBelow` is `v0.<minor+1>.0`.
- The first release under this rule is 0.2.0, on `go.laravel.com` v0.2.0.

## Consequences

- The version tells users which Laravel for Go to use, and `go get` of a mismatched pair is caught by `tungsten:doctor`.
- Tungsten can't make a breaking release between Laravel for Go minors without bumping the minor out of step. Breaking changes wait for the next Laravel for Go minor, or go in a patch with an entry in the upgrade guide.
- Tungsten reaches 1.0 when Laravel for Go does. The roadmap's "v1.0.0" means the release that ends the release-candidate work of M8, not a version number.
- The version went from `1.0.0-rc.1` to `0.2.0`, which semver orders lower. Nothing was published at `1.0.0-rc.1`, so no installed app is affected; the sample app's lock was moved to `0.2.0` by hand.
