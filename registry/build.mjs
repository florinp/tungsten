// Builds the @tungsten registry into public/<style>/<item>.json, once per
// base. Components are authored against Base UI; for each other base the
// files in variants/<base>/ replace their counterparts (ADR-003).
//
//   node registry/build.mjs
import { execFileSync } from 'node:child_process';
import { cpSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = dirname(fileURLToPath(import.meta.url));
const shadcn = 'shadcn@4.24.0';
const bases = ['base', 'radix'];
const styles = ['nova'];

for (const base of bases) {
  const work = mkdtempSync(join(tmpdir(), `tungsten-registry-${base}-`));
  try {
    cpSync(join(root, 'src'), join(work, 'src'), { recursive: true });
    if (base !== 'base') {
      cpSync(join(root, 'variants', base), join(work, 'src'), { recursive: true });
    }
    cpSync(join(root, 'registry.json'), join(work, 'registry.json'));
    for (const style of styles) {
      const out = join(root, 'public', `${base}-${style}`);
      rmSync(out, { recursive: true, force: true });
      execFileSync('npx', ['-y', shadcn, 'build', 'registry.json', '-o', out], { cwd: work, stdio: 'inherit' });
      console.log(`built ${base}-${style}`);
    }
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}
