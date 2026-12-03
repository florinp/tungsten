// Builds the plugin's registry into public/r/<item>.json, which the app
// installs with:
//
//   laravel tungsten:plugin @announcements=<where public/r is served>/{name}.json @announcements/banner
//
//   node build.mjs
import { execFileSync } from 'node:child_process';
import { rmSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = dirname(fileURLToPath(import.meta.url));
const out = join(root, 'public', 'r');
rmSync(out, { recursive: true, force: true });
execFileSync('npx', ['-y', 'shadcn@4.24.0', 'build', 'registry.json', '-o', out], { cwd: root, stdio: 'inherit' });
console.log('built ' + out);
