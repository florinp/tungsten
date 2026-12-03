#!/usr/bin/env bash
# Builds the hosted @tungsten registry and deploys it to Cloudflare Pages
# (Q5; project and output directory in registry/wrangler.toml).
#
#   registry/deploy.sh [--dry-run]
#
# A Pages deployment is a full snapshot: files missing from it stop being
# served. So the site is rebuilt from every v* tag, then from the working
# tree, into registry/public/_site (git-ignored with the rest of
# registry/public), which ends up holding:
#
#   v<version>/<base>-<style>/<name>.json   one directory per release
#   _headers                                 CORS, JSON content type, caching
#   index.html                               the list of versions
#
# --dry-run stages the site and stops before deploying. A real deploy needs
# CLOUDFLARE_API_TOKEN and CLOUDFLARE_ACCOUNT_ID, and the Pages project
# (PROJECT, default tungsten-registry) with registry.tungsten-admin.dev as
# its custom domain.
set -euo pipefail

wrangler=wrangler@4.171.0
project=${PROJECT:-tungsten-registry}
dry_run=false
[ "${1:-}" = "--dry-run" ] && dry_run=true

cd "$(dirname "$0")"
repo=$(git rev-parse --show-toplevel)
site=public/_site
rm -rf "$site"
mkdir -p "$site"

for tag in $(git -C "$repo" tag -l 'v*' --sort=version:refname); do
  tmp=$(mktemp -d)
  git -C "$repo" archive "$tag" registry packages/core/package.json | tar -x -C "$tmp"
  if grep -q "'no-dev'" "$tmp/registry/build.mjs"; then
    echo "==> building $tag"
    node "$tmp/registry/build.mjs" --out "$tmp/out" --no-dev
    cp -R "$tmp"/out/v* "$site/"
  else
    echo "==> skipping $tag: its registry/build.mjs has no versioned output" >&2
  fi
  rm -rf "$tmp"
done

echo "==> building the working tree"
# Also rewrites _headers and index.html, listing every version in the site.
node build.mjs --out "$site" --no-dev

if $dry_run; then
  echo "==> dry run: staged $(pwd)/$site; not deploying"
  exit 0
fi
npx -y "$wrangler" pages deploy "$site" --project-name "$project" --branch main
