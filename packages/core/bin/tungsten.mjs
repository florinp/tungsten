#!/usr/bin/env node
// The tungsten bin, run by `laravel tungsten:install` and `tungsten:upgrade`.
//
//   npx tungsten sync @tungsten/panel [more items...]
//
// It installs registry items with shadcn's programmatic API, which never
// prompts and never overwrites files that already exist (ADR-003). The
// shadcn CLI's `add` would ask before overwriting, and the Go installer runs
// subprocesses without a terminal. shadcn installs a dependency the registry
// pins, such as "recharts@3.8.0", as "^3.8.0"; the sync puts the exact
// versions back in package.json and lets the package manager update its
// lock file.
import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { exactPins, repin } from './pins.mjs';

const [command, ...items] = process.argv.slice(2);

if (command !== 'sync' || items.length === 0) {
  console.error('usage: tungsten sync <registry item>...');
  process.exit(2);
}

let addRegistryItems, resolveRegistryItems, getConfig;
try {
  ({ addRegistryItems, resolveRegistryItems } = await import('shadcn/registry'));
  // addRegistryItems needs the resolved project config to read the
  // registries in components.json; shadcn exposes the resolver here.
  ({ getConfig } = await import('@shadcn/registry/internal/get-config'));
} catch (error) {
  console.error('tungsten: shadcn is not installed in this app. Run `npm install shadcn` first.');
  console.error(String(error?.message ?? error));
  process.exit(1);
}

const cwd = process.cwd();
const config = await getConfig(cwd);
if (!config) {
  console.error('tungsten: no components.json in ' + cwd + '. Run `npx shadcn init` first.');
  process.exit(1);
}

let pins;
try {
  const tree = await resolveRegistryItems(items, { config });
  pins = exactPins([...(tree?.dependencies ?? []), ...(tree?.devDependencies ?? [])]);
  await addRegistryItems(items, { config, overwrite: false, silent: true });
} catch (error) {
  console.error('tungsten: installing ' + items.join(', ') + ' failed: ' + String(error?.message ?? error));
  process.exit(1);
}
console.log('tungsten: installed ' + items.join(', '));

const manifest = path.join(cwd, 'package.json');
const { text, changed } = repin(readFileSync(manifest, 'utf8'), pins);
if (changed.length > 0) {
  writeFileSync(manifest, text);
  const manager = existsSync(path.join(cwd, 'pnpm-lock.yaml'))
    ? 'pnpm'
    : existsSync(path.join(cwd, 'yarn.lock'))
      ? 'yarn'
      : existsSync(path.join(cwd, 'bun.lock')) || existsSync(path.join(cwd, 'bun.lockb'))
        ? 'bun'
        : 'npm';
  const args = manager === 'npm' ? ['install', '--no-audit', '--no-fund'] : ['install'];
  const res = spawnSync(manager, args, { cwd, stdio: 'inherit', shell: process.platform === 'win32' });
  if (res.status !== 0) {
    console.error('tungsten: pinned ' + changed.join(', ') + ' in package.json, but `' + manager + ' install` failed; run it again');
    process.exit(1);
  }
  console.log('tungsten: pinned ' + changed.join(', '));
}
