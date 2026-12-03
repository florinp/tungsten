import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { conditionPaths, evaluate } from './conditions.js';
import type { Condition } from './wire.gen.js';

interface Fixture {
  name: string;
  condition: Condition;
  state: Record<string, unknown>;
  scope?: string;
  operation?: string;
  want: boolean;
}

// The same fixtures run in Go (cond/cond_test.go), so both sides agree.
const fixtures: Fixture[] = JSON.parse(
  readFileSync(new URL('../../../cond/testdata/conditions.json', import.meta.url), 'utf8'),
);

describe('evaluate', () => {
  it('has fixtures', () => expect(fixtures.length).toBeGreaterThan(50));

  for (const f of fixtures) {
    it(f.name, () => {
      expect(evaluate(f.condition, f.state, { scope: f.scope ?? '', operation: f.operation ?? '' })).toBe(f.want);
    });
  }
});

describe('conditionPaths', () => {
  it('lists the paths a condition reads, resolved in its scope', () => {
    const c: Condition = {
      op: 'and',
      args: [
        { op: 'eq', path: 'kind', arg: 'web' },
        { op: 'filled', path: '/status' },
        { op: 'operation', arg: ['edit'] },
      ],
    };
    expect(conditionPaths(c, 'items.2')).toEqual(['items.2.kind', 'status']);
  });
});
