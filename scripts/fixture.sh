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
# Needs registry/public built (node registry/build.mjs). Environment:
#   CORE    path to a packed @tungsten-admin/core .tgz; packed from
#           packages/core into a temporary directory when unset
#   PORT    port for the local registry server (default 8781)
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
port=${PORT:-8781}
preset=${PRESET:-nova}
starter_rev=da33bdc # "Add tsgen, @tungsten-admin/core, the @tungsten registry and the blog sample"
version=$(node -p "require('$repo/packages/core/package.json').version")
registry="http://127.0.0.1:$port/v$version/{style}/{name}.json"

if [ ! -d "$repo/registry/public/v$version" ]; then
  echo "fixture: registry/public/v$version is missing; run node registry/build.mjs first" >&2
  exit 1
fi
if [ -e "$dir" ] && [ -n "$(ls -A "$dir")" ]; then
  echo "fixture: $dir is not empty" >&2
  exit 1
fi
mkdir -p "$dir"
dir=$(cd "$dir" && pwd)

pids=()
tmp=$(mktemp -d)
cleanup() {
  for pid in "${pids[@]:-}"; do
    [ -n "$pid" ] && kill "$pid" 2>/dev/null || true
  done
  rm -rf "$tmp"
}
trap cleanup EXIT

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
  step "Packing @tungsten-admin/core"
  (cd "$repo/packages/core" && npm ci --no-audit --no-fund && npm pack --pack-destination "$tmp")
  core=$(ls "$tmp"/tungsten-admin-core-*.tgz)
fi
core=$(cd "$(dirname "$core")" && pwd)/$(basename "$core")

step "Serving registry/public on port $port"
npx -y http-server@14.1.1 "$repo/registry/public" -a 127.0.0.1 -p "$port" --silent -c-1 &
pids+=($!)
for _ in $(seq 1 60); do
  curl -fsS "http://127.0.0.1:$port/v$version/$base-$preset/panel.json" >/dev/null 2>&1 && break
  sleep 1
done
curl -fsS "http://127.0.0.1:$port/v$version/$base-$preset/panel.json" >/dev/null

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
