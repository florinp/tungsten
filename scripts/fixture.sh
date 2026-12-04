#!/usr/bin/env bash
# Creates a fresh starter frontend for one shadcn base, installs the admin UI
# into it with the real Go installer, and type-checks and builds it (ADR-003,
# "CI compiles every variant"). CI runs this once per base.
#
#   scripts/fixture.sh <base> <dir>
#
# The starter is what `laravel new --go` creates, frontend only and without
# components.json, so the installer runs `shadcn init --base <base>` itself.
# Files shadcn init rewrites (package.json, resources/css/app.css) come from
# scripts/fixture/starter; the rest is read from git at the commit that added
# the blog sample, before anything was installed into it.
#
# The registry items come from a local build of a tungsten-registry checkout
# (its scripts/build-local.mjs), so nothing is fetched from GitHub.
# Environment:
#   REGISTRY_DIR  the tungsten-registry checkout (default ../tungsten-registry)
#   CORE    path to a packed @tungsten-admin/core .tgz; packed from
#           CORE_DIR into a temporary directory when unset
#   CORE_DIR      the tungsten-core checkout (default ../tungsten-core)
#   PRESET  shadcn preset for init (default nova)
#   INSTALLER  a prebuilt examples/blog binary to run instead of `go run .`
#   WITH    opt-in items to install too, for tungsten:install --with
set -euo pipefail

if [ $# -ne 2 ]; then
  echo "usage: scripts/fixture.sh <base|radix> <dir>" >&2
  exit 2
fi
base=$1
dir=$2
repo=$(cd "$(dirname "$0")/.." && pwd)
preset=${PRESET:-nova}
starter_rev=da33bdc # "Add tsgen, @tungsten-admin/core, the @tungsten registry and the blog sample"
registry_dir=${REGISTRY_DIR:-$repo/../tungsten-registry}
core_dir=${CORE_DIR:-$repo/../tungsten-core}

if [ ! -f "$registry_dir/registry.json" ]; then
  echo "fixture: no tungsten-registry checkout at $registry_dir; set REGISTRY_DIR" >&2
  exit 1
fi
if [ -e "$dir" ] && [ -n "$(ls -A "$dir")" ]; then
  echo "fixture: $dir is not empty" >&2
  exit 1
fi
mkdir -p "$dir"
dir=$(cd "$dir" && pwd)

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

step() { printf '\n==> %s\n' "$*"; }

step "Creating the starter frontend in $dir"
git -C "$repo" archive "$starter_rev" \
  examples/blog/tsconfig.json \
  examples/blog/vite.config.ts \
  examples/blog/resources/js/app.tsx \
  examples/blog/resources/js/pages/Error.tsx \
  examples/blog/resources/js/pages/Welcome.tsx \
  examples/blog/resources/js/welcome \
  examples/blog/resources/images \
  examples/blog/resources/views/app.html |
  tar -x -C "$dir" --strip-components=2
cp -R "$repo/scripts/fixture/starter/." "$dir/"
(cd "$dir" && npm install --no-audit --no-fund)

core=${CORE:-}
if [ -z "$core" ]; then
  step "Packing @tungsten-admin/core from $core_dir"
  (cd "$core_dir" && npm ci --no-audit --no-fund && npm pack --pack-destination "$tmp")
  core=$(ls "$tmp"/tungsten-admin-core-*.tgz)
fi
core=$(cd "$(dirname "$core")" && pwd)/$(basename "$core")

step "Building the registry from $registry_dir"
registry="$tmp/registry"
node "$registry_dir/scripts/build-local.mjs" --out "$registry"

step "laravel tungsten:install --base $base --preset $preset"
if [ -n "${INSTALLER:-}" ]; then
  installer=("$(cd "$(dirname "$INSTALLER")" && pwd)/$(basename "$INSTALLER")")
else
  installer=(go run .)
fi
(cd "$repo/examples/blog" &&
  APP_BASE_PATH="$dir" "${installer[@]}" tungsten:install --base "$base" --preset "$preset" --registry "$registry" --core "$core" ${WITH:+--with "$WITH"})

step "Checking the installed files"
style=$(node -p "require('$dir/components.json').style")
if [ "$style" != "$base-$preset" ]; then
  echo "fixture: components.json style is $style, want $base-$preset" >&2
  exit 1
fi
for f in resources/js/tungsten.tsx resources/js/pages/tungsten/Page.tsx resources/js/components/tungsten/lib/slot.tsx resources/js/components/tungsten/.tungsten-lock.json; do
  if [ ! -f "$dir/$f" ]; then
    echo "fixture: $f was not installed" >&2
    exit 1
  fi
done

step "npm run types:check"
(cd "$dir" && npm run types:check)

step "npm run build"
(cd "$dir" && npm run build)

step "fixture $base-$preset passed"
