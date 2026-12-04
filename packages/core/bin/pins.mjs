// Keeping the registry's exact dependency versions (ADR-003). shadcn installs
// a registry item's "name@1.2.3" dependency with the package manager's
// default range, such as "^1.2.3"; the tungsten bin puts the exact version
// back.

const exact = /^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/;

/**
 * exactPins returns the dependencies of registry items that name one exact
 * version, such as "recharts@3.8.0", as a map of name to version.
 */
export function exactPins(dependencies) {
  const pins = {};
  for (const dep of dependencies) {
    const at = dep.lastIndexOf('@');
    if (at <= 0) continue;
    const version = dep.slice(at + 1);
    if (exact.test(version)) pins[dep.slice(0, at)] = version;
  }

  return pins;
}

/**
 * repin returns package.json's text with each pinned dependency back at its
 * exact version, when the package manager wrote it as "^" or "~" that
 * version. Versions the developer chose are left alone. changed lists the
 * dependencies it pinned; with none, text is the input unchanged.
 */
export function repin(text, pins) {
  const pkg = JSON.parse(text);
  const changed = [];
  for (const section of ['dependencies', 'devDependencies']) {
    const deps = pkg[section];
    if (!deps) continue;
    for (const [name, version] of Object.entries(pins)) {
      const current = deps[name];
      if (current === '^' + version || current === '~' + version) {
        deps[name] = version;
        changed.push(name);
      }
    }
  }
  if (changed.length === 0) return { text, changed };

  const indent = /\n([ \t]+)"/.exec(text)?.[1] ?? '  ';
  const out = JSON.stringify(pkg, null, indent) + (text.endsWith('\n') ? '\n' : '');

  return { text: out, changed };
}
