#!/usr/bin/env node
// The tungsten bin, run by `laravel tungsten:install` and `tungsten:upgrade`.
//
//   npx tungsten sync @tungsten/panel [more items...]
//
// It installs registry items with shadcn's programmatic API, which never
// prompts and never overwrites files that already exist (ADR-003). The
// shadcn CLI's `add` would ask before overwriting, and the Go installer runs
// subprocesses without a terminal.
import process from 'node:process';

const [command, ...items] = process.argv.slice(2);

if (command !== 'sync' || items.length === 0) {
  console.error('usage: tungsten sync <registry item>...');
  process.exit(2);
}

let addRegistryItems, getConfig;
try {
  ({ addRegistryItems } = await import('shadcn/registry'));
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

try {
  await addRegistryItems(items, { config, overwrite: false, silent: true });
} catch (error) {
  console.error('tungsten: installing ' + items.join(', ') + ' failed: ' + String(error?.message ?? error));
  process.exit(1);
}
console.log('tungsten: installed ' + items.join(', '));
