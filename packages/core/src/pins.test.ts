import { describe, expect, it } from 'vitest';
// @ts-expect-error: a plain ES module of the tungsten bin, without types.
import { exactPins, repin } from '../bin/pins.mjs';

describe('exactPins', () => {
  it('keeps the dependencies a registry pins to one version', () => {
    expect(exactPins(['recharts@3.8.0', '@tiptap/react@3.35.1', 'lucide-react', 'cmdk@^1.1.1', 'x@1.0.0-rc.1'])).toEqual({
      recharts: '3.8.0',
      '@tiptap/react': '3.35.1',
      x: '1.0.0-rc.1',
    });
  });
});

describe('repin', () => {
  const pkg = `{
    "name": "app",
    "dependencies": {
        "lucide-react": "^1.87.0",
        "recharts": "^3.8.0",
        "react-markdown": "~10.1.0",
        "zod": "^4.0.0"
    },
    "devDependencies": {
        "@tiptap/react": "^3.35.1"
    }
}
`;

  it('restores the exact versions the package manager loosened', () => {
    const { text, changed } = repin(pkg, { recharts: '3.8.0', 'react-markdown': '10.1.0', '@tiptap/react': '3.35.1' });
    expect(changed).toEqual(['recharts', 'react-markdown', '@tiptap/react']);
    const json = JSON.parse(text);
    expect(json.dependencies.recharts).toBe('3.8.0');
    expect(json.dependencies['react-markdown']).toBe('10.1.0');
    expect(json.devDependencies['@tiptap/react']).toBe('3.35.1');
    expect(json.dependencies['lucide-react']).toBe('^1.87.0');
    // The file keeps its indentation and final newline.
    expect(text).toContain('\n    "dependencies": {\n        "lucide-react"');
    expect(text.endsWith('}\n')).toBe(true);
  });

  it('leaves versions the developer chose alone', () => {
    const { text, changed } = repin(pkg, { zod: '3.25.0', recharts: '3.9.0' });
    expect(changed).toEqual([]);
    expect(text).toBe(pkg);
  });
});
